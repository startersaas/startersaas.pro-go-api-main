// main.go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"
    "net/http"

    "startersaas/startersaas-go-api/endpoints"
    "startersaas/startersaas-go-api/services"
    "github.com/Kamva/mgm/v3"
    "github.com/go-co-op/gocron"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/compress"
    "github.com/gofiber/fiber/v2/middleware/cors"
    "github.com/gofiber/fiber/v2/middleware/logger"
    "github.com/gofiber/fiber/v2/middleware/recover"
    "github.com/gofiber/fiber/v2/middleware/requestid"
    jwtware "github.com/gofiber/jwt/v3"
    "github.com/gookit/validate"
    _ "github.com/joho/godotenv/autoload"
    "go.mongodb.org/mongo-driver/event"
    "go.mongodb.org/mongo-driver/mongo/options"
    "github.com/googollee/go-socket.io" // You'll need to add this to your go.mod
)

func initDatabase() {
    // Enhanced database monitoring
    monitor := &event.CommandMonitor{
        Started: func(_ context.Context, e *event.CommandStartedEvent) {
            if os.Getenv("DEBUG") == "true" {
                log.Printf("DB Command Started: %v\n", e.CommandName)
            }
        },
        Succeeded: func(_ context.Context, e *event.CommandSucceededEvent) {
            if os.Getenv("DEBUG") == "true" {
                log.Printf("DB Command Succeeded: %v (%dms)\n", e.CommandName, e.DurationNanos/1000000)
            }
        },
        Failed: func(_ context.Context, e *event.CommandFailedEvent) {
            log.Printf("DB Command Failed: %v (Error: %v)\n", e.CommandName, e.Failure)
        },
    }
    
    opts := options.Client().
        SetMonitor(monitor).
        SetServerAPIOptions(options.ServerAPI(options.ServerAPIVersion1))
    
    if err := mgm.SetDefaultConfig(nil, os.Getenv("DATABASE"), options.Client().ApplyURI(os.Getenv("DATABASE_URI")), opts); err != nil {
        log.Fatalf("Failed to initialize database: %v", err)
    }
}

func runScheduledNotifications() error {
    subscriptionService := services.SubscriptionService{}
    if err := subscriptionService.RunNotifyExpiringTrials(); err != nil {
        log.Printf("Error running expiring trials notification: %v", err)
        return err
    }
    if err := subscriptionService.RunNotifyPaymentFailed(); err != nil {
        log.Printf("Error running payment failed notification: %v", err)
        return err
    }
    return nil
}

func customErrorHandler(c *fiber.Ctx, err error) error {
    // Default status code
    code := fiber.StatusInternalServerError

    // Check if it's a fiber error
    if e, ok := err.(*fiber.Error); ok {
        code = e.Code
    }

    // Log the error
    log.Printf("Error handling request: %v [Path: %s]", err, c.Path())

    // Return formatted error response
    return c.Status(code).JSON(fiber.Map{
        "success": false,
        "message": err.Error(),
    })
}

func jwtErrorHandler(c *fiber.Ctx, err error) error {
    // Log JWT errors
    log.Printf("JWT Authentication error: %v [Path: %s]", err, c.Path())
    
    return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
        "success": false,
        "message": "Unauthorized: Invalid or expired token",
    })
}

func handleShutdown(c chan os.Signal, app *fiber.App, socketServer *socketio.Server) {
    <-c
    log.Println("Gracefully shutting down...")
    
    // Close the Socket.IO server
    if socketServer != nil {
        if err := socketServer.Close(); err != nil {
            log.Printf("Error closing Socket.IO server: %v", err)
        } else {
            log.Println("Socket.IO server closed")
        }
    }
    
    // Shutdown the Fiber app
    if err := app.Shutdown(); err != nil {
        log.Fatalf("Error shutting down server: %v", err)
    }
    
    log.Println("Server gracefully stopped")
    os.Exit(0)
}

func storeEmails() {
    // Email template initialization logic here
    // This function would preload email templates into the database if needed
}

// Setup Socket.IO server
func setupSocketServer() *socketio.Server {
    server := socketio.NewServer(nil)
    
    // Connection event
    server.OnConnect("/", func(s socketio.Conn) error {
        s.SetContext("")
        log.Printf("Socket connected: %s", s.ID())
        return nil
    })
    
    // Join room event
    server.OnEvent("/", "join_room", func(s socketio.Conn, roomId string) {
        s.Join(roomId)
        log.Printf("User %s joined room: %s", s.ID(), roomId)
    })
    
    // Send message event
    server.OnEvent("/", "send_message", func(s socketio.Conn, msg map[string]interface{}) {
        log.Printf("Message received from %s: %v", s.ID(), msg)
        
        // Check if roomId is specified
        if roomId, ok := msg["roomId"].(string); ok && roomId != "" {
            // Broadcast to specific room
            server.BroadcastToRoom("/", roomId, "receive_message", msg)
        } else {
            // Broadcast to all clients except sender
            s.Broadcast("receive_message", msg)
        }
    })
    
    // Disconnection event
    server.OnDisconnect("/", func(s socketio.Conn, reason string) {
        log.Printf("Socket disconnected: %s, reason: %s", s.ID(), reason)
    })
    
    // Start the server goroutine
    go func() {
        if err := server.Serve(); err != nil {
            log.Fatalf("Socket.IO server error: %v", err)
        }
    }()
    
    return server
}

func main() {
    // Initialize Fiber with custom error handling
    app := fiber.New(fiber.Config{
        ErrorHandler: customErrorHandler,
        ReadTimeout:  60 * time.Second,
        WriteTimeout: 60 * time.Second,
    })

    // Enhanced CORS configuration
    app.Use(cors.New(cors.Config{
        AllowOrigins:     os.Getenv("CORS_SITES"),
        AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
        AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
        ExposeHeaders:    "Content-Length",
        AllowCredentials: true,
        MaxAge:           300,
    }))

    // Enhanced logging middleware
    app.Use(logger.New(logger.Config{
        Format: "[${time}] ${locals:requestid} ${status} - ${method} ${path} ${latency}\n",
        TimeFormat: "2006-01-02 15:04:05",
        TimeZone:   "Local",
    }))

    app.Use(recover.New())
    app.Use(requestid.New())
    app.Use(compress.New(compress.Config{
        Level: compress.LevelBestSpeed,
    }))

    // Setup Socket.IO server
    socketServer := setupSocketServer()
    
    // Handle Socket.IO requests
    app.Use("/socket.io", func(c *fiber.Ctx) error {
        // Convert Fiber context to http.ResponseWriter and *http.Request
        w := c.Response()
        r := c.Request()
        
        // Handle the socket.io request
        socketServer.ServeHTTP(w, r)
        
        return nil
    })

    initDatabase()
    storeEmails()

    // Updated validation configuration
    validate.Config(func(opt *validate.GlobalOption) {
        opt.StopOnError = false
        opt.SkipOnError = false
    })

    // Setup routes
    endpoints.SetupPublicRoutes(app)

    // Enhanced JWT middleware
    app.Use(jwtware.New(jwtware.Config{
        SigningKey:     []byte(os.Getenv("JWT_SECRET")),
        SigningMethod:  "HS256",
        ErrorHandler:   jwtErrorHandler,
        TokenLookup:    "header:Authorization",
        AuthScheme:     "Bearer",
        ContextKey:     "user",
        ExcludePaths:   []string{"/api/v1/auth/login", "/api/v1/auth/signup", "/socket.io/*"},
    }))

    endpoints.SetupPrivateRoutes(app)

    // Enhanced scheduler
    s := gocron.NewScheduler(time.UTC)
    
    // Daily subscription notification job
    s.Every(1).Day().At("00:01").Do(runScheduledNotifications)
    
    // Daily lead notification job at 9 AM
    leadService := services.LeadService{}
    s.Every(1).Day().At("09:00").Do(func() {
        if err := leadService.NotifySubscribersOfNewLeads(); err != nil {
            log.Printf("Error notifying subscribers of new leads: %v", err)
        } else {
            log.Println("Successfully sent lead notifications to subscribers")
        }
    })
    
    s.StartAsync()

    // Graceful shutdown setup
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    go handleShutdown(c, app, socketServer)

    port := os.Getenv("PORT")
    if port == "" {
        port = "3000"
    }
    log.Printf("Server starting on port %s with Socket.IO enabled", port)
    if err := app.Listen(":" + port); err != nil {
        log.Fatalf("Server failed to start: %v", err)
    }
}
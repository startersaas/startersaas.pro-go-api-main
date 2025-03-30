// endpoints/base.endpoint.go (updated)
package endpoints

import (
    "errors"
    "fmt"
    "log"

    "startersaas/startersaas-go-api/models"
    "startersaas/startersaas-go-api/services"
    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v4"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

// ServiceContainer holds all service instances
type ServiceContainer struct {
    Auth          *services.AuthService
    Account       *services.AccountService
    User          *services.UserService
    Email         *services.EmailService
    Subscription  *services.SubscriptionService
    Webhook       *services.WebhookService
    Team          *services.TeamService
}

// BaseEndpoint provides common functionality for all endpoints
type BaseEndpoint struct {
    Services *ServiceContainer
}

// Initialize services
var serviceContainer = &ServiceContainer{
    Auth:          &services.AuthService{},
    Account:       &services.AccountService{},
    User:          &services.UserService{},
    Email:         &services.EmailService{},
    Subscription:  &services.SubscriptionService{},
    Webhook:       &services.WebhookService{},
    Team:          &services.TeamService{},
}

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message"`
    Errors  interface{} `json:"errors,omitempty"`
    Code    string      `json:"code,omitempty"`
}

// PaginationMeta represents metadata for paginated responses
type PaginationMeta struct {
    Page  int64 `json:"page"`
    Limit int64 `json:"limit"`
    Count int64 `json:"count"`
    Prev  int64 `json:"prev,omitempty"`
    Next  int64 `json:"next,omitempty"`
}

// CurrentUser retrieves the current authenticated user
func (be *BaseEndpoint) CurrentUser(c *fiber.Ctx) (*models.User, error) {
    user, ok := c.Locals("currentUser").(*models.User)
    if !ok || user == nil {
        return nil, errors.New("current user not found in context")
    }

    // Refresh user data from database
    freshUser, err := be.Services.User.OneBy(bson.M{"_id": user.ID})
    if err != nil {
        return nil, fmt.Errorf("failed to refresh user data: %v", err)
    }

    // Update context with fresh user data
    c.Locals("currentUser", freshUser)
    return freshUser, nil
}

// CurrentAccount retrieves the current user's account
func (be *BaseEndpoint) CurrentAccount(c *fiber.Ctx) (*models.Account, error) {
    user, err := be.CurrentUser(c)
    if err != nil {
        return nil, err
    }

    account, err := be.Services.Account.ByID(user.AccountID)
    if err != nil {
        return nil, fmt.Errorf("failed to get account: %v", err)
    }

    // Update context with account data
    c.Locals("currentAccount", account)
    return account, nil
}

// Can checks if the current user has the required role
func (be *BaseEndpoint) Can(c *fiber.Ctx, requiredRole string) bool {
    token, ok := c.Locals("user").(*jwt.Token)
    if !ok || token == nil {
        log.Printf("JWT token not found in context")
        return false
    }

    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        log.Printf("Invalid JWT claims format")
        return false
    }

    email, ok := claims["email"].(string)
    if !ok {
        log.Printf("Email not found in JWT claims")
        return false
    }

    user, err := be.Services.User.OneBy(bson.M{"email": email})
    if err != nil {
        log.Printf("Failed to find user: %v", err)
        return false
    }

    // Check role hierarchy
    switch requiredRole {
    case models.UserRole:
        return true // Everyone has basic user role
    case models.AdminRole:
        return user.Role == models.AdminRole || user.Role == models.SuperAdminRole
    case models.SuperAdminRole:
        return user.Role == models.SuperAdminRole
    default:
        return false
    }
}

// BuildMeta creates pagination metadata
func BuildMeta(page, limit, count int64) PaginationMeta {
    meta := PaginationMeta{
        Page:  page,
        Limit: limit,
        Count: count,
    }

    if page > 1 {
        meta.Prev = page - 1
    }
    if page*limit < count {
        meta.Next = page + 1
    }

    return meta
}

// HandleError creates a standardized error response
func (be *BaseEndpoint) HandleError(c *fiber.Ctx, err error, status int) error {
    response := ErrorResponse{
        Success: false,
        Message: err.Error(),
    }

    // Add error code for specific error types
    if status == fiber.StatusUnauthorized {
        response.Code = "UNAUTHORIZED"
    } else if status == fiber.StatusForbidden {
        response.Code = "FORBIDDEN"
    }

    // Log error with context
    log.Printf("Error handling request: %v [Status: %d, Path: %s]", err, status, c.Path())

    return c.Status(status).JSON(response)
}

// ValidateID validates and converts string ID to ObjectID
func (be *BaseEndpoint) ValidateID(id string) (primitive.ObjectID, error) {
    if !primitive.IsValidObjectID(id) {
        return primitive.NilObjectID, errors.New("invalid ID format")
    }
    return primitive.ObjectIDFromHex(id)
}

// ValidateOwnership checks if the current user has access to the requested resource
func (be *BaseEndpoint) ValidateOwnership(c *fiber.Ctx, accountID primitive.ObjectID) error {
    user, err := be.CurrentUser(c)
    if err != nil {
        return err
    }

    // Super admins can access everything
    if user.Role == models.SuperAdminRole {
        return nil
    }

    // Check if resource belongs to user's account
    if user.AccountID != accountID {
        return errors.New("unauthorized access to resource")
    }

    return nil
}

// AddAuditLog adds an audit log entry
func (be *BaseEndpoint) AddAuditLog(c *fiber.Ctx, action string, resourceID primitive.ObjectID) {
    user, err := be.CurrentUser(c)
    if err != nil {
        log.Printf("Failed to get user for audit log: %v", err)
        return
    }

    log.Printf("Audit: User %s (%s) performed %s on resource %s",
        user.Email,
        user.ID.Hex(),
        action,
        resourceID.Hex(),
    )
}

// ResponseWithMeta creates a standardized response with metadata
func (be *BaseEndpoint) ResponseWithMeta(data interface{}, meta interface{}) fiber.Map {
    return fiber.Map{
        "success": true,
        "data":    data,
        "meta":    meta,
    }
}
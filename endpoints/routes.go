// endpoints/routes.go
package endpoints

import (
	"startersaas/startersaas-go-api/middlewares"
	"github.com/gofiber/fiber/v2"
)

type Routes struct {
	app *fiber.App
	endpoints *Endpoints
}

type Endpoints struct {
	Auth          *AuthEndpoint
	Account       *AccountEndpoint
	User          *UserEndpoint
	Subscription  *SubscriptionEndpoint
	Webhook       *WebhookEndpoint
	Team          *TeamEndpoint
	Workspace     *WorkspaceEndpoint
	Lead          *LeadEndpoint
	Token         *TokenEndpoint
	Public        *PublicEndpoint
}

func NewRoutes(app *fiber.App) *Routes {
	endpoints := &Endpoints{
		Auth:          &AuthEndpoint{},
		Account:       &AccountEndpoint{},
		User:          &UserEndpoint{},
		Subscription:  &SubscriptionEndpoint{},
		Webhook:       &WebhookEndpoint{},
		Team:          &TeamEndpoint{},
		Workspace:     &WorkspaceEndpoint{},
		Lead:          &LeadEndpoint{},
		Token:         &TokenEndpoint{},
		Public:        &PublicEndpoint{},
	}
	
	return &Routes{
		app:       app,
		endpoints: endpoints,
	}
}

// SetupPublicRoutes configures all public routes
func SetupPublicRoutes(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	// Auth routes
	auth := v1.Group("/auth")
	auth.Post("/login", new(AuthEndpoint).Login)
	auth.Post("/signup", new(AuthEndpoint).Signup)
	auth.Post("/send-activation-link", new(AuthEndpoint).SendActivationLink)
	auth.Post("/activate", new(AuthEndpoint).Activate)
	auth.Post("/send-forgot-password-link", new(AuthEndpoint).SendForgotPasswordLink)
	auth.Post("/reset-password", new(AuthEndpoint).ResetPassword)
	auth.Post("/sso-login", new(AuthEndpoint).SsoLogin)

	// Stripe public routes
	stripe := v1.Group("/stripe")
	stripe.Post("/webhook", new(WebhookEndpoint).HandleWebhook)
	stripe.Get("/plans", new(SubscriptionEndpoint).Plans)
	
	// Public API v1 routes
	publicAPI := v1.Group("/public")
	publicAPI.Get("/get-all-resources", new(PublicEndpoint).GetAllResources)
	publicAPI.Get("/get-all-resources/:name", new(PublicEndpoint).GetResourceByName)
}

// SetupPrivateRoutes configures all authenticated routes
func SetupPrivateRoutes(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1", middlewares.LoadUserAccount)

	// Auth private routes
	v1.Post("/auth/refresh-token", new(AuthEndpoint).RefreshToken)

	// Account routes
	accounts := v1.Group("/accounts")
	accounts.Get("/:id", new(AccountEndpoint).ByID)
	accounts.Put("/:id", new(AccountEndpoint).Update)

	// Team routes
	teams := v1.Group("/teams")
	teams.Get("/", new(TeamEndpoint).Index)
	teams.Get("/:id", new(TeamEndpoint).ByID)
	teams.Post("/", new(TeamEndpoint).Create)
	teams.Delete("/:id", new(TeamEndpoint).Delete)
	teams.Put("/:id", new(TeamEndpoint).Update)
	teams.Put("/:id/add-user/:userId", new(TeamEndpoint).AddUser)
	teams.Put("/:id/remove-user/:userId", new(TeamEndpoint).RemoveUser)

	// User routes
	users := v1.Group("/users")
	users.Get("/me", new(UserEndpoint).Me)
	users.Put("/me", new(UserEndpoint).UpdateMe)
	users.Put("/me/change-password", new(UserEndpoint).ChangePassword)
	users.Put("/me/generate-sso", new(UserEndpoint).GenerateSso)
	users.Get("/", new(UserEndpoint).Index)
	users.Get("/:id", new(UserEndpoint).ByID)
	users.Post("/", new(UserEndpoint).Create)
	users.Put("/:id", new(UserEndpoint).Update)
	users.Delete("/:id", new(UserEndpoint).Delete)

	// Stripe private routes
	stripe := v1.Group("/stripe")
	stripe.Post("/subscriptions", new(SubscriptionEndpoint).Subscribe)
	stripe.Delete("/subscriptions", new(SubscriptionEndpoint).CancelSubscription)
	stripe.Get("/customers/me", new(SubscriptionEndpoint).GetCustomer)
	stripe.Get("/customers/me/invoices", new(SubscriptionEndpoint).GetCustomerInvoices)
	stripe.Get("/customers/me/cards", new(SubscriptionEndpoint).GetCustomerCards)
	stripe.Delete("/cards", new(SubscriptionEndpoint).RemoveCreditCard)
	stripe.Put("/cards", new(SubscriptionEndpoint).SetDefaultCreditCard)
	stripe.Post("/create-setup-intent", new(SubscriptionEndpoint).CreateSetupIntent)
	stripe.Post("/create-customer-checkout-session", new(SubscriptionEndpoint).CreateCustomerCheckoutSession)
	stripe.Post("/create-customer-portal-session", new(SubscriptionEndpoint).CreateCustomerPortalSession)
	
	// Workspace routes
	workspaces := v1.Group("/workspaces")
	workspaces.Get("/", new(WorkspaceEndpoint).Index)
	workspaces.Get("/:id", new(WorkspaceEndpoint).ByID)
	workspaces.Post("/", new(WorkspaceEndpoint).Create)
	workspaces.Put("/:id", new(WorkspaceEndpoint).Update)
	workspaces.Delete("/:id", new(WorkspaceEndpoint).Delete)
	workspaces.Get("/get-this-workspace/:name", new(WorkspaceEndpoint).GetWorkspace)
	
	// Lead routes (with subscription check)
	leads := v1.Group("/leads", middlewares.ActiveSubscription)
	leads.Get("/", new(LeadEndpoint).Index)
	leads.Get("/:id", new(LeadEndpoint).ByID)
	leads.Post("/", new(LeadEndpoint).Create) // Disabled but included
	leads.Put("/:id", new(LeadEndpoint).Update) // Disabled but included
	leads.Delete("/:id", new(LeadEndpoint).Delete) // Disabled but included
	leads.Get("/generate-leads/:number", new(LeadEndpoint).GenerateLeads)
	leads.Get("/trial-leads", new(LeadEndpoint).GenerateTrialLeads)
	leads.Get("/subscriber-update-notifier", new(LeadEndpoint).SubscriberUpdateNotifier)
	
	// Token routes (with subscription check)
	tokens := v1.Group("/tokens", middlewares.ActiveSubscription)
	tokens.Get("/", new(TokenEndpoint).Index)
	tokens.Put("/:id/deactivate", new(TokenEndpoint).DeactivateToken)
	tokens.Post("/generate", new(TokenEndpoint).GenerateToken)
}
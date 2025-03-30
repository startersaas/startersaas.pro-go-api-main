// middlewares/active_subscription.middleware.go
// -----------------------------------------------------------------------------
// middlewares/active_subscription.middleware.go (Updated)
// -----------------------------------------------------------------------------
package middlewares

import (
	"strings"

	"startersaas/startersaas-go-api/models"
	"github.com/gofiber/fiber/v2"
)

// ActiveSubscription middleware checks if the user has an active subscription or is in trial period
var ActiveSubscription = func(ctx *fiber.Ctx) error {
	// Get current account
	account := ctx.Locals("currentAccount").(*models.Account)
	if account == nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Account not found",
		})
	}
	
	// Check subscription status
	status := account.SubscriptionStatus()
	
	// For trial users, only allow access to trial-specific routes
	if status == models.SubscriptionTrial {
		path := ctx.Path()
		if !strings.Contains(path, "/trial") {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"message": "This feature requires an active subscription",
			})
		}
		return ctx.Next()
	}
	
	// For active subscriptions, allow access
	if status == models.SubscriptionActive {
		return ctx.Next()
	}
	
	// Otherwise deny access
	return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"success": false,
		"message": "Your subscription is inactive or expired",
	})
}


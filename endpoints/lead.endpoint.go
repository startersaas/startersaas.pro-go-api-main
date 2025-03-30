// endpoints/lead.endpoint.go
package endpoints

import (
	"errors"
	"strconv"

	"startersaas/startersaas-go-api/models"
	"startersaas/startersaas-go-api/services"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LeadEndpoint struct {
	BaseEndpoint
	leadService services.LeadService
}

// Index lists all leads for the current user
func (le *LeadEndpoint) Index(c *fiber.Ctx) error {
	user, err := le.CurrentUser(c)
	if err != nil {
		return le.HandleError(c, err, fiber.StatusUnauthorized)
	}

	leads, err := le.leadService.FindLeadsForUser(user.ID, user.AccountID, 10) // Hard limit of 10
	if err != nil {
		return le.HandleError(c, err, fiber.StatusInternalServerError)
	}

	var result []map[string]interface{}
	for _, lead := range leads {
		result = append(result, models.ShowLeadSerializer().Transform(lead))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// ByID returns a specific lead
func (le *LeadEndpoint) ByID(c *fiber.Ctx) error {
	// Validate ID
	leadID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return le.HandleError(c, errors.New("invalid lead ID"), fiber.StatusBadRequest)
	}

	// Get current user
	user, err := le.CurrentUser(c)
	if err != nil {
		return le.HandleError(c, err, fiber.StatusUnauthorized)
	}

	// Get lead
	lead, err := le.leadService.GetLeadByID(leadID, user.ID, user.AccountID)
	if err != nil {
		return le.HandleError(c, errors.New("lead not found or access denied"), fiber.StatusNotFound)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    models.ShowLeadSerializer().Transform(lead),
	})
}

// Create is intentionally disabled but included
func (le *LeadEndpoint) Create(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"success": false,
		"message": "This operation is not allowed",
	})
}

// Update is intentionally disabled but included
func (le *LeadEndpoint) Update(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"success": false,
		"message": "This operation is not allowed",
	})
}

// Delete is intentionally disabled but included
func (le *LeadEndpoint) Delete(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"success": false,
		"message": "This operation is not allowed",
	})
}

// GenerateLeads generates new leads for the current user
func (le *LeadEndpoint) GenerateLeads(c *fiber.Ctx) error {
	user, err := le.CurrentUser(c)
	if err != nil {
		return le.HandleError(c, err, fiber.StatusUnauthorized)
	}

	// Get number parameter with validation
	numberStr := c.Params("number")
	number, err := strconv.ParseInt(numberStr, 10, 64)
	if err != nil || number <= 0 {
		number = 10 // Default to 10 if invalid
	}
	
	// Limit to max 10
	if number > 10 {
		number = 10
	}

	leads, err := le.leadService.GenerateLeads(user.ID, user.AccountID, number)
	if err != nil {
		return le.HandleError(c, err, fiber.StatusInternalServerError)
	}

	var result []map[string]interface{}
	for _, lead := range leads {
		result = append(result, models.ShowLeadSerializer().Transform(lead))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
		"count":   len(result),
	})
}

// GenerateTrialLeads generates mock leads for trial users
func (le *LeadEndpoint) GenerateTrialLeads(c *fiber.Ctx) error {
	user, err := le.CurrentUser(c)
	if err != nil {
		return le.HandleError(c, err, fiber.StatusUnauthorized)
	}

	// Check if user is on trial
	account, err := le.CurrentAccount(c)
	if err != nil {
		return le.HandleError(c, err, fiber.StatusUnauthorized)
	}

	if account.SubscriptionStatus() != models.SubscriptionTrial {
		return le.HandleError(c, errors.New("only trial accounts can use this feature"), fiber.StatusForbidden)
	}

	leads, err := le.leadService.GenerateTrialLeads(user.ID, user.AccountID, 3) // Hard limit of 3 for trials
	if err != nil {
		return le.HandleError(c, err, fiber.StatusInternalServerError)
	}

	var result []map[string]interface{}
	for _, lead := range leads {
		result = append(result, models.ShowLeadSerializer().Transform(lead))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
		"count":   len(result),
		"message": "Trial leads generated successfully",
	})
}

// SubscriberUpdateNotifier notifies subscribers of new leads
func (le *LeadEndpoint) SubscriberUpdateNotifier(c *fiber.Ctx) error {
	err := le.leadService.NotifySubscribersOfNewLeads()
	if err != nil {
		return le.HandleError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Notification process completed successfully",
	})
}
// endpoints/token.endpoint.go
package endpoints

import (
	"errors"

	"startersaas/startersaas-go-api/models"
	"startersaas/startersaas-go-api/services"
	"github.com/gofiber/fiber/v2"
	"github.com/gookit/validate"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TokenEndpoint struct {
	BaseEndpoint
	tokenService services.TokenService
}

type GenerateTokenRequest struct {
	LeadID primitive.ObjectID `json:"leadId" validate:"required"`
}

// Index lists all tokens for the current user
func (te *TokenEndpoint) Index(c *fiber.Ctx) error {
	user, err := te.CurrentUser(c)
	if err != nil {
		return te.HandleError(c, err, fiber.StatusUnauthorized)
	}

	tokens, err := te.tokenService.FindTokensForUser(user.ID, user.AccountID)
	if err != nil {
		return te.HandleError(c, err, fiber.StatusInternalServerError)
	}

	var result []map[string]interface{}
	for _, token := range tokens {
		result = append(result, models.ShowTokenSerializer().Transform(token))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// DeactivateToken deactivates a token
func (te *TokenEndpoint) DeactivateToken(c *fiber.Ctx) error {
	// Validate ID
	tokenID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return te.HandleError(c, errors.New("invalid token ID"), fiber.StatusBadRequest)
	}

	// Get current user
	user, err := te.CurrentUser(c)
	if err != nil {
		return te.HandleError(c, err, fiber.StatusUnauthorized)
	}

	// Deactivate token
	_, err = te.tokenService.DeactivateToken(tokenID, user.ID, user.AccountID)
	if err != nil {
		return te.HandleError(c, errors.New("token not found or already deactivated"), fiber.StatusNotFound)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Token deactivated successfully",
	})
}

// GenerateToken creates a new token for a lead
func (te *TokenEndpoint) GenerateToken(c *fiber.Ctx) error {
	user, err := te.CurrentUser(c)
	if err != nil {
		return te.HandleError(c, err, fiber.StatusUnauthorized)
	}

	var input GenerateTokenRequest
	if err := c.BodyParser(&input); err != nil {
		return te.HandleError(c, err, fiber.StatusBadRequest)
	}

	// Validate input
	if err := validate.Struct(input); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  err,
		})
	}

	// Generate token
	token, err := te.tokenService.GenerateTokenForLead(input.LeadID, user.ID, user.AccountID)
	if err != nil {
		return te.HandleError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    models.ShowTokenSerializer().Transform(token),
	})
}



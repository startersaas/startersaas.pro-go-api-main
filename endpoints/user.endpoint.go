// endpoints/user.endpoint.go (updated)
package endpoints

import (
    "errors"
    "fmt"
    "log"
    "strings"

    "startersaas/startersaas-go-api/models"
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
    "go.mongodb.org/mongo-driver/bson"
)

type UserEndpoint struct {
    BaseEndpoint
}

type CreateUserRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
    Name     string `json:"name" validate:"omitempty"`
    Surname  string `json:"surname" validate:"omitempty"`
    Language string `json:"language" validate:"omitempty,oneof=en it"`
    Role     string `json:"role" validate:"omitempty,oneof=user admin"`
}

type UpdateUserRequest struct {
    Name     string `json:"name" validate:"omitempty"`
    Surname  string `json:"surname" validate:"omitempty"`
    Language string `json:"language" validate:"omitempty,oneof=en it"`
    Role     string `json:"role" validate:"omitempty,oneof=user admin"`
}

func (ue *UserEndpoint) Me(c *fiber.Ctx) error {
    user, err := ue.CurrentUser(c)
    if err != nil {
        return ue.HandleError(c, err, fiber.StatusUnauthorized)
    }

    showUser := models.ShowUserSerializer().Transform(user)

    // Include account if requested
    if c.Query("withAccount") == "true" {
        account, err := accountService.ByID(user.AccountID)
        if err != nil {
            return ue.HandleError(c, err, fiber.StatusNotFound)
        }
        showUser["account"] = models.ShowAccountSerializer().Transform(account)
    }

    return c.JSON(fiber.Map{
        "success": true,
        "data":    showUser,
    })
}

func (ue *UserEndpoint) Create(c *fiber.Ctx) error {
    if !ue.Can(c, models.AdminRole) {
        return ue.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    user, err := ue.CurrentUser(c)
    if err != nil {
        return ue.HandleError(c, err, fiber.StatusUnauthorized)
    }

    var input CreateUserRequest
    if err := c.BodyParser(&input); err != nil {
        return ue.HandleError(c, err, fiber.StatusBadRequest)
    }

    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors":  err,
        })
    }

    // Clean and prepare input
    input.Email = strings.TrimSpace(strings.ToLower(input.Email))
    if input.Role == "" {
        input.Role = models.UserRole
    }
    if input.Language == "" {
        input.Language = "en"
    }

    // Create user
    newUser, err := userService.Create(input, user.AccountID)
    if err != nil {
        return ue.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    // Log success
    log.Printf("User created: %s by admin %s", newUser.Email, user.Email)

    showUser := models.ShowUserSerializer().Transform(newUser)
    return c.JSON(fiber.Map{
        "success": true,
        "data":    showUser,
    })
}

func (ue *UserEndpoint) GenerateSso(c *fiber.Ctx) error {
    user, err := ue.CurrentUser(c)
    if err != nil {
        return ue.HandleError(c, err, fiber.StatusUnauthorized)
    }

    // Generate new SSO token
    ssoUUID, err := uuid.NewRandom()
    if err != nil {
        return ue.HandleError(c, fmt.Errorf("failed to generate SSO token: %v", err), fiber.StatusInternalServerError)
    }

    // Update user
    updatedUser, err := userService.Update(user.ID, user.AccountID, map[string]interface{}{
        "sso": ssoUUID.String(),
    })
    if err != nil {
        return ue.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    // Log SSO generation
    log.Printf("New SSO token generated for user %s", user.Email)

    return c.JSON(fiber.Map{
        "success": true,
        "sso":     updatedUser.Sso,
    })
}

func (ue *UserEndpoint) Delete(c *fiber.Ctx) error {
    user, err := ue.CurrentUser(c)
    if err != nil {
        return ue.HandleError(c, err, fiber.StatusUnauthorized)
    }

    // Validate permissions
    if !ue.Can(c, models.AdminRole) {
        return ue.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    // Prevent self-deletion
    userIDToDelete := c.Params("id")
    if user.ID.Hex() == userIDToDelete {
        return ue.HandleError(c, errors.New("cannot delete yourself"), fiber.StatusUnprocessableEntity)
    }

    // Delete user
    deleted, err := userService.Delete(userIDToDelete, user.AccountID)
    if err != nil {
        return ue.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    // Log deletion
    log.Printf("User %s deleted by admin %s", userIDToDelete, user.Email)

    return c.JSON(fiber.Map{
        "success": true,
        "deleted": deleted,
    })
}
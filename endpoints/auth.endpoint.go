// endpoints/auth.endpoint.go (updated)
package endpoints

import (
    "fmt"
    "log"
    "os"
    "strings"

    "startersaas/startersaas-go-api/models"
    "github.com/gofiber/fiber/v2"
    "github.com/gookit/validate"
    "go.mongodb.org/mongo-driver/bson"
)

type AuthEndpoint struct{ BaseEndpoint }

type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

type SignupRequest struct {
    Subdomain        string `json:"subdomain" validate:"required"`
    Email           string `json:"email" validate:"required,email"`
    Password        string `json:"password" validate:"required,min=8"`
    PrivacyAccepted bool   `json:"privacyAccepted" validate:"required"`
    MarketingAccepted *bool `json:"marketingAccepted"`
    Language        string `json:"language"`
}

func (ae *AuthEndpoint) Login(c *fiber.Ctx) error {
    var input LoginRequest
    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "success": false,
            "message": "Invalid request body",
            "error":   err.Error(),
        })
    }

    // Validate input
    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors": err,
        })
    }

    // Clean input
    input.Email = strings.TrimSpace(strings.ToLower(input.Email))

    // Attempt login
    response, err := authService.Login(input.Email, input.Password, false)
    if err != nil {
        log.Printf("Login failed for email %s: %v", input.Email, err)
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "success": false,
            "message": "Email or password invalid",
        })
    }

    return c.JSON(response)
}

func (ae *AuthEndpoint) Signup(c *fiber.Ctx) error {
    var input SignupRequest
    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "success": false,
            "message": "Invalid request body",
            "error":   err.Error(),
        })
    }

    // Validate input
    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors": err,
        })
    }

    // Clean input
    input.Email = strings.TrimSpace(strings.ToLower(input.Email))
    input.Subdomain = strings.TrimSpace(strings.ToLower(input.Subdomain))

    // Set default language if not provided
    if input.Language == "" {
        input.Language = os.Getenv("DEFAULT_LOCALE")
    }

    // Prepare account data
    accountData := map[string]interface{}{
        "subdomain":         input.Subdomain,
        "privacyAccepted":   input.PrivacyAccepted,
        "marketingAccepted": input.MarketingAccepted,
    }

    // Prepare user data
    userData := map[string]interface{}{
        "email":    input.Email,
        "password": input.Password,
        "language": input.Language,
    }

    // Handle signup based on activation setting
    signupWithActivate := os.Getenv("SIGNUP_WITH_ACTIVATE") == "true"
    var response map[string]string
    var err error

    if signupWithActivate {
        response, err = authService.SignupWithActivate(accountData, userData)
    } else {
        response, err = authService.Signup(accountData, userData)
    }

    if err != nil {
        log.Printf("Signup failed for email %s: %v", input.Email, err)
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "message": err.Error(),
        })
    }

    return c.JSON(response)
}

func (ae *AuthEndpoint) SendActivationLink(c *fiber.Ctx) error {
    var input struct {
        Email string `json:"email" validate:"required,email"`
    }

    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "success": false,
            "message": "Invalid request body",
        })
    }

    // Validate input
    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors": err,
        })
    }

    // Clean email
    input.Email = strings.TrimSpace(strings.ToLower(input.Email))

    success, err := emailService.SendActivationEmail(bson.M{"email": input.Email})
    if err != nil {
        log.Printf("Failed to send activation email to %s: %v", input.Email, err)
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "success": false,
            "message": "Account not found or already activated",
        })
    }

    return c.JSON(fiber.Map{
        "success": success,
    })
}

func (ae *AuthEndpoint) Activate(c *fiber.Ctx) error {
    var input struct {
        Email string `json:"email" validate:"required,email"`
        Token string `json:"token" validate:"required"`
    }

    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "success": false,
            "message": "Invalid request body",
        })
    }

    // Validate input
    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors": err,
        })
    }

    // Clean email
    input.Email = strings.TrimSpace(strings.ToLower(input.Email))

    success, err := authService.Activate(input.Token, input.Email)
    if err != nil {
        log.Printf("Account activation failed for email %s: %v", input.Email, err)
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "success": false,
            "message": "Failed to activate account - No account found",
        })
    }

    return c.JSON(fiber.Map{
        "success": success,
    })
}

func (ae *AuthEndpoint) RefreshToken(c *fiber.Ctx) error {
    user := c.Locals("user").(*models.User)
    if user == nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "success": false,
            "message": "Unauthorized",
        })
    }

    response, err := authService.Login(user.Email, "", true)
    if err != nil {
        log.Printf("Token refresh failed for user %s: %v", user.Email, err)
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "success": false,
            "message": "Failed to refresh token",
        })
    }

    return c.JSON(response)
}

func (ae *AuthEndpoint) SendForgotPasswordLink(c *fiber.Ctx) error {
    var input struct {
        Email string `json:"email" validate:"required,email"`
    }

    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "success": false,
            "message": "Invalid request body",
        })
    }

    // Validate input
    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "message": "Please use a valid e-mail address!",
            "errors":  err,
        })
    }

    // Clean email
    input.Email = strings.TrimSpace(strings.ToLower(input.Email))

    success, err := emailService.SendForgotPasswordEmail(bson.M{"email": input.Email})
    if err != nil {
        log.Printf("Failed to send password reset email to %s: %v", input.Email, err)
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "success": false,
            "message": "Email not found",
        })
    }

    return c.JSON(fiber.Map{
        "success": success,
        "message": "We sent you an email with a link to change your password.",
    })
}

func (ae *AuthEndpoint) ResetPassword(c *fiber.Ctx) error {
    var input struct {
        Email             string `json:"email" validate:"required,email"`
        Password         string `json:"password" validate:"required,min=8"`
        PasswordResetToken string `json:"passwordResetToken" validate:"required"`
    }

    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "success": false,
            "message": "Invalid request body",
        })
    }

    // Validate input
    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "message": "Failed to update password",
            "errors":  err,
        })
    }

    // Clean email and password
    input.Email = strings.TrimSpace(strings.ToLower(input.Email))
    input.Password = strings.TrimSpace(input.Password)

    success, err := authService.ResetPassword(input.PasswordResetToken, input.Password, input.Email)
    if err != nil {
        log.Printf("Password reset failed for email %s: %v", input.Email, err)
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "message": "Failed to find user with the provided reset password token.",
        })
    }

    return c.JSON(fiber.Map{
        "success": success,
        "message": "Successfully changed password!",
    })
}
// endpoints/subscription.endpoint.go (updated)
package endpoints

import (
    "encoding/json"
    "errors"
    "fmt"
    "log"
    "os"

    "startersaas/startersaas-go-api/models"
    "github.com/gofiber/fiber/v2"
)

type SubscriptionEndpoint struct {
    BaseEndpoint
}

type SubscriptionRequest struct {
    PlanID string `json:"planId" validate:"required"`
}

type CardRequest struct {
    CardID string `json:"cardId" validate:"required"`
}

func (se *SubscriptionEndpoint) Subscribe(c *fiber.Ctx) error {
    // Validate admin role
    if !se.Can(c, models.AdminRole) {
        return se.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    // Parse and validate request
    var input SubscriptionRequest
    if err := c.BodyParser(&input); err != nil {
        return se.HandleError(c, err, fiber.StatusBadRequest)
    }

    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors":  err,
        })
    }

    // Get current user
    user, err := se.CurrentUser(c)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnauthorized)
    }

    // Create subscription
    subscription, err := subscriptionService.Subscribe(user.ID, input.PlanID)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    // Log successful subscription
    log.Printf("Created subscription for user %s (Plan: %s)", user.Email, input.PlanID)

    return c.JSON(subscription)
}

func (se *SubscriptionEndpoint) GetCustomer(c *fiber.Ctx) error {
    if !se.Can(c, models.AdminRole) {
        return se.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    account, err := se.CurrentAccount(c)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnauthorized)
    }

    customer, err := subscriptionService.GetCustomer(account.ID)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    return c.JSON(customer)
}

func (se *SubscriptionEndpoint) GetCustomerInvoices(c *fiber.Ctx) error {
    if !se.Can(c, models.AdminRole) {
        return se.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    account, err := se.CurrentAccount(c)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnauthorized)
    }

    invoices, err := subscriptionService.GetCustomerInvoices(account.ID)
    if err != nil {
        return c.JSON([]interface{}{}) // Return empty array on error
    }

    return c.JSON(invoices)
}

func (se *SubscriptionEndpoint) CreateSetupIntent(c *fiber.Ctx) error {
    if !se.Can(c, models.AdminRole) {
        return se.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    account, err := se.CurrentAccount(c)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnauthorized)
    }

    setupIntent, err := subscriptionService.CreateSetupIntent(account.ID)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    return c.JSON(setupIntent)
}

func (se *SubscriptionEndpoint) Plans(c *fiber.Ctx) error {
    var plans struct {
        PublicKey string        `json:"publicKey"`
        Plans    []interface{} `json:"plans"`
    }

    // Read and parse stripe config
    data, err := os.ReadFile("./stripe.conf.json")
    if err != nil {
        return se.HandleError(c, fmt.Errorf("failed to read stripe config: %v", err), fiber.StatusInternalServerError)
    }

    if err := json.Unmarshal(data, &plans); err != nil {
        return se.HandleError(c, fmt.Errorf("failed to parse stripe config: %v", err), fiber.StatusInternalServerError)
    }

    return c.JSON(plans)
}

func (se *SubscriptionEndpoint) CreateCustomerPortalSession(c *fiber.Ctx) error {
    if !se.Can(c, models.AdminRole) {
        return se.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    user, err := se.CurrentUser(c)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnauthorized)
    }

    redirectURL, err := subscriptionService.CreateCustomerPortalSession(user.AccountID)
    if err != nil {
        return se.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    return c.JSON(fiber.Map{
        "success":      true,
        "redirect_url": redirectURL,
    })
}
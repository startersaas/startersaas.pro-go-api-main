// endpoints/account.endpoint.go (updated)
package endpoints

import (
    "errors"
    "fmt"
    "log"
    "strings"

    "startersaas/startersaas-go-api/models"
    "github.com/gofiber/fiber/v2"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type AccountEndpoint struct {
    BaseEndpoint
}

type UpdateAccountRequest struct {
    CompanyName          string `json:"companyName" validate:"omitempty"`
    CompanyVat          string `json:"companyVat" validate:"omitempty"`
    CompanyBillingAddress string `json:"companyBillingAddress" validate:"omitempty"`
    CompanySdi         string `json:"companySdi" validate:"omitempty"`
    CompanyEmail       string `json:"companyEmail" validate:"omitempty,email"`
    CompanyPec         string `json:"companyPec" validate:"omitempty,email"`
    CompanyCountry     string `json:"companyCountry" validate:"omitempty"`
    CompanyPhone       string `json:"companyPhone" validate:"omitempty"`
}

func (ae *AccountEndpoint) ByID(c *fiber.Ctx) error {
    // Validate ID
    accountID, err := ae.ValidateID(c.Params("id"))
    if err != nil {
        return ae.HandleError(c, err, fiber.StatusBadRequest)
    }

    // Get current user
    user, err := ae.CurrentUser(c)
    if err != nil {
        return ae.HandleError(c, err, fiber.StatusUnauthorized)
    }

    // Check permissions
    if !ae.Can(c, models.AdminRole) || (user.AccountID != accountID && user.Role != models.SuperAdminRole) {
        return ae.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    // Get account
    account, err := accountService.ByID(accountID)
    if err != nil {
        return ae.HandleError(c, err, fiber.StatusNotFound)
    }

    // Transform and return
    showAccount := models.ShowAccountSerializer().Transform(account)
    return c.JSON(fiber.Map{
        "success": true,
        "data":    showAccount,
    })
}

func (ae *AccountEndpoint) Update(c *fiber.Ctx) error {
    // Validate ID
    accountID, err := ae.ValidateID(c.Params("id"))
    if err != nil {
        return ae.HandleError(c, err, fiber.StatusBadRequest)
    }

    // Get current user
    user, err := ae.CurrentUser(c)
    if err != nil {
        return ae.HandleError(c, err, fiber.StatusUnauthorized)
    }

    // Check permissions
    if !ae.Can(c, models.AdminRole) || (user.AccountID != accountID && user.Role != models.SuperAdminRole) {
        return ae.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    // Parse and validate input
    var input UpdateAccountRequest
    if err := c.BodyParser(&input); err != nil {
        return ae.HandleError(c, err, fiber.StatusBadRequest)
    }

    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors":  err,
        })
    }

    // Clean input
    if input.CompanyEmail != "" {
        input.CompanyEmail = strings.TrimSpace(strings.ToLower(input.CompanyEmail))
    }
    if input.CompanyPec != "" {
        input.CompanyPec = strings.TrimSpace(strings.ToLower(input.CompanyPec))
    }

    // Update account
    updatedAccount, err := accountService.Update(accountID, input)
    if err != nil {
        return ae.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    // Log update
    log.Printf("Account %s updated by user %s", accountID.Hex(), user.Email)

    // Add audit log
    ae.AddAuditLog(c, "update_account", accountID)

    showAccount := models.ShowAccountSerializer().Transform(updatedAccount)
    return c.JSON(fiber.Map{
        "success": true,
        "data":    showAccount,
    })
}

func (ae *AccountEndpoint) CheckPermissions(c *fiber.Ctx, accountID primitive.ObjectID) error {
    user, err := ae.CurrentUser(c)
    if err != nil {
        return err
    }

    if !ae.Can(c, models.AdminRole) {
        return errors.New("requires admin role")
    }

    if user.AccountID != accountID && user.Role != models.SuperAdminRole {
        return errors.New("unauthorized access to account")
    }

    return nil
}

// Helper function to validate company information
func (ae *AccountEndpoint) validateCompanyInfo(input UpdateAccountRequest) error {
    if input.CompanyVat != "" {
        if !validateVATNumber(input.CompanyVat) {
            return errors.New("invalid VAT number format")
        }
    }

    if input.CompanyPhone != "" {
        if !validatePhoneNumber(input.CompanyPhone) {
            return errors.New("invalid phone number format")
        }
    }

    return nil
}

// Helper function to validate VAT number format
func validateVATNumber(vat string) bool {
    // Add your VAT validation logic here
    // This is a simple example - enhance based on your needs
    return len(vat) >= 8 && len(vat) <= 20
}

// Helper function to validate phone number format
func validatePhoneNumber(phone string) bool {
    // Add your phone validation logic here
    // This is a simple example - enhance based on your needs
    return len(phone) >= 8 && len(phone) <= 20
}
// endpoints/webhook.endpoint.go (updated)
package endpoints

import (
    "encoding/json"
    "fmt"
    "log"
    "os"

    "github.com/gofiber/fiber/v2"
    "github.com/stripe/stripe-go/v72"
    "github.com/stripe/stripe-go/v72/webhook"
)

type WebhookEndpoint struct {
    BaseEndpoint
}

func (we *WebhookEndpoint) HandleWebhook(c *fiber.Ctx) error {
    // Get Stripe signature from headers
    signature := c.Get("stripe-signature")
    if signature == "" {
        return we.HandleError(c, fmt.Errorf("missing stripe signature"), fiber.StatusBadRequest)
    }

    // Get raw body for signature verification
    body := c.Body()

    // Verify webhook signature
    event, err := webhook.ConstructEvent(
        body,
        signature,
        os.Getenv("STRIPE_WEBHOOK_SECRET"),
    )
    if err != nil {
        log.Printf("Webhook signature verification failed: %v", err)
        return we.HandleError(c, fmt.Errorf("invalid signature"), fiber.StatusBadRequest)
    }

    // Parse payload
    var payload map[string]interface{}
    if err := json.Unmarshal(body, &payload); err != nil {
        log.Printf("Failed to parse webhook payload: %v", err)
        return we.HandleError(c, fmt.Errorf("invalid payload"), fiber.StatusBadRequest)
    }

    // Log webhook event
    log.Printf("Received webhook event: %s", event.Type)

    // Handle webhook asynchronously
    go func() {
        success, err := webhookService.HandleWebhook(payload, event)
        if err != nil {
            log.Printf("Error handling webhook %s: %v", event.Type, err)
        } else if !success {
            log.Printf("Webhook %s processed but returned false", event.Type)
        }
    }()

    return c.JSON(fiber.Map{
        "success": true,
        "message": "Webhook received",
    })
}


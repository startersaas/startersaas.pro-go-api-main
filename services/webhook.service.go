// services/webhook.service.go (updated)
package services

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os"
    "strconv"
    "time"

    "startersaas/startersaas-go-api/models"
    "github.com/stripe/stripe-go/v72"
    "go.mongodb.org/mongo-driver/bson"
)

type WebhookService struct{ BaseService }

func (ws *WebhookService) HandleWebhook(payload map[string]interface{}, event stripe.Event) (bool, error) {
    // Store webhook asynchronously
    go func() {
        webhook := &models.Webhook{
            Payload: payload,
            Type:    event.Type,
            Status:  "received",
        }
        if err := mgm.CollectionByName("webhook").Create(webhook); err != nil {
            log.Printf("Failed to store webhook: %v", err)
        }
    }()

    var err error
    switch event.Type {
    case "invoice.paid":
        err = ws.handlePaymentSuccessful(event)
    case "invoice.payment_failed":
        err = ws.handlePaymentFailed(event)
    case "customer.subscription.created", "customer.subscription.updated":
        err = ws.handleSubscriptionUpdated(event)
    default:
        log.Printf("Unhandled webhook type: %s", event.Type)
        return true, nil
    }

    if err != nil {
        log.Printf("Error handling webhook %s: %v", event.Type, err)
        return false, err
    }

    return true, nil
}

func (ws *WebhookService) handlePaymentSuccessful(event stripe.Event) error {
    ctx := context.Background()
    sCustomerID := event.Data.Object["customer"].(string)

    // Get account
    account, err := accountService.OneBy(bson.M{"stripeCustomerId": sCustomerID})
    if err != nil {
        return fmt.Errorf("failed to find account: %v", err)
    }

    // Reset payment failure flags
    updates := bson.M{
        "paymentFailed": false,
        "paymentFailedFirstAt": time.Time{},
        "paymentFailedSubscriptionEndsAt": time.Time{},
        "trialPeriodEndsAt": time.Time{},
    }

    if err := accountService.getCollection().UpdateOne(ctx, 
        bson.M{"_id": account.ID}, 
        bson.M{"$set": updates}); err != nil {
        return fmt.Errorf("failed to update account: %v", err)
    }

    // Send notifications
    user, err := userService.OneBy(bson.M{
        "accountId": account.ID,
        "accountOwner": true,
    })
    if err != nil {
        return fmt.Errorf("failed to find account owner: %v", err)
    }

    billingReason := event.Data.Object["billing_reason"].(string)
    switch billingReason {
    case "subscription_create":
        go ws.sendSubscriptionCreatedNotifications(user, account)
    case "subscription_update":
        go ws.sendSubscriptionUpdatedNotifications(user, account)
    case "subscription_cycle":
        go ws.sendPaymentSuccessfulNotifications(user, account)
    }

    return nil
}
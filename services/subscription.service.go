// services/subscription.service.go (updated)
package services

import (
    "context"
    "errors"
    "fmt"
    "log"
    "math"
    "os"
    "time"

    "startersaas/startersaas-go-api/models"
    "github.com/Kamva/mgm/v3/operator"
    "github.com/stripe/stripe-go/v72"
    "github.com/stripe/stripe-go/v72/customer"
    "github.com/stripe/stripe-go/v72/sub"
    "go.mongodb.org/mongo-driver/bson"
)

type SubscriptionService struct{ BaseService }

func (ss *SubscriptionService) CreateCustomer(userID interface{}) (*stripe.Customer, error) {
    ctx := context.Background()
    stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

    // Get user and account
    user, err := userService.ByID(userID)
    if err != nil {
        return nil, fmt.Errorf("failed to find user: %v", err)
    }

    account, err := accountService.ByID(user.AccountID)
    if err != nil {
        return nil, fmt.Errorf("failed to find account: %v", err)
    }

    // Create Stripe customer
    params := &stripe.CustomerParams{
        Name:  stripe.String(account.CompanyName),
        Email: stripe.String(user.Email),
        Address: &stripe.AddressParams{
            Line1:   stripe.String(account.CompanyBillingAddress),
            Country: stripe.String(account.CompanyCountry),
        },
        Metadata: map[string]string{
            "companyName":  account.CompanyName,
            "address":     account.CompanyBillingAddress,
            "vat":        account.CompanyVat,
            "subdomain":   account.Subdomain,
            "sdi":        account.CompanySdi,
            "phone":      account.CompanyPhone,
            "userName":   user.Name,
            "userSurname": user.Surname,
        },
    }

    sCustomer, err := customer.New(params)
    if err != nil {
        return nil, fmt.Errorf("failed to create Stripe customer: %v", err)
    }

    // Update account with Stripe customer ID
    account.StripeCustomerID = sCustomer.ID
    if err := accountService.getCollection().Update(account); err != nil {
        return nil, fmt.Errorf("failed to update account: %v", err)
    }

    return sCustomer, nil
}

func (ss *SubscriptionService) Subscribe(userID interface{}, planID string) (*stripe.Subscription, error) {
    ctx := context.Background()
    stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

    // Get user and account
    user, err := userService.ByID(userID)
    if err != nil {
        return nil, fmt.Errorf("failed to find user: %v", err)
    }

    account, err := accountService.ByID(user.AccountID)
    if err != nil {
        return nil, fmt.Errorf("failed to find account: %v", err)
    }

    // Create customer if needed
    if account.StripeCustomerID == "" {
        if _, err := ss.CreateCustomer(userID); err != nil {
            return nil, err
        }
        // Refresh account data
        account, _ = accountService.ByID(user.AccountID)
    }

    // Get Stripe customer with subscriptions
    customerParams := &stripe.CustomerParams{}
    customerParams.AddExpand("subscriptions")
    sCustomer, err := customer.Get(account.StripeCustomerID, customerParams)
    if err != nil {
        return nil, fmt.Errorf("failed to get Stripe customer: %v", err)
    }

    // Handle existing active subscription
    var subscription *stripe.Subscription
    for _, s := range sCustomer.Subscriptions.Data {
        if s.Status == "active" {
            // Update existing subscription
            params := &stripe.SubscriptionParams{
                CancelAtPeriodEnd: stripe.Bool(false),
                Plan:             stripe.String(planID),
                ProrationBehavior: stripe.String("always_invoice"),
                PaymentBehavior:  stripe.String("default_incomplete"),
                AutomaticTax: &stripe.SubscriptionAutomaticTaxParams{
                    Enabled: stripe.Bool(true),
                },
            }
            params.AddExpand("latest_invoice.payment_intent")
            
            subscription, err = sub.Update(s.ID, params)
            if err != nil {
                return nil, fmt.Errorf("failed to update subscription: %v", err)
            }
            return subscription, nil
        }
    }

    // Cancel any inactive subscriptions
    for _, s := range sCustomer.Subscriptions.Data {
        if s.Status != "active" {
            if _, err := sub.Cancel(s.ID, nil); err != nil {
                log.Printf("Warning: failed to cancel inactive subscription %s: %v", s.ID, err)
            }
        }
    }

    // Create new subscription
    params := &stripe.SubscriptionParams{
        Customer:        stripe.String(sCustomer.ID),
        Plan:           stripe.String(planID),
        PaymentBehavior: stripe.String("default_incomplete"),
        AutomaticTax: &stripe.SubscriptionAutomaticTaxParams{
            Enabled: stripe.Bool(true),
        },
    }
    params.AddExpand("latest_invoice.payment_intent")

    subscription, err = sub.New(params)
    if err != nil {
        return nil, fmt.Errorf("failed to create subscription: %v", err)
    }

    // Update account
    account.StripePlanID = planID
    account.SubscriptionExpiresAt = time.Unix(subscription.CurrentPeriodEnd, 0)
    if err := accountService.getCollection().Update(account); err != nil {
        log.Printf("Warning: failed to update account after subscription: %v", err)
    }

    return subscription, nil
}

func (ss *SubscriptionService) RunNotifyExpiringTrials() error {
    ctx := context.Background()
    
    // Find accounts with expiring trials
    accounts, err := accountService.FindBy(bson.M{
        "trialPeriodEndsAt": bson.M{
            operator.Lt: time.Now().AddDate(0, 0, 3),
            operator.Gt: time.Now(),
        },
    })
    if err != nil {
        return fmt.Errorf("failed to find expiring trials: %v", err)
    }

    // Send notifications
    for _, account := range accounts {
        user, err := userService.OneBy(bson.M{
            "accountId": account.ID,
            "accountOwner": true,
        })
        if err != nil {
            log.Printf("Warning: failed to find owner for account %s: %v", account.ID, err)
            continue
        }

        daysToExpire := int(math.Round(time.Until(account.TrialPeriodEndsAt).Hours() / 24))
        
        go emailService.SendNotificationEmail(
            user.Email,
            fmt.Sprintf("Trial expiring in %d days", daysToExpire),
            fmt.Sprintf("Your trial will expire in %d days. Please upgrade to continue using the service.", daysToExpire),
            user.Language,
        )
    }

    return nil
}
// models/account.model.go (updated)
package models

import (
    "time"
    "github.com/Kamva/mgm/v3"
    "github.com/devinterface/structomap"
)

type Account struct {
    mgm.DefaultModel                `bson:",inline"`
    Subdomain                       string    `json:"subdomain" bson:"subdomain"`
    CompanyName                     string    `json:"companyName" bson:"companyName"`
    CompanyVat                      string    `json:"companyVat" bson:"companyVat"`
    CompanyBillingAddress           string    `json:"companyBillingAddress" bson:"companyBillingAddress"`
    CompanySdi                      string    `json:"companySdi" bson:"companySdi"`
    CompanyPec                      string    `json:"companyPec" bson:"companyPec"`
    CompanyPhone                    string    `json:"companyPhone" bson:"companyPhone"`
    CompanyEmail                    string    `json:"companyEmail" bson:"companyEmail"`
    CompanyCountry                  string    `json:"companyCountry" bson:"companyCountry"`
    StripeCustomerID                string    `json:"stripeCustomerId" bson:"stripeCustomerId"`
    PaymentFailed                   bool      `json:"paymentFailed" bson:"paymentFailed"`
    PaymentFailedFirstAt            time.Time `json:"paymentFailedFirstAt" bson:"paymentFailedFirstAt"`
    PaymentFailedSubscriptionEndsAt time.Time `json:"paymentFailedSubscriptionEndsAt" bson:"paymentFailedSubscriptionEndsAt"`
    PrivacyAccepted                 bool      `json:"privacyAccepted" bson:"privacyAccepted"`
    MarketingAccepted               bool      `json:"marketingAccepted" bson:"marketingAccepted"`
    TrialPeriodEndsAt               time.Time `json:"trialPeriodEndsAt" bson:"trialPeriodEndsAt"`
    StripePlanID                    string    `json:"stripePlanId" bson:"stripePlanId"`
    SubscriptionExpiresAt           time.Time `json:"subscriptionExpiresAt" bson:"subscriptionExpiresAt"` // Fixed typo in json/bson tags
    PlanType                        string    `json:"planType" bson:"planType"`
    ManualPayment                   bool      `json:"manualPayment" bson:"manualPayment"` // Added to match Node.js model
}

func (account *Account) SubscriptionStatus() string {
    now := time.Now()
    
    // Check for active subscription first
    if !account.SubscriptionExpiresAt.IsZero() && account.SubscriptionExpiresAt.After(now) {
        return SubscriptionActive
    }
    
    // Check payment failed status
    if account.PaymentFailed {
        if !account.PaymentFailedSubscriptionEndsAt.IsZero() && account.PaymentFailedSubscriptionEndsAt.After(now) {
            return SubscriptionPaymentFailed
        }
        return SubscriptionDeactivated
    }
    
    // Check trial status
    if !account.TrialPeriodEndsAt.IsZero() {
        if account.TrialPeriodEndsAt.After(now) {
            return SubscriptionTrial
        }
        return SubscriptionDeactivated
    }
    
    return SubscriptionDeactivated
}


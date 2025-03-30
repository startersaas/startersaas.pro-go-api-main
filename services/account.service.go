// services/account.service.go (updated)
package services

import (
    "context"
    "time"
    "errors"
    
    "startersaas/startersaas-go-api/models"
    "github.com/Kamva/mgm/v3"
    "github.com/mitchellh/mapstructure"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type AccountService struct{ BaseService }

func (as *AccountService) getCollection() *mgm.Collection {
    return mgm.CollectionByName("account")
}

func (as *AccountService) ByID(id interface{}) (*models.Account, error) {
    account := &models.Account{}
    err := as.getCollection().FindByID(id, account)
    if err != nil {
        return nil, errors.New("account not found")
    }
    return account, nil
}

func (as *AccountService) OneBy(q bson.M) (*models.Account, error) {
    account := &models.Account{}
    err := as.getCollection().First(q, account)
    if err != nil {
        return nil, errors.New("account not found")
    }
    return account, nil
}

func (as *AccountService) Update(id interface{}, params interface{}) (*models.Account, error) {
    ctx := context.Background()
    account := &models.Account{}
    
    err := as.getCollection().FindByID(id, account)
    if err != nil {
        return nil, err
    }

    err = mapstructure.Decode(params, account)
    if err != nil {
        return nil, err
    }

    // Use FindOneAndUpdate to ensure atomicity
    opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
    err = as.getCollection().FindOneAndUpdate(
        ctx,
        bson.M{"_id": id},
        bson.M{"$set": params},
        account,
        opts,
    )

    return account, err
}

func (as *AccountService) Create(params interface{}) (*models.Account, error) {
    account := &models.Account{}
    err := mapstructure.Decode(params, account)
    if err != nil {
        return nil, err
    }

    // Set default values
    if account.PlanType == "" {
        account.PlanType = "pro" // Match Node.js default
    }

    err = as.getCollection().Create(account)
    return account, err
}

func (as *AccountService) Activate(user *models.User) error {
    // Create Stripe customer
    stripeCustomer, err := stripeService.CreateCustomer(user)
    if err != nil {
        return err
    }

    account, err := as.ByID(user.AccountID)
    if err != nil {
        return err
    }

    account.StripeCustomerID = stripeCustomer.ID
    return as.getCollection().Update(account)
}


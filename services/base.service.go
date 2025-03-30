// services/base.service.go (updated)
package services

import (
    "context"
    "time"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type BaseService struct{}

type PaginationParams struct {
    Page     int64
    PageSize int64
    Sort     bson.M
    Filter   bson.M
}

func (bs *BaseService) Paginate(coll *mgm.Collection, params PaginationParams) ([]interface{}, int64, error) {
    ctx := context.Background()

    // Calculate skip
    skip := (params.Page - 1) * params.PageSize

    // Setup options
    findOptions := options.Find().
        SetSkip(skip).
        SetLimit(params.PageSize)

    if params.Sort != nil {
        findOptions.SetSort(params.Sort)
    }

    // Execute query
    cursor, err := coll.Find(ctx, params.Filter, findOptions)
    if err != nil {
        return nil, 0, err
    }
    defer cursor.Close(ctx)

    // Get results
    var results []interface{}
    if err = cursor.All(ctx, &results); err != nil {
        return nil, 0, err
    }

    // Get total count
    total, err := coll.CountDocuments(ctx, params.Filter)
    if err != nil {
        return nil, 0, err
    }

    return results, total, nil
}

// Add shared service instances
var (
    accountService      = &AccountService{}
    userService        = &UserService{}
    authService        = &AuthService{}
    emailService       = &EmailService{}
    subscriptionService = &SubscriptionService{}
    stripeService      = &StripeService{}
)
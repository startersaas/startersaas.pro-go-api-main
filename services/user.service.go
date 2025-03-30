// services/user.service.go (updated)
package services

import (
    "context"
    "errors"
    "fmt"

    "startersaas/startersaas-go-api/models"
    "github.com/Kamva/mgm/v3"
    "github.com/google/uuid"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type UserService struct{ BaseService }

func (us *UserService) Create(params interface{}, accountID primitive.ObjectID) (*models.User, error) {
    ctx := context.Background()
    
    // Start transaction
    session, err := mgm.Coll(&models.User{}).Database().Client().StartSession()
    if err != nil {
        return nil, fmt.Errorf("failed to start session: %v", err)
    }
    defer session.EndSession(ctx)

    user := &models.User{}
    if err := mapstructure.Decode(params, user); err != nil {
        return nil, fmt.Errorf("failed to decode params: %v", err)
    }

    // Check email uniqueness
    existingUser := &models.User{}
    err = us.getCollection().First(bson.M{"email": user.Email}, existingUser)
    if existingUser.ID != primitive.NilObjectID {
        return nil, errors.New("email already exists")
    }

    // Generate SSO UUID
    ssoUUID, err := uuid.NewRandom()
    if err != nil {
        return nil, fmt.Errorf("failed to generate SSO: %v", err)
    }

    // Setup user data
    user.Sso = ssoUUID.String()
    user.AccountID = accountID
    user.Active = true
    user.Teams = []models.TeamInner{}
    
    // Handle password
    if user.Password != "" && user.Password != "justaplaceholder" {
        hash, err := hashPassword(user.Password)
        if err != nil {
            return nil, fmt.Errorf("failed to hash password: %v", err)
        }
        user.Password = hash
    } else {
        user.Password = "justaplaceholder"
    }

    if err := session.StartTransaction(); err != nil {
        return nil, fmt.Errorf("failed to start transaction: %v", err)
    }

    if err := us.getCollection().Create(user); err != nil {
        session.AbortTransaction(ctx)
        return nil, fmt.Errorf("failed to create user: %v", err)
    }

    if err := session.CommitTransaction(ctx); err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %v", err)
    }

    // Send welcome email asynchronously
    go emailService.SendActiveEmail(bson.M{"email": user.Email})

    return user, nil
}


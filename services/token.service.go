// services/token.service.go
package services

import (
	"context"
	"time"

	"startersaas/startersaas-go-api/models"
	"github.com/Kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// TokenService handles token operations
type TokenService struct{ BaseService }

// Get the MongoDB collection for tokens
func (ts *TokenService) getCollection() *mgm.Collection {
	return mgm.CollectionByName("token")
}

// Find tokens for a user
func (ts *TokenService) FindTokensForUser(userID, accountID primitive.ObjectID) ([]*models.Token, error) {
	ctx := context.Background()
	
	cursor, err := ts.getCollection().Find(ctx, bson.M{
		"userId":    userID,
		"accountId": accountID,
		"isActive":  true,
		"expiresAt": bson.M{"$gt": time.Now()},
	})
	
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	
	var tokens []*models.Token
	if err := cursor.All(ctx, &tokens); err != nil {
		return nil, err
	}
	
	return tokens, nil
}

// Find a token for a specific lead
func (ts *TokenService) FindTokenForLead(leadID, userID, accountID primitive.ObjectID) (*models.Token, error) {
	ctx := context.Background()
	token := &models.Token{}
	
	err := ts.getCollection().FindOne(ctx, bson.M{
		"leadId":    leadID,
		"userId":    userID,
		"accountId": accountID,
		"isActive":  true,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(token)
	
	if err != nil {
		return nil, err
	}
	
	return token, nil
}

// Deactivate a token
func (ts *TokenService) DeactivateToken(tokenID, userID, accountID primitive.ObjectID) (*models.Token, error) {
	ctx := context.Background()
	token := &models.Token{}
	
	// Find the token first
	err := ts.getCollection().FindOne(ctx, bson.M{
		"_id":       tokenID,
		"userId":    userID,
		"accountId": accountID,
	}).Decode(token)
	
	if err != nil {
		return nil, err
	}
	
	// Update token status
	token.IsActive = false
	
	if err := ts.getCollection().Update(token); err != nil {
		return nil, err
	}
	
	return token, nil
}

// Generate token for a lead
func (ts *TokenService) GenerateTokenForLead(leadID, userID, accountID primitive.ObjectID) (*models.Token, error) {
	ctx := context.Background()
	
	// Check if token already exists
	existingToken, err := ts.FindTokenForLead(leadID, userID, accountID)
	if err == nil && existingToken != nil {
		// If token exists but is expired or inactive, update it
		if !existingToken.IsActive || existingToken.ExpiresAt.Before(time.Now()) {
			existingToken.IsActive = true
			existingToken.ExpiresAt = time.Now().Add(30 * 24 * time.Hour)
			
			if err := ts.getCollection().Update(existingToken); err != nil {
				return nil, err
			}
			
			return existingToken, nil
		}
		
		// If token exists and is active, return it
		return existingToken, nil
	}
	
	// Otherwise create a new token
	token := models.GenerateToken(userID, leadID, accountID)
	
	if err := ts.getCollection().Create(token); err != nil {
		return nil, err
	}
	
	return token, nil
}


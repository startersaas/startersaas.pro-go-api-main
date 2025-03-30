// models/token.model.go
package models

import (
	"crypto/md5"
	"fmt"
	"time"

	"github.com/Kamva/mgm/v3"
	"github.com/devinterface/structomap"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Token struct {
	mgm.DefaultModel `bson:",inline"`
	Token            string             `json:"token" bson:"token"`
	UserID           primitive.ObjectID `json:"userId" bson:"userId"`
	LeadID           primitive.ObjectID `json:"leadId" bson:"leadId"`
	AccountID        primitive.ObjectID `json:"accountId" bson:"accountId"`
	ExpiresAt        time.Time          `json:"expiresAt" bson:"expiresAt"`
	IsActive         bool               `json:"isActive" bson:"isActive"`
	LastAccessed     time.Time          `json:"lastAccessed" bson:"lastAccessed"`
}

// GenerateToken creates a new token with MD5 hashing
func GenerateToken(userID, leadID, accountID primitive.ObjectID) *Token {
	// Generate hash data
	data := fmt.Sprintf("%s-%s-%s-%d", userID.Hex(), leadID.Hex(), accountID.Hex(), time.Now().UnixNano())
	
	// Create MD5 hash
	hash := md5.Sum([]byte(data))
	token := fmt.Sprintf("%x", hash)
	
	// Default expiration is 30 days from now
	expiryTime := time.Now().Add(30 * 24 * time.Hour)
	
	return &Token{
		Token:        token,
		UserID:       userID,
		LeadID:       leadID,
		AccountID:    accountID,
		ExpiresAt:    expiryTime,
		IsActive:     true,
		LastAccessed: time.Time{}, // Zero value for now
	}
}

// Serialize the Token object
func ShowTokenSerializer() *structomap.Serializer {
	return structomap.New().
		Pick("ID", "Token", "UserID", "LeadID", "AccountID", "ExpiresAt", "IsActive", 
			"LastAccessed", "CreatedAt", "UpdatedAt").
		PickFunc(func(t *Token) map[string]interface{} {
			return map[string]interface{}{
				"id": t.ID.Hex(),
			}
		})
}


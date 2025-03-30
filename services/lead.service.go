// services/lead.service.go
package services

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"startersaas/startersaas-go-api/models"
	"github.com/Kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// LeadService handles lead operations
type LeadService struct{ BaseService }

// Initialize random seed for mock data generation
func init() {
	rand.Seed(time.Now().UnixNano())
}

// Get the MongoDB collection for leads
func (ls *LeadService) getCollection() *mgm.Collection {
	return mgm.CollectionByName("lead")
}

// Find leads for a user based on tokens
func (ls *LeadService) FindLeadsForUser(userID, accountID primitive.ObjectID, limit int64) ([]*models.Lead, error) {
	ctx := context.Background()
	
	// Step 1: Find all tokens for this user
	tokenCollection := mgm.CollectionByName("token")
	tokenCursor, err := tokenCollection.Find(ctx, bson.M{
		"userId":    userID,
		"accountId": accountID,
		"isActive":  true,
		"expiresAt": bson.M{"$gt": time.Now()},
	})
	
	if err != nil {
		return nil, err
	}
	defer tokenCursor.Close(ctx)
	
	var tokens []*models.Token
	if err := tokenCursor.All(ctx, &tokens); err != nil {
		return nil, err
	}
	
	// Step 2: Extract lead IDs from tokens
	if len(tokens) == 0 {
		return []*models.Lead{}, nil
	}
	
	var leadIDs []primitive.ObjectID
	for _, token := range tokens {
		leadIDs = append(leadIDs, token.LeadID)
	}
	
	// Step 3: Find leads by IDs
	opts := options.Find().SetLimit(limit)
	leadCursor, err := ls.getCollection().Find(ctx, bson.M{
		"_id": bson.M{"$in": leadIDs},
	}, opts)
	
	if err != nil {
		return nil, err
	}
	defer leadCursor.Close(ctx)
	
	var leads []*models.Lead
	if err := leadCursor.All(ctx, &leads); err != nil {
		return nil, err
	}
	
	return leads, nil
}

// Generate leads for a user
func (ls *LeadService) GenerateLeads(userID, accountID primitive.ObjectID, count int64) ([]*models.Lead, error) {
	// Limit to max 10 records
	if count > 10 {
		count = 10
	}
	
	ctx := context.Background()
	
	// Step 1: Find tokens already assigned to this user
	tokenCollection := mgm.CollectionByName("token")
	tokenCursor, err := tokenCollection.Find(ctx, bson.M{
		"userId":    userID,
		"accountId": accountID,
	})
	
	if err != nil {
		return nil, err
	}
	defer tokenCursor.Close(ctx)
	
	var tokens []*models.Token
	if err := tokenCursor.All(ctx, &tokens); err != nil {
		return nil, err
	}
	
	// Extract lead IDs that are already assigned
	var assignedLeadIDs []primitive.ObjectID
	for _, token := range tokens {
		assignedLeadIDs = append(assignedLeadIDs, token.LeadID)
	}
	
	// Step 2: Find unassigned leads
	var filter bson.M
	if len(assignedLeadIDs) > 0 {
		filter = bson.M{"_id": bson.M{"$nin": assignedLeadIDs}}
	} else {
		filter = bson.M{}
	}
	
	opts := options.Find().SetLimit(count)
	leadCursor, err := ls.getCollection().Find(ctx, filter, opts)
	
	if err != nil {
		return nil, err
	}
	defer leadCursor.Close(ctx)
	
	var leads []*models.Lead
	if err := leadCursor.All(ctx, &leads); err != nil {
		return nil, err
	}
	
	// Step 3: Create tokens for each lead
	tokenService := &TokenService{}
	for _, lead := range leads {
		token := models.GenerateToken(userID, lead.ID, accountID)
		if err := tokenCollection.Create(token); err != nil {
			// Log error but continue
			fmt.Printf("Failed to create token for lead %s: %v\n", lead.ID.Hex(), err)
		}
	}
	
	return leads, nil
}

// Generate trial leads (mock data)
func (ls *LeadService) GenerateTrialLeads(userID, accountID primitive.ObjectID, count int64) ([]*models.Lead, error) {
	// Always limit trial leads to 3
	if count > 3 {
		count = 3
	}
	
	// Create mock leads
	var leads []*models.Lead
	
	for i := int64(0); i < count; i++ {
		// Generate a mock lead
		lead := ls.createMockLead()
		
		// Save the lead
		if err := ls.getCollection().Create(lead); err != nil {
			return nil, err
		}
		
		leads = append(leads, lead)
		
		// Create token for this lead
		tokenCollection := mgm.CollectionByName("token")
		token := models.GenerateToken(userID, lead.ID, accountID)
		if err := tokenCollection.Create(token); err != nil {
			// Log error but continue
			fmt.Printf("Failed to create token for trial lead %s: %v\n", lead.ID.Hex(), err)
		}
	}
	
	return leads, nil
}

// Get a lead by ID with permission check
func (ls *LeadService) GetLeadByID(leadID, userID, accountID primitive.ObjectID) (*models.Lead, error) {
	ctx := context.Background()
	
	// Step 1: Check if user has access to this lead via a token
	tokenCollection := mgm.CollectionByName("token")
	token := &models.Token{}
	
	err := tokenCollection.FindOne(ctx, bson.M{
		"leadId":    leadID,
		"userId":    userID,
		"accountId": accountID,
		"isActive":  true,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(token)
	
	if err != nil {
		return nil, errors.New("lead not found or access denied")
	}
	
	// Step 2: Update last accessed time
	token.LastAccessed = time.Now()
	if err := tokenCollection.Update(token); err != nil {
		// Log but don't fail the operation
		fmt.Printf("Failed to update token last accessed time: %v\n", err)
	}
	
	// Step 3: Get the lead
	lead := &models.Lead{}
	if err := ls.getCollection().FindByID(leadID, lead); err != nil {
		return nil, err
	}
	
	return lead, nil
}

// Notify subscribers of new leads
func (ls *LeadService) NotifySubscribersOfNewLeads() error {
	ctx := context.Background()
	
	// Step 1: Get all users
	userCollection := mgm.CollectionByName("user")
	userCursor, err := userCollection.Find(ctx, bson.M{})
	
	if err != nil {
		return err
	}
	defer userCursor.Close(ctx)
	
	var users []*models.User
	if err := userCursor.All(ctx, &users); err != nil {
		return err
	}
	
	// Step 2: Check each user's subscription status
	accountService := &AccountService{}
	emailService := &EmailService{}
	
	for _, user := range users {
		// Check if user has active subscription
		account, err := accountService.ByID(user.AccountID)
		if err != nil {
			fmt.Printf("Error checking account for user %s: %v\n", user.ID.Hex(), err)
			continue
		}
		
		if account.SubscriptionStatus() == models.SubscriptionActive {
			// Check for new leads in the last 24 hours
			oneDayAgo := time.Now().Add(-24 * time.Hour)
			
			tokenCollection := mgm.CollectionByName("token")
			tokenCursor, err := tokenCollection.Find(ctx, bson.M{
				"userId":    user.ID,
				"createdAt": bson.M{"$gt": oneDayAgo},
				"isActive":  true,
			})
			
			if err != nil {
				fmt.Printf("Error finding tokens for user %s: %v\n", user.ID.Hex(), err)
				continue
			}
			
			var tokens []*models.Token
			if err := tokenCursor.All(ctx, &tokens); err != nil {
				tokenCursor.Close(ctx)
				fmt.Printf("Error processing tokens for user %s: %v\n", user.ID.Hex(), err)
				continue
			}
			tokenCursor.Close(ctx)
			
			if len(tokens) > 0 {
				// Send email notification
				subject := fmt.Sprintf("You have %d new leads", len(tokens))
				message := fmt.Sprintf("You have %d new leads available in your account. Log in to view them.", len(tokens))
				
				if err := emailService.SendNotificationEmail(user.Email, subject, message, user.Language); err != nil {
					fmt.Printf("Error sending notification to user %s: %v\n", user.ID.Hex(), err)
				}
			}
		}
	}
	
	return nil
}

// Helper function to create a mock lead
func (ls *LeadService) createMockLead() *models.Lead {
	// Random cities
	cities := []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix", "Philadelphia", "San Antonio", "San Diego", "Dallas", "San Jose"}
	
	// Random states
	states := []string{"NY", "CA", "IL", "TX", "AZ", "PA", "TX", "CA", "TX", "CA"}
	
	// Random property types
	propertyTypes := []string{"Single Family", "Condo", "Townhouse", "Multi-Family"}
	
	// Select random city/state
	idx := rand.Intn(len(cities))
	city := cities[idx]
	state := states[idx]
	
	// Generate random price
	price := float64(150000 + rand.Intn(1350000))
	
	// Generate random bedrooms and bathrooms
	beds := float64(1 + rand.Intn(5))
	baths := float64(1 + rand.Intn(3))
	
	// Create mock lead
		return &models.Lead{
		ListingID:    fmt.Sprintf("TRIAL-%s", randomString(8)),
		Status:       "Active",
		PropertyType: propertyTypes[rand.Intn(len(propertyTypes))],
		Price:        price,
		OriginalPrice: price * (1 + float64(rand.Intn(10))/100),
		Address: models.Address{
			Street:  fmt.Sprintf("%d %s St", 100+rand.Intn(9900), randomString(6)),
			City:    city,
			State:   state,
			ZipCode: fmt.Sprintf("%d", 10000+rand.Intn(90000)),
			County:  "Sample County",
		},
		Bedrooms:    beds,
		Bathrooms:   baths,
		SquareFeet:  float64(800 + rand.Intn(3200)),
		YearBuilt:   1960 + rand.Intn(60),
		Description: "TRIAL ACCOUNT: This is a mock listing for demonstration purposes only.",
		Features: models.PropertyFeatures{
			HasGarage:    rand.Intn(2) == 1,
			GarageSpaces: rand.Intn(3),
			HasPool:      rand.Intn(2) == 1,
			Cooling:      "Central",
			Heating:      "Forced Air",
		},
		ListedDate:  time.Now().AddDate(0, 0, -rand.Intn(30)),
		LeadQuality: 3 + rand.Intn(6),
		Notes:       "This is a trial lead and does not represent a real property.",
		LeadSource:  "Trial Account",
	}
}

// Helper to generate random string
func randomString(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}



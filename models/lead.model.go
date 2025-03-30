// -----------------------------------------------------------------------------
// models/lead.model.go
// -----------------------------------------------------------------------------
package models

import (
	"time"

	"github.com/Kamva/mgm/v3"
	"github.com/devinterface/structomap"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Photo represents an image related to a property
type Photo struct {
	URL         string `json:"url" bson:"url"`
	Description string `json:"description" bson:"description"`
	Order       int    `json:"order" bson:"order"`
}

// Document represents a file related to a property
type Document struct {
	Type string `json:"type" bson:"type"`
	URL  string `json:"url" bson:"url"`
}

// PreviousTransaction represents a past sale or refinance
type PreviousTransaction struct {
	Date  time.Time `json:"date" bson:"date"`
	Price float64   `json:"price" bson:"price"`
	Type  string    `json:"type" bson:"type"`
}

// Address represents a property location
type Address struct {
	Street      string  `json:"street" bson:"street"`
	Unit        string  `json:"unit" bson:"unit"`
	City        string  `json:"city" bson:"city"`
	State       string  `json:"state" bson:"state"`
	ZipCode     string  `json:"zipCode" bson:"zipCode"`
	County      string  `json:"county" bson:"county"`
	Neighborhood string  `json:"neighborhood" bson:"neighborhood"`
	Latitude    float64 `json:"latitude" bson:"latitude"`
	Longitude   float64 `json:"longitude" bson:"longitude"`
}

// PropertyFeatures represents detailed features of a property
type PropertyFeatures struct {
	HasGarage     bool     `json:"hasGarage" bson:"hasGarage"`
	GarageSpaces  int      `json:"garageSpaces" bson:"garageSpaces"`
	HasPool       bool     `json:"hasPool" bson:"hasPool"`
	HasSpa        bool     `json:"hasSpa" bson:"hasSpa"`
	HasFireplace  bool     `json:"hasFireplace" bson:"hasFireplace"`
	HasBasement   bool     `json:"hasBasement" bson:"hasBasement"`
	Cooling       string   `json:"cooling" bson:"cooling"`
	Heating       string   `json:"heating" bson:"heating"`
	Appliances    []string `json:"appliances" bson:"appliances"`
	FlooringTypes []string `json:"flooringTypes" bson:"flooringTypes"`
	Construction  string   `json:"construction" bson:"construction"`
	Roof          string   `json:"roof" bson:"roof"`
	Waterfront    bool     `json:"waterfront" bson:"waterfront"`
	View          string   `json:"view" bson:"view"`
}

// HOA represents homeowner association details
type HOA struct {
	FeeAmount float64 `json:"feeAmount" bson:"feeAmount"`
	Frequency string  `json:"frequency" bson:"frequency"`
}

// AgentInfo represents listing agent details
type AgentInfo struct {
	Name          string `json:"name" bson:"name"`
	Email         string `json:"email" bson:"email"`
	Phone         string `json:"phone" bson:"phone"`
	Office        string `json:"office" bson:"office"`
	LicenseNumber string `json:"licenseNumber" bson:"licenseNumber"`
}

// SchoolInfo represents nearby school information
type SchoolInfo struct {
	Elementary string `json:"elementary" bson:"elementary"`
	Middle     string `json:"middle" bson:"middle"`
	High       string `json:"high" bson:"high"`
	District   string `json:"district" bson:"district"`
}

// Lead represents a comprehensive MLS-style property lead
type Lead struct {
	mgm.DefaultModel     `bson:",inline"`
	ListingID           string                `json:"listingId" bson:"listingId"`
	Status              string                `json:"status" bson:"status"`
	PropertyType        string                `json:"propertyType" bson:"propertyType"`
	Price               float64               `json:"price" bson:"price"`
	OriginalPrice       float64               `json:"originalPrice" bson:"originalPrice"`
	Address             Address               `json:"address" bson:"address"`
	Bedrooms            float64               `json:"bedrooms" bson:"bedrooms"`
	Bathrooms           float64               `json:"bathrooms" bson:"bathrooms"`
	HalfBaths           float64               `json:"halfBaths" bson:"halfBaths"`
	SquareFeet          float64               `json:"squareFeet" bson:"squareFeet"`
	LotSize             float64               `json:"lotSize" bson:"lotSize"`
	YearBuilt           int                   `json:"yearBuilt" bson:"yearBuilt"`
	Stories             float64               `json:"stories" bson:"stories"`
	Features            PropertyFeatures      `json:"features" bson:"features"`
	TaxAssessment       float64               `json:"taxAssessment" bson:"taxAssessment"`
	TaxYear             int                   `json:"taxYear" bson:"taxYear"`
	HOA                 HOA                   `json:"hoa" bson:"hoa"`
	DaysOnMarket        int                   `json:"daysOnMarket" bson:"daysOnMarket"`
	CloseDate           time.Time             `json:"closeDate" bson:"closeDate"`
	ClosePrice          float64               `json:"closePrice" bson:"closePrice"`
	ListedDate          time.Time             `json:"listedDate" bson:"listedDate"`
	Description         string                `json:"description" bson:"description"`
	Remarks             string                `json:"remarks" bson:"remarks"`
	ShowingInstructions string                `json:"showingInstructions" bson:"showingInstructions"`
	LockboxLocation     string                `json:"lockboxLocation" bson:"lockboxLocation"`
	VirtualTourURL      string                `json:"virtualTourUrl" bson:"virtualTourUrl"`
	ListingAgent        AgentInfo             `json:"listingAgent" bson:"listingAgent"`
	CoListingAgent      AgentInfo             `json:"coListingAgent" bson:"coListingAgent"`
	Schools             SchoolInfo            `json:"schools" bson:"schools"`
	Photos              []Photo               `json:"photos" bson:"photos"`
	FloorPlans          []string              `json:"floorPlans" bson:"floorPlans"`
	Documents           []Document            `json:"documents" bson:"documents"`
	OwnerName           string                `json:"ownerName" bson:"ownerName"`
	OwnerPhone          string                `json:"ownerPhone" bson:"ownerPhone"`
	OwnerEmail          string                `json:"ownerEmail" bson:"ownerEmail"`
	PreviousTransactions []PreviousTransaction `json:"previousTransactions" bson:"previousTransactions"`
	LeadQuality         int                   `json:"leadQuality" bson:"leadQuality"`
	Notes               string                `json:"notes" bson:"notes"`
	AssignedToUserID    primitive.ObjectID    `json:"assignedToUserId" bson:"assignedToUserId"`
	LeadSource          string                `json:"leadSource" bson:"leadSource"`
	LastUpdated         time.Time             `json:"lastUpdated" bson:"lastUpdated"`
}

// Serialize the Lead object
func ShowLeadSerializer() *structomap.Serializer {
	return structomap.New().
		Pick("ID", "ListingID", "Status", "PropertyType", "Price", "Address", 
			"Bedrooms", "Bathrooms", "SquareFeet", "YearBuilt", "Description", 
			"Photos", "LeadQuality", "Notes", "LeadSource", "CreatedAt", "UpdatedAt").
		PickFunc(func(l *Lead) map[string]interface{} {
			return map[string]interface{}{
				"id": l.ID.Hex(),
			}
		})
}


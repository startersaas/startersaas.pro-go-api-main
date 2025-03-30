// models/workspace.model.go
package models

import (
	"time"

	"github.com/Kamva/mgm/v3"
	"github.com/devinterface/structomap"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Workspace struct {
	mgm.DefaultModel `bson:",inline"`
	Name             string             `json:"name" bson:"name"`
	Description      string             `json:"description" bson:"description"`
	FilePath         string             `json:"filePath" bson:"filePath"`
	FileType         string             `json:"fileType" bson:"fileType"`
	FileSize         int64              `json:"fileSize" bson:"fileSize"`
	Metadata         map[string]interface{} `json:"metadata" bson:"metadata"`
	IsPublic         bool               `json:"isPublic" bson:"isPublic"`
	AccountID        primitive.ObjectID `json:"accountId" bson:"accountId"`
	UserID           primitive.ObjectID `json:"userId" bson:"userId"`
	Teams            []TeamInner        `json:"teams" bson:"teams"`
	LastAccessed     time.Time          `json:"lastAccessed" bson:"lastAccessed"`
}

// Serialize the Workspace object
func ShowWorkspaceSerializer() *structomap.Serializer {
	return structomap.New().
		Pick("ID", "Name", "Description", "FileType", "FileSize", "Metadata", 
			"IsPublic", "AccountID", "UserID", "Teams", "LastAccessed", "CreatedAt", "UpdatedAt").
		PickFunc(func(w *Workspace) map[string]interface{} {
			return map[string]interface{}{
				"id": w.ID.Hex(),
			}
		})
}


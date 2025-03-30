// services/workspace.service.go
package services

import (
	"context"
	"errors"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"startersaas/startersaas-go-api/models"
	"github.com/Kamva/mgm/v3"
	"github.com/mitchellh/mapstructure"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// WorkspaceService handles workspace operations
type WorkspaceService struct{ BaseService }

// Get the MongoDB collection for workspaces
func (ws *WorkspaceService) getCollection() *mgm.Collection {
	return mgm.CollectionByName("workspace")
}

// Find workspaces for a user
func (ws *WorkspaceService) FindForUser(userID, accountID primitive.ObjectID) ([]*models.Workspace, error) {
	ctx := context.Background()
	cursor, err := ws.getCollection().Find(ctx, bson.M{
		"$or": []bson.M{
			{"userId": userID},
			{"teams._id": bson.M{"$in": []primitive.ObjectID{userID}}},
		},
		"accountId": accountID,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var workspaces []*models.Workspace
	if err := cursor.All(ctx, &workspaces); err != nil {
		return nil, err
	}

	return workspaces, nil
}

// Find a workspace by ID
func (ws *WorkspaceService) FindByID(id, userID, accountID primitive.ObjectID) (*models.Workspace, error) {
	ctx := context.Background()
	workspace := &models.Workspace{}

	err := ws.getCollection().FindOne(ctx, bson.M{
		"_id": id,
		"$or": []bson.M{
			{"userId": userID},
			{"teams._id": bson.M{"$in": []primitive.ObjectID{userID}}},
			{"isPublic": true},
		},
		"accountId": accountID,
	}).Decode(workspace)

	if err != nil {
		return nil, err
	}

	// Update last accessed time
	workspace.LastAccessed = time.Now()
	if err := ws.getCollection().Update(workspace); err != nil {
		// Log but don't fail the operation
		println("Failed to update last accessed time:", err.Error())
	}

	return workspace, nil
}

// Create a new workspace
func (ws *WorkspaceService) Create(params interface{}, userID, accountID primitive.ObjectID) (*models.Workspace, error) {
	workspace := &models.Workspace{}
	if err := mapstructure.Decode(params, workspace); err != nil {
		return nil, err
	}

	// Set required fields
	workspace.UserID = userID
	workspace.AccountID = accountID
	workspace.LastAccessed = time.Now()

	if err := ws.getCollection().Create(workspace); err != nil {
		return nil, err
	}

	return workspace, nil
}

// Update a workspace
func (ws *WorkspaceService) Update(id, userID, accountID primitive.ObjectID, params interface{}) (*models.Workspace, error) {
	ctx := context.Background()
	workspace := &models.Workspace{}

	// Find the workspace first to confirm ownership
	err := ws.getCollection().FindOne(ctx, bson.M{
		"_id":       id,
		"userId":    userID,
		"accountId": accountID,
	}).Decode(workspace)

	if err != nil {
		return nil, err
	}

	// Update workspace fields
	if err := mapstructure.Decode(params, workspace); err != nil {
		return nil, err
	}

	if err := ws.getCollection().Update(workspace); err != nil {
		return nil, err
	}

	return workspace, nil
}

// Delete a workspace
func (ws *WorkspaceService) Delete(id, userID, accountID primitive.ObjectID) error {
	ctx := context.Background()
	workspace := &models.Workspace{}

	// Find the workspace first to confirm ownership
	err := ws.getCollection().FindOne(ctx, bson.M{
		"_id":       id,
		"userId":    userID,
		"accountId": accountID,
	}).Decode(workspace)

	if err != nil {
		return err
	}

	return ws.getCollection().Delete(workspace)
}

// Get workspace file path
func (ws *WorkspaceService) GetWorkspacePath(name string) string {
	workspacesDir := os.Getenv("WORKSPACES_DIRECTORY")
	if workspacesDir == "" {
		workspacesDir = filepath.Join(".", "workspaces")
	}
	return filepath.Join(workspacesDir, name)
}

// Check if workspace file exists
func (ws *WorkspaceService) WorkspaceExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return err == nil
}

// Validate workspace filename to prevent directory traversal
func (ws *WorkspaceService) IsValidWorkspaceName(name string) bool {
	// Only allow alphanumeric characters, hyphens, underscores, and certain extensions
	validNameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+\.(pdf|txt|csv|json|xml|zip|tar|gz|xlsx|docx|png|jpg|jpeg|svg)$`)
	return validNameRegex.MatchString(name) && !strings.Contains(name, "..")
}

// Get content type for file
func (ws *WorkspaceService) GetContentType(filename string) string {
	extension := strings.ToLower(filepath.Ext(filename))
	contentTypes := map[string]string{
		".pdf":  "application/pdf",
		".txt":  "text/plain",
		".csv":  "text/csv",
		".json": "application/json",
		".xml":  "application/xml",
		".zip":  "application/zip",
		".tar":  "application/x-tar",
		".gz":   "application/gzip",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".svg":  "image/svg+xml",
	}

	if contentType, ok := contentTypes[extension]; ok {
		return contentType
	}
	return "application/octet-stream"
}


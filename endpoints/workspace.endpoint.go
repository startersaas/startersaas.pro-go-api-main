// endpoints/workspace.endpoint.go
package endpoints

import (
	"errors"
	"fmt"
	"io/ioutil"
	"mime/multipart"
	"os"
	"path/filepath"

	"startersaas/startersaas-go-api/models"
	"startersaas/startersaas-go-api/services"
	"github.com/gofiber/fiber/v2"
	"github.com/gookit/validate"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WorkspaceEndpoint struct {
	BaseEndpoint
	workspaceService services.WorkspaceService
}

type CreateWorkspaceRequest struct {
	Name        string                 `json:"name" validate:"required"`
	Description string                 `json:"description" validate:"omitempty"`
	FilePath    string                 `json:"filePath" validate:"omitempty"`
	FileType    string                 `json:"fileType" validate:"omitempty"`
	FileSize    int64                  `json:"fileSize" validate:"omitempty"`
	Metadata    map[string]interface{} `json:"metadata" validate:"omitempty"`
	IsPublic    bool                   `json:"isPublic" validate:"omitempty"`
	Teams       []models.TeamInner     `json:"teams" validate:"omitempty"`
}

type UpdateWorkspaceRequest struct {
	Name        string                 `json:"name" validate:"omitempty"`
	Description string                 `json:"description" validate:"omitempty"`
	FilePath    string                 `json:"filePath" validate:"omitempty"`
	FileType    string                 `json:"fileType" validate:"omitempty"`
	FileSize    int64                  `json:"fileSize" validate:"omitempty"`
	Metadata    map[string]interface{} `json:"metadata" validate:"omitempty"`
	IsPublic    bool                   `json:"isPublic" validate:"omitempty"`
	Teams       []models.TeamInner     `json:"teams" validate:"omitempty"`
}

// Index lists all workspaces for the current user
func (we *WorkspaceEndpoint) Index(c *fiber.Ctx) error {
	user, err := we.CurrentUser(c)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusUnauthorized)
	}

	workspaces, err := we.workspaceService.FindForUser(user.ID, user.AccountID)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusInternalServerError)
	}

	var result []map[string]interface{}
	for _, workspace := range workspaces {
		result = append(result, models.ShowWorkspaceSerializer().Transform(workspace))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// ByID returns a specific workspace
func (we *WorkspaceEndpoint) ByID(c *fiber.Ctx) error {
	// Validate ID
	workspaceID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return we.HandleError(c, errors.New("invalid workspace ID"), fiber.StatusBadRequest)
	}

	// Get current user
	user, err := we.CurrentUser(c)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusUnauthorized)
	}

	// Get workspace
	workspace, err := we.workspaceService.FindByID(workspaceID, user.ID, user.AccountID)
	if err != nil {
		return we.HandleError(c, errors.New("workspace not found or access denied"), fiber.StatusNotFound)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    models.ShowWorkspaceSerializer().Transform(workspace),
	})
}

// Create adds a new workspace
func (we *WorkspaceEndpoint) Create(c *fiber.Ctx) error {
	user, err := we.CurrentUser(c)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusUnauthorized)
	}

	var input CreateWorkspaceRequest
	if err := c.BodyParser(&input); err != nil {
		return we.HandleError(c, err, fiber.StatusBadRequest)
	}

	// Validate input
	if err := validate.Struct(input); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  err,
		})
	}

	// Create workspace
	workspace, err := we.workspaceService.Create(input, user.ID, user.AccountID)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    models.ShowWorkspaceSerializer().Transform(workspace),
	})
}

// Update modifies an existing workspace
func (we *WorkspaceEndpoint) Update(c *fiber.Ctx) error {
	// Validate ID
	workspaceID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return we.HandleError(c, errors.New("invalid workspace ID"), fiber.StatusBadRequest)
	}

	// Get current user
	user, err := we.CurrentUser(c)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusUnauthorized)
	}

	var input UpdateWorkspaceRequest
	if err := c.BodyParser(&input); err != nil {
		return we.HandleError(c, err, fiber.StatusBadRequest)
	}

	// Validate input
	if err := validate.Struct(input); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  err,
		})
	}

	// Update workspace
	workspace, err := we.workspaceService.Update(workspaceID, user.ID, user.AccountID, input)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    models.ShowWorkspaceSerializer().Transform(workspace),
	})
}

// Delete removes a workspace
func (we *WorkspaceEndpoint) Delete(c *fiber.Ctx) error {
	// Validate ID
	workspaceID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return we.HandleError(c, errors.New("invalid workspace ID"), fiber.StatusBadRequest)
	}

	// Get current user
	user, err := we.CurrentUser(c)
	if err != nil {
		return we.HandleError(c, err, fiber.StatusUnauthorized)
	}

	// Delete workspace
	if err := we.workspaceService.Delete(workspaceID, user.ID, user.AccountID); err != nil {
		return we.HandleError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Workspace deleted successfully",
	})
}

// GetWorkspace downloads a workspace file
func (we *WorkspaceEndpoint) GetWorkspace(c *fiber.Ctx) error {
	// Get workspace name from params
	workspaceName := c.Params("name")

	// Validate workspace name
	if !we.workspaceService.IsValidWorkspaceName(workspaceName) {
		return we.HandleError(c, errors.New("invalid workspace name"), fiber.StatusBadRequest)
	}

	// Get file path
	filePath := we.workspaceService.GetWorkspacePath(workspaceName)

	// Check if file exists
	if !we.workspaceService.WorkspaceExists(filePath) {
		return we.HandleError(c, errors.New("workspace file not found"), fiber.StatusNotFound)
	}

	// Set content type
	contentType := we.workspaceService.GetContentType(workspaceName)
	c.Set("Content-Type", contentType)
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, workspaceName))

	// Send file
	return c.SendFile(filePath)
}





// endpoints/public.endpoint.go
package endpoints

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type PublicEndpoint struct {
	BaseEndpoint
}

type FileInfo struct {
	Name         string      `json:"name"`
	Path         string      `json:"path"`
	Type         string      `json:"type"`
	Size         int64       `json:"size"`
	ModifiedTime time.Time   `json:"modifiedTime"`
	CreatedTime  time.Time   `json:"createdTime"`
	Extension    string      `json:"extension,omitempty"`
	Children     []*FileInfo `json:"children,omitempty"`
}

// GetAllResources returns information about all resources
func (pe *PublicEndpoint) GetAllResources(c *fiber.Ctx) error {
	// Get resources directory from env
	resourcesDir := os.Getenv("PUBLIC_RESOURCES_DIRECTORY")
	if resourcesDir == "" {
		resourcesDir = "public-resources"
	}

	// Ensure directory exists
	if err := os.MkdirAll(resourcesDir, 0755); err != nil {
		return pe.HandleError(c, errors.New("failed to create resources directory"), fiber.StatusInternalServerError)
	}

	// Process directory
	resources, err := pe.processDirectory(resourcesDir, "")
	if err != nil {
		return pe.HandleError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    resources,
	})
}

// GetResourceByName returns information about a specific resource
func (pe *PublicEndpoint) GetResourceByName(c *fiber.Ctx) error {
	resourceName := c.Params("name")

	// Validate resource path for security
	if !pe.isValidResourcePath(resourceName) {
		return pe.HandleError(c, errors.New("invalid resource path"), fiber.StatusBadRequest)
	}

	// Get resources directory from env
	resourcesDir := os.Getenv("PUBLIC_RESOURCES_DIRECTORY")
	if resourcesDir == "" {
		resourcesDir = "public-resources"
	}

	resourcePath := filepath.Join(resourcesDir, resourceName)

	// Get file/directory info
	info, err := os.Stat(resourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return pe.HandleError(c, errors.New("resource not found"), fiber.StatusNotFound)
		}
		return pe.HandleError(c, err, fiber.StatusInternalServerError)
	}

	var result *FileInfo
	if info.IsDir() {
		// Process directory
		children, err := pe.processDirectory(resourcePath, resourceName)
		if err != nil {
			return pe.HandleError(c, err, fiber.StatusInternalServerError)
		}

		// Calculate directory size
		var size int64
		for _, child := range children {
			size += child.Size
		}

		result = &FileInfo{
			Name:         info.Name(),
			Path:         resourceName,
			Type:         "directory",
			Size:         size,
			ModifiedTime: info.ModTime(),
			CreatedTime:  statCreatedTime(info),
			Children:     children,
		}
	} else {
		// Process file
		result = &FileInfo{
			Name:         info.Name(),
			Path:         resourceName,
			Type:         "file",
			Size:         info.Size(),
			ModifiedTime: info.ModTime(),
			CreatedTime:  statCreatedTime(info),
			Extension:    strings.ToLower(filepath.Ext(info.Name())),
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// Helper function to process a directory
func (pe *PublicEndpoint) processDirectory(dirPath, basePath string) ([]*FileInfo, error) {
	var result []*FileInfo

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		entryName := entry.Name()
		relativePath := filepath.Join(basePath, entryName)
		fullPath := filepath.Join(dirPath, entryName)

		info, err := entry.Info()
		if err != nil {
			// Log but continue
			println("Error getting file info:", err.Error())
			continue
		}

		if entry.IsDir() {
			// Process directory
			children, err := pe.processDirectory(fullPath, relativePath)
			if err != nil {
				// Log but continue
				println("Error processing subdirectory:", err.Error())
				continue
			}

			// Calculate directory size
			var size int64
			for _, child := range children {
				size += child.Size
			}

			result = append(result, &FileInfo{
				Name:         entryName,
				Path:         relativePath,
				Type:         "directory",
				Size:         size,
				ModifiedTime: info.ModTime(),
				CreatedTime:  statCreatedTime(info),
				Children:     children,
			})
		} else {
			// Process file
			result = append(result, &FileInfo{
				Name:         entryName,
				Path:         relativePath,
				Type:         "file",
				Size:         info.Size(),
				ModifiedTime: info.ModTime(),
				CreatedTime:  statCreatedTime(info),
				Extension:    strings.ToLower(filepath.Ext(entryName)),
			})
		}
	}

	// Sort: directories first, then files, both alphabetically
	pe.sortFileInfo(result)

	return result, nil
}

// Helper function to get creation time from file info
func statCreatedTime(info fs.FileInfo) time.Time {
	// Try to get birth time if available
	// This is OS-dependent; on some systems it may return zero time
	return info.ModTime() // Fallback to mod time
}

// Helper function to validate resource path for security
func (pe *PublicEndpoint) isValidResourcePath(resourcePath string) bool {
	// This regex allows alphanumeric, underscores, hyphens, and forward slashes (for subdirectories)
	// but blocks paths with '..' which could be used for traversal
	validPathRegex := regexp.MustCompile(`^[a-zA-Z0-9_\-\/]+$`)
	return validPathRegex.MatchString(resourcePath) && !strings.Contains(resourcePath, "..")
}

// Helper function to sort file info
// Continuing endpoints/public.endpoint.go

// Helper function to sort file info
func (pe *PublicEndpoint) sortFileInfo(files []*FileInfo) {
	// Sort by type first (directories first), then by name
	for i := 0; i < len(files); i++ {
		for j := i + 1; j < len(files); j++ {
			// If j is directory and i is file, swap
			if files[j].Type == "directory" && files[i].Type == "file" {
				files[i], files[j] = files[j], files[i]
			}
			// If both are same type, sort alphabetically
			if files[i].Type == files[j].Type && files[i].Name > files[j].Name {
				files[i], files[j] = files[j], files[i]
			}
		}
	}
}


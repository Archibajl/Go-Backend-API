package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"backend_api/internal/azure"
	"backend_api/internal/config"
)

// AzureHandlers contains handlers for Azure/OneDrive endpoints
type AzureHandlers struct {
	config          *config.Config
	azureClient     *azure.Client
	oneDriveService *azure.OneDriveService
	logger          Logger
}

// Logger interface for logging
type Logger interface {
	Info(message string)
	Error(message string)
	Warn(message string)
}

// NewAzureHandlers creates a new Azure handlers instance
func NewAzureHandlers(cfg *config.Config, logger Logger) (*AzureHandlers, error) {
	// Create Azure client
	azureClient, err := azure.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Azure client: %w", err)
	}

	// Create OneDrive service
	oneDriveService := azure.NewOneDriveService(azureClient)

	return &AzureHandlers{
		config:          cfg,
		azureClient:     azureClient,
		oneDriveService: oneDriveService,
		logger:          logger,
	}, nil
}

// TestConnection tests the Azure connection
func (h *AzureHandlers) TestConnection(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	h.logger.Info("Testing Azure connection...")

	err := h.azureClient.TestConnection(ctx)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Connection test failed: %v", err))
		http.Error(w, fmt.Sprintf("Connection test failed: %v", err), http.StatusInternalServerError)
		return
	}

	user, err := h.azureClient.GetMe(ctx)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to get user info: %v", err))
		http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"status":  "connected",
		"message": "Successfully connected to Microsoft Graph",
		"user": map[string]interface{}{
			"displayName":       user.GetDisplayName(),
			"userPrincipalName": user.GetUserPrincipalName(),
			"id":                user.GetId(),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	h.logger.Info("Azure connection test successful")
}

// ListPhotos lists photos from OneDrive folder
func (h *AzureHandlers) ListPhotos(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Get folder path from query parameter (optional)
	folderPath := r.URL.Query().Get("folder")
	if folderPath == "" && h.config.OneDrivePhotosPath != "" {
		folderPath = h.config.OneDrivePhotosPath
	}

	h.logger.Info(fmt.Sprintf("Listing photos from folder: %s", folderPath))

	photos, err := h.oneDriveService.ListPhotosInFolder(ctx, folderPath)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to list photos: %v", err))
		http.Error(w, fmt.Sprintf("Failed to list photos: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"folder":      folderPath,
		"photoCount":  len(photos),
		"photos":      photos,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	h.logger.Info(fmt.Sprintf("Successfully listed %d photos", len(photos)))
}

// GetPhoto retrieves a specific photo by ID
func (h *AzureHandlers) GetPhoto(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Get photo ID from query parameter
	photoID := r.URL.Query().Get("id")
	if photoID == "" {
		http.Error(w, "Photo ID is required (use ?id=<photo_id>)", http.StatusBadRequest)
		return
	}

	h.logger.Info(fmt.Sprintf("Getting photo: %s", photoID))

	photo, err := h.oneDriveService.GetPhotoByID(ctx, photoID)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to get photo: %v", err))
		http.Error(w, fmt.Sprintf("Failed to get photo: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(photo)

	h.logger.Info(fmt.Sprintf("Successfully retrieved photo: %s", photo.Name))
}

// DownloadPhoto downloads a photo's content
func (h *AzureHandlers) DownloadPhoto(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	// Get photo ID from query parameter
	photoID := r.URL.Query().Get("id")
	if photoID == "" {
		http.Error(w, "Photo ID is required (use ?id=<photo_id>)", http.StatusBadRequest)
		return
	}

	h.logger.Info(fmt.Sprintf("Downloading photo: %s", photoID))

	// Get photo metadata first to determine content type
	photo, err := h.oneDriveService.GetPhotoByID(ctx, photoID)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to get photo metadata: %v", err))
		http.Error(w, fmt.Sprintf("Failed to get photo metadata: %v", err), http.StatusInternalServerError)
		return
	}

	// Download photo content
	content, err := h.oneDriveService.DownloadPhoto(ctx, photoID)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to download photo: %v", err))
		http.Error(w, fmt.Sprintf("Failed to download photo: %v", err), http.StatusInternalServerError)
		return
	}
	defer content.Close()

	// Set content type based on file extension
	contentType := "application/octet-stream"
	if len(photo.Name) > 4 {
		ext := photo.Name[len(photo.Name)-4:]
		switch ext {
		case ".jpg", ".jpeg", "jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		case ".gif":
			contentType = "image/gif"
		case ".bmp":
			contentType = "image/bmp"
		}
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", photo.Name))

	// Copy content to response
	_, err = io.Copy(w, content)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to write photo content: %v", err))
		return
	}

	h.logger.Info(fmt.Sprintf("Successfully downloaded photo: %s", photo.Name))
}

// SearchPhotos searches for photos
func (h *AzureHandlers) SearchPhotos(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Get search query from query parameter
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Search query is required (use ?q=<search_term>)", http.StatusBadRequest)
		return
	}

	h.logger.Info(fmt.Sprintf("Searching photos with query: %s", query))

	photos, err := h.oneDriveService.SearchPhotos(ctx, query)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to search photos: %v", err))
		http.Error(w, fmt.Sprintf("Failed to search photos: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"query":      query,
		"photoCount": len(photos),
		"photos":     photos,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	h.logger.Info(fmt.Sprintf("Found %d photos matching query: %s", len(photos), query))
}

// GetThumbnail retrieves a thumbnail for a photo
func (h *AzureHandlers) GetThumbnail(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Get photo ID and size from query parameters
	photoID := r.URL.Query().Get("id")
	if photoID == "" {
		http.Error(w, "Photo ID is required (use ?id=<photo_id>)", http.StatusBadRequest)
		return
	}

	size := r.URL.Query().Get("size")
	if size == "" {
		size = "medium"
	}

	h.logger.Info(fmt.Sprintf("Getting thumbnail for photo: %s (size: %s)", photoID, size))

	thumbnailURL, err := h.oneDriveService.GetThumbnail(ctx, photoID, size)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to get thumbnail: %v", err))
		http.Error(w, fmt.Sprintf("Failed to get thumbnail: %v", err), http.StatusInternalServerError)
		return
	}

	// Redirect to thumbnail URL
	http.Redirect(w, r, thumbnailURL, http.StatusTemporaryRedirect)

	h.logger.Info(fmt.Sprintf("Successfully retrieved thumbnail for photo: %s", photoID))
}

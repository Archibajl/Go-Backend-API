package azure

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/microsoftgraph/msgraph-sdk-go/drives"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
)

// OneDriveService handles OneDrive operations
type OneDriveService struct {
	client *Client
}

// NewOneDriveService creates a new OneDrive service
func NewOneDriveService(client *Client) *OneDriveService {
	return &OneDriveService{
		client: client,
	}
}

// PhotoMetadata contains metadata about a photo
type PhotoMetadata struct {
	ID            string
	Name          string
	Size          int64
	DownloadURL   string
	WebURL        string
	CreatedTime   string
	ModifiedTime  string
	ThumbnailURL  string
	Width         int32
	Height        int32
	CameraMake    string
	CameraModel   string
	TakenDateTime string
}

// ListPhotosInFolder lists all photos in a OneDrive folder
func (s *OneDriveService) ListPhotosInFolder(ctx context.Context, folderPath string) ([]PhotoMetadata, error) {
	graphClient := s.client.GetGraphClient()

	// Get items in the folder
	var driveItems []models.DriveItemable
	var err error

	if folderPath == "" || folderPath == "/" {
		// List items in root
		result, err := graphClient.Me().Drive().Root().Children().Get(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to list root items: %w", err)
		}
		driveItems = result.GetValue()
	} else {
		// Clean path (remove leading/trailing slashes)
		folderPath = strings.Trim(folderPath, "/")

		// List items in specific folder
		result, err := graphClient.Me().Drive().Root().ItemWithPath(folderPath).Children().Get(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to list items in folder %s: %w", folderPath, err)
		}
		driveItems = result.GetValue()
	}

	// Filter and extract photo metadata
	photos := make([]PhotoMetadata, 0)
	for _, item := range driveItems {
		// Check if item is a photo (has image or photo facet)
		if item.GetImage() != nil || item.GetPhoto() != nil {
			photo := extractPhotoMetadata(item)
			photos = append(photos, photo)
		}
	}

	return photos, err
}

// GetPhotoByID retrieves a specific photo by its ID
func (s *OneDriveService) GetPhotoByID(ctx context.Context, itemID string) (*PhotoMetadata, error) {
	graphClient := s.client.GetGraphClient()

	item, err := graphClient.Me().Drive().Items().ByDriveItemId(itemID).Get(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get photo: %w", err)
	}

	photo := extractPhotoMetadata(item)
	return &photo, nil
}

// DownloadPhoto downloads a photo's content
func (s *OneDriveService) DownloadPhoto(ctx context.Context, itemID string) (io.ReadCloser, error) {
	graphClient := s.client.GetGraphClient()

	content, err := graphClient.Me().Drive().Items().ByDriveItemId(itemID).Content().Get(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to download photo: %w", err)
	}

	return content, nil
}

// SearchPhotos searches for photos by name or content
func (s *OneDriveService) SearchPhotos(ctx context.Context, query string) ([]PhotoMetadata, error) {
	graphClient := s.client.GetGraphClient()

	requestParams := &drives.ItemSearchWithQRequestBuilderGetQueryParameters{
		Q: &query,
	}

	config := &drives.ItemSearchWithQRequestBuilderGetRequestConfiguration{
		QueryParameters: requestParams,
	}

	result, err := graphClient.Me().Drive().SearchWithQ(&query).Get(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to search photos: %w", err)
	}

	// Filter results to only photos
	photos := make([]PhotoMetadata, 0)
	for _, item := range result.GetValue() {
		if item.GetImage() != nil || item.GetPhoto() != nil {
			photo := extractPhotoMetadata(item)
			photos = append(photos, photo)
		}
	}

	return photos, nil
}

// GetThumbnail retrieves a thumbnail URL for a photo
func (s *OneDriveService) GetThumbnail(ctx context.Context, itemID string, size string) (string, error) {
	graphClient := s.client.GetGraphClient()

	// Size options: "small", "medium", "large"
	thumbnails, err := graphClient.Me().Drive().Items().ByDriveItemId(itemID).Thumbnails().Get(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get thumbnails: %w", err)
	}

	if len(thumbnails.GetValue()) == 0 {
		return "", fmt.Errorf("no thumbnails available")
	}

	thumbnail := thumbnails.GetValue()[0]

	var url *string
	switch size {
	case "small":
		if thumbnail.GetSmall() != nil {
			url = thumbnail.GetSmall().GetUrl()
		}
	case "medium":
		if thumbnail.GetMedium() != nil {
			url = thumbnail.GetMedium().GetUrl()
		}
	case "large":
		if thumbnail.GetLarge() != nil {
			url = thumbnail.GetLarge().GetUrl()
		}
	default:
		if thumbnail.GetMedium() != nil {
			url = thumbnail.GetMedium().GetUrl()
		}
	}

	if url == nil {
		return "", fmt.Errorf("thumbnail not available")
	}

	return *url, nil
}

// extractPhotoMetadata extracts metadata from a DriveItem
func extractPhotoMetadata(item models.DriveItemable) PhotoMetadata {
	photo := PhotoMetadata{}

	if item.GetId() != nil {
		photo.ID = *item.GetId()
	}
	if item.GetName() != nil {
		photo.Name = *item.GetName()
	}
	if item.GetSize() != nil {
		photo.Size = *item.GetSize()
	}

	// Download URL
	if item.GetAdditionalData() != nil {
		if downloadURL, ok := item.GetAdditionalData()["@microsoft.graph.downloadUrl"].(string); ok {
			photo.DownloadURL = downloadURL
		}
	}

	// Web URL
	if item.GetWebUrl() != nil {
		photo.WebURL = *item.GetWebUrl()
	}

	// Timestamps
	if item.GetCreatedDateTime() != nil {
		photo.CreatedTime = item.GetCreatedDateTime().String()
	}
	if item.GetLastModifiedDateTime() != nil {
		photo.ModifiedTime = item.GetLastModifiedDateTime().String()
	}

	// Image metadata
	if image := item.GetImage(); image != nil {
		if image.GetWidth() != nil {
			photo.Width = *image.GetWidth()
		}
		if image.GetHeight() != nil {
			photo.Height = *image.GetHeight()
		}
	}

	// Photo metadata (EXIF data)
	if photoData := item.GetPhoto(); photoData != nil {
		if photoData.GetCameraMake() != nil {
			photo.CameraMake = *photoData.GetCameraMake()
		}
		if photoData.GetCameraModel() != nil {
			photo.CameraModel = *photoData.GetCameraModel()
		}
		if photoData.GetTakenDateTime() != nil {
			photo.TakenDateTime = photoData.GetTakenDateTime().String()
		}
	}

	return photo
}

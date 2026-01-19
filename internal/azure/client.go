package azure

import (
	"context"
	"fmt"

	"backend_api/internal/config"

	msgraphsdk "github.com/microsoftgraph/msgraph-sdk-go"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
)

// Client is a wrapper around Microsoft Graph SDK
type Client struct {
	config      *config.Config
	authService *AuthService
	graphClient *msgraphsdk.GraphServiceClient
}

// NewClient creates a new Azure client with Microsoft Graph SDK
func NewClient(cfg *config.Config) (*Client, error) {
	// Create auth service
	authService, err := NewAuthService(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth service: %w", err)
	}

	// Create Graph client
	graphClient, err := msgraphsdk.NewGraphServiceClientWithCredentials(
		authService.GetCredential(),
		[]string{"https://graph.microsoft.com/.default"},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create graph client: %w", err)
	}

	return &Client{
		config:      cfg,
		authService: authService,
		graphClient: graphClient,
	}, nil
}

// GetGraphClient returns the underlying Microsoft Graph client
func (c *Client) GetGraphClient() *msgraphsdk.GraphServiceClient {
	return c.graphClient
}

// GetMe retrieves the current authenticated user's profile
func (c *Client) GetMe(ctx context.Context) (models.Userable, error) {
	user, err := c.graphClient.Me().Get(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}
	return user, nil
}

// TestConnection tests the connection to Microsoft Graph by retrieving user info
func (c *Client) TestConnection(ctx context.Context) error {
	user, err := c.GetMe(ctx)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	displayName := ""
	if user.GetDisplayName() != nil {
		displayName = *user.GetDisplayName()
	}

	userPrincipalName := ""
	if user.GetUserPrincipalName() != nil {
		userPrincipalName = *user.GetUserPrincipalName()
	}

	fmt.Printf("Successfully connected to Microsoft Graph!\n")
	fmt.Printf("Authenticated as: %s (%s)\n", displayName, userPrincipalName)

	return nil
}

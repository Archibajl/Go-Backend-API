package azure

import (
	"context"
	"fmt"

	"backend_api/internal/config"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

// AuthService handles Azure authentication
type AuthService struct {
	config     *config.Config
	credential azcore.TokenCredential
}

// NewAuthService creates a new Azure authentication service
func NewAuthService(cfg *config.Config) (*AuthService, error) {
	var credential azcore.TokenCredential
	var err error

	switch cfg.AuthMethod {
	case "client_credentials":
		// Use client credentials (service principal) - best for server-to-server
		credential, err = azidentity.NewClientSecretCredential(
			cfg.TenantID,
			cfg.ClientID,
			cfg.ClientSecret,
			nil,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create client secret credential: %w", err)
		}

	case "device_code":
		// Use device code flow - good for CLI apps and testing
		credential, err = azidentity.NewDeviceCodeCredential(&azidentity.DeviceCodeCredentialOptions{
			TenantID: cfg.TenantID,
			ClientID: cfg.ClientID,
			UserPrompt: func(ctx context.Context, message azidentity.DeviceCodeMessage) error {
				fmt.Println(message.Message)
				return nil
			},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create device code credential: %w", err)
		}

	case "interactive":
		// Use interactive browser flow - best for user-facing applications
		credential, err = azidentity.NewInteractiveBrowserCredential(&azidentity.InteractiveBrowserCredentialOptions{
			TenantID:    cfg.TenantID,
			ClientID:    cfg.ClientID,
			RedirectURL: cfg.RedirectURL,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create interactive browser credential: %w", err)
		}

	default:
		return nil, fmt.Errorf("unsupported auth method: %s (supported: client_credentials, device_code, interactive)", cfg.AuthMethod)
	}

	return &AuthService{
		config:     cfg,
		credential: credential,
	}, nil
}

// GetCredential returns the Azure credential
func (a *AuthService) GetCredential() azcore.TokenCredential {
	return a.credential
}

// GetAccessToken retrieves an access token for the specified scopes
func (a *AuthService) GetAccessToken(ctx context.Context, scopes []string) (string, error) {
	token, err := a.credential.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: scopes,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get access token: %w", err)
	}

	return token.Token, nil
}

// GetGraphAccessToken retrieves an access token for Microsoft Graph API
func (a *AuthService) GetGraphAccessToken(ctx context.Context) (string, error) {
	return a.GetAccessToken(ctx, []string{"https://graph.microsoft.com/.default"})
}

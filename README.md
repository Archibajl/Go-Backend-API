# Go Backend API with Azure Integration

A modern Go backend API for making Azure API calls, with specialized support for OneDrive photo retrieval and Microsoft Graph operations.

## Features

- **Microsoft Graph API Integration**: Full support for Microsoft Graph SDK
- **OneDrive Operations**: List, search, download, and retrieve photos from OneDrive
- **Multiple Authentication Methods**: Client credentials, device code, and interactive browser flows
- **Photo Metadata**: Access EXIF data, thumbnails, and full photo information
- **Modern Go Architecture**: Clean package structure with proper separation of concerns
- **Extensible Design**: Easy to add new Azure/Microsoft Graph endpoints

## Project Structure

```
Go-Backend-API/
├── main.go                          # Application entry point
├── internal/
│   ├── azure/
│   │   ├── auth.go                  # Azure authentication service
│   │   ├── client.go                # Microsoft Graph client wrapper
│   │   └── onedrive.go              # OneDrive operations
│   ├── config/
│   │   └── config.go                # Configuration management
│   ├── handlers/
│   │   └── azure_handlers.go        # HTTP handlers for Azure endpoints
│   ├── logger/
│   │   └── logger.go                # Application logger
│   └── router/
│       └── router.go                # HTTP router
├── .env.example                     # Environment variable template
└── README.md                        # This file
```

## Prerequisites

1. **Go 1.24+** installed
2. **Azure Account** with an active subscription
3. **Azure AD App Registration** (see setup instructions below)

## Azure Setup Instructions

### Step 1: Create an Azure AD App Registration

1. Go to the [Azure Portal](https://portal.azure.com)
2. Navigate to **Azure Active Directory** > **App Registrations**
3. Click **New registration**
4. Fill in the details:
   - **Name**: Go Backend API (or your preferred name)
   - **Supported account types**: Choose based on your needs
     - Single tenant (recommended for personal use)
     - Multitenant (if you need broader access)
   - **Redirect URI**:
     - For device code flow: Leave empty
     - For interactive flow: Web > `http://localhost:8080/auth/callback`
5. Click **Register**

### Step 2: Note Your App IDs

After registration, note these values from the Overview page:
- **Application (client) ID** → This is your `AZURE_CLIENT_ID`
- **Directory (tenant) ID** → This is your `AZURE_TENANT_ID`

### Step 3: Create a Client Secret (for client_credentials flow)

If using client credentials authentication:
1. Go to **Certificates & secrets**
2. Click **New client secret**
3. Add a description and choose an expiration period
4. Click **Add**
5. **Copy the secret value immediately** → This is your `AZURE_CLIENT_SECRET`
   - You won't be able to see it again!

### Step 4: Configure API Permissions

1. Go to **API permissions**
2. Click **Add a permission**
3. Select **Microsoft Graph**
4. Choose **Delegated permissions** for user-based auth or **Application permissions** for service-to-service
5. Add these permissions:
   - `Files.Read` or `Files.Read.All` - Read OneDrive files
   - `Files.ReadWrite` - If you want to write files (optional)
   - `User.Read` - Read user profile
6. Click **Add permissions**
7. If using Application permissions, click **Grant admin consent**

### Recommended Permissions

**For Personal OneDrive Access (Device Code/Interactive)**:
- Delegated permissions:
  - `Files.Read.All`
  - `User.Read`

**For Service Account Access (Client Credentials)**:
- Application permissions:
  - `Files.Read.All`
  - Requires admin consent

## Installation & Setup

### 1. Clone the Repository

```bash
git clone <repository-url>
cd Go-Backend-API
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` and fill in your Azure credentials:

```env
# Azure AD App Registration values
AZURE_TENANT_ID=your-tenant-id-from-step-2
AZURE_CLIENT_ID=your-client-id-from-step-2
AZURE_CLIENT_SECRET=your-client-secret-from-step-3

# Choose authentication method
AZURE_AUTH_METHOD=device_code

# Optional: Set default OneDrive folder
ONEDRIVE_PHOTOS_PATH=Pictures/MyPhotos
```

**Note**: On Windows, you need to set environment variables before running the app:

```powershell
# PowerShell
$env:AZURE_TENANT_ID="your-tenant-id"
$env:AZURE_CLIENT_ID="your-client-id"
$env:AZURE_AUTH_METHOD="device_code"

# CMD
set AZURE_TENANT_ID=your-tenant-id
set AZURE_CLIENT_ID=your-client-id
set AZURE_AUTH_METHOD=device_code
```

### 4. Run the Application

```bash
go run main.go
```

For **device code authentication**, you'll see a message like:
```
To sign in, use a web browser to open the page https://microsoft.com/devicelogin
and enter the code XXXXXXXXX to authenticate.
```

Follow the instructions to authenticate.

## API Endpoints

Once running, the server will be available at `http://localhost:8080`

### Health Check

```bash
GET /health
```

Returns server health status.

### Test Azure Connection

```bash
GET /azure/test
```

Tests connection to Microsoft Graph and returns authenticated user info.

**Example Response:**
```json
{
  "status": "connected",
  "message": "Successfully connected to Microsoft Graph",
  "user": {
    "displayName": "John Doe",
    "userPrincipalName": "john@example.com",
    "id": "12345678-1234-1234-1234-123456789abc"
  }
}
```

### List Photos

```bash
GET /azure/photos?folder=<folder-path>
```

Lists all photos in a OneDrive folder.

**Parameters:**
- `folder` (optional): OneDrive folder path (e.g., "Pictures/Vacation")
  - If omitted, uses `ONEDRIVE_PHOTOS_PATH` from config
  - Use empty or "/" for root folder

**Example:**
```bash
curl "http://localhost:8080/azure/photos?folder=Pictures/Wedding"
```

**Response:**
```json
{
  "folder": "Pictures/Wedding",
  "photoCount": 42,
  "photos": [
    {
      "ID": "01234567890ABCDEF",
      "Name": "IMG_001.jpg",
      "Size": 2457600,
      "DownloadURL": "https://...",
      "WebURL": "https://onedrive.live.com/...",
      "CreatedTime": "2024-01-15T10:30:00Z",
      "ModifiedTime": "2024-01-15T10:30:00Z",
      "Width": 4032,
      "Height": 3024,
      "CameraMake": "Apple",
      "CameraModel": "iPhone 14 Pro",
      "TakenDateTime": "2024-01-15T10:30:00Z"
    }
  ]
}
```

### Get Photo Metadata

```bash
GET /azure/photo?id=<photo-id>
```

Retrieves metadata for a specific photo.

**Example:**
```bash
curl "http://localhost:8080/azure/photo?id=01234567890ABCDEF"
```

### Download Photo

```bash
GET /azure/photo/download?id=<photo-id>
```

Downloads the full photo file.

**Example:**
```bash
curl "http://localhost:8080/azure/photo/download?id=01234567890ABCDEF" -o photo.jpg
```

### Get Photo Thumbnail

```bash
GET /azure/photo/thumbnail?id=<photo-id>&size=<small|medium|large>
```

Redirects to a thumbnail URL for the photo.

**Parameters:**
- `id` (required): Photo ID
- `size` (optional): Thumbnail size - "small", "medium", or "large" (default: "medium")

**Example:**
```bash
curl -L "http://localhost:8080/azure/photo/thumbnail?id=01234567890ABCDEF&size=large" -o thumb.jpg
```

### Search Photos

```bash
GET /azure/photos/search?q=<search-query>
```

Searches for photos by name or content.

**Example:**
```bash
curl "http://localhost:8080/azure/photos/search?q=sunset"
```

## Authentication Methods

### Device Code Flow (Recommended for Testing)

```env
AZURE_AUTH_METHOD=device_code
```

- Best for: CLI applications, testing, development
- Pros: Simple, no redirect URI needed, works on any device
- Cons: Manual step to enter code in browser

### Client Credentials Flow

```env
AZURE_AUTH_METHOD=client_credentials
AZURE_CLIENT_SECRET=your-secret
```

- Best for: Server-to-server, production deployments
- Pros: Fully automated, no user interaction
- Cons: Requires client secret, needs admin consent for permissions

### Interactive Browser Flow

```env
AZURE_AUTH_METHOD=interactive
AZURE_REDIRECT_URL=http://localhost:8080/auth/callback
```

- Best for: Desktop applications with UI
- Pros: Standard OAuth2 flow, good UX
- Cons: Requires redirect URI configuration

## Development

### Adding New Azure Endpoints

1. Add new methods to the appropriate service in `internal/azure/`
2. Create handler methods in `internal/handlers/azure_handlers.go`
3. Register routes in `main.go`

**Example - Adding SharePoint support:**

```go
// internal/azure/sharepoint.go
type SharePointService struct {
    client *Client
}

func NewSharePointService(client *Client) *SharePointService {
    return &SharePointService{client: client}
}

func (s *SharePointService) ListSites(ctx context.Context) ([]Site, error) {
    // Implementation
}
```

### Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./internal/azure -run TestOneDriveService
```

## Troubleshooting

### "Failed to create Azure handlers"

- Verify your `AZURE_TENANT_ID` and `AZURE_CLIENT_ID` are correct
- Check that environment variables are set
- Ensure your app registration is configured correctly

### "Failed to get access token"

- For device code: Make sure you completed the authentication flow
- For client credentials: Verify your `AZURE_CLIENT_SECRET` is correct and not expired
- Check API permissions are granted and admin consent is provided if required

### "Failed to list photos"

- Verify the user has access to OneDrive
- Check that `Files.Read` or `Files.Read.All` permission is granted
- Ensure the folder path is correct (use "/" for root)

### "No thumbnails available"

- Some files may not have thumbnails generated yet
- Try the download endpoint instead

## Security Considerations

- **Never commit `.env` file or secrets to version control**
- Store secrets securely in production (use Azure Key Vault, environment variables, etc.)
- Rotate client secrets regularly
- Use managed identities when running in Azure
- Implement proper authentication middleware for production use

## License

Apache 2.0

## Contributing

Contributions welcome! Please open an issue or submit a pull request.
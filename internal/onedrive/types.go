package onedrive

import "time"

// Host maps OAuth and API endpoints per region.
type Host struct {
	Oauth string
	Api   string
}

// onedriveHostMap provides Microsoft Graph endpoints for different regions.
var onedriveHostMap = map[string]Host{
	"global": {
		Oauth: "https://login.microsoftonline.com",
		Api:   "https://graph.microsoft.com",
	},
	"cn": {
		Oauth: "https://login.chinacloudapi.cn",
		Api:   "https://microsoftgraph.chinacloudapi.cn",
	},
	"us": {
		Oauth: "https://login.microsoftonline.us",
		Api:   "https://graph.microsoft.us",
	},
	"de": {
		Oauth: "https://login.microsoftonline.de",
		Api:   "https://graph.microsoft.de",
	},
}

// TokenResponse is the OAuth 2.0 token response from Microsoft.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
}

// TokenError represents an OAuth error response.
type TokenError struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// GraphError represents a Microsoft Graph API error response.
type GraphError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// DriveItem represents a file or folder in OneDrive.
type DriveItem struct {
	Id             string              `json:"id"`
	Name           string              `json:"name"`
	Size           int64               `json:"size"`
	FileSystemInfo *FileSystemInfo     `json:"fileSystemInfo"`
	DownloadURL    string              `json:"@microsoft.graph.downloadUrl"`
	File           *FileFacet          `json:"file"`
	Thumbnails     []ThumbnailSet      `json:"thumbnails"`
	ParentReference ParentReference     `json:"parentReference"`
}

// FileFacet indicates the item is a file and provides MIME type.
type FileFacet struct {
	MimeType string `json:"mimeType"`
}

// ThumbnailSet contains thumbnail URLs for various sizes.
type ThumbnailSet struct {
	Medium Thumbnail `json:"medium"`
	Small  Thumbnail `json:"small"`
	Large  Thumbnail `json:"large"`
}

// Thumbnail is a single thumbnail reference.
type Thumbnail struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// ParentReference identifies the parent of a DriveItem.
type ParentReference struct {
	DriveId string `json:"driveId"`
	Id      string `json:"id"`
	Path    string `json:"path"`
}

// FileSystemInfo contains file timestamps.
type FileSystemInfo struct {
	CreatedDateTime      time.Time `json:"createdDateTime"`
	LastModifiedDateTime time.Time `json:"lastModifiedDateTime"`
}

// DriveItemList is a paginated list of DriveItems.
type DriveItemList struct {
	Value    []DriveItem `json:"value"`
	NextLink string      `json:"@odata.nextLink"`
}

// UploadSession is the response from createUploadSession.
type UploadSession struct {
	UploadURL          string    `json:"uploadUrl"`
	ExpirationDateTime time.Time `json:"expirationDateTime"`
}

// Metadata represents updatable DriveItem metadata.
type Metadata struct {
	FileSystemInfo *FileSystemInfoFacet `json:"fileSystemInfo,omitempty"`
}

// FileSystemInfoFacet contains file timestamps for PATCH requests.
type FileSystemInfoFacet struct {
	CreatedDateTime      time.Time `json:"createdDateTime,omitempty"`
	LastModifiedDateTime time.Time `json:"lastModifiedDateTime,omitempty"`
}

// DriveResponse contains drive quota information.
type DriveResponse struct {
	ID        string `json:"id"`
	DriveType string `json:"driveType"`
	Quota     struct {
		Total     int64  `json:"total"`
		Used      int64  `json:"used"`
		Remaining int64  `json:"remaining"`
		State     string `json:"state"`
	} `json:"quota"`
}

// CreateShareLinkBody is the request body for creating a share link.
type CreateShareLinkBody struct {
	Type  string `json:"type"`
	Scope string `json:"scope"`
}

// ShareLinkResponse is the response from createShareLink.
type ShareLinkResponse struct {
	ID    string `json:"id"`
	Roles []string `json:"roles"`
	Link  struct {
		Type     string `json:"type"`
		Scope    string `json:"scope"`
		WebURL   string `json:"webUrl"`
		WebHTML  string `json:"webHtml"`
	} `json:"link"`
}

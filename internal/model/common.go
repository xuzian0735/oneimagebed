package model

// Resp is the uniform API response envelope (patterned after OpenList).
type Resp struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// PageReq represents pagination request parameters.
type PageReq struct {
	Page    int `json:"page" form:"page"`
	PerPage int `json:"per_page" form:"per_page"`
}

// Validate sets defaults and clamps pagination values.
func (p *PageReq) Validate() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PerPage < 1 || p.PerPage > 100 {
		p.PerPage = 20
	}
}

// Offset returns the offset for SQL query.
func (p *PageReq) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// PageResp represents a paginated response.
type PageResp struct {
	Content interface{} `json:"content"`
	Total   int64       `json:"total"`
}

// ImageSearchReq represents image search/filter parameters.
type ImageSearchReq struct {
	PageReq
	Keyword  string `json:"keyword" form:"keyword"`
	UserID   uint   `json:"user_id" form:"user_id"`
	MimeType string `json:"mime_type" form:"mime_type"`
	SortBy   string `json:"sort_by" form:"sort_by"`   // created_at, size, filename
	Order    string `json:"order" form:"order"`       // asc, desc
}

// DashboardStats holds admin dashboard statistics.
type DashboardStats struct {
	TotalImages      int64  `json:"total_images"`
	TotalUsers       int64  `json:"total_users"`
	TotalStorageUsed int64  `json:"total_storage_used"`
	OneDriveTotal    int64  `json:"onedrive_total"`
	OneDriveUsed     int64  `json:"onedrive_used"`
	RecentUploads    []DayCount `json:"recent_uploads"`
}

// DayCount represents count per day for charts.
type DayCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

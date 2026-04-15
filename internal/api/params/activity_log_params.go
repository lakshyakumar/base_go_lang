package params

// ActivityLogResponse is the single-row payload for activity-log endpoints.
type ActivityLogResponse struct {
	ID         string  `json:"id"`
	UserID     string  `json:"userId"`
	RequestID  string  `json:"requestId"`
	Method     string  `json:"method"`
	Path       string  `json:"path"`
	StatusCode int     `json:"statusCode"`
	IP         *string `json:"ip,omitempty"`
	UserAgent  *string `json:"userAgent,omitempty"`
	CreatedAt  string  `json:"createdAt"`
}

// ListActivityLogsResponse is the paginated list payload.
type ListActivityLogsResponse struct {
	ActivityLogs []ActivityLogResponse `json:"activityLogs"`
	Total        int64                 `json:"total"`
	Limit        int                   `json:"limit"`
	Offset       int                   `json:"offset"`
}

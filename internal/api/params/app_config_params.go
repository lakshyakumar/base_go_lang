package params

// AppConfigItem is a single config entry returned by the API.
type AppConfigItem struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

// ListAppConfigsResponse is the response body for GET /configs.
type ListAppConfigsResponse struct {
	Configs []AppConfigItem `json:"configs"`
}

// AppConfigResponse is the response body for GET /configs/{key}.
type AppConfigResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

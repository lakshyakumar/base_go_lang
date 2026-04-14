package models

// AppConfig represents a runtime-configurable key/value entry stored in the DB.
// Seeds populate defaults; ENV variables override them on startup via SyncFromEnv.
type AppConfig struct {
	BaseModel
	Key         string `db:"key"         json:"key"`
	Value       string `db:"value"       json:"value"`
	Description string `db:"description" json:"description"`
}

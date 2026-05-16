package app

import (
	"fmt"
	"runtime"

	"github.com/dataagent/desktop/internal/model"
)

// SystemBindings implements Wails bindings for system operations
func (a *App) SystemBindings() {}

// SystemStatus returns system health status
func (a *App) SystemStatus() (model.SystemStatusDTO, error) {
	return model.SystemStatusDTO{
		Version:           "1.0.0",
		LLMConnected:      false,
		StorageUsedBytes:  0,
		StorageQuotaBytes: 1073741824,
		Platform:          fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	}, nil
}

// SystemGetConfig retrieves a config value
func (a *App) SystemGetConfig(key string) (string, error) {
	return "", nil
}

// SystemSetConfig sets a config value
func (a *App) SystemSetConfig(key, value string) error {
	return nil
}

// SystemPurgeCache purges schema cache for a connection
func (a *App) SystemPurgeCache(connectionID string) error {
	return nil
}

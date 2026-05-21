package core

import (
	"strings"

	"github.com/dataagent/desktop/go-text2sql/config"
)

// PermissionController handles permission checks
type PermissionController struct {
	cfg *config.Config
}

// NewPermissionController creates a new permission controller
func NewPermissionController(cfg *config.Config) *PermissionController {
	return &PermissionController{cfg: cfg}
}

// CheckOperationPermission checks if an operation is allowed
func (p *PermissionController) CheckOperationPermission(operation string) bool {
	return strings.EqualFold(operation, "SELECT")
}

// CheckForbiddenKeywords checks for forbidden keywords
func (p *PermissionController) CheckForbiddenKeywords(input []byte) string {
	lowerInput := strings.ToLower(string(input))
	for _, keyword := range p.cfg.Security.ForbiddenKeywords {
		if strings.Contains(lowerInput, strings.ToLower(keyword)) {
			return keyword
		}
	}
	return ""
}

package text2sql

import (
)

// GuardSystem handles security guards
type GuardSystem struct {
	cfg            *Config
	permissionCtrl *PermissionController
	executionCtrl  *ExecutionController
}

// NewGuardSystem creates a new guard system
func NewGuardSystem(cfg *Config, permCtrl *PermissionController, execCtrl *ExecutionController) *GuardSystem {
	return &GuardSystem{
		cfg:            cfg,
		permissionCtrl: permCtrl,
		executionCtrl:  execCtrl,
	}
}

// CheckAllGuards runs all security guards
func (g *GuardSystem) CheckAllGuards(input string) (bool, string) {
	// Check forbidden keywords
	if keyword := g.permissionCtrl.CheckForbiddenKeywords([]byte(input)); keyword != "" {
		return false, "Forbidden keyword detected: " + keyword
	}

	return true, ""
}

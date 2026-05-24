package app

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/dataagent/desktop/internal/service/chat"
)

// ExportBindings provides Wails bindings for data export/import
type ExportBindings struct {
	sessionRepo    *repository.ChatSessionRepository
	messageRepo    *repository.ChatMessageRepository
	connectionRepo *repository.ConnectionSQLiteRepository
	configRepo     *repository.ConfigFileRepository
	auditRepo      *repository.AuditLogRepository
}

// NewExportBindings creates a new export bindings instance
func NewExportBindings(
	sessionRepo *repository.ChatSessionRepository,
	messageRepo *repository.ChatMessageRepository,
	connectionRepo *repository.ConnectionSQLiteRepository,
	configRepo *repository.ConfigFileRepository,
	auditRepo *repository.AuditLogRepository,
) *ExportBindings {
	return &ExportBindings{
		sessionRepo:    sessionRepo,
		messageRepo:    messageRepo,
		connectionRepo: connectionRepo,
		configRepo:     configRepo,
		auditRepo:      auditRepo,
	}
}

// ExportData exports all data to a ZIP file
func (e *ExportBindings) ExportData(outputDir string) (*chat.ExportResult, error) {
	// Get all sessions
	groups, err := e.sessionRepo.ListAllGroups()
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}

	var sessions []model.ChatSession
	var allMessages []model.ChatMessage
	var failedSessions []string

	for _, group := range groups {
		for _, session := range group.Sessions {
			sessions = append(sessions, session)

			// Get messages for this session
			messages, err := e.messageRepo.ListBySession(session.ID, 0, 10000)
			if err != nil {
				failedSessions = append(failedSessions, session.ID)
				continue
			}
			allMessages = append(allMessages, messages...)
		}
	}

	// Get connections
	connections, err := e.connectionRepo.List()
	if err != nil {
		return nil, fmt.Errorf("failed to list connections: %w", err)
	}

	// Get config
	config, err := e.configRepo.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Generate output filename
	timestamp := time.Now().Format("20060102-150405")
	outputPath := filepath.Join(outputDir, fmt.Sprintf("dataagent-export-%s.zip", timestamp))

	result, err := chat.ExportData(sessions, allMessages, connections, config, outputPath)
	if err != nil {
		return nil, err
	}

	result.FailedSessions = failedSessions

	// Audit log
	if e.auditRepo != nil {
		e.auditRepo.LogEvent("data_exported", map[string]interface{}{
			"file_path":     outputPath,
			"session_count": result.SessionCount,
			"message_count": result.MessageCount,
		})
	}

	return result, nil
}

// ImportData imports data from a ZIP file
func (e *ExportBindings) ImportData(zipPath string) (*chat.ImportResult, error) {
	result, err := chat.ImportData(zipPath)
	if err != nil {
		return nil, err
	}

	// Audit log
	if e.auditRepo != nil {
		e.auditRepo.LogEvent("data_imported", map[string]interface{}{
			"file_path":         zipPath,
			"sessions_imported": result.SessionsImported,
			"messages_imported": result.MessagesImported,
		})
	}

	return result, nil
}

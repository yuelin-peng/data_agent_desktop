package chat

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

const maxExportSize = 500 * 1024 * 1024 // 500MB

// ExportResult contains export operation results
type ExportResult struct {
	FilePath       string   `json:"file_path"`
	SessionCount   int      `json:"session_count"`
	MessageCount   int      `json:"message_count"`
	FailedSessions []string `json:"failed_sessions,omitempty"`
}

// ExportData exports all data to a ZIP file
func ExportData(
	sessions []model.ChatSession,
	messages []model.ChatMessage,
	connections []model.ConnectionProfile,
	config *model.AppConfigFile,
	outputPath string,
) (*ExportResult, error) {
	// Check size limit
	if len(messages) > 100000 {
		return nil, fmt.Errorf("export too large: exceeds maximum allowed size of 100,000 messages")
	}

	zipFile, err := os.Create(outputPath)
	if err != nil {
		if repository.IsDiskFullError(err) {
			return nil, fmt.Errorf("disk full: unable to create export file. Please free up disk space and try again")
		}
		return nil, fmt.Errorf("failed to create export file: %w", err)
	}
	defer zipFile.Close()

	zw := zip.NewWriter(zipFile)
	defer zw.Close()

	result := &ExportResult{
		FilePath: outputPath,
	}

	// Write manifest
	manifest := map[string]interface{}{
		"version":     "1.0",
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"exported_by": "dataagent-desktop",
	}
	if err := writeJSONToZip(zw, "manifest.json", manifest); err != nil {
		return nil, err
	}

	// Write sessions
	if err := writeJSONLToZip(zw, "sessions.jsonl", sessions); err != nil {
		return nil, err
	}
	result.SessionCount = len(sessions)

	// Write messages with sequence
	if err := writeJSONLToZip(zw, "messages.jsonl", messages); err != nil {
		return nil, err
	}
	result.MessageCount = len(messages)

	// Write connections (metadata only)
	if err := writeJSONToZip(zw, "connections.json", connections); err != nil {
		return nil, err
	}

	// Write config
	if err := writeJSONToZip(zw, "config.json", config); err != nil {
		return nil, err
	}

	// Compute and write checksum
	if err := zw.Close(); err != nil {
		return nil, err
	}

	// Reopen to compute checksum
	checksum, err := computeFileChecksum(outputPath)
	if err != nil {
		return nil, err
	}

	// Append checksum file
	if err := appendChecksumToZip(outputPath, checksum); err != nil {
		return nil, err
	}

	return result, nil
}

func writeJSONToZip(zw *zip.Writer, name string, data interface{}) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func writeJSONLToZip(zw *zip.Writer, name string, items interface{}) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)

	switch v := items.(type) {
	case []model.ChatSession:
		for _, item := range v {
			if err := enc.Encode(item); err != nil {
				return err
			}
		}
	case []model.ChatMessage:
		for _, item := range v {
			if err := enc.Encode(item); err != nil {
				return err
			}
		}
	}
	return nil
}

func computeFileChecksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func appendChecksumToZip(zipPath, checksum string) error {
	// For simplicity, write checksum to a separate file
	checksumPath := zipPath + ".checksum"
	return os.WriteFile(checksumPath, []byte(checksum), 0644)
}

package chat

import (
	"archive/zip"
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"unicode"
	"unicode/utf8"

	"github.com/dataagent/desktop/internal/model"
)

// ImportResult contains import operation results
type ImportResult struct {
	SessionsImported    int      `json:"sessions_imported"`
	MessagesImported    int      `json:"messages_imported"`
	ConnectionsImported int      `json:"connections_imported"`
	SkippedItems        []string `json:"skipped_items,omitempty"`
	Errors              []string `json:"errors,omitempty"`
}

// ImportData imports data from a ZIP file
func ImportData(zipPath string) (*ImportResult, error) {
	// Verify checksum
	if err := verifyChecksum(zipPath); err != nil {
		return nil, fmt.Errorf("checksum verification failed: %w", err)
	}

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open import file: %w", err)
	}
	defer r.Close()

	result := &ImportResult{}

	// Read manifest
	manifest, err := readManifest(&r.Reader)
	if err != nil {
		return nil, err
	}

	// Validate version
	if version, ok := manifest["version"].(string); ok && version != "1.0" {
		return nil, fmt.Errorf("unsupported import version: %s", version)
	}

	// Import sessions
	sessions, err := readSessionsJSONL(&r.Reader)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("sessions: %v", err))
	} else {
		result.SessionsImported = len(sessions)
	}

	// Import messages
	messages, err := readMessagesJSONL(&r.Reader)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("messages: %v", err))
	} else {
		result.MessagesImported = len(messages)
	}

	// Import connections
	connections, err := readConnections(&r.Reader)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("connections: %v", err))
	} else {
		result.ConnectionsImported = len(connections)
	}

	return result, nil
}

func verifyChecksum(zipPath string) error {
	checksumPath := zipPath + ".checksum"
	expectedChecksum, err := os.ReadFile(checksumPath)
	if err != nil {
		// No checksum file, skip verification
		return nil
	}

	f, err := os.Open(zipPath)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}

	actualChecksum := hex.EncodeToString(h.Sum(nil))
	if string(expectedChecksum) != actualChecksum {
		return fmt.Errorf("checksum mismatch")
	}

	return nil
}

func readManifest(r *zip.Reader) (map[string]interface{}, error) {
	for _, f := range r.File {
		if f.Name == "manifest.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			var manifest map[string]interface{}
			if err := json.NewDecoder(rc).Decode(&manifest); err != nil {
				return nil, err
			}
			return manifest, nil
		}
	}
	return nil, fmt.Errorf("manifest.json not found")
}

func readSessionsJSONL(r *zip.Reader) ([]model.ChatSession, error) {
	for _, f := range r.File {
		if f.Name == "sessions.jsonl" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			var sessions []model.ChatSession
			scanner := bufio.NewScanner(rc)
			for scanner.Scan() {
				var s model.ChatSession
				if err := json.Unmarshal(scanner.Bytes(), &s); err != nil {
					return nil, fmt.Errorf("invalid session data: %w", err)
				}
				if err := validateSession(&s); err != nil {
					return nil, err
				}
				sessions = append(sessions, s)
			}
			return sessions, scanner.Err()
		}
	}
	return nil, fmt.Errorf("sessions.jsonl not found")
}

func readMessagesJSONL(r *zip.Reader) ([]model.ChatMessage, error) {
	for _, f := range r.File {
		if f.Name == "messages.jsonl" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			var messages []model.ChatMessage
			scanner := bufio.NewScanner(rc)
			for scanner.Scan() {
				var m model.ChatMessage
				if err := json.Unmarshal(scanner.Bytes(), &m); err != nil {
					return nil, fmt.Errorf("invalid message data: %w", err)
				}
				if err := validateMessage(&m); err != nil {
					return nil, err
				}
				messages = append(messages, m)
			}
			return messages, scanner.Err()
		}
	}
	return nil, fmt.Errorf("messages.jsonl not found")
}

func readConnections(r *zip.Reader) ([]model.ConnectionProfile, error) {
	for _, f := range r.File {
		if f.Name == "connections.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			var connections []model.ConnectionProfile
			if err := json.NewDecoder(rc).Decode(&connections); err != nil {
				return nil, err
			}
			return connections, nil
		}
	}
	return nil, fmt.Errorf("connections.json not found")
}

func validateSession(s *model.ChatSession) error {
	if s.ID == "" {
		return fmt.Errorf("session ID is required")
	}
	if s.Name == "" {
		return fmt.Errorf("session name is required")
	}
	s.Name = sanitizeString(s.Name, 100)
	return nil
}

func validateMessage(m *model.ChatMessage) error {
	if m.ID == "" {
		return fmt.Errorf("message ID is required")
	}
	if m.SessionID == "" {
		return fmt.Errorf("message session_id is required")
	}
	if m.Role != "user" && m.Role != "assistant" {
		return fmt.Errorf("invalid message role: %s", m.Role)
	}
	if !utf8.ValidString(m.Content) {
		return fmt.Errorf("message content is not valid UTF-8")
	}
	m.Content = sanitizeString(m.Content, 0)
	return nil
}

func sanitizeString(s string, maxLen int) string {
	// Remove control characters except standard whitespace
	var result []rune
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' || r == ' ' || (!unicode.IsControl(r)) {
			result = append(result, r)
		}
	}
	s = string(result)

	if maxLen > 0 && len(s) > maxLen {
		// Truncate by runes to avoid cutting multi-byte characters
		runes := []rune(s)
		if len(runes) > maxLen {
			s = string(runes[:maxLen])
		}
	}
	return s
}

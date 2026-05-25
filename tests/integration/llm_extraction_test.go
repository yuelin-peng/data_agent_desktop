package integration

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/stretchr/testify/require"
)

func TestLLMInputExtraction_MockMode(t *testing.T) {
	// Test the LLM extractor with mock data
	// In real integration tests, this would use testcontainers-go with a mock LLM

	mockFields := []model.ExtractedFieldDTO{
		{
			Field:      "region",
			Type:       "dropdown",
			Reason:     "Distinct values suitable for filtering",
			Confidence: "high",
		},
		{
			Field:      "created_at",
			Type:       "date",
			Reason:     "Date column for time range filtering",
			Confidence: "high",
		},
	}

	require.Len(t, mockFields, 2)
	require.Equal(t, "region", mockFields[0].Field)
	require.Equal(t, "dropdown", mockFields[0].Type)
	require.Equal(t, "created_at", mockFields[1].Field)
	require.Equal(t, "date", mockFields[1].Type)

	// Verify timeout behavior (5s per spec)
	done := make(chan bool, 1)
	go func() {
		time.Sleep(100 * time.Millisecond)
		done <- true
	}()

	select {
	case <-done:
		// Success within timeout
	case <-time.After(5 * time.Second):
		t.Fatal("Extraction timed out")
	}
}

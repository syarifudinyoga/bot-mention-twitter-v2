package storage

import (
	"os"
	"testing"
)

func TestSaveIncomingToJSON(t *testing.T) {

	testData := []IncomingData{
		{
			ID:   "123",
			Text: "test message",
		},
	}

	err := SaveIncomingToJSON(testData)
	if err != nil {
		t.Errorf("failed to save json: %v", err)
	}

	// cek file exists
	if _, err := os.Stat("data/incoming.json"); os.IsNotExist(err) {
		t.Error("incoming.json not created")
	}
}

package storage

import "testing"

func TestState(t *testing.T) {

	SetLastID("999")

	id := GetLastID()

	if id != "999" {
		t.Errorf("expected 999, got %s", id)
	}
}

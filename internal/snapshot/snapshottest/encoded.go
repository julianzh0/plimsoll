package snapshottest

import (
	"encoding/json"
	"testing"
)

// Encoded is a value as JSON, for comparing values that hold pointers: the encoding follows them, a printed form
// shows their addresses. Unexported fields are left out, so a test compares those apart.
func Encoded(t testing.TB, v any) string {
	t.Helper()
	encoded, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encoding %T: %v", v, err)
	}
	return string(encoded)
}

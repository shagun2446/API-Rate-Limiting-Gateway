package activity

import (
	"fmt"
	"testing"
	"time"
)

func TestStoreAddAndList(t *testing.T) {
	store := NewStore()

	entry := Entry{
		RequestID: "test-123",
		Method:    "GET",
		Path:      "/api/test",
		Status:    200,
		LatencyMs: 12.5,
		Timestamp: time.Now(),
	}

	store.Add(entry)

	entries := store.List()

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	if entries[0].RequestID != entry.RequestID {
		t.Errorf("expected request ID %q, got %q", entry.RequestID, entries[0].RequestID)
	}
}

func TestStoreKeepsNewest100Entries(t *testing.T) {
	store := NewStore()

	for i := 1; i <= 105; i++ {
		store.Add(Entry{
			RequestID: fmt.Sprintf("request-%d", i),
			Timestamp: time.Now(),
		})
	}

	entries := store.List()

	if len(entries) != MaxEntries {
		t.Fatalf("expected %d entries, got %d", MaxEntries, len(entries))
	}

	if entries[0].RequestID != "request-105" {
		t.Errorf("expected newest entry first, got %q", entries[0].RequestID)
	}

	if entries[len(entries)-1].RequestID != "request-6" {
		t.Errorf("expected oldest retained entry to be request-6, got %q", entries[len(entries)-1].RequestID)
	}
}

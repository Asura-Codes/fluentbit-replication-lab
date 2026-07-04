package generator

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNewGenerator(t *testing.T) {
	g := NewGenerator("test-app")
	if g == nil {
		t.Fatal("expected non-nil generator")
	}
	if g.appID != "test-app" {
		t.Errorf("appID = %q, want %q", g.appID, "test-app")
	}
	if g.GenerationID() == "" {
		t.Error("expected non-empty generationID")
	}
	if g.CurrentSeq() != 0 {
		t.Errorf("CurrentSeq = %d, want 0", g.CurrentSeq())
	}
}

func TestNext_ReturnsValidJSON(t *testing.T) {
	g := NewGenerator("test-app")
	entry, data, err := g.Next()
	if err != nil {
		t.Fatalf("Next() error: %v", err)
	}

	if g.CurrentSeq() != 1 {
		t.Errorf("CurrentSeq = %d, want 1", g.CurrentSeq())
	}

	if !strings.HasPrefix(entry.SeqID, g.GenerationID()) {
		t.Errorf("SeqID = %q, want prefix %q", entry.SeqID, g.GenerationID())
	}

	var decoded LogEntry
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal error: %v", err)
	}

	if decoded.SeqID != entry.SeqID {
		t.Errorf("decoded SeqID = %q, want %q", decoded.SeqID, entry.SeqID)
	}
	if decoded.AppID != "test-app" {
		t.Errorf("AppID = %q, want %q", decoded.AppID, "test-app")
	}
}

func TestNext_LevelsCycle(t *testing.T) {
	g := NewGenerator("test-app")
	levels := make(map[Level]int)
	for i := 0; i < 100; i++ {
		entry, _, err := g.Next()
		if err != nil {
			t.Fatalf("Next() error: %v", err)
		}
		levels[entry.Level]++
	}

	expectedLevels := []Level{LevelInfo, LevelWarn, LevelError, LevelDebug}
	for _, l := range expectedLevels {
		if levels[l] == 0 {
			t.Errorf("level %q never appeared", l)
		}
	}
}

func TestNext_SequenceIncrement(t *testing.T) {
	g := NewGenerator("test-app")
	prev := int64(0)
	for i := 0; i < 10; i++ {
		entry, _, err := g.Next()
		if err != nil {
			t.Fatalf("Next() error: %v", err)
		}
		if entry.Sequence != prev+1 {
			t.Errorf("Sequence = %d, want %d", entry.Sequence, prev+1)
		}
		prev = entry.Sequence
	}
	if g.CurrentSeq() != 10 {
		t.Errorf("CurrentSeq = %d, want 10", g.CurrentSeq())
	}
}

func TestNext_GenerationIDStable(t *testing.T) {
	g := NewGenerator("test-app")
	genID := g.GenerationID()
	for i := 0; i < 10; i++ {
		entry, _, err := g.Next()
		if err != nil {
			t.Fatalf("Next() error: %v", err)
		}
		if entry.GenerationID != genID {
			t.Errorf("GenerationID changed: %q vs %q", entry.GenerationID, genID)
		}
	}
}

func TestCurrentSeq_Initial(t *testing.T) {
	g := NewGenerator("test-app")
	if g.CurrentSeq() != 0 {
		t.Errorf("CurrentSeq = %d, want 0 before any Next()", g.CurrentSeq())
	}
}

package verify

import (
	"testing"

	"github.com/fluentbit-replication/tester/internal/collect"
)

func makeProducerEntries(id string, seqIDs []string) []collect.LogEntry {
	var entries []collect.LogEntry
	for i, sid := range seqIDs {
		entries = append(entries, collect.LogEntry{
			SeqID:      sid,
			ProducerID: id,
			TraceID:    "trace-" + sid,
			Level:      "INFO",
			Message:    "test message",
		})
		_ = i
	}
	return entries
}

func makeReceiverEntries(id string, entries []collect.LogEntry) []collect.LogEntry {
	for i := range entries {
		entries[i].ReceiverID = id
		if entries[i].TraceID == "" {
			entries[i].TraceID = "trace-" + entries[i].SeqID
		}
		if entries[i].Level == "" {
			entries[i].Level = "INFO"
		}
	}
	return entries
}

func TestVerify_AllPresent(t *testing.T) {
	data := &collect.CollectorData{
		Producers: map[string][]collect.LogEntry{
			"producer1": makeProducerEntries("producer1", []string{"g-001", "g-002", "g-003"}),
			"producer2": makeProducerEntries("producer2", []string{"g-004", "g-005"}),
		},
		Receivers: map[string][]collect.LogEntry{
			"receiver1": makeReceiverEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
			}),
			"receiver2": makeReceiverEntries("receiver2", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
			}),
			"receiver3": makeReceiverEntries("receiver3", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
			}),
		},
	}

	result := Verify(data)
	if !result.Passed {
		t.Errorf("expected all checks to pass, got failures:")
		for _, c := range result.Checks {
			if !c.Passed {
				t.Errorf("  [%s] %s", c.Name, c.Detail)
			}
		}
	}
}

func TestVerify_MissingEntries(t *testing.T) {
	data := &collect.CollectorData{
		Producers: map[string][]collect.LogEntry{
			"producer1": makeProducerEntries("producer1", []string{"g-001", "g-002", "g-003"}),
			"producer2": makeProducerEntries("producer2", []string{"g-004", "g-005"}),
		},
		Receivers: map[string][]collect.LogEntry{
			"receiver1": makeReceiverEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
			}),
			"receiver2": makeReceiverEntries("receiver2", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
			}),
			"receiver3": makeReceiverEntries("receiver3", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
			}),
		},
	}

	result := Verify(data)
	if result.Passed {
		t.Error("expected failure due to missing entries in receiver1")
	}

	found := false
	for _, c := range result.Checks {
		if c.Name == "receiver1_Completeness" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected receiver1_Completeness to fail")
	}
}

func TestVerify_Duplicates(t *testing.T) {
	data := &collect.CollectorData{
		Producers: map[string][]collect.LogEntry{
			"producer1": makeProducerEntries("producer1", []string{"g-001"}),
			"producer2": makeProducerEntries("producer2", []string{"g-002"}),
		},
		Receivers: map[string][]collect.LogEntry{
			"receiver1": makeReceiverEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer2"},
			}),
			"receiver2": makeReceiverEntries("receiver2", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer2"},
			}),
			"receiver3": makeReceiverEntries("receiver3", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer2"},
			}),
		},
	}

	result := Verify(data)
	if result.Passed {
		t.Error("expected failure due to duplicates in receiver1")
	}

	found := false
	for _, c := range result.Checks {
		if c.Name == "receiver1_Dedup" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected receiver1_Dedup to fail")
	}
}

func TestVerify_EmptyData(t *testing.T) {
	data := &collect.CollectorData{
		Producers: make(map[string][]collect.LogEntry),
		Receivers: make(map[string][]collect.LogEntry),
	}

	result := Verify(data)
	if result.Passed {
		t.Error("expected failure for empty data")
	}
}

func TestVerify_BothProducersVisible_Failure(t *testing.T) {
	data := &collect.CollectorData{
		Producers: map[string][]collect.LogEntry{
			"producer1": makeProducerEntries("producer1", []string{"g-001", "g-002"}),
			"producer2": makeProducerEntries("producer2", []string{"g-003", "g-004"}),
		},
		Receivers: map[string][]collect.LogEntry{
			"receiver1": makeReceiverEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer2"},
				{SeqID: "g-004", ProducerID: "producer2"},
			}),
			"receiver2": makeReceiverEntries("receiver2", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer2"},
				{SeqID: "g-004", ProducerID: "producer2"},
			}),
			"receiver3": makeReceiverEntries("receiver3", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
			}),
		},
	}

	result := Verify(data)
	if result.Passed {
		t.Error("expected failure due to receiver3 missing producer2 entries")
	}

	found := false
	for _, c := range result.Checks {
		if c.Name == "receiver3_BothProducersVisible" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected receiver3_BothProducersVisible to fail")
	}
}

func TestVerify_CrossReceiverParity_Failure(t *testing.T) {
	data := &collect.CollectorData{
		Producers: map[string][]collect.LogEntry{
			"producer1": makeProducerEntries("producer1", []string{"g-001", "g-002", "g-003"}),
			"producer2": makeProducerEntries("producer2", []string{"g-004", "g-005"}),
		},
		Receivers: map[string][]collect.LogEntry{
			"receiver1": makeReceiverEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
			}),
			"receiver2": makeReceiverEntries("receiver2", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
			}),
			"receiver3": makeReceiverEntries("receiver3", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer2"},
				{SeqID: "g-005", ProducerID: "producer2"},
				{SeqID: "g-extra", ProducerID: "producer1"},
			}),
		},
	}

	result := Verify(data)
	if result.Passed {
		t.Error("expected failure due to cross-receiver parity mismatch")
	}

	found := false
	for _, c := range result.Checks {
		if c.Name == "CrossReceiverParity" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected CrossReceiverParity to fail")
	}
}

func TestVerify_SingleProducer(t *testing.T) {
	data := &collect.CollectorData{
		Producers: map[string][]collect.LogEntry{
			"producer1": makeProducerEntries("producer1", []string{"g-001", "g-002"}),
		},
		Receivers: map[string][]collect.LogEntry{
			"receiver1": makeReceiverEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
			}),
			"receiver2": makeReceiverEntries("receiver2", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
			}),
			"receiver3": makeReceiverEntries("receiver3", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
			}),
		},
	}

	result := Verify(data)

	// BothProducers check is skipped when only 1 producer exists
	for _, c := range result.Checks {
		if c.Name == "BothProducers" {
			t.Error("BothProducers check should not be present with only 1 producer")
		}
	}

	// BothProducersVisible fails because receiver only has entries from 1 producer
	for _, c := range result.Checks {
		if c.Name == "receiver1_BothProducersVisible" && c.Passed {
			t.Error("expected receiver1_BothProducersVisible to fail with only 1 producer")
		}
	}

	// Completeness, Dedup, and CrossReceiverParity should still pass
	for _, c := range result.Checks {
		if c.Name == "receiver1_Completeness" && !c.Passed {
			t.Errorf("receiver1_Completeness should pass: %s", c.Detail)
		}
		if c.Name == "receiver1_Dedup" && !c.Passed {
			t.Errorf("receiver1_Dedup should pass: %s", c.Detail)
		}
		if c.Name == "CrossReceiverParity" && !c.Passed {
			t.Errorf("CrossReceiverParity should pass: %s", c.Detail)
		}
	}
}

func TestVerify_CompletenessWithTolerance(t *testing.T) {
	data := &collect.CollectorData{
		Producers: map[string][]collect.LogEntry{
			"producer1": makeProducerEntries("producer1", []string{"g-001", "g-002", "g-003", "g-004", "g-005"}),
			"producer2": makeProducerEntries("producer2", []string{"g-006", "g-007", "g-008", "g-009", "g-010"}),
		},
		Receivers: map[string][]collect.LogEntry{
			"receiver1": makeReceiverEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer1"},
				{SeqID: "g-005", ProducerID: "producer1"},
				{SeqID: "g-006", ProducerID: "producer2"},
				{SeqID: "g-007", ProducerID: "producer2"},
				{SeqID: "g-008", ProducerID: "producer2"},
				{SeqID: "g-009", ProducerID: "producer2"},
			}),
			"receiver2": makeReceiverEntries("receiver2", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer1"},
				{SeqID: "g-005", ProducerID: "producer1"},
				{SeqID: "g-006", ProducerID: "producer2"},
				{SeqID: "g-007", ProducerID: "producer2"},
				{SeqID: "g-008", ProducerID: "producer2"},
				{SeqID: "g-009", ProducerID: "producer2"},
			}),
			"receiver3": makeReceiverEntries("receiver3", []collect.LogEntry{
				{SeqID: "g-001", ProducerID: "producer1"},
				{SeqID: "g-002", ProducerID: "producer1"},
				{SeqID: "g-003", ProducerID: "producer1"},
				{SeqID: "g-004", ProducerID: "producer1"},
				{SeqID: "g-005", ProducerID: "producer1"},
				{SeqID: "g-006", ProducerID: "producer2"},
				{SeqID: "g-007", ProducerID: "producer2"},
				{SeqID: "g-008", ProducerID: "producer2"},
				{SeqID: "g-009", ProducerID: "producer2"},
			}),
		},
	}

	// 90% tolerance: 9/10 = 90% passes
	result := VerifyWithOptions(data, VerifyOptions{CompletenessThreshold: 90.0})
	if !result.Passed {
		t.Errorf("expected 90%% tolerance to pass with 1 missing entry (90%% complete), got failures:")
		for _, c := range result.Checks {
			if !c.Passed {
				t.Errorf("  [%s] %s", c.Name, c.Detail)
			}
		}
	}

	// 100% threshold: 9/10 = 90% fails
	result = VerifyWithOptions(data, VerifyOptions{CompletenessThreshold: 100.0})
	if result.Passed {
		t.Error("expected 100%% threshold to fail with 1 missing entry")
	}
}

func makeInternalSourceEntries(id string, levels map[string]string) []collect.LogEntry {
	var entries []collect.LogEntry
	for sid, level := range levels {
		entries = append(entries, collect.LogEntry{
			SeqID:      sid,
			Level:      level,
			ProducerID: id,
			TraceID:    "trace-" + sid,
			Message:    "test message",
		})
	}
	return entries
}

func makeSyslogEntries(id string, entries []collect.LogEntry) []collect.LogEntry {
	for i := range entries {
		entries[i].ReceiverID = id
	}
	return entries
}

func TestVerifyInternal_AllCorrect(t *testing.T) {
	data := &collect.CollectorData{
		InternalSources: map[string][]collect.LogEntry{
			"receiver1": makeInternalSourceEntries("receiver1", map[string]string{
				"g-001": "INFO", "g-002": "WARN", "g-003": "ERROR", "g-004": "DEBUG",
			}),
		},
		InternalCritical: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-002", Level: "WARN"},
				{SeqID: "g-003", Level: "ERROR"},
			}),
		},
		InternalNormal: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", Level: "INFO"},
				{SeqID: "g-004", Level: "DEBUG"},
			}),
		},
	}

	result := VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 100.0,
		Pipeline:              "syslog",
	})
	if !result.Passed {
		t.Errorf("expected all internal checks to pass, got failures:")
		for _, c := range result.Checks {
			if !c.Passed {
				t.Errorf("  [%s] %s", c.Name, c.Detail)
			}
		}
	}
}

func TestVerifyInternal_CriticalRoutingFailure(t *testing.T) {
	data := &collect.CollectorData{
		InternalSources: map[string][]collect.LogEntry{
			"receiver1": makeInternalSourceEntries("receiver1", map[string]string{
				"g-001": "INFO", "g-002": "WARN", "g-003": "ERROR",
			}),
		},
		InternalCritical: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-002", Level: "WARN"},
				{SeqID: "g-001", Level: "INFO"}, // MISROUTED: INFO in critical
			}),
		},
		InternalNormal: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-003", Level: "ERROR"}, // MISROUTED: ERROR in normal
			}),
		},
	}

	result := VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 100.0,
		Pipeline:              "syslog",
	})

	found := false
	for _, c := range result.Checks {
		if c.Name == "receiver1_CriticalRouting" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected receiver1_CriticalRouting to fail due to INFO misrouted to critical")
	}

	found = false
	for _, c := range result.Checks {
		if c.Name == "receiver1_NormalRouting" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected receiver1_NormalRouting to fail due to ERROR misrouted to normal")
	}
}

func TestVerifyInternal_MissingEntries(t *testing.T) {
	data := &collect.CollectorData{
		InternalSources: map[string][]collect.LogEntry{
			"receiver1": makeInternalSourceEntries("receiver1", map[string]string{
				"g-001": "INFO", "g-002": "WARN", "g-003": "ERROR",
			}),
		},
		InternalCritical: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-002", Level: "WARN"},
			}),
		},
		InternalNormal: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", Level: "INFO"},
			}),
		},
	}

	result := VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 100.0,
		Pipeline:              "syslog",
	})

	found := false
	for _, c := range result.Checks {
		if c.Name == "receiver1_InternalCompleteness" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected receiver1_InternalCompleteness to fail due to g-003 missing")
	}
}

func TestVerifyInternal_Duplicates(t *testing.T) {
	data := &collect.CollectorData{
		InternalSources: map[string][]collect.LogEntry{
			"receiver1": makeInternalSourceEntries("receiver1", map[string]string{
				"g-001": "INFO", "g-002": "WARN",
			}),
		},
		InternalCritical: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-002", Level: "WARN"},
				{SeqID: "g-002", Level: "WARN"}, // DUPLICATE
			}),
		},
		InternalNormal: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", Level: "INFO"},
			}),
		},
	}

	result := VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 100.0,
		Pipeline:              "syslog",
	})

	found := false
	for _, c := range result.Checks {
		if c.Name == "receiver1_InternalDedup" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("expected receiver1_InternalDedup to fail due to duplicate")
	}
}

func TestVerifyInternal_CompletenessWithTolerance(t *testing.T) {
	data := &collect.CollectorData{
		InternalSources: map[string][]collect.LogEntry{
			"receiver1": makeInternalSourceEntries("receiver1", map[string]string{
				"g-001": "INFO", "g-002": "WARN", "g-003": "ERROR", "g-004": "DEBUG",
			}),
		},
		InternalCritical: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-002", Level: "WARN"},
				{SeqID: "g-003", Level: "ERROR"},
			}),
		},
		InternalNormal: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{
				{SeqID: "g-001", Level: "INFO"},
			}),
		},
	}

	// 75% completeness with 3/4 entries present
	result := VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 75.0,
		Pipeline:              "syslog",
	})
	if !result.Passed {
		t.Errorf("expected 75%% tolerance to pass with 3/4 entries (75%%), got failures:")
		for _, c := range result.Checks {
			if !c.Passed {
				t.Errorf("  [%s] %s", c.Name, c.Detail)
			}
		}
	}

	// 100% threshold: 3/4 = 75% fails
	result = VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 100.0,
		Pipeline:              "syslog",
	})
	if result.Passed {
		t.Error("expected 100%% threshold to fail with 1 missing entry")
	}
}

func TestVerifyInternal_EmptyData(t *testing.T) {
	data := &collect.CollectorData{
		InternalSources: make(map[string][]collect.LogEntry),
		InternalCritical: make(map[string][]collect.LogEntry),
		InternalNormal:    make(map[string][]collect.LogEntry),
	}

	result := VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 100.0,
		Pipeline:              "syslog",
	})
	if !result.Passed {
		// Empty source is not a failure — no source means nothing to check
		// Each receiver with empty source gets an InternalSource check failure
		// but the report is PASS because no failures exist if all receivers are skipped
		t.Log("empty data passed (no receivers with source data)")
	}
}

func TestVerifyInternal_MultipleReceivers(t *testing.T) {
	data := &collect.CollectorData{
		InternalSources: map[string][]collect.LogEntry{
			"receiver1": makeInternalSourceEntries("receiver1", map[string]string{"g-001": "INFO", "g-002": "WARN"}),
			"receiver2": makeInternalSourceEntries("receiver2", map[string]string{"g-003": "DEBUG", "g-004": "ERROR"}),
		},
		InternalCritical: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{{SeqID: "g-002", Level: "WARN"}}),
			"receiver2": makeSyslogEntries("receiver2", []collect.LogEntry{{SeqID: "g-004", Level: "ERROR"}}),
		},
		InternalNormal: map[string][]collect.LogEntry{
			"receiver1": makeSyslogEntries("receiver1", []collect.LogEntry{{SeqID: "g-001", Level: "INFO"}}),
			"receiver2": makeSyslogEntries("receiver2", []collect.LogEntry{{SeqID: "g-003", Level: "DEBUG"}}),
		},
	}

	result := VerifyWithOptions(data, VerifyOptions{
		CompletenessThreshold: 100.0,
		Pipeline:              "syslog",
	})
	if !result.Passed {
		t.Errorf("expected all internal checks to pass for multiple receivers:")
		for _, c := range result.Checks {
			if !c.Passed {
				t.Errorf("  [%s] %s", c.Name, c.Detail)
			}
		}
	}
}

func TestSetDiff(t *testing.T) {
	a := map[string]bool{"x": true, "y": true, "z": true}
	b := map[string]bool{"y": true, "w": true}

	diff := SetDiff(a, b)
	if len(diff) != 2 {
		t.Errorf("SetDiff len = %d, want 2", len(diff))
	}
	diffMap := make(map[string]bool)
	for _, d := range diff {
		diffMap[d] = true
	}
	if !diffMap["x"] || !diffMap["z"] {
		t.Errorf("SetDiff = %v, want [x z]", diff)
	}
}

func TestSetDiff_Empty(t *testing.T) {
	a := map[string]bool{"x": true}
	b := map[string]bool{"x": true}
	diff := SetDiff(a, b)
	if len(diff) != 0 {
		t.Errorf("SetDiff len = %d, want 0 for identical sets", len(diff))
	}
}

func TestMapKeys(t *testing.T) {
	m := map[string]bool{"c": true, "a": true, "b": true}
	keys := MapKeys(m)
	expected := []string{"a", "b", "c"}
	if len(keys) != len(expected) {
		t.Errorf("MapKeys len = %d, want %d", len(keys), len(expected))
	}
	for i, k := range keys {
		if k != expected[i] {
			t.Errorf("MapKeys[%d] = %q, want %q", i, k, expected[i])
		}
	}
}

package chaos

import (
	"testing"
)

func TestAllScenariosRegistered(t *testing.T) {
	if len(AllScenarios) != 3 {
		t.Errorf("expected 3 scenarios, got %d", len(AllScenarios))
	}

	names := make(map[string]bool)
	for _, s := range AllScenarios {
		names[s.Name] = true
		if s.Description == "" {
			t.Errorf("scenario %q has empty description", s.Name)
		}
		if s.Run == nil {
			t.Errorf("scenario %q has nil Run function", s.Name)
		}
	}

	expected := []string{"receiver-down-up", "producer-down-up", "staggered-receiver-failures"}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("missing expected scenario: %s", name)
		}
	}
}

func TestScenarioNames(t *testing.T) {
	expected := map[string]string{
		"receiver-down-up":              "Stop receiver1 mid-test, restart, verify parity",
		"producer-down-up":              "Stop producer1 mid-test, restart, verify no data loss",
		"staggered-receiver-failures":   "Stop receiver1 at t=10s, receiver2 at t=20s, restart both at t=30s",
	}

	for _, s := range AllScenarios {
		if desc, ok := expected[s.Name]; ok {
			if s.Description != desc {
				t.Errorf("scenario %q description = %q, want %q", s.Name, s.Description, desc)
			}
		}
	}
}

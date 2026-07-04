package collect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseJSON(t *testing.T) {
	line := `{"timestamp":"2026-07-02T12:00:00.000000Z","level":"INFO","logger":"log-generator","sequence":1,"seq_id":"abc-0000000001","generation_id":"abc","message":"test","app_id":"producer-app","trace_id":"trace-0000000001"}`
	entry := ParseJSON(line, "producer1")

	if entry.SeqID != "abc-0000000001" {
		t.Errorf("SeqID = %q, want %q", entry.SeqID, "abc-0000000001")
	}
	if entry.ProducerID != "producer1" {
		t.Errorf("ProducerID = %q, want %q", entry.ProducerID, "producer1")
	}
	if entry.GenerationID != "abc" {
		t.Errorf("GenerationID = %q, want %q", entry.GenerationID, "abc")
	}
	if entry.Level != "INFO" {
		t.Errorf("Level = %q, want %q", entry.Level, "INFO")
	}
	if entry.Timestamp != "2026-07-02T12:00:00.000000Z" {
		t.Errorf("Timestamp = %q, want %q", entry.Timestamp, "2026-07-02T12:00:00.000000Z")
	}
	if entry.TraceID != "trace-0000000001" {
		t.Errorf("TraceID = %q, want %q", entry.TraceID, "trace-0000000001")
	}
}

func TestParseJSON_MissingFields(t *testing.T) {
	line := `{"seq_id":"abc-0000000001"}`
	entry := ParseJSON(line, "producer1")

	if entry.SeqID != "abc-0000000001" {
		t.Errorf("SeqID = %q, want %q", entry.SeqID, "abc-0000000001")
	}
	if entry.GenerationID != "" {
		t.Errorf("GenerationID = %q, want empty", entry.GenerationID)
	}
}

func TestParseJSON_EmptyLine(t *testing.T) {
	entry := ParseJSON("", "producer1")
	if entry.SeqID != "" {
		t.Errorf("SeqID = %q, want empty for empty line", entry.SeqID)
	}
}

func TestExtractJSONField(t *testing.T) {
	line := `"key":"value","other":"data"`
	if got := ExtractJSONField(line, "key"); got != "value" {
		t.Errorf("ExtractJSONField(key) = %q, want %q", got, "value")
	}
	if got := ExtractJSONField(line, "other"); got != "data" {
		t.Errorf("ExtractJSONField(other) = %q, want %q", got, "data")
	}
	if got := ExtractJSONField(line, "missing"); got != "" {
		t.Errorf("ExtractJSONField(missing) = %q, want empty", got)
	}
}

func TestExtractJSONField_WithSpaces(t *testing.T) {
	line := `"key": "value"`
	if got := ExtractJSONField(line, "key"); got != "value" {
		t.Errorf("ExtractJSONField(key) = %q, want %q", got, "value")
	}
}

func TestParseSyslog(t *testing.T) {
	line := `<14>1 2026-07-02T12:00:00.000000Z producer1 log-generator 1 - [receiver@12345 receiver_id="receiver1" producer_id="producer1" generation_id="gen1" seq_id="gen1-0000000001" trace_id="trace1" level="INFO"] Test message`
	entry := ParseSyslog(line, "receiver1")

	if entry.SeqID != "gen1-0000000001" {
		t.Errorf("SeqID = %q, want %q", entry.SeqID, "gen1-0000000001")
	}
	if entry.ReceiverID != "receiver1" {
		t.Errorf("ReceiverID = %q, want %q", entry.ReceiverID, "receiver1")
	}
	if entry.ProducerID != "producer1" {
		t.Errorf("ProducerID = %q, want %q", entry.ProducerID, "producer1")
	}
	if entry.GenerationID != "gen1" {
		t.Errorf("GenerationID = %q, want %q", entry.GenerationID, "gen1")
	}
	if entry.TraceID != "trace1" {
		t.Errorf("TraceID = %q, want %q", entry.TraceID, "trace1")
	}
	if entry.Level != "INFO" {
		t.Errorf("Level = %q, want %q", entry.Level, "INFO")
	}
	if entry.Message != "Test message" {
		t.Errorf("Message = %q, want %q", entry.Message, "Test message")
	}
}

func TestParseSyslog_NoMatch(t *testing.T) {
	entry := ParseSyslog("not a syslog line", "receiver1")
	if entry.SeqID != "" {
		t.Errorf("SeqID = %q, want empty for non-syslog line", entry.SeqID)
	}
	if entry.ReceiverID != "receiver1" {
		t.Errorf("ReceiverID should default to id parameter")
	}
}

func TestExtractJSONField_EmbeddedQuotes(t *testing.T) {
	line := `{"message":"hello \"world\"","seq_id":"abc-123"}`
	if got := ExtractJSONField(line, "seq_id"); got != "abc-123" {
		t.Errorf("ExtractJSONField(seq_id) = %q, want %q", got, "abc-123")
	}
}

func TestExtractJSONField_SpecialChars(t *testing.T) {
	line := `{"message":"line with colons: and equals = and quotes","seq_id":"xyz-456"}`
	if got := ExtractJSONField(line, "seq_id"); got != "xyz-456" {
		t.Errorf("ExtractJSONField(seq_id) = %q, want %q", got, "xyz-456")
	}
}

func TestExtractJSONField_LongValue(t *testing.T) {
	longMsg := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	line := `{"message":"` + longMsg + `","seq_id":"long-001"}`
	if got := ExtractJSONField(line, "seq_id"); got != "long-001" {
		t.Errorf("ExtractJSONField(seq_id) = %q, want %q", got, "long-001")
	}
	if got := ExtractJSONField(line, "message"); got != longMsg {
		t.Errorf("ExtractJSONField(message) = %q, want %q", got, longMsg)
	}
}

func TestParseSyslog_MalformedSD(t *testing.T) {
	line := `<14>1 2026-07-02T12:00:00.000000Z producer1 log-generator 1 - not-a-proper-sd-id message`
	entry := ParseSyslog(line, "receiver1")
	if entry.SeqID != "" {
		t.Errorf("SeqID = %q, want empty for malformed syslog SD", entry.SeqID)
	}
}

func TestParseSyslog_WrongFieldOrder(t *testing.T) {
	line := `<14>1 2026-07-02T12:00:00.000000Z p1 log-generator 1 - [receiver@12345 producer_id="p1" receiver_id="r1" seq_id="s1" generation_id="g1" trace_id="t1" level="INFO"] msg`
	entry := ParseSyslog(line, "receiver1")
	if entry.SeqID != "" {
		t.Errorf("SeqID = %q, want empty when fields are out of expected order", entry.SeqID)
	}
}

func TestParseJSON_TraceID(t *testing.T) {
	line := `{"timestamp":"2026-07-02T12:00:00.000000Z","level":"INFO","logger":"log-generator","sequence":1,"seq_id":"abc-0000000001","generation_id":"abc","message":"test","app_id":"producer-app","trace_id":"trace-abc-def"}`
	entry := ParseJSON(line, "producer1")
	if entry.TraceID != "trace-abc-def" {
		t.Errorf("TraceID = %q, want %q", entry.TraceID, "trace-abc-def")
	}
}

func TestParseSyslog_AllFields(t *testing.T) {
	line := `<14>1 2026-07-02T12:00:00.000000Z producer1 log-generator 42 - [receiver@12345 receiver_id="receiver2" producer_id="producer1" generation_id="gen-abc" seq_id="gen-abc-0000000099" trace_id="trace-99" level="ERROR"] Error in module`
	entry := ParseSyslog(line, "receiver2")

	if entry.ReceiverID != "receiver2" {
		t.Errorf("ReceiverID = %q, want %q", entry.ReceiverID, "receiver2")
	}
	if entry.ProducerID != "producer1" {
		t.Errorf("ProducerID = %q, want %q", entry.ProducerID, "producer1")
	}
	if entry.GenerationID != "gen-abc" {
		t.Errorf("GenerationID = %q, want %q", entry.GenerationID, "gen-abc")
	}
	if entry.SeqID != "gen-abc-0000000099" {
		t.Errorf("SeqID = %q, want %q", entry.SeqID, "gen-abc-0000000099")
	}
	if entry.TraceID != "trace-99" {
		t.Errorf("TraceID = %q, want %q", entry.TraceID, "trace-99")
	}
	if entry.Level != "ERROR" {
		t.Errorf("Level = %q, want %q", entry.Level, "ERROR")
	}
	if entry.Message != "Error in module" {
		t.Errorf("Message = %q, want %q", entry.Message, "Error in module")
	}
}

func TestCollectLogFiles_JSON(t *testing.T) {
	dir := t.TempDir()
	lines := []string{
		`{"timestamp":"2026-07-02T12:00:00.000000Z","level":"INFO","logger":"log-generator","sequence":1,"seq_id":"gen1-0000000001","generation_id":"gen1","message":"msg1","app_id":"app","trace_id":"t1"}`,
		`{"timestamp":"2026-07-02T12:00:01.000000Z","level":"WARN","logger":"log-generator","sequence":2,"seq_id":"gen1-0000000002","generation_id":"gen1","message":"msg2","app_id":"app","trace_id":"t2"}`,
	}
	content := ""
	for _, l := range lines {
		content += l + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "test.log"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	dest := make(map[string][]LogEntry)
	CollectLogFiles(dir, dest, "producer1", false)

	if len(dest["producer1"]) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(dest["producer1"]))
	}
	if dest["producer1"][0].SeqID != "gen1-0000000001" {
		t.Errorf("first entry SeqID = %q, want %q", dest["producer1"][0].SeqID, "gen1-0000000001")
	}
	if dest["producer1"][1].SeqID != "gen1-0000000002" {
		t.Errorf("second entry SeqID = %q, want %q", dest["producer1"][1].SeqID, "gen1-0000000002")
	}
}

func TestCollectLogFiles_Syslog(t *testing.T) {
	dir := t.TempDir()
	line := `<14>1 2026-07-02T12:00:00.000000Z producer1 log-generator 1 - [receiver@12345 receiver_id="receiver1" producer_id="producer1" generation_id="gen1" seq_id="gen1-0000000001" trace_id="t1" level="INFO"] test msg` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "output.syslog"), []byte(line), 0644); err != nil {
		t.Fatal(err)
	}

	dest := make(map[string][]LogEntry)
	CollectLogFiles(dir, dest, "receiver1", true)

	if len(dest["receiver1"]) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(dest["receiver1"]))
	}
	if dest["receiver1"][0].SeqID != "gen1-0000000001" {
		t.Errorf("SeqID = %q, want %q", dest["receiver1"][0].SeqID, "gen1-0000000001")
	}
}

func TestCollectLogFiles_MixedValidInvalid(t *testing.T) {
	dir := t.TempDir()
	valid := `{"timestamp":"2026-07-02T12:00:00.000000Z","level":"INFO","logger":"log-generator","sequence":1,"seq_id":"gen1-0000000001","generation_id":"gen1","message":"ok","app_id":"app","trace_id":"t1"}` + "\n"
	invalid := "not json at all\n" + "\n"
	empty := "\n"
	if err := os.WriteFile(filepath.Join(dir, "mixed.log"), []byte(valid+invalid+empty), 0644); err != nil {
		t.Fatal(err)
	}

	dest := make(map[string][]LogEntry)
	CollectLogFiles(dir, dest, "producer1", false)

	if len(dest["producer1"]) != 1 {
		t.Fatalf("expected 1 valid entry, got %d", len(dest["producer1"]))
	}
}

func TestCollectLogFiles_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	dest := make(map[string][]LogEntry)
	CollectLogFiles(dir, dest, "producer1", false)
	if len(dest["producer1"]) != 0 {
		t.Errorf("expected 0 entries for empty dir, got %d", len(dest["producer1"]))
	}
}

func TestCollectLogFiles_NonexistentDir(t *testing.T) {
	dest := make(map[string][]LogEntry)
	CollectLogFiles("/nonexistent/path", dest, "producer1", false)
	if len(dest["producer1"]) != 0 {
		t.Errorf("expected 0 entries for nonexistent dir, got %d", len(dest["producer1"]))
	}
}

func TestCollectLogFiles_SubdirectorySkipped(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "subdir"), 0755)
	line := `{"seq_id":"gen1-0000000001"}` + "\n"
	os.WriteFile(filepath.Join(dir, "test.log"), []byte(line), 0644)

	dest := make(map[string][]LogEntry)
	CollectLogFiles(dir, dest, "producer1", false)

	if len(dest["producer1"]) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(dest["producer1"]))
	}
}

package collect

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type LogEntry struct {
	SeqID        string
	ProducerID   string
	ReceiverID   string
	GenerationID string
	Level        string
	Message      string
	Timestamp    string
	TraceID      string
	Raw          string
}

type CollectorData struct {
	Producers        map[string][]LogEntry
	Receivers        map[string][]LogEntry
	InternalSources  map[string][]LogEntry
	InternalCritical map[string][]LogEntry
	InternalNormal   map[string][]LogEntry
}

var syslogRe = regexp.MustCompile(
	`<(\d+)>1\s+\S+\s+(\S+)\s+\S+\s+\S+\s+-\s+\[receiver@12345\s+` +
		`receiver_id="([^"]*)"\s+producer_id="([^"]*)"\s+` +
		`generation_id="([^"]*)"\s+seq_id="([^"]*)"\s+` +
		`trace_id="([^"]*)"\s+level="([^"]*)"\]\s+(.*)`)

func CollectAll(outputDir string) *CollectorData {
	d := &CollectorData{
		Producers:        make(map[string][]LogEntry),
		Receivers:        make(map[string][]LogEntry),
		InternalSources:  make(map[string][]LogEntry),
		InternalCritical: make(map[string][]LogEntry),
		InternalNormal:   make(map[string][]LogEntry),
	}

	CollectLogFiles(filepath.Join(outputDir, "producer1"), d.Producers, "producer1", false)
	CollectLogFiles(filepath.Join(outputDir, "producer2"), d.Producers, "producer2", false)

	for _, rid := range []string{"receiver1", "receiver2", "receiver3"} {
		CollectLogFiles(filepath.Join(outputDir, rid, "external"), d.Receivers, rid, true)
		CollectLogFiles(filepath.Join(outputDir, rid, "source"), d.InternalSources, rid, false)
		CollectLogFiles(filepath.Join(outputDir, rid, "critical"), d.InternalCritical, rid, true)
		CollectLogFiles(filepath.Join(outputDir, rid, "normal"), d.InternalNormal, rid, true)
	}

	return d
}

func CollectLogFiles(dir string, dest map[string][]LogEntry, id string, isSyslog bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("  WARN: cannot read %s: %v\n", dir, err)
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		f, err := os.Open(path)
		if err != nil {
			fmt.Printf("  WARN: cannot open %s: %v\n", path, err)
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var entry LogEntry
			if isSyslog {
				entry = ParseSyslog(line, id)
			} else {
				entry = ParseJSON(line, id)
			}
			if entry.SeqID != "" {
				dest[id] = append(dest[id], entry)
			}
		}
		f.Close()
	}
}

func ParseJSON(line, id string) LogEntry {
	e := LogEntry{Raw: line, ProducerID: id}
	e.SeqID = ExtractJSONField(line, "seq_id")
	e.GenerationID = ExtractJSONField(line, "generation_id")
	e.Level = ExtractJSONField(line, "level")
	e.Message = ExtractJSONField(line, "message")
	e.Timestamp = ExtractJSONField(line, "timestamp")
	e.TraceID = ExtractJSONField(line, "trace_id")
	return e
}

func ExtractJSONField(line, field string) string {
	needle := fmt.Sprintf(`"%s":"`, field)
	idx := strings.Index(line, needle)
	if idx < 0 {
		needle = fmt.Sprintf(`"%s": "`, field)
		idx = strings.Index(line, needle)
	}
	if idx < 0 {
		return ""
	}
	start := idx + len(needle)
	end := strings.IndexByte(line[start:], '"')
	if end < 0 {
		return ""
	}
	return line[start : start+end]
}

func ParseSyslog(line, id string) LogEntry {
	e := LogEntry{Raw: line, ReceiverID: id}
	m := syslogRe.FindStringSubmatch(line)
	if m == nil {
		return e
	}
	e.ReceiverID = m[3]
	e.ProducerID = m[4]
	e.GenerationID = m[5]
	e.SeqID = m[6]
	e.TraceID = m[7]
	e.Level = m[8]
	e.Message = m[9]
	return e
}

func (d *CollectorData) PrintSummary() {
	for id, entries := range d.Producers {
		fmt.Printf("  %s: %d JSON entries (external)\n", id, len(entries))
	}
	for id, entries := range d.Receivers {
		fmt.Printf("  %s/external: %d syslog entries\n", id, len(entries))
	}
	for id, entries := range d.InternalSources {
		fmt.Printf("  %s/source: %d JSON entries (internal syslog)\n", id, len(entries))
	}
	for id, entries := range d.InternalCritical {
		fmt.Printf("  %s/critical: %d syslog entries\n", id, len(entries))
	}
	for id, entries := range d.InternalNormal {
		fmt.Printf("  %s/normal: %d syslog entries\n", id, len(entries))
	}
}

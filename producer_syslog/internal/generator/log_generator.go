package generator

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/fluentbit-replication/producer_syslog/internal/uuid"
)

type Level string

const (
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
	LevelDebug Level = "DEBUG"
)

type LogEntry struct {
	Timestamp    string `json:"timestamp"`
	Level        Level  `json:"level"`
	Logger       string `json:"logger"`
	Sequence     int64  `json:"sequence"`
	SeqID        string `json:"seq_id"`
	GenerationID string `json:"generation_id"`
	Message      string `json:"message"`
	AppID        string `json:"app_id"`
	TraceID      string `json:"trace_id"`
}

type Generator struct {
	appID        string
	generationID string
	seq          atomic.Int64
	levels       []Level
}

func NewGenerator(appID string) *Generator {
	return &Generator{
		appID:        appID,
		generationID: uuid.New(),
		levels:       []Level{LevelInfo, LevelWarn, LevelError, LevelDebug},
	}
}

func (g *Generator) Next() (LogEntry, []byte, error) {
	seq := g.seq.Add(1)
	now := time.Now().UTC()

	entry := LogEntry{
		Timestamp:    now.Format("2006-01-02T15:04:05.000000Z"),
		Level:        g.levels[seq%int64(len(g.levels))],
		Logger:       "log-generator",
		Sequence:     seq,
		SeqID:        fmt.Sprintf("%s-%010d", g.generationID, seq),
		GenerationID: g.generationID,
		Message:      fmt.Sprintf("Test log entry #%d generated at %s", seq, now.Format(time.RFC3339Nano)),
		AppID:        g.appID,
		TraceID:      fmt.Sprintf("trace-%010d", seq),
	}

	data, err := json.Marshal(entry)
	return entry, data, err
}

func (g *Generator) CurrentSeq() int64 {
	return g.seq.Load()
}

func (g *Generator) GenerationID() string {
	return g.generationID
}

package sender

import (
	"fmt"
	"net"
	"time"

	"github.com/fluentbit-replication/producer_syslog/internal/generator"
)

type Sender struct {
	addr string
}

func NewSender(addr string) (*Sender, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", addr, err)
	}
	conn.Close()
	return &Sender{addr: addr}, nil
}

func (s *Sender) Send(line string) error {
	conn, err := net.DialTimeout("tcp", s.addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("dial %s: %w", s.addr, err)
	}
	defer conn.Close()
	_, err = fmt.Fprintf(conn, "%s\n", line)
	return err
}

func (s *Sender) Close() error {
	return nil
}

func FormatSyslog(entry generator.LogEntry, receiverID string) string {
	pri := 14
	ver := 1
	ts := entry.Timestamp
	hostname := entry.AppID
	app := entry.Logger
	pid := fmt.Sprintf("%d", entry.Sequence)

	return fmt.Sprintf(
		"<%d>%d %s %s %s %s - [receiver@12345 "+
			"receiver_id=\"%s\" producer_id=\"%s\" "+
			"generation_id=\"%s\" seq_id=\"%s\" "+
			"trace_id=\"%s\" level=\"%s\"] %s",
		pri, ver, ts, hostname, app, pid,
		receiverID, entry.AppID,
		entry.GenerationID, entry.SeqID,
		entry.TraceID, string(entry.Level), entry.Message)
}

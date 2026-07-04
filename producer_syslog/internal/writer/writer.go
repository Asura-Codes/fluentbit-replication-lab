package writer

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Writer struct {
	dir          string
	interval     time.Duration
	mu           sync.Mutex
	currentFile  *os.File
	currentPath  string
	nextRotation time.Time
}

func NewWriter(dir string, interval time.Duration) (*Writer, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("could not resolve source dir: %w", err)
	}
	if err := os.MkdirAll(absDir, 0755); err != nil {
		return nil, fmt.Errorf("could not create source dir: %w", err)
	}

	w := &Writer{
		dir:      absDir,
		interval: interval,
	}

	if err := w.rotate(); err != nil {
		return nil, err
	}

	return w, nil
}

func (w *Writer) Write(data []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if time.Now().UTC().After(w.nextRotation) {
		if err := w.rotate(); err != nil {
			return err
		}
	}

	_, err := w.currentFile.Write(append(data, '\n'))
	return err
}

func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.currentFile != nil {
		return w.currentFile.Close()
	}
	return nil
}

func (w *Writer) rotate() error {
	if w.currentFile != nil {
		w.currentFile.Close()
	}

	now := time.Now().UTC()
	rounded := now.Truncate(w.interval)
	filename := fmt.Sprintf("logs_%s.log", rounded.Format("20060102_150405"))
	path := filepath.Join(w.dir, filename)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("could not open source log file: %w", err)
	}

	w.currentFile = f
	w.currentPath = path
	w.nextRotation = rounded.Add(w.interval)
	return nil
}

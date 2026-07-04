package rotator

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Rotator struct {
	dir            string
	interval       time.Duration
	mu             sync.Mutex
	currentFile    *os.File
	currentPath    string
	nextRotation   time.Time
	lastRotation   time.Time
}

func NewRotator(dir string, interval time.Duration) (*Rotator, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("could not resolve log dir: %w", err)
	}
	if err := os.MkdirAll(absDir, 0755); err != nil {
		return nil, fmt.Errorf("could not create log dir: %w", err)
	}

	r := &Rotator{
		dir:      absDir,
		interval: interval,
	}

	if err := r.rotate(); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *Rotator) Write(data []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if time.Now().UTC().After(r.nextRotation) {
		if err := r.rotate(); err != nil {
			return err
		}
	}

	_, err := r.currentFile.Write(append(data, '\n'))
	return err
}

func (r *Rotator) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.currentFile != nil {
		return r.currentFile.Close()
	}
	return nil
}

func (r *Rotator) LastRotation() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastRotation
}

func (r *Rotator) CurrentPath() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.currentPath
}

func (r *Rotator) rotate() error {
	if r.currentFile != nil {
		r.currentFile.Close()
	}

	now := time.Now().UTC()
	// Align rotation to interval boundary
	rounded := now.Truncate(r.interval)
	filename := fmt.Sprintf("logs_%s.log", rounded.Format("20060102_150405"))
	path := filepath.Join(r.dir, filename)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("could not open log file: %w", err)
	}

	r.currentFile = f
	r.currentPath = path
	r.lastRotation = rounded
	r.nextRotation = rounded.Add(r.interval)
	return nil
}

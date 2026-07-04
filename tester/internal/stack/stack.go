package stack

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Stack struct {
	ComposeFile string
	ComposeDir  string
	EnvOverride map[string]string
}

// DirFromFile returns the directory containing the given file path.
func DirFromFile(file string) string {
	return filepath.Dir(file)
}

func (s *Stack) compose(args ...string) error {
	out, err := s.composeOutput(args...)
	if err != nil {
		return fmt.Errorf("%s: %s", strings.TrimSpace(out), err)
	}
	return nil
}

func (s *Stack) composeOutput(args ...string) (string, error) {
	if len(s.EnvOverride) > 0 {
		envPath := filepath.Join(s.ComposeDir, ".env.override")
		content := ""
		for k, v := range s.EnvOverride {
			content += fmt.Sprintf("%s=%s\n", k, v)
		}
		if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
			return "", fmt.Errorf("write env override: %w", err)
		}
		defer os.Remove(envPath)
	}
	cmd := exec.Command("docker", append([]string{"compose", "-f", s.ComposeFile}, args...)...)
	cmd.Dir = s.ComposeDir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (s *Stack) Up() error {
	return s.compose("up", "--build", "-d")
}

func (s *Stack) StopProducers() error {
	// Stop the Go app first via supervisorctl so FB can drain its pipeline
	for _, name := range []string{"fb-producer-1", "fb-producer-2"} {
		cmd := exec.Command("docker", "exec", name, "supervisorctl", "stop", "producer")
		out, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARN: supervisorctl stop in %s: %s: %v\n", name, string(out), err)
		}
	}
	// Wait for FB to detect EOF and drain forward buffers to receivers
	time.Sleep(15 * time.Second)
	return s.compose("stop", "-t", "30", "producer1", "producer2")
}

func (s *Stack) StopReceivers() error {
	return s.compose("stop", "-t", "5", "receiver1", "receiver2", "receiver3")
}

func (s *Stack) Down() error {
	return s.compose("down", "--timeout", "5")
}

// StopService stops a single named service with the given timeout.
func (s *Stack) StopService(name string, timeout time.Duration) error {
	secs := int(timeout.Seconds())
	if secs < 1 {
		secs = 1
	}
	return s.compose("stop", "-t", fmt.Sprintf("%d", secs), name)
}

// StartService starts a single named service.
func (s *Stack) StartService(name string) error {
	return s.compose("start", name)
}

// RestartService restarts a single named service with the given timeout.
func (s *Stack) RestartService(name string, timeout time.Duration) error {
	secs := int(timeout.Seconds())
	if secs < 1 {
		secs = 1
	}
	return s.compose("restart", "-t", fmt.Sprintf("%d", secs), name)
}

func (s *Stack) WaitHealthy(timeout time.Duration) error {
	containers := []string{
		"fb-producer-1", "fb-producer-2",
		"fb-receiver-1", "fb-receiver-2", "fb-receiver-3",
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		allHealthy := true
		for _, c := range containers {
			cmd := exec.Command("docker", "inspect",
				"--format", "{{.State.Health.Status}}", c)
			out, err := cmd.CombinedOutput()
			status := strings.TrimSpace(string(out))
			if err != nil || status != "healthy" {
				allHealthy = false
				fmt.Printf("  %s -> %s\n", c, status)
			}
		}
		if allHealthy {
			fmt.Println("  All containers healthy")
			return nil
		}
		time.Sleep(5 * time.Second)
	}
	return fmt.Errorf("not all containers became healthy within %v", timeout)
}

// IsHealthy checks if a single container is healthy.
func (s *Stack) IsHealthy(containerName string) bool {
	cmd := exec.Command("docker", "inspect",
		"--format", "{{.State.Health.Status}}", containerName)
	out, err := cmd.CombinedOutput()
	status := strings.TrimSpace(string(out))
	return err == nil && status == "healthy"
}

// WaitHealthyService waits for a single container to become healthy.
func (s *Stack) WaitHealthyService(containerName string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if s.IsHealthy(containerName) {
			fmt.Printf("  %s healthy\n", containerName)
			return nil
		}
		time.Sleep(3 * time.Second)
	}
	return fmt.Errorf("%s not healthy within %v", containerName, timeout)
}

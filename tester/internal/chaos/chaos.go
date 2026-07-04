package chaos

import (
	"fmt"
	"os"
	"time"

	"github.com/fluentbit-replication/tester/internal/collect"
	"github.com/fluentbit-replication/tester/internal/stack"
	"github.com/fluentbit-replication/tester/internal/verify"
)

type ScenarioOpts struct {
	ComposeFile string
	OutputDir   string
	Duration    time.Duration
	Rate        int
	Tolerance   float64
}

type ScenarioResult struct {
	Name       string
	Passed     bool
	Report     *verify.TestReport
	Data       *collect.CollectorData
	Detail     string
}

type Scenario struct {
	Name        string
	Description string
	Run         func(opts ScenarioOpts) (*ScenarioResult, error)
}

var AllScenarios = []Scenario{
	{Name: "receiver-down-up", Description: "Stop receiver1 mid-test, restart, verify parity", Run: RunReceiverDownUp},
	{Name: "producer-down-up", Description: "Stop producer1 mid-test, restart, verify no data loss", Run: RunProducerDownUp},
	{Name: "staggered-receiver-failures", Description: "Stop receiver1 at t=10s, receiver2 at t=20s, restart both at t=30s", Run: RunStaggeredReceiverFailures},
}

func newStack(opts ScenarioOpts) *stack.Stack {
	return &stack.Stack{
		ComposeFile: opts.ComposeFile,
		ComposeDir:  stack.DirFromFile(opts.ComposeFile),
		EnvOverride: map[string]string{
			"LOG_RATE": fmt.Sprintf("%d", opts.Rate),
		},
	}
}

func setupStack(s *stack.Stack) error {
	fmt.Println("\n=== Building and starting stack ===")
	if err := s.Up(); err != nil {
		return fmt.Errorf("stack start: %w", err)
	}
	fmt.Println("\n=== Waiting for containers to become healthy ===")
	if err := s.WaitHealthy(90 * time.Second); err != nil {
		return fmt.Errorf("health timeout: %w", err)
	}
	return nil
}

func collectAndVerify(outputDir string, tolerance float64, excludeReceivers map[string]bool) (*collect.CollectorData, *verify.TestReport) {
	fmt.Println("\n=== Collecting output ===")
	data := collect.CollectAll(outputDir)
	data.PrintSummary()

	fmt.Println("\n=== Verifying data ===")
	result := verify.VerifyWithOptions(data, verify.VerifyOptions{
		CompletenessThreshold: tolerance,
		ExcludeReceivers:      excludeReceivers,
	})
	verify.PrintReport(result)
	return data, result
}

func cleanup(s *stack.Stack) {
	fmt.Println("\n=== Stopping receivers & cleanup ===")
	s.StopReceivers()
	s.Down()
}

// RunReceiverDownUp stops receiver1 mid-test, restarts it, and verifies all
// receivers end up with identical data after recovery.
func RunReceiverDownUp(opts ScenarioOpts) (*ScenarioResult, error) {
	s := newStack(opts)
	if err := setupStack(s); err != nil {
		return nil, err
	}

	midpoint := opts.Duration / 2
	recoveryWait := 10 * time.Second

	fmt.Printf("\n=== Generating logs for %v ===\n", opts.Duration)
	time.Sleep(midpoint)

	fmt.Println("  Stopping receiver1...")
	if err := s.StopService("receiver1", 5*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "WARN: receiver1 stop: %v\n", err)
	}

	fmt.Println("  Waiting 10s with receiver1 down...")
	time.Sleep(recoveryWait)

	fmt.Println("  Restarting receiver1...")
	if err := s.StartService("receiver1"); err != nil {
		return nil, fmt.Errorf("restart receiver1: %w", err)
	}

	fmt.Println("  Waiting for receiver1 to become healthy...")
	if err := s.WaitHealthyService("fb-receiver-1", 30*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "WARN: receiver1 health: %v\n", err)
	}

	remaining := opts.Duration - midpoint - recoveryWait
	if remaining > 0 {
		fmt.Printf("  Generating remaining logs for %v...\n", remaining)
		time.Sleep(remaining)
	}

	fmt.Println("  Stopping producers (FB drains forward buffers)...")
	s.StopProducers()

	data, report := collectAndVerify(opts.OutputDir, opts.Tolerance, map[string]bool{"receiver1": true})
	cleanup(s)

	name := "receiver-down-up"
	return &ScenarioResult{
		Name:   name,
		Passed: report.Passed,
		Report: report,
		Data:   data,
		Detail: fmt.Sprintf("Stopped receiver1 at %v, restarted after %v", midpoint, recoveryWait),
	}, nil
}

// RunProducerDownUp stops producer1 mid-test, restarts it, and verifies no
// data is lost from either producer across all receivers.
func RunProducerDownUp(opts ScenarioOpts) (*ScenarioResult, error) {
	s := newStack(opts)
	if err := setupStack(s); err != nil {
		return nil, err
	}

	midpoint := opts.Duration / 2
	recoveryWait := 10 * time.Second

	fmt.Printf("\n=== Generating logs for %v ===\n", opts.Duration)
	time.Sleep(midpoint)

	fmt.Println("  Stopping producer1...")
	if err := s.StopService("producer1", 20*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "WARN: producer1 stop: %v\n", err)
	}

	fmt.Println("  Waiting 10s with producer1 down...")
	time.Sleep(recoveryWait)

	fmt.Println("  Restarting producer1...")
	if err := s.StartService("producer1"); err != nil {
		return nil, fmt.Errorf("restart producer1: %w", err)
	}

	fmt.Println("  Waiting for producer1 to become healthy...")
	if err := s.WaitHealthyService("fb-producer-1", 30*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "WARN: producer1 health: %v\n", err)
	}

	remaining := opts.Duration - midpoint - recoveryWait
	if remaining > 0 {
		fmt.Printf("  Generating remaining logs for %v...\n", remaining)
		time.Sleep(remaining)
	}

	fmt.Println("  Stopping producers (FB drains forward buffers)...")
	s.StopProducers()

	data, report := collectAndVerify(opts.OutputDir, opts.Tolerance, nil)
	cleanup(s)

	name := "producer-down-up"
	return &ScenarioResult{
		Name:   name,
		Passed: report.Passed,
		Report: report,
		Data:   data,
		Detail: fmt.Sprintf("Stopped producer1 at %v, restarted after %v", midpoint, recoveryWait),
	}, nil
}

// RunStaggeredReceiverFailures stops receiver1 at t=10s, receiver2 at t=20s,
// restarts both at t=30s, and verifies all receivers recover with identical data.
func RunStaggeredReceiverFailures(opts ScenarioOpts) (*ScenarioResult, error) {
	s := newStack(opts)
	if err := setupStack(s); err != nil {
		return nil, err
	}

	fmt.Printf("\n=== Generating logs for %v ===\n", opts.Duration)

	t1 := 10 * time.Second
	t2 := 20 * time.Second
	restartAt := 30 * time.Second

	fmt.Printf("  Phase 1: Normal operation for %v\n", t1)
	time.Sleep(t1)

	fmt.Println("  Phase 2: Stopping receiver1...")
	if err := s.StopService("receiver1", 5*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "WARN: receiver1 stop: %v\n", err)
	}
	time.Sleep(t2 - t1)

	fmt.Println("  Phase 3: Stopping receiver2...")
	if err := s.StopService("receiver2", 5*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "WARN: receiver2 stop: %v\n", err)
	}
	time.Sleep(restartAt - t2)

	fmt.Println("  Phase 4: Restarting receiver1 and receiver2...")
	if err := s.StartService("receiver1"); err != nil {
		return nil, fmt.Errorf("restart receiver1: %w", err)
	}
	if err := s.StartService("receiver2"); err != nil {
		return nil, fmt.Errorf("restart receiver2: %w", err)
	}

	fmt.Println("  Waiting for receivers to become healthy...")
	s.WaitHealthyService("fb-receiver-1", 30*time.Second)
	s.WaitHealthyService("fb-receiver-2", 30*time.Second)

	remaining := opts.Duration - restartAt
	if remaining > 0 {
		fmt.Printf("  Phase 5: Normal operation for %v\n", remaining)
		time.Sleep(remaining)
	}

	fmt.Println("  Stopping producers (FB drains forward buffers)...")
	s.StopProducers()

	data, report := collectAndVerify(opts.OutputDir, opts.Tolerance, map[string]bool{"receiver1": true, "receiver2": true})
	cleanup(s)

	name := "staggered-receiver-failures"
	return &ScenarioResult{
		Name:   name,
		Passed: report.Passed,
		Report: report,
		Data:   data,
		Detail: fmt.Sprintf("Stopped receiver1 at %v, receiver2 at %v, restarted both at %v", t1, t2, restartAt),
	}, nil
}

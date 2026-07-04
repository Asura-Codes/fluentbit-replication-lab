package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fluentbit-replication/tester/internal/chaos"
	"github.com/fluentbit-replication/tester/internal/collect"
	"github.com/fluentbit-replication/tester/internal/stack"
	"github.com/fluentbit-replication/tester/internal/verify"
)

func main() {
	composeFile := flag.String("compose", "../docker/docker-compose.yml", "path to docker-compose.yml")
	outputDir := flag.String("output", "../output", "path to output directory (bind mount root)")
	duration := flag.Int("duration", 60, "log generation duration in seconds")
	rate := flag.Int("rate", 50, "logs per second per producer")
	tolerance := flag.Float64("tolerance", 97.0, "minimum completeness percentage required per receiver")
	scenario := flag.String("scenario", "default", "test scenario: default, receiver-down-up, producer-down-up, staggered-receiver-failures, all")
	pipeline := flag.String("pipeline", "all", "pipeline to test: fluentbit, syslog, all")
	flag.Parse()

	absCompose, _ := filepath.Abs(*composeFile)
	absOutput, _ := filepath.Abs(*outputDir)

	fmt.Printf("Project root: %s\n", filepath.Dir(filepath.Dir(absCompose)))
	fmt.Printf("Compose file: %s\n", absCompose)
	fmt.Printf("Output dir:   %s\n", absOutput)
	fmt.Printf("Duration:     %ds\n", *duration)
	fmt.Printf("Log rate:     %d/s per producer\n", *rate)
	fmt.Printf("Tolerance:    %.1f%% completeness\n", *tolerance)
	fmt.Printf("Scenario:     %s\n", *scenario)
	fmt.Printf("Pipeline:     %s\n", *pipeline)

	if _, err := os.Stat(absCompose); err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: compose file not found: %s\n", absCompose)
		os.Exit(1)
	}

	var passed bool
	switch *scenario {
	case "default":
		passed = runDefault(absCompose, absOutput, *duration, *rate, *tolerance, *pipeline)
	case "receiver-down-up", "producer-down-up", "staggered-receiver-failures":
		passed = runChaos(*scenario, absCompose, absOutput, *duration, *rate, *tolerance)
	case "all":
		passed = runAll(absCompose, absOutput, *duration, *rate, *tolerance)
	default:
		fmt.Fprintf(os.Stderr, "FATAL: unknown scenario: %s\n", *scenario)
		os.Exit(1)
	}

	if !passed {
		os.Exit(1)
	}
	fmt.Println("\nAll checks passed.")
}

func runDefault(composeFile, outputDir string, duration, rate int, tolerance float64, pipeline string) bool {
	s := &stack.Stack{
		ComposeFile: composeFile,
		ComposeDir:  filepath.Dir(composeFile),
		EnvOverride: map[string]string{
			"LOG_RATE": fmt.Sprintf("%d", rate),
		},
	}

	fmt.Println("\n=== Building and starting stack ===")
	if err := s.Up(); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: stack start: %v\n", err)
		return false
	}

	fmt.Println("\n=== Waiting for containers to become healthy ===")
	if err := s.WaitHealthy(90 * time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: health timeout: %v\n", err)
		return false
	}

	fmt.Printf("\n=== Generating logs for %ds ===\n", duration)
	time.Sleep(time.Duration(duration) * time.Second)

	fmt.Println("  Stopping producers (FB drains forward buffers)...")
	if err := s.StopProducers(); err != nil {
		fmt.Fprintf(os.Stderr, "WARN: producer stop: %v\n", err)
	}

	fmt.Println("  Flushing receiver buffers...")
	time.Sleep(15 * time.Second)

	fmt.Println("\n=== Collecting output ===")
	data := collect.CollectAll(outputDir)
	data.PrintSummary()

	fmt.Println("\n=== Stopping receivers & cleanup ===")
	s.StopReceivers()
	s.Down()

	if pipeline == "fluentbit" || pipeline == "all" {
		fmt.Println("\n=== Verifying external (fluentbit) pipeline ===")
		result := verify.VerifyWithOptions(data, verify.VerifyOptions{
			CompletenessThreshold: tolerance,
			Pipeline:              "fluentbit",
		})
		verify.PrintReport(result)
		if !result.Passed {
			return false
		}
	}

	if pipeline == "syslog" || pipeline == "all" {
		fmt.Println("\n=== Verifying internal (syslog) pipeline ===")
		result := verify.VerifyWithOptions(data, verify.VerifyOptions{
			CompletenessThreshold: tolerance,
			Pipeline:              "syslog",
		})
		verify.PrintReport(result)
		if !result.Passed {
			return false
		}
	}

	return true
}

func runChaos(name, composeFile, outputDir string, duration, rate int, tolerance float64) bool {
	opts := chaos.ScenarioOpts{
		ComposeFile: composeFile,
		OutputDir:   outputDir,
		Duration:    time.Duration(duration) * time.Second,
		Rate:        rate,
		Tolerance:   tolerance,
	}

	var result *chaos.ScenarioResult
	var err error

	for _, s := range chaos.AllScenarios {
		if s.Name == name {
			result, err = s.Run(opts)
			break
		}
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: chaos scenario %s: %v\n", name, err)
		return false
	}

	fmt.Printf("\n=== Chaos Scenario: %s ===\n", result.Name)
	fmt.Printf("  Detail: %s\n", result.Detail)
	fmt.Printf("  Passed: %v\n", result.Passed)

	return result.Passed
}

func runAll(composeFile, outputDir string, duration, rate int, tolerance float64) bool {
	opts := chaos.ScenarioOpts{
		ComposeFile: composeFile,
		OutputDir:   outputDir,
		Duration:    time.Duration(duration) * time.Second,
		Rate:        rate,
		Tolerance:   tolerance,
	}

	allPassed := true
	for _, s := range chaos.AllScenarios {
		fmt.Printf("\n╔══════════════════════════════════════════╗")
		fmt.Printf("\n║  Running scenario: %-22s  ║", s.Name)
		fmt.Printf("\n╚══════════════════════════════════════════╝")

		result, err := s.Run(opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nFAIL: chaos scenario %s: %v\n", s.Name, err)
			allPassed = false
			continue
		}

		if !result.Passed {
			allPassed = false
		}
	}

	return allPassed
}

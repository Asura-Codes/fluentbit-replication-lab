package verify

import (
	"fmt"
	"sort"

	"github.com/fluentbit-replication/tester/internal/collect"
)

type CheckResult struct {
	Name   string
	Passed bool
	Detail string
}

type TestReport struct {
	Checks []CheckResult
	Passed bool
}

type VerifyOptions struct {
	CompletenessThreshold float64
	ExcludeReceivers      map[string]bool
	Pipeline              string
}

func Verify(data *collect.CollectorData) *TestReport {
	return VerifyWithOptions(data, VerifyOptions{CompletenessThreshold: 100.0, Pipeline: "fluentbit"})
}

func VerifyWithOptions(data *collect.CollectorData, opts VerifyOptions) *TestReport {
	switch opts.Pipeline {
	case "syslog":
		return verifyInternal(data, opts)
	default:
		return verifyExternal(data, opts)
	}
}

func verifyExternal(data *collect.CollectorData, opts VerifyOptions) *TestReport {
	report := &TestReport{}

	source := make(map[string]string)
	for pid, entries := range data.Producers {
		for _, e := range entries {
			source[e.SeqID] = pid
		}
	}

	sourceCount := len(source)
	var sourceSeqIDs []string
	for sid := range source {
		sourceSeqIDs = append(sourceSeqIDs, sid)
	}
	sort.Strings(sourceSeqIDs)

	fmt.Printf("\n  Source truth: %d unique seq_ids from %d producers\n",
		sourceCount, len(data.Producers))

	if sourceCount == 0 {
		report.Checks = append(report.Checks, CheckResult{
			Name: "SourceData", Passed: false,
			Detail: "No source entries found - nothing to verify",
		})
		report.Passed = false
		return report
	}

	if len(data.Producers) >= 2 {
		p1 := len(data.Producers["producer1"])
		p2 := len(data.Producers["producer2"])
		passed := p1 > 0 && p2 > 0
		report.Checks = append(report.Checks, CheckResult{
			Name:   "BothProducers",
			Passed: passed,
			Detail: fmt.Sprintf("producer1: %d, producer2: %d entries", p1, p2),
		})
	}

	completenessPcts := make(map[string]float64)
	for _, rid := range []string{"receiver1", "receiver2", "receiver3"} {
		if opts.ExcludeReceivers != nil && opts.ExcludeReceivers[rid] {
			continue
		}
		entries := data.Receivers[rid]
		received := make(map[string]int)
		for _, e := range entries {
			received[e.SeqID]++
		}

		uniqueCount := len(received)
		totalCount := len(entries)

		missing := 0
		for _, sid := range sourceSeqIDs {
			if received[sid] == 0 {
				missing++
			}
		}

		completenessPct := 0.0
		if sourceCount > 0 {
			completenessPct = float64(sourceCount-missing) / float64(sourceCount) * 100
		}
		completenessPcts[rid] = completenessPct
		report.Checks = append(report.Checks, CheckResult{
			Name:   fmt.Sprintf("%s_Completeness", rid),
			Passed: completenessPct >= opts.CompletenessThreshold,
			Detail: fmt.Sprintf("%.1f%% (%d/%d seq_ids received, %d missing, threshold %.1f%%)",
				completenessPct, sourceCount-missing, sourceCount, missing, opts.CompletenessThreshold),
		})

		dups := 0
		for _, count := range received {
			if count > 1 {
				dups++
			}
		}
		dupDetail := fmt.Sprintf("%d duplicate seq_ids found", dups)
		if totalCount != uniqueCount {
			dupDetail = fmt.Sprintf("%d duplicate seq_ids (%d total entries, %d unique)", dups, totalCount, uniqueCount)
		}
		report.Checks = append(report.Checks, CheckResult{
			Name:   fmt.Sprintf("%s_Dedup", rid),
			Passed: dups == 0,
			Detail: dupDetail,
		})

		producersSeen := make(map[string]bool)
		for _, e := range entries {
			producersSeen[e.ProducerID] = true
		}
		hasBoth := producersSeen["producer1"] && producersSeen["producer2"]
		report.Checks = append(report.Checks, CheckResult{
			Name:   fmt.Sprintf("%s_BothProducersVisible", rid),
			Passed: hasBoth,
			Detail: fmt.Sprintf("producers seen: %v", MapKeys(producersSeen)),
		})
	}

	receiverSets := make(map[string]map[string]bool)
	visibleReceivers := make([]string, 0)
	for _, rid := range []string{"receiver1", "receiver2", "receiver3"} {
		if opts.ExcludeReceivers != nil && opts.ExcludeReceivers[rid] {
			continue
		}
		if completenessPcts[rid] < 100.0 {
			continue
		}
		visibleReceivers = append(visibleReceivers, rid)
		set := make(map[string]bool)
		for _, e := range data.Receivers[rid] {
			set[e.SeqID] = true
		}
		receiverSets[rid] = set
	}

	parityPassed := true
	parityDetail := ""
	if len(visibleReceivers) >= 2 {
		ref := receiverSets[visibleReceivers[0]]
		for _, rid := range visibleReceivers[1:] {
			diff1 := SetDiff(ref, receiverSets[rid])
			diff2 := SetDiff(receiverSets[rid], ref)
			if len(diff1) > 0 || len(diff2) > 0 {
				parityPassed = false
				parityDetail += fmt.Sprintf("%s: +%d/-%d seq_ids vs %s; ", rid, len(diff2), len(diff1), visibleReceivers[0])
			}
		}
		if parityPassed {
			parityDetail = fmt.Sprintf("All %d full-completeness receivers have identical seq_id sets", len(visibleReceivers))
		}
	} else {
		parityDetail = fmt.Sprintf("Only %d receiver(s) at 100%% completeness — parity not applicable", len(visibleReceivers))
	}
	report.Checks = append(report.Checks, CheckResult{
		Name: "CrossReceiverParity", Passed: parityPassed, Detail: parityDetail,
	})

	traceIDPassed := true
	traceIDDetail := "trace_id preserved across all visible receivers"
	for _, rid := range visibleReceivers {
		entries := data.Receivers[rid]
		missingTrace := 0
		for _, e := range entries {
			if e.TraceID == "" {
				missingTrace++
			}
		}
		if missingTrace > 0 {
			traceIDPassed = false
			traceIDDetail = fmt.Sprintf("%s: %d entries missing trace_id", rid, missingTrace)
			break
		}
	}
	report.Checks = append(report.Checks, CheckResult{
		Name: "TraceIDPreserved", Passed: traceIDPassed, Detail: traceIDDetail,
	})

	report.Passed = true
	for _, c := range report.Checks {
		if !c.Passed {
			report.Passed = false
			break
		}
	}

	return report
}

func verifyInternal(data *collect.CollectorData, opts VerifyOptions) *TestReport {
	report := &TestReport{}
	receiverIDs := []string{"receiver1", "receiver2", "receiver3"}

	for _, rid := range receiverIDs {
		if opts.ExcludeReceivers != nil && opts.ExcludeReceivers[rid] {
			continue
		}

		source := data.InternalSources[rid]
		sourceIndex := make(map[string]string)
		for _, e := range source {
			sourceIndex[e.SeqID] = e.Level
		}
		sourceCount := len(sourceIndex)

		fmt.Printf("\n  [%s] Internal syslog source: %d entries\n", rid, sourceCount)

		if sourceCount == 0 {
			continue
		}

		critical := data.InternalCritical[rid]
		normal := data.InternalNormal[rid]

		criticalIDs := make(map[string]int)
		normalIDs := make(map[string]int)
		for _, e := range critical {
			criticalIDs[e.SeqID]++
		}
		for _, e := range normal {
			normalIDs[e.SeqID]++
		}

		criticalRoutingFailed := 0
		for _, e := range critical {
			if e.Level != "WARN" && e.Level != "ERROR" {
				criticalRoutingFailed++
			}
		}
		report.Checks = append(report.Checks, CheckResult{
			Name:   fmt.Sprintf("%s_CriticalRouting", rid),
			Passed: criticalRoutingFailed == 0,
			Detail: fmt.Sprintf("%d entries in critical dir, %d non-critical misrouted", len(critical), criticalRoutingFailed),
		})

		normalRoutingFailed := 0
		for _, e := range normal {
			if e.Level != "INFO" && e.Level != "DEBUG" {
				normalRoutingFailed++
			}
		}
		report.Checks = append(report.Checks, CheckResult{
			Name:   fmt.Sprintf("%s_NormalRouting", rid),
			Passed: normalRoutingFailed == 0,
			Detail: fmt.Sprintf("%d entries in normal dir, %d critical misrouted", len(normal), normalRoutingFailed),
		})

		merged := make(map[string]int)
		for _, m := range []map[string]int{criticalIDs, normalIDs} {
			for sid, count := range m {
				merged[sid] += count
			}
		}

		missing := 0
		var sourceSeqIDs []string
		for sid := range sourceIndex {
			sourceSeqIDs = append(sourceSeqIDs, sid)
		}
		sort.Strings(sourceSeqIDs)
		for _, sid := range sourceSeqIDs {
			if merged[sid] == 0 {
				missing++
			}
		}

		completenessPct := 0.0
		if sourceCount > 0 {
			completenessPct = float64(sourceCount-missing) / float64(sourceCount) * 100
		}
		report.Checks = append(report.Checks, CheckResult{
			Name:   fmt.Sprintf("%s_InternalCompleteness", rid),
			Passed: completenessPct >= opts.CompletenessThreshold,
			Detail: fmt.Sprintf("%.1f%% (%d/%d seq_ids received, %d missing, threshold %.1f%%)",
				completenessPct, sourceCount-missing, sourceCount, missing, opts.CompletenessThreshold),
		})

		totalMerged := 0
		dupCount := 0
		for _, count := range merged {
			totalMerged += count
			if count > 1 {
				dupCount++
			}
		}
		dupDetail := fmt.Sprintf("%d duplicate seq_ids found", dupCount)
		if totalMerged != len(merged) {
			dupDetail = fmt.Sprintf("%d duplicate seq_ids (%d total entries, %d unique)", dupCount, totalMerged, len(merged))
		}
		report.Checks = append(report.Checks, CheckResult{
			Name:   fmt.Sprintf("%s_InternalDedup", rid),
			Passed: dupCount == 0,
			Detail: dupDetail,
		})
	}

	report.Passed = true
	for _, c := range report.Checks {
		if !c.Passed {
			report.Passed = false
			break
		}
	}

	return report
}

func SetDiff(a, b map[string]bool) []string {
	var diff []string
	for k := range a {
		if !b[k] {
			diff = append(diff, k)
		}
	}
	return diff
}

func MapKeys(m map[string]bool) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func PrintReport(r *TestReport) {
	fmt.Println()
	for _, c := range r.Checks {
		mark := "PASS"
		if !c.Passed {
			mark = "FAIL"
		}
		fmt.Printf("  [%s] %s\n", mark, c.Name)
		fmt.Printf("        %s\n", c.Detail)
	}
	fmt.Println()
	if r.Passed {
		fmt.Println("  RESULT: ALL CHECKS PASSED")
	} else {
		fmt.Println("  RESULT: SOME CHECKS FAILED")
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeMetricsFile publishes a snapshot the way a run does, dated so that two
// writes in one test never share a modification time.
func writeMetricsFile(tb testing.TB, dir string, m Metrics, at time.Time) string {
	tb.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		tb.Fatal(err)
	}
	path := filepath.Join(dir, fmt.Sprintf("metrics_%d.json", m.PID))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		tb.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		tb.Fatal(err)
	}
	return path
}

// endedRun is a finished run's snapshot, with the few hundred samples of each
// kind a real one keeps. The pid is above Linux's limit, so nothing has it.
func endedRun(i int) Metrics {
	samples := make([]float64, 300)
	for j := range samples {
		samples[j] = float64(i+j) * 1.0137
	}
	return Metrics{PID: 50_000_000 + i, Params: "-config workflow.json", RuntimeDuration: 60, StartTimestamp: 1,
		TotalWorkflowsStarted: 9, TotalWorkflowsCompleted: 9, Durations: samples, CPUUsage: samples, MemoryUsage: samples}
}

func TestReadDashboardMetricsFollowsItsFiles(t *testing.T) {
	dir := t.TempDir()
	at := time.Now().Add(-time.Minute)
	first, second := endedRun(1), endedRun(2)
	writeMetricsFile(t, dir, first, at)
	gone := writeMetricsFile(t, dir, second, at)

	completed := func() map[int]int64 {
		t.Helper()
		plain, extended := readDashboardMetrics(dir)
		if len(plain) != len(extended) {
			t.Fatalf("%d snapshots but %d extended ones", len(plain), len(extended))
		}
		out := map[int]int64{}
		for _, m := range extended {
			out[m.PID] = m.TotalWorkflowsCompleted
		}
		return out
	}
	for range 2 { // parsed, then from what was kept
		if got := completed(); len(got) != 2 || got[first.PID] != 9 || got[second.PID] != 9 {
			t.Fatalf("read %v, want both runs", got)
		}
	}

	// Same length as before, so only the time says the file moved on.
	first.TotalWorkflowsCompleted = 8
	writeMetricsFile(t, dir, first, at.Add(2*time.Second))
	if got := completed(); got[first.PID] != 8 {
		t.Fatalf("a rewritten file still reads as %v", got)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if got := completed(); len(got) != 1 {
		t.Fatalf("a deleted file is still listed: %v", got)
	}
	if kept := *parsedMetricsFiles.Load(); len(kept) != 1 {
		t.Fatalf("%d parsed files kept for the one that is left", len(kept))
	}
}

// A file caught half written must be tried again, not remembered as broken.
func TestReadDashboardMetricsRetriesAnUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	at := time.Now().Add(-time.Minute)
	m := endedRun(3)
	path := writeMetricsFile(t, dir, m, at)
	if err := os.WriteFile(path, []byte(`{"pid":`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _ := readDashboardMetrics(dir); len(got) != 0 {
		t.Fatalf("read %d snapshots from half a file", len(got))
	}
	writeMetricsFile(t, dir, m, at)
	if got, _ := readDashboardMetrics(dir); len(got) != 1 {
		t.Fatalf("read %d snapshots once the file was whole, want 1", len(got))
	}
}

func BenchmarkReadDashboardMetricsManyEndedRuns(b *testing.B) {
	dir := b.TempDir()
	for i := range 100 {
		writeMetricsFile(b, dir, endedRun(i), time.Now())
	}
	b.ReportAllocs()
	for b.Loop() {
		if got, _ := readDashboardMetrics(dir); len(got) != 100 {
			b.Fatalf("read %d snapshots, want 100", len(got))
		}
	}
}

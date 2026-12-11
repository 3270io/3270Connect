# Bolt's journal

## 2026-12-11 - Liveness probes are a process spawn on Windows
**Learning:** `runstore.IsProcessRunning` is a signal-0 syscall on Linux (~1.5µs) but runs `tasklist` on Windows, and `Metrics.Extend` calls it for every snapshot: each process's own two-second metrics write, and every file on every dashboard poll. Benchmarks on the Linux runner understate the Windows cost by orders of magnitude.
**Action:** Treat any new caller of `Extend`/`IsProcessRunning` on a timer as a process spawn per call on Windows. Replacing `tasklist` with `OpenProcess` would remove the rest, but needs a Windows box to verify.

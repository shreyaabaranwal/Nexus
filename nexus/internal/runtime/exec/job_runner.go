package exec

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/pkg/stdcopy"

	nexusdocker "github.com/shreyaabaranwal/nexus/internal/runtime/docker"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
)

const maxCapturedOutputBytes = 1 << 20

type Job struct {
	ID          string
	Command     []string
	TimeoutSecs int
}

type Result struct {
	ExitCode   int
	Stdout     string
	Stderr     string
	DurationMS int64
	CPUSeconds float64 // real measured CPU time, not wall-clock — see getCPUNanos
	Truncated  bool
}

type JobRunner struct {
	docker *nexusdocker.Client
}

func NewJobRunner(d *nexusdocker.Client) *JobRunner {
	return &JobRunner{docker: d}
}

// getCPUNanos reads the container's cumulative CPU usage in nanoseconds
// via Docker's one-shot stats endpoint (a single stats read, not the
// streaming version — this package doesn't need continuous monitoring,
// just point-in-time snapshots).
//
// IMPORTANT: this is CONTAINER-level cumulative CPU time, not per-exec.
// Since containers in the pool are reused across multiple jobs, a
// single snapshot means nothing on its own — the caller must take one
// snapshot before the exec and one after, then subtract, to isolate
// this specific job's CPU consumption from the container's running
// total. That subtraction is what Run/RunStreaming do below.
func getCPUNanos(ctx context.Context, d *nexusdocker.Client, containerID string) (uint64, error) {
	stats, err := d.Raw().ContainerStatsOneShot(ctx, containerID)
	if err != nil {
		return 0, err
	}
	defer stats.Body.Close()

	var statsJSON types.StatsJSON
	if err := json.NewDecoder(stats.Body).Decode(&statsJSON); err != nil {
		return 0, err
	}

	return statsJSON.CPUStats.CPUUsage.TotalUsage, nil
}

func (r *JobRunner) Run(ctx context.Context, c pool.Container, job Job) (Result, error) {
	start := time.Now()

	// Best-effort — a stats read failure shouldn't fail the whole job,
	// it should just mean CPUSeconds comes back as 0 for this run.
	cpuBefore, _ := getCPUNanos(ctx, r.docker, c.ID)

	execID, err := r.docker.Raw().ContainerExecCreate(ctx, c.ID, types.ExecConfig{
		Cmd:          job.Command,
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		return Result{}, err
	}

	attach, err := r.docker.Raw().ContainerExecAttach(ctx, execID.ID, types.ExecStartCheck{})
	if err != nil {
		return Result{}, err
	}
	defer attach.Close()

	stdoutBuf := &boundedWriter{limit: maxCapturedOutputBytes}
	stderrBuf := &boundedWriter{limit: maxCapturedOutputBytes}

	_, err = stdcopy.StdCopy(stdoutBuf, stderrBuf, attach.Reader)
	if err != nil {
		return Result{}, err
	}

	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	default:
	}

	inspect, err := r.docker.Raw().ContainerExecInspect(ctx, execID.ID)
	if err != nil {
		return Result{}, err
	}

	cpuAfter, _ := getCPUNanos(ctx, r.docker, c.ID)
	cpuSeconds := cpuDeltaSeconds(cpuBefore, cpuAfter)

	return Result{
		ExitCode:   inspect.ExitCode,
		Stdout:     stdoutBuf.buf.String(),
		Stderr:     stderrBuf.buf.String(),
		DurationMS: time.Since(start).Milliseconds(),
		CPUSeconds: cpuSeconds,
		Truncated:  stdoutBuf.truncated || stderrBuf.truncated,
	}, nil
}

// cpuDeltaSeconds converts a before/after nanosecond pair into elapsed
// CPU-seconds. Guards against the delta going negative — this can
// happen if the "before" read failed (returning 0) while "after"
// succeeded, which would otherwise report a nonsensical negative cost.
func cpuDeltaSeconds(before, after uint64) float64 {
	if after <= before {
		return 0
	}
	return float64(after-before) / 1e9
}

type boundedWriter struct {
	buf       bytes.Buffer
	limit     int64
	written   int64
	truncated bool
}

func (w *boundedWriter) Write(p []byte) (int, error) {
	remaining := w.limit - w.written
	if remaining <= 0 {
		w.truncated = true
		return len(p), nil
	}
	if int64(len(p)) > remaining {
		p = p[:remaining]
		w.truncated = true
	}
	n, err := w.buf.Write(p)
	w.written += int64(n)
	return n, err
}

type StreamSink interface {
	Send(id string, data []byte) bool
}

func (r *JobRunner) RunStreaming(ctx context.Context, c pool.Container, job Job, sink StreamSink) (Result, error) {
	start := time.Now()

	cpuBefore, _ := getCPUNanos(ctx, r.docker, c.ID)

	execID, err := r.docker.Raw().ContainerExecCreate(ctx, c.ID, types.ExecConfig{
		Cmd:          job.Command,
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		return Result{}, err
	}

	attach, err := r.docker.Raw().ContainerExecAttach(ctx, execID.ID, types.ExecStartCheck{})
	if err != nil {
		return Result{}, err
	}
	defer attach.Close()

	stdoutBuf := &boundedWriter{limit: maxCapturedOutputBytes}
	stderrBuf := &boundedWriter{limit: maxCapturedOutputBytes}

	stdoutSink := &streamingWriter{inner: stdoutBuf, sink: sink, id: job.ID}
	stderrSink := &streamingWriter{inner: stderrBuf, sink: sink, id: job.ID}

	_, err = stdcopy.StdCopy(stdoutSink, stderrSink, attach.Reader)
	if err != nil {
		return Result{}, err
	}

	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	default:
	}

	inspect, err := r.docker.Raw().ContainerExecInspect(ctx, execID.ID)
	if err != nil {
		return Result{}, err
	}

	cpuAfter, _ := getCPUNanos(ctx, r.docker, c.ID)
	cpuSeconds := cpuDeltaSeconds(cpuBefore, cpuAfter)

	return Result{
		ExitCode:   inspect.ExitCode,
		Stdout:     stdoutBuf.buf.String(),
		Stderr:     stderrBuf.buf.String(),
		DurationMS: time.Since(start).Milliseconds(),
		CPUSeconds: cpuSeconds,
		Truncated:  stdoutBuf.truncated || stderrBuf.truncated,
	}, nil
}

type streamingWriter struct {
	inner *boundedWriter
	sink  StreamSink
	id    string
}

func (w *streamingWriter) Write(p []byte) (int, error) {
	n, err := w.inner.Write(p)
	if w.sink != nil {
		w.sink.Send(w.id, p)
	}
	return n, err
}
package exec

import (
	"bytes"
	"context"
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
	Truncated  bool
}

type JobRunner struct {
	docker *nexusdocker.Client
}

func NewJobRunner(d *nexusdocker.Client) *JobRunner {
	return &JobRunner{docker: d}
}

func (r *JobRunner) Run(ctx context.Context, c pool.Container, job Job) (Result, error) {
	start := time.Now()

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

	// stdcopy.StdCopy reads Docker's multiplexed stream and splits stdout
	// vs stderr correctly, stripping the 8-byte frame header per chunk —
	// that header is exactly the garbage bytes you saw in the last run.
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

	return Result{
		ExitCode:   inspect.ExitCode,
		Stdout:     stdoutBuf.buf.String(),
		Stderr:     stderrBuf.buf.String(),
		DurationMS: time.Since(start).Milliseconds(),
		Truncated:  stdoutBuf.truncated || stderrBuf.truncated,
	}, nil
}

// boundedWriter caps how much of a stream we ever hold in memory — same
// safety property the old copyBounded had, just wired as an io.Writer so
// it can plug directly into stdcopy.StdCopy.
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
		return len(p), nil // pretend success — a truncated job shouldn't error out
	}
	if int64(len(p)) > remaining {
		p = p[:remaining]
		w.truncated = true
	}
	n, err := w.buf.Write(p)
	w.written += int64(n)
	return n, err
}
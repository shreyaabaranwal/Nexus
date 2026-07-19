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

// RunStreaming behaves like Run, but additionally pushes each output
// chunk to the given sink as it arrives — instead of the caller having
// to wait for the entire job to finish before seeing anything. sink is
// an interface (not *websocket.Hub directly) so this package doesn't
// need to import websocket at all; that dependency direction matters —
// runtime/exec is a lower-level package and shouldn't know about HTTP
// or WebSockets.
type StreamSink interface {
	Send(id string, data []byte) bool
}

func (r *JobRunner) RunStreaming(ctx context.Context, c pool.Container, job Job, sink StreamSink) (Result, error) {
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

	// streamingWriter wraps the bounded buffer so every write also gets
	// pushed to the sink — the job's full output still ends up captured
	// in Result exactly like Run(), but the client watching over
	// WebSocket sees it live instead of only at the end.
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

	return Result{
		ExitCode:   inspect.ExitCode,
		Stdout:     stdoutBuf.buf.String(),
		Stderr:     stderrBuf.buf.String(),
		DurationMS: time.Since(start).Milliseconds(),
		Truncated:  stdoutBuf.truncated || stderrBuf.truncated,
	}, nil
}

// streamingWriter forwards every Write to both the bounded capture
// buffer (so Result still has the full output) and the live sink (so a
// connected WebSocket client sees it immediately). A failed sink.Send
// is not treated as an error — a disconnected/slow client shouldn't
// fail the job itself, only lose the live view of it.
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
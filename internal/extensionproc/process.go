package extensionproc

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

/* stderrCollector bounds output without blocking a process on cleanup recursion. */
type stderrCollector struct {
	mu       sync.Mutex
	size     int
	overflow chan struct{}
	once     sync.Once
}

/* Write independently counts stderr bytes and signals the first excess. */
func (c *stderrCollector) Write(data []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	remaining := MaxStderrBytes - c.size
	if len(data) > remaining {
		c.size = MaxStderrBytes
		c.once.Do(func() { close(c.overflow) })
		return remaining, fmt.Errorf("worker stderr exceeds %d bytes", MaxStderrBytes)
	}
	c.size += len(data)
	return len(data), nil
}

/* CleanupError reports that terminal ownership could not be fully discharged. */
type CleanupError struct {
	/* Cause retains tree/pipe/reaping evidence for staged-resource retention. */
	Cause error
}

/* Error reports the bounded cleanup failure. */
func (e *CleanupError) Error() string {
	return fmt.Sprintf("worker process cleanup failed: %v", e.Cause)
}

/* Unwrap retains underlying cleanup error identity. */
func (e *CleanupError) Unwrap() error { return e.Cause }

/* CleanupIncomplete prevents callers from deleting resources still in use. */
func (e *CleanupError) CleanupIncomplete() bool { return true }

/* monitor closes a failed worker even when no invocation is currently waiting. */
func (w *Worker) monitor() {
	var cause error
	select {
	case <-w.closing:
		return
	case <-w.waitDone:
		w.mu.Lock()
		cause = w.waitErr
		w.mu.Unlock()
		if cause == nil {
			cause = fmt.Errorf("worker exited unexpectedly")
		}
	case <-w.client.Done():
		cause = w.client.Err()
	case <-w.stderr.overflow:
		cause = fmt.Errorf("worker stderr exceeds %d bytes", MaxStderrBytes)
	}
	select {
	case <-w.closing:
		return
	default:
	}
	w.recordFailure(cause)
	w.Close()
}

/*
Close stops protocol work, sends TERM, escalates and reaps under one fresh bound.
The immediate process is waited exactly once by Start's owner goroutine. The
process-tree anchor/job is always closed, including after an ordinary exit.
*/
func (w *Worker) Close() error {
	w.closeOnce.Do(func() {
		close(w.closing)
		deadline := time.Now().Add(CleanupTimeout)
		w.client.Close()
		signalErr := w.tree.Signal(false)
		grace := time.NewTimer(100 * time.Millisecond)
		select {
		case <-w.waitDone:
		case <-grace.C:
		}
		grace.Stop()
		remaining := time.Until(deadline)
		treeErr := w.tree.Close(remaining)
		var waitErr error
		timer := time.NewTimer(max(time.Until(deadline), time.Nanosecond))
		select {
		case <-w.waitDone:
		case <-timer.C:
			waitErr = fmt.Errorf("worker direct process was not reaped within %s", CleanupTimeout)
		}
		timer.Stop()
		cleanup := errors.Join(signalErr, treeErr, waitErr)
		w.mu.Lock()
		if cleanup != nil {
			w.cleanupErr = &CleanupError{Cause: cleanup}
		}
		w.mu.Unlock()
		close(w.done)
	})
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.cleanupErr
}

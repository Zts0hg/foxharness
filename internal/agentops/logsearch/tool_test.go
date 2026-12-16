package logsearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/privatefile"
	"github.com/Zts0hg/foxharness/internal/testsupport/hermetic"
)

type failOnSecondReadCloser struct {
	reads int
}

func (r *failOnSecondReadCloser) Read(p []byte) (int, error) {
	r.reads++
	if r.reads > 1 {
		return 0, fmt.Errorf("reader drained past search limit")
	}
	return copy(p, "ERROR first match\n"), nil
}

func (r *failOnSecondReadCloser) Close() error {
	return nil
}

func TestStopsAfterLimitWithoutDrainingReader(t *testing.T) {
	reader := &failOnSecondReadCloser{}
	tool := New(t.TempDir())
	tool.openLog = func(string) (io.ReadCloser, error) {
		return reader, nil
	}
	raw, err := json.Marshal(map[string]any{"service": "payment", "query": "error", "limit": 1})
	if err != nil {
		t.Fatal(err)
	}
	got, err := tool.Execute(context.Background(), raw)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(got, "ERROR first match") || reader.reads != 1 {
		t.Fatalf("Execute() = %q with %d reads, want first match with one read", got, reader.reads)
	}
}

func TestHonorsCanceledContextBeforeScanning(t *testing.T) {
	tool := New(t.TempDir())
	tool.openLog = func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("ERROR should not scan\n")), nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	raw, err := json.Marshal(map[string]any{"service": "payment", "query": "error", "limit": 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tool.Execute(ctx, raw); err == nil {
		t.Fatal("Execute() error = nil, want context cancellation")
	}
}

/* TestPlanLogAlias requires identical denial before searching an account file. */
func TestPlanLogAlias(t *testing.T) {
	home, logs := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".foxharness", "chatgpt", "accounts.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("opaque-fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, filepath.Join(logs, "test.log")); err != nil {
		t.Skip(err)
	}
	tool := New(logs)
	for _, q := range []string{"opaque", "absent"} {
		got, err := tool.Execute(t.Context(), json.RawMessage(`{"service":"test","query":"`+q+`"}`))
		if !errors.Is(err, privatefile.ErrPrivate) || got != "" {
			t.Error("read private log alias", q)
		}
	}
}

/* TestPlanOrdinaryLogLimit preserves permission data and stops on the first match. */
func TestPlanOrdinaryLogLimit(t *testing.T) {
	for _, line := range []string{`{"Access":"read",`, `{"ID":"ticket","Subject":"example","Refresh":"daily"`} {
		rest := &failOnSecondReadCloser{reads: 1}
		tool := New(t.TempDir())
		tool.openLog = func(string) (io.ReadCloser, error) {
			return io.NopCloser(io.MultiReader(strings.NewReader(line+"\n"), rest)), nil
		}
		got, err := tool.Execute(t.Context(), json.RawMessage(`{"service":"sample","query":"a","limit":1}`))
		if err != nil || got != line || rest.reads != 1 {
			t.Error("ordinary log did not stop at the match", err)
		}
	}
}

/* TestPlanLogStore rejects direct output of the complete compact account file. */
func TestPlanLogStore(t *testing.T) {
	dir := t.TempDir()
	raw := hermetic.ChatGPTStore
	if err := os.WriteFile(filepath.Join(dir, "sample.log"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := New(dir).Execute(t.Context(), json.RawMessage(`{"service":"sample","query":"fixture","limit":1}`))
	if !errors.Is(err, privatefile.ErrPrivate) || out != "" {
		t.Error("returned account file")
	}
}

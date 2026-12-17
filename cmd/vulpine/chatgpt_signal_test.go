//go:build darwin || linux

package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/testsupport/hermetic"
)

type signoutTransport struct{}

/* RoundTrip signals only the isolated test child after its fake request starts. */
func (signoutTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		return nil, err
	}
	<-req.Context().Done()
	return nil, req.Context().Err()
}

/* TestPlanInterruptCLI checks the real command signal handler without contacting a service. */
func TestPlanInterruptCLI(t *testing.T) {
	if os.Getenv("VULPINE_TEST_CHATGPT_CHILD") != "1" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestPlanInterruptCLI$", "-test.timeout=15s")
		cmd.Env = append(os.Environ(), "VULPINE_TEST_CHATGPT_CHILD=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("child failed %v %s", err, out)
		}
		return
	}
	h := t.TempDir()
	dir := filepath.Join(h, ".vulpine", "chatgpt")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"Format":%q,"Host":"test","Accounts":{"one":{"ID":"one","Subject":"offline","Access":"sample","Refresh":"example","Scope":"chatgpt.tokens.use.direct","Expires":%d}}}`, hermetic.ChatGPTStoreFormat, time.Now().Unix()+3600)
	if err := os.WriteFile(filepath.Join(dir, "accounts.json"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	http.DefaultTransport = signoutTransport{}
	err := runConfig(h, []string{"logout", "one"})
	if err == nil || !strings.Contains(err.Error(), "unconfirmed") {
		t.Fatal("lost CLI warning", err)
	}
	got, err := chatgpt.New(h).Accounts(t.Context())
	if err != nil || len(got) != 1 || got[0].SignedIn {
		t.Fatal("local grant still active", err)
	}
}

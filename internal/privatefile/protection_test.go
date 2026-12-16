package privatefile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/internal/testsupport/hermetic"
)

func TestPrivatePaths(t *testing.T) {
	h := t.TempDir()
	dir := filepath.Join(h, ".foxharness", "chatgpt")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, filepath.Join(h, "alias")); err == nil && !Protected(filepath.Join(h, "alias", "pending-x")) {
		t.Fatal("unprotected new file through alias")
	}
	if !Protected(filepath.Join(dir, "accounts.json")) || Protected(filepath.Join(h, "chatgpt", "notes.txt")) {
		t.Fatal("unexpected path classification")
	}
	if !ContainsStore(hermetic.ChatGPTStore) || ContainsStore(`{"Accounts":"guide"}`) {
		t.Fatal("unsafe or excessive output filtering")
	}
}

/* TestPlanStoreBoundary distinguishes a whole store from external diagnostics. */
func TestPlanStoreBoundary(t *testing.T) {
	for _, path := range []string{"protection.go", "content.go", "protection_test.go", "../tools/chatgpt_test.go", "../permission/chatgpt_test.go"} {
		src, err := os.ReadFile(path)
		if err != nil || ContainsStore(string(src)) {
			t.Error("ordinary source suppressed", path, err)
		}
	}
	for _, input := range []string{
		`{"Access":"read","Refresh":"daily"}`,
		`{"ID":"report","Subject":"Inventory","Refresh":"daily"`,
		`{"ID":"sample","Subject":"user","Access":"fixture","Refresh":"other","Generation":1}`,
		`{"message":"selected {\"ID\":\"item\",\"Subject\":\"report\",\"Access\":\"read\"" }`,
	} {
		if Output(input) != input {
			t.Error("changed unrelated text")
		}
	}
	for _, input := range []string{hermetic.ChatGPTStore, "output: " + hermetic.ChatGPTStore} {
		if Output(input) != ErrPrivate.Error() {
			t.Error("direct account dump")
		}
	}
}

/* TestPlanSealedStore checks the platform-neutral envelope without needing a Windows key. */
func TestPlanSealedStore(t *testing.T) {
	payload := "FoxHarness-ChatGPT-DPAPI-v1\x00\x01\xffsynthetic"
	if Output(payload) != ErrPrivate.Error() {
		t.Error("returned sealed account file")
	}
	path := filepath.Join(t.TempDir(), "copy")
	if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if CheckContent(f) != ErrPrivate {
		t.Error("accepted sealed backup")
	}
}

/* TestMissingLinkRead preserves the missing-file signal without enabling writes. */
func TestMissingLinkRead(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, ".foxharness", "chatgpt", "pending")
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "alias")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if !Protected(link) {
		t.Fatal("allowed writing through dangling link")
	}
	if b, err := ReadFile(link); !os.IsNotExist(err) || len(b) > 0 {
		t.Error("missing link target", err)
	}
	if err := os.WriteFile(target, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if b, err := ReadFile(link); err != ErrPrivate || len(b) > 0 {
		t.Error("read private alias", err)
	}
}

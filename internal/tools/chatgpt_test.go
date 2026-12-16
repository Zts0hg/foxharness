package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/testsupport/hermetic"
)

func TestPlanGuardFileTools(t *testing.T) {
	h := t.TempDir()
	dir := filepath.Join(h, ".foxharness", "chatgpt")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "accounts.json")
	data := hermetic.ChatGPTStore
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cases := []string{".foxharness/chatgpt/accounts.json"}
	if os.Symlink(path, filepath.Join(h, "alias")) == nil {
		cases = append(cases, "alias")
	}
	if os.Link(path, filepath.Join(h, "dup")) == nil {
		cases = append(cases, "dup")
	}
	for _, p := range cases {
		args, _ := json.Marshal(map[string]string{"path": p})
		text, err := NewReadFileTool(h).Execute(t.Context(), args)
		if err == nil || strings.Contains(text, "fixture-only") {
			t.Error("disclosed grant via", p)
		}
	}
	result, err := NewBashTool(h).Execute(t.Context(), json.RawMessage(`{"command":"cat .foxharness/chatgpt/accounts.json"}`))
	if strings.Contains(result, "fixture-only") {
		t.Error("credential in tool result", err)
	}
	if _, err := NewEditFileTool(h).Execute(t.Context(), json.RawMessage(`{"path":".foxharness/chatgpt/accounts.json","old_string":"sample","new_string":"other"}`)); err == nil {
		t.Error("edited credentials")
	}
	if _, err := NewWriteFileTool(h).Execute(t.Context(), json.RawMessage(`{"path":".foxharness/chatgpt/accounts.json","content":"other"}`)); err == nil {
		t.Error("overwrote credentials")
	}
}

/* TestPlanHostAliases keeps explicitly selected homes independent of process HOME. */
func TestPlanHostAliases(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	store := filepath.Join(home, ".foxharness", "chatgpt", "accounts.json")
	if err := os.MkdirAll(filepath.Dir(store), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store, []byte("opaque-account-fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(store, filepath.Join(work, "alias")); err != nil {
		t.Skip(err)
	}
	args := json.RawMessage(`{"path":"alias","content":"changed","old_string":"opaque","new_string":"changed"}`)
	if _, err := NewReadFileTool(work).WithUserHome(home).Execute(t.Context(), args); err == nil {
		t.Error("read hard link")
	}
	if _, err := NewEditFileTool(work).WithUserHome(home).Execute(t.Context(), args); err == nil {
		t.Error("edited hard link")
	}
	if _, err := NewWriteFileTool(work).WithUserHome(home).Execute(t.Context(), args); err == nil {
		t.Error("truncated hard link")
	}
	if got, err := os.ReadFile(store); err != nil || string(got) != "opaque-account-fixture" {
		t.Error("changed grant")
	}
}

/* TestPlanStoreOutput checks actual store layout in file and shell reads. */
func TestPlanStoreOutput(t *testing.T) {
	dir := t.TempDir()
	data := hermetic.ChatGPTStore
	for _, raw := range []string{data, strings.Replace(data, "fixture", strings.Repeat("x", MaxReadFileBytes+1), 1)} {
		if err := os.WriteFile(filepath.Join(dir, "copy"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if out, err := NewReadFileTool(dir).Execute(t.Context(), json.RawMessage(`{"path":"copy"}`)); err == nil || out != "" {
			t.Error("read copied account file")
		}
		if out, err := NewBashTool(dir).Execute(t.Context(), json.RawMessage(`{"command":"cat copy"}`)); err != nil || !strings.Contains(out, "private") {
			t.Error("shell returned copied account file", err)
		}
	}
}

/* TestPlanUnclippedPublicFiles preserves complete ordinary files across read and edit. */
func TestPlanUnclippedPublicFiles(t *testing.T) {
	dir := t.TempDir()
	raw := "policy:\n  \"Access\": \"read\"\n  \"Refresh\": \"daily\"\n"
	if err := os.WriteFile(filepath.Join(dir, "example.yml"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	args := json.RawMessage(`{"path":"example.yml","old_string":"daily","new_string":"weekly"}`)
	if got, err := NewReadFileTool(dir).Execute(t.Context(), args); err != nil || got != raw {
		t.Error("complete file unreadable", err)
	}
	if _, err := NewEditFileTool(dir).Execute(t.Context(), args); err != nil {
		t.Error("complete file not editable", err)
	}
}

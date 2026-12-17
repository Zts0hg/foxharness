package packageconfig

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

/* TestHashFileContentErrors distinguishes interrupted reads from size changes at EOF. */
func TestHashFileContentErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := hashFileContent(ctx, io.Discard, strings.NewReader("ab"), "worker", 2); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled before first read: %v", err)
	}

	partial := io.MultiReader(strings.NewReader("a"), iotest.ErrReader(context.DeadlineExceeded))
	if err := hashFileContent(t.Context(), io.Discard, partial, "worker", 2); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("interrupted after one byte: %v", err)
	}

	if err := hashFileContent(t.Context(), io.Discard, strings.NewReader("a"), "worker", 2); err == nil || !strings.Contains(err.Error(), "changed while hashing") {
		t.Errorf("unexpected size at EOF: %v", err)
	}
}

/* TestGenerationValidationIsSharedByInstallationAndStartup checks rooted common validation. */
func TestGenerationValidationIsSharedByInstallationAndStartup(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.Mkdir("skills", 0700); err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"manifestVersion":1,"name":"sample","version":"1.0.0","hostApi":{"minInclusive":"1.0.0","maxExclusive":"2.0.0"},"skills":["skills"]}`)
	if err := root.WriteFile(ManifestFile, raw, 0600); err != nil {
		t.Fatal(err)
	}
	m, err := ReadManifest(root, "")
	if err != nil || m.Name != "sample" {
		t.Fatalf("manifest=%+v %v", m, err)
	}
	first, err := ContentDigest(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("skills/resource", []byte("added"), 0600); err != nil {
		t.Fatal(err)
	}
	second, err := ContentDigest(context.Background(), root)
	if err != nil || first == second {
		t.Fatalf("digest failed to include resource: %s %s %v", first, second, err)
	}
	if err := root.WriteFile(ManifestFile, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadManifest(root, ""); err == nil {
		t.Fatal("startup accepted invalid manifest")
	}
}

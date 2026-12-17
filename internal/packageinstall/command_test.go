package packageinstall

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/testsupport/hermetic"
)

/* TestCommandProcessHelper supplies isolated child behaviors without shell scripts. */
func TestCommandProcessHelper(t *testing.T) {
	index := -1
	for i, arg := range os.Args {
		if arg == "--" {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	args := os.Args[index+1:]
	if len(args) < 1 {
		os.Exit(2)
	}
	switch args[0] {
	case "environment":
		for _, name := range args[1:] {
			if value, ok := os.LookupEnv(name); ok {
				os.Stdout.WriteString(name + "=" + value + "\n")
			}
		}
	case "stdout":
		os.Stdout.Write(bytes.Repeat([]byte("x"), MaxCommandOutput+1))
	case "stderr":
		os.Stderr.Write(bytes.Repeat([]byte("y"), MaxCommandOutput+1))
	case "success":
		os.Stdout.WriteString("bounded result")
	case "wait":
		if err := os.WriteFile(args[1], []byte("ready"), 0600); err != nil {
			os.Exit(3)
		}
		time.Sleep(time.Minute)
	case "descendant":
		cmd := exec.Command(os.Args[0], "-test.run=^TestCommandProcessHelper$", "--", "heartbeat", args[1])
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			os.Exit(4)
		}
	case "heartbeat":
		for {
			f, err := os.OpenFile(args[1], os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
			if err != nil {
				os.Exit(5)
			}
			f.WriteString("x")
			f.Close()
			time.Sleep(5 * time.Millisecond)
		}
	default:
		os.Exit(6)
	}
	os.Exit(0)
}

/* TestCommandBoundsIndependentStreams covers T010-S05 output and normal completion. */
func TestCommandBoundsIndependentStreams(t *testing.T) {
	for _, mode := range []string{"success", "stdout", "stderr"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			out, err := runCommand(ctx, t.TempDir(), os.Args[0], "-test.run=^TestCommandProcessHelper$", "--", mode)
			if mode == "success" {
				if err != nil || string(out) != "bounded result" {
					t.Fatalf("success=%q %v", out, err)
				}
				return
			}
			var failure *ProcessError
			if !errors.As(err, &failure) || failure.Cleanup != nil || !strings.Contains(err.Error(), "overflow") {
				t.Fatalf("overflow result=%v", err)
			}
			if len(out) != 0 || strings.Contains(err.Error(), strings.Repeat("x", 40)) || strings.Contains(err.Error(), strings.Repeat("y", 40)) {
				t.Fatal("output leaked through failure")
			}
		})
	}
}

/* TestCommandCancellationAndDescendantCleanup verifies bounded process ownership. */
func TestCommandCancellationAndDescendantCleanup(t *testing.T) {
	for _, mode := range []string{"wait", "descendant"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			marker := filepath.Join(dir, "marker")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				_, err := runCommand(ctx, dir, os.Args[0], "-test.run=^TestCommandProcessHelper$", "--", mode, marker)
				done <- err
			}()
			if mode == "wait" {
				timer := time.NewTimer(3 * time.Second)
				defer timer.Stop()
				ticker := time.NewTicker(5 * time.Millisecond)
				defer ticker.Stop()
			ready:
				for {
					select {
					case <-timer.C:
						t.Fatal("helper did not start")
					case <-ticker.C:
						if _, err := os.Stat(marker); err == nil {
							break ready
						}
					}
				}
				cancel()
			}
			err := <-done
			var failure *ProcessError
			if !errors.As(err, &failure) || failure.Cleanup != nil {
				t.Fatalf("cleanup=%v", err)
			}
			if mode == "wait" && !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation lost: %v", err)
			}
			if mode == "descendant" {
				if !errors.Is(err, exec.ErrWaitDelay) {
					t.Fatalf("surviving output owner not reported: %v", err)
				}
				before, err := os.ReadFile(marker)
				if err != nil {
					t.Fatal(err)
				}
				timer := time.NewTimer(50 * time.Millisecond)
				<-timer.C
				after, err := os.ReadFile(marker)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(before, after) {
					t.Fatal("descendant continued modifying staging after cleanup")
				}
			}
		})
	}
}

/* TestCommandClearsRepositoryLocalGitEnvironment preserves transport configuration without caller repository state. */
func TestCommandClearsRepositoryLocalGitEnvironment(t *testing.T) {
	repository, err := hermetic.NewLocalGitRepository(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	local, err := repository.Git(t.Context(), "rev-parse", "--local-env-vars")
	if err != nil {
		t.Fatal(err)
	}
	blocked := append(strings.Fields(local), "GIT_CONFIG_KEY_0", "GIT_CONFIG_VALUE_0")
	if len(blocked) < 3 {
		t.Fatal("Git did not identify its repository-local environment")
	}
	for _, name := range blocked {
		t.Setenv(name, "inherited-repository-state")
	}
	preserved := map[string]string{
		"GIT_SSH_COMMAND":              "fixture-ssh",
		"GIT_ASKPASS":                  "fixture-askpass",
		"GIT_CONFIG_GLOBAL":            "fixture-global-config",
		"SSH_AUTH_SOCK":                "fixture-agent",
		"VULPINE_PACKAGE_COMMAND_TEST": "preserved",
	}
	args := []string{"-test.run=^TestCommandProcessHelper$", "--", "environment"}
	args = append(args, blocked...)
	for name, value := range preserved {
		t.Setenv(name, value)
		args = append(args, name)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	output, err := runCommand(ctx, t.TempDir(), os.Args[0], args...)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range blocked {
		if strings.Contains(string(output), name+"=") {
			t.Errorf("repository-local environment reached acquisition process: %s", name)
		}
	}
	for name, value := range preserved {
		if !strings.Contains(string(output), name+"="+value+"\n") {
			t.Errorf("transport or ordinary environment was removed: %s", name)
		}
	}
}

package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/agentops"
	"github.com/Zts0hg/vulpine/internal/approval"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/settings"
	"strings"
	"testing"
)

/* TestTaskLogin checks the provider captured by the running service, including an already admitted task. */
func TestTaskLogin(t *testing.T) {
	t.Run("S5.5", func(t *testing.T) {
		ctx := t.Context()
		home, work := t.TempDir(), t.TempDir()
		store := session.NewFileStoreWithHome(work, home)
		cfg := &settings.Settings{}
		p := llmconfig.Profile{Protocol: "claude", Auth: "api-key", Model: "m", BaseURL: "https://example.invalid/v1"}
		ref, err := settings.SaveLogin(home, cfg, "first", p, "first-key")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = settings.SaveLogin(home, cfg, "other", p, "other-key"); err != nil {
			t.Fatal(err)
		}
		cfg.LLM.DefaultProvider = "first"
		if err = settings.Save(home, cfg); err != nil {
			t.Fatal(err)
		}
		if _, err := newConfiguredLLMProvider(home, mapEnv{"VULPINE_LLM_API_KEY": ""}.Lookup); err == nil {
			t.Fatal("blank override used the stored key")
		}
		bind := func(id string) agentops.TaskExecutionFactory {
			env := mapEnv{}
			if id != "" {
				env["VULPINE_LLM_PROVIDER"] = id
			}
			client, e := newConfiguredLLMProvider(home, env.Lookup)
			if e != nil {
				t.Fatal(e)
			}
			factory := newAgentOpsTaskExecutionFactory(client, work, t.TempDir(), discardAgentOpsMessenger{}, store, approval.NewStore())

			return factory
		}
		first, other := bind(""), bind("other")
		req := agentops.TaskExecutionRequest{Task: agentops.Task{TaskID: "a", ChatID: "test", SenderID: "local", MessageID: "first"}, Prompt: "task"}
		prepared, err := first.PrepareTask(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		cfg.LLM.DefaultProvider = "other"
		if err = settings.Save(home, cfg); err != nil {
			t.Fatal(err)
		}
		if err = settings.RemoveKey(home, ref); err != nil {
			t.Fatal(err)
		}
		app, e := prepared.Start(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if e = app.Drain(ctx); e != nil {
			t.Fatal(e)
		}
		req.Task.TaskID = "b"
		if _, err := first.PrepareTask(ctx, req); err == nil || !strings.Contains(err.Error(), "vulpine config") || strings.Contains(err.Error(), "first-key") {
			t.Errorf("removed login admitted or unsafe guidance: %v", err)
		}
		req.Task.ChatID = "independent"
		unrelated, err := other.PrepareTask(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		if unrelated.Session.ID == "" {
			t.Fatal("unrelated login failed")
		}
	})
}

/* taskLoginMessenger records final AgentOps messages after task admission fails. */
type taskLoginMessenger struct {
	messages []string
}

func (m *taskLoginMessenger) SendText(ctx context.Context, chatID, text string) error {
	_, bounded := ctx.Deadline()
	if chatID != "local" || ctx.Err() != nil || !bounded {
		return errors.New("invalid terminal delivery")
	}
	m.messages = append(m.messages, text)
	return nil
}

/* TestTaskLoginOutcome checks the public cancellation reason through the real runner. */
func TestTaskLoginOutcome(t *testing.T) {
	for _, kind := range []string{"shutdown", "deadline", "read error", "cancelled read"} {
		t.Run(kind, func(t *testing.T) {
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			home, work := t.TempDir(), t.TempDir()
			cfg := llmconfig.ResolvedConfig{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "test", Model: "m", UserHome: home}
			calls := 0
			client, err := provider.NewTaskProvider(cfg, func(check context.Context) error {
				calls++
				switch kind {
				case "shutdown":
					stop()
					<-check.Done()
					return check.Err()
				case "deadline":
					return fmt.Errorf("read grant: %w", context.DeadlineExceeded)
				case "cancelled read":
					return fmt.Errorf("read grant: %w", context.Canceled)
				default:
					return errors.New("unavailable")
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			m := &taskLoginMessenger{}
			factory := newAgentOpsTaskExecutionFactory(client, work, t.TempDir(), m, session.NewFileStoreWithHome(work, home), approval.NewStore())
			agentops.NewRunner(factory, m).Run(ctx, agentops.Task{TaskID: "check-login", ChatID: "local", SenderID: "test", MessageID: "1", Text: "test"})
			if calls != 1 || len(m.messages) != 1 {
				t.Fatal("unexpected login or delivery", calls, m.messages)
			}
			if kind == "read error" {
				if !strings.Contains(m.messages[0], "vulpine config") || !strings.Contains(m.messages[0], "unavailable") {
					t.Fatal("missing recovery guidance", m.messages)
				}
				return
			}
			cause := context.Canceled
			if kind == "deadline" {
				cause = context.DeadlineExceeded
			}
			if m.messages[0] != "AgentOps 任务失败： "+cause.Error() {
				t.Fatal("misleading cancellation", m.messages)
			}
		})
	}
}

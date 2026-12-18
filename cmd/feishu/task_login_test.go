package main

import (
	"context"
	"github.com/Zts0hg/vulpine/internal/approval"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/feishu"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/llmresolve"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/settings"
	"strings"
	"testing"
)

/* TestTaskLogin checks the provider captured by the running service, including an already admitted task. */
func TestTaskLogin(t *testing.T) {
	t.Run("S5.4", func(t *testing.T) {
		ctx := t.Context()
		home, work := t.TempDir(), t.TempDir()
		store := session.NewFileStoreWithHome(work, home)
		cfg := &settings.Settings{}
		p := llmconfig.Profile{Protocol: "openai", Auth: "api-key", Model: "m", BaseURL: "https://example.invalid/v1"}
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
		bind := func(id string) feishu.TaskExecutionFactory {
			env := mapEnv{}
			if id != "" {
				env["VULPINE_LLM_PROVIDER"] = id
			}
			client, e := newConfiguredLLMProvider(home, env.Lookup)
			if e != nil {
				t.Fatal(e)
			}
			factory := newFeishuTaskExecutionFactory(client, work, discardFeishuMessenger{}, store, approval.NewStore())
			t.Cleanup(func() {
				if e := factory.Close(context.WithoutCancel(ctx)); e != nil {
					t.Error(e)
				}
			})
			return factory
		}
		first, other := bind(""), bind("other")
		req := feishu.TaskExecutionRequest{Task: feishu.Task{TaskID: "a", ChatID: "test", SenderID: "local", MessageID: "first"}, Prompt: "task"}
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
		if prepared.Application == nil || prepared.SetupError != nil {
			t.Fatal("lost admitted task")
		}
		if e := prepared.Drain(ctx); e != nil {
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
		if unrelated.Application == nil || unrelated.SetupError != nil {
			t.Fatal("unrelated login failed")
		}
		if err := unrelated.Drain(ctx); err != nil {
			t.Fatal(err)
		}
	})
}

/* loginCheckReader controls the point at which a local account lookup finishes. */
type loginCheckReader func(context.Context) ([]chatgpt.Account, error)

func (f loginCheckReader) Accounts(ctx context.Context) ([]chatgpt.Account, error) {
	return f(ctx)
}

/* loginCheckMessenger observes delivery without a real Feishu connection. */
type loginCheckMessenger struct {
	texts     []string
	expired   bool
	unbounded bool
}

func (m *loginCheckMessenger) SendText(ctx context.Context, _ string, text string) error {
	_, bounded := ctx.Deadline()
	m.unbounded = m.unbounded || !bounded
	m.expired = m.expired || ctx.Err() != nil
	m.texts = append(m.texts, text)
	return ctx.Err()
}

/* TestTaskLoginDelivery checks cancellation during local lookup and ordinary missing credentials. */
func TestTaskLoginDelivery(t *testing.T) {
	for _, kind := range []string{"shutdown", "deadline", "removed"} {
		t.Run(kind, func(t *testing.T) {
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			home, work := t.TempDir(), t.TempDir()
			cfg := llmconfig.ResolvedConfig{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "test", Model: "m", UserHome: home}
			calls := 0
			reader := loginCheckReader(func(check context.Context) ([]chatgpt.Account, error) {
				calls++
				switch kind {
				case "shutdown":
					stop()
					<-check.Done()
					return nil, check.Err()
				case "deadline":
					return nil, context.DeadlineExceeded
				default:
					return []chatgpt.Account{{ID: "other", SignedIn: true}}, nil
				}
			})
			client, err := provider.NewTaskProvider(cfg, func(check context.Context) error { return llmresolve.CheckLogin(check, home, cfg, reader) })
			if err != nil {
				t.Fatal(err)
			}
			messenger := &loginCheckMessenger{}
			factory := newFeishuTaskExecutionFactory(client, work, messenger, session.NewFileStoreWithHome(work, home), approval.NewStore())
			tasks := make(chan feishu.Task, 1)
			tasks <- feishu.Task{TaskID: "task-17", ChatID: "local", SenderID: "user", MessageID: "test", Text: "test"}
			close(tasks)
			feishu.NewRunner(factory, messenger).Start(ctx, tasks)
			if calls != 1 || len(factory.sessions) != 0 || len(messenger.texts) != 2 || messenger.expired || messenger.unbounded {
				t.Fatalf("unexpected admission or delivery: reads %d, messages %+v", calls, messenger)
			}
			msg := messenger.texts[1]
			if !strings.Contains(msg, "task-17") {
				t.Fatal("uncorrelated outcome", msg)
			}
			if kind == "removed" {
				if !strings.Contains(msg, "vulpine config") || strings.Contains(msg, "已取消") {
					t.Fatal("missing login guidance", msg)
				}
				return
			}
			want := context.Canceled
			if kind == "deadline" {
				want = context.DeadlineExceeded
			}
			if !strings.Contains(msg, "已取消") || !strings.Contains(msg, want.Error()) || strings.Contains(msg, "vulpine config") {
				t.Fatal("incorrect cancellation", msg)
			}
		})
	}
}

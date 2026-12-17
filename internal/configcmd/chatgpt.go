package configcmd

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"strings"
)

type planClient interface {
	Accounts(context.Context) ([]chatgpt.Account, error)
	Login(context.Context, string, func(string)) (chatgpt.Account, error)
	Logout(context.Context, string) error
	Models(context.Context, string) ([]chatgpt.Model, error)
}

const planNotice = "ChatGPT plan usage may consume your allowance or credits. Manage usage at " + chatgpt.UsageURL
const defaultNotice = "Using this default can charge remote and automated tasks to your ChatGPT plan."

/* context returns the command lifetime for a wizard invocation. */
func (w *Wizard) context() context.Context {
	if w.ctx != nil {
		return w.ctx
	}
	return context.Background()
}

/* client keeps ordinary configuration independent of ChatGPT credentials. */
func (w *Wizard) client() planClient {
	if w.plans != nil {
		return w.plans
	}
	return chatgpt.New(w.HomeDir)
}

/* signIn presents the browser link even when the system opener is unavailable. */
func (w *Wizard) signIn(id string) (chatgpt.Account, error) {
	ctx, cancel := context.WithCancel(w.context())
	defer cancel()
	a, err := w.client().Login(ctx, id, func(link string) {
		fmt.Fprintln(w.Out, "Open this link on this computer to authorize Vulpine Harness:", link)
		chatgpt.OpenBrowser(ctx, link)
	})
	if err == nil {
		fmt.Fprintln(w.Out, "Signed in:", a.Label)
		fmt.Fprintln(w.Out, planNotice)
	}
	return a, err
}

/* accountAction handles explicit account management without changing another profile. */
func (w *Wizard) accountAction(action, id string) error {
	switch action {
	case "status":
		accounts, err := w.client().Accounts(w.context())
		if err != nil {
			return err
		}
		fmt.Fprintln(w.Out, planNotice)
		if len(accounts) == 0 {
			fmt.Fprintln(w.Out, "No ChatGPT accounts. Run vulpine config login.")
		}
		for _, a := range accounts {
			fmt.Fprintf(w.Out, "%s  signed in: %t\n", a.Label, a.SignedIn)
		}
		return w.ListProfiles()
	case "logout":
		if id == "" {
			return errors.New("use vulpine config logout <account-id> from vulpine config status")
		}
		if err := w.client().Logout(w.context(), id); err != nil {
			return err
		}
		fmt.Fprintln(w.Out, "Signed out of ChatGPT.")
		return nil
	case "login":
		if id == "" {
			return w.setupPlan()
		}
		a, err := w.signIn(id)
		if err != nil {
			return err
		}
		_, err = w.planModels(w.context(), a.ID)
		return err
	}
	return errors.New("unknown ChatGPT action")
}

/* setupPlan binds a saved or newly authorized registration to a named profile. */
func (w *Wizard) setupPlan() error {
	ctx := w.context()
	accounts, err := w.client().Accounts(ctx)
	if err != nil {
		return err
	}
	var account chatgpt.Account
	if len(accounts) > 0 {
		var options []string
		for _, a := range accounts {
			label := a.Label
			if !a.SignedIn {
				label += " (sign in again)"
			}
			options = append(options, label)
		}
		options = append(options, "Sign in with another ChatGPT account")
		idx, err := w.Prompter.Choose("ChatGPT account", options)
		if err != nil {
			return err
		}
		if idx < len(accounts) {
			account = accounts[idx]
		}
	}
	if !account.SignedIn {
		account, err = w.signIn(account.ID)
		if err != nil {
			return err
		}
	}
	models, err := w.planModels(ctx, account.ID)
	if err != nil {
		return err
	}
	labels := make([]string, len(models))
	for i, m := range models {
		labels[i] = fmt.Sprintf("%s (%s)", m.Name, m.ID)
	}
	fmt.Fprintln(w.Out, "Available models depend on your account and may differ from Codex.")
	idx, err := w.Prompter.Choose("ChatGPT model", labels)
	if err != nil {
		return err
	}
	name, err := w.Prompter.Line("Profile name", "chatgpt")
	if err != nil {
		return err
	}
	if strings.TrimSpace(name) == "" {
		return errors.New("profile name required")
	}
	profile := llmconfig.Profile{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: account.ID, Model: models[idx].ID}
	fmt.Fprintln(w.Out, planNotice)
	return w.finishProfile(name, profile)
}

/* planModels gives a recovery command that also works before a profile exists. */
func (w *Wizard) planModels(ctx context.Context, id string) ([]chatgpt.Model, error) {
	models, err := w.client().Models(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("%w. Run vulpine config login to retry model selection", err)
	}
	return models, nil
}

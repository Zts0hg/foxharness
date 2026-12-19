package tui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/Zts0hg/vulpine/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

func pendingPreviewRequest(m *Model, want ConnectionRequest) bool {
	return m.planCancel != nil && m.connectionIntent != nil && *m.connectionIntent == want
}

/* previewConnection replies only to a pending request. No login command is executed. */
func previewConnection(m *Model, want ConnectionRequest, result ConnectionResult, err error) bool {
	if !pendingPreviewRequest(m, want) {
		return false
	}
	m.planCancel()
	previewSend(m, connectionDone{seq: m.planSeq, action: want.Action, result: result, err: err})
	return m.planCancel == nil
}

func connectionMenu(command, action, title string, options ...ConnectionOption) PreviewStep {
	return PreviewStep{"menu", title, func(m *Model) bool {
		previewSubmit(m, command)
		return previewConnection(m, ConnectionRequest{Action: action}, ConnectionResult{Options: slices.Clone(options)}, nil) &&
			m.connectionDialog != nil && m.connectionDialog.index == 0 && len(m.connectionDialog.matches()) == len(options)
	}}
}

func connectionPreviews() []PreviewScene {
	down, enter, esc := previewKey(tea.KeyDown), previewKey(tea.KeyEnter), previewKey(tea.KeyEsc)
	providers := connectionMenu("/login", "login", "Connect a provider",
		ConnectionOption{Label: "ChatGPT · sign in or reuse an account", Request: ConnectionRequest{Action: "accounts"}},
		ConnectionOption{Label: "Example API", Request: ConnectionRequest{Action: "key", Preset: "Example"}},
		ConnectionOption{Label: "Custom provider", Request: ConnectionRequest{Action: "custom"}})
	highlight := keysStep("highlight", "Highlight second option", func(m *Model) bool { return m.connectionDialog != nil && m.connectionDialog.index == 1 }, down)
	cancel := keysStep("cancel", "Dismiss picker", func(m *Model) bool { return m.connectionDialog == nil && m.planCancel == nil && !m.planSigningIn }, esc)
	accounts := PreviewStep{"accounts", "Saved and new accounts", func(m *Model) bool {
		previewSend(m, enter)
		options := []ConnectionOption{
			{Label: "Signed in · Reuse · Demo", Request: ConnectionRequest{Action: "chatgpt", Account: "demo"}},
			{Label: "Sign in again · Demo", Request: ConnectionRequest{Action: "renew", Account: "demo"}},
			{Label: "Sign in with a new ChatGPT account", Request: ConnectionRequest{Action: "chatgpt"}},
		}
		return !m.planSigningIn && previewConnection(m, ConnectionRequest{Action: "accounts"}, ConnectionResult{Options: options}, nil) && m.connectionDialog != nil && m.connectionDialog.index == 0 && len(m.connectionDialog.options) == len(options)
	}}
	newAccount := keysStep("new", "New account", func(m *Model) bool { return m.connectionDialog != nil && m.connectionDialog.index == 2 }, down, down)
	signIn := ConnectionRequest{Action: "chatgpt"}
	reuse := ConnectionRequest{Action: "chatgpt", Account: "demo"}
	switchModel := ConnectionRequest{Action: "choose", Provider: "demo-large", Model: "sample-large", Snapshot: [32]byte{2}}
	logout := ConnectionRequest{Action: "forget", Account: "demo"}
	waitFor := func(want ConnectionRequest) PreviewStep {
		return keysStep("waiting", "Waiting for sign-in", func(m *Model) bool { return m.planSigningIn && pendingPreviewRequest(m, want) }, enter)
	}
	waiting := waitFor(signIn)
	return []PreviewScene{
		{ID: "startup", Title: "Startup · new user", disconnected: true, Steps: []PreviewStep{
			keysStep("empty", "No model · /login", func(m *Model) bool { return m.needsModel() && m.modelName == "" }),
			keysStep("draft", "Type /login", func(m *Model) bool { return string(m.input) == "/login" }, previewText("/login")),
			keysStep("loading", "Loading providers", func(m *Model) bool { return pendingPreviewRequest(m, ConnectionRequest{Action: "login"}) }, enter),
		}},
		{ID: "login", Title: "Login · provider search", disconnected: true, Steps: []PreviewStep{
			providers, highlight,
			keysStep("filter", "Filtered choices", func(m *Model) bool { return m.connectionDialog != nil && len(m.connectionDialog.matches()) == 1 }, previewText("Example")),
			keysStep("empty", "No search results", func(m *Model) bool { return m.connectionDialog != nil && len(m.connectionDialog.matches()) == 0 }, previewText("zzz")),
			cancel,
		}},
		{ID: "fullaccess", Title: "Permissions · Full Access", Steps: []PreviewStep{
			keysStep("active", "Persistent warning", func(m *Model) bool {
				return m.permissionSnapshot.EffectiveMode == app.PermissionModeFullAccess
			}),
			providers, cancel,
		}},
		{ID: "key", Title: "Login · API key", disconnected: true, Steps: []PreviewStep{
			providers, highlight,
			keysStep("field", "Private field", func(m *Model) bool { return m.connectionDialog != nil && m.connectionDialog.field == "key" }, enter),
			keysStep("masked", "Masked input", func(m *Model) bool { return m.connectionDialog != nil && len(m.connectionDialog.input) == 6 }, previewText("sample")),
			cancel,
		}},
		{ID: "custom", Title: "Custom provider · plain text fields", disconnected: true, Steps: []PreviewStep{
			providers,
			keysStep("provider", "Custom provider", func(m *Model) bool { return m.connectionDialog != nil && m.connectionDialog.index == 2 }, down, down),
			keysStep("protocol", "Protocol choices", func(m *Model) bool {
				d := m.connectionDialog
				return d != nil && len(d.options) == 2 && d.index == 0 && d.options[0].Request.Action == "endpoint"
			}, enter),
			keysStep("endpoint", "API base URL", func(m *Model) bool {
				d := m.connectionDialog
				return d != nil && d.field == "endpoint" && d.request.Protocol == "openai" && string(d.input) == "https://example.invalid/v1"
			}, enter, previewText("https://example.invalid/v1")),
			keysStep("model", "Enter model ID", func(m *Model) bool {
				d := m.connectionDialog
				return d != nil && d.field == "model" && d.request.Endpoint == "https://example.invalid/v1" && string(d.input) == "sample-large"
			}, enter, previewText("sample-large")),
			keysStep("optional", "Optional credential", func(m *Model) bool {
				d := m.connectionDialog
				return d != nil && d.field == "optional" && d.request.Model == "sample-large" && len(d.input) == 0
			}, enter),
			cancel,
		}},
		{ID: "signin", Title: "Sign in · account", disconnected: true, Steps: []PreviewStep{
			providers, accounts, newAccount, waiting,
			{"link", "Browser handoff", func(m *Model) bool {
				const link = "https://example.invalid/sign-in"
				previewSend(m, planLink{m.planSeq, link})
				return m.planSigningIn && strings.Contains(lastPreviewEntry(m).body, link)
			}},
			{"failure", "Sign-in failure", func(m *Model) bool {
				return previewConnection(m, signIn, ConnectionResult{}, errors.New("Sign-in expired. Try again.")) && lastPreviewEntry(m).err
			}},
			repeatedStep(providers, "retry"), repeatedStep(accounts, "choose"), repeatedStep(newAccount, "again"), repeatedStep(waiting, "pending"),
			{"cancel", "Cancelled request", func(m *Model) bool {
				previewSend(m, esc)
				return m.connectionDismissed && previewConnection(m, signIn, ConnectionResult{}, context.Canceled) && !m.planSigningIn && !m.connectionDismissed && m.connectionDialog == nil && m.needsModel()
			}},
		}},
		{ID: "account", Title: "Account · reuse and choose a model", disconnected: true, Steps: []PreviewStep{
			providers, accounts, waitFor(reuse),
			{"authorized", "Signed in · model catalog and plan usage", func(m *Model) bool {
				result := ConnectionResult{
					Message: "Signed in as Demo. ChatGPT plan usage may consume credits. https://example.invalid/usage Use /model to choose a model.",
					Options: []ConnectionOption{
						{Label: "sample-large · Large", Request: ConnectionRequest{Action: "register", Account: "demo", Model: "sample-large"}},
						{Label: "sample-small · Small", Request: ConnectionRequest{Action: "register", Account: "demo", Model: "sample-small"}},
					},
				}
				return previewConnection(m, reuse, result, nil) && m.connectionDialog != nil && m.connectionDialog.notice == result.Message && m.connectionDialog.index == 0 && len(m.connectionDialog.options) == 2 && !m.planSigningIn
			}},
			highlight, cancel,
		}},
		{ID: "model", Title: "Model · selection", Steps: []PreviewStep{
			connectionMenu("/model", "models", "Current model",
				ConnectionOption{Label: "demo / glm-4.5-air", Current: true, Request: ConnectionRequest{Action: "choose", Provider: "demo", Model: "glm-4.5-air", Snapshot: [32]byte{1}}},
				ConnectionOption{Label: "demo-large / sample-large", Request: switchModel}),
			highlight,
			keysStep("loading", "Switching model", func(m *Model) bool { return pendingPreviewRequest(m, switchModel) && m.connectionDialog == nil }, enter),
			{"connected", "Model changed · offer default", func(m *Model) bool {
				result := ConnectionResult{Changed: true, Model: switchModel.Model, Provider: switchModel.Provider, Profile: switchModel.Provider, Protocol: "claude", OfferDefault: true}
				return previewConnection(m, switchModel, result, nil) && m.modelName == result.Model && m.providerID == switchModel.Provider && m.connectionDialog != nil && m.connectionDialog.field == "default"
			}},
			keysStep("keep", "Keep current default", func(m *Model) bool {
				return m.modelName == "sample-large" && m.connectionDialog == nil && m.planCancel == nil
			}, enter),
		}},
		{ID: "logout", Title: "Logout · saved account", Steps: []PreviewStep{
			connectionMenu("/logout", "logout", "Choose login", ConnectionOption{Label: "Demo account", Request: logout}),
			keysStep("waiting", "Signing out", func(m *Model) bool { return m.planLoggingOut && pendingPreviewRequest(m, logout) }, enter),
			{"removed", "Signed out", func(m *Model) bool {
				return previewConnection(m, logout, ConnectionResult{Changed: true, Message: "Login removed."}, nil) && m.needsModel() && m.plan.Account == ""
			}},
		}},
	}
}

func repeatedStep(step PreviewStep, id string) PreviewStep { step.ID = id; return step }

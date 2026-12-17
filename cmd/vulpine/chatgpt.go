package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/tui"
)

/* planControls binds the terminal to the same registration as its runtime. */
func planControls(home, id string) tui.PlanControls {
	client := chatgpt.New(home)
	controls := tui.PlanControls{Account: id, Usage: chatgpt.UsageURL}
	controls.Authorize = func(ctx context.Context, action string, display func(string)) (string, error) {
		if action == "/logout" {
			if id == "" {
				return "", errors.New("no active ChatGPT profile. See vulpine config status")
			}
			if err := client.Logout(ctx, id); err != nil {
				return "", err
			}
			return "Signed out. Use /login to reconnect.", nil
		}
		a, err := client.Login(ctx, id, func(link string) { display(link); chatgpt.OpenBrowser(ctx, link) })
		if err != nil {
			return "", err
		}
		models, err := client.Models(ctx, a.ID)
		return planLoginMessage(a.Label, id, len(models), err), nil
	}
	if id != "" {
		controls.Models = func(ctx context.Context) ([]tui.PlanModel, error) {
			models, err := client.Models(ctx, id)
			if err != nil {
				return nil, err
			}
			choices := make([]tui.PlanModel, len(models))
			for i, m := range models {
				choices[i] = tui.PlanModel{ID: m.ID, Name: m.Name}
			}
			return choices, nil
		}
	}
	return controls
}

/* planLoginMessage reports the saved login independently of catalog availability. */
func planLoginMessage(label, id string, count int, err error) string {
	notice := fmt.Sprintf("Signed in as %s. ChatGPT plan usage can consume allowance or credits. %s", label, chatgpt.UsageURL)
	hint := "Use /model to load the catalog and choose a model."
	if id == "" {
		hint = "Run vulpine config login to select the saved account and create a profile. Restart Vulpine with that profile."
	}
	if err != nil {
		return fmt.Sprintf("%s Model list unavailable. %s. %s", notice, err, hint)
	}
	return fmt.Sprintf("%s · %d visible models. %s", notice, count, hint)
}

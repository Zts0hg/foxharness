package chatgpt

import (
	"context"
	"net/url"
	"os/exec"
	"runtime"
	"time"
)

/* OpenBrowser starts the platform URL handler for a public sign-in request only. */
func OpenBrowser(ctx context.Context, link string) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.Host != "auth.openai.com" || u.Path != "/api/accounts/authorize" || u.Query().Has("id_token_hint") {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.CommandContext(ctx, "/usr/bin/open", link)
		case "windows":
			cmd = exec.CommandContext(ctx, "rundll32.exe", "url.dll,FileProtocolHandler", link)
		default:
			cmd = exec.CommandContext(ctx, "xdg-open", link)
		}
		cmd.WaitDelay = time.Second
		_ = cmd.Run()
	}()
}

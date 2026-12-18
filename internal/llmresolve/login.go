package llmresolve

import (
	"context"
	"errors"

	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/settings"
)

/* ErrLoginRemoved signals confirmed removal, distinct from a transient read error. */
var ErrLoginRemoved = errors.New("saved login removed, sign in again with vulpine config")

/* AccountReader inspects the local registration without refreshing a token. */
type AccountReader interface {
	Accounts(context.Context) ([]chatgpt.Account, error)
}

/*
	SignedInAccount looks up one local registration without refreshing its grant.

A successful read with no signed-in match is distinct from a storage error.
*/
func SignedInAccount(ctx context.Context, reader AccountReader, id string) (chatgpt.Account, bool, error) {
	accounts, err := reader.Accounts(ctx)
	if err != nil {
		return chatgpt.Account{}, false, err
	}
	for _, a := range accounts {
		if a.ID == id && a.SignedIn {
			return a, true, nil
		}
	}
	return chatgpt.Account{}, false, nil
}

/* CheckLogin checks only the credential captured by this connection. Never resolve a new default here. */
func CheckLogin(ctx context.Context, home string, c llmconfig.ResolvedConfig, accounts AccountReader) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.Auth == llmconfig.AuthChatGPT {
		if accounts == nil {
			accounts = chatgpt.New(home)
		}
		_, signedIn, err := SignedInAccount(ctx, accounts, c.ChatGPTAccount)
		if err != nil {
			return err
		}
		if !signedIn {
			return ErrLoginRemoved
		}
		return nil
	}
	if c.APIKeySource != "stored" {
		return nil
	}
	key, err := settings.ReadKey(home, c.APIKeyRef, llmconfig.Profile{Protocol: c.Protocol, BaseURL: c.BaseURL})
	if errors.Is(err, settings.ErrMissingKey) || (err == nil && !c.MatchesAPIKey(key)) {
		return ErrLoginRemoved
	}
	return err
}

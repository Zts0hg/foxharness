package extension_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* ExampleServe illustrates two core-owned stages in an independently built generic worker. */
func ExampleServe() {
	registration := extension.Registration{Package: "demo", Entries: []extension.EntryRegistration{{
		Name: "run", ArgumentsSchema: json.RawMessage(`{"type":"object"}`), Run: func(ctx context.Context, invocation extension.Invocation, core extension.Core) (json.RawMessage, error) {
			var ids []string
			for _, prompt := range []string{"Describe the supplied task", "Summarize the result"} {
				result, err := core.Run(ctx, agent.RunRequest{Prompt: prompt, Options: invocation.Options})
				ids = append(ids, result.RunID)
				if err != nil {
					return nil, err
				}
			}
			return json.Marshal(ids)
		},
	}}}
	if err := extension.Serve(context.Background(), os.Stdin, os.Stdout, registration); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

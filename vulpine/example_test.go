package vulpine_test

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/vulpine"
)

/* ExampleNew illustrates explicit provider configuration and cleanup after a synchronous run. */
func ExampleNew() {
	work, err := os.Getwd()
	if err != nil {
		log.Print(err)
		return
	}
	host, err := vulpine.New(context.Background(), agent.Config{
		WorkDir: work, DefaultModel: "primary", AllowedTools: []string{},
		Models: []agent.ModelDefinition{{ID: "primary", Provider: agent.ProviderOpenAI, Model: os.Getenv("VULPINE_EXAMPLE_MODEL"), BaseURL: os.Getenv("VULPINE_EXAMPLE_ENDPOINT"), Auth: agent.AuthAPIKey, APIKey: os.Getenv("VULPINE_EXAMPLE_KEY")}},
	})
	if err != nil {
		log.Print(err)
		return
	}
	defer func() {
		if err := host.Close(context.Background()); err != nil {
			log.Print(err)
		}
	}()
	session, err := host.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		log.Print(err)
		return
	}
	defer func() {
		if err := session.Close(context.Background()); err != nil {
			log.Print(err)
		}
	}()
	result, err := session.Run(context.Background(), agent.RunRequest{Prompt: "Explain the supplied task"}, nil)
	fmt.Println(result.SessionID, result.RunID, result.Status, result.FinalMessage)
	if err != nil {
		log.Print(err)
	}
}

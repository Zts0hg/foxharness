# Embed the Vulpine core

Vulpine keeps one Go module, `github.com/Zts0hg/vulpine`. Applications import `agent` for owned public contracts and `vulpine` for default construction. Independently built package workers import `extension`. Existing CLI, TUI, remote integrations and benchmark code remain in this repository.

This guide describes the implementation in this branch; it does not imply that an earlier installed Vulpine release already exposes these APIs or commands. Go consumers should pin a released module version or commit containing the feature. During local development, use a separate module with a `replace github.com/Zts0hg/vulpine => /absolute/path/to/checkout` directive. No `internal/` imports are required.

## Construct and reuse a session

```go
host, err := vulpine.New(ctx, agent.Config{
    WorkDir: workspace,
    UserHome: userHome,
    DefaultModel: "primary",
    Models: []agent.ModelDefinition{{
        ID: "primary", Provider: agent.ProviderOpenAI,
        Model: remoteModel, BaseURL: endpoint,
        Auth: agent.AuthAPIKey, APIKey: apiKey,
    }},
    AllowedTools: []string{},
})
if err != nil { return err }

session, err := host.CreateSession(ctx, agent.SessionOptions{})
if err != nil { return err }
result, runErr := session.Run(ctx, agent.RunRequest{
    Prompt: "Explain the supplied task",
}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
    // Consume an owned observation promptly; keep slow publication outside this callback.
}))
```

Import paths are `github.com/Zts0hg/vulpine/agent` and `github.com/Zts0hg/vulpine/vulpine`. The snippet omits application-specific reporting and cleanup; the [complete constructor example](../vulpine/example_test.go) handles idle session and host cleanup. Inspect `result` even when `runErr` is non-nil: known IDs, canonical status/finish reason, committed or partial text, usage, artifacts and warnings remain available. Persist `session.Info().ID` to call `host.OpenSession` later. Ordinary run completion keeps the session usable for another run.

The default Embedded profile uses 20 turns and a five-minute task timeout. Positive overrides are supported, with a maximum of 200 turns. Model IDs select explicitly configured provider definitions; switching a model also changes its actual provider, context budget and compactor. Supported protocols are `openai` and `claude`. `AuthNone` explicitly enables an unauthenticated compatible endpoint. Constructor configuration does not infer model credentials from package metadata or environment variables; the application supplies them.

`Config.ProjectRoot` optionally sets the package scope explicitly. Otherwise Vulpine discovers the nearest Git repository/worktree root from `WorkDir`, falling back to `WorkDir` outside Git. This does not change the session's working directory.

`AllowedTools: nil` inherits the applicable ceiling. `AllowedTools: []string{}` permits no tools, including registered callbacks and package tools. Session/run/entry/stage selections can narrow the parent capability set. Worker stages cannot change the frozen invocation model or enlarge its tool/turn/time bounds. Credentials and process-local callbacks are omitted from configuration JSON; re-supply them after decoding.

## Invoke an installed scenario

```go
result, err := session.InvokeScenario(ctx, agent.ScenarioRequest{
    EntryID: "demo:explain",
    Arguments: json.RawMessage(`["", "two words", "literal\"quote"]`),
}, observer)
```

Use `host.Catalog()` for this host's startup entries, package availability and rejection reasons. Skill entries accept JSON string arrays; worker entries accept objects checked against their declared schemas. An empty argument is different from an omitted argument. No whitespace splitting or legacy slash-command parsing occurs in this API.

TUI explicit menu actions and this API use the same dispatcher. In TUI, open the `/` completion menu, choose `Scenario: package:entry`, edit the JSON arguments and press Enter. The optional `/scenario package:entry JSON` launcher exists only when no existing command or alias owns `scenario`. No package-specific slash aliases are generated. A skill's existing user-invocable frontmatter may independently expose an auxiliary legacy skill command.

`ScenarioResult.Runs` contains every executed canonical stage, including failed/cancelled stages and actual fork child results. `Output` is supplemental worker JSON; it cannot override a failed core result. Hooks run through the existing skill pipeline and expose nonterminal warnings. A recoverable tool-level error remains observable without relabeling a successful canonical run as failed.

## Admission, cancellation and recovery

One session admits one outer `Run` or `InvokeScenario` at a time. Concurrent calls and calls made from that session's observer/tool callback return `session_busy` promptly. The scenario's serial stages retain core admission without reacquiring the outer application operation. Use distinct sessions for independent concurrent work.

Call `session.Cancel()` or cancel the operation context to stop preparation/current work. `Cancel` is nonblocking and can be called from an observer. Observers receive ordered facts with the known invocation, session, run and tool-call IDs; they cannot rewrite execution or terminal state.

`Close` first stops new admissions and signals cancellation. If an operation is still active, it returns retryable `session_busy` while retaining resources. The owner must receive that operation's outcome, then retry `Close`. Do not spin or retry the workflow itself. Idle close uses a fresh bounded terminal context, drains resources and retries supported finish persistence. `recovery_required` retains the session and generation leases for a later cleanup retry. Close the sessions before the host; host close also coordinates its owned sessions. Successful repeated close is idempotent.

Use `errors.As(err, &failure)` for `*agent.Failure`, `failure.Code` for categories and `errors.Is` for local context causes. Important codes include `invalid_configuration`, `invalid_arguments`, `unknown_entry`, `entry_unavailable`, `package_rejected`, `session_busy`, `session_closed`, `recovery_required`, `cancelled`, `permission_denied` and `execution_failed`. A retryable lifecycle failure never authorizes replaying model/tool side effects automatically.

## Tools and permission responses

Host applications may supply `Config.Tools` callbacks and a `PermissionResponder`. Tool schemas and argument values are validated before execution. Required approval without a responder is denied or reported unavailable. Ordinary, child and scenario tool calls carry their actual run/call correlation. A tool callback does not receive permission to start another run on its active parent session.

Package tools use the conservative untrusted, non-parallel policy; manifest authors cannot declare themselves read-only or trusted. Explicit host callback classification is host-owned. This API does not expose an arbitrary loop, storage, provider implementation or runtime-profile replacement interface.

## Verification references

[Separate-module acceptance](../vulpine/consumer_test.go) builds an independent worker and Go consumer with public imports only, then exercises reusable sessions, history, actual providers/tools, inline/fork skills, structured arguments, hooks, cancellation and model-matched compaction. [The consumer source](../internal/testsupport/scenariofixture/consumer/main_test.go) is executable test documentation. These are generic fixtures, not a review, testing or inspection business agent.

See [package authoring](scenario-packages.md) for independent repositories and installation, and [the dependency contract](package-dependencies.md) for ownership boundaries.

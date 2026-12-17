# Author and install scenario packages

A scenario package is an independently maintained distribution unit loaded by Vulpine. It may contain skills, executable workflows, custom tools or a combination. The core module stays in the Vulpine repository; scenario repositories do not become source dependencies compiled into the Vulpine executable. A package author can build and version a worker independently, then deliver a compatible artifact to an unchanged Vulpine host.

The implementation adds package management to `vulpine package ...`, interactive invocation to the Vulpine TUI, and programmatic invocation to the public Go host. It does not add a scheduler, daemon or network server. Existing remote/Autodev/benchmark entry points retain their existing contracts; this feature does not define a new extension-loading protocol for every adapter.

## Skills-only package

```text
demo/
  vulpine-package.json
  skills/
    explain/
      SKILL.md
```

```json
{
  "manifestVersion": 1,
  "name": "demo",
  "version": "1.0.0",
  "hostApi": {"minInclusive": "1.0.0", "maxExclusive": "2.0.0"},
  "skills": ["skills"],
  "entries": [
    {"name": "explain", "kind": "skill", "path": "skills/explain/SKILL.md"}
  ]
}
```

`skills/explain/SKILL.md` can contain:

```markdown
---
description: Explain a supplied topic
allowed-tools: []
---
Explain $0 using the context in $1.
```

The public entry is `demo:explain`, with JSON string-array arguments. Auxiliary skills reuse existing frontmatter, parameter expansion, shell preparation, hooks, inline/fork execution and permission assessment. Listing a skill resource does not automatically make it a public scenario entry. Explicit entry declarations and auxiliary skill discoverability are separate.

Auxiliary skills respect user/model-invocation flags and conditional paths. Their startup content is separate from the standalone discovery cache. Project skills take priority over user skills. Within each scope, a standalone `.vulpine` skill takes priority over an auxiliary package skill, which takes priority over a `.claude` skill of the same name. Public entry conflicts with core commands, effective legacy names or aliases, or other new entries reject the entire colliding package. Empty or malformed public skills fail validation before selection. Standalone discovery and refresh retain their existing rules.

## Run a scenario in Vulpine

After installation, restart Vulpine in the project. Type `/scenario` and press Enter or Tab to list the available entries. Use the arrow keys or type the beginning of an entry ID. Select `demo:explain` and press Enter to edit its arguments. Replace `[]` with `["RPC", "a phone call"]` and press Enter to run. Esc cancels selection or editing.

To run the same entry in one step, enter the complete command in Vulpine.

```text
/scenario demo:explain ["RPC", "a phone call"]
```

If another command or alias already owns `/scenario`, open the `/` menu and select `Scenario: demo:explain` directly.

## Executable workflows and tools

Add a prebuilt worker and declarations:

```json
{
  "manifestVersion": 1,
  "name": "demo",
  "version": "1.0.0",
  "hostApi": {"minInclusive": "1.0.0", "maxExclusive": "2.0.0"},
  "worker": {"command": ["./demo-worker"]},
  "entries": [
    {"name": "run", "kind": "worker", "argumentsSchema": {"type": "object"}}
  ]
}
```

An independently built Go worker imports `github.com/Zts0hg/vulpine/extension` and registers the exact package/entry/schema through `extension.Serve`. See the [compilable worker example](../extension/example_test.go) and [tested independent worker](../internal/testsupport/scenariofixture/worker/main.go).

The host launches one worker per enabled executable package, using JSON-RPC 2.0 objects separated by newlines on standard input/output. Standard output is exclusively protocol traffic; diagnostics go to standard error. Workflow handlers receive `extension.Core`: serial `Run` calls execute on the originating session, and `Progress` publishes nonterminal JSON. The core loop, model execution, context/session persistence, permissions, cancellation and recovery remain host-owned.

The helper dispatches nested requests while a workflow awaits `core.Run`. A core stage can call a tool implemented by that same worker without deadlocking the transport. Handlers must observe their context and avoid serializing the entire workflow and nested tool handler behind one application mutex. Tokens belong only to the active invocation; unknown, expired or reentrant stages are rejected. Tool handlers receive `agent.ToolCall`, not the workflow capability, and can serve ordinary or child runs without a workflow token.

Cancelling a workflow's local `Core.Run(ctx, ...)` context sends `core.cancel` with that request's wire ID, stopping the corresponding host stage. The enclosing workflow can remain alive, but a cancelled stage keeps the overall scenario cancelled even if the worker catches its error. Cancellation delivery is bounded; late notifications cannot cancel another request. Canonical partial stage results remain in the host's scenario result.

Scenario instructions and worker-generated prompts, including display text, are recorded as generated input. This provenance also applies to forked and delegated child tasks, including when their saved sessions are opened interactively. Generated content cannot establish user authorization; new direct user messages retain their own authorization provenance.

Vulpine keeps the expanded prompt for execution and session history. Background memory extraction skips exchanges generated by scenarios and expanded slash commands, including tool output and assistant replies that may echo the template. If the run contains no direct user input, Vulpine skips the extraction model call. To make a response format a lasting preference, state it in a regular message.

Custom tools require matching manifest `tools` and `extension.ToolRegistration` entries. Local tool `echo` in package `demo` is exposed to providers as `fxp_demo__echo`. A tool-only package omits workflow entries. Worker registration names and deterministic schema digests must exactly match the executable declarations; skill entries are host-executed and absent from worker registration.

Worker schemas use the supported JSON Schema 2020-12 policy. Workflow input must be an object; skill input must be an array of strings. Remote schema resolution is not performed. Arguments/schema values are bounded to 1 MiB, protocol frames to 4 MiB. Startup and process cleanup each have five-second bounds. Workflows propagate inherited/narrowed model/tool/turn/timeout selections; their supplemental output cannot relabel failed or cancelled stages as success.

Workers have ordinary operating-system process privileges. A subprocess is not a sandbox. Vulpine validates confined package resource paths, contract compatibility and operation permissions, but does not guarantee containment of arbitrary worker code. Package authors deliver executable files or ensure declared interpreter prerequisites are already present. Installation does not execute build/install hooks or install language runtimes.

## Installation and manual updates

These commands require a Vulpine build containing package support:

```sh
vulpine package install --scope project --path /absolute/path/to/demo
vulpine package install --scope user --git /absolute/path/to/demo-git --revision v1.0.0
vulpine package list
vulpine package update demo --scope project
vulpine package update demo --scope user --revision v1.1.0
vulpine package remove demo --scope project
```

Project scope uses the nearest ancestor containing a Git repository/worktree marker; outside Git it uses the working directory. Starting Vulpine from a repository subdirectory therefore selects the repository's packages while keeping that subdirectory as the task working directory. For another project, place `--workdir /absolute/project` immediately after `package`. Mutations always require `--scope project|user`; list displays both scopes. A local source is snapshotted, so editing its original directory does not change an active or selected installation until a successful update. A Git revision is resolved to a fixed commit. Updating Git without `--revision` reuses the saved resolved commit; use an explicit revision to advance it. Source paths/URLs, requested and resolved revisions, release versions and selected generations remain visible.

Selection records live in `.vulpine/packages.json` under the project or user-home root. If the project root is the home directory itself, Vulpine keeps the project store under `.vulpine/project-packages/` to separate it from the user store.

When package management creates a new `.vulpine/` directory, it adds a `.package-created` marker. Vulpine continues to find standalone commands and skills in the nearest existing ancestor within the Git boundary until the new directory gains its own `commands/` or `skills/`. Pre-existing configuration directories keep their discovery priority.

Vulpine checks a local installation receipt under `~/.vulpine/package-receipts/` before activating a project package. The receipt binds the project path to the selected source and generation. A teammate opening a shared checkout must install the package explicitly. After moving a project or upgrading from a development build without receipts, run `vulpine package install --scope project --path /absolute/path/to/demo` again from the project, or use the corresponding trusted Git source and fixed revision. An unverified record cannot authorize an update. Removing one leaves unverified content in place.

Vulpine checks known command conflicts, reads each skill and instruction file within a 1 MiB limit, and probes worker registration without granting core work. The verified snapshot is published before the selection changes. A failed update keeps the previous selection usable. Uninstall preserves developer-owned sources. Startup repeats validation against the current environment and reports rejected selections. If the project store is unreadable, Vulpine keeps ordinary commands available and withholds both scopes to avoid activating a shadowed user package.

Project selection replaces a same-name user package as a whole. An invalid project selection is visibly rejected; Vulpine does not substitute the user package or an old generation. A package cannot mix one generation's skills with another generation's worker. Duplicate install in the same scope fails and directs the caller to update.

Changes apply on the next host startup. A running TUI or embedded host retains its catalog, resources and workers, including borrowed child references. `vulpine package list` reports selected/pending or statically rejected records and shadowed user records; it does not inspect another host's live state. `Host.Catalog()` reports that host's own generation and availability. Uninstall can remove selection while a running host finishes with its old leased generation. The last holder retries cleanup when releasing an unselected generation; startup also retries unselected, unleased managed content left by interrupted cleanup. Scope locks serialize selection and cleanup. Selected content, active leases and original sources are preserved. Malformed selection records prevent automatic deletion until ownership is known. Cleanup distinguishes selection success/removal from pending or failed deletion of managed artifacts; it never reports partial cleanup as complete.

## Version boundaries

| Version | Meaning |
| --- | --- |
| Go module revision | The release/commit a Go application or worker builds against |
| Vulpine executable release | The installed host build, unchanged during package updates |
| `agent.APIVersion` (`1.0.0`) | The public host contract checked against `hostApi` |
| `manifestVersion` (`1`) | The package declaration format |
| `extension.WireVersion` (`1`) | The subprocess protocol handshake version |
| Package `version` | The scenario repository's independently maintained release |
| Generation digest | The identity of the actual managed resource snapshot |

Matching release numbers are not required. Compatibility and exact registrations are validated before enabling the package. Failures retain package/entry/invocation/session/run/call attribution where known.

See [embedding](embedding-core.md) for cancellation, complete results, close/recovery and public imports. The [unchanged-binary delivery test](../cmd/vulpine/package_delivery_test.go) covers both scopes and source kinds, old/new host activation, removed active generations and original-source preservation.

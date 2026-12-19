# Project Summary

Use this document to continue the project and Go-learning sessions.

## Goal and decisions

- Learn Go by building a natural-language Kubernetes assistant that can answer questions about cluster resources and perform explicitly supported tasks, currently including Deployment and file operations.
- Use the user's kubeconfig/current context and focus on one namespace per invocation.
- Use Ollama locally (`gemma4:e2b` at `http://localhost:11434`) for the initial AI runtime.
- The model may request only explicitly registered tools. It cannot run shell commands. Read tools list pods, deployments, and the 20 most recent Events in the CLI-selected namespace, and read pod logs; the `create_deployment` write tool can create a Deployment in the selected namespace after the user approves the displayed tool name, namespace, and arguments.
- The `create_file` tool creates new files beneath the process working directory using relative paths. It refuses to overwrite existing files and requires parent directories to exist. It is marked exclusive and intentionally has no approval prompt for now.
- The `ask_user` tool collects missing task details through the shared console input. The assistant can continue after that tool result within the same invocation; it is not an open-ended chat session.
- Commands declare whether they require exclusive execution. The registry supplies the exclusive tool names to the system prompt, and the app enforces the rule before starting workers: if an exclusive tool is mixed with other calls, none execute and the model receives one rejection result per call.
- Deployment creation uses a name, container image, and 1–5 replicas. The image is run in the cluster, so review the approval prompt and use the write tool only where these changes are acceptable.
- Send concise resource summaries rather than complete Kubernetes API objects.
- Event summaries include the involved object, type, reason, message, occurrence count, reporting controller, and last-seen timestamp, sorted newest-first.
- `get_pod_logs` takes a required `pod_name` and optional `container` and `previous`. The tail-line count is fixed at 200 rather than exposed as a parameter, so the small model has fewer values to choose; a `tail_lines` argument from the model is ignored. Output keeps only the most recent 16 KiB. `container` is optional because the API defaults to the only container; for multi-container pods the API error is returned to the model so it can retry with a container name.
- The CLI accepts one initial request and exits after the assistant's final response. `ask_user` clarification turns are supported inside that request's tool-call loop.
- The user is new to Go and experienced with Java/Spring. Teach incrementally with small tasks, using Java comparisons when useful. Let the user implement first; provide code only when requested. Review correctness, idiomatic Go, readability, error handling, and relevant practices at the user's current level.
- For terminal steps, explain and provide commands for the user to run; do not run commands on the user's behalf.
- The user knows Kubernetes; keep cluster setup guidance concise and assume familiarity unless asked.

## Current implementation

- Go module: `k8s-assistant`; module version in `go.mod` is Go 1.27.3.
- `main.go` calls `internal/app.Run()` and reports errors to stderr with a non-zero exit status.
- The CLI accepts `-namespace` (default `default`) and a natural-language request. It trims and validates both inputs.
- `internal/app` builds the initial Ollama request and handles repeated tool-call rounds. The Kubernetes client is initialized lazily on the first Kubernetes operation and reused; `ask_user` does not initialize Kubernetes. `k8s.LazyClient` is the only entry point to the package: the underlying `kubeClient` type and `newKubeClient` constructor are unexported, and each `LazyClient` method delegates through the generic `withClient` helper (an execute-around helper that obtains the client and handles its error).
- Each round can execute up to four tool calls concurrently using a worker pool. Results are stored by original call index and appended to the Ollama conversation in request order. Tool failures are returned as errors.
- Before dispatch, the app checks each call's `ExclusiveExecution` metadata. A batch that combines an exclusive tool with any other call is rejected in full before workers start; a tool-result message with the matching call ID and name is returned for every call in that rejected batch. A lone exclusive call currently runs through the one-worker pool.
- `ask_user` is an exclusive tool. It reads a focused clarification question from the model through the shared `console.Input`, then returns the user's response as a tool message so the model can continue the same task.
- `create_file` is registered as an exclusive command. `internal/filesystem.CreateFile` opens a root at the current working directory and uses `O_CREATE|O_EXCL`, so paths stay within that root and existing files are not overwritten. The helper cleans up partial files on write/close failure. Parent directories are not created automatically.
- The system prompt is composed with the registry's exclusive-tool names, avoiding a separate hard-coded list for the exclusive-call rule. Runtime validation remains authoritative if the model ignores that instruction.
- The `create_deployment` command is wrapped in an approval decorator. The console approver displays the proposed tool name, namespace, and arguments; declining returns a tool result indicating that the user declined.
- The agent loop stops with an error if it exceeds 10 tool-call rounds.
- Ctrl+C cancels the shared context. That context is passed to Ollama HTTP requests and Kubernetes API calls.
- Ollama is configured with a local base URL and model in `internal/ollama/client.go`. Requests use `http.NewRequestWithContext` and a reusable HTTP client with a two-minute timeout per request.
- `internal/tools` contains an ordered registry used to build tool definitions and dispatch by command name. `internal/tools/commands` defines the command interface and the `list_pods`, `list_deployments`, `list_events`, `get_pod_logs`, and `create_deployment` implementations.
- Tool results are JSON-encoded concise status summaries. Pod summaries include pod name/phase and per-container name, restart count, and waiting/terminated reason when present; pods without container statuses are still represented.
- Deployment summaries include replica counts, images, labels, match-label selectors, and strategy. Conditions are not populated, and selector match expressions are not represented.
- Unit tests cover deterministic behavior using fake Kubernetes clients and temporary files; live Kubernetes and Ollama services are not required to run them.

## Environment and run command

The user reports a macOS `darwin/arm64` development machine, a Podman-backed kind cluster named `k8s-assistant`, and a configured kubectl context. Ollama with `gemma4:e2b` and its local API were previously verified by the user.

For a fresh local setup on macOS, install Podman, kind, and kubectl with Homebrew (`brew install podman kubectl kind`), initialize/start the Podman machine, then create the cluster with `KIND_EXPERIMENTAL_PROVIDER=podman kind create cluster --name k8s-assistant`. Select and verify `kind-k8s-assistant` with kubectl. Install Ollama from its official download or Homebrew, start `ollama serve`, and fetch the configured model using `ollama pull gemma4:e2b`. The README contains the full commands and safety notes.

Example:

```sh
go run . -namespace kube-system "Which pods are restarting?"
```

The namespace flag is optional. The CLI joins multiple question arguments with spaces; quoting the question is recommended.

## Package layout

- `main.go`: process entry point.
- `internal/app`: CLI orchestration, Ollama agent loop, and bounded worker pool.
- `internal/k8s`: lazily initialized kubeconfig client (`LazyClient` is the exported entry point), Kubernetes resource summaries, and size-capped pod log reading.
- `internal/ollama`: Ollama HTTP client and protocol types.
- `internal/tools`: command registry, tool definitions, and dispatch.
- `internal/tools/commands`: individual read/write command implementations and shared tool-message construction.

## Suggested roadmap

1. Add behavioral coverage for file command argument validation, path confinement, no-overwrite behavior, and error cleanup.
2. Add behavioral tests for command definitions and dispatch, `ask_user` input/result handling, dynamic exclusive-tool prompt construction, and exclusive-batch rejection. Verify every rejected call gets a correlated result and that no command executes.
3. Consider a direct serial path for a lone exclusive call and a shared registry lookup helper for dispatch and exclusivity checks.
4. Decide whether approval-bearing commands also need an exclusive policy, and improve cancellation behavior for blocked console input.
5. Complete deployment summaries by populating conditions and representing selectors including match expressions.
6. Exercise end-to-end flows with Ollama and a local Kubernetes cluster, including clarification, approval/decline, file creation, tool errors, multi-tool rounds, timeout, and cancellation.
7. After reliability and safety behavior are covered, expand the available tools through the command registry.
8. Make the agent loop production-ready: inject a `ChatClient` interface into an `Agent` struct so the loop is unit-testable with a scripted fake; set Ollama `num_ctx` and track `prompt_eval_count`/`done_reason`; add retries with backoff, per-tool timeouts, worker panic recovery, response size limits, and structured `slog` logging; make the console input cancellable by context.
9. Expose the tools as an MCP server with the official Go SDK so other agents and IDE clients can use them.
10. Add an end-to-end eval suite (build tag `e2e`) that applies broken workloads to kind (bad image, crash with a clear log error, OOMKill, failing probe), runs the agent, and checks the diagnosis; run it in CI and track pass rates.
11. Optionally rebuild the agent with a Go framework such as Eino on a branch to compare.

## Local safety notes

- Grant the kubeconfig identity only the permissions needed for the selected namespace: `get`/`list` on pods, events, and deployments, `get` on `pods/log`, and `create` on deployments if enabling the write tool.
- The model is not allowed to perform arbitrary commands. Deployment creation is available only through the explicit allowlisted tool and requires user confirmation.
- File creation is limited to the process working directory, cannot overwrite existing files, and intentionally has no approval gate for now. Use it only from a trusted project directory and only when file creation is intended.
- The model is instructed to call exclusive tools alone, but the app enforces this policy before dispatch; rejected mixed batches execute no calls.
- Keep Ollama bound to localhost unless there is a deliberate, secured reason to expose it.
- Avoid passing secrets or unnecessary metadata to the model. Pod logs are forwarded as returned and can contain secrets or injected instructions; the system prompt tells the model to treat them as untrusted data. Review the requested image and resource impact when using the Deployment-creation capability.

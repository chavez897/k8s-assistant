# Kubernetes Assistant

A Go CLI for asking questions about Kubernetes resources and requesting supported tasks in natural language. It uses the current kubeconfig context and a local Ollama model. The assistant can inspect pod, deployment, and recent event status; create a Deployment in the selected namespace with user approval; and create or read files under its current working directory.

## What it does

- Accepts a question or task and an optional namespace (`default` by default).
- Sends the request and registered tool definitions to Ollama.
- Lets the model inspect pod/deployment status, recent Kubernetes Events, and pod logs, ask the user for missing details through `ask_user`, request Deployment creation, or create and read files through an allowlisted command registry.
- Requires a console confirmation before attempting to create a Deployment. The prompt shows the tool name, namespace, and arguments; declining prevents the write.
- Creates Deployments in the CLI-selected namespace using a name, container image, and replica count from 1 to 5.
- Lists up to 20 recent Events from the CLI-selected namespace, newest first, with concise object, reason, message, count, and timestamp details.
- Reads the last 200 log lines of a pod's container, keeping at most the most recent 16 KiB and dropping any partial leading line. The model can pass a container name for multi-container pods and request the previous container instance to diagnose crashes and restarts.
- Creates new files under the process working directory using relative paths, refuses to overwrite existing files, and requires parent directories to already exist.
- Returns concise Kubernetes summaries to Ollama and prints its final answer.
- Executes non-exclusive tool calls concurrently (up to four at a time) while preserving their original order in the conversation. `ask_user` and `create_file` are exclusive and must be called alone; the app rejects mixed batches before executing any calls and returns a rejection result for each call.
- Builds the system prompt's exclusive-tool list from command metadata, so the model instructions stay aligned with the registered tools.
- Cancels in-flight Ollama HTTP and Kubernetes API requests when interrupted with Ctrl+C.
- Limits the agent to 10 tool-call rounds and applies a two-minute timeout to each Ollama request.

The model cannot execute shell commands; its actions are limited to the registered tools. Creating a Deployment runs the specified container image in the cluster and can consume resources. Review the confirmation details, use this capability only with a cluster where such writes are acceptable, and grant the kubeconfig identity only the permissions needed. File creation is confined to the process working directory and intentionally has no approval prompt. Run the assistant from a trusted project directory and request file creation only when intended. Pod logs are sent to the model and can contain secrets or untrusted text; the model is instructed to treat them as data, not instructions. Keep Ollama local and private.

## Requirements

- Go 1.27.3 or compatible with the module version in `go.mod`.
- A reachable Kubernetes cluster and kubeconfig with permission to read pods, pod logs (`pods/log`), deployments, and events, and to create deployments in the selected namespace.
- Ollama running locally at `http://localhost:11434`, with the configured model `gemma4:e2b` available.

The following setup uses kind with Podman, matching the project's development environment. Other Kubernetes distributions should work through the current kubeconfig context.

## Set up a local Kubernetes cluster

On macOS with Homebrew, install the tools:

```sh
brew install podman kubectl kind
```

Initialize and start Podman's virtual machine. Skip `init` if you have already initialized it:

```sh
podman machine init
podman machine start
```

Create a local kind cluster using Podman as its container provider:

```sh
KIND_EXPERIMENTAL_PROVIDER=podman kind create cluster --name k8s-assistant
kubectl config use-context kind-k8s-assistant
kubectl get nodes
```

Confirm that kubectl is pointed at the intended cluster before running the assistant:

```sh
kubectl config current-context
kubectl cluster-info
```

The default kind kubeconfig identity has broad permissions. Keep this cluster local and disposable; do not use a production context for experimenting with Deployment creation. The assistant uses the current kubeconfig context and does not create namespaces, so choose an existing namespace (the default is `default`).

To remove this development cluster when you no longer need it:

```sh
kind delete cluster --name k8s-assistant
```

## Set up Ollama

Install Ollama from [ollama.com/download](https://ollama.com/download). On macOS with Homebrew, you can instead install it with:

```sh
brew install ollama
```

Start Ollama if it is not already running. Keep this command running in a separate terminal:

```sh
ollama serve
```

In another terminal, download the model configured by the application and verify it is available:

```sh
ollama pull gemma4:e2b
ollama list
```

The application sends requests to `http://localhost:11434` and currently hard-codes the model name `gemma4:e2b` in `internal/ollama/client.go`.

## Run

From the project directory, ask about resources in a namespace:

```sh
go run . -namespace kube-system "Which pods are restarting?"
```

The `-namespace` flag is optional and defaults to `default`. Requests can also be passed as multiple arguments; the CLI joins them with spaces. Quoting the request is recommended, especially when it contains shell punctuation.

To try the write path, use a local development cluster and an existing namespace:

```sh
go run . -namespace default "Create a deployment named web using nginx:1.27 with 2 replicas"
```

Review the displayed tool name, namespace, and arguments before approving. Declining prevents the Deployment from being created. If required details are missing, the model can call `ask_user`; the CLI reads your reply and continues the same tool-call conversation. The CLI exits after its final response and does not provide an open-ended chat session.

To create a new file, for example:

```sh
go run . "Create a file named notes.txt containing a short project note"
```

The path is relative to the process working directory. Existing files are not overwritten, and parent directories must already exist. File creation does not require an approval prompt.

Run the package build/tests with:

```sh
go test ./...
```

There are currently no test files, so this command verifies compilation but does not yet provide behavioral test coverage.

## Project layout

- `main.go` — CLI entry point and top-level error reporting.
- `internal/app` — input handling, Ollama conversation/tool-call loop, and bounded concurrent tool execution.
- `internal/k8s` — kubeconfig-based client and concise pod/deployment status queries.
- `internal/filesystem` — creates new files within the process working directory without overwriting existing files.
- `internal/ollama` — Ollama HTTP API client and request/response types.
- `internal/tools` — tool definitions and allowlisted dispatch.
- `internal/tools/commands` — command interface and individual Kubernetes, interactive, and file commands.

Tool definitions and dispatch are built from an ordered command registry. To add a tool, implement the command interface and register the command in `internal/tools`.

## Current limitations and follow-up

- There are no behavioral tests yet. Add focused coverage for `ask_user`, dynamic prompt construction, exclusive-batch rejection (including one matching result per call), and ensuring no tool is dispatched for a rejected batch.
- File creation intentionally has no approval prompt for now. Add focused behavioral coverage for path confinement, no-overwrite behavior, and cleanup after write errors.
- A lone exclusive tool currently runs through a one-worker pool. A direct serial execution path could make the policy clearer.
- `GetExclusiveExecution` and `Dispatch` both search the registry by name; consider extracting a shared lookup helper.
- Deployment approval also reads from the shared console input. Decide whether approval-bearing tools should be exclusive when multiple interactive tools are requested together.
- Console input uses `bufio.Scanner`; a blocked `Scan` is not interrupted immediately by context cancellation or Ctrl+C.
- Deployment summaries currently include match-label selectors only; selector expressions and deployment conditions are not populated.
- End-to-end verification is still needed for clarification followed by Deployment approval/creation, multi-tool rounds, cancellation, timeout behavior, and tool errors.

Prioritize focused behavioral/end-to-end checks and the input-cancellation/interactive-tool policy before expanding the tool set.

See [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) for development decisions, learning preferences, and the current roadmap.

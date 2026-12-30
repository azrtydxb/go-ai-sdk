# go-ai-sdk

[![CI](https://github.com/azrtydxb/go-ai-sdk/actions/workflows/ci.yml/badge.svg)](https://github.com/azrtydxb/go-ai-sdk/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/azrtydxb/go-ai-sdk.svg)](https://pkg.go.dev/github.com/azrtydxb/go-ai-sdk)

An idiomatic Go port of the [Vercel AI SDK](https://sdk.vercel.ai): a single,
provider-agnostic API for generating text, streaming text, generating
structured objects, calling tools, computing embeddings, and generating
images/speech/transcriptions across **42 providers** — OpenAI, OpenAI Codex,
Anthropic, Google (Gemini), Mistral, Cohere, Azure OpenAI, Vertex AI, Amazon Bedrock,
Groq, xAI, DeepSeek, ElevenLabs, Replicate, and the rest of the
[full roster](docs/providers/README.md) — with the same concepts and naming
as the TypeScript original, expressed in native Go (`context.Context`,
`iter.Seq`, generics, typed errors) rather than mirrored line-for-line.
Zero dependencies in the root module.

## Quick start

```sh
go get github.com/azrtydxb/go-ai-sdk
```

Requires Go 1.26+. The OpenTelemetry bridge is a separate module (kept out
of the root so the core SDK stays dependency-free) — `go get` it only if
you want it:

```sh
go get github.com/azrtydxb/go-ai-sdk/contrib/otel
```

```go
package main

import (
	"context"
	"fmt"

	"github.com/azrtydxb/go-ai-sdk/ai"
	"github.com/azrtydxb/go-ai-sdk/providers/anthropic"
)

func main() {
	model := anthropic.New().Model("claude-sonnet-5") // reads ANTHROPIC_API_KEY

	result, err := ai.GenerateText(context.Background(), ai.GenerateTextOpts{
		Model:  model,
		Prompt: "Why is the sky blue? Answer in one sentence.",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Text)
}
```

Streaming looks the same shape, with the result's parts consumed as a Go
iterator instead of a collected string:

```go
import "github.com/azrtydxb/go-ai-sdk/provider"

stream, err := ai.StreamText(context.Background(), ai.GenerateTextOpts{
	Model:  model,
	Prompt: "Count from one to five.",
})
if err != nil {
	panic(err)
}
defer stream.Close()

for part := range stream.Parts() {
	if delta, ok := part.(provider.TextDelta); ok {
		fmt.Print(delta.Text)
	}
}
if err := stream.Err(); err != nil {
	panic(err)
}
```

That's the whole surface for the two most common calls — everything else
(tool calling, structured output, embeddings, media, streaming internals,
middleware, MCP, telemetry, provider-specific options) is one guide away
in [`docs/`](docs/), starting at [Getting started](docs/getting-started.md).
Complete, runnable, env-guarded examples covering text, streaming, tools,
structured output, embeddings, images, speech, transcription, and MCP —
including the multi-step tool-calling loop and `ai.GenerateObject[T]` — live
in [`examples/`](examples/), each compiled by CI.

## Status

**v0.11.0.** The public API has reached **full parity with the AI SDK 6 core**
(see the migration guide's
[AI SDK 6 delta](docs/migrating-from-vercel-ai-sdk.md#ai-sdk-6-delta) for
the feature-by-feature record, and the
[v6 parity final audit](docs/superpowers/specs/2026-08-03-v6-parity-final-audit.md)
for the closing have-list). It's implemented and tested end-to-end (unit
tests plus a shared provider-conformance suite), but it is young: expect
rough edges, and expect the API to move before a 1.0. Coming from the
TypeScript SDK? Start with
[Migrating from the Vercel AI SDK](docs/migrating-from-vercel-ai-sdk.md).
Release-by-release history is in [`CHANGELOG.md`](CHANGELOG.md), including
the one sanctioned pre-1.0 breaking change (v0.2.0: `ai.Telemetry.OnSpanStart`
gained a leading `ctx context.Context` parameter and `ai.SpanInfo` gained
`CorrelationID`).

## Features

- **Text generation** — `ai.GenerateText`/`ai.StreamText`, with an
  automatic multi-step tool-calling loop (`StopWhen`, `PrepareStep`,
  `OnStepFinish`) and conversation continuation. Lifecycle callbacks
  (`OnModelCallStart`/`OnModelCallEnd`, `OnToolExecutionStart`/
  `OnToolExecutionEnd`) bracket each underlying model request and tool
  execution. See [Generating text](docs/core/generating-text.md).
- **Tool calling** — typed tools via `ai.NewTool[Args]` with a
  reflection-derived JSON Schema, `ActiveTools`, `RepairToolCall`, and a
  typed error taxonomy, plus `ai.WithToolStrict()`/`ai.WithToolInputExamples`
  (provider-enforced strict schemas and example payloads, folded into
  tool descriptions for providers without native support via
  `ai.AddToolInputExamplesMiddleware`) and per-tool input-streaming
  lifecycle hooks (`ai.WithToolInputCallbacks`). See
  [Tools](docs/core/tools.md).
- **Structured timeouts** — `GenerateTextOpts.Timeout{Total, Step, Chunk}`
  bounds a whole run, each step, and stream-chunk staleness independently,
  surfacing an SDK-imposed bound as a typed `*ai.TimeoutError`, distinct
  from the caller's own `context.Context` being canceled (still `OnAbort`/
  the plain ctx error, exactly as before). See
  [Generating text § Timeout](docs/core/generating-text.md#timeout-total-step-and-chunk).
- **Tool-execution approvals** — `ai.RequireApproval`/`ai.ApprovalRequirer`
  gate a tool call on an inline decision (`ApproveToolCall`) or a
  suspend-then-resume flow (`PendingApprovals`/`Approvals`), with denials
  surfaced as a typed `*ai.ToolApprovalDeniedError` tool result. See
  [Tools § Approvals for tool execution](docs/core/tools.md#approvals-for-tool-execution).
- **RuntimeContext** — an arbitrary application-value bag
  (`GenerateTextOpts.RuntimeContext`, `ai.RuntimeContextFrom(ctx)`) threaded
  into every tool call, approval check, and inline approval decision for a
  run. See [Tools § RuntimeContext](docs/core/tools.md#runtimecontext).
- **Agents** — `agent.Agent` bundles a model, instructions, tools, and loop
  options for repeated runs (`Generate`/`Stream`), and `agent.AsTool`
  exposes one agent as a tool for another to delegate to. See
  [Agents](docs/core/agents.md).
- **Code Mode** — `codemode.Tool` wraps a set of tools into a single
  `run_code` tool the model writes short programs against, executed by a
  caller-supplied `Sandbox` (the SDK ships no runtime). See
  [Code Mode](docs/core/code-mode.md).
- **Structured output** — `ai.GenerateObject[T]`/`ai.StreamObject[T]`,
  native-JSON where a provider supports it and forced-tool-call mode
  otherwise. See [Structured output](docs/core/structured-output.md).
- **Output modes on `GenerateText`** — `GenerateTextOpts.Output`
  (`OutputObject[T]`, `OutputArray[T]`, `OutputChoice`, `OutputJSON`) decodes
  a `GenerateText` call's final text into a typed value, extracted via
  `ai.OutputAs[T]`, without a separate `GenerateObject` call
  (`GenerateText`-only for now; `StreamText` returns a typed error if
  `Output` is set). See
  [Generating text § Output modes](docs/core/generating-text.md#output-modes).
- **Streaming** — a `StreamPart` sequence (`iter.Seq`) covering text, tool
  calls, reasoning, and sources uniformly, plus `embedding.SmoothStream`
  (package `ai/embedding`) for
  steady-cadence UI rendering. See [Streaming](docs/core/streaming.md).
- **Reasoning/thinking** — surfaced uniformly as `ReasoningPart`/
  `ReasoningDelta`/`ReasoningEnd` across every provider that supports it,
  and requestable uniformly too: `GenerateTextOpts.Reasoning` maps a single
  `Effort`/`BudgetTokens` option onto each provider's native reasoning knob
  (`reasoning_effort`, `thinking`, `thinkingConfig`, or
  `additionalModelRequestFields.thinking`). See
  [Reasoning](docs/core/reasoning.md).
- **Embeddings** — `ai.Embed`/`ai.EmbedMany` with automatic batching and
  `embedding.CosineSimilarity` (package `ai/embedding`). See [Embeddings](docs/core/embeddings.md).
- **Reranking** — `ai.Rerank` ranks documents by relevance to a query via
  `provider.RerankingModel` (Cohere, Voyage, Mixedbread, and self-hosted
  vLLM/TEI endpoints via the OpenAI-compatible provider). See
  [Embeddings § Reranking](docs/core/embeddings.md#reranking).
- **Structured output control and logprobs** — `ResponseFormat`
  (`json_object` / `json_schema` with `strict`) on `GenerateTextOpts` and
  `provider.Call`, vLLM guided decoding via
  `openaicompatible.Provider.GuidedOptions`, and per-token `Logprobs` /
  `TopLogprobs` on responses and streams. Providers with no equivalent
  return `*provider.UnsupportedFeatureError`. See
  [Structured output](docs/core/structured-output.md#requesting-a-response-format-directly)
  and [Logprobs](docs/core/logprobs.md).
- **Classification** — `ai.Classify` scores text with a
  `provider.ClassificationModel` (self-hosted vLLM `/classify` and
  Hugging Face TEI `/predict` via the OpenAI-compatible provider), for
  classifiers such as Prompt Guard. See
  [Classification](docs/core/classification.md).
- **Media** — image generation, video generation, speech synthesis,
  transcription (including live streaming transcription), and audio
  translation, all behind the same provider-agnostic pattern where one
  exists. See [Media](docs/core/media.md).
- **Video generation** — `ai.GenerateVideo`/`provider.VideoModel`, Luma
  (Dream Machine, async poll), fal, and Replicate (both synchronous). See
  [Media § GenerateVideo](docs/core/media.md#generatevideo).
- **Streaming transcription** — `ai.StreamTranscribe`/
  `provider.StreamingTranscriptionModel`, a live bidirectional session over
  a stdlib-only WebSocket client (`internal/websocket`); Deepgram and
  OpenAI (Realtime API, transcription mode) implement it. See
  [Media § StreamTranscribe](docs/core/media.md#streamtranscribe).
- **Audio translation** — `ai.Translate`/`provider.TranslationModel`
  (English-only output, regardless of source language), OpenAI only. See
  [Media § Translate](docs/core/media.md#translate).
- **Realtime voice session** — `(*openai.Provider).RealtimeSession`, a
  live bidirectional voice/text conversation over OpenAI's Realtime API;
  OpenAI-only, no generic provider interface. See
  [Media § Realtime voice session](docs/core/media.md#realtime-voice-session-openai-only).
- **Files and skills** — `ai.UploadFile`/`ai.DeleteFile`/
  `provider.FileStore` (OpenAI, Anthropic), referenced from a prompt via
  `provider.FilePart.FileID`; Anthropic's Skills API
  (`(*anthropic.Provider).UploadSkill`) is a distinct, Anthropic-only
  capability. See [Media § Files and skills](docs/core/media.md#files-and-skills).
- **Model listing and key checks** — `ai.ListModels`/`provider.ModelLister`
  (models with modalities and, for speech models, voices; filterable by
  output modality) and `ai.CheckKey`/`provider.KeyChecker` (OpenRouter's
  key info, or validation by an authenticated request) for
  `openaicompatible`, `openai` and `gateway`. The `cheaperinference` and
  `freeai` presets support model listing only. See
  [Model listing and key checks](docs/core/models-and-keys.md).
- **Middleware and registry** — compose behavior onto any
  `provider.LanguageModel` (`ExtractReasoningMiddleware`,
  `SimulateStreamingMiddleware`, `DefaultSettingsMiddleware`,
  `TelemetryMiddleware`) and resolve `"provider:model"` strings via
  `ai.Registry`. See [Middleware and registry](docs/core/middleware-and-registry.md).
- **Provider options** — a raw-wire-key escape hatch
  (`ProviderOptions`/`ProviderMetadata`) for provider-specific request
  parameters that don't have a dedicated field. See
  [Provider options](docs/core/provider-options.md).
- **Errors and retries** — every model call goes through a shared retry
  wrapper with typed, `errors.As`-able failure modes. See
  [Errors and retries](docs/core/errors-and-retries.md).
- **Telemetry** — a minimal, dependency-free span-reporting seam
  (`ai.Telemetry`/`ai.TelemetryMiddleware`) in the root module, plus a
  ready-to-use **OpenTelemetry bridge** — `contrib/otel`, a separate Go
  module (so the root stays zero-dependency) emitting real GenAI-semconv
  spans (`gen_ai.operation.name`, `gen_ai.system`, `gen_ai.request.model`,
  `gen_ai.usage.*`, `gen_ai.response.finish_reasons`). See
  [Telemetry](docs/core/telemetry.md) and
  [`contrib/otel/README.md`](contrib/otel/README.md).
- **MCP (Model Context Protocol)** — an MCP client (stdio and Streamable
  HTTP transports) that adapts a server's tools straight into `ai.Tool`,
  plus resources, resource templates, prompts, argument completions, and
  server-initiated elicitation (stdio only — Streamable HTTP has no
  server→client channel to receive it on), and token-provider auth with
  transient retry on the HTTP transport. See [MCP](docs/mcp.md).

## Self-hosted OpenAI-compatible endpoints

`providers/openaicompatible` targets vLLM, Ollama, TEI, speaches and any other
server that speaks the OpenAI API. There is no default base URL and the API key
is optional (no `Authorization` header is sent without one).

```go
p := openaicompatible.New("http://vllm.internal:8000/v1",
	openaicompatible.WithHeader("X-Tenant", "acme"))

chat := p.Chat("Qwen/Qwen3-32B")        // streaming, usage in the final part
embed := p.Embedding("BAAI/bge-m3")

// Rerank: vLLM /v1/rerank (default) or Hugging Face TEI /rerank.
vllm := p.Rerank("BAAI/bge-reranker-v2-m3")
tei := openaicompatible.New("http://tei:8080").
	Rerank("bge-reranker", openaicompatible.WithRerankShape(openaicompatible.RerankTEI))
res, _ := ai.Rerank(ctx, ai.RerankOpts{Model: tei, Query: q, Documents: docs, TopN: 5})

// Classify: vLLM /classify (default) or Hugging Face TEI /predict.
guard := openaicompatible.New("http://vllm.internal:8000").
	Classify("meta-llama/Llama-Prompt-Guard-2-86M",
		openaicompatible.WithClassifyLabels([]string{"BENIGN", "MALICIOUS"}))
cls, _ := ai.Classify(ctx, ai.ClassifyOpts{Model: guard, Inputs: []string{userText}})

// Speech and transcription, e.g. MediaTek Breeze models served behind
// /v1/audio/speech and /v1/audio/transcriptions.
tr, _ := ai.Transcribe(ctx, ai.TranscribeOpts{
	Model:     p.Transcription("MediaTek-Research/Breeze-ASR-25"),
	Audio:     wav, MediaType: "audio/wav", Language: "zh",
})
sp, _ := ai.GenerateSpeech(ctx, ai.GenerateSpeechOpts{
	Model: p.Speech("MediaTek-Research/BreezyVoice"), Text: "你好", Voice: "my-voice",
})
```

See [OpenAI-compatible](docs/providers/openaicompatible.md) and
`examples/self-hosted-voice`.

## Documentation

- [Getting started](docs/getting-started.md) — install, first call, env
  vars, streaming quickstart
- **Core guides**: [Generating text](docs/core/generating-text.md) ·
  [Tools](docs/core/tools.md) ·
  [Structured output](docs/core/structured-output.md) ·
  [Agents](docs/core/agents.md) · [Code Mode](docs/core/code-mode.md) ·
  [Embeddings](docs/core/embeddings.md) · [Media](docs/core/media.md) ·
  [Model listing and key checks](docs/core/models-and-keys.md) ·
  [Streaming](docs/core/streaming.md) · [Reasoning](docs/core/reasoning.md) ·
  [Middleware and registry](docs/core/middleware-and-registry.md) ·
  [Provider options](docs/core/provider-options.md) ·
  [Errors and retries](docs/core/errors-and-retries.md) ·
  [Telemetry](docs/core/telemetry.md) · [MCP](docs/mcp.md)
- **Providers**: [overview and capability matrix](docs/providers/README.md),
  plus one page per vendor under [`docs/providers/`](docs/providers/)
- **Reference**: [Troubleshooting](docs/troubleshooting.md) ·
  [Migrating from the Vercel AI SDK](docs/migrating-from-vercel-ai-sdk.md) ·
  [Architecture](docs/architecture.md)
- [`docs/README.md`](docs/README.md) is the full index of the tree above.

## Provider and capability matrix

<!-- Summarizes docs/providers/README.md's canonical capability matrix. Update all three together (README.md, docs/providers/README.md, docs/core/media.md). -->

The 42 providers and the generic OpenAI-compatible adapter, by capability (✅ = supported · — = not exposed
by this package · ⚠ = supported with a caveat, see that provider's page in
[`docs/providers/`](docs/providers/)):

| Provider                                                              | Chat & streaming | Tool calling    | Structured output    | Embeddings | Reranking | Images | Video | Speech (TTS) | Transcription (STT) |
| --------------------------------------------------------------------- | ---------------- | --------------- | -------------------- | ---------- | --------- | ------ | ----- | ------------ | ------------------- |
| [OpenAI](docs/providers/openai.md)                                    | ✅               | ✅              | ✅ native            | ✅         | —         | ✅     | —     | ✅           | ✅ ⚠ live           |
| [OpenAI Codex](docs/providers/codex.md)                               | ✅               | ✅              | ⚠ tool-mode          | —          | —         | —      | —     | —            | —                   |
| [Azure OpenAI](docs/providers/azure.md)                               | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [Groq](docs/providers/groq.md)                                        | ✅               | ✅              | ✅ native            | —          | —         | —      | —     | —            | ✅                  |
| [xAI](docs/providers/xai.md)                                          | ✅               | ✅              | ✅ native            | —          | —         | ✅ ⚠   | —     | —            | —                   |
| [DeepSeek](docs/providers/deepseek.md)                                | ✅               | ✅              | ⚠ `json_object`-only | —          | —         | —      | —     | —            | —                   |
| [Cerebras](docs/providers/cerebras.md)                                | ✅               | ✅              | ✅ native            | —          | —         | —      | —     | —            | —                   |
| [Together](docs/providers/together.md)                                | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [Fireworks](docs/providers/fireworks.md)                              | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [Perplexity](docs/providers/perplexity.md)                            | ✅               | ⚠ no live tools | ✅ native            | —          | —         | —      | —     | —            | —                   |
| [Moonshot](docs/providers/moonshot.md)                                | ✅               | ✅              | ✅ native            | —          | —         | —      | —     | —            | —                   |
| [Qwen](docs/providers/qwen.md)                                        | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [MiniMax](docs/providers/minimax.md)                                  | ✅               | ✅              | ✅ native            | —          | —         | —      | —     | —            | —                   |
| [DeepInfra](docs/providers/deepinfra.md)                              | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [Hugging Face](docs/providers/huggingface.md)                         | ✅               | ✅              | ⚠ tool-mode          | —          | —         | —      | —     | —            | —                   |
| [Baseten](docs/providers/baseten.md)                                  | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [LM Studio](docs/providers/lmstudio.md)                               | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [OpenAI-compatible (self-hosted)](docs/providers/openaicompatible.md) | ✅               | ✅              | ✅ native            | —          | ✅        | ✅     | ✅    | —            | —                   |
| [NVIDIA NIM](docs/providers/nvidia.md)                                | ✅               | ✅              | ✅ native            | ✅         | —         | —      | —     | —            | —                   |
| [Vercel AI Gateway](docs/providers/gateway.md)                        | ✅               | ✅              | ⚠ tool-mode          | ✅         | —         | —      | —     | —            | —                   |
| [Cheaper Inference](docs/providers/cheaperinference.md)               | ✅               | ⚠ model-specific | ⚠ tool-mode          | —         | —         | —      | —     | —            | —                   |
| [FreeAI](docs/providers/freeai.md)                                    | ✅               | ⚠ model-specific | ⚠ tool-mode          | —         | —         | —      | —     | —            | —                   |
| [Mistral](docs/providers/mistral.md)                                  | ✅               | ✅              | ⚠ schema dropped     | ✅         | —         | —      | —     | —            | —                   |
| [Cohere](docs/providers/cohere.md)                                    | ✅               | ✅              | ✅ native            | ✅         | ✅        | —      | —     | —            | —                   |
| [Voyage](docs/providers/voyage.md)                                    | —                | —               | —                    | ✅         | ✅        | —      | —     | —            | —                   |
| [Mixedbread](docs/providers/mixedbread.md)                            | —                | —               | —                    | —          | ✅        | —      | —     | —            | —                   |
| [ElevenLabs](docs/providers/elevenlabs.md)                            | —                | —               | —                    | —          | —         | —      | —     | ✅           | ✅                  |
| [Anthropic](docs/providers/anthropic.md)                              | ✅               | ✅              | ⚠ tool-mode          | —          | —         | —      | —     | —            | —                   |
| [Google](docs/providers/google.md)                                    | ✅               | ✅              | ✅ native            | ✅         | —         | ✅     | —     | —            | —                   |
| [Vertex AI](docs/providers/vertex.md)                                 | ✅               | ✅              | ✅ native            | ✅         | —         | ✅     | —     | —            | —                   |
| [Amazon Bedrock](docs/providers/bedrock.md)                           | ✅               | ✅              | ⚠ tool-mode          | ✅         | —         | —      | —     | —            | —                   |
| [fal](docs/providers/fal.md)                                          | —                | —               | —                    | —          | —         | ✅     | ✅    | —            | —                   |
| [Replicate](docs/providers/replicate.md)                              | —                | —               | —                    | —          | —         | ✅     | ✅    | —            | —                   |
| [Luma](docs/providers/luma.md)                                        | —                | —               | —                    | —          | —         | ✅     | ✅    | —            | —                   |
| [Deepgram](docs/providers/deepgram.md)                                | —                | —               | —                    | —          | —         | —      | —     | —            | ✅ ⚠ live           |
| [LMNT](docs/providers/lmnt.md)                                        | —                | —               | —                    | —          | —         | —      | —     | ✅           | —                   |
| [Hume](docs/providers/hume.md)                                        | —                | —               | —                    | —          | —         | —      | —     | ✅           | —                   |
| [AssemblyAI](docs/providers/assemblyai.md)                            | —                | —               | —                    | —          | —         | —      | —     | —            | ✅                  |
| [Gladia](docs/providers/gladia.md)                                    | —                | —               | —                    | —          | —         | —      | —     | —            | ✅                  |
| [Rev.ai](docs/providers/revai.md)                                     | —                | —               | —                    | —          | —         | —      | —     | —            | ✅                  |
| [Cartesia](docs/providers/cartesia.md)                                | —                | —               | —                    | —          | —         | —      | —     | ✅           | —                   |
| [Prodia](docs/providers/prodia.md)                                    | —                | —               | —                    | —          | —         | ✅     | —     | —            | —                   |
| [Black Forest Labs](docs/providers/bfl.md)                            | —                | —               | —                    | —          | —         | ✅     | —     | —            | —                   |

"Native" structured output means schema-constrained JSON directly via
native JSON mode. "Tool-mode" (Anthropic, Bedrock, Hugging Face, Vercel AI
Gateway, Cheaper Inference, FreeAI) uses a forced tool call. The selected
model must support that choice. `Rerank` is
`ai.Rerank`/`provider.RerankingModel` — see
[Embeddings § Reranking](docs/core/embeddings.md#reranking). `StreamTranscribe`
(Deepgram, OpenAI, live/bidirectional) and `Translate` (OpenAI-only) are
not `ai.Registry`/capability-matrix columns above — see
[Media](docs/core/media.md) for both, plus `RealtimeSession` (OpenAI-only)
and `FileStore` (OpenAI, Anthropic), also outside the registry.

This is the full capability matrix from
[`docs/providers/README.md`](docs/providers/README.md#capability-matrix),
which also carries the exact wording of every ⚠ caveat above and links to
each provider's own page for the full detail.

### Provider coverage

| Providers                                                                                                                                                                                | Notes                                                                                                                                                   |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| OpenAI, OpenAI Codex, Anthropic, Google (Gemini)                                                                                                                                         | Direct API-key, subscription-OAuth, and Gemini/Claude wire formats prove the abstraction                                                                |
| Groq, xAI, DeepSeek, Together, Fireworks, Cerebras, Perplexity, Moonshot, Qwen, MiniMax, DeepInfra, Hugging Face, Baseten, LM Studio, NVIDIA NIM, Vercel AI Gateway, Cheaper Inference, FreeAI | Thin presets over the OpenAI-compatible base                                                                                                            |
| Mistral, Cohere, Voyage, Mixedbread                                                                                                                                                      | Own APIs, full provider implementations (Voyage: embeddings + reranking; Mixedbread: reranking only)                                                    |
| Azure OpenAI, Vertex AI, Amazon Bedrock                                                                                                                                                  | Platform auth: Azure (API-key preset over the OpenAI-compatible base), Vertex AI (Google service-account/ADC auth), Bedrock (AWS SigV4 request signing) |
| ElevenLabs, fal, Replicate, Luma, Deepgram, LMNT, Hume, AssemblyAI, Gladia, Rev.ai, Cartesia, Prodia, Black Forest Labs; image/speech/transcription for OpenAI, Google/Vertex, xAI, Groq | Media-only or media-layered providers, all behind the same `ImageModel`/`SpeechModel`/`TranscriptionModel` interfaces                                   |

A handful of AI SDK 6 providers remain unimplemented — planned per the
[v6 parity roadmap](docs/superpowers/plans/2026-08-03-v6-parity-roadmap.md).

See [`CHANGELOG.md`](CHANGELOG.md) for the full release history, and the
[design spec](docs/superpowers/specs/2026-08-02-go-ai-sdk-design.md) for
architecture, package layout, and the full decisions log.

## Contributing

See [`docs/architecture.md`](docs/architecture.md) for how the SDK is laid
out — the three-package-layer split, the OpenAI/Gemini "compat base"
pattern most providers build on, the `StreamResponse` disciplines every
streaming implementation follows, and step-by-step checklists for adding a
new provider or a new capability.

## License

[Apache License 2.0](LICENSE).

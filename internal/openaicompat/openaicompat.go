// Package openaicompat implements the go-ai-sdk provider interfaces against
// the OpenAI Chat Completions and Embeddings wire format, parameterized so
// that OpenAI-compatible providers (OpenAI itself, and any provider that
// exposes an OpenAI-compatible API) can reuse it by supplying a Config.
package openaicompat

import (
	"fmt"
	"net/http"

	"github.com/azrtydxb/go-ai-sdk/internal/httpheader"
)

// Config parameterizes an OpenAI-compatible provider.
type Config struct {
	Name       string // provider.LanguageModel.ProviderName() value, e.g. "groq"
	APIKey     string
	BaseURL    string       // no trailing slash, e.g. "https://api.groq.com/openai/v1"
	HTTPClient *http.Client // nil -> http.DefaultClient
	NativeJSON bool         // Capabilities().NativeJSON
	EmbedBatch int          // EmbeddingModel.MaxBatchSize(); callers only construct embedding models when > 0

	// MaxTokensParam is the wire field name used to send provider.Call's
	// MaxTokens. Empty defaults to "max_completion_tokens" (OpenAI's current
	// field name). Some OpenAI-compatible servers (Perplexity, Fireworks,
	// Together, DeepSeek) still document the older "max_tokens" name and
	// silently ignore "max_completion_tokens", so those presets set this to
	// "max_tokens".
	MaxTokensParam string

	// JSONObjectOnly restricts ResponseFormat{Type:"json"} to the wire's
	// {"type":"json_object"} shape, dropping any Schema even when one is
	// provided. Set this for providers whose response_format only accepts
	// json_object (not json_schema) — e.g. DeepSeek.
	JSONObjectOnly bool

	// APIKeyHeader is the HTTP header used to send the API key. Empty
	// (default) sends "Authorization: Bearer <APIKey>". Non-empty sends
	// "<APIKeyHeader>: <APIKey>" instead, with no Bearer prefix and no
	// Authorization header — e.g. Azure OpenAI's "api-key".
	APIKeyHeader string

	// SeedParam is the wire field name used to send provider.Call's Seed.
	// Empty defaults to "seed"; Mistral calls it "random_seed".
	SeedParam string

	// RequiredToolChoice is the wire value sent for
	// provider.ToolChoiceRequired. Empty defaults to "required"; Mistral's
	// word for it is "any".
	RequiredToolChoice string

	// OmitToolsOnNone drops the tools array (and tool_choice) entirely when
	// ToolChoice.Mode is ToolChoiceNone, for servers that reject
	// tool_choice without a non-empty tools array — e.g. Mistral.
	OmitToolsOnNone bool

	// NoReasoningEffort drops call.Reasoning.Effort instead of sending it
	// as reasoning_effort, for servers whose chat API has no such knob —
	// e.g. Mistral.
	NoReasoningEffort bool

	// NoStreamOptions suppresses the stream_options:{include_usage:true}
	// field on streaming requests, for servers that don't take it. Usage is
	// still captured from any stream chunk that carries it (Mistral sends
	// it on the final content chunk).
	NoStreamOptions bool

	// OmitEmptyAuth sends no auth header at all when APIKey is empty,
	// instead of a bare "Authorization: Bearer". Set it for self-hosted
	// servers (vLLM, TEI, speaches, ...) that need no key.
	OmitEmptyAuth bool

	// RequireAPIKey rejects chat and model-list requests locally when a
	// hosted preset has no credential. Keyless servers leave it unset.
	RequireAPIKey bool

	// Headers are static extra headers sent on every request, after the
	// auth header and before per-call headers (which win on conflict). A
	// key matching the auth header is ignored.
	Headers map[string]string

	// TranscriptionFormat overrides the response_format sent to
	// audio/transcriptions. Empty keeps the default (verbose_json, or json
	// for gpt-4o models). Use "json" for servers that lack verbose_json;
	// "text" is also understood (the body becomes TranscriptionResponse.Text).
	TranscriptionFormat string

	// NullAssistantContent sends "content":null on assistant messages that
	// carry tool calls and no text, instead of omitting the key, for
	// servers that require the field to be present.
	NullAssistantContent bool

	// LenientStream makes chat streaming tolerant: data lines that are not
	// JSON are skipped, and a body that ends cleanly without finish_reason
	// or [DONE] finishes with FinishOther (after the accumulated
	// ToolCallEnds) instead of failing with an error. Off by default
	// because a silently truncated stream then looks like a finished one.
	LenientStream bool
}

func (c Config) validateEndpoint() error {
	if c.BaseURL == "" {
		return fmt.Errorf("%s: base URL not configured", c.Name)
	}
	if c.RequireAPIKey && c.APIKey == "" {
		return fmt.Errorf("%s: API key not configured", c.Name)
	}
	return nil
}

// client returns the configured *http.Client, falling back to
// http.DefaultClient when none was supplied.
func (c Config) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

// setAuthHeader sets the API key header on req per c.APIKeyHeader.
func (c Config) setAuthHeader(req *http.Request) {
	switch {
	case c.OmitEmptyAuth && c.APIKey == "":
		// self-hosted, keyless: no auth header
	case c.APIKeyHeader != "":
		req.Header.Set(c.APIKeyHeader, c.APIKey)
	default:
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	httpheader.Apply(req, c.Headers, c.authHeaderName())
}

// authHeaderName returns the HTTP header name c.setAuthHeader sets, so
// callers applying extra headers can avoid clobbering it.
func (c Config) authHeaderName() string {
	if c.APIKeyHeader != "" {
		return c.APIKeyHeader
	}
	return "Authorization"
}

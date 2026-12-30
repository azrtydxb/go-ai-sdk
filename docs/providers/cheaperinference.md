# Cheaper Inference

The `providers/cheaperinference` package uses the [Chat Completions API](https://www.cheaperinference.com/api-reference)
at `https://api.cheaperinference.com/v1`. Inference is billed per model.
Check the [current catalog](https://api.cheaperinference.com/public/models?type=text)
for rates and endpoint support before choosing a model.

```go
import "github.com/azrtydxb/go-ai-sdk/providers/cheaperinference"

// Read CHEAPER_INFERENCE_API_KEY when constructing the provider.
p := cheaperinference.New()
model := p.Model("gpt-4o-mini")
```

Pass the model to `ai.GenerateText` or `ai.StreamText`. For a registry, register
`p` as `cheaperinference` and request `cheaperinference:gpt-4o-mini`. The
preset sends the model ID unchanged and uses `max_completion_tokens` for the
output limit. [Provider options](../core/provider-options.md) go under
`"cheaperinference"`.

- `p.ModelLister()` supports [model discovery](../core/models-and-keys.md).
  The catalog can include models for other endpoints. Use a chat-capable ID.
- Tool calling depends on the chosen model. The preset leaves `NativeJSON`
  false, so structured generation needs a model that accepts forced tool calls.
- Use `WithAPIKey(key)` for an explicit bearer key and `WithHTTPClient(client)`
  to supply a client. A custom `WithBaseURL` requires its own `WithAPIKey`.
  Missing or blank credentials stop the request locally.

The preset refuses HTTP redirects by default. A supplied client controls its
own redirect policy.

Tests use local HTTP fixtures. Live inference has not been verified.

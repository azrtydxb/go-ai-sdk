# FreeAI

The `providers/freeai` package uses [FreeAI Chat Completions](https://www.freeai.com/docs)
at `https://www.freeai.com/api/v1`. Auto routes can select a different model
for each request. Some upstream providers may train on inputs. Review the
[privacy policy](https://www.freeai.com/privacy) before sending sensitive data.

```go
import "github.com/azrtydxb/go-ai-sdk/providers/freeai"

// Read FREEAI_API_KEY when constructing the provider.
p := freeai.New()
model := p.Model("auto/chat:free")
```

Use the model with `ai.GenerateText` or `ai.StreamText`. If you register
`p` as `freeai`, the registry ID `freeai:auto/chat:free` preserves the full
route name. Other Auto IDs include `auto/coding:free` and `auto/reasoning:free`.
Use `p.ModelLister()` for [current model IDs](../core/models-and-keys.md).

- The preset sends `max_tokens` and omits `stream_options`. Usage is available
  when the stream reports it.
- Auto routes accept function tools. A forced tool choice may fail if no
  compatible backend is available. This also applies to structured generation
  because `NativeJSON` is false.
- Use `WithAPIKey(token)` to override the environment and
  `WithHTTPClient(client)` to supply a client. A custom `WithBaseURL`
  requires an explicit `WithAPIKey`. Missing or blank keys fail locally.

The preset refuses HTTP redirects by default. A supplied client controls its
own redirect policy.

Tests use local HTTP fixtures. Live inference has not been verified.

// Package freeai implements FreeAI Chat Completions
// and model discovery. Auto routes can select a different model on each call.
package freeai

import (
	"net/http"
	"os"
	"strings"

	"github.com/azrtydxb/go-ai-sdk/internal/openaicompat"
	"github.com/azrtydxb/go-ai-sdk/provider"
)

const defaultBaseURL = "https://www.freeai.com/api/v1"

// Provider builds FreeAI language models and lists available models.
type Provider struct {
	cfg         openaicompat.Config
	explicitKey bool
}

// Option configures a Provider.
type Option func(*Provider)

// WithAPIKey overrides FREEAI_API_KEY, including when the key is empty.
func WithAPIKey(key string) Option {
	return func(p *Provider) {
		p.cfg.APIKey = strings.TrimSpace(key)
		p.explicitKey = true
	}
}

// WithBaseURL selects a custom endpoint. It requires an explicit WithAPIKey
// so changing hosts cannot forward the environment credential.
func WithBaseURL(url string) Option {
	return func(p *Provider) { p.cfg.BaseURL = strings.TrimRight(url, "/") }
}

// WithHTTPClient supplies the client for chat and model discovery,
// including its redirect policy. The default client refuses redirects.
func WithHTTPClient(c *http.Client) Option { return func(p *Provider) { p.cfg.HTTPClient = c } }

// New uses FREEAI_API_KEY at the default endpoint.
func New(opts ...Option) *Provider {
	p := &Provider{cfg: openaicompat.Config{
		Name:            "freeai",
		BaseURL:         defaultBaseURL,
		RequireAPIKey:   true,
		MaxTokensParam:  "max_tokens",
		NoStreamOptions: true,
	}}
	for _, opt := range opts {
		opt(p)
	}
	if p.cfg.HTTPClient == nil {
		// Do not replay a prompt or token at a redirect target.
		p.cfg.HTTPClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	if !p.explicitKey && p.cfg.BaseURL == defaultBaseURL {
		p.cfg.APIKey = strings.TrimSpace(os.Getenv("FREEAI_API_KEY"))
	}
	return p
}

// Model passes id (for example, "auto/chat:free") through unchanged.
// Native JSON support depends on the backend, so it is not assumed.
func (p *Provider) Model(id string) provider.LanguageModel {
	return openaicompat.NewLanguageModel(p.cfg, id)
}

// ModelLister queries the authenticated /models endpoint.
func (p *Provider) ModelLister() provider.ModelLister {
	return openaicompat.NewModelLister(p.cfg, "")
}

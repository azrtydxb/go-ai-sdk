package cheaperinference

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/azrtydxb/go-ai-sdk/ai"
	"github.com/azrtydxb/go-ai-sdk/internal/openaicompat/compattest"
	"github.com/azrtydxb/go-ai-sdk/provider"
	"github.com/azrtydxb/go-ai-sdk/provider/providertest"
)

func TestConformance(t *testing.T) {
	srv := compattest.NewFixtureServer(t, "cheaperinference")
	defer srv.Close()
	p := New(WithAPIKey("fixture"), WithBaseURL(srv.URL))
	providertest.Run(t, providertest.Config{Model: p.Model("gpt-4o-mini"), ProviderName: "cheaperinference"})
}

func TestRegistryRoute(t *testing.T) {
	t.Setenv("CHEAPER_INFERENCE_API_KEY", "env-key")
	t.Setenv("OPENAI_API_KEY", "other")
	t.Setenv("OPENAI_BASE_URL", "https://other.example/v1")
	t.Setenv("FREEAI_API_KEY", "other")
	p := New()
	if p.cfg.BaseURL != "https://api.cheaperinference.com/v1" || p.cfg.APIKey != "env-key" {
		t.Fatal("expected the provider's default URL and own credential")
	}
	srv := compattest.NewFixtureServer(t, "cheaperinference")
	defer srv.Close()
	reg := ai.NewRegistry()
	reg.Register("cheaperinference", New(WithBaseURL(srv.URL), WithAPIKey("explicit")))
	m, err := reg.LanguageModel("cheaperinference:gpt-4o-mini")
	if err != nil {
		t.Fatal(err)
	}
	if m.Capabilities().NativeJSON {
		t.Fatal("schema support depends on the selected model")
	}
	max := 32
	_, err = m.Generate(t.Context(), provider.Call{
		Messages:  []provider.Message{provider.UserText("simple")},
		MaxTokens: &max,
		ProviderOptions: map[string]any{
			"cheaperinference": map[string]any{"zdr": true},
			"openai":           map[string]any{"store": true},
		},
		Headers: map[string]string{"Authorization": "Bearer ignored"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if srv.AuthHeaders()[0] != "Bearer explicit" {
		t.Fatal("wrong bearer token")
	}
	var body map[string]any
	if err := json.Unmarshal(srv.Requests()[0], &body); err != nil {
		t.Fatal(err)
	}
	if body["zdr"] != true || body["store"] != nil {
		t.Fatalf("unexpected provider options: %v", body)
	}
	if body["model"] != "gpt-4o-mini" || body["max_completion_tokens"] != float64(max) {
		t.Fatalf("unexpected request: %v", body)
	}
}

func TestModelList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("unexpected model list request")
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4o-mini","context_length":128000}]}`))
	}))
	defer srv.Close()
	p := New(WithAPIKey("fixture"), WithBaseURL(srv.URL+"/v1/"))
	models, err := p.ModelLister().ListModels(t.Context(), provider.ModelListCall{})
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != "gpt-4o-mini" || models[0].ContextLength != 128000 {
		t.Fatalf("models = %v", models)
	}
}

func TestNoImplicitCredentials(t *testing.T) {
	t.Setenv("CHEAPER_INFERENCE_API_KEY", "env-key")
	t.Setenv("OPENAI_API_KEY", "unrelated")
	t.Setenv("FREEAI_API_KEY", "unrelated")
	srv := compattest.NewFixtureServer(t, "cheaperinference")
	defer srv.Close()
	for _, p := range []*Provider{
		New(WithBaseURL(srv.URL)),
		New(WithBaseURL(srv.URL), WithAPIKey(" ")),
	} {
		_, err := p.Model("gpt-4o-mini").Generate(t.Context(), provider.Call{Messages: []provider.Message{provider.UserText("simple")}})
		if err == nil || !strings.Contains(err.Error(), "API key") {
			t.Fatalf("missing key: %v", err)
		}
		_, err = p.ModelLister().ListModels(t.Context(), provider.ModelListCall{})
		if err == nil || !strings.Contains(err.Error(), "API key") {
			t.Fatalf("missing list key: %v", err)
		}
	}
	t.Setenv("CHEAPER_INFERENCE_API_KEY", "")
	if New().cfg.APIKey != "" {
		t.Fatal("borrowed a credential from another provider")
	}
	if len(srv.Requests()) != 0 {
		t.Fatal("request sent to a custom endpoint without an explicit key")
	}
}

func TestNoRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			t.Error("followed redirect with provider data")
			return
		}
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	p := New(WithBaseURL(srv.URL), WithAPIKey("fixture"))
	_, err := p.Model("gpt-4o-mini").Generate(t.Context(), provider.Call{Messages: []provider.Message{provider.UserText("simple")}})
	if err == nil {
		t.Fatal("expected a chat redirect error")
	}
	if _, err := p.ModelLister().ListModels(t.Context(), provider.ModelListCall{}); err == nil {
		t.Fatal("expected a model list redirect error")
	}
}

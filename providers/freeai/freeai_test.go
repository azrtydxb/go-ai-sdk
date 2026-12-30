package freeai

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
	srv := compattest.NewFixtureServer(t, "freeai")
	defer srv.Close()
	p := New(WithAPIKey("fixture"), WithBaseURL(srv.URL))
	providertest.Run(t, providertest.Config{Model: p.Model("auto/chat:free"), ProviderName: "freeai"})
}

func TestRegistryRoute(t *testing.T) {
	t.Setenv("FREEAI_API_KEY", "env-key")
	t.Setenv("OPENAI_API_KEY", "other")
	t.Setenv("OPENAI_BASE_URL", "https://other.example/v1")
	t.Setenv("CHEAPER_INFERENCE_API_KEY", "other")
	p := New()
	if p.cfg.BaseURL != "https://www.freeai.com/api/v1" || p.cfg.APIKey != "env-key" {
		t.Fatal("expected the provider's default URL and own credential")
	}
	srv := compattest.NewFixtureServer(t, "freeai")
	defer srv.Close()
	reg := ai.NewRegistry()
	reg.Register("freeai", New(WithBaseURL(srv.URL), WithAPIKey("explicit")))
	m, err := reg.LanguageModel("freeai:auto/chat:free")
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
		Headers:   map[string]string{"Authorization": "Bearer ignored"},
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
	if body["model"] != "auto/chat:free" || body["max_tokens"] != float64(max) {
		t.Fatalf("unexpected request: %v", body)
	}
}

func TestModelList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/models" || r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("unexpected model list request")
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"auto/chat:free","context_length":128000}]}`))
	}))
	defer srv.Close()
	p := New(WithAPIKey("fixture"), WithBaseURL(srv.URL+"/api/v1/"))
	models, err := p.ModelLister().ListModels(t.Context(), provider.ModelListCall{})
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != "auto/chat:free" || models[0].ContextLength != 128000 {
		t.Fatalf("models = %v", models)
	}
}

func TestNoImplicitCredentials(t *testing.T) {
	t.Setenv("FREEAI_API_KEY", "env-key")
	t.Setenv("OPENAI_API_KEY", "unrelated")
	t.Setenv("CHEAPER_INFERENCE_API_KEY", "unrelated")
	srv := compattest.NewFixtureServer(t, "freeai")
	defer srv.Close()
	for _, p := range []*Provider{
		New(WithBaseURL(srv.URL)),
		New(WithBaseURL(srv.URL), WithAPIKey(" ")),
	} {
		_, err := p.Model("auto/chat:free").Generate(t.Context(), provider.Call{Messages: []provider.Message{provider.UserText("simple")}})
		if err == nil || !strings.Contains(err.Error(), "API key") {
			t.Fatalf("missing key: %v", err)
		}
		_, err = p.ModelLister().ListModels(t.Context(), provider.ModelListCall{})
		if err == nil || !strings.Contains(err.Error(), "API key") {
			t.Fatalf("missing list key: %v", err)
		}
	}
	t.Setenv("FREEAI_API_KEY", "")
	if New().cfg.APIKey != "" {
		t.Fatal("borrowed a credential from another provider")
	}
	if len(srv.Requests()) != 0 {
		t.Fatal("request sent to a custom endpoint without an explicit key")
	}
}

// The Auto routes document stream=true but do not require stream_options.
func TestStreamRequest(t *testing.T) {
	srv := compattest.NewFixtureServer(t, "freeai")
	defer srv.Close()
	m := New(WithAPIKey("fixture"), WithBaseURL(srv.URL)).Model("auto/coding:free")
	stream, err := m.Stream(t.Context(), provider.Call{Messages: []provider.Message{provider.UserText("stream simple")}})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	var body map[string]any
	if err := json.Unmarshal(srv.Requests()[0], &body); err != nil {
		t.Fatal(err)
	}
	if body["stream"] != true || body["stream_options"] != nil {
		t.Fatalf("unexpected streaming options: %v", body)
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
	_, err := p.Model("auto/chat:free").Generate(t.Context(), provider.Call{Messages: []provider.Message{provider.UserText("simple")}})
	if err == nil {
		t.Fatal("expected a chat redirect error")
	}
	if _, err := p.ModelLister().ListModels(t.Context(), provider.ModelListCall{}); err == nil {
		t.Fatal("expected a model list redirect error")
	}
}

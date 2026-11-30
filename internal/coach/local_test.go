package coach

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifiedExplanationAndFallback(t *testing.T) {
	content := "{\"facts\":[1]}"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			_, _ = w.Write([]byte("{\"data\":[{\"id\":\"local\"}]}"))
		case "/v1/chat/completions":
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input["response_format"] == nil {
				t.Error("missing structured request")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	config := Config{Endpoint: server.URL + "/v1", Model: "local"}
	models, err := Models(t.Context(), config)
	if err != nil || len(models) != 1 || models[0] != "local" {
		t.Fatalf("models %v %v", models, err)
	}
	facts := []string{"Stockfish verified the candidate.", "The principal variation is e4 e5."}
	got := Explain(t.Context(), config, "test", "Best", facts)
	if len(got.Facts) != 1 || got.Facts[0] != facts[1] || got.Mode == "Verified evidence" {
		t.Fatalf("selection %+v", got)
	}
	content = "{\"facts\":[99]}"
	got = Explain(t.Context(), config, "test", "Best", facts)
	if len(got.Facts) != 2 || got.Note == "" {
		t.Fatalf("unsupported index did not fall back: %+v", got)
	}
	server.Close()
	got = Explain(t.Context(), config, "test", "Best", facts)
	if got.Mode != "Verified evidence" || len(got.Facts) != 2 {
		t.Fatalf("unavailable server lost verified facts: %+v", got)
	}
	if _, err := Validate(Config{Endpoint: "http://192.0.2.1:1234/v1"}); err == nil {
		t.Fatal("remote endpoint accepted")
	}
}

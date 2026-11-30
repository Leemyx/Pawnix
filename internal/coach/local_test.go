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
	input := Context{FEN: "test", Style: "Best", Facts: facts}
	got := Explain(t.Context(), config, input)
	if len(got.Facts) != 1 || got.Facts[0] != facts[1] || got.Mode == "Verified evidence" {
		t.Fatalf("selection %+v", got)
	}
	content = "{\"facts\":[99]}"
	got = Explain(t.Context(), config, input)
	if len(got.Facts) != 2 || got.Note == "" {
		t.Fatalf("unsupported index did not fall back: %+v", got)
	}
	server.Close()
	got = Explain(t.Context(), config, input)
	if got.Mode != "Verified evidence" || len(got.Facts) != 2 {
		t.Fatalf("unavailable server lost verified facts: %+v", got)
	}
	if _, err := Validate(Config{Endpoint: "http://192.0.2.1:1234/v1"}); err == nil {
		t.Fatal("remote endpoint accepted")
	}
}

func TestCoachContextAndLengthSettings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Temperature float64
			MaxTokens   int             `json:"max_tokens"`
			Template    map[string]bool `json:"chat_template_kwargs"`
			Reasoning   string          `json:"reasoning_effort"`
			Messages    []struct{ Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.Messages) != 2 {
			t.Errorf("bad model payload: %+v, %v", payload, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var input map[string]json.RawMessage
		if err := json.Unmarshal([]byte(payload.Messages[1].Content), &input); err != nil {
			t.Error(err)
		}
		var facts []string
		if err := json.Unmarshal(input["facts"], &facts); err != nil || len(facts) != 6 ||
			payload.MaxTokens != 100 || payload.Temperature != .3 || payload.Reasoning != "none" ||
			len(payload.Template) != 1 || payload.Template["enable_thinking"] ||
			string(input["question"]) != `"Reply"` || string(input["training_priorities"]) != `["Missed threats"]` {
			t.Errorf("config not applied: %v %+v %v", input, payload, err)
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"facts\":[1]} {}"}}]}`))
	}))
	defer server.Close()
	config := Config{Endpoint: server.URL + "/v1", Model: "qwen/qwen3.5-9b", Context: "Focused", Length: "Brief", Temperature: .3, UseProfile: true}
	input := Context{Focus: "Reply", Facts: []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh"}, Priorities: []string{"Missed threats"}}
	result := Explain(t.Context(), config, input)
	if result.Note == "" || result.Mode != "Verified evidence" || len(result.Facts) != 2 || result.Facts[0] != "first" {
		t.Fatalf("invalid output did not fall back: %+v", result)
	}
	config.Temperature = 1.1
	if _, err := Validate(config); err == nil {
		t.Fatal("out-of-range temperature accepted")
	}
}

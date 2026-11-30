package coach

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultEndpoint = "http://127.0.0.1:1234/v1"

type Config struct {
	Endpoint    string  `json:"endpoint"`
	Model       string  `json:"model"`
	Level       string  `json:"level"`
	Context     string  `json:"context"`
	Length      string  `json:"length"`
	Temperature float64 `json:"temperature"`
	UseProfile  bool    `json:"useProfile"`
}

type Context struct {
	FEN, Style, Focus, Played string
	LegalMoves                []string
	Priorities                []string
	Facts                     []string
}

type Explanation struct {
	Facts []string `json:"facts"`
	Mode  string   `json:"mode"`
	Note  string   `json:"note"`
}

func Validate(c Config) (Config, error) {
	c.Endpoint = strings.TrimSpace(strings.TrimRight(c.Endpoint, "/"))
	if c.Endpoint == "" {
		c.Endpoint = DefaultEndpoint
	}
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "/v1" || u.Port() == "" {
		return Config{}, errors.New("use a local LM Studio URL such as " + DefaultEndpoint)
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		u.Host = net.JoinHostPort("127.0.0.1", u.Port())
	} else if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return Config{}, errors.New("LM Studio must run on a loopback address")
	}
	c.Endpoint = u.String()
	c.Model = strings.TrimSpace(c.Model)
	if len(c.Model) > 240 {
		return Config{}, errors.New("model identifier is too long")
	}
	switch c.Level {
	case "":
		c.Level = "Beginner"
	case "Beginner", "Intermediate", "Advanced":
	default:
		return Config{}, errors.New("select a valid experience level")
	}
	switch c.Context {
	case "":
		c.Context = "Full"
	case "Focused", "Full":
	default:
		return Config{}, errors.New("select a valid context size")
	}
	switch c.Length {
	case "":
		c.Length = "Detailed"
	case "Brief", "Detailed":
	default:
		return Config{}, errors.New("select a valid response length")
	}
	if math.IsNaN(c.Temperature) || c.Temperature < 0 || c.Temperature > 1 {
		return Config{}, errors.New("temperature must be between 0 and 1")
	}
	return c, nil
}

var client = &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func request(ctx context.Context, verb, endpoint string, input, output any) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, verb, endpoint, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("LM Studio returned HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(output)
}

func Models(ctx context.Context, config Config) ([]string, error) {
	c, err := Validate(config)
	if err != nil {
		return nil, err
	}
	var response struct{ Data []struct{ ID string } }
	err = request(ctx, http.MethodGet, c.Endpoint+"/models", nil, &response)
	var models []string
	for _, model := range response.Data {
		if model.ID != "" {
			models = append(models, model.ID)
		}
	}
	return models, err
}

// Explain lets the model choose the evidence most useful to this player.
// Every displayed statement is drawn from the verified facts supplied here.
func Explain(ctx context.Context, config Config, input Context) Explanation {
	c, err := Validate(config)
	maxFacts, maxTokens := 4, 180
	if c.Length == "Brief" {
		maxFacts, maxTokens = 2, 100
	}
	if c.Context == "Focused" {
		input.Facts = input.Facts[:min(6, len(input.Facts))]
	}
	if !c.UseProfile {
		input.Priorities = nil
	}
	facts := input.Facts
	fallback := Explanation{Facts: facts[:min(maxFacts, len(facts))], Mode: "Verified evidence"}
	if err != nil || c.Model == "" || len(facts) == 0 {
		return fallback
	}
	var data struct {
		Choices []struct{ Message struct{ Content string } }
	}
	payload := map[string]any{
		"model": c.Model, "temperature": c.Temperature, "max_tokens": maxTokens, "stream": false,
		"messages": []map[string]string{
			{"role": "system", "content": "You are a chess coach. Select zero-based evidence indexes that answer the guided question at this experience level. Use recurring priorities only when relevant to the verified position. Return only the JSON object. Never create chess claims."},
			{"role": "user", "content": encodeContext(input, c.Level)},
		},
		"response_format": map[string]any{
			"type": "json_schema", "json_schema": map[string]any{"name": "chess_evidence", "strict": true,
				"schema": map[string]any{"type": "object", "required": []string{"facts"}, "additionalProperties": false,
					"properties": map[string]any{"facts": map[string]any{"type": "array", "items": map[string]string{"type": "integer"}, "minItems": 1, "maxItems": maxFacts}}}},
		},
	}
	// Qwen 3.5 can spend the small selection budget on hidden reasoning.
	if strings.Contains(strings.ToLower(c.Model), "qwen3.5") {
		payload["chat_template_kwargs"] = map[string]bool{"enable_thinking": false}
		payload["reasoning_effort"] = "none"
	}
	if err := request(ctx, http.MethodPost, c.Endpoint+"/chat/completions", payload, &data); err != nil || len(data.Choices) == 0 {
		fallback.Note = "LM Studio unavailable. Showing verified evidence."
		return fallback
	}
	var selection struct{ Facts []int }
	parser := json.NewDecoder(strings.NewReader(data.Choices[0].Message.Content))
	parser.DisallowUnknownFields()
	if err := parser.Decode(&selection); err != nil || len(selection.Facts) == 0 || len(selection.Facts) > maxFacts ||
		parser.Decode(&struct{}{}) != io.EOF {
		fallback.Note = "LM Studio returned an invalid selection."
		return fallback
	}
	selected := make([]string, 0, len(selection.Facts))
	used := map[int]bool{}
	for _, index := range selection.Facts {
		if index < 0 || index >= len(facts) || used[index] {
			fallback.Note = "LM Studio selected unsupported evidence."
			return fallback
		}
		used[index] = true
		selected = append(selected, facts[index])
	}
	return Explanation{Facts: selected, Mode: "LM Studio selected verified evidence"}
}

func encodeContext(input Context, level string) string {
	data, _ := json.Marshal(map[string]any{
		"fen": input.FEN, "style": input.Style, "level": level, "question": input.Focus, "played": input.Played,
		"legal_moves": input.LegalMoves, "training_priorities": input.Priorities, "facts": input.Facts,
	})
	return string(data)
}

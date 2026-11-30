package coach

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultEndpoint = "http://127.0.0.1:1234/v1"

type Config struct {
	Endpoint string `json:"endpoint"`
	Model    string `json:"model"`
	Level    string `json:"level"`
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
func Explain(ctx context.Context, config Config, fen, style string, facts []string) Explanation {
	fallback := Explanation{Facts: facts, Mode: "Verified evidence"}
	c, err := Validate(config)
	if err != nil || c.Model == "" || len(facts) == 0 {
		return fallback
	}
	var data struct {
		Choices []struct{ Message struct{ Content string } }
	}
	payload := map[string]any{
		"model": c.Model, "temperature": 0, "max_tokens": 180, "stream": false,
		"messages": []map[string]string{
			{"role": "system", "content": "You are a chess coach. Choose up to four zero-based indexes of the most helpful supplied evidence for this style and experience. Return only the JSON object. Never create chess claims."},
			{"role": "user", "content": encodeContext(fen, style, c.Level, facts)},
		},
		"response_format": map[string]any{
			"type": "json_schema", "json_schema": map[string]any{"name": "chess_evidence", "strict": true,
				"schema": map[string]any{"type": "object", "required": []string{"facts"}, "additionalProperties": false,
					"properties": map[string]any{"facts": map[string]any{"type": "array", "items": map[string]string{"type": "integer"}, "minItems": 1, "maxItems": 4}}}},
		},
	}
	if err := request(ctx, http.MethodPost, c.Endpoint+"/chat/completions", payload, &data); err != nil || len(data.Choices) == 0 {
		fallback.Note = "LM Studio unavailable. Showing verified evidence."
		return fallback
	}
	var selection struct{ Facts []int }
	parser := json.NewDecoder(strings.NewReader(data.Choices[0].Message.Content))
	parser.DisallowUnknownFields()
	if err := parser.Decode(&selection); err != nil || len(selection.Facts) == 0 || len(selection.Facts) > 4 {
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

func encodeContext(fen, style, level string, facts []string) string {
	data, _ := json.Marshal(map[string]any{"fen": fen, "style": style, "level": level, "facts": facts})
	return string(data)
}

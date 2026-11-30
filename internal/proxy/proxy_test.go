package proxy

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nds-stack/commandcode-go-proxy/internal/api"
)

const fixStream = `{"type":"text-start"}
{"type":"text-delta","text":"Hello"}
{"type":"finish","finishReason":"tool-calls","totalUsage":{"inputTokens":10,"outputTokens":5,"totalTokens":15,"reasoningTokens":2,"cachedInputTokens":0,"inputTokenDetails":{"noCacheTokens":8,"cacheReadTokens":2},"outputTokenDetails":{"textTokens":3,"reasoningTokens":2}}}
`

func fixMock(t *testing.T, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
}

func TestFixKeyFallback(t *testing.T) {
	for _, header := range []string{"", "Bearer "} {
		var gotAuth string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(fixStream))
		}))

		p := NewProxy("server-key", 0)
		p.BaseURL = srv.URL

		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
			strings.NewReader(`{"model":"deepseek-v4-flash","stream":true,"messages":[{"role":"user","content":"hi"}]}`))
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		p.HandleChatCompletions(rec, req)
		srv.Close()

		if rec.Code != http.StatusOK {
			t.Fatalf("header %q: status %d (%s)", header, rec.Code, rec.Body.String())
		}
		if gotAuth != "Bearer server-key" {
			t.Errorf("header %q: upstream auth = %q, want server key", header, gotAuth)
		}
	}
}

func TestFixBuildRequestDefaults(t *testing.T) {
	p := NewProxy("", 0)

	cc, err := p.BuildRequest(api.OpenAIChatRequest{
		Model:    "deepseek-v4.1-flash",
		Messages: []api.OpenAIMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if cc.Params.System != defaultSystemPrompt {
		t.Errorf("empty system not defaulted: %q", cc.Params.System)
	}
	if cc.Params.Model != "deepseek/deepseek-v4.1-flash" {
		t.Errorf("model not mapped: %q", cc.Params.Model)
	}
	if cc.Params.ReasoningEffort != "" {
		t.Errorf("reasoning effort should be omitted, got %q", cc.Params.ReasoningEffort)
	}

	cc, _ = p.BuildRequest(api.OpenAIChatRequest{
		Model:           "deepseek-v4-pro",
		ReasoningEffort: "HIGH",
		Messages:        []api.OpenAIMessage{{Role: "system", Content: "be terse"}, {Role: "user", Content: "hi"}},
	})
	if cc.Params.System != "be terse" {
		t.Errorf("system overwritten: %q", cc.Params.System)
	}
	if cc.Params.ReasoningEffort != "high" {
		t.Errorf("effort not passed through: %q", cc.Params.ReasoningEffort)
	}

	cc, _ = p.BuildRequest(api.OpenAIChatRequest{
		Model:           "deepseek-v4-pro",
		ReasoningEffort: "default",
		Messages:        []api.OpenAIMessage{{Role: "user", Content: "hi"}},
	})
	if cc.Params.ReasoningEffort != "" {
		t.Errorf("invalid effort should be omitted, got %q", cc.Params.ReasoningEffort)
	}
}

func TestFixFinishReasonToolCalls(t *testing.T) {
	for _, raw := range []string{"tool-calls", "tool_calls", "tool_use"} {
		if got := normalizeFinishReason(raw); got != "tool_calls" {
			t.Errorf("normalizeFinishReason(%q) = %q", raw, got)
		}
	}
	if got := normalizeFinishReason(""); got != "stop" {
		t.Errorf("empty finish reason = %q", got)
	}
}

func TestFixNoDecodeErrorNonStream(t *testing.T) {
	srv := fixMock(t, fixStream)
	defer srv.Close()

	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(log.Writer())

	p := NewProxy("", 0)
	p.BaseURL = srv.URL

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
		strings.NewReader(`{"model":"deepseek-v4-flash","stream":false,"messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("Authorization", "Bearer dummy")
	rec := httptest.NewRecorder()
	p.HandleChatCompletions(rec, req)

	if strings.Contains(logs.String(), "Decode error") {
		t.Errorf("unexpected decode error log: %s", logs.String())
	}
	var resp api.OpenAIChatResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad response: %v", err)
	}
	if resp.Usage == nil || resp.Usage.TotalTokens != 15 {
		t.Fatalf("usage = %+v", resp.Usage)
	}
	if resp.Choices[0].FinishReason == nil || *resp.Choices[0].FinishReason != "stop" {
		got := "<nil>"
		if resp.Choices[0].FinishReason != nil {
			got = *resp.Choices[0].FinishReason
		}
		t.Fatalf("finish reason = %q", got)
	}
}

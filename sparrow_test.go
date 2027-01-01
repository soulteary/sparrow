package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/soulteary/sparrow/internal/datatypes"
	"github.com/soulteary/sparrow/internal/define"
)

func TestRoutes(t *testing.T) {
	h := newHandler(brokerPool)
	const jsonType = "application/json; charset=utf-8"
	for _, tc := range []struct {
		method, path, body string
		code               int
		want               string
	}{
		{"GET", "/api/auth/session", "", 200, ""},
		{"GET", "/public-api/conversation_limit", "", 200, ""},
		{"GET", "/backend-api/accounts/check", "", 200, ""},
		{"GET", "/backend-api/accounts/check/v4-2023-04-27", "", 200, ""},
		{"POST", "/backend-api/accounts/data_export", "", 200, "{\"status\":\"queued\"}\n"},
		{"POST", "/backend-api/accounts/deactivate", "", 200, `{"status":"queued"}`},
		{"GET", "/backend-api/settings/beta_features", "", 200, ""},
		{"POST", "/backend-api/settings/beta_features", "", 200, ""},
		{"GET", "/backend-api/user_system_messages", "", 404, ""},
		{"GET", "/backend-api/models", "", 200, ""},
		{"POST", "/backend-api/moderations", "", 200, ""},
		{"POST", "/backend-api/conversation/gen_title/", "", 200, `{"title":""}`},
		{"POST", "/backend-api/conversation/gen_title/abc", "", 200, `{"title":""}`},
		{"PATCH", "/backend-api/conversation/abc", `{"is_visible":true}`, 200, `{"success":true}`},
		{"PATCH", "/backend-api/conversation/abc", "{", 400, `{"error":"unexpected EOF"}`},
		{"POST", "/backend-api/conversation", "{}", 418, "missing id"},
		{"POST", "/backend-api/conversation", "{", 418, "unexpected end of JSON input"},
		{"GET", "/backend-api/conversations", "", 200, ""},
		{"POST", "/backend-api/conversations", "", 200, ""},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if w.Code != tc.code || w.Header().Get("Content-Type") != jsonType || (tc.want != "" && w.Body.String() != tc.want) || (tc.code != 418 && !json.Valid(w.Body.Bytes())) {
				t.Fatalf("response status=%d content type=%q body length=%d", w.Code, w.Header().Get("Content-Type"), w.Body.Len())
			}
		})
	}
	for _, tc := range []struct {
		method, path string
		code         int
		location     string
	}{
		{"GET", "/backend-api/models/?a=b", 301, "/backend-api/models?a=b"},
		{"POST", "/backend-api/conversation/gen_title?a=b", 307, "/backend-api/conversation/gen_title/?a=b"},
		{"HEAD", "/backend-api/models", 404, ""},
		{"PUT", "/backend-api/conversation", 404, ""},
		{"GET", "/backend-api/conversation/abc%2Fdef", 404, ""},
		{"POST", "/backend-api/conversation/gen_title/foo/bar", 404, ""},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.code || w.Header().Get("Location") != tc.location || (w.Code == 404 && w.Body.String() != "404 page not found") {
			t.Errorf("%s %s: %d %v %q", tc.method, tc.path, w.Code, w.Header(), w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/backend-api/pageconfig?BuildID=abc&ChatID=x&Model=foo", nil))
	var page datatypes.PageInfo
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || page.BuildID != "abc" || page.Query.ChatID != "x" || page.Query.Model != "foo" {
		t.Fatal("page query fields were not preserved")
	}
}

func TestConversationStream(t *testing.T) {
	old := define.ENABLE_HISTORY_LIST
	define.ENABLE_HISTORY_LIST = false
	defer func() { define.ENABLE_HISTORY_LIST = old }()
	body := `{"action":"next","parent_message_id":"parent","model":"local-test","messages":[{"id":"test","author":{"role":"user"},"content":{"parts":["hello"]}}]}`
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/backend-api/conversation", strings.NewReader(body))
	w := httptest.NewRecorder()
	newHandler(brokerPool).ServeHTTP(w, req)
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/event-stream;charset=utf-8" || !w.Flushed || !strings.HasSuffix(w.Body.String(), "data:[DONE]\n\n") {
		t.Fatalf("unexpected SSE response %d %v, %d bytes", w.Code, w.Header(), w.Body.Len())
	}
}

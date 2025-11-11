package test

import (
	"encoding/json"
	"hellow-world-api/internal/handler"
	"hellow-world-api/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	svc := service.NewService()
	h := handler.NewHandler(svc)

	cases := []struct {
		name       string
		query      string
		wantStatus int
		wantKey    string
		wantValue  string
	}{
		{"valid A-M", "?name=Alice", http.StatusOK, "message", "Hello Alice"},
		{"valid lowercase m", "?name=mary", http.StatusOK, "message", "Hello mary"},
		{"invalid N-Z", "?name=Zane", http.StatusBadRequest, "error", "Invalid Input"},
		{"empty", "", http.StatusBadRequest, "error", "Invalid Input"},
		{"non-letter first char", "?name=1alice", http.StatusBadRequest, "error", "Invalid Input"},
	}

	for _, tc := range cases {
		r := httptest.NewRequest(http.MethodGet, "/hello-world"+tc.query, nil)
		w := httptest.NewRecorder()

		h(w, r)
		res := w.Result()
		if res.StatusCode != tc.wantStatus {
			t.Fatalf("%s: expected status %d, got %d", tc.name, tc.wantStatus, res.StatusCode)
		}

		var body map[string]string
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatalf("%s: decode body: %v", tc.name, err)
		}

		v, ok := body[tc.wantKey]
		if !ok {
			t.Fatalf("%s: response missing key %q", tc.name, tc.wantKey)
		}
		if v != tc.wantValue {
			t.Fatalf("%s: expected %q, got %q", tc.name, tc.wantValue, v)
		}
	}
}

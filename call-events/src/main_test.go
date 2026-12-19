package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
    req := httptest.NewRequest(method, path, strings.NewReader(body))
    rec := httptest.NewRecorder()

    h.ServeHTTP(rec, req)

    return rec
}

func TestValidEvents(t *testing.T) {
    h := newHandler()

    body := `{"session_id":"call-123","event_type":"call.started"}`

    for i := 0; i < 2; i++ {
        rec := request(h, "POST", "/events", body)

        if rec.Code != 202 {
            t.Fatalf("Expected 202, got %d", rec.Code)
        }
    }

    rec := request(h, "GET", "/stats", "")

    var stats map[string]int

    if err := json.Unmarshal(rec.Body.Bytes(), &stats); err != nil {
        t.Fatal(err)
    }

    if rec.Code != 200 || stats["call.started"] != 2 {
        t.Fatalf("Unexpected stats: %s", rec.Body.String())
    }
}

func TestInvalidEvents(t *testing.T) {
    h := newHandler()

    for _, body := range []string{
        "invalid-json",
        `{"session_id":"call-123"}`,
        `{"session_id":"call-123","event_type":42}`,
        `{"session_id":"call-123","event_type":"call.started"} {}`,
    } {
        rec := request(h, "POST", "/events", body)

        if rec.Code != 400 {
            t.Errorf("Expected 400, got %d", rec.Code)
        }
    }
}

func TestHealthz(t *testing.T) {
    rec := request(newHandler(), "GET", "/healthz", "")

    if rec.Code != 200 {
        t.Fatalf("Expected 200, got %d", rec.Code)
    }
}
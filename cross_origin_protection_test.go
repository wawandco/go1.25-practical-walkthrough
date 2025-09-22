package main_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func newServer() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users/{$}", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "You are in the user list page :D")
	})

	mux.HandleFunc("POST /users/{$}", func(w http.ResponseWriter, r *http.Request) {
		name := r.Form.Get("name")

		fmt.Fprintf(w, "You added %s to the user list", name)
	})

	antiCSRF := http.NewCrossOriginProtection()
	antiCSRF.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "What did you say? Did I win? ;)", http.StatusForbidden)
	}))

	return antiCSRF.Handler(mux)
}

func TestCrossOriginProtection(t *testing.T) {
	h := newServer()

	t.Run("correct POST + same-origin", func(t *testing.T) {
		t.Attr("description", "GIVEN a request with an unsafe method (POST) and with a Sec-Fetch-Site = 'same-origin' THEN the server should allow that request")

		w := httptest.NewRecorder()

		req := httptest.NewRequest(http.MethodPost, "/users/", nil)
		req.Form = url.Values{"name": []string{"John Smith"}}
		req.Header.Set("sec-fetch-site", "same-origin")

		h.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatal("Expected 200, got", w.Code)
		}

		b, _ := io.ReadAll(w.Result().Body)
		if string(b) != "You added John Smith to the user list" {
			t.Fatal("Expected 'You added John Smith to the user list', got", string(b))
		}
	})

	t.Run("incorrect POST + cross-origin", func(t *testing.T) {
		t.Attr("description", "GIVEN a request with an unsafe method (POST) and with a Sec-Fetch-Site = 'cross-origin' THEN the server should NOT allow that request")
		w := httptest.NewRecorder()

		req := httptest.NewRequest(http.MethodPost, "/users/", nil)
		req.Form = url.Values{"name": []string{"John Smith"}}
		req.Header.Add("sec-fetch-site", "cross-origin")

		h.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatal("Expected 403, got", w.Code)
		}

		b, _ := io.ReadAll(w.Result().Body)
		if string(b) != "What did you say? Did I win? ;)\n" {
			t.Fatal("Expected 'What did you say? Did I win? ;)', got", string(b))
		}
	})

	t.Run("correct GET + cross-origin", func(t *testing.T) {
		t.Attr("description", "GIVEN a request with a safe method (GET) and with a Sec-Fetch-Site = 'cross-origin' THEN the server should allow that request")
		w := httptest.NewRecorder()

		req := httptest.NewRequest(http.MethodGet, "/users/", nil)
		req.Form = url.Values{"name": []string{"John Smith"}}
		req.Header.Add("sec-fetch-site", "cross-origin")

		h.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatal("Expected 200, got", w.Code)
		}

		b, _ := io.ReadAll(w.Result().Body)
		if string(b) != "You are in the user list page :D" {
			t.Fatal("Expected 'You are in the user list page :D', got", string(b))
		}
	})
}

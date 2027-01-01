package backend

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestDecodeOrder(t *testing.T) {
	for _, tc := range []struct {
		body string
		want Order
	}{
		{`{"user_id":7,"quantity":3}`, Order{UserID: 7, Quantity: 3}},
		{` {"quantity":1,"user_id":2,"note":"ok"} `, Order{UserID: 2, Quantity: 1}},
		{`{"user_id":9,"quantity":100}`, Order{UserID: 9, Quantity: 100}},
	} {
		got, err := DecodeOrder(strings.NewReader(tc.body))
		if err != nil || got != tc.want {
			t.Errorf("DecodeOrder(%q) = (%+v, %v), want (%+v, nil)", tc.body, got, err, tc.want)
		}
	}

	for _, body := range []string{
		"", "null", "[]", `{"user_id":7`, `{"quantity":1}`, `{"user_id":7}`,
		`{"user_id":0,"quantity":1}`, `{"user_id":-1,"quantity":1}`,
		`{"user_id":7,"quantity":0}`, `{"user_id":7,"quantity":101}`,
		`{"user_id":"7","quantity":1}`, `{"user_id":7,"quantity":1.5}`,
		`{"user_id":7,"quantity":1} {}`, `{"user_id":7,"quantity":1} x`,
	} {
		got, err := DecodeOrder(strings.NewReader(body))
		if err == nil || got != (Order{}) {
			t.Errorf("DecodeOrder(%q) = (%+v, %v), want (Order{}, error)", body, got, err)
		}
	}
}

func TestCreateOrder(t *testing.T) {
	for _, tc := range []struct {
		name, method, body string
		status             int
		want               map[string]any
	}{
		{"valid", http.MethodPost, `{"user_id":7,"quantity":3}`, http.StatusCreated,
			map[string]any{"user_id": float64(7), "quantity": float64(3)}},
		{"invalid", http.MethodPost, `{"user_id":7,"quantity":0}`, http.StatusBadRequest,
			map[string]any{"error": "invalid order"}},
		{"malformed", http.MethodPost, "{", http.StatusBadRequest,
			map[string]any{"error": "invalid order"}},
		{"wrong method", http.MethodGet, "", http.StatusMethodNotAllowed,
			map[string]any{"error": "method not allowed"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/orders", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			CreateOrder(rec, req)
			resp := rec.Result()
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Errorf("status = %d, want %d", resp.StatusCode, tc.status)
			}
			if got := resp.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if tc.status == http.StatusMethodNotAllowed && resp.Header.Get("Allow") != http.MethodPost {
				t.Error("want Allow: POST")
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("body = %q, want %v", rec.Body.String(), tc.want)
			}
		})
	}
}

func TestSolve(t *testing.T) {
	for _, tc := range []struct {
		input, want string
	}{
		{"0\n", ""},
		{"1 9 100", "9 100\n"},
		{"4\n7 3\n2 1\n7 5\n2 4\n", "7 8\n2 5\n"},
		{"5 8 1 3 2 5 4 3 3 8 2", "8 3\n3 5\n5 4\n"},
	} {
		var out bytes.Buffer
		Solve(strings.NewReader(tc.input), &out)
		if out.String() != tc.want {
			t.Errorf("Solve(%q) = %q, want %q", tc.input, out.String(), tc.want)
		}
	}
}

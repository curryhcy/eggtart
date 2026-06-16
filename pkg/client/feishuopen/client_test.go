package feishuopen

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientDecodesTopLevelTokenAndDataEnvelope(t *testing.T) {
	var sawBearer bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/auth/v3/tenant_access_token/internal":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":                0,
				"msg":                 "ok",
				"tenant_access_token": "t-test",
				"expire":              7200,
			})
		case "/wiki/v2/spaces/get_node":
			if r.Header.Get("Authorization") == "Bearer t-test" {
				sawBearer = true
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 0,
				"msg":  "ok",
				"data": map[string]any{
					"node": map[string]any{
						"obj_type":  "bitable",
						"obj_token": "app_token",
					},
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient("app", "secret", WithBaseURL(server.URL))
	node, err := client.WikiNode(context.Background(), "node_token")
	if err != nil {
		t.Fatalf("WikiNode() error: %v", err)
	}
	if !sawBearer {
		t.Fatal("business request did not use tenant_access_token")
	}
	if node.ObjType != "bitable" || node.ObjToken != "app_token" {
		t.Fatalf("node=%+v", node)
	}
}

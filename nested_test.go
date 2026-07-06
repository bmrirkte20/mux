package mux

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNestedRouterStripPrefixVars(t *testing.T) {
	parent := NewRouter()
	sub := NewRouter()

	var parentVar, childVar string

	sub.HandleFunc("/users/{userID}", func(w http.ResponseWriter, r *http.Request) {
		vars := Vars(r)
		parentVar = vars["tenantID"]
		childVar = vars["userID"]
		w.WriteHeader(http.StatusOK)
	})

	parent.PathPrefix("/tenants/{tenantID}/").Handler(http.StripPrefix("/tenants/tenant-a", sub))

	req, _ := http.NewRequest("GET", "/tenants/tenant-a/users/user-123", nil)
	res := httptest.NewRecorder()
	parent.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", res.Code)
	}
	if parentVar != "tenant-a" {
		t.Errorf("Expected parent variable tenantID to be 'tenant-a', got '%s'", parentVar)
	}
	if childVar != "user-123" {
		t.Errorf("Expected child variable userID to be 'user-123', got '%s'", childVar)
	}
}

package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIEndpoints(t *testing.T) {
	router := NewRouter(nil)

	// 1. Test /api/health
	reqHealth := httptest.NewRequest("GET", "/api/health", nil)
	recHealth := httptest.NewRecorder()
	router.ServeHTTP(recHealth, reqHealth)

	if recHealth.Code != http.StatusOK {
		t.Errorf("health returned status %d; want 200", recHealth.Code)
	}

	// 2. Test /api/demos
	reqDemos := httptest.NewRequest("GET", "/api/demos", nil)
	recDemos := httptest.NewRecorder()
	router.ServeHTTP(recDemos, reqDemos)

	if recDemos.Code != http.StatusOK {
		t.Errorf("demos returned status %d; want 200", recDemos.Code)
	}

	var demos []DemoScenario
	if err := json.NewDecoder(recDemos.Body).Decode(&demos); err != nil {
		t.Fatalf("failed decoding demos: %v", err)
	}
	if len(demos) < 3 {
		t.Errorf("expected at least 3 demo scenarios, got %d", len(demos))
	}

	// 3. Test /api/diff with demo scenario
	diffPayload := DiffRequest{
		SourceKind:  "demo",
		SourceValue: "ecommerce-drift",
		TargetKind:  "demo",
		TargetValue: "ecommerce-drift",
		Dialect:     "postgres",
	}
	body, _ := json.Marshal(diffPayload)
	reqDiff := httptest.NewRequest("POST", "/api/diff", bytes.NewReader(body))
	reqDiff.Header.Set("Content-Type", "application/json")
	recDiff := httptest.NewRecorder()
	router.ServeHTTP(recDiff, reqDiff)

	if recDiff.Code != http.StatusOK {
		t.Fatalf("diff returned status %d; want 200. Body: %s", recDiff.Code, recDiff.Body.String())
	}

	var diffResp DiffResponse
	if err := json.NewDecoder(recDiff.Body).Decode(&diffResp); err != nil {
		t.Fatalf("failed decoding diff response: %v", err)
	}

	if diffResp.Diff == nil || diffResp.ForwardSQL == "" || diffResp.RollbackSQL == "" {
		t.Errorf("incomplete diff response: %+v", diffResp)
	}
	if diffResp.Diff.Stats.CriticalCount == 0 {
		t.Errorf("expected critical findings in ecommerce drift, got 0")
	}
}

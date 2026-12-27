package hook

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAgyHookStrictProtojsonAndFastPath(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AdjudicateResponse{
			NoAudioMatch:      false,
			ViolationDetected: true,
			SystemMessage:     "[AUTHOR VERBATIM GUARD] Verbatim restored: Sybil",
			UserMarkdown:      "> **Author Verbatim Guard** restored `Sybil`",
		})
	}))
	defer srv.Close()

	stateDir := t.TempDir()

	// 1. invocationNum == 1 must skip daemon completely and return {} in <10 ms.
	t0 := time.Now()
	var out1 bytes.Buffer
	in1 := `{"conversationId":"c1","invocationNum":1,"initialNumSteps":4,"lastUserInput":"Did Jonathan Crabtree work on Circos?"}`
	if err := Run("agy", srv.URL, stateDir, strings.NewReader(in1), &out1); err != nil {
		t.Fatalf("Run inv=1 err: %v", err)
	}
	if elapsed := time.Since(t0); elapsed > 20*time.Millisecond {
		t.Fatalf("fast path too slow: %v", elapsed)
	}
	if strings.TrimSpace(out1.String()) != "{}" || calls != 0 {
		t.Fatalf("expected {} and 0 daemon calls on inv=1, got %q calls=%d", out1.String(), calls)
	}

	// 2. invocationNum == 0 must emit ONLY allowed top-level protojson keys.
	var out0 bytes.Buffer
	in0 := `{"conversationId":"c1","invocationNum":0,"initialNumSteps":4,"lastUserInput":"Did Jonathan Crabtree work on Circos?"}`
	if err := Run("agy", srv.URL, stateDir, strings.NewReader(in0), &out0); err != nil {
		t.Fatalf("Run inv=0 err: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 daemon call, got %d", calls)
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(out0.Bytes(), &raw); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	for k := range raw {
		if k != "injectSteps" && k != "terminationBehavior" {
			t.Fatalf("unexpected top-level key %q violates strict PreInvocationHookResult protojson", k)
		}
	}
	var parsed AgyPreInvocationResult
	_ = json.Unmarshal(out0.Bytes(), &parsed)
	if len(parsed.InjectSteps) != 1 || parsed.InjectSteps[0].SystemMessage == nil ||
		parsed.InjectSteps[0].SystemMessage.Metadata["user_markdown"] == "" {
		t.Fatalf("missing systemMessage or user_markdown: %+v", parsed)
	}

	// 3. Duplicate (conversationId, initialNumSteps, lastUserInput) is debounced cleanly.
	var outDup bytes.Buffer
	_ = Run("agy", srv.URL, stateDir, strings.NewReader(in0), &outDup)
	if strings.TrimSpace(outDup.String()) != "{}" || calls != 1 {
		t.Fatalf("expected debounced {}, got %q calls=%d", outDup.String(), calls)
	}
}

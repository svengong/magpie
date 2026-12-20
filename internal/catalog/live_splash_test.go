package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// A Splash server lists each model's thinking in its /v1/models row: a
// reasoning object with thinks, the efforts reasoning_effort may name and
// the default effort. Magpie reads them like any list's levels, so the
// gateway offers them and the agents magpie configures get reasoningEfforts.
// A row without it, or with a non-object reasoning value, is read as before.
func TestFetchSplashReasoning(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"object":"list","data":[{"id":"dealignai/Qwen4-35B-A3B-UNCENSORED-GGUF:A3B-Q4_K_M","object":"model","owned_by":"splash","context_length":1000000,"reasoning":{"thinks":true,"efforts":["low","high","xhigh"],"default":"high"}},{"id":"plain","object":"model","owned_by":"splash","reasoning":null},{"id":"odd","object":"model","owned_by":"splash","reasoning":"lots"}]}`))
	}))
	defer srv.Close()
	old := http.DefaultClient.Transport
	http.DefaultClient.Transport = toServer{srv}
	t.Cleanup(func() { http.DefaultClient.Transport = old })
	ms, _, err := FetchAt(context.Background(), "http://modelbox.local:8889/v1", "fixture-key", false, nil)
	if err != nil || len(ms) != 3 {
		t.Fatalf("models: %+v, %v", ms, err)
	}
	if !slices.Equal(ms[0].Efforts, []string{"low", "high", "xhigh"}) || !ms[0].Reasoning || ms[0].DefaultEffort != "high" {
		t.Errorf("splash reasoning: %+v", ms[0])
	}
	for _, m := range ms[1:] {
		if len(m.Efforts) != 0 || m.Reasoning || m.DefaultEffort != "" {
			t.Errorf("no splash reasoning in its row: %+v", m)
		}
	}
}

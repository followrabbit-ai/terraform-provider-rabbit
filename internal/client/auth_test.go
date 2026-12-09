package client

import (
	"encoding/json"
	"testing"
	"time"
)

// The backend rejects an impersonation token without aud, iat or exp, or with
// exp - iat above one hour.
func TestImpersonationClaims(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	raw, err := impersonationClaims("sa@example.iam.gserviceaccount.com", "user@example.com", "client-id", now)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"email":        "sa@example.iam.gserviceaccount.com",
		"target-email": "user@example.com",
		"aud":          "client-id",
		"iat":          float64(now.Unix()),
		"exp":          float64(now.Unix() + 3600),
	}
	if len(got) != len(want) {
		t.Fatalf("claims = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("claim %q = %v, want %v", k, got[k], v)
		}
	}
}

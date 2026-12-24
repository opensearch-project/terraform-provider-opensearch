package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// A repository that was deleted outside Terraform must leave the state, so the
// next plan creates it again. Any other error has to keep it there.
func TestSnapshotRepositoryReadErrors(t *testing.T) {
	tests := map[string]struct {
		status  int
		body    string
		wantID  string
		wantErr bool
	}{
		"missing repository": {
			status: http.StatusNotFound,
			body:   `{"error":{"type":"repository_missing_exception","reason":"[my-repo] missing"},"status":404}`,
		},
		"forbidden": {
			status:  http.StatusForbidden,
			body:    `{"error":{"type":"security_exception","reason":"no permissions"},"status":403}`,
			wantID:  "my-repo",
			wantErr: true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/_snapshot/my-repo" {
					t.Errorf("unexpected request to %s", r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()

			parsed, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			// osVersion is set so that getClient does not ping the server for it.
			conf := &ProviderConf{rawUrl: server.URL, parsedUrl: parsed, osVersion: "2.11.0"}

			d := resourceOpensearchSnapshotRepository().TestResourceData()
			d.SetId("my-repo")

			err = resourceOpensearchSnapshotRepositoryRead(d, conf)
			if (err != nil) != tt.wantErr {
				t.Fatalf("read error = %v, want error: %t", err, tt.wantErr)
			}
			if d.Id() != tt.wantID {
				t.Errorf("id after read = %q, want %q", d.Id(), tt.wantID)
			}
		})
	}
}

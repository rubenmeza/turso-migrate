package storage

import "testing"

func TestConnectionString(t *testing.T) {
	tests := []struct {
		name        string
		databaseURL string
		authToken   string
		want        string
	}{
		{
			name:        "no token",
			databaseURL: "libsql://mydb.turso.io",
			want:        "libsql://mydb.turso.io",
		},
		{
			name:        "token on plain URL",
			databaseURL: "libsql://mydb.turso.io",
			authToken:   "token123",
			want:        "libsql://mydb.turso.io?authToken=token123",
		},
		{
			name:        "token on URL that already has a query",
			databaseURL: "libsql://127.0.0.1:8080?tls=0",
			authToken:   "token123",
			want:        "libsql://127.0.0.1:8080?authToken=token123&tls=0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := connectionString(tt.databaseURL, tt.authToken)
			if err != nil {
				t.Fatalf("connectionString() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("connectionString() = %q, want %q", got, tt.want)
			}
		})
	}
}

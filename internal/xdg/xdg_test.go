package xdg

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGoogleTokenPath(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/data")
	got, err := GoogleTokenPath()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("/data", "cli", "google", "oauth-token.json"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestDataHomeMustBeAbsolute(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "unset", data: ""},
		{name: "relative", data: "relative/data"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_DATA_HOME", tt.data)
			if _, err := GoogleTokenPath(); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestEnsurePrivateDirCorrectsMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	if err := EnsurePrivateDir(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0700 {
		t.Fatalf("mode = %o", info.Mode().Perm())
	}
}

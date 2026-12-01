package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nlink-jp/lagent/internal/sandbox"
	"github.com/nlink-jp/lagent/internal/statedir"
)

// ADR-0057 §1: the sibling runtimes' configuration homes and state
// directories are protected too — the defaults, or a state directory
// its variable moves.
func TestProtectedPlacesHoldTheSiblings(t *testing.T) {
	home := underHome(t, "home")
	t.Setenv("HOME", home)
	t.Setenv(statedir.EnvRoot, filepath.Join(home, ".local", "state", "lagent"))
	moved := underHome(t, "moved")
	t.Setenv("NAGENT_STATE_DIR", moved)
	t.Setenv("GEMAGENT_STATE_DIR", "")
	// One of gem-agent's skills kept as a link into a dotfiles tree.
	dot := underHome(t, "dot")
	if err := os.MkdirAll(filepath.Join(home, ".config", "gem-agent", "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dot, filepath.Join(home, ".config", "gem-agent", "skills", "b")); err != nil {
		t.Fatal(err)
	}
	places := rootBaseContext("").Protected
	if !sandbox.InProtected(sandbox.ResolvePlace(filepath.Join(dot, "SKILL.md")), places) {
		t.Errorf("the places %v lack gem-agent's skill kept as a link", places)
	}
	for _, want := range []string{
		filepath.Join(home, ".config", "gem-agent", "config.toml"),
		filepath.Join(home, ".config", "nagent", "hooks.toml"),
		filepath.Join(home, ".local", "state", "gem-agent", "memory"),
		filepath.Join(moved, "ledger"),
	} {
		if !sandbox.InProtected(sandbox.ResolvePlace(want), places) {
			t.Errorf("the places %v lack %s", places, want)
		}
	}
	if sandbox.InProtected(sandbox.ResolvePlace(filepath.Join(home, ".local", "state", "nagent", "x")), places) {
		t.Errorf("the places %v hold nagent's default state directory, which its variable moved", places)
	}
	if sandbox.InProtected(sandbox.ResolvePlace(filepath.Join(home, ".config", "git", "config")), places) {
		t.Errorf("the places %v hold another program's configuration", places)
	}
}

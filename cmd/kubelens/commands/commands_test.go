package commands

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommand_VersionAndFlagValidation(t *testing.T) {
	root, _ := NewRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"version", "-o", "json"})
	if err := root.Execute(); err != nil {
		t.Fatalf("version command failed: %v", err)
	}
	if !strings.Contains(out.String(), `"version"`) {
		t.Fatalf("expected JSON version output, got: %s", out.String())
	}

	root2, _ := NewRootCommand()
	root2.SetArgs([]string{"cluster", "status", "-o", "xml"})
	err := root2.Execute()
	if err == nil || !strings.Contains(err.Error(), "invalid --output") {
		t.Fatalf("expected invalid --output error, got: %v", err)
	}

	root3, _ := NewRootCommand()
	root3.SetArgs([]string{"investigate"})
	err = root3.Execute()
	if err == nil || !strings.Contains(err.Error(), "--active") {
		t.Fatalf("expected target or --active usage error, got: %v", err)
	}
}

func TestRootCommand_CompletionZsh(t *testing.T) {
	root, _ := NewRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"completion", "zsh"})
	if err := root.Execute(); err != nil {
		t.Fatalf("completion zsh failed: %v", err)
	}
	if !strings.Contains(out.String(), "compdef") {
		t.Fatal("expected zsh completion script containing compdef")
	}
}


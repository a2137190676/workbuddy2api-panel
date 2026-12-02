//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsManagedConfigKeepsDataPaths(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "local"))
	t.Setenv("APPDATA", filepath.Join(root, "roaming"))
	path := defaultConfigPath()
	if _, err := WriteDefault(path); err != nil {
		t.Fatal(err)
	}
	authDir := filepath.Join(filepath.Dir(path), "auths")
	if err := os.MkdirAll(authDir, 0o700); err != nil {
		t.Fatal(err)
	}
	account := filepath.Join(authDir, "workbuddy-existing.json")
	if err := os.WriteFile(account, []byte(`{"uid":"existing"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AuthDir != authDir || cfg.StateFile != filepath.Join(filepath.Dir(path), "data", "state.json") {
		t.Fatalf("managed data paths changed: auth=%q state=%q", cfg.AuthDir, cfg.StateFile)
	}
	if _, err := os.Stat(account); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(os.Getenv("APPDATA")); !os.IsNotExist(err) {
		t.Fatalf("loading config must not create roaming data: %v", err)
	}
}

func TestWindowsPortableConfigKeepsDataPaths(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("LOCALAPPDATA", filepath.Join(t.TempDir(), "local"))
	if _, err := WriteDefault("config.json"); err != nil {
		t.Fatal(err)
	}
	if got := defaultConfigPath(); got != "config.json" {
		t.Fatalf("portable config lost precedence: %q", got)
	}
	cfg, err := Load("config.json")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AuthDir != "./auths" || cfg.StateFile != "./data/state.json" {
		t.Fatalf("portable data paths changed: auth=%q state=%q", cfg.AuthDir, cfg.StateFile)
	}
}

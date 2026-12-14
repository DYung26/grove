package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func isolateGlobalConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GROVE_CONFIG", "")
	return home
}

func TestLoadProjectConfigIncludesSharedPathSettings(t *testing.T) {
	isolateGlobalConfig(t)
	root := t.TempDir()
	data := []byte(`{"dependency_dirs":["vendor"],"shared_paths":["config/local.json"],"exclude_shared_paths":[".env.test"]}`)
	if err := os.WriteFile(filepath.Join(root, ".grove.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProjectConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.SharedPaths, []string{"config/local.json"}) || !reflect.DeepEqual(got.ExcludeSharedPaths, []string{".env.test"}) {
		t.Fatalf("shared path config = (%v, %v)", got.SharedPaths, got.ExcludeSharedPaths)
	}
}

func TestLoadProjectConfigAppliesGlobalDefaultsWithoutRepoConfig(t *testing.T) {
	home := isolateGlobalConfig(t)
	globalDir := filepath.Join(home, ".grove")
	if err := os.MkdirAll(globalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	globalData := []byte(`{"shared_paths":["AGENTS.md","CLAUDE.md",".agents"],"dependency_dirs":["vendor"]}`)
	if err := os.WriteFile(filepath.Join(globalDir, "config.json"), globalData, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := LoadProjectConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.SharedPaths, []string{"AGENTS.md", "CLAUDE.md", ".agents"}) {
		t.Fatalf("SharedPaths = %v, want [AGENTS.md CLAUDE.md .agents]", got.SharedPaths)
	}
	if !reflect.DeepEqual(got.DependencyDirs, []string{"vendor"}) {
		t.Fatalf("DependencyDirs = %v, want [vendor]", got.DependencyDirs)
	}
}

func TestLoadProjectConfigGlobalLookupPrecedence(t *testing.T) {
	home := isolateGlobalConfig(t)
	xdgDir := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("XDG_CONFIG_HOME", xdgDir)

	xdgPath := filepath.Join(xdgDir, "grove", "config.json")
	if err := os.MkdirAll(filepath.Dir(xdgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(xdgPath, []byte(`{"shared_paths":["from-xdg"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := LoadProjectConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.SharedPaths, []string{"from-xdg"}) {
		t.Fatalf("XDG SharedPaths = %v, want [from-xdg]", got.SharedPaths)
	}

	homePath := filepath.Join(home, ".grove", "config.json")
	if err := os.MkdirAll(filepath.Dir(homePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(homePath, []byte(`{"shared_paths":["from-home"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err = LoadProjectConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.SharedPaths, []string{"from-home"}) {
		t.Fatalf("home SharedPaths = %v, want [from-home]", got.SharedPaths)
	}

	envPath := filepath.Join(t.TempDir(), "custom.json")
	if err := os.WriteFile(envPath, []byte(`{"shared_paths":["from-env"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GROVE_CONFIG", envPath)

	got, err = LoadProjectConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.SharedPaths, []string{"from-env"}) {
		t.Fatalf("env SharedPaths = %v, want [from-env]", got.SharedPaths)
	}
}

func TestLoadProjectConfigMergesGlobalAndRepo(t *testing.T) {
	home := isolateGlobalConfig(t)
	globalPath := filepath.Join(home, ".grove", "config.json")
	if err := os.MkdirAll(filepath.Dir(globalPath), 0o755); err != nil {
		t.Fatal(err)
	}
	globalData := []byte(`{
		"dependency_dirs": ["vendor", "cache"],
		"exclude_dependency_dirs": ["target"],
		"shared_paths": ["AGENTS.md", "CLAUDE.md", ".agents"],
		"exclude_shared_paths": [".env.local", ".env.test"]
	}`)
	if err := os.WriteFile(globalPath, globalData, 0o644); err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	repoData := []byte(`{
		"dependency_dirs": ["target", "extra"],
		"exclude_dependency_dirs": ["cache"],
		"shared_paths": [".env.local", "config/local.json"],
		"exclude_shared_paths": ["CLAUDE.md"]
	}`)
	if err := os.WriteFile(filepath.Join(root, ".grove.json"), repoData, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := LoadProjectConfig(root)
	if err != nil {
		t.Fatal(err)
	}

	wantShared := []string{"AGENTS.md", "CLAUDE.md", ".agents", ".env.local", "config/local.json"}
	if !reflect.DeepEqual(got.SharedPaths, wantShared) {
		t.Fatalf("SharedPaths = %v, want %v", got.SharedPaths, wantShared)
	}
	wantExcludeShared := []string{".env.test", "CLAUDE.md"}
	if !reflect.DeepEqual(got.ExcludeSharedPaths, wantExcludeShared) {
		t.Fatalf("ExcludeSharedPaths = %v, want %v", got.ExcludeSharedPaths, wantExcludeShared)
	}

	resolvedDeps := ResolveDependencyDirs([]string{"node_modules", "target"}, got)
	wantDeps := []string{"extra", "node_modules", "target", "vendor"}
	if !reflect.DeepEqual(resolvedDeps, wantDeps) {
		t.Fatalf("ResolveDependencyDirs = %v, want %v", resolvedDeps, wantDeps)
	}
}

func TestLoadProjectConfigReturnsGlobalParseError(t *testing.T) {
	home := isolateGlobalConfig(t)
	globalPath := filepath.Join(home, ".grove", "config.json")
	if err := os.MkdirAll(filepath.Dir(globalPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(globalPath, []byte(`{invalid`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadProjectConfig(t.TempDir())
	if err == nil {
		t.Fatal("expected parse error for malformed global config")
	}
	if !strings.Contains(err.Error(), globalPath) {
		t.Fatalf("error %q should mention global config path %q", err.Error(), globalPath)
	}
}

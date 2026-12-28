package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// ProjectConfig contains optional, hand-authored settings for Grove.
// It can be configured globally (~/.grove/config.json or
// $XDG_CONFIG_HOME/grove/config.json) and extended or overridden per
// repository in .grove.json.
type ProjectConfig struct {
	DependencyDirs         []string `json:"dependency_dirs,omitempty"`
	ExcludeDependencyDirs  []string `json:"exclude_dependency_dirs,omitempty"`
	SharedPaths            []string `json:"shared_paths,omitempty"`
	ExcludeSharedPaths     []string `json:"exclude_shared_paths,omitempty"`
	GlobalExcludeShared    []string `json:"-"`
	RepoSharedPaths        []string `json:"-"`
	RepoExcludeSharedPaths []string `json:"-"`
}

// LoadProjectConfig loads the effective config for repoRoot by merging the
// global Grove config (if present) with the repository's .grove.json (if
// present). Per-repository settings extend or override global defaults.
func LoadProjectConfig(repoRoot string) (ProjectConfig, error) {
	globalCfg, err := LoadGlobalConfig()
	if err != nil {
		return ProjectConfig{}, err
	}

	repoCfg, err := loadConfigFile(projectConfigPath(repoRoot))
	if err != nil {
		return ProjectConfig{}, err
	}

	return MergeProjectConfigs(globalCfg, repoCfg), nil
}

// LoadGlobalConfig loads the user-wide Grove config file if one exists.
// Lookup order:
//  1. $GROVE_CONFIG (when set and non-empty)
//  2. ~/.grove/config.json
//  3. $XDG_CONFIG_HOME/grove/config.json (or ~/.config/grove/config.json)
func LoadGlobalConfig() (ProjectConfig, error) {
	path := resolveGlobalConfigPath()
	if path == "" {
		return ProjectConfig{}, nil
	}
	return loadConfigFile(path)
}

// MergeProjectConfigs combines a base (global) config with an override
// (per-repo) config. Additions are unioned; per-repo additions cancel matching
// global exclusions, while per-repo exclusions still apply to everything.
func MergeProjectConfigs(base, override ProjectConfig) ProjectConfig {
	return ProjectConfig{
		DependencyDirs:         mergeUnique(base.DependencyDirs, override.DependencyDirs),
		ExcludeDependencyDirs:  mergeExcludes(base.ExcludeDependencyDirs, override.DependencyDirs, override.ExcludeDependencyDirs),
		SharedPaths:            mergeUnique(base.SharedPaths, override.SharedPaths),
		ExcludeSharedPaths:     mergeExcludes(base.ExcludeSharedPaths, override.SharedPaths, override.ExcludeSharedPaths),
		GlobalExcludeShared:    mergeUnique(nil, base.ExcludeSharedPaths),
		RepoSharedPaths:        mergeUnique(nil, override.SharedPaths),
		RepoExcludeSharedPaths: mergeUnique(nil, override.ExcludeSharedPaths),
	}
}

func loadConfigFile(path string) (ProjectConfig, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ProjectConfig{}, nil
	}
	if err != nil {
		return ProjectConfig{}, err
	}

	var cfg ProjectConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ProjectConfig{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

func resolveGlobalConfigPath() string {
	if explicit := os.Getenv("GROVE_CONFIG"); explicit != "" {
		return explicit
	}

	candidates := globalConfigCandidates()
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func globalConfigCandidates() []string {
	var candidates []string
	home, homeErr := os.UserHomeDir()
	if homeErr == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".grove", "config.json"))
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		candidates = append(candidates, filepath.Join(xdg, "grove", "config.json"))
	} else if homeErr == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".config", "grove", "config.json"))
	}
	return candidates
}

func mergeUnique(base, extra []string) []string {
	if len(base) == 0 && len(extra) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(base)+len(extra))
	out := make([]string, 0, len(base)+len(extra))
	for _, item := range base {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	for _, item := range extra {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

func mergeExcludes(baseExcludes, overrideIncludes, overrideExcludes []string) []string {
	if len(baseExcludes) == 0 && len(overrideExcludes) == 0 {
		return nil
	}
	reIncluded := make(map[string]bool, len(overrideIncludes))
	for _, item := range overrideIncludes {
		reIncluded[item] = true
	}
	seen := make(map[string]bool, len(baseExcludes)+len(overrideExcludes))
	out := make([]string, 0, len(baseExcludes)+len(overrideExcludes))
	for _, item := range baseExcludes {
		if reIncluded[item] || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	for _, item := range overrideExcludes {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ResolveDependencyDirs merges Grove's built-in defaults with a project's
// overrides: additions are unioned in, exclusions are removed even if
// they came from the built-in list. Result is sorted for stable output.
func ResolveDependencyDirs(builtin []string, cfg ProjectConfig) []string {
	included := make(map[string]bool)
	for _, dir := range builtin {
		included[dir] = true
	}
	for _, dir := range cfg.DependencyDirs {
		included[dir] = true
	}
	for _, dir := range cfg.ExcludeDependencyDirs {
		delete(included, dir)
	}

	dirs := make([]string, 0, len(included))
	for dir := range included {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	return dirs
}

func projectConfigPath(repoRoot string) string {
	return filepath.Join(repoRoot, ".grove.json")
}

package plugin

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func PluginDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "specit", "plugins")
	}
	return filepath.Join(home, ".config", "specit", "plugins")
}

func Install(repoURL string) error {
	repoURL = strings.TrimSpace(repoURL)
	if repoURL == "" {
		return fmt.Errorf("repo URL is required")
	}

	root := PluginDir()
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create plugin dir: %w", err)
	}

	name := pluginNameFromRepoURL(repoURL)
	if name == "" {
		return fmt.Errorf("unable to determine plugin name from URL %q", repoURL)
	}

	destDir := filepath.Join(root, name)
	if _, err := os.Stat(destDir); err == nil {
		return fmt.Errorf("plugin %q is already installed", name)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check plugin path: %w", err)
	}

	cmd := exec.Command("git", "clone", repoURL, destDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git clone failed: %w: %s", err, strings.TrimSpace(string(out)))
	}

	return nil
}

func Remove(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("plugin name is required")
	}

	path := filepath.Join(PluginDir(), name)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("plugin %q is not installed", name)
	}

	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove plugin %q: %w", name, err)
	}

	return nil
}

func List() ([]InstalledPlugin, error) {
	root := PluginDir()
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return []InstalledPlugin{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read plugin dir: %w", err)
	}

	plugs := make([]InstalledPlugin, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		installDir := filepath.Join(root, entry.Name())
		manifestPath := filepath.Join(installDir, "manifest.yaml")
		data, readErr := os.ReadFile(manifestPath)
		if readErr != nil {
			continue
		}

		var manifest Manifest
		if unmarshalErr := yaml.Unmarshal(data, &manifest); unmarshalErr != nil {
			continue
		}

		if strings.TrimSpace(manifest.Name) == "" {
			manifest.Name = entry.Name()
		}

		binaryPath := ""
		if manifest.Binary != "" {
			binaryPath = filepath.Join(installDir, manifest.Binary)
		}

		plugs = append(plugs, InstalledPlugin{
			Manifest:   manifest,
			InstallDir: installDir,
			BinaryPath: binaryPath,
		})
	}

	return plugs, nil
}

func pluginNameFromRepoURL(repoURL string) string {
	base := strings.TrimSpace(repoURL)
	base = strings.TrimSuffix(base, "/")
	base = filepath.Base(base)
	base = strings.TrimSuffix(base, ".git")
	return strings.TrimSpace(base)
}

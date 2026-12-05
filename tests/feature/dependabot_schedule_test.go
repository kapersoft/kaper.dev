package feature_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.laravel.com/config"
	"go.yaml.in/yaml/v3"
)

type dependabotConfig struct {
	Version int `yaml:"version"`
	Updates []struct {
		PackageEcosystem string `yaml:"package-ecosystem"`
		Schedule         struct {
			Interval string `yaml:"interval"`
			Day      string `yaml:"day"`
		} `yaml:"schedule"`
	} `yaml:"updates"`
}

func TestDependabotVersionUpdatesRunDaily(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(config.Root(), ".github", "dependabot.yml"))
	if err != nil {
		t.Fatalf("read .github/dependabot.yml: %v", err)
	}

	var cfg dependabotConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parse .github/dependabot.yml: %v", err)
	}

	if cfg.Version != 2 {
		t.Errorf("version = %d, want 2", cfg.Version)
	}

	var ecosystems []string
	for _, update := range cfg.Updates {
		if update.Schedule.Interval != "daily" {
			t.Errorf("ecosystem %q schedule.interval = %q, want %q", update.PackageEcosystem, update.Schedule.Interval, "daily")
		}
		if update.Schedule.Day != "" {
			t.Errorf("ecosystem %q schedule.day = %q, want empty", update.PackageEcosystem, update.Schedule.Day)
		}
		ecosystems = append(ecosystems, update.PackageEcosystem)
	}

	slices.Sort(ecosystems)
	want := []string{"github-actions", "gomod"}
	if !slices.Equal(ecosystems, want) {
		t.Errorf("ecosystems = %v, want %v", ecosystems, want)
	}
}

func TestWeeklyDeploymentWorkflowIsNotPresent(t *testing.T) {
	path := filepath.Join(config.Root(), ".github", "workflows", "weekly-deployment.yml")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected %s not to exist", path)
	}
}

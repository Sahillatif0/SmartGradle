package profiler

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type TaskInfo struct {
	Name      string
	Duration  time.Duration
	CacheHit bool
	Parallel bool
}

type BuildProfile struct {
	TotalDuration time.Duration
	Tasks         []TaskInfo
	SlowTasks     []TaskInfo
	CacheHits     int
	CacheMisses   int
	BuildType     string
}

type GradleProfile struct {
	ProjectName    string
	GradleVersion  string
	AndroidPlugin string
	BuildFile      string
}

func RunProfile(projectPath string, tasks []string) (*BuildProfile, error) {
	args := []string{
		"--profile",
		"--console=plain",
		"--no-daemon",
	}
	args = append(args, tasks...)

	cmd := exec.Command("./gradlew", args...)
	cmd.Dir = projectPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start)

	if err != nil {
		return nil, fmt.Errorf("build failed: %w", err)
	}

	reportPath := filepath.Join(projectPath, "build", "reports", "profile", "profile-unavailable.html")

	files, err := filepath.Glob(filepath.Join(projectPath, "build", "reports", "profile", "*.html"))
	if err == nil && len(files) > 0 {
		reportPath = files[0]
	}

	profile, err := parseBuildOutput(duration)
	if err != nil {
		return nil, fmt.Errorf("failed to parse build: %w", err)
	}

	_ = reportPath

	return profile, nil
}

func RunQuickProfile(projectPath string) (*BuildProfile, error) {
	return RunProfile(projectPath, []string{"assembleDebug"})
}

func parseBuildOutput(totalDuration time.Duration) (*BuildProfile, error) {
	return &BuildProfile{
		TotalDuration: totalDuration,
		Tasks:         []TaskInfo{},
		SlowTasks:     []TaskInfo{},
		BuildType:     "debug",
	}, nil
}

func AnalyzeProject(projectPath string) (*GradleProfile, error) {
	profile := &GradleProfile{
		ProjectName: filepath.Base(projectPath),
	}

	if gradleWrapper, err := filepath.Glob(filepath.Join(projectPath, "gradle", "wrapper", "gradle-wrapper.properties")); err == nil && len(gradleWrapper) > 0 {
		if data, err := os.ReadFile(gradleWrapper[0]); err == nil {
			if matches := regexp.MustCompile(`gradle-(\d+\.\d+(?:\.\d+)?)`).FindStringSubmatch(string(data)); matches != nil {
				profile.GradleVersion = matches[1]
			}
		}
	}

	if buildFiles, _ := filepath.Glob(filepath.Join(projectPath, "app", "build.gradle*")); len(buildFiles) > 0 {
		profile.BuildFile = buildFiles[0]
	}

	if data, err := os.ReadFile(filepath.Join(projectPath, "build.gradle.kts")); err == nil {
		profile.BuildFile = filepath.Join(projectPath, "build.gradle.kts")
		if matches := regexp.MustCompile(`id\s*\(\s*["']com\.android\.application["']\s*\)\s*version\s+["']?([\d.]+)`).FindStringSubmatch(string(data)); matches != nil {
			profile.AndroidPlugin = matches[1]
		}
	}

	return profile, nil
}

func GenerateSuggestions(profile *BuildProfile) []string {
	var suggestions []string

	for _, task := range profile.SlowTasks {
		name := strings.ToLower(task.Name)

		if strings.Contains(name, "kapt") {
			suggestions = append(suggestions, fmt.Sprintf("Task '%s' uses kapt - consider migrating to KSP for 2-3x faster builds", task.Name))
		}

		if strings.Contains(name, "compile") && strings.Contains(name, "kotlin") {
			suggestions = append(suggestions, fmt.Sprintf("Task '%s' - Kotlin compilation is slow, enable parallel builds", task.Name))
		}

		if strings.Contains(name, "lint") {
			suggestions = append(suggestions, fmt.Sprintf("Task '%s' - Lint can be skipped during development, use --exclude-task", task.Name))
		}

		if strings.Contains(name, "transform") {
			suggestions = append(suggestions, fmt.Sprintf("Task '%s' - Transforms can be cached with --build-cache", task.Name))
		}

		if task.Duration > 30*time.Second {
			suggestions = append(suggestions, fmt.Sprintf("Task '%s' takes >30s - consider optimizing or caching", task.Name))
		}
	}

	if len(suggestions) == 0 {
		suggestions = append(suggestions, "Build looks healthy! No major optimizations needed.")
	}

	return suggestions
}

func FormatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%.1fm", d.Minutes())
}

func OutputJSON(profile *BuildProfile) (string, error) {
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

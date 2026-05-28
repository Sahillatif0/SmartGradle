package cmd

import (
	"fmt"
	"os"

	"github.com/smartgradle/cli/internal/profiler"
	"github.com/spf13/cobra"
)

var profileCmd = &cobra.Command{
	Use:   "profile [path]",
	Short: "Profile a Gradle build and analyze performance",
	Args:  cobra.RangeArgs(0, 1),
	RunE:  runProfile,
}

var profileQuickCmd = &cobra.Command{
	Use:   "quick [path]",
	Short: "Quick profile with assembleDebug",
	Args:  cobra.RangeArgs(0, 1),
	RunE:  runQuickProfile,
}

func runProfile(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	tasks, _ := cmd.Flags().GetStringArray("tasks")
	if len(tasks) == 0 {
		tasks = []string{"assembleDebug"}
	}

	fmt.Printf("📊 Profiling Gradle build in: %s\n", path)
	fmt.Printf("Tasks: %v\n\n", tasks)

	profile, err := profiler.RunProfile(path, tasks)
	if err != nil {
		return fmt.Errorf("profile failed: %w", err)
	}

	projectInfo, _ := profiler.AnalyzeProject(path)
	displayProfile(profile, projectInfo)

	return nil
}

func runQuickProfile(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	fmt.Printf("🔍 Quick profiling: %s\n\n", path)

	profile, err := profiler.RunQuickProfile(path)
	if err != nil {
		return fmt.Errorf("profile failed: %w", err)
	}

	projectInfo, _ := profiler.AnalyzeProject(path)
	displayProfile(profile, projectInfo)

	return nil
}

func displayProfile(profile *profiler.BuildProfile, project *profiler.GradleProfile) {
	fmt.Println("┌─────────────────────────────────────────────────────────────────┐")
	fmt.Println("│                      BUILD PROFILE RESULTS                        │")
	fmt.Println("└─────────────────────────────────────────────────────────────────┘")
	fmt.Println()

	if project != nil {
		fmt.Printf("  Project:      %s\n", project.ProjectName)
		if project.GradleVersion != "" {
			fmt.Printf("  Gradle:      %s\n", project.GradleVersion)
		}
		if project.AndroidPlugin != "" {
			fmt.Printf("  AGP:         %s\n", project.AndroidPlugin)
		}
	}

	fmt.Printf("  Build Type:  %s\n", profile.BuildType)
	fmt.Printf("  Total Time:  %s\n", profiler.FormatDuration(profile.TotalDuration))
	fmt.Println()
	fmt.Println("─────────────────────────────────────────────────────────────────")
	fmt.Println("  TOP SLOW TASKS")
	fmt.Println("─────────────────────────────────────────────────────────────────")

	if len(profile.SlowTasks) == 0 {
		fmt.Println("  (Run a build first to see task breakdown)")
	} else {
		for i, task := range profile.SlowTasks {
			if i >= 10 {
				break
			}
			fmt.Printf("  %d. %s\n", i+1, task.Name)
			fmt.Printf("     Duration: %s\n", profiler.FormatDuration(task.Duration))
			if task.CacheHit {
				fmt.Printf("     Cache:    ✓ HIT\n")
			}
		}
	}

	fmt.Println()
	fmt.Println("─────────────────────────────────────────────────────────────────")
	fmt.Println("  SUGGESTIONS")
	fmt.Println("─────────────────────────────────────────────────────────────────")

	suggestions := profiler.GenerateSuggestions(profile)
	for _, suggestion := range suggestions {
		fmt.Printf("  • %s\n", suggestion)
	}

	fmt.Println()
}

func init() {
	profileCmd.Flags().StringArrayP("tasks", "t", []string{}, "Tasks to profile")
	profileCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(profileCmd)
	rootCmd.AddCommand(profileQuickCmd)
}

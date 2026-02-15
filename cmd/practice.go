package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"contestinator/codeforces"
	"contestinator/config"
	"contestinator/internal/tui"

	"github.com/atrox/haikunatorgo/v2"
	"github.com/spf13/cobra"
)

var practiceCmd = &cobra.Command{
	Use:   "practice",
	Short: "Start a practice session",
	Long:  `Start a Codeforces practice session with random problems and timer.`,
	Run:   runPractice,
}

var ratingRange string
var timeMinutes int
var problemCount int

func init() {
	rootCmd.AddCommand(practiceCmd)
	practiceCmd.Flags().StringVar(&ratingRange, "rating", "", "Rating range (e.g., 800-1200)")
	practiceCmd.Flags().IntVar(&timeMinutes, "time", 60, "Practice time in minutes")
	practiceCmd.Flags().IntVarP(&problemCount, "problems", "n", 5, "Number of problems to select")
	practiceCmd.MarkFlagRequired("rating")
}

func runPractice(cmd *cobra.Command, args []string) {
	username := config.GetUsername()
	if username == "" {
		fmt.Fprintln(os.Stderr, "Error: Username not set. Run: contestinator config --username <handle>")
		os.Exit(1)
	}

	basePath := config.GetBasePath()
	if basePath == "" {
		fmt.Fprintln(os.Stderr, "Error: Base path not set. Run: contestinator config --base-path <path>")
		os.Exit(1)
	}

	minRating, maxRating, err := parseRatingRange(ratingRange)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	cf := codeforces.NewClient()
	problems, err := cf.GetRandomProblems(minRating, maxRating, problemCount)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error fetching problems:", err)
		os.Exit(1)
	}

	contestName := haikunator.New().Haikunate()
	folderPath := createContestFolder(basePath, contestName, problems)

	fmt.Printf("Contest: %s\n", contestName)
	fmt.Printf("Contest folder: %s\n", folderPath)
	fmt.Printf("Problems:\n")
	for i, p := range problems {
		fmt.Printf("  %d. %s (%d) - %s\n", i+1, p.Name, p.Rating, cf.GetProblemURL(p))
	}

	openBrowser(problems)

	fmt.Printf("\nTime: %d minutes\n", timeMinutes)
	fmt.Println("Starting TUI...")

	if err := tui.Run(contestName, problems, username, timeMinutes); err != nil {
		fmt.Fprintln(os.Stderr, "Error running TUI:", err)
		os.Exit(1)
	}
}

func parseRatingRange(r string) (int, int, error) {
	parts := strings.Split(r, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid rating range format. Use: min-max (e.g., 800-1200)")
	}

	min, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid minimum rating: %w", err)
	}

	max, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid maximum rating: %w", err)
	}

	if min > max {
		return 0, 0, fmt.Errorf("minimum rating cannot be greater than maximum rating")
	}

	return min, max, nil
}

func createContestFolder(basePath, contestName string, problems []codeforces.Problem) string {
	folderPath := basePath + "/" + contestName

	if err := os.MkdirAll(folderPath, 0755); err != nil {
		fmt.Fprintln(os.Stderr, "Error creating contest folder:", err)
		os.Exit(1)
	}

	for _, p := range problems {
		problemFolder := folderPath + "/" + sanitizeFolderName(p.Name)
		if err := os.MkdirAll(problemFolder, 0755); err != nil {
			fmt.Fprintln(os.Stderr, "Error creating problem folder:", err)
			continue
		}

		createSolutionFile(problemFolder, p)
		createInputFile(problemFolder)
	}

	return folderPath
}

func sanitizeFolderName(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	return name
}

func createSolutionFile(folder string, problem codeforces.Problem) {
	template := fmt.Sprintf(`#include <bits/stdc++.h>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    
    freopen("input.txt", "r", stdin);
    
    return 0;
}
`)

	if err := os.WriteFile(folder+"/solution.cpp", []byte(template), 0644); err != nil {
		fmt.Fprintln(os.Stderr, "Error writing solution file:", err)
	}
}

func createInputFile(folder string) {
	if err := os.WriteFile(folder+"/input.txt", []byte(""), 0644); err != nil {
		fmt.Fprintln(os.Stderr, "Error writing input file:", err)
	}
}

func openBrowser(problems []codeforces.Problem) {
	if len(problems) == 0 {
		return
	}

	urls := make([]string, len(problems))
	for i, p := range problems {
		urls[i] = codeforces.NewClient().GetProblemURL(p)
	}

	if len(urls) == 1 {
		cmd := exec.Command("xdg-open", urls[0])
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Start()
		fmt.Println("\n✓ Opened problem in browser")
		return
	}

	for _, url := range urls {
		cmd := exec.Command("xdg-open", url)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			continue
		}
		time.Sleep(200 * time.Millisecond)
	}

	fmt.Println("\n✓ Opened all problems in browser tabs")
}

package codeforces

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type Problem struct {
	ContestID   int      `json:"contestId"`
	Index       string   `json:"index"`
	Name        string   `json:"name"`
	Rating      int      `json:"rating"`
	Tags        []string `json:"tags"`
	Points      float64  `json:"points,omitempty"`
	SolvedCount int      `json:"solvedCount,omitempty"`
}

type ProblemsetProblemsResponse struct {
	Status string     `json:"status"`
	Result ProblemSet `json:"result"`
}

type ProblemSet struct {
	Problems     []Problem     `json:"problems"`
	ProblemStats []ProblemStat `json:"problemStatistics"`
}

type ProblemStat struct {
	ContestID   int    `json:"contestId"`
	Index       string `json:"index"`
	SolvedCount int    `json:"solvedCount"`
}

type Submission struct {
	ID                  int        `json:"id"`
	ContestID           int        `json:"contestId"`
	Problem             ProblemMin `json:"problem"`
	Author              Author     `json:"author"`
	ProgrammingLanguage string     `json:"programmingLanguage"`
	Verdict             string     `json:"verdict"`
	Testset             string     `json:"testset"`
	TimeConsumed        int        `json:"timeConsumed"`
	MemoryConsumed      int        `json:"memoryConsumed"`
}

type ProblemMin struct {
	ContestID int    `json:"contestId"`
	Index     string `json:"index"`
	Name      string `json:"name"`
	Rating    int    `json:"rating"`
}

type Author struct {
	Members         []Member `json:"members"`
	ParticipantType string   `json:"participantType"`
}

type Member struct {
	Handle string `json:"handle"`
}

type UserStatusResponse struct {
	Status string       `json:"status"`
	Result []Submission `json:"result"`
}

type CFClient struct {
	client *http.Client
}

func NewClient() *CFClient {
	return &CFClient{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *CFClient) FetchProblems() ([]Problem, error) {
	url := "https://codeforces.com/api/problemset.problems"
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch problems: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result ProblemsetProblemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Status != "OK" {
		return nil, fmt.Errorf("API returned error status: %s", result.Status)
	}

	return result.Result.Problems, nil
}

func (c *CFClient) GetProblemsByRating(minRating, maxRating int) ([]Problem, error) {
	problems, err := c.FetchProblems()
	if err != nil {
		return nil, err
	}

	var filtered []Problem
	for _, p := range problems {
		if p.Rating >= minRating && p.Rating <= maxRating && p.Rating > 0 {
			filtered = append(filtered, p)
		}
	}

	if len(filtered) == 0 {
		filtered = problems
	}

	return filtered, nil
}

func (c *CFClient) GetRandomProblems(minRating, maxRating, count int) ([]Problem, error) {
	problems, err := c.GetProblemsByRating(minRating, maxRating)
	if err != nil {
		return nil, err
	}

	if len(problems) == 0 {
		return nil, fmt.Errorf("no problems found in rating range %d-%d", minRating, maxRating)
	}

	if len(problems) <= count {
		return problems, nil
	}

	rand.Shuffle(len(problems), func(i, j int) {
		problems[i], problems[j] = problems[j], problems[i]
	})

	return problems[:count], nil
}

func (c *CFClient) GetUserSubmissions(username string) ([]Submission, error) {
	url := fmt.Sprintf("https://codeforces.com/api/user.status?handle=%s&from=1&count=100", username)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch submissions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result UserStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Status != "OK" {
		return nil, fmt.Errorf("API returned error status: %s", result.Status)
	}

	return result.Result, nil
}

func (c *CFClient) GetProblemURL(problem Problem) string {
	return fmt.Sprintf("https://codeforces.com/problemset/problem/%d/%s", problem.ContestID, problem.Index)
}

package gitutils

import (
	"fmt"
	"os/exec"
	"strings"
)

type Commit struct {
	Author string
	Date   string
	Hash   string
}

func GetCommit(repoPath string) ([]Commit, error) {
	// Check if the path is a git repository
	checkCmd := exec.Command("git", "-C", repoPath, "rev-parse", "--git-dir")
	if err := checkCmd.Run(); err != nil {
		return nil, fmt.Errorf("path '%s' is not a git repository: %v", repoPath, err)
	}

	cmd := exec.Command("git", "-C", repoPath, "log", "--pretty=format:%H|%an|%ad", "--date=short")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(out), "\n")
	var commits []Commit

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")

		if len(parts) == 3 {
			commits = append(commits, Commit{Hash: parts[0], Author: parts[1], Date: parts[2]})
		}
	}
	return commits, nil
}

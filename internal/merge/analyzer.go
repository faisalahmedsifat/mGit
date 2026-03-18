package merge

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/faisalahmedsifat/mgit/internal/repo"
)

// Hunk represents a contiguous block of changes in a file.
type Hunk struct {
	Agent     string
	File      string
	StartLine int
	EndLine   int
}

// FileAnalysis represents the merge state of a single file.
type FileAnalysis struct {
	Path  string
	Tier  int
	Hunks []Hunk
}

var hunkHeaderRegex = regexp.MustCompile(`^@@ -(\d+),?(\d*) \+(\d+),?(\d*) @@`)

// Analyze returns a list of FileAnalysis for the given agents relative to a base branch.
func Analyze(r *repo.MGitRepo, agents []string, baseBranch string) ([]FileAnalysis, error) {
	// Map of file path to its analysis
	analysisMap := make(map[string]*FileAnalysis)

	// For each agent, compute hunks relative to base
	for _, agentName := range agents {
		agentHeadRef := fmt.Sprintf("refs/agents/%s/heads/main", agentName)

		// Use git diff <base> <agent> --unified=0
		cmd := exec.Command("git", "diff", baseBranch, agentHeadRef, "--unified=0")
		cmd.Dir = r.Root
		out, err := cmd.CombinedOutput()
		if err != nil {
			// It might fail if branch doesn't exist, try master
			if baseBranch == "main" {
				cmd = exec.Command("git", "diff", "master", agentHeadRef, "--unified=0")
				cmd.Dir = r.Root
				out, err = cmd.CombinedOutput()
			}
			if err != nil {
				continue // Skip this agent if diff fails
			}
		}

		currentFile := ""
		scanner := bufio.NewScanner(bytes.NewReader(out))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "+++ b/") {
				currentFile = line[6:]
				continue
			}

			if currentFile == "" {
				continue
			}

			matches := hunkHeaderRegex.FindStringSubmatch(line)
			if len(matches) > 0 {
				// We care about the range in the BASE file to detect if two agents hit the same spot
				// matches[1] is start, matches[2] is length in original file
				start, _ := strconv.Atoi(matches[1])
				length := 1
				if matches[2] != "" {
					length, _ = strconv.Atoi(matches[2])
				}

				fa, ok := analysisMap[currentFile]
				if !ok {
					fa = &FileAnalysis{Path: currentFile, Tier: 1}
					analysisMap[currentFile] = fa
				}

				fa.Hunks = append(fa.Hunks, Hunk{
					Agent:     agentName,
					File:      currentFile,
					StartLine: start,
					EndLine:   start + length, // Exclusive end
				})
			}
		}
	}

	// Classify Tiers based on overlaps
	var results []FileAnalysis
	for _, fa := range analysisMap {
		if hasOverlap(fa.Hunks) {
			fa.Tier = 3 // Default to Tier 3 if overlaps exist

			// Potential Tier 2 if JSON/YAML
			ext := filepath.Ext(fa.Path)
			if ext == ".json" || ext == ".yaml" || ext == ".yml" {
				fa.Tier = 2
			}
		}
		results = append(results, *fa)
	}

	return results, nil
}

func hasOverlap(hunks []Hunk) bool {
	if len(hunks) < 2 {
		return false
	}

	for i := 0; i < len(hunks); i++ {
		for j := i + 1; j < len(hunks); j++ {
			hA := hunks[i]
			hB := hunks[j]

			// Skip if same agent
			if hA.Agent == hB.Agent {
				continue
			}

			// Overlap test: !(hA.End <= hB.Start || hB.End <= hA.Start)
			if !(hA.EndLine <= hB.StartLine || hB.EndLine <= hA.StartLine) {
				return true
			}
		}
	}
	return false
}

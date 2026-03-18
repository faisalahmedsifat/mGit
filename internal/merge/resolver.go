package merge

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/faisalahmedsifat/mgit/internal/errors"
	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/repo"
)

// ResolveResult holds the outcome of a resolution attempt.
type ResolveResult struct {
	Path      string
	Tier      int
	Applied   bool
	Conflicts []meta.ConflictMetadata
}

// Apply attempts to apply the changes from the analysis to the repository.
func Apply(r *repo.MGitRepo, analysis []FileAnalysis, targetBranch string) ([]ResolveResult, error) {
	var results []ResolveResult

	for _, fa := range analysis {
		result := ResolveResult{Path: fa.Path, Tier: fa.Tier}

		switch fa.Tier {
		case 1, 3:
			// Tier 1 and 3 both use git merge-file.
			// Tier 1 succeeds silently, Tier 3 succeeds with exit code 1 (conflicts).
			conflicts, err := applyThreeWay(r, fa, targetBranch)
			if err != nil {
				return nil, err
			}
			result.Conflicts = conflicts
			result.Applied = (len(conflicts) == 0)

		case 2:
			// Tier 2: Structured merge (JSON/YAML)
			applied, conflicts, err := applyTier2(r, fa, targetBranch)
			if err != nil {
				return nil, err
			}
			result.Applied = applied
			result.Conflicts = conflicts
		}

		results = append(results, result)
	}

	return results, nil
}

func applyThreeWay(r *repo.MGitRepo, fa FileAnalysis, targetBranch string) ([]meta.ConflictMetadata, error) {
	// 1. Get base version
	basePath := filepath.Join(r.Root, fa.Path)
	baseData, err := os.ReadFile(basePath)
	if err != nil {
		// If file doesn't exist in base (Master), create empty
		baseData = []byte("")
	}

	// Work in separate temp files for merge-file
	tempDir, _ := os.MkdirTemp("", "mgit-merge-*")
	defer os.RemoveAll(tempDir)

	currentFile := filepath.Join(tempDir, "current")
	baseFile := filepath.Join(tempDir, "base")

	if err := os.WriteFile(currentFile, baseData, 0644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(baseFile, baseData, 0644); err != nil {
		return nil, err
	}

	var conflicts []meta.ConflictMetadata

	// 2. Iteratively merge each agent
	for _, hunk := range fa.Hunks {
		agentHeadRef := fmt.Sprintf("refs/agents/%s/heads/main", hunk.Agent)
		otherFile := filepath.Join(tempDir, "other-"+hunk.Agent)

		// Get agent's version of the file
		cmdShow := exec.Command("git", "show", agentHeadRef+":"+fa.Path)
		cmdShow.Dir = r.Root
		agentData, err := cmdShow.Output()
		if err != nil {
			continue // Skip if agent doesn't have the file
		}
		if err := os.WriteFile(otherFile, agentData, 0644); err != nil {
			return nil, err
		}

		// git merge-file <current> <base> <other>
		// Use intuitive labels
		cmdMerge := exec.Command("git", "merge-file", "-L", "merged", "-L", "base", "-L", hunk.Agent, currentFile, baseFile, otherFile)
		cmdMerge.Dir = r.Root

		// git merge-file returns 0 on success, 1 on conflict, -ve on error
		if out, err := cmdMerge.CombinedOutput(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
				// CONFLICT found
				cfl := meta.ConflictMetadata{
					ID:        meta.GenerateConflictID(fa.Path, []string{hunk.Agent}),
					File:      fa.Path,
					Agents:    []string{hunk.Agent},
					Tier:      meta.ConflictTier(fa.Tier),
					Status:    meta.StatusUnresolved,
					CreatedAt: time.Now(),
				}
				conflicts = append(conflicts, cfl)
				// Save conflict metadata
				if err := meta.SaveConflict(r.MetaDir, cfl); err != nil {
					return nil, err
				}
			} else {
				return nil, &errors.InternalError{Message: fmt.Sprintf("git merge-file failed: %s", string(out)), Cause: err}
			}
		}
	}

	// 3. Write final version back to worktree (this will have markers if conflicted)
	finalData, _ := os.ReadFile(currentFile)
	if err := os.WriteFile(basePath, finalData, 0644); err != nil {
		return nil, err
	}

	return conflicts, nil
}

func applyTier2(r *repo.MGitRepo, fa FileAnalysis, targetBranch string) (bool, []meta.ConflictMetadata, error) {
	// 1. Load base version
	basePath := filepath.Join(r.Root, fa.Path)
	baseData, err := os.ReadFile(basePath)
	if err != nil {
		baseData = []byte("")
	}

	// 2. Load agent versions
	agentVersions := make(map[string][]byte)
	for _, hunk := range fa.Hunks {
		if _, ok := agentVersions[hunk.Agent]; ok {
			continue
		}
		agentHeadRef := fmt.Sprintf("refs/agents/%s/heads/main", hunk.Agent)
		cmdShow := exec.Command("git", "show", agentHeadRef+":"+fa.Path)
		cmdShow.Dir = r.Root
		agentData, err := cmdShow.Output()
		if err == nil {
			agentVersions[hunk.Agent] = agentData
		}
	}

	// 3. Perform JSON merge
	mergedData, conflicts, err := MergeJSON(baseData, agentVersions)
	if err != nil {
		return false, nil, err
	}

	// 4. Save conflicts and write file
	for i := range conflicts {
		conflicts[i].File = fa.Path
		if err := meta.SaveConflict(r.MetaDir, conflicts[i]); err != nil {
			return false, nil, err
		}
	}

	if err := os.WriteFile(basePath, mergedData, 0644); err != nil {
		return false, nil, err
	}

	return len(conflicts) == 0, conflicts, nil
}

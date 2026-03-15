package repo

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/faisal/magit/internal/errors"
	"github.com/go-git/go-git/v5"
)

// MAGitRepo represents a MAGit repository.
type MAGitRepo struct {
	Root    string          // absolute path to repo root (where .git lives)
	MetaDir string          // absolute path to .magit/
	GitRepo *git.Repository // go-git repo handle
}

// Open walks up from cwd until it finds a directory containing both .git/ and .magit/.
func Open() (*MAGitRepo, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, &errors.InternalError{Message: "failed to get current working directory", Cause: err}
	}

	curr := cwd
	for {
		gitPath := filepath.Join(curr, ".git")
		magitPath := filepath.Join(curr, ".magit")

		_, gitErr := os.Stat(gitPath)
		_, magitErr := os.Stat(magitPath)

		if gitErr == nil && magitErr == nil {
			r, err := git.PlainOpen(curr)
			if err != nil {
				return nil, &errors.InternalError{Message: "failed to open git repository", Cause: err}
			}
			return &MAGitRepo{
				Root:    curr,
				MetaDir: magitPath,
				GitRepo: r,
			}, nil
		}

		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}

	return nil, &errors.UserError{Message: "not a magit repository (or any parent up to root)"}
}

// Init creates .git (via go-git) and .magit/ scaffold at the given path.
func Init(path string) (*MAGitRepo, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, &errors.InternalError{Message: "failed to get absolute path", Cause: err}
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(absPath, 0755); err != nil {
		return nil, &errors.InternalError{Message: "failed to create directory", Cause: err}
	}

	// Check if already a git repo
	var r *git.Repository
	gitPath := filepath.Join(absPath, ".git")
	if _, err := os.Stat(gitPath); os.IsNotExist(err) {
		r, err = git.PlainInit(absPath, false)
		if err != nil {
			return nil, &errors.InternalError{Message: "failed to initialize git repository", Cause: err}
		}
	} else {
		r, err = git.PlainOpen(absPath)
		if err != nil {
			return nil, &errors.InternalError{Message: "failed to open existing git repository", Cause: err}
		}
	}

	// Create .magit directory
	metaDir := filepath.Join(absPath, ".magit")
	if err := os.MkdirAll(metaDir, 0755); err != nil {
		return nil, &errors.InternalError{Message: "failed to create .magit directory", Cause: err}
	}

	// Create subdirectories
	subdirs := []string{"indexes", "conflicts"}
	for _, subdir := range subdirs {
		if err := os.MkdirAll(filepath.Join(metaDir, subdir), 0755); err != nil {
			return nil, &errors.InternalError{Message: fmt.Sprintf("failed to create .magit/%s directory", subdir), Cause: err}
		}
	}

	return &MAGitRepo{
		Root:    absPath,
		MetaDir: metaDir,
		GitRepo: r,
	}, nil
}

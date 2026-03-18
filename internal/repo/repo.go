package repo

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/faisalahmedsifat/mgit/internal/errors"
	"github.com/go-git/go-git/v5"
)

// MGitRepo represents a mGit repository.
type MGitRepo struct {
	Root    string          // absolute path to repo root (where .git lives)
	MetaDir string          // absolute path to .mgit/
	GitRepo *git.Repository // go-git repo handle
}

// Open walks up from cwd until it finds a directory containing both .git/ and .mgit/.
func Open() (*MGitRepo, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, &errors.InternalError{Message: "failed to get current working directory", Cause: err}
	}

	curr := cwd
	for {
		gitPath := filepath.Join(curr, ".git")
		mgitPath := filepath.Join(curr, ".mgit")

		_, gitErr := os.Stat(gitPath)
		_, mgitErr := os.Stat(mgitPath)

		if gitErr == nil && mgitErr == nil {
			r, err := git.PlainOpen(curr)
			if err != nil {
				return nil, &errors.InternalError{Message: "failed to open git repository", Cause: err}
			}
			return &MGitRepo{
				Root:    curr,
				MetaDir: mgitPath,
				GitRepo: r,
			}, nil
		}

		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}

	return nil, &errors.UserError{Message: "not a mgit repository (or any parent up to root)"}
}

// Init creates .git (via go-git) and .mgit/ scaffold at the given path.
func Init(path string) (*MGitRepo, error) {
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

	// Create .mgit directory
	metaDir := filepath.Join(absPath, ".mgit")
	if err := os.MkdirAll(metaDir, 0755); err != nil {
		return nil, &errors.InternalError{Message: "failed to create .mgit directory", Cause: err}
	}

	// Create subdirectories
	subdirs := []string{"indexes", "conflicts"}
	for _, subdir := range subdirs {
		if err := os.MkdirAll(filepath.Join(metaDir, subdir), 0755); err != nil {
			return nil, &errors.InternalError{Message: fmt.Sprintf("failed to create .mgit/%s directory", subdir), Cause: err}
		}
	}

	return &MGitRepo{
		Root:    absPath,
		MetaDir: metaDir,
		GitRepo: r,
	}, nil
}

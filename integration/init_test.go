package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMGitInit(t *testing.T) {
	dir := t.TempDir()

	r, err := repo.Init(dir)
	require.NoError(t, err)
	assert.NotNil(t, r)

	// Verify structure
	_, err = os.Stat(filepath.Join(dir, ".git"))
	assert.NoError(t, err)

	_, err = os.Stat(filepath.Join(dir, ".mgit"))
	assert.NoError(t, err)

	_, err = os.Stat(filepath.Join(dir, ".mgit", "indexes"))
	assert.NoError(t, err)
}

func TestMGitOpen(t *testing.T) {
	dir := t.TempDir()

	_, err := repo.Init(dir)
	require.NoError(t, err)

	// Change to a subdirectory
	subDir := filepath.Join(dir, "folder1", "folder2")
	err = os.MkdirAll(subDir, 0755)
	require.NoError(t, err)

	err = os.Chdir(subDir)
	require.NoError(t, err)

	r, err := repo.Open()
	assert.NoError(t, err)
	assert.Equal(t, dir, r.Root)
}

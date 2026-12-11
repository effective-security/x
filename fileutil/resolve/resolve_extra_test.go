package resolve_test

import (
	"os"
	"os/user"
	"path/filepath"
	"testing"

	"github.com/effective-security/x/fileutil/resolve"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDirectoryEmpty verifies that an empty dir returns empty without error.
func TestDirectoryEmpty(t *testing.T) {
	t.Parallel()
	d, err := resolve.Directory("", "/base", false)
	assert.NoError(t, err)
	assert.Equal(t, "", d)

	d, err = resolve.Directory("", "/base", true)
	assert.NoError(t, err)
	assert.Equal(t, "", d)
}

func TestFile_EmptyBaseDirUsesPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.WriteFile("x.txt", []byte("ok"), 0o600))
	got, err := resolve.File("x.txt", "")
	require.NoError(t, err)
	assert.Equal(t, "x.txt", got)
}

func TestExpandPath_Home(t *testing.T) {
	t.Setenv("HOME", "/home/test")

	tcases := []struct {
		path string
		exp  string
	}{
		{"~", "/home/test"},
		{"~/", "/home/test"},
		{"~/a/../b", "/home/test/b"},
		{"$HOME/a", "/home/test/a"},
		// not the home folder
		{"a/~/b", "a/~/b"},
		{"/~", "/~"},
		{"~user", "~user"},
		{"~user/a", "~user/a"},
	}
	for _, tc := range tcases {
		assert.Equal(t, tc.exp, resolve.ExpandPath(tc.path), tc.path)
	}

	// HOME is not set
	u, err := user.Current()
	require.NoError(t, err)
	t.Setenv("HOME", "")
	assert.Equal(t, filepath.Join(u.HomeDir, "a"), resolve.ExpandPath("~/a"))
}

func TestDirectory_Mode(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	dir, err := resolve.Directory("a/b", base, true)
	require.NoError(t, err)

	for _, d := range []string{dir, filepath.Dir(dir)} {
		info, err := os.Stat(d)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm(), d)
	}
}

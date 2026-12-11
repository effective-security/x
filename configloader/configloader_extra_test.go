package configloader

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetAbsFilename_Relative verifies that GetAbsFilename resolves relative paths.
func TestGetAbsFilename_Relative(t *testing.T) {
	t.Parallel()
	file := "foo.bar"
	dir := "."
	abs, err := GetAbsFilename(file, dir)
	require.NoError(t, err)
	assert.True(t, filepath.IsAbs(abs))
	assert.Equal(t, "foo.bar", filepath.Base(abs))
}

// TestResolveConfigFile_Absolute covers the case when ResolveConfigFile is passed an absolute path.
func TestResolveConfigFile_Absolute(t *testing.T) {
	t.Parallel()
	f, err := NewFactory(nil, []string{"ignore"}, "")
	require.NoError(t, err)
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "config.yaml")
	abs, base, err := f.ResolveConfigFile(file)
	require.NoError(t, err)
	assert.Equal(t, file, abs)
	assert.Equal(t, tmpDir, base)
}

// TestResolveConfigFile_EmptyPanics verifies that ResolveConfigFile panics on empty input.
func TestResolveConfigFile_EmptyPanics(t *testing.T) {
	t.Parallel()
	f, err := NewFactory(nil, []string{"."}, "")
	require.NoError(t, err)
	assert.Panics(t, func() {
		f.ResolveConfigFile("")
	})
}

// TestGetVariableValues verifies the prefixed copies of the built-in variables,
// which were added to the map while iterating over it.
func TestGetVariableValues(t *testing.T) {
	t.Setenv("GVV_CUSTOM", "a=b")
	t.Setenv("GVV_EMPTY", "")

	f, err := NewFactory(nil, nil, "GVV_")
	require.NoError(t, err)

	names := []string{"HOSTNAME", "NODENAME", "LOCALIP", "USER", "NORMALIZED_USER"}
	expKeys := []string{"GVV_CUSTOM", "GVV_EMPTY"}
	for _, name := range names {
		expKeys = append(expKeys, name, "GVV_"+name)
	}
	// the order of iteration is random
	for range 100 {
		vars := f.getVariableValues()
		keys := make([]string, 0, len(vars))
		for k := range vars {
			keys = append(keys, k)
		}
		require.ElementsMatch(t, expKeys, keys)
		for _, name := range names {
			assert.Equal(t, vars[name], vars["GVV_"+name])
		}
		assert.Equal(t, "a=b", vars["GVV_CUSTOM"])
	}

	// without prefix, the environment variables of the process are not added
	f, err = NewFactory(nil, nil, "")
	require.NoError(t, err)
	assert.Len(t, f.getVariableValues(), len(names))
}

func TestGetVariableValues_Override(t *testing.T) {
	f, err := NewFactory(nil, nil, "GVV_")
	require.NoError(t, err)
	builtin := f.getVariableValues()

	t.Setenv("GVV_HOSTNAME", "myhost")
	t.Setenv("GVV_USER", "john.doe")
	// the same as not set
	t.Setenv("GVV_LOCALIP", "")

	vars := f.getVariableValues()
	assert.Equal(t, "myhost", vars["GVV_HOSTNAME"])
	assert.Equal(t, "john.doe", vars["GVV_USER"])
	assert.Equal(t, "johndoe", vars["GVV_NORMALIZED_USER"])
	assert.Equal(t, builtin["LOCALIP"], vars["GVV_LOCALIP"])

	// the ones without the prefix are not overridden
	for _, name := range []string{"HOSTNAME", "USER", "NORMALIZED_USER"} {
		assert.Equal(t, builtin[name], vars[name])
	}

	t.Setenv("GVV_NORMALIZED_USER", "jd")
	assert.Equal(t, "jd", f.getVariableValues()["GVV_NORMALIZED_USER"])
}

// TestExportConfigDir_Concurrent verifies that a folder set by a concurrent Load
// is not taken for the one set by the user.
func TestExportConfigDir_Concurrent(t *testing.T) {
	const envName = "ECD_CONFIG_DIR"
	const routines = 8

	t.Setenv(envName, "")
	for range 500 {
		require.NoError(t, os.Unsetenv(envName))
		start := make(chan struct{})
		var wg sync.WaitGroup
		var wrong atomic.Int32
		for i := range routines {
			dir := fmt.Sprintf("/dir%d", i)
			wg.Go(func() {
				<-start
				if val, err := exportConfigDir(envName, dir); err != nil || val != dir {
					wrong.Add(1)
				}
			})
		}
		close(start)
		wg.Wait()
		require.Zero(t, wrong.Load())
	}
}

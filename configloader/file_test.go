package configloader_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/effective-security/x/configloader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFile(t *testing.T, content string, path ...string) string {
	t.Helper()
	file := filepath.Join(path...)
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o700))
	require.NoError(t, os.WriteFile(file, []byte(content), 0o600))
	return file
}

func TestResolveValue_EOL(t *testing.T) {
	t.Parallel()

	tcases := []struct {
		content string
		exp     string
	}{
		{"value", "value"},
		{"value\n", "value"},
		{"value\r\n", "value"},
		{"value\n\n", "value"},
		{"line1\nline2\n", "line1\nline2"},
		// only EOL is removed
		{" \tvalue \t\n", " \tvalue \t"},
		{"\n", ""},
		{"", ""},
	}
	for _, tc := range tcases {
		file := writeFile(t, tc.content, t.TempDir(), "value.txt")
		val, err := configloader.ResolveValue("file://" + file)
		require.NoError(t, err)
		assert.Equal(t, tc.exp, val)

		// the same inside of a string
		e := configloader.Expander{}
		val, err = e.Expand("<${file://" + file + "}>")
		require.NoError(t, err)
		assert.Equal(t, "<"+tc.exp+">", val)
	}
}

func TestResolveValue_FileSize(t *testing.T) {
	t.Parallel()
	const limit = 16 << 20

	file := writeFile(t, strings.Repeat("a", limit), t.TempDir(), "large.txt")
	val, err := configloader.ResolveValue("file://" + file)
	require.NoError(t, err)
	assert.Len(t, val, limit)

	require.NoError(t, os.Truncate(file, limit+1))
	_, err = configloader.ResolveValue("file://" + file)
	assert.EqualError(t, err, "file is larger than 16777216 bytes: "+file)

	// a folder can be opened, but not read
	_, err = configloader.ResolveValue("file://" + t.TempDir())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "is a directory")
}

func TestFilesIn(t *testing.T) {
	root := t.TempDir()
	allowed := filepath.Join(root, "allowed")
	other := filepath.Join(root, "other")
	writeFile(t, "ok\n", allowed, "a.txt")
	writeFile(t, "ok", allowed, "sub", "..data", "b.txt")
	writeFile(t, "ok", other, "c.txt")
	outside := writeFile(t, "outside", root, "outside.txt")
	writeFile(t, "outside", root, "allowed-not", "d.txt")

	// as in Kubernetes: a link in the same folder
	require.NoError(t, os.Symlink(filepath.Join("..data", "b.txt"), filepath.Join(allowed, "sub", "link.txt")))
	require.NoError(t, os.Symlink(outside, filepath.Join(allowed, "abs.txt")))
	require.NoError(t, os.Symlink(filepath.Join("..", "outside.txt"), filepath.Join(allowed, "rel.txt")))
	require.NoError(t, os.Symlink(root, filepath.Join(allowed, "dir")))

	const denied = "file is not in the allowed folders: "
	tcases := []struct {
		name string
		file string
		err  string
	}{
		{name: "file", file: filepath.Join(allowed, "a.txt")},
		{name: "link", file: filepath.Join(allowed, "sub", "link.txt")},
		{name: "second folder", file: filepath.Join(other, "c.txt")},
		{name: "not clean", file: allowed + "/sub/../a.txt"},
		{name: "outside", file: outside, err: denied + outside},
		{name: "same prefix", file: root + "/allowed-not/d.txt", err: denied},
		{name: "traversal", file: allowed + "/../outside.txt", err: denied},
		{name: "absolute link", file: allowed + "/abs.txt", err: "path escapes from parent"},
		{name: "relative link", file: allowed + "/rel.txt", err: "path escapes from parent"},
		{name: "folder link", file: allowed + "/dir/outside.txt", err: "path escapes from parent"},
		{name: "not found", file: allowed + "/notfound.txt", err: "no such file or directory"},
		{name: "system", file: "/etc/passwd", err: denied},
	}

	e := configloader.Expander{
		ReadFile: configloader.FilesIn("", "notfound", allowed, other),
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			for _, val := range []string{"file://" + tc.file, "${file://" + tc.file + "}"} {
				res, err := e.Expand(val)
				if tc.err != "" {
					require.Error(t, err)
					assert.Contains(t, err.Error(), tc.err)
					assert.NotContains(t, res, "root:")
					continue
				}
				require.NoError(t, err)
				assert.Equal(t, "ok", res)
			}
		})
	}

	t.Run("relative", func(t *testing.T) {
		t.Chdir(root)
		e := configloader.Expander{
			ReadFile: configloader.FilesIn("allowed"),
		}
		val, err := e.ResolveValue("file://allowed/a.txt")
		require.NoError(t, err)
		assert.Equal(t, "ok", val)
		_, err = e.ResolveValue("file://outside.txt")
		assert.EqualError(t, err, denied+"outside.txt")

		// an empty folder is not the current one
		e.ReadFile = configloader.FilesIn("")
		_, err = e.ResolveValue("file://outside.txt")
		assert.EqualError(t, err, denied+"outside.txt")
	})

	t.Run("none", func(t *testing.T) {
		e := configloader.Expander{
			ReadFile: configloader.FilesIn(),
		}
		_, err := e.ResolveValue("file://" + outside)
		assert.EqualError(t, err, denied+outside)
		// other sources are not restricted
		t.Setenv("FILES_IN", "val")
		val, err := e.ResolveValue("env://FILES_IN")
		require.NoError(t, err)
		assert.Equal(t, "val", val)
	})
}

func TestFactory_WithFileReader(t *testing.T) {
	dir := t.TempDir()
	secret := writeFile(t, "outside", t.TempDir(), "secret.txt")
	writeFile(t, "inside", dir, "value.txt")
	writeFile(t, "value: file://${FRD_CONFIG_DIR}/value.txt", dir, "ok.yaml")
	writeFile(t, "value: file://"+secret, dir, "denied.yaml")
	t.Setenv("FRD_CONFIG_DIR", "")

	f, err := configloader.NewFactory(nil, []string{dir}, "FRD_")
	require.NoError(t, err)
	f.WithFileReader(configloader.FilesIn(dir))

	var c map[string]string
	_, err = f.Load("ok.yaml", &c)
	require.NoError(t, err)
	assert.Equal(t, "inside", c["value"])

	c = nil
	_, err = f.Load("denied.yaml", &c)
	assert.EqualError(t, err, "file is not in the allowed folders: "+secret)

	// not restricted by default
	c = nil
	_, err = f.WithFileReader(nil).Load("denied.yaml", &c)
	require.NoError(t, err)
	assert.Equal(t, "outside", c["value"])
}

func TestExpander_UnmarshalAndExpand(t *testing.T) {
	// the global is not used
	setSecretProvider(t, secretMap{"s": "global"})
	file := writeFile(t, "value: secret://s\nname: ${NAME}", t.TempDir(), "c.yaml")

	e := configloader.Expander{
		Variables: map[string]string{
			"NAME": "alice",
		},
		SecretProvider: secretMap{"s": "own"},
	}
	var c map[string]string
	require.NoError(t, e.UnmarshalAndExpand(file, &c))
	assert.Equal(t, map[string]string{"value": "own", "name": "alice"}, c)

	require.NoError(t, configloader.UnmarshalAndExpand(file, &c))
	assert.Equal(t, "global", c["value"])

	require.ErrorIs(t, e.UnmarshalAndExpand(file+".notfound", &c), os.ErrNotExist)
}

func TestMarshal_Replace(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := writeFile(t, "old: value with a longer content", dir, "c.yaml")
	require.NoError(t, os.Chmod(file, 0o644))

	type config struct {
		Name string `yaml:"name"`
	}
	require.NoError(t, configloader.Marshal(file, config{Name: "new"}))
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "name: new\n", string(data))
	info, err := os.Stat(file)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	// the link is not replaced
	link := filepath.Join(t.TempDir(), "link.yaml")
	require.NoError(t, os.Symlink(file, link))
	require.NoError(t, configloader.Marshal(link, config{Name: "link"}))
	dest, err := os.Readlink(link)
	require.NoError(t, err)
	assert.Equal(t, file, dest)
	data, err = os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "name: link\n", string(data))

	// no temporary files are left
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestMarshal_ReplaceErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	err := configloader.Marshal(filepath.Join(dir, "notfound", "c.yaml"), 1)
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Contains(t, err.Error(), "unable to open config file")

	// not a file
	err = configloader.Marshal(dir, 1)
	assert.EqualError(t, err, "unable to open config file "+dir+": not a regular file")

	// a loop of links
	loop := filepath.Join(dir, "loop.yaml")
	require.NoError(t, os.Symlink(loop, loop))
	err = configloader.Marshal(loop, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable to open config file")

	if os.Getuid() == 0 {
		t.Skip("root can write to a read only folder")
	}
	// the content is not changed, if the file can't be replaced
	ro := filepath.Join(dir, "ro")
	file := writeFile(t, "old", ro, "c.yaml")
	require.NoError(t, os.Chmod(ro, 0o500))
	t.Cleanup(func() { _ = os.Chmod(ro, 0o700) })
	require.ErrorIs(t, configloader.Marshal(file, 1), os.ErrPermission)
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "old", string(data))
}

// TestFactory_ConfigDir verifies that each config has its own CONFIG_DIR
func TestFactory_ConfigDir(t *testing.T) {
	const content = "dir: ${CFD_CONFIG_DIR}"
	dir1, dir2 := t.TempDir(), t.TempDir()
	file1 := writeFile(t, content, dir1, "c.yaml")
	file2 := writeFile(t, content, dir2, "c.yaml")

	load := func(t *testing.T, file string) string {
		t.Helper()
		f, err := configloader.NewFactory(nil, nil, "CFD_")
		require.NoError(t, err)
		var c map[string]string
		_, err = f.Load(file, &c)
		require.NoError(t, err)
		return c["dir"]
	}

	t.Run("own", func(t *testing.T) {
		t.Setenv("CFD_CONFIG_DIR", "")
		assert.Equal(t, dir1, load(t, file1))
		assert.Equal(t, dir2, load(t, file2))
		assert.Equal(t, dir1, load(t, file1))

		// other files can use the folder of the first config
		assert.Equal(t, dir1, os.Getenv("CFD_CONFIG_DIR"))
		var c map[string]string
		require.NoError(t, configloader.UnmarshalAndExpand(file2, &c))
		assert.Equal(t, dir1, c["dir"])
	})

	t.Run("user", func(t *testing.T) {
		t.Setenv("CFD_CONFIG_DIR", "/user")
		assert.Equal(t, "/user", load(t, file1))
		assert.Equal(t, "/user", load(t, file2))
		assert.Equal(t, "/user", os.Getenv("CFD_CONFIG_DIR"))
	})

	t.Run("no prefix", func(t *testing.T) {
		t.Setenv("CONFIG_DIR", "/user")
		file := writeFile(t, "dir: ${CONFIG_DIR}", t.TempDir(), "c.yaml")
		f, err := configloader.NewFactory(nil, nil, "")
		require.NoError(t, err)
		var c map[string]string
		_, err = f.Load(file, &c)
		require.NoError(t, err)
		assert.Equal(t, "/user", c["dir"])
	})
}

// TestFactory_PrefixedEnvironment verifies that the prefixed variables of the
// process win over the built-in ones.
func TestFactory_PrefixedEnvironment(t *testing.T) {
	file := writeFile(t, "environment: test\nval: ${ENVIRONMENT} ${ENVIRONMENT_UPPERCASE} ${PRE_ENVIRONMENT} ${PRE_ENVIRONMENT_UPPERCASE}",
		t.TempDir(), "c.yaml")

	type config struct {
		Environment string `yaml:"environment"`
		Val         string `yaml:"val"`
	}
	load := func(env string) string {
		f, err := configloader.NewFactory(nil, nil, "PRE_")
		require.NoError(t, err)
		var c config
		_, err = f.WithEnvironment(env).Load(file, &c)
		require.NoError(t, err)
		return c.Val
	}
	t.Setenv("PRE_CONFIG_DIR", "")

	assert.Equal(t, "test TEST test TEST", load(""))
	assert.Equal(t, "prod PROD prod PROD", load("prod"))

	t.Setenv("PRE_ENVIRONMENT", "dev")
	assert.Equal(t, "test TEST dev DEV", load(""))
	assert.Equal(t, "prod PROD dev DEV", load("prod"))

	t.Setenv("PRE_ENVIRONMENT_UPPERCASE", "D")
	assert.Equal(t, "test TEST dev D", load(""))
}

// TestMarshal_DanglingLink verifies that the target of the link is created,
// and the link is not replaced.
func TestMarshal_DanglingLink(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	sub := filepath.Join(root, "real", "sub")
	require.NoError(t, os.MkdirAll(sub, 0o700))
	// .. of a linked folder is the parent of its target
	require.NoError(t, os.Symlink(sub, filepath.Join(root, "linked")))

	tcases := []struct {
		name   string
		link   string
		target string
	}{
		{"absolute", filepath.Join(sub, "a.yaml"), filepath.Join(sub, "a.yaml")},
		{"relative", "real/b.yaml", filepath.Join(root, "real", "b.yaml")},
		{"folder link", "linked/../c.yaml", filepath.Join(root, "real", "c.yaml")},
		// a link to another dangling link
		{"chain", "absolute2.yaml", filepath.Join(sub, "d.yaml")},
	}
	require.NoError(t, os.Symlink(filepath.Join(sub, "d.yaml"), filepath.Join(root, "absolute2.yaml")))

	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			link := filepath.Join(root, tc.name+".yaml")
			require.NoError(t, os.Symlink(tc.link, link))

			require.NoError(t, configloader.Marshal(link, map[string]string{"a": "b"}))
			dest, err := os.Readlink(link)
			require.NoError(t, err)
			assert.Equal(t, tc.link, dest)

			data, err := os.ReadFile(tc.target)
			require.NoError(t, err)
			assert.Equal(t, "a: b\n", string(data))
		})
	}

	// the folder of the target does not exist
	link := filepath.Join(root, "nofolder.yaml")
	require.NoError(t, os.Symlink("notfound/c.yaml", link))
	require.ErrorIs(t, configloader.Marshal(link, 1), os.ErrNotExist)
	_, err := os.Readlink(link)
	require.NoError(t, err)
}

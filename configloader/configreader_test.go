package configloader_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/configloader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// replacingReader reads a file, and then replaces it by a folder,
// so that another read of the file by its name fails.
type replacingReader struct {
	files []string
}

func (r *replacingReader) read(name string) ([]byte, error) {
	r.files = append(r.files, name)
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if err = os.Remove(name); err != nil {
		return nil, errors.WithStack(err)
	}
	return data, errors.WithStack(os.Mkdir(name, 0o700))
}

func TestFactory_WithConfigReader(t *testing.T) {
	// a file that is replaced after the reader returned its content
	// must not be read again
	tcases := []struct {
		ext      string
		config   string
		host     string
		override string
	}{
		{
			ext:      ".yaml",
			config:   "service: a\nid: 1\nratio: 0.5\n",
			host:     "id: 2\nratio: 1.5\n",
			override: "ratio: 2.5\n",
		},
		{
			ext:      ".json",
			config:   `{"service": "a", "id": 1, "ratio": 0.5}`,
			host:     `{"id": 2, "ratio": 1.5}`,
			override: `{"ratio": 2.5}`,
		},
		{
			ext:      ".toml",
			config:   "service = \"a\"\nid = 1\nratio = 0.5\n",
			host:     "id = 2\nratio = 1.5\n",
			override: "ratio = 2.5\n",
		},
	}
	for _, tc := range tcases {
		t.Run(tc.ext, func(t *testing.T) {
			dir := t.TempDir()
			file := writeFile(t, tc.config, dir, "config"+tc.ext)
			hostmap := writeFile(t, "override:\n  host1: host"+tc.ext+"\n", dir, "config"+tc.ext+".hostmap")
			host := writeFile(t, tc.host, dir, "host"+tc.ext)
			override := writeFile(t, tc.override, dir, "override"+tc.ext)

			f, err := configloader.NewFactory(nil, []string{dir}, "")
			require.NoError(t, err)
			reader := &replacingReader{}
			f.WithOverride("override" + tc.ext).WithConfigReader(reader.read)

			var c formatConfig
			abs, err := f.LoadForHostName("config"+tc.ext, "host1", &c)
			require.NoError(t, err)
			assert.Equal(t, file, abs)
			assert.Equal(t, formatConfig{Service: "a", ID: 2, Ratio: 2.5}, c)

			// each file is read once, by its absolute name
			assert.ElementsMatch(t, []string{file, hostmap, host, override}, reader.files)
		})
	}
}

func TestFactory_WithConfigReader_Error(t *testing.T) {
	errRefused := errors.New("refused")

	tcases := []struct {
		refused string
		err     string
	}{
		{"config.yaml", "failed to load configuration: unable to read file: refused"},
		{"config.yaml.hostmap", "failed to read hostmap file: refused"},
		{"host.yaml", "failed to load configuration: unable to read file: refused"},
		{"override.yaml", "failed to load configuration: unable to read file: refused"},
	}
	for _, tc := range tcases {
		t.Run(tc.refused, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, "service: a\n", dir, "config.yaml")
			writeFile(t, "override:\n  host1: host.yaml\n", dir, "config.yaml.hostmap")
			writeFile(t, "service: b\n", dir, "host.yaml")
			writeFile(t, "service: c\n", dir, "override.yaml")

			f, err := configloader.NewFactory(nil, []string{dir}, "")
			require.NoError(t, err)
			f.WithOverride("override.yaml").WithConfigReader(func(name string) ([]byte, error) {
				if filepath.Base(name) == tc.refused {
					return nil, errRefused
				}
				return os.ReadFile(name)
			})

			var c formatConfig
			_, err = f.LoadForHostName("config.yaml", "host1", &c)
			require.EqualError(t, err, tc.err)
			assert.ErrorIs(t, err, errRefused)
			assert.Empty(t, c)
		})
	}
}

func TestFactory_WithConfigReader_NoHostmap(t *testing.T) {
	file := writeFile(t, "service: a\n", t.TempDir(), "config.yaml")

	f, err := configloader.NewFactory(nil, nil, "")
	require.NoError(t, err)
	f.WithConfigReader(func(name string) ([]byte, error) {
		data, err := os.ReadFile(name)
		var perr *fs.PathError
		if errors.As(err, &perr) {
			// only the cause, without the path
			return nil, errors.WithMessage(perr.Err, "config file")
		}
		return data, err
	})

	var c formatConfig
	_, err = f.Load(file, &c)
	require.NoError(t, err)
	assert.Equal(t, "a", c.Service)
}

func TestFactory_WithConfigReader_Values(t *testing.T) {
	// the readers of the config and of file:// values are independent
	dir := t.TempDir()
	value := writeFile(t, "from file\n", dir, "value.txt")
	file := writeFile(t, "service: file://"+value+"\n", dir, "config.yaml")

	var configs, values []string
	f, err := configloader.NewFactory(nil, nil, "")
	require.NoError(t, err)
	f.WithConfigReader(func(name string) ([]byte, error) {
		configs = append(configs, name)
		return os.ReadFile(name)
	}).WithFileReader(func(name string) ([]byte, error) {
		values = append(values, name)
		return os.ReadFile(name)
	})

	var c formatConfig
	_, err = f.Load(file, &c)
	require.NoError(t, err)
	assert.Equal(t, "from file", c.Service)
	assert.ElementsMatch(t, []string{file, file + ".hostmap"}, configs)
	assert.Equal(t, []string{value}, values)
}

func TestUnmarshalData(t *testing.T) {
	type tagged struct {
		Name string `json:"json_name" yaml:"yaml_name"`
	}

	// the files do not exist: the name is only for the format and the errors
	tcases := []struct {
		name string
		data string
		exp  string
		err  string
	}{
		{name: "notfound.yaml", data: "yaml_name: a", exp: "a"},
		{name: "notfound", data: "yaml_name: a", exp: "a"},
		{name: "", data: "yaml_name: a", exp: "a"},
		{name: "notfound.json", data: `{"json_name": "a"}`, exp: "a"},
		{name: "dir/notfound.JSON", data: `{"json_name": "a"}`, exp: "a"},
		{name: "notfound.toml", data: `yaml_name = "a"`, exp: "a"},
		// not expanded
		{name: "notfound.yaml", data: "yaml_name: ${USER}", exp: "${USER}"},
		{name: "notfound.yaml", data: "", exp: ""},
		{name: "notfound.yaml", data: "yaml_name: [", err: "unable parse YAML: notfound.yaml: "},
		{name: "notfound.json", data: "{", err: "unable parse JSON: notfound.json: "},
		{name: "notfound.toml", data: "yaml_name =", err: "unable parse TOML: notfound.toml:1:"},
	}
	for _, tc := range tcases {
		t.Run(tc.name+" "+tc.data, func(t *testing.T) {
			var v tagged
			err := configloader.UnmarshalData(tc.name, []byte(tc.data), &v)
			if tc.err != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.exp, v.Name)
		})
	}
}

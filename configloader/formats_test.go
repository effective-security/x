package configloader_test

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/effective-security/x/configloader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const formatsDir = "testdata/formats"

var formats = []string{"yaml", "json", "toml"}

type server struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type backend struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// formatConfig is the schema of the files in testdata/formats
type formatConfig struct {
	Environment  string         `yaml:"environment"`
	Service      string         `yaml:"service"`
	ID           int64          `yaml:"id"`
	Ratio        float64        `yaml:"ratio"`
	Enabled      bool           `yaml:"enabled"`
	Answer       string         `yaml:"answer"`
	Started      time.Time      `yaml:"started"`
	Timeout      time.Duration  `yaml:"timeout"`
	Tags         []string       `yaml:"tags"`
	Server       server         `yaml:"server"`
	Limits       map[string]int `yaml:"limits"`
	Backends     []*backend     `yaml:"backends"`
	Extra        map[string]any `yaml:"extra"`
	ClientSecret string         `yaml:"client_secret"`
}

// expectedConfig returns the content of testdata/formats/config.*
func expectedConfig(env, envUpper string) *formatConfig {
	return &formatConfig{
		Environment: env,
		Service:     "porto/pod 😀",
		// it's rounded, if parsed as float64
		ID:      9007199254740993,
		Ratio:   0.5,
		Enabled: true,
		// not a bool
		Answer:  "yes",
		Started: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Timeout: 30 * time.Second,
		Tags:    []string{env, "zone1"},
		Server: server{
			Host: env + ".local",
			Port: 8080,
		},
		Limits: map[string]int{
			"cpu": 2,
			"mem": 512,
		},
		Backends: []*backend{
			{
				Name: "b1",
				URL:  "https://b1." + env + "/",
			},
			{
				Name: "b2",
				URL:  "https://b2." + env + "/",
			},
		},
		Extra: map[string]any{
			"text": envUpper,
			"list": []any{
				env,
				map[any]any{"key": env},
			},
		},
		ClientSecret: "value-" + env,
	}
}

// overrideConfig applies the content of testdata/formats/override.*
func overrideConfig(c *formatConfig) *formatConfig {
	c.Tags = []string{c.Environment}
	c.Server.Port = 9090
	c.Limits = maps.Clone(c.Limits)
	c.Limits["disk"] = 10
	return c
}

func newFormatsFactory(t *testing.T) *configloader.Factory {
	t.Helper()
	t.Setenv("FMT_ZONE", "zone1")
	// Load sets it, so it must be restored
	t.Setenv("FMT_CONFIG_DIR", "")
	t.Setenv("FMT_HOSTNAME", "host-without-override")

	f, err := configloader.NewFactory(nil, []string{formatsDir}, "FMT_")
	require.NoError(t, err)
	return f.WithSecretProvider(&mockSecret{
		secrets: map[string]string{
			"svc-test":  "value-test",
			"svc-prod":  "value-prod",
			"svc-stage": "value-stage",
		},
	})
}

func TestFactory_Formats(t *testing.T) {
	for _, format := range formats {
		t.Run(format, func(t *testing.T) {
			f := newFormatsFactory(t)

			var c formatConfig
			file, err := f.Load("config."+format, &c)
			require.NoError(t, err)
			assert.Equal(t, expectedConfig("test", "TEST"), &c)

			abs, err := filepath.Abs(filepath.Join(formatsDir, "config."+format))
			require.NoError(t, err)
			assert.Equal(t, abs, file)

			// WithEnvironment wins over the config
			c = formatConfig{}
			_, err = f.WithEnvironment("stage").Load("config."+format, &c)
			require.NoError(t, err)
			assert.Equal(t, expectedConfig("stage", "STAGE"), &c)
		})
	}
}

// TestFactory_FormatsOverride verifies that a config in any format
// can be overridden by a file in any other format.
func TestFactory_FormatsOverride(t *testing.T) {
	exp := overrideConfig(expectedConfig("prod", "PROD"))

	for _, format := range formats {
		for _, override := range formats {
			t.Run(format+"_"+override, func(t *testing.T) {
				var c formatConfig
				_, err := newFormatsFactory(t).WithOverride("override."+override).Load("config."+format, &c)
				require.NoError(t, err)
				assert.Equal(t, exp, &c, "WithOverride")

				c = formatConfig{}
				_, err = newFormatsFactory(t).LoadForHostName("config."+format, "host-"+override, &c)
				require.NoError(t, err)
				assert.Equal(t, exp, &c, "hostname parameter")

				c = formatConfig{}
				f := newFormatsFactory(t)
				t.Setenv("FMT_HOSTNAME", "host-"+override)
				_, err = f.Load("config."+format, &c)
				require.NoError(t, err)
				assert.Equal(t, exp, &c, "hostname variable")
			})
		}
	}
}

func TestFactory_OverrideOrder(t *testing.T) {
	// from the first to the last: config, hostmap, WithOverride
	f := newFormatsFactory(t).WithOverride("override_last.yaml")
	// the parameter wins over the variable
	t.Setenv("FMT_HOSTNAME", "host-notfound")

	var c formatConfig
	_, err := f.LoadForHostName("config.yaml", "host-toml", &c)
	require.NoError(t, err)

	exp := overrideConfig(expectedConfig("prod", "PROD"))
	exp.Server.Port = 7070
	exp.Limits = nil
	assert.Equal(t, exp, &c)
}

func TestFactory_OverrideNotFound(t *testing.T) {
	var c formatConfig

	_, err := newFormatsFactory(t).WithOverride("notfound.toml").Load("config.yaml", &c)
	assert.EqualError(t, err, `file "notfound.toml" not found in [testdata/formats]`)

	_, err = newFormatsFactory(t).LoadForHostName("config.yaml", "host-notfound", &c)
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Contains(t, err.Error(), "failed to resolve file")
}

func TestFactory_NotFound(t *testing.T) {
	f := newFormatsFactory(t)
	for _, format := range formats {
		var c formatConfig
		// an absolute name is not checked before it's loaded
		_, err := f.Load(filepath.Join(t.TempDir(), "config."+format), &c)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to load configuration")
		assert.Contains(t, err.Error(), "no such file or directory")
	}
}

func TestFactory_Invalid(t *testing.T) {
	tcases := []struct {
		file string
		err  string
	}{
		{"syntax.yaml", "failed to load configuration: couldn't merge YAML sources"},
		{"syntax.json", "failed to load configuration: unable parse JSON: "},
		{"syntax.toml", "invalid/syntax.toml:2:5: toml: "},
		{"unknown.yaml", "field srvice not found in type"},
		{"unknown.json", "field srvice not found in type"},
		{"unknown.toml", "field srvice not found in type"},
		{"duplicate.yaml", `key "service" already set in map`},
		{"duplicate.json", `duplicate object member name "service"`},
		{"duplicate.toml", "key service is already defined"},
		{"type.yaml", "failed to parse configuration: yaml: unmarshal errors"},
		{"type.json", "failed to parse configuration: yaml: unmarshal errors"},
		{"type.toml", "failed to parse configuration: yaml: unmarshal errors"},
		{"hostmap.yaml", "failed to load hostmap file"},
	}
	f, err := configloader.NewFactory(nil, []string{"testdata/invalid"}, "")
	require.NoError(t, err)

	for _, tc := range tcases {
		t.Run(tc.file, func(t *testing.T) {
			var c formatConfig
			file, err := f.Load(tc.file, &c)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.err)
			assert.Empty(t, file)
		})
	}
}

func TestFactory_OverrideTypeMismatch(t *testing.T) {
	file, err := filepath.Abs("testdata/invalid/mismatch.yaml")
	require.NoError(t, err)

	for _, format := range formats {
		var c formatConfig
		_, err := newFormatsFactory(t).WithOverride(file).Load("config."+format, &c)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "can't merge a scalar into a sequence")
	}
}

func TestFactory_UnreadableHostmap(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("service: a"), 0o600))
	// a folder can't be read, even by root
	require.NoError(t, os.Mkdir(file+".hostmap", 0o700))

	var c formatConfig
	_, err := newFormatsFactory(t).Load(file, &c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read hostmap file")
}

func TestFactory_EmptyFile(t *testing.T) {
	for _, name := range []string{"config.yaml", "config.toml"} {
		file := filepath.Join(t.TempDir(), name)
		require.NoError(t, os.WriteFile(file, nil, 0o600))

		c := formatConfig{
			Service: "default",
		}
		_, err := newFormatsFactory(t).Load(file, &c)
		require.NoError(t, err)
		assert.Equal(t, formatConfig{Service: "default"}, c)
	}
}

func TestFactory_Map(t *testing.T) {
	for _, format := range formats {
		var c map[string]any
		_, err := newFormatsFactory(t).Load("override."+format, &c)
		require.NoError(t, err)

		// there is no Environment field in a map
		exp := map[string]any{
			"environment": "prod",
			"tags":        []any{""},
			"server":      map[any]any{"port": 9090},
			"limits":      map[any]any{"disk": 10},
		}
		assert.Equal(t, exp, c)
	}
}

// TestFormats_RoundTrip verifies Marshal and Unmarshal, for `yaml` tags
// with YAML and TOML. JSON has own tags, and is covered by Test_Unmarshal.
func TestFormats_RoundTrip(t *testing.T) {
	t.Parallel()

	for _, format := range []string{"yaml", "toml", "TOML"} {
		exp := expectedConfig("test", "TEST")
		exp.Extra = map[string]any{
			"text": "TEST",
		}
		exp.Limits = map[string]int{}

		file := filepath.Join(t.TempDir(), "config."+format)
		require.NoError(t, configloader.Marshal(file, exp))
		info, err := os.Stat(file)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

		var c formatConfig
		require.NoError(t, configloader.Unmarshal(file, &c))
		assert.Equal(t, exp, &c)
	}
}

func TestMarshal_TOML(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "config.toml")

	// null is omitted, as TOML does not have it
	require.NoError(t, configloader.Marshal(file, map[string]any{"port": 1, "host": "h", "nil": nil}))
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "host = 'h'\nport = 1\n", string(data))

	err = configloader.Marshal(file, []string{"a"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to encode: TOML document must be a struct or a map")

	err = configloader.Marshal(file, map[string]any{"list": []any{nil}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to encode: toml: ")

	// the file is not changed by the errors
	var s server
	require.NoError(t, configloader.Unmarshal(file, &s))
	assert.Equal(t, server{Host: "h", Port: 1}, s)
}

func TestUnmarshal_TOML(t *testing.T) {
	t.Parallel()

	var c formatConfig
	require.NoError(t, configloader.Unmarshal(filepath.Join(formatsDir, "config.toml"), &c))
	// not expanded
	assert.Equal(t, "secret://svc-${ENVIRONMENT}", c.ClientSecret)
	assert.Equal(t, int64(9007199254740993), c.ID)

	// unlike Factory.Load, Unmarshal is not strict
	require.NoError(t, configloader.Unmarshal("testdata/invalid/unknown.toml", &c))

	err := configloader.Unmarshal("testdata/invalid/syntax.toml", &c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable parse TOML: testdata/invalid/syntax.toml:2:5: toml: ")

	err = configloader.Unmarshal("testdata/invalid/type.toml", &c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable parse TOML: testdata/invalid/type.toml: yaml: unmarshal errors")

	err = configloader.Unmarshal("testdata/notfound.toml", &c)
	require.ErrorIs(t, err, os.ErrNotExist)
}

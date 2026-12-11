package configloader_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/configloader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// secretMap is SecretProvider with the exact names
type secretMap map[string]string

func (s secretMap) GetSecret(name string) (string, error) {
	if val, ok := s[name]; ok {
		return val, nil
	}
	return "", errors.Errorf("secret not found: %s", name)
}

func TestFactory_Sources(t *testing.T) {
	t.Setenv("SRC_LOGIN", "alice")
	t.Setenv("SRC_ENV", "test")
	t.Setenv("SRC_INDIRECT", "secret://indirect")
	t.Setenv("SRC_CONFIG_DIR", "")

	f, err := configloader.NewFactory(nil, []string{"testdata/sources"}, "SRC_")
	require.NoError(t, err)
	f.WithSecretProvider(secretMap{
		"db#password":      "p1",
		"db-test#password": "p2",
		"indirect":         "p3",
	})

	var c map[string]string
	_, err = f.Load("config.yaml", &c)
	require.NoError(t, err)
	exp := map[string]string{
		"user":       "alice",
		"env":        "alice",
		"file":       "pa$$w0rd",
		"secret":     "p2",
		"dsn_env":    "postgres://alice@db/",
		"dsn_file":   "postgres://app:pa$$w0rd@db/",
		"dsn_secret": "postgres://app:p1@db/",
		"indirect":   "p3",
		"literal":    `^\d+$ $5 $SRC_LOGIN`,
		"mixed":      "alice costs $5 and not $SRC_LOGIN",
	}
	assert.Equal(t, exp, c)
}

func TestFactory_SecretProvider(t *testing.T) {
	// Factory does not use the global provider
	setSecretProvider(t, secretMap{"db": "global"})

	file := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(file, []byte(`db = "secret://db"`), 0o600))
	t.Setenv("SRC_CONFIG_DIR", "")

	f, err := configloader.NewFactory(nil, nil, "SRC_")
	require.NoError(t, err)

	var c map[string]string
	_, err = f.Load(file, &c)
	assert.EqualError(t, err, "secret loader not provided: unable to expand: secret://db")

	// a populated map can't be loaded again in strict mode
	c = nil
	_, err = f.WithSecretProvider(secretMap{}).Load(file, &c)
	assert.EqualError(t, err, "unable to load secret: db: secret not found: db")

	c = nil
	_, err = f.WithSecretProvider(secretMap{"db": "own"}).Load(file, &c)
	require.NoError(t, err)
	assert.Equal(t, "own", c["db"])

	require.NoError(t, configloader.UnmarshalAndExpand(file, &c))
	assert.Equal(t, "global", c["db"])
}

func TestFactory_Environment(t *testing.T) {
	type config struct {
		Environment string `yaml:"environment"`
		Dir         string `yaml:"dir"`
	}

	for _, file := range []string{"variable.yaml", "source.yaml", "file.yaml", "self.yaml"} {
		t.Run(file, func(t *testing.T) {
			t.Setenv("ENVT_STAGE", "stage")
			t.Setenv("ENVT_CONFIG_DIR", "")
			if file == "self.yaml" {
				t.Setenv("ENVT_ENVIRONMENT", "stage")
			}

			f, err := configloader.NewFactory(nil, []string{"testdata/environment"}, "ENVT_")
			require.NoError(t, err)

			var c config
			_, err = f.Load(file, &c)
			require.NoError(t, err)
			assert.Equal(t, config{Environment: "stage", Dir: "/data/stage/STAGE"}, c)

			// not resolved, if it's overridden
			t.Setenv("ENVT_STAGE", "")
			t.Setenv("ENVT_ENVIRONMENT", "")
			c = config{}
			_, err = f.WithEnvironment("prod").Load(file, &c)
			require.NoError(t, err)
			assert.Equal(t, config{Environment: "prod", Dir: "/data/prod/PROD"}, c)
		})
	}

	t.Run("error", func(t *testing.T) {
		t.Setenv("ENVT_STAGE", "")
		t.Setenv("ENVT_CONFIG_DIR", "")
		f, err := configloader.NewFactory(nil, []string{"testdata/environment"}, "ENVT_")
		require.NoError(t, err)

		var c config
		_, err = f.Load("source.yaml", &c)
		assert.EqualError(t, err, "environment variable not set: ENVT_STAGE")
	})
}

func TestFactory_EnvironmentField(t *testing.T) {
	type stage string
	type base struct {
		Environment string
	}
	type typed struct {
		Environment stage
		Dir         string
	}
	type inlined struct {
		base `yaml:",inline"`
		Dir  string
	}
	type pointer struct {
		*base `yaml:"-"`
		Dir   string
	}
	type number struct {
		Environment int
		Dir         string
	}

	load := func(t *testing.T, env, data string, config any) {
		t.Helper()
		file := filepath.Join(t.TempDir(), "config.yaml")
		require.NoError(t, os.WriteFile(file, []byte(data), 0o600))
		t.Setenv("ENVT_CONFIG_DIR", "")

		f, err := configloader.NewFactory(nil, nil, "ENVT_")
		require.NoError(t, err)
		_, err = f.WithEnvironment(env).Load(file, config)
		require.NoError(t, err)
	}
	const data = "environment: test\ndir: ${ENVIRONMENT}"

	var ty typed
	load(t, "", data, &ty)
	assert.Equal(t, typed{Environment: "test", Dir: "test"}, ty)
	load(t, "prod", data, &ty)
	assert.Equal(t, typed{Environment: "prod", Dir: "prod"}, ty)

	var in inlined
	load(t, "", data, &in)
	assert.Equal(t, inlined{base: base{Environment: "test"}, Dir: "test"}, in)
	load(t, "prod", data, &in)
	assert.Equal(t, inlined{base: base{Environment: "prod"}, Dir: "prod"}, in)

	// the field can't be used, but the variable can
	var p pointer
	load(t, "prod", "dir: ${ENVIRONMENT}", &p)
	assert.Equal(t, pointer{Dir: "prod"}, p)

	n := number{}
	load(t, "prod", "environment: 1\ndir: ${ENVIRONMENT}", &n)
	assert.Equal(t, number{Environment: 1, Dir: "prod"}, n)
}

func TestFactory_RelativeSearchDirs(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(dir)
	require.NoError(t, os.Mkdir("sub", 0o700))
	content := []byte("dir: ${SRC_CONFIG_DIR}/x")
	require.NoError(t, os.WriteFile("root.yaml", content, 0o600))
	require.NoError(t, os.WriteFile("sub/sub.yaml", content, 0o600))

	for file, expDir := range map[string]string{
		"root.yaml": dir,
		"sub.yaml":  filepath.Join(dir, "sub"),
	} {
		t.Run(file, func(t *testing.T) {
			t.Setenv("SRC_CONFIG_DIR", "")
			f, err := configloader.NewFactory(nil, []string{"", "sub"}, "SRC_")
			require.NoError(t, err)

			var c map[string]string
			abs, err := f.Load(file, &c)
			require.NoError(t, err)
			assert.Equal(t, filepath.Join(expDir, file), abs)
			assert.Equal(t, filepath.Join(expDir, "x"), c["dir"])
			assert.Equal(t, expDir, os.Getenv("SRC_CONFIG_DIR"))
		})
	}
}

func TestExpand(t *testing.T) {
	t.Setenv("EXP_ENV", "from-env")
	t.Setenv("EXP_BOTH", "from-env")
	t.Setenv("EXP_BRACE", "${other}")

	e := &configloader.Expander{
		Variables: map[string]string{
			"VAR":      "val",
			"EXP_BOTH": "from-var",
			"EMPTY":    "",
		},
		SecretProvider: secretMap{
			"s1":      "secret-value",
			"dollars": "a$b",
			"brace":   "a${b",
		},
	}

	tcases := []struct {
		val string
		exp string
		err string
	}{
		{val: "", exp: ""},
		{val: "plain", exp: "plain"},
		{val: "${VAR}", exp: "val"},
		{val: "${VAR}${VAR}/${VAR}", exp: "valval/val"},
		{val: "${EXP_ENV}", exp: "from-env"},
		{val: "${EXP_BOTH}", exp: "from-var"},
		{val: "${EMPTY}${NOT_SET_XYZ}${}", exp: ""},
		// only ${} is a variable
		{val: "$VAR", exp: "$VAR"},
		{val: "${VAR} $VAR $1 $$ $", exp: "val $VAR $1 $$ $"},
		{val: "^${VAR}$", exp: "^val$"},
		{val: "{VAR}", exp: "{VAR}"},
		// sources
		{val: "env://EXP_ENV", exp: "from-env"},
		{val: "env://EXP_${VAR}", err: "environment variable not set: EXP_val"},
		{val: "secret://s1", exp: "secret-value"},
		{val: "secret://dollars", exp: "a$b"},
		{val: "secret://brace", exp: "a${b"},
		{val: "secret://unknown", err: "unable to load secret: unknown: secret not found: unknown"},
		{val: "file://testdata/sources/password.txt", exp: "pa$$w0rd"},
		{val: "file://testdata/notfound.txt", err: "open testdata/notfound.txt: no such file or directory"},
		// only at the start
		{val: "see env://EXP_ENV", exp: "see env://EXP_ENV"},
		// sources inside of a string
		{val: "<${env://EXP_ENV}>", exp: "<from-env>"},
		{val: "<${secret://dollars}>", exp: "<a$b>"},
		{val: "<${file://testdata/sources/password.txt}>", exp: "<pa$$w0rd>"},
		{val: "<${env://NOT_SET_XYZ}>", err: "environment variable not set: NOT_SET_XYZ"},
		{val: "<${secret://unknown}>", err: "unable to load secret: unknown: secret not found: unknown"},
		{val: "<${file://testdata/notfound.txt}>", err: "open testdata/notfound.txt: no such file or directory"},
		// the errors must have the original value, and not the secret
		{val: "a${VAR", err: "unable to resolve variables: a${VAR"},
		{val: "${VAR} ${VAR", err: "unable to resolve variables: ${VAR} ${VAR"},
		{val: "${EXP_BRACE}", err: "unable to resolve variables: ${EXP_BRACE}"},
		{val: "${secret://s1}${EXP_BRACE}", err: "unable to resolve variables: ${secret://s1}${EXP_BRACE}"},
		{val: "${secret://brace}", err: "unable to resolve variables: ${secret://brace}"},
		{val: "${secret://s-${VAR}}", err: "unable to resolve variables: ${secret://s-${VAR}}"},
	}
	for _, tc := range tcases {
		t.Run(tc.val, func(t *testing.T) {
			val, err := e.Expand(tc.val)
			if tc.err != "" {
				assert.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.exp, val)
		})
	}
}

func TestExpandAll_Types(t *testing.T) {
	t.Parallel()

	type text string
	type inner struct {
		Value string
	}
	type target struct {
		Text    text
		Any     any
		AnyNil  any
		AnyInt  any
		List    []any
		Array   [2]string
		Structs []inner
		Ptr     *string
		PtrPtr  **inner
		NilPtr  *inner
		Maps    map[string]map[string][]string
		AnyMap  map[string]any
		IntMap  map[int]text
		NilMap  map[string]string
		Bytes   []byte
		Keys    map[string]string

		// unexported fields can't be modified, and must not panic
		str  string
		mp   map[string]string
		ifc  any
		list []string
	}

	e := &configloader.Expander{
		Variables: map[string]string{
			"A": "a",
		},
	}
	newStr := func(s string) *string { return &s }
	newTarget := func(val, private string) *target {
		ptr := &inner{Value: val}
		return &target{
			Text:    text(val),
			Any:     val,
			AnyInt:  1,
			List:    []any{val, 1, nil, []any{val}, map[string]any{"k": val}, &inner{Value: val}, inner{Value: val}},
			Array:   [2]string{val, "b"},
			Structs: []inner{{Value: val}},
			Ptr:     newStr(val),
			PtrPtr:  &ptr,
			Maps: map[string]map[string][]string{
				"k1": {
					"k2": {val},
				},
			},
			AnyMap: map[string]any{
				"nil":  nil,
				"int":  1,
				"list": []any{val},
				"map":  map[any]any{"k": val},
				"text": text(val),
			},
			IntMap: map[int]text{
				1: text(val),
			},
			Bytes: []byte("${A}"),
			Keys: map[string]string{
				"${A}": val,
			},
			str:  private,
			mp:   map[string]string{"k": private},
			ifc:  private,
			list: []string{private},
		}
	}

	c := newTarget("${A}", "${A}")
	require.NoError(t, e.ExpandAll(c))
	assert.Equal(t, newTarget("a", "${A}"), c)
}

func TestExpandAll_Errors(t *testing.T) {
	t.Parallel()

	const (
		invalid = "${A"
		msg     = "unable to resolve variables: ${A"
	)
	e := &configloader.Expander{}

	tcases := map[string]any{
		"string":    &struct{ S string }{invalid},
		"slice":     &[]string{invalid},
		"interface": &struct{ S any }{invalid},
		"map":       map[string]string{"k": invalid},
		"struct":    map[string]struct{ S string }{"k": {invalid}},
	}
	for name, obj := range tcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.EqualError(t, e.ExpandAll(obj), msg)
		})
	}

	// nothing to expand
	assert.NoError(t, e.ExpandAll(nil))
	assert.NoError(t, e.ExpandAll((*struct{})(nil)))
	assert.NoError(t, e.ExpandAll(1))
}

func setSecretProvider(t *testing.T, p configloader.SecretProvider) {
	t.Helper()
	prev := configloader.SecretProviderInstance
	configloader.SecretProviderInstance = p
	t.Cleanup(func() {
		configloader.SecretProviderInstance = prev
	})
}

// countingSecrets counts the calls
type countingSecrets struct {
	calls int
}

func (c *countingSecrets) GetSecret(string) (string, error) {
	c.calls++
	return "stage", nil
}

// TestFactory_EnvironmentOnce verifies that Environment is expanded only once
func TestFactory_EnvironmentOnce(t *testing.T) {
	type config struct {
		Environment string `yaml:"environment"`
		Dir         string `yaml:"dir"`
	}
	t.Setenv("ENVT_CONFIG_DIR", "")
	t.Setenv("ENVIRONMENT", "stage")

	load := func(t *testing.T, env, value string) (config, int) {
		t.Helper()
		file := filepath.Join(t.TempDir(), "config.yaml")
		data := "environment: " + value + "\ndir: ${ENVIRONMENT}"
		require.NoError(t, os.WriteFile(file, []byte(data), 0o600))

		f, err := configloader.NewFactory(nil, nil, "ENVT_")
		require.NoError(t, err)
		var secrets countingSecrets
		var c config
		_, err = f.WithEnvironment(env).WithSecretProvider(&secrets).Load(file, &c)
		require.NoError(t, err)
		return c, secrets.calls
	}

	tcases := []struct {
		name  string
		env   string
		value string
		exp   string
		calls int
	}{
		{name: "variable", value: "${ENVIRONMENT}-blue", exp: "stage-blue"},
		{name: "secret", value: "secret://env", exp: "stage", calls: 1},
		{name: "WithEnvironment", env: "${ENVIRONMENT}-blue", value: "test", exp: "stage-blue"},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			c, calls := load(t, tc.env, tc.value)
			assert.Equal(t, config{Environment: tc.exp, Dir: tc.exp}, c)
			assert.Equal(t, tc.calls, calls)
		})
	}
}

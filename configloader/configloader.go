package configloader

import (
	"cmp"
	"io/fs"
	"maps"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"strings"
	"sync"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/fileutil/resolve"
	"github.com/effective-security/x/netutil"
	"github.com/effective-security/xlog"
	yamlcfg "go.uber.org/config"
	"gopkg.in/yaml.v3"
)

var logger = xlog.NewPackageLogger("github.com/effective-security/x", "configloader")

const (
	unknownUserName  = "unknown"
	hostmapSuffix    = ".hostmap"
	environmentField = "Environment"

	// names of the variables
	varHostname             = "HOSTNAME"
	varNodename             = "NODENAME"
	varLocalIP              = "LOCALIP"
	varUser                 = "USER"
	varNormalizedUser       = "NORMALIZED_USER"
	varEnvironment          = "ENVIRONMENT"
	varEnvironmentUppercase = "ENVIRONMENT_UPPERCASE"
	varConfigDir            = "CONFIG_DIR"
)

// Factory loads configuration files. It is not safe for concurrent use.
type Factory struct {
	nodeInfo    netutil.NodeInfo
	envPrefix   string
	environment string
	overrideCfg string
	searchDirs  []string
	user        *string

	secrets      SecretProvider
	readFile     FileReader
	configReader FileReader
}

// exportedDirs has the values of CONFIG_DIR variables set by Load,
// to tell them from the values set by the user.
var (
	exportedDirs     = map[string]string{}
	exportedDirsLock sync.Mutex
)

// NewFactory returns new configuration factory.
// If nodeInfo is nil, then it's created for the current host.
// searchDirs are the folders to look for config files with a relative name.
// envPrefix selects the environment variables available for interpolation,
// for example MYAPP_
func NewFactory(nodeInfo netutil.NodeInfo, searchDirs []string, envPrefix string) (*Factory, error) {
	var err error
	if nodeInfo == nil {
		nodeInfo, err = netutil.NewNodeInfo(nil)
		if err != nil {
			return nil, err
		}
	}

	return &Factory{
		searchDirs: searchDirs,
		nodeInfo:   nodeInfo,
		envPrefix:  envPrefix,
	}, nil
}

// WithSecretProvider allows to specify provider for secret:// values
func (f *Factory) WithSecretProvider(p SecretProvider) *Factory {
	f.secrets = p
	return f
}

// WithFileReader allows to restrict the files that file:// values can read,
// see FilesIn. By default, any file can be read.
// It's not used for the config files, see WithConfigReader.
func (f *Factory) WithFileReader(r FileReader) *Factory {
	f.readFile = r
	return f
}

// WithConfigReader allows to check the config files as they are read, for
// example to refuse a pipe or a large file. The reader is called with the
// absolute name of the config, of its hostmap, and of each override that is
// applied. It's called once for each of them, or twice for a file that is both
// the override of the host and the one of WithOverride. The content that it
// returns is parsed, and the factory does not open the files itself.
//
// The reader must open the file once, and check the open file and not its
// name: otherwise the file can be replaced between the check and the read.
//
// The hostmap is optional: the reader must return an error that matches
// fs.ErrNotExist if the file does not exist. By default, or if r is nil, the
// files are read by os.ReadFile, without a limit.
func (f *Factory) WithConfigReader(r FileReader) *Factory {
	f.configReader = r
	return f
}

// readConfig reads a config file, a hostmap or an override
func (f *Factory) readConfig(name string) ([]byte, error) {
	if f.configReader != nil {
		return f.configReader(name)
	}
	return os.ReadFile(name)
}

// WithOverride allows to specify additional override config file.
// It's applied last, and a relative name is resolved against searchDirs.
func (f *Factory) WithOverride(file string) *Factory {
	f.overrideCfg = file
	return f
}

// WithEnvironment allows to override environment in Configuration.
// It sets ${ENVIRONMENT} variable and Environment field, if config has one.
func (f *Factory) WithEnvironment(environment string) *Factory {
	f.environment = environment
	return f
}

// GetAbsFilename returns absolute path for the file
// from the relative path to projFolder
func GetAbsFilename(file, projFolder string) (string, error) {
	if !filepath.IsAbs(projFolder) {
		wd, err := os.Getwd() // package dir
		if err != nil {
			return "", errors.WithMessage(err, "unable to determine current directory")
		}

		projFolder, err = filepath.Abs(filepath.Join(wd, projFolder))
		if err != nil {
			return "", errors.WithMessagef(err, "unable to determine project directory: %q", projFolder)
		}
	}

	return filepath.Join(projFolder, file), nil
}

// Load will load the configuration from the named config file,
// apply any overrides, and resolve relative directory locations.
func (f *Factory) Load(configFile string, config any) (absConfigFile string, err error) {
	return f.LoadForHostName(configFile, "", config)
}

// LoadForHostName will load the configuration from the named config file for specified host name,
// apply any overrides, and resolve relative directory locations.
//
// The format is selected by the file extension: .json, .toml, or YAML for any other.
// For all formats, the config must have `yaml` tags, and an unknown key is an error.
func (f *Factory) LoadForHostName(configFile, hostnameOverride string, config any) (absConfigFile string, err error) {
	logger.KV(xlog.TRACE, "cfg", configFile, "hostname", hostnameOverride)

	configFile, baseDir, err := f.ResolveConfigFile(configFile)
	if err != nil {
		return "", err
	}

	logger.KV(xlog.DEBUG, "cfg", configFile, "baseDir", baseDir)

	err = f.load(configFile, hostnameOverride, baseDir, config)
	if err != nil {
		return "", err
	}

	variables := f.getVariableValues()

	envName := f.envPrefix + varConfigDir
	variables[envName], err = exportConfigDir(envName, baseDir)
	if err != nil {
		return configFile, err
	}

	expander := &Expander{
		Variables:      variables,
		SecretProvider: f.secrets,
		ReadFile:       f.readFile,
	}

	// the environment must be resolved before it's used in other values
	field, hasField := stringField(config, environmentField)
	environment := f.environment
	if environment == "" && hasField {
		environment = field.String()
	}
	environment, err = expander.Expand(environment)
	if err != nil {
		return configFile, err
	}
	variables[varEnvironment] = environment
	variables[varEnvironmentUppercase] = strings.ToUpper(environment)
	if f.envPrefix != "" {
		// the environment variables of the process win
		name := f.envPrefix + varEnvironment
		variables[name] = cmp.Or(variables[name], environment)
		upper := f.envPrefix + varEnvironmentUppercase
		variables[upper] = cmp.Or(variables[upper], strings.ToUpper(variables[name]))
	}

	if hasField {
		// it's already expanded, and must not be expanded again
		field.SetString("")
		defer field.SetString(environment)
	}

	err = expander.ExpandAll(config)
	if err != nil {
		return configFile, err
	}

	return configFile, nil
}

// exportConfigDir returns the value of CONFIG_DIR variable: the one set by the
// user in the environment, or else baseDir.
//
// baseDir is also set in the environment, as other config files, loaded by
// UnmarshalAndExpand, may use the variable. It's set only by the first Load.
func exportConfigDir(envName, baseDir string) (string, error) {
	// the variable and the map must be changed together
	exportedDirsLock.Lock()
	defer exportedDirsLock.Unlock()

	val := os.Getenv(envName)
	if val == "" {
		if err := os.Setenv(envName, baseDir); err != nil {
			return "", errors.Wrapf(err, "unable to set %s", envName)
		}
		exportedDirs[envName] = baseDir
		return baseDir, nil
	}
	if exportedDirs[envName] == val {
		// it's the folder of another config
		return baseDir, nil
	}
	return val, nil
}

// stringField returns a settable field of string kind,
// or false if obj does not have it.
func stringField(obj any, name string) (reflect.Value, bool) {
	v := reflect.Indirect(reflect.ValueOf(obj))
	if v.Kind() != reflect.Struct {
		return reflect.Value{}, false
	}
	sf, ok := v.Type().FieldByName(name)
	if !ok {
		return reflect.Value{}, false
	}
	field, err := v.FieldByIndexErr(sf.Index)
	if err != nil {
		// the field is in embedded struct, which is nil
		return reflect.Value{}, false
	}
	return field, field.Kind() == reflect.String && field.CanSet()
}

// Hostmap provides overrides info
type Hostmap struct {
	// Override is a map of host name to file location
	Override map[string]string
}

// load will attempt to load the configuration from the supplied filename.
// Then the overrides are applied, in order: for the host from the hostmap
// file, and the one specified by WithOverride.
func (f *Factory) load(configFilename, hostnameOverride, baseDir string, config any) error {
	files := []string{configFilename}

	hostCfg, err := f.hostOverride(configFilename, hostnameOverride, baseDir)
	if err != nil {
		return err
	}
	if hostCfg != "" {
		files = append(files, hostCfg)
	}

	if len(f.overrideCfg) > 0 {
		overrideCfg, _, err := f.ResolveConfigFile(f.overrideCfg)
		if err != nil {
			return err
		}
		logger.KV(xlog.TRACE, "override", overrideCfg)
		files = append(files, overrideCfg)
	}

	ops := make([]yamlcfg.YAMLOption, 0, len(files))
	for _, file := range files {
		data, err := f.readConfig(file)
		if err != nil {
			return errors.Wrap(err, "failed to load configuration: unable to read file")
		}
		src, err := configSource(file, data)
		if err != nil {
			return errors.WithMessage(err, "failed to load configuration")
		}
		ops = append(ops, src)
	}

	provider, err := yamlcfg.NewYAML(ops...)
	if err != nil {
		return errors.Wrap(err, "failed to load configuration")
	}

	err = provider.Get(yamlcfg.Root).Populate(config)
	if err != nil {
		return errors.Wrap(err, "failed to parse configuration")
	}

	return nil
}

// hostOverride returns the override file for the host, as defined in the
// hostmap file, or an empty string. The hostname is derived from [in order]
//  1. the hostnameOverride parameter if not ""
//  2. the value of {envPrefix}HOSTNAME environment variable, if not ""
//  3. the OS supplied hostname
func (f *Factory) hostOverride(configFilename, hostnameOverride, baseDir string) (string, error) {
	hmapraw, err := f.readConfig(configFilename + hostmapSuffix)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		return "", errors.Wrap(err, "failed to read hostmap file")
	}

	var hmap Hostmap
	err = yaml.Unmarshal(hmapraw, &hmap)
	if err != nil {
		return "", errors.Wrapf(err, "failed to load hostmap file")
	}

	hn := hostnameOverride
	if hn == "" && f.envPrefix != "" {
		hn = os.Getenv(f.envPrefix + varHostname)
	}
	if hn == "" {
		hn, err = os.Hostname()
		if err != nil {
			logger.KV(xlog.ERROR, "reason", "hostname", "err", err)
		}
	}

	override := hmap.Override[hn]
	if hn == "" || override == "" {
		return "", nil
	}
	override, err = resolve.File(override, baseDir)
	if err != nil {
		return "", errors.WithMessagef(err, "failed to resolve file")
	}
	logger.KV(xlog.TRACE, "hostname", hn, "override", override)
	return override, nil
}

// getVariableValues returns the variables for interpolation,
// except the environment, which depends on them.
func (f *Factory) getVariableValues() map[string]string {
	builtin := map[string]string{
		varHostname:       f.nodeInfo.HostName(),
		varNodename:       f.nodeInfo.NodeName(),
		varLocalIP:        f.nodeInfo.LocalIP(),
		varUser:           f.userName(),
		varNormalizedUser: f.normalizedUserName(),
	}
	ret := maps.Clone(builtin)

	if len(f.envPrefix) > 0 {
		for _, x := range os.Environ() {
			env, val, _ := strings.Cut(x, "=")
			if strings.HasPrefix(env, f.envPrefix) {
				logger.KV(xlog.DEBUG, "set", env)
				ret[env] = val
			}
		}

		// the prefixed copies, unless they are set in the environment
		if user := ret[f.envPrefix+varUser]; user != "" {
			builtin[varNormalizedUser] = normalizeUserName(user)
		}
		for k, v := range builtin {
			name := f.envPrefix + k
			ret[name] = cmp.Or(ret[name], v)
		}
	}

	return ret
}

// ResolveConfigFile returns absolute path for the config file, and its base
// folder: the search folder where the file was found, or the folder of the
// file if it's already absolute. It panics if configFile is empty.
func (f *Factory) ResolveConfigFile(configFile string) (absConfigFile, baseDir string, err error) {
	if configFile == "" {
		panic("config file not provided!")
		//configFile = ConfigFileName
	}

	if filepath.IsAbs(configFile) {
		// for absolute, use the folder containing the config file
		baseDir = filepath.Dir(configFile)
		absConfigFile = configFile
		return
	}

	for _, dir := range f.searchDirs {
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return "", "", errors.WithMessagef(err, "unable to resolve directory: %q", dir)
		}
		absConfigFile, err = resolve.File(configFile, absDir)
		if err == nil && absConfigFile != "" {
			logger.KV(xlog.DEBUG, "resolved", absConfigFile)
			return absConfigFile, absDir, nil
		}
	}

	return "", "", errors.Errorf("file %q not found in [%s]", configFile, strings.Join(f.searchDirs, ","))
}

func (f *Factory) userName() string {
	if f.user == nil {
		userName := userName()
		f.user = &userName
	}
	return *f.user
}

func (f *Factory) normalizedUserName() string {
	return normalizeUserName(f.userName())
}

func normalizeUserName(name string) string {
	return strings.ReplaceAll(name, ".", "")
}

func userName() string {
	u, err := user.Current()
	if err != nil {
		logger.KV(xlog.ERROR, "reason", "current_user", "err", err)
		return unknownUserName
	}
	return u.Username
}

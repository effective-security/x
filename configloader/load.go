package configloader

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/cockroachdb/errors"
	"gopkg.in/yaml.v3"
)

const (
	// FileSource specifies to load config from a file
	FileSource = "file://"
	// EnvSource specifies to load config from an environment variable
	EnvSource = "env://"
	// SecretSource specifies to load config from a secret manager
	SecretSource = "secret://"

	// eol are the characters removed from the end of a file
	eol = "\r\n"
)

// SecretProvider is an interface to provide secrets
type SecretProvider interface {
	GetSecret(name string) (string, error)
}

// SecretProviderInstance is the process-global SecretProvider used by
// ExpandAll, UnmarshalAndExpand and ResolveValue. Factory does not use it,
// see Factory.WithSecretProvider. It must be set before any of them is called,
// as it's not protected from concurrent use. Prefer Expander, which has its own.
var SecretProviderInstance SecretProvider

// ResolveValue returns value loaded from file://, env:// or secret://,
// using SecretProviderInstance for secrets.
// Any other value is returned as is.
func ResolveValue(val string) (string, error) {
	return ResolveValueWithSecrets(val, SecretProviderInstance)
}

// ResolveValueWithSecrets returns value loaded from file://, env:// or secret://,
// using the specified loader for secrets.
// See Expander.ResolveValue.
func ResolveValueWithSecrets(val string, loader SecretProvider) (string, error) {
	e := Expander{SecretProvider: loader}
	return e.ResolveValue(val)
}

// ResolveValue returns value loaded from file://, env:// or secret://.
// Any other value is returned as is, and ${} is not expanded.
//
// New line characters at the end of the file are removed, and a relative file
// name is resolved from the current directory.
// An environment variable that is not set, or is empty, is an error.
func (f *Expander) ResolveValue(val string) (string, error) {
	if name, ok := strings.CutPrefix(val, FileSource); ok {
		read := f.ReadFile
		if read == nil {
			read = readFile
		}
		data, err := read(name)
		if err != nil {
			return val, err
		}
		return strings.TrimRight(string(data), eol), nil
	}

	if name, ok := strings.CutPrefix(val, EnvSource); ok {
		env := os.Getenv(name)
		if env == "" {
			return "", errors.Errorf("environment variable not set: %s", name)
		}
		return env, nil
	}

	if name, ok := strings.CutPrefix(val, SecretSource); ok {
		if f.SecretProvider == nil {
			return "", errors.Errorf("secret loader not provided: unable to expand: %s", val)
		}
		sec, err := f.SecretProvider.GetSecret(name)
		if err != nil {
			return val, errors.WithMessagef(err, "unable to load secret: %s", name)
		}
		return sec, nil
	}

	return val, nil
}

// UnmarshalAndExpand loads JSON, TOML or YAML file to an interface and expands variables.
// See Unmarshal and ExpandAll.
func UnmarshalAndExpand(file string, v any) error {
	e := Expander{SecretProvider: SecretProviderInstance}
	return e.UnmarshalAndExpand(file, v)
}

// UnmarshalAndExpand loads JSON, TOML or YAML file to an interface and expands variables.
// Unlike the function with the same name, it does not use the global SecretProviderInstance.
func (f *Expander) UnmarshalAndExpand(file string, v any) error {
	err := Unmarshal(file, v)
	if err != nil {
		return err
	}

	return f.ExpandAll(v)
}

// Unmarshal loads JSON, TOML or YAML file to an interface, without expansion.
// The format is selected by the file extension: .json, .toml, or YAML for any other.
// JSON uses `json` tags, TOML and YAML use `yaml` tags.
// If the file is already open, or must be checked, then read it and use UnmarshalData.
func Unmarshal(file string, v any) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return errors.WithMessage(err, "unable to read file")
	}
	return UnmarshalData(file, data, v)
}

// UnmarshalData loads the content of JSON, TOML or YAML file to an interface,
// as Unmarshal does, without reading the file. The name selects the format by
// its extension, and is used in the errors; the file is not opened, and may
// not exist. To expand the values, call Expander.ExpandAll after it.
func UnmarshalData(name string, data []byte, v any) error {
	switch fileExt(name) {
	case extJSON:
		if err := json.Unmarshal(data, v); err != nil {
			return errors.WithMessagef(err, "unable parse JSON: %s", name)
		}
	case extTOML:
		return unmarshalTOML(name, data, v)
	default:
		if err := yaml.Unmarshal(data, v); err != nil {
			return errors.WithMessagef(err, "unable parse YAML: %s", name)
		}
	}
	return nil
}

// Marshal saves object to file, readable only by its owner.
// The file is replaced, and is not changed if there is an error.
// The format is selected by the file extension, as in Unmarshal.
func Marshal(fn string, value any) error {
	var data []byte
	var err error
	switch fileExt(fn) {
	case extJSON:
		data, err = json.MarshalIndent(value, "", "  ")
	case extTOML:
		data, err = marshalTOML(value)
	default:
		data, err = yaml.Marshal(value)
	}

	if err != nil {
		return errors.WithMessage(err, "failed to encode")
	}

	return writeConfigFile(fn, data)
}

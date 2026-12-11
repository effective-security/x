package configloader

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/cockroachdb/errors"
	"github.com/pelletier/go-toml/v2"
	yamlcfg "go.uber.org/config"
	"gopkg.in/yaml.v3"
)

// File extensions, as returned by fileExt. Any other extension is YAML.
const (
	extJSON = ".json"
	extTOML = ".toml"
)

// exactNumbers decodes JSON numbers to json.Number,
// so large integers are not rounded to float64.
var exactNumbers = jsonv2.WithUnmarshalers(
	jsonv2.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *any) error {
		if dec.PeekKind() != '0' {
			return errors.ErrUnsupported
		}
		raw, err := dec.ReadValue()
		if err != nil {
			return err
		}
		*v = json.Number(raw.String())
		return nil
	}),
)

func fileExt(file string) string {
	return strings.ToLower(filepath.Ext(file))
}

// configSource returns a source for the YAML provider. JSON and TOML files
// are decoded first, so that they merge with a file in any other format.
func configSource(file string) (yamlcfg.YAMLOption, error) {
	var decode func(string, []byte) (any, error)

	switch fileExt(file) {
	case extJSON:
		decode = decodeJSON
	case extTOML:
		decode = decodeTOML
	default:
		return yamlcfg.File(file), nil
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, errors.WithMessage(err, "unable to read file")
	}
	tree, err := decode(file, data)
	if err != nil {
		return nil, err
	}
	return yamlcfg.Static(tree), nil
}

func decodeJSON(file string, data []byte) (any, error) {
	var tree any
	if err := jsonv2.Unmarshal(data, &tree, exactNumbers); err != nil {
		return nil, errors.WithMessagef(err, "unable parse JSON: %s", file)
	}
	return tree, nil
}

func decodeTOML(file string, data []byte) (any, error) {
	tree := map[string]any{}
	if err := toml.Unmarshal(data, &tree); err != nil {
		var derr *toml.DecodeError
		if errors.As(err, &derr) {
			row, col := derr.Position()
			return nil, errors.WithMessagef(err, "unable parse TOML: %s:%d:%d", file, row, col)
		}
		return nil, errors.WithMessagef(err, "unable parse TOML: %s", file)
	}
	return tree, nil
}

// unmarshalTOML goes through YAML, so that the `yaml` tags of v apply and
// the same struct works with Factory.Load.
func unmarshalTOML(file string, data []byte, v any) error {
	tree, err := decodeTOML(file, data)
	if err != nil {
		return err
	}
	data, err = yaml.Marshal(tree)
	if err != nil {
		return errors.WithMessagef(err, "unable convert TOML: %s", file)
	}
	if err = yaml.Unmarshal(data, v); err != nil {
		return errors.WithMessagef(err, "unable parse TOML: %s", file)
	}
	return nil
}

// marshalTOML is the reverse of unmarshalTOML.
// Keys are sorted, and null values are omitted as TOML does not have null.
func marshalTOML(value any) ([]byte, error) {
	data, err := yaml.Marshal(value)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	tree := map[string]any{}
	if err = yaml.Unmarshal(data, &tree); err != nil {
		return nil, errors.WithMessage(err, "TOML document must be a struct or a map")
	}
	data, err = toml.Marshal(tree)
	return data, errors.WithStack(err)
}

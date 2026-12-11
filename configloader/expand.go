package configloader

import (
	"os"
	"reflect"
	"strings"

	"github.com/cockroachdb/errors"
)

const (
	varStart = "${"
	varEnd   = "}"
)

// Expander is used to expand variables in the input object
type Expander struct {
	// Variables are looked up before the environment variables of the process
	Variables map[string]string
	// SecretProvider resolves secret:// values
	SecretProvider SecretProvider
	// ReadFile reads file:// values. If it's nil, then any file can be read,
	// up to 16 MB. See FilesIn.
	ReadFile FileReader
}

// ExpandAll replace variables in the input object, using default Expander.
// The input object must be a pointer to a struct.
// If secrets are used, SecretProviderInstance must be set.
// See Expander.Expand for the syntax.
func ExpandAll(obj any) error {
	e := Expander{SecretProvider: SecretProviderInstance}
	return e.ExpandAll(obj)
}

// ExpandAll replaces variables in all strings of the input object: exported
// struct fields, slices, arrays, interfaces and map values. Map keys are not
// expanded. The input object must be a pointer, or a map.
func (f *Expander) ExpandAll(obj any) error {
	return f.expandValue(reflect.ValueOf(obj))
}

// Expand replaces variables in the input string, in two passes.
//
// First, each ${NAME} is replaced by the value from Variables, or else from
// the environment; a missing name becomes an empty string. ${env://NAME},
// ${file://path} and ${secret://name} are replaced by the resolved value,
// which must exist. Only the braced form is a variable, $NAME is not.
// A remaining "${" after that pass is an error: the brace is not closed,
// it's nested in another one, or the value itself contains "${".
//
// Second, if the result starts with env://, file:// or secret://,
// then it is resolved by ResolveValue.
func (f *Expander) Expand(s string) (string, error) {
	expanded, err := f.interpolate(s)
	if err != nil {
		return s, err
	}
	if strings.Contains(expanded, varStart) {
		// do not report the expanded value, as it may contain secrets
		return s, errors.Errorf("unable to resolve variables: %s", s)
	}
	return f.ResolveValue(expanded)
}

func (f *Expander) interpolate(s string) (string, error) {
	var b strings.Builder
	for {
		prefix, rest, found := strings.Cut(s, varStart)
		if !found {
			break
		}
		name, suffix, closed := strings.Cut(rest, varEnd)
		if !closed || strings.Contains(name, varStart) {
			// not closed, or nested: keep it, to be reported by Expand
			break
		}
		val, err := f.lookup(name)
		if err != nil {
			return "", err
		}
		b.WriteString(prefix)
		b.WriteString(val)
		s = suffix
	}
	b.WriteString(s)
	return b.String(), nil
}

// lookup returns the value for a name inside ${}
func (f *Expander) lookup(name string) (string, error) {
	for _, source := range []string{FileSource, EnvSource, SecretSource} {
		if strings.HasPrefix(name, source) {
			return f.ResolveValue(name)
		}
	}
	if val, ok := f.Variables[name]; ok {
		return val, nil
	}
	return os.Getenv(name), nil
}

func (f *Expander) expandValue(v reflect.Value) error {
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if err := f.expandValue(v.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if err := f.expandValue(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.String:
		if !v.CanSet() {
			return nil
		}
		val, err := f.Expand(v.String())
		if err != nil {
			return err
		}
		v.SetString(val)
	case reflect.Interface:
		if v.IsNil() || !v.CanSet() {
			return nil
		}
		val, err := f.expandCopy(v.Elem())
		if err != nil {
			return err
		}
		v.Set(val)
	case reflect.Map:
		if !v.CanInterface() {
			// unexported field can't be modified
			return nil
		}
		for _, key := range v.MapKeys() {
			val, err := f.expandCopy(v.MapIndex(key))
			if err != nil {
				return err
			}
			v.SetMapIndex(key, val)
		}
	default:
	}
	return nil
}

// expandCopy returns an expanded copy of a value in a map or an interface,
// as such values are not addressable and can't be modified in place.
func (f *Expander) expandCopy(val reflect.Value) (reflect.Value, error) {
	cpy := reflect.New(val.Type()).Elem()
	cpy.Set(val)
	return cpy, f.expandValue(cpy)
}

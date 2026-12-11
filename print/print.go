package print

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"reflect"
	stdslices "slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/slices"
	"github.com/olekukonko/tablewriter"
	"gopkg.in/yaml.v3"
)

const (
	formatYAML = "yaml"
	formatJSON = "json"
)

// CustomFn is a custom print function for a specific type.
// It takes precedence over the default print functions.
type CustomFn func(io.Writer, any)

// Printer is implemented by the types that print themselves
type Printer interface {
	Print(w io.Writer)
}

// Registry has custom print functions for specific types. The zero value is
// an empty registry, ready to use. It's safe for concurrent use.
//
// The functions of the package, such as RegisterType and Print, use the
// registry of the process. Use own Registry to have different functions for
// the same type, or not to affect other packages.
type Registry struct {
	lock  sync.RWMutex
	types map[reflect.Type]CustomFn
}

var defaultRegistry Registry

// RegisterType allows registering a custom print function for a specific type.
func (r *Registry) RegisterType(typ any, printFunc CustomFn) {
	r.lock.Lock()
	defer r.lock.Unlock()
	if r.types == nil {
		r.types = make(map[reflect.Type]CustomFn)
	}
	r.types[reflect.TypeOf(typ)] = printFunc
}

// FindRegistered finds a custom print function for a specific value.
func (r *Registry) FindRegistered(val any) (CustomFn, bool) {
	return r.FindRegisteredType(reflect.TypeOf(val))
}

// FindRegisteredType finds a custom print function for a specific type.
func (r *Registry) FindRegisteredType(typ reflect.Type) (CustomFn, bool) {
	r.lock.RLock()
	defer r.lock.RUnlock()
	res, ok := r.types[typ]
	return res, ok
}

// printCustom returns false if the value does not have a custom print function
func (r *Registry) printCustom(w io.Writer, value any) bool {
	if printFunc, found := r.FindRegistered(value); found {
		printFunc(w, value)
		return true
	}
	if pr, ok := value.(Printer); ok {
		pr.Print(w)
		return true
	}
	return false
}

// Object prints value to out in format, and ignores the errors.
func (r *Registry) Object(w io.Writer, format string, value any) {
	if format == formatYAML {
		Yaml(w, value)
	} else if format == formatJSON || !r.printCustom(w, value) {
		// Default to JSON
		JSON(w, value)
	}
}

// ObjectErr prints value to out in format, or returns an error.
// The errors of custom print functions are not known.
func (r *Registry) ObjectErr(w io.Writer, format string, value any) error {
	if format == formatYAML {
		return YamlErr(w, value)
	}
	if format == formatJSON || !r.printCustom(w, value) {
		// Default to JSON
		return JSONErr(w, value)
	}
	return nil
}

// Print value
func (r *Registry) Print(w io.Writer, value any) {
	if r.printCustom(w, value) {
		return
	}

	switch t := value.(type) {
	case []string:
		Strings(w, t)
	case map[string]string:
		Map(w, []string{"Key", "Value"}, t)
	default:
		JSON(w, value)
	}
}

// RegisterType allows registering a custom print function for a specific type,
// in the registry of the process. See Registry.
func RegisterType(typ any, printFunc CustomFn) {
	defaultRegistry.RegisterType(typ, printFunc)
}

// FindRegistered finds a custom print function for a specific value.
func FindRegistered(val any) (CustomFn, bool) {
	return defaultRegistry.FindRegistered(val)
}

// FindRegisteredType finds a custom print function for a specific type.
func FindRegisteredType(typ reflect.Type) (CustomFn, bool) {
	return defaultRegistry.FindRegisteredType(typ)
}

// JSON prints value to out, and ignores the errors. See JSONErr.
func JSON(w io.Writer, value any) {
	json, _ := json.MarshalIndent(value, "", "\t")
	_, _ = w.Write(json)
	_, _ = w.Write([]byte{'\n'})
}

// JSONErr prints value to out, or returns an error.
// Nothing is printed, if the value can't be encoded.
func JSONErr(w io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "\t")
	if err != nil {
		return errors.WithMessage(err, "unable to encode JSON")
	}
	_, err = w.Write(append(data, '\n'))
	return errors.WithMessage(err, "unable to print")
}

// Yaml prints value to out, and ignores the errors. See YamlErr.
func Yaml(w io.Writer, value any) {
	y, _ := yaml.Marshal(value)
	_, _ = w.Write(y)
}

// YamlErr prints value to out, or returns an error.
// Nothing is printed, if the value can't be encoded.
func YamlErr(w io.Writer, value any) (err error) {
	defer func() {
		// yaml panics if the type is not supported
		if r := recover(); r != nil {
			err = errors.Errorf("unable to encode YAML: %v", r)
		}
	}()
	data, err := yaml.Marshal(value)
	if err != nil {
		return errors.WithMessage(err, "unable to encode YAML")
	}
	_, err = w.Write(data)
	return errors.WithMessage(err, "unable to print")
}

// Object prints value to out in format, and ignores the errors. See ObjectErr.
func Object(w io.Writer, format string, value any) {
	defaultRegistry.Object(w, format, value)
}

// ObjectErr prints value to out in format, or returns an error.
// The errors of custom print functions are not known.
func ObjectErr(w io.Writer, format string, value any) error {
	return defaultRegistry.ObjectErr(w, format, value)
}

// Print value
func Print(w io.Writer, value any) {
	defaultRegistry.Print(w, value)
}

// Strings prints strings
func Strings(w io.Writer, res []string) {
	for _, r := range res {
		fmt.Fprintln(w, r)
	}
}

// Map prints map
func Map(w io.Writer, header []string, vals map[string]string) {
	table := tablewriter.NewTable(w)
	table.Header(header)

	for _, k := range stdslices.Sorted(maps.Keys(vals)) {
		_ = table.Append([]string{k, slices.StringUpto(vals[k], 80)})
	}

	_ = table.Render()
	fmt.Fprintln(w)
}

// Text prints text with indentation,
// keeping the first line without indentation if noFirstIndent is true
func Text(w io.Writer, doc string, indent string, noFirstIndent bool) {
	if doc == "" {
		return
	}
	parts := strings.Split(doc, "\n")
	for idx, part := range parts {
		if idx > 0 || !noFirstIndent {
			fmt.Fprint(w, indent)
		}
		fmt.Fprintln(w, part)
	}
}

// TextOneLine prints documentation text in one line
func TextOneLine(w io.Writer, doc string) {
	if doc == "" {
		return
	}
	parts := strings.Split(doc, "\n")
	lines := 0
	prevPartDot := false
	for _, part := range parts {
		part = strings.TrimSpace(part)
		size := len(part)
		if size > 0 {
			if lines > 0 {
				first, _ := utf8.DecodeRuneInString(part)
				if !prevPartDot && unicode.IsUpper(first) {
					fmt.Fprint(w, ".")
				}
				fmt.Fprint(w, " ")
			}
			fmt.Fprint(w, part)
			prevPartDot = part[size-1] == '.'
			lines++
		}
	}
	if lines > 0 && !prevPartDot {
		fmt.Fprint(w, ".")
	}
}

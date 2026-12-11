package enum

import (
	"sort"
	"strings"

	"github.com/cockroachdb/errors"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	nameSeparator = ","
	flagSeparator = "|"
)

type ProtoEnum interface {
	String() string
	Descriptor() protoreflect.EnumDescriptor
	Number() protoreflect.EnumNumber
}

// Enum interface for generic enum
type Enum interface {
	~int32
}

// Names interface for enum with names
type Names interface {
	Enum
	// NamesMap returns a map of enum values to their names
	NamesMap() map[int32]string
}

// DisplayNames interface for enum with display names
type DisplayNames interface {
	Names
	// DisplayNamesMap returns a map of enum values to their display names
	DisplayNamesMap() map[int32]string
}

// Values interface for enum with values
type Values interface {
	Enum
	// ValuesMap returns a map of enum names to their values
	ValuesMap() map[string]int32
}

// SupportedNames returns supported Enum values concatenated by ","
func SupportedNames[E Values]() string {
	var e E
	return NamesHelpString(e.ValuesMap())
}

// NamesHelpString returns supported Enum values concatenated by ","
func NamesHelpString(vals map[string]int32) string {
	var typs []string
	for typ := range vals {
		typs = append(typs, typ)
	}
	sort.Strings(typs)
	return strings.Join(typs, nameSeparator)
}

// Convert returns enum value from names.
// If multiple names are provided, the enum value is the bitwise OR of the values.
// An unknown name is ignored, see ParseStrict.
func Convert[E Values](names ...string) E {
	var res E
	values := res.ValuesMap()
	for _, name := range names {
		res |= E(values[name])
	}
	return res
}

// Parse returns enum value from names separated by | or ,
// An unknown name is ignored, see ParseStrict.
func Parse[E Values](val string) E {
	return Convert[E](splitNames(val)...)
}

// ParseStrict returns enum value from names, as Parse does, but the spaces
// around the names are trimmed, and an unknown or empty name is an error.
// Use it for the values that come from outside, such as user input.
func ParseStrict[E Values](val string) (E, error) {
	var res E
	values := res.ValuesMap()
	for _, name := range splitNames(val) {
		name = strings.TrimSpace(name)
		v, ok := values[name]
		if !ok {
			return 0, errors.Errorf("unknown value %q, supported: %s", name, NamesHelpString(values))
		}
		res |= E(v)
	}
	return res, nil
}

// splitNames splits names separated by | or ,
func splitNames(val string) []string {
	if strings.Contains(val, flagSeparator) {
		return strings.Split(val, flagSeparator)
	}
	return strings.Split(val, nameSeparator)
}

func SliceNames[E Names](vals []E) []string {
	if len(vals) == 0 {
		return []string{}
	}
	names := make([]string, len(vals))
	nm := vals[0].NamesMap()
	for i, val := range vals {
		names[i] = nm[int32(val)]
	}
	return names
}

func SliceNamesString[E Names](vals []E) string {
	return strings.Join(SliceNames(vals), nameSeparator)
}

func SliceDisplayNames[E DisplayNames](vals []E) []string {
	if len(vals) == 0 {
		return []string{}
	}
	names := make([]string, len(vals))
	nm := vals[0].DisplayNamesMap()
	for i, val := range vals {
		names[i] = nm[int32(val)]
	}
	return names
}

func SliceDisplayNamesString[E DisplayNames](vals []E) string {
	return strings.Join(SliceDisplayNames(vals), nameSeparator)
}

// FlagNames returns list of enum value names from flag value
func FlagNames[E Names](val E) []string {
	names := val.NamesMap()
	remaining := uint32(val)

	var vals []string
	for remaining != 0 {
		bit := remaining & -remaining // lowest set bit
		remaining &= remaining - 1    // clear lowest set bit

		if names[int32(bit)] != "" {
			vals = append(vals, names[int32(bit)])
		}
	}
	return vals
}

// FlagsInt returns list of enum values from flag
func FlagsInt[E Names](val E) []int32 {
	names := val.NamesMap()
	remaining := uint32(val)
	var vals []int32
	for remaining != 0 {
		bit := remaining & -remaining // lowest set bit
		remaining &= remaining - 1    // clear lowest set bit

		if names[int32(bit)] != "" {
			vals = append(vals, int32(bit))
		}
	}
	return vals
}

// Flags returns list of enum values from flag
func Flags[E Names](val E) []E {
	names := val.NamesMap()
	remaining := uint32(val)
	var vals []E
	for remaining != 0 {
		bit := remaining & -remaining // lowest set bit
		remaining &= remaining - 1    // clear lowest set bit

		if names[int32(bit)] != "" {
			vals = append(vals, E(bit))
		}
	}
	return vals
}

// BitMask returns bitwise OR of the values
func BitMask[E Enum](val []E) E {
	var res E
	for _, v := range val {
		res |= v
	}
	return res
}

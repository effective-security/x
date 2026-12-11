package values

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/xlog"
	"gopkg.in/yaml.v3"
)

// MapAny provides map of values
type MapAny map[string]any

func FromStruct(value any) MapAny {
	if value == nil {
		return nil
	}

	v := reflect.ValueOf(value)
	// Handle pointers
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		panic(fmt.Sprintf("expected struct, got %s", v.Kind()))
	}

	typ := v.Type()

	res := make(MapAny, v.NumField())
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		// Skip unexported struct fields that cannot be interfaced to avoid panics.
		if !field.CanInterface() {
			continue
		}
		res[typ.Field(i).Name] = field.Interface()
	}
	return res
}

// FromJSONErr returns map from json encoded object, or an error.
// Unlike FromJSON, it does not accept arrays and objects with duplicate names.
// An empty string and null return nil map.
func FromJSONErr(s string) (MapAny, error) {
	if s == "" {
		return nil, nil
	}
	var val MapAny
	if err := jsonv2.Unmarshal([]byte(s), &val); err != nil {
		return nil, errors.WithMessage(err, "unable to parse JSON")
	}
	return val, nil
}

// FromYAMLErr returns map from yaml encoded mapping, or an error.
// An empty string returns nil map.
func FromYAMLErr(s string) (MapAny, error) {
	var val MapAny
	if err := yaml.Unmarshal([]byte(s), &val); err != nil {
		return nil, errors.WithMessage(err, "unable to parse YAML")
	}
	return val, nil
}

// FromJSON returns map from json encoded string,
// this method does not return value on error, as the value is expected a valid JSON string.
// See FromJSONErr.
func FromJSON(s string) MapAny {
	var val MapAny
	if s != "" && s != "{}" && s != "[]" && s != "null" {
		err := json.Unmarshal([]byte(s), &val)
		if err != nil {
			logger.KV(xlog.DEBUG,
				"reason", "unmarshal",
				"val", s,
				"err", err.Error())
		}
	}
	return val
}

// FromYAML returns map from yaml encoded string,
// this method does not return value on error, as the value is expected a valid YAML string.
// See FromYAMLErr.
func FromYAML(s string) MapAny {
	var val MapAny
	if s != "" && s != "{}" && s != "[]" {
		err := yaml.Unmarshal([]byte(s), &val)
		if err != nil {
			logger.KV(xlog.DEBUG,
				"reason", "unmarshal",
				"val", s,
				"err", err.Error())
		}
	}
	return val
}

// To converts the values to the value pointed to by val.
func (c MapAny) To(val any) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return errors.WithStack(err)
	}

	d := json.NewDecoder(bytes.NewReader(raw))
	if err := d.Decode(val); err != nil {
		return errors.WithStack(err)
	}
	return nil
}

// JSON returns JSON encoded string. See JSONErr.
func (c MapAny) JSON() string {
	if len(c) == 0 {
		return ""
	}
	return JSON(c)
}

func (c MapAny) JSONIndent() string {
	return JSONIndent(c)
}

// JSONErr returns JSON encoded string, as JSON does,
// or an error if the map can't be encoded.
func (c MapAny) JSONErr() (string, error) {
	if len(c) == 0 {
		return "", nil
	}
	return JSONErr(c)
}

// YAMLErr returns YAML encoded string, as YAML does,
// or an error if the map can't be encoded.
func (c MapAny) YAMLErr() (res string, err error) {
	if len(c) == 0 {
		return "", nil
	}
	defer func() {
		// yaml panics if the type is not supported
		if r := recover(); r != nil {
			res, err = "", errors.Errorf("unable to encode YAML: %v", r)
		}
	}()
	raw, err := yaml.Marshal(c)
	if err != nil {
		return "", errors.WithMessage(err, "unable to encode YAML")
	}
	return string(raw), nil
}

// YAML returns YAML encoded string. See YAMLErr.
func (c MapAny) YAML() string {
	if len(c) == 0 {
		return ""
	}
	raw, _ := yaml.Marshal(c)
	return string(raw)
}

// Add adds a key-value pair to the map.
// Empty keys, nil, "" and empty collections are skipped.
// false and numeric zeros are stored.
func (c MapAny) Add(key string, value any) MapAny {
	if key == "" || value == nil {
		return c
	}
	if c == nil {
		c = make(MapAny)
	}
	if skipEmptyAdd(value) {
		return c
	}
	c[key] = value
	return c
}

func skipEmptyAdd(value any) bool {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String, reflect.Array, reflect.Slice, reflect.Map:
		return v.Len() == 0
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Pointer, reflect.UnsafePointer:
		return v.IsNil()
	default:
		return false
	}
}

// Has will return true if the map contains the key
func (c MapAny) Has(k string) bool {
	if c == nil {
		return false
	}
	_, ok := c[k]
	return ok
}

// String will return the value as a string,
// if the underlying type is not a string,
// it will try and co-oerce it to a string.
func (c MapAny) String(k string) string {
	if c == nil {
		return ""
	}
	return String(c[k])
}

// StringSlice returns slice of string values
func (c MapAny) StringSlice(k string) []string {
	if c == nil {
		return nil
	}
	return StringSlice(c[k])
}

// Bool will return the value as Bool
func (c MapAny) Bool(k string) bool {
	if c == nil {
		return false
	}
	return Bool(c[k])
}

// Time will return the value as Time
func (c MapAny) Time(k string) *time.Time {
	if c == nil {
		return nil
	}
	return Time(c[k])
}

// Int will return the value as an int
func (c MapAny) Int(k string) int {
	if c == nil {
		return 0
	}
	return Int(c[k])
}

// UInt64 will return the named value as an uint64
func (c MapAny) UInt64(k string) uint64 {
	if c == nil {
		return 0
	}
	return UInt64(c[k])
}

// Int64 will return the named value as an int64
func (c MapAny) Int64(k string) int64 {
	if c == nil {
		return 0
	}
	return Int64(c[k])
}

// Float64 will return the named value as a float64
func (c MapAny) Float64(k string) float64 {
	if c == nil {
		return 0
	}
	return Float64(c[k])
}

// Float32 will return the named value as a float32
func (c MapAny) Float32(k string) float32 {
	if c == nil {
		return 0
	}
	return Float32(c[k])
}

func (c MapAny) IsSlice(k string) bool {
	if c == nil {
		return false
	}
	return IsSlice(c[k])
}

func (c MapAny) Slice(k string) []any {
	if c == nil {
		return nil
	}
	return anySlice(c[k])
}

func anySlice(v any) []any {
	if v == nil {
		return nil
	}
	if s, ok := v.([]any); ok {
		return s
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return nil
	}
	out := make([]any, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

func (c MapAny) IsMap(k string) bool {
	if c == nil {
		return false
	}
	return IsMap(c[k])
}

func (c MapAny) Map(k string) MapAny {
	if c == nil {
		return nil
	}
	mapAny, ok := CastMapAny(c[k])
	if !ok {
		return nil
	}
	return mapAny
}

// GetOrSet returns existing value or set new value
func (c MapAny) GetOrSet(key string, getter func(key string) any) any {
	if c == nil {
		return nil
	}
	if v, ok := c[key]; ok {
		return v
	}
	v := getter(key)
	c[key] = v
	return v
}

// Shrink shrinks the map by removing empty keys,
// false and numeric zeros. See Shrink function.
func (c MapAny) Shrink() MapAny {
	return c.shrink(IsEmpty)
}

// ShrinkKeepZero shrinks the map by removing empty keys,
// but keeps false and numeric zeros. See ShrinkKeepZero function.
func (c MapAny) ShrinkKeepZero() MapAny {
	return c.shrink(isBlank)
}

func (c MapAny) shrink(isEmpty func(any) bool) MapAny {
	if c == nil {
		return nil
	}
	res := make(MapAny, len(c))
	for k, v := range c {
		sv := shrink(v, isEmpty)
		if sv != nil {
			res[k] = sv
		}
	}
	if len(res) == 0 {
		return nil
	}
	return res
}

// Extract extracts value from nested map using path of keys
func (c MapAny) Extract(path ...string) MapAny {
	if c == nil {
		return nil
	}

	m := c
	for _, prop := range path {
		obj, ok := m[prop]
		if !ok {
			m = nil
			break
		}
		objMap, ok := CastMapAny(obj)
		if !ok {
			m = nil
			break
		}
		m = objMap
	}

	return m
}

// RenameKeys renames the keys of the map recursively using the function f.
func (c MapAny) RenameKeys(keyName func(key string) string) MapAny {
	if c == nil {
		return nil
	}
	if keyName == nil {
		return c
	}

	result := make(MapAny, len(c))
	for k, obj := range c {
		renamedkey := keyName(k)
		if objMap, ok := CastMapAny(obj); ok {
			result[renamedkey] = objMap.RenameKeys(keyName)
		} else if objSlice, ok := obj.([]any); ok {
			var items []any
			for _, item := range objSlice {
				if itemMap, ok := CastMapAny(item); ok {
					items = append(items, itemMap.RenameKeys(keyName))
				} else {
					items = append(items, item)
				}
			}
			result[renamedkey] = items
		} else {
			result[renamedkey] = obj
		}
	}
	return result
}

// TraverseSubMaps traverses the map and its sub-maps, calling the function f for each sub-map.
func (c MapAny) TraverseSubMaps(f func(k string, v MapAny) (bool, error)) error {
	if c == nil {
		return nil
	}
	for k, obj := range c {
		if objMap, ok := CastMapAny(obj); ok {
			ok, err := f(k, objMap)
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
			err = objMap.TraverseSubMaps(f)
			if err != nil {
				return err
			}
		} else if objSlice, ok := obj.([]any); ok {
			for _, item := range objSlice {
				if itemMap, ok := CastMapAny(item); ok {
					err := itemMap.TraverseSubMaps(f)
					if err != nil {
						return err
					}
				}
			}
		} else if objSlice, ok := obj.([]MapAny); ok {
			for _, item := range objSlice {
				err := item.TraverseSubMaps(f)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Merge merges maps
func (c *MapAny) Merge(m MapAny) *MapAny {
	if *c == nil {
		*c = MapAny{}
	}
	for k, v := range m {
		(*c)[k] = v
	}
	return c
}

// Scan implements the Scanner interface.
func (c *MapAny) Scan(value any) error {
	if value == nil {
		*c = nil
		return nil
	}

	var s []byte
	switch vid := value.(type) {
	case []byte:
		s = vid
	case string:
		s = []byte(vid)
	default:
		return errors.Errorf("unsupported scan type: %T", value)
	}

	if len(s) == 0 {
		*c = MapAny{}
		return nil
	}
	return errors.WithStack(json.Unmarshal(s, c))
}

// Value implements the driver Valuer interface.
func (c MapAny) Value() (driver.Value, error) {
	if len(c) == 0 {
		return nil, nil
	}
	value, err := json.Marshal(c)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return string(value), nil
}

func (c MapAny) CanonicalJSON() ([]byte, error) {
	var buf bytes.Buffer
	if err := WriteCanonicalJSON(&buf, c); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (c MapAny) Keys() []string {
	keys := make([]string, 0, len(c))
	return slices.AppendSeq(keys, maps.Keys(c))
}

func (c MapAny) OrderedKeys() []string {
	keys := c.Keys()
	slices.Sort(keys)
	return keys
}

// Range range over map keys
func (c MapAny) Range(f func(k string, v any) bool) {
	if c == nil {
		return
	}
	for _, k := range c.Keys() {
		if !f(k, c[k]) {
			break
		}
	}
}

// OrderedRange range over map keys in order
func (c MapAny) OrderedRange(f func(k string, v any) bool) {
	if c == nil {
		return
	}
	for _, k := range c.OrderedKeys() {
		if !f(k, c[k]) {
			break
		}
	}
}

// CastMapAny casts any to MapAny,
// returns nil if the value is not a map[string]any or MapAny
func CastMapAny(v any) (MapAny, bool) {
	if v == nil {
		return nil, false
	}
	if mapAny, ok := v.(MapAny); ok {
		return mapAny, true
	}
	if mapAny, ok := v.(map[string]any); ok {
		return MapAny(mapAny), true
	}
	return nil, false
}

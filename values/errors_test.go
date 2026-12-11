package values_test

import (
	"encoding/json"
	"testing"

	"github.com/effective-security/x/values"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBool(t *testing.T) {
	t.Parallel()
	tcases := []struct {
		val string
		exp bool
		err bool
	}{
		{val: "true", exp: true},
		{val: "True", exp: true},
		{val: "TRUE", exp: true},
		{val: "1", exp: true},
		{val: "yes", exp: true},
		{val: "YES", exp: true},
		{val: " true\n", exp: true},
		{val: "false"},
		{val: "False"},
		{val: "0"},
		{val: "no"},
		{val: "", err: true},
		{val: "t", err: true},
		{val: "y", err: true},
		{val: "on", err: true},
		{val: "2", err: true},
		{val: "truee", err: true},
	}
	for _, tc := range tcases {
		res, err := values.ParseBool(tc.val)
		assert.Equal(t, tc.exp, res, "%q", tc.val)
		if tc.err {
			assert.Error(t, err, "%q", tc.val)
		} else {
			assert.NoError(t, err, "%q", tc.val)
		}

		// any other value is false
		assert.Equal(t, tc.exp, values.Bool(tc.val), "%q", tc.val)
		assert.Equal(t, tc.exp, values.MapAny{"k": tc.val}.Bool("k"), "%q", tc.val)
		assert.Equal(t, tc.exp, values.Bool([]any{tc.val}), "%q", tc.val)
	}

	_, err := values.ParseBool("On")
	assert.EqualError(t, err, `bool value must be true, 1, yes, false, 0 or no but got "On"`)
}

func TestJSONErr(t *testing.T) {
	t.Parallel()
	for _, val := range []any{
		nil,
		"<a>",
		1,
		[]string(nil),
		map[string]any{"b": 1, "a": []int{1}},
		struct{ Name string }{Name: "n"},
	} {
		// the same as without error
		res, err := values.JSONErr(val)
		require.NoError(t, err)
		assert.Equal(t, values.JSON(val), res)

		res, err = values.JSONIndentErr(val)
		require.NoError(t, err)
		assert.Equal(t, values.JSONIndent(val), res)
	}

	res, err := values.JSONErr(make(chan int))
	assert.EqualError(t, err, "unable to encode JSON: json: unsupported type: chan int")
	var unsupported *json.UnsupportedTypeError
	require.ErrorAs(t, err, &unsupported)
	assert.Empty(t, res)

	res, err = values.JSONIndentErr(func() {})
	assert.EqualError(t, err, "unable to encode JSON: json: unsupported type: func()")
	assert.Empty(t, res)
}

func TestMapAny_EncodeErr(t *testing.T) {
	t.Parallel()
	for _, m := range []values.MapAny{
		nil,
		{},
		{"a": "b", "c": []any{1, nil}, "d": values.MapAny{"e": false}},
	} {
		js, err := m.JSONErr()
		require.NoError(t, err)
		assert.Equal(t, m.JSON(), js)

		ym, err := m.YAMLErr()
		require.NoError(t, err)
		assert.Equal(t, m.YAML(), ym)
	}

	bad := values.MapAny{"a": make(chan int)}
	js, err := bad.JSONErr()
	assert.EqualError(t, err, "unable to encode JSON: json: unsupported type: chan int")
	assert.Empty(t, js)
	ym, err := bad.YAMLErr()
	assert.EqualError(t, err, "unable to encode YAML: cannot marshal type: chan int")
	assert.Empty(t, ym)
}

func TestFromJSONErr(t *testing.T) {
	t.Parallel()
	tcases := []struct {
		name string
		val  string
		exp  values.MapAny
		err  string
	}{
		{name: "empty"},
		{name: "null", val: "null"},
		{name: "object", val: "{}", exp: values.MapAny{}},
		{
			name: "nested",
			val:  `{"a":1,"b":{"c":[true,null,"x"]}}`,
			exp: values.MapAny{
				"a": float64(1),
				"b": map[string]any{
					"c": []any{true, nil, "x"},
				},
			},
		},
		{name: "array", val: "[]", err: "unable to parse JSON"},
		{name: "string", val: `"a"`, err: "unable to parse JSON"},
		{name: "cut", val: `{"a":1`, err: "unexpected EOF"},
		{name: "not JSON", val: "a: b", err: "unable to parse JSON"},
		{name: "more", val: `{"a":1}{"b":2}`, err: "unable to parse JSON"},
		{name: "duplicate", val: `{"a":1,"a":2}`, err: "duplicate object member name"},
		{name: "UTF-8", val: "{\"a\":\"\xff\"}", err: "invalid UTF-8"},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := values.FromJSONErr(tc.val)
			assert.Equal(t, tc.exp, m)
			if tc.err == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.err)
			}
		})
	}

	// not changed
	assert.Equal(t, values.MapAny{"a": float64(2)}, values.FromJSON(`{"a":1,"a":2}`))
}

func TestFromYAMLErr(t *testing.T) {
	t.Parallel()
	tcases := []struct {
		name string
		val  string
		exp  values.MapAny
		err  string
	}{
		{name: "empty"},
		{name: "null", val: "null"},
		{name: "mapping", val: "a: 1\nb: [x]", exp: values.MapAny{"a": 1, "b": []any{"x"}}},
		{name: "list", val: "- a", err: "unable to parse YAML"},
		{name: "invalid", val: "a: [", err: "unable to parse YAML"},
		{name: "duplicate", val: "a: 1\na: 2", err: "already defined"},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := values.FromYAMLErr(tc.val)
			assert.Equal(t, tc.exp, m)
			if tc.err == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.err)
			}
		})
	}
}

func TestShrinkKeepZero(t *testing.T) {
	t.Parallel()
	falseVal, text := false, "x"
	var nilPtr *int

	tcases := []struct {
		name string
		val  any
		exp  any
	}{
		{"nil", nil, nil},
		{"string", "", nil},
		{"false", false, false},
		{"zero", 0, 0},
		{"float", 0.0, 0.0},
		{"nil pointer", nilPtr, nil},
		{"pointer", &falseVal, false},
		{"pointer to string", &text, "x"},
		{"struct", struct{ A int }{}, struct{ A int }{}},
		{"slice", []any{0, "", nil, false, []any{}}, []any{0, false}},
		{"empty slice", []any{"", nil}, nil},
		{
			"map",
			map[string]any{
				"false": false,
				"zero":  0,
				"nil":   nil,
				"str":   "",
				"list":  []string{},
				"sub": map[string]any{
					"zero": 0,
					"str":  "",
				},
				"empty": map[string]any{
					"str": "",
				},
			},
			map[string]any{
				"false": false,
				"zero":  0,
				"sub": map[string]any{
					"zero": 0,
				},
			},
		},
		{"typed map", map[string]int{"a": 0, "b": 1}, map[string]int{"a": 0, "b": 1}},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.exp, values.ShrinkKeepZero(tc.val))
		})
	}

	m := values.MapAny{"off": false, "count": 0, "name": "", "tags": []string{""}}
	assert.Equal(t, values.MapAny{"off": false, "count": 0}, m.ShrinkKeepZero())
	assert.Nil(t, m.Shrink())
	assert.Nil(t, values.MapAny{"name": ""}.ShrinkKeepZero())
	assert.Nil(t, values.MapAny(nil).ShrinkKeepZero())
}

// TestShrink_TypedMap verifies the maps that panicked, as the type of the value is changed
func TestShrink_TypedMap(t *testing.T) {
	t.Parallel()
	one, zero := 1, 0

	for _, shrink := range []func(any) any{values.Shrink, values.ShrinkKeepZero} {
		assert.Equal(t,
			map[string][]string{"a": {"x", ""}},
			shrink(map[string][]string{"a": {"x", ""}, "b": {}, "c": nil, "d": {""}}))
		assert.Equal(t,
			map[string]values.MapAny{"a": {"x": 1}},
			shrink(map[string]values.MapAny{"a": {"x": 1, "y": ""}, "b": {}}))
	}
	assert.Equal(t,
		map[string]*int{"one": &one},
		values.Shrink(map[string]*int{"one": &one, "zero": &zero, "nil": nil}))
	assert.Equal(t,
		map[string]*int{"one": &one, "zero": &zero},
		values.ShrinkKeepZero(map[string]*int{"one": &one, "zero": &zero, "nil": nil}))
}

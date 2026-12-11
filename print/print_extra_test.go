package print_test

import (
	"bytes"
	"io"
	"reflect"
	"sync"
	"testing"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/print"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errWrite = errors.New("disk is full")

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errWrite }

type selfPrinter struct{ Name string }

func (selfPrinter) Print(w io.Writer) { _, _ = io.WriteString(w, "self") }

func TestErr(t *testing.T) {
	t.Parallel()
	val := map[string]string{"key": "value"}
	const expJSON = "{\n\t\"key\": \"value\"\n}\n"
	const expYAML = "key: value\n"

	tcases := []struct {
		name string
		fn   func(w io.Writer, val any) error
		old  func(w io.Writer, val any)
		exp  string
		err  string
	}{
		{
			name: "JSON",
			fn:   print.JSONErr,
			old:  print.JSON,
			exp:  expJSON,
			err:  "unable to encode JSON: json: unsupported type: chan int",
		},
		{
			name: "YAML",
			fn:   print.YamlErr,
			exp:  expYAML,
			old:  print.Yaml,
			err:  "unable to encode YAML: cannot marshal type: chan int",
		},
		{
			name: "Object JSON",
			fn: func(w io.Writer, val any) error {
				return print.ObjectErr(w, "json", val)
			},
			exp: expJSON,
			err: "unable to encode JSON: json: unsupported type: chan int",
		},
		{
			name: "Object YAML",
			fn: func(w io.Writer, val any) error {
				return print.ObjectErr(w, "yaml", val)
			},
			exp: expYAML,
			err: "unable to encode YAML: cannot marshal type: chan int",
		},
		{
			name: "Object default",
			fn: func(w io.Writer, val any) error {
				return print.ObjectErr(w, "", val)
			},
			exp: expJSON,
			err: "unable to encode JSON: json: unsupported type: chan int",
		},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			require.NoError(t, tc.fn(&buf, val))
			assert.Equal(t, tc.exp, buf.String())
			if tc.old != nil {
				// the same output
				buf.Reset()
				tc.old(&buf, val)
				assert.Equal(t, tc.exp, buf.String())
			}

			buf.Reset()
			require.EqualError(t, tc.fn(&buf, make(chan int)), tc.err)
			assert.Empty(t, buf.String())

			err := tc.fn(failWriter{}, val)
			require.ErrorIs(t, err, errWrite)
			assert.EqualError(t, err, "unable to print: disk is full")
		})
	}
}

func TestObjectErr_Custom(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	require.NoError(t, print.ObjectErr(&buf, "", selfPrinter{}))
	assert.Equal(t, "self", buf.String())

	// the format is specified
	buf.Reset()
	require.NoError(t, print.ObjectErr(&buf, "yaml", selfPrinter{Name: "n"}))
	assert.Equal(t, "name: \"n\"\n", buf.String())
}

func TestRegistry(t *testing.T) {
	t.Parallel()
	type custom struct{ Name string }

	var r print.Registry
	_, found := r.FindRegistered(custom{})
	assert.False(t, found)

	r.RegisterType(custom{}, func(w io.Writer, val any) {
		_, _ = io.WriteString(w, "custom "+val.(custom).Name)
	})
	_, found = r.FindRegistered(custom{})
	assert.True(t, found)
	_, found = r.FindRegisteredType(reflect.TypeFor[custom]())
	assert.True(t, found)

	val := custom{Name: "n"}
	tcases := []struct {
		name string
		fn   func(w io.Writer)
		exp  string
	}{
		{"Print", func(w io.Writer) { r.Print(w, val) }, "custom n"},
		{"Object", func(w io.Writer) { r.Object(w, "", val) }, "custom n"},
		{"Object YAML", func(w io.Writer) { r.Object(w, "yaml", val) }, "name: \"n\"\n"},
		{"ObjectErr", func(w io.Writer) { _ = r.ObjectErr(w, "", val) }, "custom n"},
		{"Printer", func(w io.Writer) { r.Print(w, selfPrinter{}) }, "self"},
		{"strings", func(w io.Writer) { r.Print(w, []string{"a", "b"}) }, "a\nb\n"},
		// not in the registry of the process
		{"global", func(w io.Writer) { print.Print(w, val) }, "{\n\t\"Name\": \"n\"\n}\n"},
	}
	for _, tc := range tcases {
		var buf bytes.Buffer
		tc.fn(&buf)
		assert.Equal(t, tc.exp, buf.String(), tc.name)
	}
	_, found = print.FindRegistered(val)
	assert.False(t, found)
}

func TestRegistry_Concurrent(t *testing.T) {
	t.Parallel()
	var r print.Registry
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			r.RegisterType("", func(io.Writer, any) {})
			r.Print(io.Discard, "")
		})
	}
	wg.Wait()
}

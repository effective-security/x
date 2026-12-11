package ctl

import (
	"reflect"

	"github.com/alecthomas/kong"
	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/values"
)

type boolPtrMapper struct{}

func (boolPtrMapper) Decode(ctx *kong.DecodeContext, target reflect.Value) error {
	peekType := ctx.Scan.Peek().Type
	if peekType == kong.FlagValueToken {
		token := ctx.Scan.Pop()
		switch v := token.Value.(type) {
		case string:
			val, err := values.ParseBool(v)
			if err != nil {
				return err
			}
			target.Set(reflect.ValueOf(&val))

		case bool:
			target.Set(reflect.ValueOf(&v))

		default:
			return errors.Errorf("expected bool but got %q (%T)", token.Value, token.Value)
		}
	} else {
		val := true
		target.Set(reflect.ValueOf(&val))
	}
	return nil
}

func (boolPtrMapper) IsBool() bool { return true }

var b bool

// BoolPtrMapper is an option to register a mapper to *bool type flag.
// The values are the same as in values.ParseBool.
var BoolPtrMapper = kong.TypeMapper(reflect.TypeOf(&b), boolPtrMapper{})

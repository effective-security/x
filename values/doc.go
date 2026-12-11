// Package values provides generic any-to-typed conversion and MapAny utilities.
//
// The conversions do not return errors: a value that can't be converted is the
// zero value of the type.
//
//	claims := values.FromJSON(`{"sub":"alice","exp":"1700000000","admin":"yes"}`)
//	claims.String("sub") // "alice"
//	claims.Int64("exp")  // 1700000000
//	claims.Bool("admin") // true
//	claims.Int("notfound") // 0
//
// If the input is from outside, use the functions that return an error, such as
// FromJSONErr, FromYAMLErr, JSONErr and ParseBool:
//
//	claims, err := values.FromJSONErr(body)
package values

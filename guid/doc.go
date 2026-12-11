// Package guid provides a simple GUID/UUID generator.
//
//	id := guid.MustCreate() // "b7c8a9d2-5f0e-4c7a-9a51-0d4f6c1e2b3a"
//
// It's deprecated, use the standard library in new code:
//
//	id := uuid.NewV4().String()
package guid

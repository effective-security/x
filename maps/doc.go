// Package maps provides generic map helpers and a typed wrapper around sync.Map.
//
//	ports := map[string]int{"http": 80, "https": 443, "admin": 8080}
//
//	public := maps.Filter(ports, func(_ string, port int) bool {
//		return port < 1024
//	})
//	maps.OrderedRange(public, func(name string, port int) bool {
//		fmt.Println(name, port)
//		return true // continue
//	})
//
//	var sessions maps.SyncMap[string, *Session]
//	sessions.Store("id", session)
//	s, ok := sessions.Load("id")
//
// Several entry points are deprecated in favor of the standard library:
// Keys/Values/OrderedKeys (maps + slices, Go 1.23) and Merge
// (maps.Clone/Copy). SyncMap remains useful because sync.Map is untyped.
package maps

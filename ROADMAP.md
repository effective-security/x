# ROADMAP

Bring `github.com/effective-security/x` in line with Go 1.27 and the current
standard library. Concrete bugs and security issues are in
[`FINDINGS.md`](FINDINGS.md). This file is the modernization plan.

The module already sets `go 1.27` in `go.mod`.

---

## 1. `encoding/json/v2` and `encoding/json/jsontext`

Go 1.27 stabilizes `encoding/json/v2` and `encoding/json/jsontext`. v2
rejects invalid UTF-8 and duplicate object names by default, takes
`Options`, and unmarshals faster. v1 `encoding/json` is implemented on
top of v2 and stays compatible.

Current v1 call sites:

| File | Use |
| --- | --- |
| `configloader/load.go` | `Unmarshal` / `Marshal` for `.json` files |
| `print/print.go` | `JSON` pretty-print |
| `values/value.go` | `JSON`, `JSONIndent`, `IndentJSON` |
| `values/mapany.go` | `FromJSON`, `To`, `Scan` / `Value` |
| `values/canonicaljson.go` | scalars + fallback `json.Marshal`, `Decoder.UseNumber` |

### Suggested work

1. **`configloader.Unmarshal` / `Marshal`**
   Switch JSON files to `jsonv2.Unmarshal` / `jsonv2.Marshal` with
   `jsonv2.Deterministic(true)` on write (stable key order) and
   `jsonv2.RejectUnknownMembers(false)` unless callers want strict
   structs. Use `jsonv2.MarshalWrite` to stream to the file instead of
   buffering then `WriteFile`.

2. **`values.FromJSON` / `MapAny.To` / SQL `Scan`**
   New APIs should return errors (v2’s default is the right contract).
   `FromJSONErr` is done, and is the one to use for attacker-controlled JSON.
   `MapAny.To` and `Scan` remain.

3. **`values.JSON` / `JSONIndent` / `print.JSON`**
   `jsonv2.Marshal` + `jsontext.WithIndent("\t")` (or `"  "`). The functions
   with errors (`values.JSONErr`, `print.JSONErr`) are done, on v1 to have the
   same output.

4. **`canonicaljson`**
   This is the highest-value v2 target. Today it re-encodes with v1
   `json.Marshal` then walks `any`. Replace the walk with
   `jsontext.Encoder` / `jsontext.Decoder`:
   - emit objects with keys sorted (the current contract);
   - use `jsonv2.Deterministic(true)` for the struct fallback;
   - keep the depth cap (1000) as a `jsontext` option or a manual counter.

   v2 `Deterministic` alone is **not** RFC 8785 (JCS): number formatting
   and `\u` escapes still differ. If anyone needs JCS, keep a dedicated
   encoder; otherwise document “sorted keys, v2 scalar encoding”.

5. **Do not blindly change the import**
   v2 defaults differ (UTF-8, duplicates, nil slice/map as empty vs
   `null`). Add tests before switching each call site. `GOEXPERIMENT=nojsonv2`
   is a temporary escape hatch only.

---

## 2. Generic methods (new in Go 1.27)

A method may now declare its own type parameters. Interface methods still
cannot. The useful places in this repo are concrete types that today
expose a family of typed helpers at package scope.

### `values.MapAny` — do this first

Replace the typed getters with generic methods on the map:

```go
func (c MapAny) Get[T any](key string) (T, bool)
func (c MapAny) GetOr[T any](key string, def T) T
func (c MapAny) MustGet[T any](key string) T // or panic → keep out of lib
```

Keep `String` / `Int` / `Bool` as wrappers so existing callers compile.
`Get[T]` should use the same coercion as `values.Int` / `String` via a
generic `Convert[T any](v any) (T, bool)`.

`FromStruct` can grow a generic constructor once tags are honored:

```go
func From[T any](v T) (MapAny, error)
```

### `maps.SyncMap`

Keep the typed wrapper: Go 1.27's `sync.Map` still accepts `any` keys and
values. Add typed versions of the methods the standard type already has:

```go
func (m *SyncMap[K, V]) Swap(key K, value V) (V, bool)
func (m *SyncMap[K, V]) CompareAndSwap(key K, old, new V) bool
func (m *SyncMap[K, V]) CompareAndDelete(key K, old V) bool
func (m *SyncMap[K, V]) Clear()
```

### `print`

```go
func Register[T any](fn func(io.Writer, T))
```

Removes `reflect.TypeOf` at the call site and the `any` cast inside
`CustomFn`. Keep `RegisterType` as a deprecated alias.

### `enum`

Package-level `Parse[E]`, `Convert[E]`, `FlagNames[E]` are already
generic functions; they cannot move onto the enum type unless each
concrete enum defines them. A small helper type works:

```go
type Of[E Values] struct{}
func (Of[E]) Parse(s string) (E, error) // ParseStrict
```

### `format` / `values` coalescing

`Select`, `NumbersCoalesce`, `format.Number` are already generic
functions. No method form is needed. `cmp.Or` (Go 1.22) can replace
`StringsCoalesce` / `NvlString` for comparable zeros.

---

## 3. Standard library that already replaced this code

Adopt these without waiting for new APIs. Deprecate the local names;
do not break callers in one cut.

| Local API | Stdlib (since) | Action |
| --- | --- | --- |
| `maps.Keys` / `Values` | `maps.Keys` / `maps.Values` iterators (1.23) | Return `iter.Seq` or collect with `slices.Collect` |
| `maps.Merge` | `maps.Copy` / `maps.Clone` (1.21) | `Clone` then `Copy` |
| `maps.OrderedKeys` | `slices.Sorted(maps.Keys(m))` (1.23) | One-liner |
| `slices.Contains` | `slices.Contains` (1.21) | Alias |
| `slices.*SlicesEqual` | `slices.Equal` (1.21) | Alias |
| `slices.CloneStrings` | `slices.Clone` (1.21) | Alias (nil-preserving) |
| `slices.Deduplicate` / `UniqueStrings` | `slices.Compact` after sort, or a set | Keep order-preserving helper |
| `slices.Uint64s` | `slices.Sort` (1.21) | Delete `sort.Interface` |
| `slices.Truncate` | `s[:min(n,len(s))]` | Keep if the `uint` API matters |
| `netutil.IsPrivateAddress` | `net.IP.IsPrivate` (1.17) + `IsLoopback` / `IsLinkLocalUnicast` | Thin wrapper |
| `netutil.IsAddrInUse` | `errors.Is` / `errors.As` | Rewrite |
| `guid.MustCreate` | `uuid.New` / `uuid.NewV4` / `uuid.NewV7` (1.27) | See §4 |
| `values.StringsCoalesce` | `cmp.Or` (1.22) | Alias |
| `format.NowFunc` / `flake.NowFunc` | keep (tests) | — |

---

## 4. New Go 1.27 packages this repo should use

### `uuid`

`guid.MustCreate` already delegates to `uuid.NewV4().String()`. Keep the
deprecated wrapper for source compatibility and direct new callers to
`uuid.NewV7` for time-sortable UUIDs or `uuid.NewV4` for random UUIDs.
The standard functions return values directly, so a parallel `Create`
API would add no capability.

Do not replace `flake` with UUID v7. Flake is a 64-bit sortable ID with
an explicit machine field; v7 is 128-bit and leaks time. They solve
different problems.

### `hash/maphash.Hasher`

`values` already has a hand-rolled `hasher` interface for XXH3.
`maphash.Hasher` / `ComparableHasher` is the stdlib contract for future
generic maps. Implement `Hasher` for `MapAny` (via canonical JSON or
`XXH3HashArgs*`) so callers can put maps in hash tables without
re-encoding ad hoc.

### `strings.CutLast` / `bytes.CutLast`

Use in `format.TextOneLine` and any “split from the right” helpers
instead of `LastIndex` + slice.

### `net/url.URL.Clone` / `Values.Clone`

Not needed in `urlutil`: the public URL must not have the query of the request.

### Experimental `simd`

Not a fit. This library is not compute-heavy. Revisit only if
`values.XXH3*` or `flake` ever needs a vectorized path.

---

## 5. Features worth adding (by package)

### `configloader`

- Bound `file://` to a list of folders by default, in a major version. It's
  optional now: `WithFileReader(FilesIn(...))`.
- Do not set `CONFIG_DIR` in the environment of the process, in a major version.
- `context.Context` on `SecretProvider.GetSecret`.

### `enum`

- `TextMarshaler` / `TextUnmarshaler` / `json.Marshaler` so enums work
  with json v2 without per-type boilerplate.
- Generic method form in §2 if you add a helper type.

### `fileutil/reloader`

- `fsnotify` (or `os.Root` + poll) with a context; fix the races in
  FINDINGS.
- Initial callback optional (`WithLoadOnStart`).
- `testing/synctest` + `httptest.NewTestServer` are 1.27-friendly ways
  to drop `time.Sleep` in tests (reloader and ticker still sleep).

### `flake`

- Expose `Decompose` as a struct, not `map[string]uint64`.
- Optional `NextID() (uint64, error)` beside the panicking API.

### `guid`

- Stdlib `uuid` (§4). Optional parse/validate.

### `maps`

- Keep `SyncMap` as a typed wrapper and add the missing stdlib operations.
- Iterator-returning `Keys` / `Values` / `Range` (`iter.Seq2[K,V]`).
- `Collect` helpers that sit on `iter`.

### `netutil`

- Deprecate `FindFreePort` in favor of `ReservePort`, where it can be used.

### `print`

- Generic `Register[T]`.
- Drop the process-global registry, in favor of `Registry`.

### `slices`

- Typed equals/contains/`HashStrings` are **Deprecated** (see FINDINGS
  F-SLC-01, F-SLC-02). Keep implementations unchanged so existing hashes
  and call sites keep working.
- Replacement for `HashStrings` (new name, not a silent digest change):
  1. `values.XXH3HashArgs128Hex(parts...)` for fingerprints / cache keys.
  2. A future `HashStringsSHA256` that length-prefixes each string
     (`uint64` big-endian length + bytes) then SHA-256, if callers need
     a cryptographic digest.
  Do not change `HashStrings` in place.

### `ticker`

- Invoke-on-start option (common request; today the first callback is
  tick 1).

### `urlutil`

- `X-Forwarded-Host` from a trusted proxy in `PublicEndpoint`.

### `values`

- Generic `Get` / `Convert` (§2).
- Honor `json` tags in `FromStruct` (breaking if done in place — add
  `FromStructJSON`).
- json v2 for `Scan`.
- Align `Time` parsing with `format.ParseStringTime`.

---

## 6. Suggested order

1. ~~Security / bug fixes that do not break callers~~ (this change:
   F-CFG-01/03/05/06/07, F-ENUM-01, F-REL-01, F-FMT-*, F-NET-01/02,
   F-PRT-01, F-VAL-01/02/03/05, F-FLK-01).
2. ~~**Needs Approval** items in FINDINGS~~ (v1.1, see
   [release notes](Documentation/RELEASE_NOTES_1.1.md)).
3. json v2 on `values` + `configloader` + `print` (tests first).
4. Remove Deprecated wrappers after a release cycle (`slices`, selected
   `maps` collection helpers, `guid`, `StringsCoalesce`).
5. Generic methods on `MapAny` and `print.Register`.
6. Features in §5 as follow-ups.

### Deprecation policy

Do not change the digest or return value of a Deprecated function.
Point godoc at the stdlib or `values.XXH3*` counterpart. Delete in a
later major / agreed cleanup, not in the same release as the comment.

Keep `Documentation/codemap.md` updated in the same change as each item
(invariants, entry points, panic vs error).

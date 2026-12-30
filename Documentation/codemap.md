# Code Map

Navigation index for this module. Open the owning file instead of grepping
the tree. If a concept is not listed here, search, then add it in the same
change.

This is a **library**, not an application: there is no `cmd/`, no `main`,
and no generated mocks. Each top-level directory is an independent Go
package under `github.com/effective-security/x`.

## How to use this map

1. Look up the concept in [Concept index](#concept-index).
2. Open the listed file; exported entry points are in [Packages](#packages).
3. Grep only when the concept is missing, then update this file.

Module path: `github.com/effective-security/x` (`go.mod`, currently Go 1.27).
Release version lives in `.VERSION`; CI tags from that file. Each folder with
own `go.mod` gets the same tag with the prefix: `configloader/awssm/v1.1.5`.

## Concept index

| I need…                                              | Open                                                                                                     |
| ---------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| YAML/JSON/TOML config load with env interpolation    | [`configloader/configloader.go`](../configloader/configloader.go)                                        |
| `${VAR}`, `env://`, `file://`, `secret://` expansion | [`configloader/expand.go`](../configloader/expand.go), [`configloader/load.go`](../configloader/load.go) |
| Host-specific config override (`.hostmap`)           | [`configloader/configloader.go`](../configloader/configloader.go) `Factory.hostOverride`                 |
| Check config files as they are read, no reopen       | [`configloader/configloader.go`](../configloader/configloader.go) `Factory.WithConfigReader`             |
| Unmarshal the content of a file that is already read | [`configloader/load.go`](../configloader/load.go) `UnmarshalData`                                        |
| Restrict or limit `file://`, atomic write of a file  | [`configloader/file.go`](../configloader/file.go) `FilesIn`, `writeConfigFile`                           |
| Marshal/unmarshal JSON, TOML or YAML file            | [`configloader/load.go`](../configloader/load.go) `Unmarshal`, `Marshal`                                 |
| Config file format by extension, TOML/JSON to YAML   | [`configloader/format.go`](../configloader/format.go)                                                    |
| `secret://` from AWS Secrets Manager                 | [`configloader/awssm/awssm.go`](../configloader/awssm/awssm.go)                                          |
| `secret://` from GCP Secret Manager                  | [`configloader/gcpsm/gcpsm.go`](../configloader/gcpsm/gcpsm.go)                                          |
| Kong CLI `--version` flag                            | [`ctl/ctl.go`](../ctl/ctl.go) `VersionFlag`                                                              |
| Kong `*bool` flag mapper                             | [`ctl/bool.go`](../ctl/bool.go) `BoolPtrMapper`                                                          |
| Enum / bit-flag parse, names, masks                  | [`enum/enum.go`](../enum/enum.go)                                                                        |
| Enum from user input, with an error                  | [`enum/enum.go`](../enum/enum.go) `ParseStrict`                                                          |
| Folder/file exists, list names, mkdir                | [`fileutil/folders.go`](../fileutil/folders.go)                                                          |
| Watch a file and reload on mtime                     | [`fileutil/reloader/reloader.go`](../fileutil/reloader/reloader.go)                                      |
| Resolve relative path, `~`, `$VAR`                   | [`fileutil/resolve/resolve.go`](../fileutil/resolve/resolve.go)                                          |
| Distributed unique uint64 ID                         | [`flake/flake.go`](../flake/flake.go)                                                                    |
| Human-readable bool/number/string truncation         | [`format/format.go`](../format/format.go)                                                                |
| CamelCase / snake_case display names                 | [`format/format.go`](../format/format.go) `DisplayName`, `Split`                                         |
| Parse/print times, "ago", elapsed                    | [`format/time.go`](../format/time.go)                                                                    |
| Random UUID string                                   | [`guid/guid.go`](../guid/guid.go) `MustCreate`                                                           |
| Generic map Keys/Filter/Merge/Range                  | [`maps/funcs.go`](../maps/funcs.go)                                                                      |
| Typed `sync.Map`                                     | [`maps/generic_map.go`](../maps/generic_map.go) `SyncMap`                                                |
| Free TCP port, or a listener on it                   | [`netutil/freeport.go`](../netutil/freeport.go) `FindFreePort`, `ReservePort`                            |
| Local / private IP, wait for network                 | [`netutil/localip.go`](../netutil/localip.go)                                                            |
| Hostname, local IP, node name                        | [`netutil/nodeinfo.go`](../netutil/nodeinfo.go)                                                          |
| Parse/join comma-separated URLs                      | [`netutil/urls.go`](../netutil/urls.go)                                                                  |
| `EADDRINUSE` check                                   | [`netutil/net.go`](../netutil/net.go) `IsAddrInUse`                                                      |
| Print JSON/YAML/table/text                           | [`print/print.go`](../print/print.go)                                                                    |
| Slice equal/contains/unique/hash                     | [`slices/slices.go`](../slices/slices.go)                                                                |
| Sortable `[]uint64`                                  | [`slices/uint64s.go`](../slices/uint64s.go)                                                              |
| Context-aware ticker + callback                      | [`ticker/ticker.go`](../ticker/ticker.go)                                                                |
| Trusted proxy, public URL of the server              | [`urlutil/urlutil.go`](../urlutil/urlutil.go) `PublicEndpoint`, `TrustedProxies`                         |
| Query string + public URL from request               | [`urlutil/urlutil.go`](../urlutil/urlutil.go)                                                            |
| `any` → string/int/bool/time/JSON                    | [`values/value.go`](../values/value.go)                                                                  |
| Bool from string: `true/1/yes`, `false/0/no`         | [`values/value.go`](../values/value.go) `ParseBool`                                                      |
| First non-empty string/number                        | [`values/coalesce.go`](../values/coalesce.go)                                                            |
| Nested `map[string]any` helpers                      | [`values/mapany.go`](../values/mapany.go)                                                                |
| Canonical JSON (sorted keys)                         | [`values/canonicaljson.go`](../values/canonicaljson.go)                                                  |
| Fast non-crypto XXH3 hashes                          | [`values/hash_fast.go`](../values/hash_fast.go)                                                          |
| Drop empty nested values                             | [`values/value.go`](../values/value.go) `Shrink`, `ShrinkKeepZero`                                       |
| Release tags of all modules                          | [`.github/scripts/create-tags.js`](../.github/scripts/create-tags.js)                                    |
| Changes for the clients                              | [`RELEASE_NOTES_1.1.md`](RELEASE_NOTES_1.1.md)                                                           |

## Internal dependencies

Packages are independent except:

```
configloader → fileutil/resolve, netutil
ctl          → values
values       → enum
print        → slices
```

Do not add new cross-package imports without updating this section.

## Packages

### `configloader`

Load YAML, JSON or TOML (merged via `go.uber.org/config`) into a struct, then
expand `${VAR}` and `env://` / `file://` / `secret://` values.

| File                                                 | Owns                                                                                                                                                                |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [`configloader.go`](../configloader/configloader.go) | `Factory`, `NewFactory`, `Load`, `LoadForHostName`, `WithOverride`, `WithEnvironment`, `WithSecretProvider`, `WithFileReader`, `WithConfigReader`, `ResolveConfigFile`, `GetAbsFilename`, hostmap overlay |
| [`expand.go`](../configloader/expand.go)             | `Expander`, `ExpandAll`, `${}` substitution                                                                                                                         |
| [`file.go`](../configloader/file.go)                 | `FileReader`, `FilesIn`, size limit of `file://`, atomic write for `Marshal`                                                                                        |
| [`format.go`](../configloader/format.go)             | Format by file extension, `configSource` for `Factory.load`, TOML for `Unmarshal` / `Marshal`                                                                       |
| [`load.go`](../configloader/load.go)                 | `SecretProvider`, `ResolveValue*`, `Expander.ResolveValue`, `Unmarshal`, `UnmarshalData`, `UnmarshalAndExpand`, `Marshal`, source prefixes                                                                    |

**Entry points:** `NewFactory(nodeInfo, searchDirs, envPrefix)`, then
`Load(configFile, &cfg)`. `nodeInfo` may be nil (uses `netutil.NewNodeInfo`).

**Invariants:**

- Interpolation keys: `HOSTNAME`, `NODENAME`, `LOCALIP`, `USER`,
  `NORMALIZED_USER`, `ENVIRONMENT`, `ENVIRONMENT_UPPERCASE`, plus any OS env
  whose name starts with `envPrefix`. Prefixed copies of the built-in keys
  are also injected (`MYAPP_HOSTNAME`, …), unless the OS env has a non-empty
  value. The keys without the prefix can't be overridden by the OS env.
  `MYAPP_ENVIRONMENT_UPPERCASE` and `MYAPP_NORMALIZED_USER` follow
  `MYAPP_ENVIRONMENT` and `MYAPP_USER`.
- The format is by extension: `.json`, `.toml`, or YAML for any other.
  `Factory.Load` uses `yaml` tags for all formats, and is strict: unknown and
  duplicate keys are errors. `Unmarshal` / `Marshal` use `json` tags for JSON
  and `yaml` tags for YAML and TOML, and are not strict.
- Merge order: config, hostmap override, `WithOverride`. Maps are merged, lists
  are replaced. The files can be in different formats.
- `${VAR}` uses `Expander.Variables` first, then `os.Getenv`. A missing
  name becomes empty. Only the braced form is a variable, `$VAR` is not.
  Leftover `${` after that pass is an error, which has the original value and
  not the expanded one, as it may contain secrets.
- `${env://…}`, `${file://…}` and `${secret://…}` are resolved inside of a
  string, and fail as the same source without `${}`.
- EOL at the end of a `file://` value is removed. A file is limited to 16 MB;
  any path can be read, unless `Factory.WithFileReader` / `Expander.ReadFile`
  is set, for example to `FilesIn(dirs...)`.
- `Factory.WithConfigReader` reads the config, its hostmap and the applied
  overrides by their absolute names, once for each use in a load; the factory
  never opens them itself. The reader must check the open file, not its name. A missing hostmap must match `fs.ErrNotExist`. By default
  it's `os.ReadFile`, without a limit. It's independent of `WithFileReader`.
- `UnmarshalData` never opens the file: the name is for the format and errors.
- Strings are expanded in structs, slices, arrays, interfaces and map values
  (by copying them out and writing back). Map keys and unexported fields are
  not changed.
- The `Environment` field, or the value of `WithEnvironment`, is expanded once,
  before other values, with `${ENVIRONMENT}` looked up only in the OS env.
- `env://NAME` fails if the variable is unset or empty.
- `secret://` needs a `SecretProvider`. `ExpandAll` uses the process-global
  `SecretProviderInstance`. `Factory` and `Expander` never use the global.
- `Marshal` writes files with mode `0600`, by rename of a temporary file in the
  same folder. A symlink is followed, even a dangling one; a target that is not a file is an error.
- `USER` / `NORMALIZED_USER` become `"unknown"` if `user.Current` fails
  (no panic). `Environment` is used only when the field has a string kind.
- Host overlay: sibling file `<config>.hostmap` with `override: { HOST: file }`.
  Host is `hostnameOverride`, else `{envPrefix}HOSTNAME`, else `os.Hostname()`.
  A missing hostmap is ignored; one that can't be read or parsed is an error.
- `Factory.Load` requires a non-empty config path (`ResolveConfigFile` panics
  on `""`). Relative paths are resolved against `searchDirs`, and the returned
  path and `CONFIG_DIR` are absolute, even if `searchDirs` are relative.
- `Environment` is written onto the config struct via reflection when
  `WithEnvironment` is set; missing field is ignored.
- `${{envPrefix}CONFIG_DIR}` is the OS env value set by the user, or the base
  directory of the config. `Load` also sets it in the OS env, only once and if
  it's empty, as configs loaded by `UnmarshalAndExpand` may use it.

See [`configloader/README.md`](../configloader/README.md) and
[`configloader/testdata/`](../configloader/testdata/).

### `configloader/awssm`, `configloader/gcpsm`

`SecretProvider` for AWS Secrets Manager and GCP Secret Manager. Each is a
**separate Go module** with own `go.mod`, so the root module does not depend on
cloud SDKs.

| File                                                   | Owns                                                        |
| ------------------------------------------------------ | ----------------------------------------------------------- |
| [`awssm/awssm.go`](../configloader/awssm/awssm.go)     | `Provider`, `New`, `NewDefault`, `Client`, `GetSecret`      |
| [`gcpsm/gcpsm.go`](../configloader/gcpsm/gcpsm.go)     | `Provider`, `New`, `NewDefault`, `Client`, `GetSecret`, `Close` |

**Invariants:**

- They do not import `x`, and implement `SecretProvider` structurally, so there
  is no `replace`, and the modules can be released in any order.
- Names: `{name}[?version=…][#{json key}]`; `awssm` also has `?stage=…`.
- Secrets are cached for the life of `Provider`, errors are not cached.
  Error messages never have secret values.
- `./...` of the root module does not include them: use `make test-submodules`.

### `ctl`

Kong helpers for CLIs.

| File                        | Owns                                                                                                                  |
| --------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| [`ctl.go`](../ctl/ctl.go)   | `VersionFlag` — prints version from `kong.Vars["version"]` (else the flag's string value) and `app.Exit(0)`           |
| [`bool.go`](../ctl/bool.go) | `BoolPtrMapper` for `*bool`; accepts `true/1/yes` and `false/0/no` (`values.ParseBool`); flag without value sets `true` |

### `enum`

Generic `int32` enums and bit flags. Types must implement `ValuesMap()` /
`NamesMap()` / `DisplayNamesMap()` as required by the constraint.

**Entry points:** `Parse`, `ParseStrict`, `Convert`, `SupportedNames`, `FlagNames`, `Flags`,
`FlagsInt`, `BitMask`, `SliceNames*`, `SliceDisplayNames*`.

**Invariants:**

- `Parse` splits on `|` or `,` and bitwise-ORs named values. Unknown names
  contribute `0`, and spaces are not trimmed. `ParseStrict` trims, and returns
  an error for an unknown or empty name.
- Flag helpers walk all 32 bits of the `int32` (including bit 31) and skip
  unnamed bits.
- `ProtoEnum` is the protobuf-shaped subset (`String`, `Descriptor`, `Number`).

### `fileutil`

| File                                                       | Owns                                                                                                                                                                                                  |
| ---------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [`folders.go`](../fileutil/folders.go)                     | `FolderExists`, `FileExists` (error if missing/wrong kind), `SubfolderNames`, `FileNames` (names only, not paths), `EnsureFolderExists`, `EnsureFolderExistsForFile`                                  |
| [`reloader/reloader.go`](../fileutil/reloader/reloader.go) | Poll mtime; `NewReloader`, `Reload`, `Close`, `LoadedAt`, `LoadedCount`. Callback runs on a new goroutine. `Close` takes a write lock and closes the stop channel; a second `Close` returns an error. `NewReloader` fails for an empty path or a non-positive interval. |
| [`resolve/resolve.go`](../fileutil/resolve/resolve.go)     | `Directory` (optional create, mode `0700`), `File`, `ExpandPath` (`$VAR` then `~`; `~user` is unchanged)                                                                                                                    |

Empty path to `Directory`/`File`/`ExpandPath` is returned unchanged.

### `flake`

Sonyflake-inspired unique `uint64`. Fork notes and bit layout:
[`flake/README.md`](../flake/README.md).

**Entry points:** `NewIDGenerator(Settings)`, `DefaultIDGenerator` (init),
`NextID`, `Decompose`, `IDTime`, `FirstID`, `LastID`, `IsTestRun`.

**Layout (LSB → MSB):** 16-bit machine ID, 6-bit sequence, 41-bit time in
1 ms units from `StartTime` (default `2021-01-01 UTC`). ~69 years, 64 IDs/ms
per machine.

**Invariants:**

- `NewIDGenerator` and `NextID` **panic** on bad start time, machine-ID
  failure, failed uniqueness check, or time overflow. They do not return
  those as errors.
- Default machine ID: when `testing.Testing()` is true, FNV-32 of the
  program path; otherwise lower 16 bits of the first non-loopback interface
  address. Missing interfaces → a hash of the host name (or random), never `0`
  and not an error.
- `NowFunc` is overridable for tests.
- `FirstID`/`LastID`/`IDTime` only inspect `*Flake`; other `IDGenerator`
  implementations return `0` / epoch-based time.

### `format`

Display helpers. No errors; empty/zero inputs become `""`, `"never"`, or
similar display strings.

| File                               | Owns                                                                                                                                                   |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [`format.go`](../format/format.go) | `YesNo`, `Enabled`, `Number`, `Float`, `StringMax`, `Strings`, `StringsMax`, `StringsAndMore`, `DisplayName`, `Split`, `TextWithIndent`, `TextOneLine` |
| [`time.go`](../format/time.go)     | `ParseStringTime`, `ParseTime`, `Time`, `LocalTime`, `TimeAgo`, `TimesElapsed`                                                                         |

**Invariants:** `Time` follows package-level `DefaultTimePrintFormat`
(`UTC` / `Local` / `Ago`). Parsed times truncate to
`DefaultTimeTruncate` (millisecond). `NowFunc` is overridable.
`ParseStringTime` tries a layout list (not string length).
`StringMax` truncates on runes. `Split` keeps acronyms (`ID`, `HTML`)
and plural acronyms (`IDs`).

### `guid`

[`guid.go`](../guid/guid.go): `MustCreate()` is **Deprecated**; it returns
`uuid.NewV4().String()` (lowercase). Prefer `uuid.NewV7` / `uuid.NewV4`
from the standard library.

### `maps`

Generic map helpers.

| File                                       | Owns                                                                                                                                                                                                                 |
| ------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [`funcs.go`](../maps/funcs.go)             | `Keys`, `OrderedKeys`, `Values`, `Each`, `Map`, `Filter`, `Reduce`, `Find`, `Any`, `All`, `Merge` (later maps win), `Invert`, `GroupBy`, `Partition`, `Count`, `Min`, `Max`, `Take`, `Drop`, `Range`, `OrderedRange` |
| [`generic_map.go`](../maps/generic_map.go) | `SyncMap[K,V]` over `sync.Map`                                                                                                                                                                                       |

`Take`/`Drop`/`Range` follow Go map iteration order. `OrderedKeys` /
`OrderedRange` sort keys. `Invert` groups duplicate values as `[]K`.
`Keys`, `Values`, `OrderedKeys`, and `Merge` are Deprecated in favor of
the standard library (`maps`, `slices.Collect`/`AppendSeq`/`Sorted`).
`SyncMap` remains a typed wrapper because the standard `sync.Map` uses
`any` keys and values.

### `netutil`

| File                                    | Owns                                                                                                                     |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| [`freeport.go`](../netutil/freeport.go) | `FindFreePort(host, maxAttempts)` — listen on `:0`, close, return port. Empty host → `localhost`. `maxAttempts < 1` → 1. `ReservePort(host)` returns the open listener. |
| [`localip.go`](../netutil/localip.go)   | `GetLocalIP` (first non-loopback IPv4), `IsPrivateAddress`, `WaitForNetwork`, `WaitForNetworkContext`                                            |
| [`nodeinfo.go`](../netutil/nodeinfo.go) | `NodeInfo`, `NewNodeInfo(extractor)`                                                                                     |
| [`urls.go`](../netutil/urls.go)         | `ParseURLs`, `ParseURLsFromString`, `JoinURLs` (comma-separated)                                                         |
| [`net.go`](../netutil/net.go)           | `IsAddrInUse`                                                                                 |

`NewNodeInfo` fails if hostname or local IPv4 cannot be determined.
`IsAddrInUse` uses `errors.Is(err, syscall.EADDRINUSE)`.
`IsPrivateAddress` is Deprecated (`net.IP.IsPrivate` / `IsLoopback` /
`IsLinkLocalUnicast`).

### `print`

[`print.go`](../print/print.go): write values to an `io.Writer`.

**Entry points:** `JSON`, `Yaml`, `Object`, `Print`, `Strings`, `Map`,
`Text`, `TextOneLine`, `RegisterType`, `FindRegistered*`, `Registry`; with
errors: `JSONErr`, `YamlErr`, `ObjectErr`.

**Invariants:**

- `Print` / `Object` order: registered `CustomFn`, then `Printer` interface,
  then `[]string` / `map[string]string`, else JSON. `Print` does not hold
  the registry lock across lookup or I/O.
- `Object(format)`: `"yaml"` / `"json"` take precedence over custom printers.
- `RegisterType` is process-global (mutex-protected). `Registry` is a scoped
  one, its zero value is ready to use.
- `JSON`/`Yaml`/`Object` ignore marshal and write errors; `Yaml` panics on
  unsupported types. The `*Err` functions return all of them, and print nothing
  if the value can't be encoded.
- Table `Map` truncates values to 80 bytes via `slices.StringUpto`.

### `slices`

| File                                 | Owns                                                                                                                                                                                                                                                                                       |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [`slices.go`](../slices/slices.go)   | Equal/contains for common types, `CloneStrings` (preserves nil vs empty), `NvlString`, `Prefixed`/`Suffixed`/`Quoted`, `UniqueStrings`, generic `Deduplicate`/`Contains`/`Truncate`/`Replace`, `StringArrayToMap` (`key=value`), `HashStrings` (SHA-1, base64 raw URL), `StringsSafeSplit` |
| [`uint64s.go`](../slices/uint64s.go) | `Uint64s` for `sort.Sort`                                                                                                                                                                                                                                                                  |

Contains helpers are linear; comments say use a map for large sets.
`Replace` mutates in place. `Truncate` returns a prefix of the same slice
(not a copy) when shortened.
`Contains`, `*SlicesEqual`, `CloneStrings`, `NvlString`, `Uint64s`, and
`HashStrings` are Deprecated (stdlib `slices` / `cmp.Or`, or
`values.XXH3HashArgs128Hex` / SHA-256). `UniqueStrings` / `Deduplicate`
are kept (order-preserving; `slices.Compact` needs a sorted input).

### `ticker`

[`ticker.go`](../ticker/ticker.go): `New(ctx, every, value, run)` starts a
goroutine immediately, and **panics** if the interval is not positive or `run`
is nil; `Start` returns an error instead. `Stop` cancels the derived context. `GetValue` /
`SetValue` / `Count` are mutex-safe. `Stop` does not wait for the callback;
`Wait` does, and must not be called from it. Nil receiver methods are no-ops.
The callback is **not** invoked on start, only on ticks. `count` increments
per tick, starting at 1 for the first callback.

### `urlutil`

[`urlutil.go`](../urlutil/urlutil.go): `GetQueryString`, `GetValue` (first
value or `""`), `GetPublicEndpointURL`, `PublicEndpoint`, `TrustedProxies`.

Public URL: `X-Forwarded-Proto` overrides scheme, only if its first value is
`http` or `https`; empty or any other scheme → `https`;
host from `r.URL.Host` else `r.Host`. Path is the given relative endpoint
(query/fragment of the request are not copied). With
`PublicEndpoint.BaseURL` nothing from the request is used, and with
`TrustProxy` the header is used only from trusted proxies.

### `values`

Coerce `any` and work with nested maps. Conversion helpers **do not return
errors**: unsupported types log at DEBUG and yield the zero value.

| File                                             | Owns                                                                                                                                                                                             |
| ------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [`value.go`](../values/value.go)                 | `String`, `StringSlice`, `IntSlice`, `Bool`, `ParseBool`, `Time`, `Int`, `UInt64`, `Int64`, `Float32`, `Float64`, `JSON`, `JSONErr`, `JSONIndent`, `JSONIndentErr`, `IndentJSON`, `IsEmpty`, `IsSlice`, `IsMap`, `IsCollection`, `Shrink`, `ShrinkKeepZero` |
| [`mapany.go`](../values/mapany.go)               | `MapAny`, `FromStruct`, `FromJSON`, `FromJSONErr`, `FromYAML`, `FromYAMLErr`, getters, `Extract`, `Merge`, `Shrink`, `RenameKeys`, `TraverseSubMaps`, SQL `Scan`/`Value`, `CanonicalJSON`, `CastMapAny`                        |
| [`coalesce.go`](../values/coalesce.go)           | `StringsCoalesce`, `NumbersCoalesce`, `Coalesce`, `Select`, `SelectFunc`                                                                                                                         |
| [`canonicaljson.go`](../values/canonicaljson.go) | `MarshalCanonicalJSON`, `CanonicalizeJSON`, `WriteCanonicalJSON` — object keys sorted; max depth 1000                                                                                            |
| [`hash_fast.go`](../values/hash_fast.go)         | `XXH3Hash*` — **not cryptographic**                                                                                                                                                              |

**Invariants:**

- `String` prefers `HasDisplayName`, then `HasName`, then `fmt.Stringer`.
- Slices join with `,`.
- `Bool` of a string: `true/1/yes` in any case is true, anything else is false.
  `ParseBool` returns an error unless it's one of them or `false/0/no`.
- `FromJSON` / `FromYAML` swallow unmarshal errors (DEBUG log) and may
  return nil/partial maps. Empty / `{}` / `[]` / `null` (JSON) yield nil.
- `FromJSONErr` / `FromYAMLErr` / `*JSONErr` / `YAMLErr` return the errors.
  `FromJSONErr` also rejects arrays, duplicate names and invalid UTF-8, and
  `{}` is an empty map.
- `Shrink` drops `false` and numeric zeros, `ShrinkKeepZero` keeps them.
- `FromStruct` panics if the value is not a struct; skips unexported fields;
  keys are **Go field names**, not JSON tags.
- `MapAny.Add` skips empty keys, `nil`, `""`, and empty collections; it
  stores `false` and numeric zeros. May allocate if the receiver is nil.
- `MapAny.Slice` converts slices to `[]any`; missing or non-slice keys
  return nil (no panic).
- `Coalesce` on an empty vararg returns the zero value.
- Canonical JSON re-encodes unknown types via `encoding/json` then
  canonicalizes; structs keep `encoding/json` field order only after that
  round-trip (keys are then sorted).
- `XXH3HashArgs*`: strings are length-prefixed and followed by `0xff`.
  Unknown types go through `String(v)` with no length prefix.
- `StringsCoalesce` is Deprecated (`cmp.Or`).

## Test layout

| Location                                              | Role                                                     |
| ----------------------------------------------------- | -------------------------------------------------------- |
| `<pkg>/<file>_test.go`                                | Primary tests next to the code                           |
| `<pkg>/<file>_extra_test.go`                          | Additional coverage (often black-box `package foo_test`) |
| `<pkg>/stdlib_compare_test.go`, `*_benchmark_test.go` | Stdlib compatibility and performance comparisons         |
| `values/shrink_example_test.go`                       | Godoc examples                                           |
| `configloader/testdata/`                              | YAML configs, hostmap, overrides                         |
| `configloader/testdata/formats/`                      | The same config and override in YAML, JSON and TOML      |
| `configloader/testdata/{environment,sources,invalid}/` | `Environment` expansion, value sources, invalid files    |
| `fileutil/testdata/`                                  | Sample files for resolve/reloader                        |

Mix of white-box (`package foo`) and black-box (`package foo_test`). Tests
use `github.com/stretchr/testify/assert` and `require`. There are no gomock
interfaces in this module.

CI (`.github/workflows/unittest.yml`) runs `make tools generate` then
`make build covtest` and `make test-submodules`, and fails PRs under **80%**
coverage. Markdown and `Documentation/**` changes do not trigger that job.

Overridable time/ticker hooks for tests: `flake.NowFunc`, `format.NowFunc`,
and `reloader` `makeTicker`. For `ticker` and `netutil` use `testing/synctest`.

## Docs and samples that can go stale

Keep these compiling/accurate when behavior changes:

- Package `doc.go` comments (every package).
- [`README.md`](../README.md) package table.
- [`FINDINGS.md`](../FINDINGS.md) / [`ROADMAP.md`](../ROADMAP.md) — review
  IDs and modernization plan.
- [`configloader/README.md`](../configloader/README.md) — env var list and hostmap format.
- [`flake/README.md`](../flake/README.md) — bit layout and panic policy.
- Godoc examples under `values/`.
- [`RELEASE_NOTES_1.1.md`](RELEASE_NOTES_1.1.md) — while v1.1 is not released.

## When to update this file

Update in the **same change** when you:

- Add, remove, or rename a package or file that owns a concept.
- Add, move, or rename an exported entry-point type, func, or interface.
- Change an invariant (panic vs error, global, conversion zero-value,
  bit layout, interpolation syntax, callback/goroutine rules).
- Change internal package imports.
- Change test layout or testdata conventions.

Add a row to the concept index even for a small helper if someone would
otherwise grep for it.

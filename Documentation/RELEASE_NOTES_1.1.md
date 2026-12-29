# v1.1 release notes

v1.1 fixes the items that were open in [`FINDINGS.md`](../FINDINGS.md), and adds
TOML configs and AWS and GCP secrets to `configloader`.

No exported function is removed, and no signature is changed. Some **behavior**
is different: see [Action required](#action-required) before you upgrade.

- [How to upgrade](#how-to-upgrade)
- [Action required](#action-required)
- [Other behavior changes](#other-behavior-changes)
- [Not changed by default](#not-changed-by-default)
- [Bug fixes](#bug-fixes)
- [New features](#new-features)
- [Dependencies](#dependencies)

## How to upgrade

1. Update Go to 1.27.5 or newer.
2. `go get github.com/effective-security/x@v1.1.N && go mod tidy`, where `N` is
   from the [tags](https://github.com/effective-security/x/tags).
3. Run the searches from [Action required](#action-required) in your repo.
4. Run your tests, and load **each** config of each environment, as some values
   that were silently wrong are errors now.

## Action required

Ordered by the risk. Run the searches in the root of your repo.

| # | Package | Change | Affected if you |
| - | ------- | ------ | --------------- |
| 1 | configloader | [A source in `${}` that is not found is an error](#1-a-source-in--that-is-not-found-is-an-error) | use sources inside of `${}` |
| 2 | configloader | [EOL is removed from `file://` values](#2-eol-is-removed-from-file-values) | derive a key from a file |
| 3 | configloader | [`$NAME` is not a variable](#3-name-without-braces-is-not-a-variable) | use variables without braces |
| 4 | configloader | [`MYAPP_USER`, etc. from ENV win](#4-the-prefixed-env-wins-over-the-built-in-variables) | set such variables |
| 5 | configloader | [`.json` configs must be JSON](#5-json-configs-must-be-json) | have YAML in `.json` |
| 6 | configloader | [`Marshal` replaces the file](#6-marshal-replaces-the-file) | save to a mounted file |
| 7 | values | [`Bool` accepts more strings](#7-valuesbool-accepts-more-strings) | use it for a security decision |
| 8 | urlutil | [`X-Forwarded-Proto` must be `http` or `https`](#8-public-url) | use public URLs |
| 9 | flake | [Machine ID is not `0` without network](#9-machine-id-without-network) | run without network |
| 10 | fileutil | [Folders are created with `0700`](#10-folders-are-created-with-0700) | share folders between users |

### 1. A source in `${}` that is not found is an error

`${env://X}`, `${file://x}` and `${secret://x}` work inside of a string, as in
`postgres://${env://DB_USER}@localhost`. If the source is not found, it's an
error. An unclosed or nested `${` is an error too.

```bash
grep -rnE '\$\{(env|file|secret)://' --include='*.yaml' --include='*.json' .
```

**Do:** use `${X}` for an optional variable, or set the variable.

### 2. EOL is removed from `file://` values

New line characters at the end of the file are removed, in all forms. Before, a
password from `file:///run/secrets/db` ended with a new line, if the file did.

It fixes passwords and tokens, and changes nothing if the client trims them.
But if a **key is derived** from the content, for example by a hash of a seed,
and the file ends with a new line, then the key is different: the tokens that
were signed, and the data that was encrypted before, can't be used.

```bash
grep -rn 'file://' --include='*.yaml' --include='*.json' .
tail -c1 /path/to/file | xxd   # 0a: ends with a new line
```

**Do:** for such a key, read the file in your code instead of `file://`, or
rotate the key.

### 3. `$NAME` without braces is not a variable

Only `${NAME}` is. `$` in passwords and regular expressions is not changed.

```bash
grep -rnE '\$[A-Za-z_]' --include='*.yaml' --include='*.json' .
```

**Do:** add the braces.

### 4. The prefixed ENV wins over the built-in variables

With prefix `MYAPP_`, if `MYAPP_HOSTNAME`, `MYAPP_NODENAME`, `MYAPP_LOCALIP`,
`MYAPP_USER`, `MYAPP_NORMALIZED_USER`, `MYAPP_ENVIRONMENT` or
`MYAPP_ENVIRONMENT_UPPERCASE` is set in ENV, then `${MYAPP_USER}`, etc. is that
value. Before, it was ignored. `${USER}` without the prefix is not changed.

- If `MYAPP_USER` is set, then `${MYAPP_NORMALIZED_USER}` follows it, and the
  same is for `MYAPP_ENVIRONMENT` and `${MYAPP_ENVIRONMENT_UPPERCASE}`.
- `${MYAPP_ENVIRONMENT}` is the one from ENV, even if `WithEnvironment` is used.
  `${ENVIRONMENT}`, and the `Environment` field, are not changed.

```bash
grep -rnE '\$\{[A-Z]+_(HOSTNAME|NODENAME|LOCALIP|USER|NORMALIZED_USER|ENVIRONMENT(_UPPERCASE)?)\}' \
  --include='*.yaml' --include='*.json' .
```

**Do:** if your config uses one, check that it's not set in ENV by accident.

### 5. `.json` configs must be JSON

`Factory.Load` parsed `.json` as YAML, so it accepted, for example, comments.
Now it must be JSON.

**Do:** fix the file, or rename it to `.yaml`.

### 6. `Marshal` replaces the file

`configloader.Marshal` writes a temporary file and renames it, so after a crash
the file has either the old or the new content. The **folder** must be writable,
and the file can't be a mount point, or anything but a regular file. A symbolic
link is followed.

**Do:** if you save to a single file mounted to a container, mount its folder.

### 7. `values.Bool` accepts more strings

`values.Bool` and `MapAny.Bool` now use the same strings as `ctl.BoolPtrMapper`:
`true`, `1` and `yes`, in any case and with spaces around, are true. Before, only
lower case `true` and `yes` were.

```bash
grep -rnE '\.Bool\("|values\.Bool\(' --include='*.go' .
```

**Do:** check the calls that make a security decision, such as `email_verified`
in claims: `"1"` and `"True"` are accepted now.

### 8. Public URL

`urlutil.GetPublicEndpointURL` ignores `X-Forwarded-Proto`, unless it's `http` or
`https`. If there are several values, the first one is used.

It still trusts the `Host` and `X-Forwarded-Proto` headers, which a client can
set, unless they are overwritten by your proxy.

**Do:** if the URL is used in a redirect, such as an OAuth callback, or is sent
to other users, then set your URL:

```go
p := urlutil.PublicEndpoint{
	BaseURL: cfg.PublicURL,
}
u := p.URL(r, "/v1/auth/callback")
```

### 9. Machine ID without network

If a host has no network address, the default machine ID of `flake` is a hash of
the host name, and not `0`. Before, all such hosts had the same ID, and could
create the same IDs. The ID of a host with the network is not changed.

**Do:** nothing, unless you rely on `0`.

### 10. Folders are created with `0700`

`resolve.Directory` creates folders with `0700`, and not `0744`. The folders that
exist are not changed.

**Do:** if other users need a folder, create it before.

## Other behavior changes

### configloader

- `${MYAPP_CONFIG_DIR}` is the folder of the config that is loaded. Before, if
  several configs were loaded, it was the folder of the first one in all of them.
- The factory without a prefix does not overwrite `CONFIG_DIR` that is set in ENV.
- `file://` values are limited to 16 MB.
- The `Environment` field is expanded before other values, so it can be
  `environment: ${MYAPP_STAGE}`.
- The values in `any`, `[]any` and arrays are expanded too. Before, they were not.
- A `.hostmap` file that can't be read is an error. Before, it was ignored.
- With relative `searchDirs`, the returned path and `${MYAPP_CONFIG_DIR}` are
  absolute.
- The errors do not have the expanded value, as it may have secrets.

### Other packages

- `reloader.NewReloader` returns an error for an empty path, or an interval that
  is not positive.
- `ticker.New` panics if `run` is nil. Before, it panicked on the first tick.
- `resolve.ExpandPath` returns `~user/path` unchanged. Before, it was an empty
  string.
- `netutil.WaitForNetwork` returns an error that wraps
  `context.DeadlineExceeded`, with the reason in the message.

## Not changed by default

To not break the clients, these are only options, or are only documented. The
risk **remains** until you use the option:

| Package | Risk | Option |
| ------- | ---- | ------ |
| configloader | `file://` can read any file | [`WithFileReader(FilesIn(...))`](#configloader-restrict-files) |
| configloader | A config file can be a pipe, or of any size | [`WithConfigReader`](../configloader/README.md#check-the-config-files) |
| configloader | The first `Load` sets `MYAPP_CONFIG_DIR` in ENV of the process | None, set it before `Load` to have your value |
| urlutil | `GetPublicEndpointURL` trusts the headers | [`PublicEndpoint`](#8-public-url) |
| print, values, enum | The functions that ignore errors | [The same with errors](#all-new-functions) |
| netutil | The port from `FindFreePort` can be taken | `ReservePort` |
| configloader, print, flake | Global variables | `Expander`, `print.Registry`, `flake.NewIDGenerator` |

## Bug fixes

- configloader: loading to a map, or a map of structs with unexported fields,
  panicked.
- configloader: the prefixed copies of the built-in variables were added to the
  map while iterating over it, so some could get a double prefix.
- configloader: `Marshal` could lose the content of the file.
- values: `Shrink` panicked on `map[string][]string` and `map[string]*int`.
- ticker: the timer was not stopped in some cases.

## New features

### configloader: TOML

`.toml` files in `Load`, `Unmarshal`, `Marshal` and overrides. The struct needs
only `yaml` tags. See [File formats](../configloader/README.md#file-formats).

### configloader: AWS and GCP secrets

Two new Go modules resolve `secret://` values. They are separate, so there are no
AWS or GCP dependencies, unless you import one:

| Module | Secrets from |
| ------ | ------------ |
| `github.com/effective-security/x/configloader/awssm` | AWS Secrets Manager |
| `github.com/effective-security/x/configloader/gcpsm` | GCP Secret Manager |

```go
secrets, err := awssm.NewDefault(ctx)
if err != nil {
	return err
}
f.WithSecretProvider(secrets)
```

They are released with the same version as `x`: the tag of `awssm` is
`configloader/awssm/v1.1.N`.

They are **optional**: your own `SecretProvider` works as before. So far they are
tested only with fake clients: try them in your cloud account before production.
See [Secrets](../configloader/README.md#secrets).

### configloader: restrict files

By default, `file://` can read any file. To allow only some folders:

```go
f.WithFileReader(configloader.FilesIn("/etc/myapp", "/run/secrets"))
```

Do not resolve a value from a request of a user, by `configloader.ResolveValue`
or other functions: it can read files, ENV and secrets of the server. This option
restricts only `file://`, and not `env://` and `secret://`.

### All new functions

| Package | New | Use it instead of |
| ------- | --- | ----------------- |
| configloader | `Factory.WithFileReader`, `FilesIn` | unlimited `file://` |
| configloader | `Factory.WithConfigReader` | a check of the config files by name before `Load` |
| configloader | `UnmarshalData` | `Unmarshal`, if the file is already read |
| configloader | `Expander.ResolveValue`, `Expander.UnmarshalAndExpand` | the global `SecretProviderInstance` |
| enum | `ParseStrict` | `Parse`, for user input: it ignores unknown names |
| netutil | `ReservePort` | `FindFreePort`: the port can be taken by another process |
| netutil | `WaitForNetworkContext` | `WaitForNetwork`, to cancel it |
| print | `JSONErr`, `YamlErr`, `ObjectErr` | `JSON`, `Yaml`, `Object`: they ignore errors |
| print | `Registry` | the global `RegisterType` |
| ticker | `Start` | `New`, if the interval is from a config: it panics |
| ticker | `Ticker.Wait` | only `Stop`, to wait for the function that is running |
| urlutil | `PublicEndpoint`, `TrustedProxies` | `GetPublicEndpointURL`: it trusts the headers |
| values | `ParseBool` | `Bool`, to have an error |
| values | `FromJSONErr`, `FromYAMLErr`, `JSONErr`, `JSONIndentErr`, `MapAny.JSONErr`, `MapAny.YAMLErr` | the same without `Err`: they ignore errors |
| values | `ShrinkKeepZero` | `Shrink`: it removes `false` and `0` |

`FromJSONErr` is stricter than `FromJSON`: it also rejects arrays, duplicate names
and invalid UTF-8, and `{}` is an empty map and not nil.

## Dependencies

- Added: `pelletier/go-toml/v2`.
- Removed: `oleiade/reflections`, `mitchellh/go-homedir`, `deckarep/golang-set`.

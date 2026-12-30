# configloader

Loads YAML, JSON and TOML config files into a struct, applies overrides by
host name or file, and resolves the values from environment variables, files
and secrets.

- [Quick start](#quick-start)
- [How a config is loaded](#how-a-config-is-loaded)
- [File formats](#file-formats)
- [Overrides](#overrides)
- [Check the config files](#check-the-config-files)
- [Values](#values)
  - [Variables: `${NAME}`](#variables-name)
  - [Sources: `env://`, `file://`, `secret://`](#sources-env-file-secret)
    - [Restrict the files](#restrict-the-files)
  - [Environment](#environment)
- [Secrets](#secrets)
  - [AWS Secrets Manager](#aws-secrets-manager)
  - [GCP Secret Manager](#gcp-secret-manager)
  - [Your own provider](#your-own-provider)
- [Without Factory](#without-factory)
- [Saving a file](#saving-a-file)
- [Troubleshooting](#troubleshooting)

## Quick start

```
go get github.com/effective-security/x/configloader
```

`config.yaml`:

```yaml
environment: dev
name: orders-${ENVIRONMENT}
log_dir: ${MYAPP_LOGS}/orders
db:
  url: postgres://orders:${secret://orders-db#password}@${ENVIRONMENT}.db:5432/orders
  max_conns: 10
```

```go
type Config struct {
	Environment string `yaml:"environment"`
	Name        string `yaml:"name"`
	LogDir      string `yaml:"log_dir"`
	DB          struct {
		URL      string `yaml:"url"`
		MaxConns int    `yaml:"max_conns"`
	} `yaml:"db"`
}

f, err := configloader.NewFactory(nil, []string{"/etc/myapp", "etc"}, "MYAPP_")
if err != nil {
	return err
}
f.WithSecretProvider(secrets) // only if secret:// is used

var cfg Config
file, err := f.Load("config.yaml", &cfg)
if err != nil {
	return err
}
```

A complete example, that runs as a test, is in
[`example_test.go`](example_test.go).

## How a config is loaded

1. **Find.** A relative name is looked up in `searchDirs`, in order.
   An absolute name is used as is.
2. **Merge.** The override for the host, and then the one from `WithOverride`,
   are merged into the config. See [Overrides](#overrides).
3. **Parse.** The result is parsed into the struct. Fields that are not in the
   files keep their values, so set the defaults before `Load`.
   A key that is not in the struct is an error.
4. **Expand.** All strings in the struct are expanded. See [Values](#values).

## File formats

The format is selected by the file extension:

| Extension | Format                     | `Factory.Load` tags | `Unmarshal` / `Marshal` tags |
| --------- | -------------------------- | ------------------- | ---------------------------- |
| `.json`   | JSON                       | `yaml`              | `json`                       |
| `.toml`   | [TOML](https://toml.io) 1.0 | `yaml`              | `yaml`                       |
| any other | YAML                       | `yaml`              | `yaml`                       |

> `Factory.Load` uses `yaml` tags for **all** formats, so a config can be
> converted to another format, or overridden by a file in another format,
> without any changes in the code. `json` and `toml` tags are not used.

The same config in each format:

```yaml
# config.yaml
environment: test
timeout: 30s
server:
  host: ${ENVIRONMENT}.local
  port: 8080
backends:
  - name: b1
    url: https://b1.${ENVIRONMENT}/
```

```toml
# config.toml
environment = "test"
timeout = "30s"

[server]
host = "${ENVIRONMENT}.local"
port = 8080

[[backends]]
name = "b1"
url = "https://b1.${ENVIRONMENT}/"
```

```json
{
  "environment": "test",
  "timeout": "30s",
  "server": {
    "host": "${ENVIRONMENT}.local",
    "port": 8080
  },
  "backends": [
    {
      "name": "b1",
      "url": "https://b1.${ENVIRONMENT}/"
    }
  ]
}
```

Notes:

- `Factory.Load` is strict: an unknown or duplicate key is an error.
  `Unmarshal` ignores unknown keys.
- `time.Duration` is a string, as `30s`. `time.Time` is RFC 3339, as
  `2026-01-02T03:04:05Z`; use a `string` field for TOML local dates and times.
- In YAML, quote a value that starts with a special character, or has `: ` or
  ` #` in it.
- `Marshal` to TOML sorts the keys, and omits null values.

## Overrides

The files are merged in this order, and the last one wins:

1. the config file
2. the override for the host, from the `.hostmap` file
3. the file from `WithOverride`

| Value                | Result                                                |
| -------------------- | ----------------------------------------------------- |
| string, number, bool | replaced                                              |
| map                  | merged, key by key                                    |
| list                 | **replaced**, not appended                            |
| null                 | clears the value (YAML and JSON, TOML has no null)    |
| another type         | error, for example a string instead of a list         |

Every file may be in a different format: `config.toml` can be overridden by
`override.yaml`.

The variables are expanded after the merge, so they can be used in overrides,
and the config sees `environment` from the override.

### By host name

Create a file with the name of the config and `.hostmap` suffix, for example
`config.toml.hostmap`. It's always YAML:

```yaml
override:
  build-server-1: config-ci.yaml
  johns-laptop: config-john.toml
```

The relative names are resolved from the folder of the config for an absolute
config name, or from the search folder where the config was found.

The host name is the first one that is not empty:

1. the parameter of `LoadForHostName`
2. the environment variable `HOSTNAME` with the prefix, as `MYAPP_HOSTNAME`
3. the host name of OS

It's case-sensitive. If the host is not in the file, there is no override.

### By file

```go
f.WithOverride("override.yaml")
```

A relative name is looked up in `searchDirs`. The file must exist.

### By environment

`WithEnvironment` replaces `environment` of the config, see
[Environment](#environment):

```go
f.WithEnvironment("prod")
```

## Check the config files

By default, the config, its hostmap and the overrides are read as they are: a
read of a pipe waits for its writer, and a file of any size is loaded. A check
before `Load` is not enough, as the file can be replaced after it. Instead,
check the file that is open, and return its content:

```go
const maxConfig = 1 << 20

f.WithConfigReader(func(name string) ([]byte, error) {
	// O_NONBLOCK: do not wait for the writer of a pipe
	file, err := os.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.Errorf("not a regular file: %s", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxConfig+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxConfig {
		return nil, errors.Errorf("file is too large: %s", name)
	}
	return data, nil
})
```

The reader is called with the absolute name of each file, and the returned
content is parsed. It's called once for each, or twice for a file that is both
the override of the host and the one from `WithOverride`. Only the override of the current host is read, not
all of the files in the hostmap. For a hostmap that does not exist, the error
must match `fs.ErrNotExist`, as the errors of `os` do.

It does not apply to `file://` values, which have
[their own reader](#restrict-the-files).

## Values

The strings are expanded in the fields of structs, lists and map values, at
any level. Map keys, and unexported fields, are not expanded.

### Variables: `${NAME}`

```yaml
url: https://${HOSTNAME}.${ENVIRONMENT}.local/${MYAPP_PATH}
```

A name is looked up in this order:

1. the variables of the loader:

   | Variable                   | Value                                                    |
   | -------------------------- | -------------------------------------------------------- |
   | `${HOSTNAME}`              | host name                                                |
   | `${NODENAME}`              | node name, derived from the host name                    |
   | `${LOCALIP}`               | local IP address                                         |
   | `${USER}`                  | the user of the process                                  |
   | `${NORMALIZED_USER}`       | the user without dots                                    |
   | `${ENVIRONMENT}`           | [environment](#environment): `dev`, `test`, `prod`, etc. |
   | `${ENVIRONMENT_UPPERCASE}` | environment in upper case                                |
   | `${MYAPP_CONFIG_DIR}`      | the folder of the config, or the value set in ENV        |

   These values win over the environment variables with the same name:
   `${USER}` is always the user of the process, even if `USER` is set to
   another one.

   All of them are also available with the prefix, and there the environment
   variables win: `${MYAPP_USER}` is the value of `MYAPP_USER`, if it's set and
   not empty, or else the same as `${USER}`.

2. the environment variables of the process, with or without the prefix.

`Load` also sets `MYAPP_CONFIG_DIR` in the environment of the process, unless
it's already set, for the files loaded by `UnmarshalAndExpand` and for child
processes. If several configs are loaded, it's the folder of the first one, but
`${MYAPP_CONFIG_DIR}` in each config is its own folder.

A name that is not found is an **empty string**. Use `env://` to require it.

Only `${NAME}` is a variable. `$NAME`, `$1` and `$$` are not changed, so it's
safe to use `$` in passwords and regular expressions. `${` can't be escaped;
to have it in a value, load the value with a source.

### Sources: `env://`, `file://`, `secret://`

| Value                        | Result                                                                |
| ---------------------------- | --------------------------------------------------------------------- |
| `env://DB_USER`              | The environment variable. It's an error if it's not set or is empty.  |
| `file:///run/secrets/db`     | The content of the file. It's an error if the file does not exist.    |
| `secret://db#password`       | The value from the [secret provider](#secrets).                       |

A source may be used in three ways:

```yaml
# 1. the whole value: it must start with the source
password: file:///run/secrets/db

# 2. a part of the value: inside of ${}
dsn: postgres://${env://DB_USER}:${file:///run/secrets/db}@localhost/

# 3. the variables are expanded first, so a source can have variables,
#    and a variable can have a source, for example:
#    MYAPP_PASSWORD=secret://db#password
key: secret://key-${ENVIRONMENT}
password2: ${MYAPP_PASSWORD}
```

Notes:

- `file://` is followed by a path, so an absolute path has three slashes. A
  relative path is from the **current** folder; for the folder of the config
  use `file://${MYAPP_CONFIG_DIR}/password.txt`.
- EOL at the end of the file is removed.
- A file can't be larger than 16 MB.
- `${}` can't be nested. Instead of `${secret://key-${ENVIRONMENT}}` use
  `secret://key-${ENVIRONMENT}`.
- If the value of `env://NAME` is a source, then it's not resolved. Use `${NAME}`.

#### Restrict the files

By default, `file://` can read any file that the process can. If a value in the
config is not fully trusted, allow only the folders that are expected:

```go
f.WithFileReader(configloader.FilesIn("/etc/myapp", "/run/secrets"))
```

A path outside of the folders, also by `..` or a symbolic link, is an error.
`FilesIn()` without folders does not allow any file. It restricts `file://`
values only, and not the config and its overrides, see
[Check the config files](#check-the-config-files).

> Never resolve a value from a request of a user by `ResolveValue`,
> `ExpandAll`, etc.: it can read the files, the environment variables and the
> secrets of the server.

### Environment

If the struct has a string field `Environment`, then its value is available as
`${ENVIRONMENT}`. It may be specified by a variable or a source:

```yaml
environment: ${MYAPP_STAGE}
dir: /data/${ENVIRONMENT}
```

`WithEnvironment` wins over the config.

## Secrets

`secret://` values need a `SecretProvider`:

```go
f.WithSecretProvider(secrets)
```

The providers for AWS and GCP are separate Go modules, so your application does
not depend on AWS or GCP packages, unless it imports them.

### AWS Secrets Manager

```
go get github.com/effective-security/x/configloader/awssm
```

```go
secrets, err := awssm.NewDefault(ctx)
if err != nil {
	return err
}
f.WithSecretProvider(secrets)
```

`secret://{name or ARN}[?version={id}|?stage={label}][#{key}]`

| Value                                      | Result                                          |
| ------------------------------------------ | ----------------------------------------------- |
| `secret://prod/db`                         | the current version                             |
| `secret://prod/db#password`                | `password` from the secret with JSON            |
| `secret://prod/db?stage=AWSPREVIOUS`       | the version with the staging label              |
| `secret://prod/db?version=EXAMPLE1-90ab#k` | the version with ID, `k` from JSON              |
| `secret://arn:aws:secretsmanager:...`      | by ARN, for example from another account         |

The region and credentials are from the environment, shared config files or
the instance role. Required permission: `secretsmanager:GetSecretValue`.

### GCP Secret Manager

```
go get github.com/effective-security/x/configloader/gcpsm
```

```go
secrets, err := gcpsm.NewDefault(ctx, "my-project")
if err != nil {
	return err
}
defer secrets.Close()
f.WithSecretProvider(secrets)
```

`secret://{name}[?version={version}][#{key}]`

| Value                                     | Result                               |
| ----------------------------------------- | ------------------------------------ |
| `secret://db`                             | the latest version, in `my-project`  |
| `secret://db#password`                    | `password` from the secret with JSON |
| `secret://db?version=5`                   | the version                          |
| `secret://projects/other/secrets/db`      | from another project                 |

The credentials are
[Application Default Credentials](https://cloud.google.com/docs/authentication/application-default-credentials).
Required role: `roles/secretmanager.secretAccessor`.

Both providers cache the secrets, so several keys of the same secret need one
request. To see a rotated secret, create a new provider.

### Your own provider

Implement `SecretProvider`. The name is the value without `secret://`:

```go
type vault struct{ /* ... */ }

func (v *vault) GetSecret(name string) (string, error) {
	// return an error, if the secret is not found
}
```

## Without Factory

To load a file without search folders, overrides and strict mode:

```go
// load only
err := configloader.Unmarshal("clients.toml", &clients)

// load from the content that is already read: the name is for the format and
// the errors, and the file is not opened
err := configloader.UnmarshalData("clients.toml", data, &clients)

// load and expand
configloader.SecretProviderInstance = secrets
err := configloader.UnmarshalAndExpand("clients.toml", &clients)

// resolve a single value
password, err := configloader.ResolveValue("file:///run/secrets/db")

// expand with your own variables
e := configloader.Expander{
	Variables: map[string]string{
		"TENANT": "acme",
	},
	SecretProvider: secrets,
}
url, err := e.Expand("https://${TENANT}.local/")
```

The functions use the global `SecretProviderInstance`. `Factory` and `Expander`
do not: they use only their own provider. `Expander` also has `ResolveValue`,
`ExpandAll` and `UnmarshalAndExpand`, and its `ReadFile` can
[restrict the files](#restrict-the-files). There are no variables of the loader,
as `${HOSTNAME}` or `${ENVIRONMENT}`, only the environment variables.

## Saving a file

```go
err := configloader.Marshal("/var/lib/myapp/state.yaml", state)
```

The format is selected by the extension, and only the owner can read the file.
The file is replaced by rename, so it's never half written, even after a crash.
The folder must be writable, and the file can't be a mount point itself, for
example a single file mounted to a container: mount the folder.

## Troubleshooting

| Error                                                | Reason                                                                                         |
| ---------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `file "x" not found in [...]`                        | The name is relative, and it's not in any of `searchDirs`.                                     |
| `field x not found in type`                          | A key that is not in the struct. Check the spelling, and that the field has a `yaml` tag.      |
| `can't merge a scalar into a sequence`               | The types in the config and its override are different.                                        |
| `unable to resolve variables`                        | `${` without `}`, nested `${}`, or the value of a variable has `${` in it.                     |
| `environment variable not set`                       | `env://` requires the variable to be set, and not empty.                                       |
| `secret loader not provided`                         | `secret://` is used without `WithSecretProvider`, or `SecretProviderInstance` without Factory. |
| A value is empty                                     | `${NAME}` is not set. Use `env://NAME`, or `${env://NAME}`, to have an error.                  |
| `file is not in the allowed folders`                 | `file://` is outside of the folders in `WithFileReader`.                                       |
| `path escapes from parent`                           | `file://` is a symbolic link to a file outside of the folders in `WithFileReader`.             |
| `${MYAPP_CONFIG_DIR}` is the folder of another config | `MYAPP_CONFIG_DIR` is set in the environment, or the file is loaded without `Factory`.         |

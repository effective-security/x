# x

`x` is a collection of small, focused Go utility packages grouped into a single Go module.

## Supported Packages

| Package      | Description                                             |
| ------------ | ------------------------------------------------------- |
| configloader | Load YAML/JSON/TOML config with overrides and secrets   |
| ctl          | Kong-based CLI helpers (version flag, bool-pointer)     |
| enum         | Generic enum and bit-flag helpers (Go 1.18+ generics)   |
| fileutil     | File and folder utilities, live file reloader, resolver |
| flake        | Sonyflake-inspired unique ID generator                  |
| format       | String, number, boolean, and time formatting utilities  |
| guid         | Simple GUID/UUID generator                              |
| maps         | Generic map helpers and typed `sync.Map`                |
| netutil      | Free port discovery, local IP, node info, URL parsing   |
| print        | JSON/YAML/table/text printers                           |
| slices       | Common slice operations (equal, contains, unique, etc.) |
| ticker       | Context-aware ticker with callback and status tracking  |
| urlutil      | URL and querystring helpers, public endpoint builder    |
| values       | Generic any-to-typed conversion and MapAny utilities    |

Separate Go modules, to not depend on cloud SDKs unless they are used:

| Module             | Description                                     |
| ------------------ | ----------------------------------------------- |
| configloader/awssm | `secret://` values from AWS Secrets Manager     |
| configloader/gcpsm | `secret://` values from GCP Secret Manager      |

## Installation

```bash
go get github.com/effective-security/x
```

## Usage

Import the package(s) you need in your Go code. For example, to load configuration:

```go
import "github.com/effective-security/x/configloader"

func main() {
    factory, err := configloader.NewFactory(nil, []string{"etc"}, "MYAPP_")
    if err != nil {
        log.Fatal(err)
    }
    var cfg Config
    if _, err := factory.Load("config.yaml", &cfg); err != nil {
        log.Fatal(err)
    }
    // Use cfg...
}
```

And to find a free TCP port:

```go
import "github.com/effective-security/x/netutil"

l, port, err := netutil.ReservePort("localhost")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Listening on port %d\n", port)
log.Fatal(http.Serve(l, nil))
```

See individual package directories for more examples and detailed documentation.

## Development

Requires Go 1.27 or newer and GNU Make.

```bash
# List available make targets
make help

# Format, lint, generate code, and run tests with coverage
make all
```

The current release version is managed in the `.VERSION` file and published via GitHub Actions.
All modules are released with the same version. To upgrade from v1.0, see the
[release notes](Documentation/RELEASE_NOTES_1.1.md).

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.

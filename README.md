# dnsroot

[![CI](https://github.com/kwitsch/dnsroot/actions/workflows/ci.yml/badge.svg)](https://github.com/kwitsch/dnsroot/actions/workflows/ci.yml)

Generates a Go file with the names and addresses of the 13 DNS root servers from the [named.root](https://www.internic.net/domain/named.root) file of InterNIC. The addresses are part of your program; nothing is downloaded at run time.

## Usage

Add the generator as a tool to your module:

```bash
go get -tool github.com/kwitsch/dnsroot
```

Add the directive to a file of the package that needs the addresses:

```go
package roots

//go:generate go tool dnsroot
```

`go generate ./...` then writes `dnsroot.go` into the directory of that file. It contains these functions:

| Function                           | Result                             |
| ---------------------------------- | ---------------------------------- |
| `AllServers() []*model.RootServer` | all root servers                   |
| `AllA() []string`                  | IPv4 addresses of all root servers |
| `AllAAAA() []string`               | IPv6 addresses of all root servers |

`model.RootServer` from `github.com/kwitsch/dnsroot/pkg/model` has the fields `Name`, `Formerly`, `OperatedBy`, `A` and `AAAA`. Its methods `IPA()` and `IPAAAA()` return the addresses as `net.IP`.

## Updates

Run `go generate ./...` again to update the file. It is only written if the root zone or the generator has a new version. The download has to be a complete `named.root` file; after an error the existing file stays unchanged.

| Exit code | Meaning                                                          |
| --------- | ---------------------------------------------------------------- |
| `0`       | file written or already up to date                               |
| `1`       | `GOPACKAGE` is not set: the generator was not run by go generate |
| `2`       | download or generation failed                                    |

`go generate` itself reports a failure with exit code 1.

## Development

Requires the Go version from `go.mod`.

```bash
go test ./...
golangci-lint run
go generate .        # updates dnsroot.go of this repository
```

[AGENTS.md](AGENTS.md) describes the structure and the rules of the repository.

## License

[MIT](LICENSE)

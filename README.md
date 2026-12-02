# wann

*"Wann?"* — "When?" A command-line tool that converts a time from one place to another.

## Features

- 🕑 Converts times between cities: `wann 14:00 Berlin Tokyo`
- 🌍 Accepts common city names (case-insensitive) and full IANA zones like `Europe/Berlin`
- 📅 Shows the day shift when the result falls on another date (`(+1 day)` / `(-1 day)`)
- ⏰ `now` keyword converts the current time
- 🍂 Handles daylight saving time automatically (today's date decides the offset)
- 🖥️ Cross-platform, zero dependencies — just the Go standard library

## Usage

```bash
wann <time|now> <from> <to>
```

### Examples

```bash
$ wann 14:00 Berlin Tokyo
14:00 in Berlin (CET) is 22:00 in Tokyo (JST)

$ wann now "New York" London
09:30 in New York (EST) is 14:30 in London (GMT)

$ wann 23:30 Berlin Sydney
23:30 in Berlin (CET) is 09:30 in Sydney (AEDT) (+1 day)
```

Multi-word city names need quotes or underscores: `"New York"` or `new_york`.

## Installation

```bash
make build     # builds ./wann
make install   # installs to GOPATH/bin
```

## Development

```bash
make test      # run tests
make check     # fmt + vet + test
```

## Releases

Push a tag to trigger the release workflow — it runs tests, builds binaries for Linux, Windows, and macOS (Intel + Apple Silicon), and publishes them with checksums to a GitHub Release:

```bash
git tag v1.0.0 && git push --tags
```

## License

[The Unlicense](https://unlicense.org) — public domain. See [LICENSE](LICENSE).

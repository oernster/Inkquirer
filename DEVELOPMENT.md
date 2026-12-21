# Development

How to work on the newspaper from source. Every command is PowerShell, run
from the repository root unless it says otherwise. The program builds for
the tablet; the build and deploy scripts that put it there arrive with
phase 4 (see [ARCHITECTURE.md](ARCHITECTURE.md), section 5).

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network.

## Getting the source

The newspaper builds against the shared module, `remarkablepro-common`,
which `go.mod` reaches through a `replace` directive pointing at
`../reMarkablePro-common`; its gate script lives there too. Clone both into
the same folder:

```powershell
git clone https://github.com/oernster/reMarkablePro-common.git
```

```powershell
git clone https://github.com/oernster/Inkquirer.git
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building for the tablet

The composition root is `cmd/inkquirer`. It runs only under AppLoad, which
hands it the screen through the `QTFB_KEY` variable, so it does not run on
the development machine. This checks that it builds for the tablet:

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; go build -o inkquirer ./cmd/inkquirer; Remove-Item Env:GOOS, Env:GOARCH
```

On the tablet it keeps its files under the user's own folders, so no path
is fixed in the code:

| File | Where |
|---|---|
| The settings file (the owner's own feeds, optional) | `inkquirer/settings.json` in the config folder (`~/.config` on the tablet) |
| The kept edition and its pictures | `inkquirer/edition/` in the cache folder (`~/.cache`) |
| The log | `inkquirer/inkquirer.log` in the cache folder |

## Standing rules

- A rule the paper follows is written as a requirement in REQUIREMENTS.md
  first, with a worked example; the requirements are baselined, so a change
  arrives as a numbered amendment with its reason.
- Code the dashboard already has is moved into `remarkablepro-common` and
  shared, never copied.
- The domain and application layers stay at 100% coverage; each new rule
  gets a test, then the rule is taken out to see the test fail.
- A golden image is redrawn only for a deliberate change, then looked at
  against the mock-ups before it is kept ([TESTING.md](TESTING.md)).


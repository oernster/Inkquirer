# Development

How to work on the newspaper from source and put it on the tablet. Every
command is PowerShell, run from the repository root unless it says
otherwise. Every script also has a twin for macOS and Linux, run from a terminal:
`test.sh`, `build.sh`, `deploy.sh <tablet address> [settings file]` and
`common.sh --check`. Each runs the same steps as its `.ps1` and builds the
same binary; the shared module's `gate.sh`, `build-app.sh` and
`deploy-app.sh` hold them.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key. The
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step:

1. developer mode, which erases the tablet;
2. the root password in its settings;
3. the first SSH over USB at `10.11.99.1`;
4. an SSH key (so the scripts never ask for a password) and how to keep it;
5. SSH over Wi-Fi with `rm-ssh-over-wlan on` and a fixed address;
6. xovi and AppLoad.

## Getting the source

```powershell
git clone https://github.com/oernster/Inkquirer.git
```

```powershell
Set-Location Inkquirer
```

The newspaper builds against the shared module, `remarkablepro-common`,
which `go.mod` reaches through a `replace` directive pointing at
`../reMarkablePro-common`. Its gate, build and deploy scripts live there
too. Nothing needs cloning by hand: `build.ps1`, `test.ps1` and `deploy.ps1`
each run `common.ps1` first. When the folder is missing, it clones the
module there from the same GitHub account as this repository's `origin`.
A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

`.\common.ps1 -Check` prints the address it would clone from and asks the
server whether it exists, without cloning.

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## The settings file

The newspaper needs no settings: with none it shows the catalogue's eight
sections. To add a "My feeds" section first among the tabs (FR-019), list
your feeds under `feeds`, in the shape the dashboard's settings file uses;
`settings.example.json` shows it. At most eight feeds, each with a name of
up to 40 characters and an https address.

The paper also writes one key of its own there: `sourcesOff`, the
publishers turned off from the menu's Choose sources (FR-026). It rewrites
only that key, keeping everything else as you wrote it; it makes the file
when there is none. A name it does not know is ignored and logged; a list
turning every source off is ignored, every source then on (FR-031).

A file that is not JSON or lists a feed that cannot be used does not stop
the app: the screen names the file and what is wrong with it.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`, the one every
reMarkablePro app runs. In order, it:

1. Runs `test.ps1` (see [TESTING.md](TESTING.md)); a failure stops the build
   with "The gate failed; nothing was built."
2. Reads `VERSION`.
3. Empties `build\inkquirer`.
4. Builds `cmd/inkquirer` for `linux/arm64` with `CGO_ENABLED=0`,
   `-trimpath` and `-ldflags "-s -w"` into
   `build\inkquirer\inkquirer`.
5. Scales the logo into the launcher icon with `cmd/genicon`, writing
   `build\inkquirer\icon.png`.
6. Writes `build\inkquirer\external.manifest.json` from
   `appload\external.manifest.json` plus the version.
7. Lists the three files and prints "Built inkquirer <VERSION> in <folder>".

Check it worked by the exit code, not the text:

```powershell
.\build.ps1; "BUILD=$LASTEXITCODE"
```

## Deploying

A running binary cannot be replaced, so close the newspaper first, from its
own menu (Close The Inkquirer) or over SSH:

```powershell
ssh root@<tablet address> 'pidof inkquirer && kill $(pidof inkquirer) || echo not running'
```

Then copy the build across:

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files in `build\inkquirer` to
`/home/root/xovi/exthome/appload/inkquirer/` (C-1), marks the binary
executable and never touches the settings file. `-SettingsFile` uploads one
to `/home/root/.config/inkquirer/settings.json`, replacing any there,
including the sources chosen from the menu:

```powershell
.\deploy.ps1 -Tablet <tablet address> -SettingsFile <path to your settings.json>
```

To be sure the tablet runs what you built, compare the two hashes:

```powershell
(Get-FileHash build\inkquirer\inkquirer).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkquirer/inkquirer"
```

Then open AppLoad on the tablet and start The Inkquirer.

## Updating

Close The Inkquirer, build, deploy without `-SettingsFile`, start it again.
The kept edition stays where it is, so the paper opens on it before the
first refresh lands (FR-016).

## The time zone

The paper writes its dates and times in the tablet's own time zone, which
is UTC unless it is set. Set it once over SSH, naming your zone as the
tz database does (for example `Europe/Paris`):

```powershell
ssh root@<tablet address> "timedatectl set-timezone <your zone>"
```

`/etc` on the Paper Pro is held in memory, so the setting is lost at
reboot. xovi runs every script in `/home/root/xovi/scripts/pre-start/`
each time it starts, before AppLoad can, so a script there holding the
same `timedatectl` line sets it again after each reboot. This one writes
it as `timezone.sh` and marks it executable:

```powershell
ssh root@<tablet address> 'f=/home/root/xovi/scripts/pre-start/timezone.sh; printf "%s\n" "#!/bin/sh" "timedatectl set-timezone <your zone>" > $f; chmod +x $f'
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps
its files under the user's own folders, so no path is fixed in the code:

| File | Where |
|---|---|
| The settings file (optional) | `/home/root/.config/inkquirer/settings.json` |
| The kept edition and its pictures | `/home/root/.cache/inkquirer/edition/` |
| The log | `/home/root/.cache/inkquirer/inkquirer.log` |

The log is capped as the dashboard's is, by the shared runtime
(NFR-LOG-001):

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkquirer/inkquirer.log"
```

Each run starts with "inkquirer <version> starting" and ends with
"inkquirer stopping"; every failed feed, picture or story is logged with
its reason.

## Removing it

These delete the app, then its settings, kept edition and log, from the
tablet. They cannot be undone; keep a copy of your settings first if you
want them.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkquirer"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkquirer /home/root/.cache/inkquirer"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address, try `ssh root@<tablet address>` |
| "Copying the app failed (is The Inkquirer still open on the tablet?)." | the binary is in use | close the newspaper, deploy again |
| "Nothing built yet: run .\build.ps1 first." | `build\inkquirer` is empty | build first |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |
| "Settings need attention" | the settings file is not JSON or lists a feed that cannot be used | the screen names the file and the fault; fix it and deploy with `-SettingsFile` |

## The README pictures

`cmd/screenshot` fetches a live edition and one section's pictures once
(with the app's own adapters), then draws that section in both layouts with
the app's own painter into `docs\inkquirer-landscape.png` and
`docs\inkquirer-portrait.png`. The photos belong to their publishers, so
each is blurred past recognition and marked REDACTED:

```powershell
go run ./cmd/screenshot -section Business -off "BBC,NPR,The Independent" -out docs
```

`-section` names the section drawn (the front page when it is left out; a
name the sources on do not have is refused). `-off` names the sources left
out, as the settings file names them.

The pictures name nobody. Choose a section and sources whose stories name no
person, in the headline or the text beneath it; news sections rarely manage
it, while a business or science section from one publisher often does. Look
at every line before committing a picture: it is live news, so the choice
that worked last time may not work today.

## The icon and the fonts

The launcher icon is the app's logo, `assets/app-icon.png`, scaled by
`cmd/genicon` at build time to 512 by 512 (the size AppLoad's own apps use,
`screens.IconSize`) with its transparency kept; the shared
`genicon.FromLogo` refuses a logo smaller than that rather than blur it. DejaVu Sans 2.37 and DejaVu
Serif 2.37 are embedded from the shared module's `ui/canvas/fonts`, with
their licence beside them.

## Versioning

`VERSION` holds the only version. `files.go` embeds it, so About, the
log's first line and a `go run` all read the same file with no build
step between; the build also writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the paper follows is written as a requirement in REQUIREMENTS.md
  first, with a worked example; the requirements are baselined, so a change
  arrives as a numbered amendment with its reason.
- Code the dashboard already has is moved into `remarkablepro-common` and
  shared, never copied.
- The domain and application layers stay at 100% coverage; each new rule
  gets a test, then the rule is taken out to see the test fail.
- A golden image is redrawn only for a deliberate change, then looked at
  by eye before it is kept ([TESTING.md](TESTING.md)).

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.

# Inkquirer - a reMarkablePro newspaper

![The newspaper's section page in landscape, a mock-up with sample text](LAYOUT-MOCKUP.svg)

*The approved layout mock-up, with sample text. Held the other way round,
the tablet shows the portrait page in [PORTRAIT-MOCKUP.svg](PORTRAIT-MOCKUP.svg).*

An RSS based newspaper for the reMarkable Paper Pro: stories from several
news feeds laid out as a printed front page, a page per section, with
pictures in colour and the full text of any story a tap away.

**For:** the owner of a reMarkable Paper Pro in developer mode, with xovi
and AppLoad, who wants a paper to read rather than a list of headlines.
**Not for:** an unmodified tablet; anyone wanting past editions, search,
sharing or notebooks, which it leaves alone.

## Status

All four phases are built: the newspaper's rules, tested to 100%; fetching
the stories, their pictures and the edition kept on the tablet; the section
pages in both layouts, the tabs, tap to read, the corner menu and turning
with the tablet, each checked against golden images; the AppLoad launcher,
"The Inkquirer", with its build and deploy. Choose sources, in the corner
menu, turns each publisher on or off; the choice is kept on the tablet.

## Install

Build it and copy it to the tablet over SSH; then start The Inkquirer from
AppLoad. It builds against the shared module,
[reMarkablePro-common](https://github.com/oernster/reMarkablePro-common),
which is not fetched for you: clone it into the same folder as the paper.
[DEVELOPMENT.md](DEVELOPMENT.md) has every step:

```powershell
git clone https://github.com/oernster/reMarkablePro-common.git
```

```powershell
git clone https://github.com/oernster/Inkquirer.git
```

```powershell
Set-Location Inkquirer
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

## Test

```powershell
.\test.ps1
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does, baselined
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers, the rules and the phases
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Licence

GPL-3.0; see [LICENSE](LICENSE).

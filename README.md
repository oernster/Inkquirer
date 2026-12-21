# Inkquirer - a reMarkablePro newspaper

![The newspaper's section page in landscape, a mock-up with sample text](LAYOUT-MOCKUP.svg)

*The approved layout mock-up, with sample text; the app is being built and
does not run on a tablet yet. Held the other way round, the tablet shows the
portrait page in [PORTRAIT-MOCKUP.svg](PORTRAIT-MOCKUP.svg).*

An RSS based newspaper for the reMarkable Paper Pro: stories from several
news feeds laid out as a printed front page, a page per section, with
pictures in colour and the full text of any story a tap away.

**For:** the owner of a reMarkable Paper Pro in developer mode, with xovi
and AppLoad, who wants a paper to read rather than a list of headlines.
**Not for:** an unmodified tablet; anyone wanting past editions, search,
sharing or notebooks, which it leaves alone.

## Status

Phases 1 to 3 of 4 are built: the newspaper's rules, tested to 100%;
fetching the stories, their pictures and the edition kept on the tablet; the
section pages in both layouts, the tabs, tap to read, the corner menu and
turning with the tablet, each checked against golden images. Putting it on
the tablet follows; [ARCHITECTURE.md](ARCHITECTURE.md) lists the phases.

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

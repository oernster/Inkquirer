# Inkquirer - a reMarkablePro newspaper

![The newspaper's Science section in landscape, with stories from New Scientist, The Guardian and NASA, drawn from a live edition](docs/inkquirer-landscape.png)

*A live edition's Science section, mixing three publishers' feeds on one
page, drawn by the app's own painter with
`cmd/screenshot`. The photos belong to their publishers, so here they are
blurred and marked; on the tablet they show in full. Held the other way
round, the tablet shows the [portrait page](docs/inkquirer-portrait.png).*

An RSS based newspaper for the reMarkable Paper Pro. It reads 33 feeds from
11 publishers (BBC, The Guardian, The Independent, The i Paper, Metro, The
Mirror, The Standard, NPR, Wired, New Scientist and NASA) and mixes them on
every page: a front page plus seven sections, with pictures in colour and
the full text of any story a tap away. Each story carries its publisher's
name and appears once on a page; any publisher can be turned off from the corner menu.

> **Commercial licences available.** Inkquirer is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the stories and the pictures keep
> their own terms. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

**For:** anyone with a reMarkable Paper Pro in developer mode, with xovi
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
AppLoad. In outline:

1. Back up your documents first: turning on developer mode erases the tablet.
   [Keep your documents](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#before-you-start-keep-your-documents)
   shows how to back them up and restore them afterwards.
2. Turn on developer mode on the tablet, connect over
   USB at `10.11.99.1` with the root password from its settings, add an SSH
   key and turn on SSH over Wi-Fi with `rm-ssh-over-wlan on`.
3. Install xovi and AppLoad with remagic, a community installer, built from
   a fork at a fixed commit:
   [SETUP.md step 6](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#6-install-xovi-and-appload)
   gives the commands for Windows, macOS and Linux.
4. Clone this repository and run its build and deploy scripts. The shared
   module, [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common),
   is fetched beside it automatically the first time.

The shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
gives every step and menu; [DEVELOPMENT.md](DEVELOPMENT.md) covers the
paper's own. With Go 1.26 installed and the tablet prepared:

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

On macOS and Linux:

```sh
git clone https://github.com/oernster/Inkquirer.git
cd Inkquirer
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad does not come back until xovi is
set up again:
[After a reMarkable software update](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update)
gives the steps.

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does, baselined
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers, the rules and the phases
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Supporting the project

Inkquirer is free and stays free: no paid tier, no licence key and nothing held
back behind a donation. If you enjoy it, a drink for the author supports the work
on this and the other free apps.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="docs/donate-large.png" alt="Donate to Inkquirer" width="120"></a>

## Licence

GPL-3.0; see [LICENSE](LICENSE). A commercial licence for my own code is also
available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

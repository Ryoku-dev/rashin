# Ryoni

Ryoni is a standalone Linux app and the home of the Oni system: agent chats,
projects and worktrees, bots, desktop tools, Oni Helper, the Gate, Kura and the
Shield. Bring your own agent harness and models. No hosted account or Ryoku
installation is required.

## Install

From a source checkout:

```sh
git clone https://github.com/Ryoku-dev/ryoni.git
cd ryoni
./install.sh --source
```

The installer offers detected harnesses interactively and sets up session startup.
For unattended installation, choose integrations explicitly:

```sh
./install.sh --source --yes --harness omp,codex
```

The default prefix is `~/.local`. Use `--prefix /absolute/path` to choose
another. Installation is per-user: no root, system package replacement,
account sign-in or SSH-key changes. Noninteractive installation without
`--harness` connects no harnesses; `--harness all` explicitly connects every
detected supported harness.

Prebuilt archives and matching SHA-256 files are on
[Releases](https://github.com/Ryoku-dev/ryoni/releases). Verify the checksum
before extracting the bundle:

```sh
sha256sum -c ryoni-linux-amd64.tar.gz.sha256
tar -xzf ryoni-linux-amd64.tar.gz
cd ryoni-linux-amd64
./install.sh
```

From an extracted release bundle, run its `./install.sh`. This lane needs no
Go toolchain or C/C++ compiler. An existing payload can be installed with
`./install.sh --from /path/to/payload`; an archive requires its independently
checked digest:

```sh
./install.sh --archive ryoni-linux-amd64.tar.gz --sha256 '<release SHA-256>' --yes
```

Read `./install.sh --help` for all options. `--no-start` stages an install
without activating it. `--autostart auto` uses a systemd user service where
available, otherwise XDG autostart; `systemd`, `xdg`, `runit` and `none` select
an explicit lane. The systemd lane installs a user unit and an XDG login
starter, without changing system services. The runit lane writes a user service
under `$XDG_CONFIG_HOME/service/ryoni`; it needs your own `runsvdir`.

### Requirements

- Linux; a working graphical session for the Gio app.
- Quickshell and its Qt 6 modules for approvals and helper surfaces.
- A supported Wayland compositor, currently niri or Hyprland, for the
  compositor-specific desktop controls.
- Python 3.9 or newer for installation and the accessibility bridge; PyGObject and AT-SPI
  for reading and acting on accessible apps, `grim`, `slurp` and
  `wl-clipboard` for screen regions and clipboard operations.
- libsecret's `secret-tool` and an unlocked Secret Service keyring for
  remembered unlocks and a complete `--purge`.
- Bubblewrap with usable unprivileged user namespaces for shielded harnesses.
  Oni refuses a shield it cannot enforce.
- An installed harness. ACP chats may also need that harness's ACP adapter.
  Piper/voices, a playback tool, Obscura, agent-browser and a Chromium-family
  browser are optional dependencies of their respective features.

Source builds additionally need Go 1.26 or newer, a C/C++ toolchain,
`pkg-config`, Wayland and xkbcommon headers, and Gio's EGL, Vulkan and X11
build dependencies. Preflight names missing tools rather than installing
system packages behind your back.

## Start and connect

```sh
ryoni on
ryoni app
```

Open **Settings > Harnesses** to connect, disconnect or register a harness.
The built-in integrations are Claude Code, Codex, omp, pi and Hermes. Connecting
installs only Ryoni's skill, prompt hook/plugin and, when enabled, its Gate
configuration. It never replaces the harness or copies an account's keys.

The Gate, browser use and Oni Helper have their own opt-in switches. Keys and
logins belong in Kura. Approvals remain fail-closed and must be answered by the
person, not by the requesting agent.

`ryoni-service` is the independent desktop runtime. It starts `onid` on demand,
holds its lifeline, manages bot wakeups and desktop surfaces, and provides the
browser bridge and compositor seam. No Ryoku daemon is required. `ryoni off`
stops the runtime and its children and restores Gate wiring, but leaves
connected hooks silent for the next start.

On Ryoku, Appearance follows the shared desktop Style choice. Elsewhere,
Ryoni's Appearance page owns its four designs, colours, light/dark and motion.
The browser helper has its own extension and native-host identity; it does not
replace the Ryoku browser-palette extension. Unsigned browser builds may need
manual loading; preparing files is not the same as a browser connection.

## Uninstall, clear out, reinstall

```sh
./uninstall.sh --yes
# Or, after installation:
ryoni-uninstall --yes
```

Uninstall stops only Ryoni's runtime, disconnects its harness integrations even
without a running daemon, restores Gate configuration, and removes its owned
binaries, session startup files, desktop entry, icon and browser-host setup.
Receipts identify owned files and settings. Unrelated harness configuration,
accounts and history are preserved. Modified installed files are preserved and
reported as conflicts, not silently deleted or overwritten.

Close an open Ryoni app window before removal. For unreceipted legacy builds,
`--legacy` lists the exact old product-named files it will remove and asks for
confirmation unless `--yes` is given. Add `--legacy-rashin` only to include the
old `rashin` alias. Use the verified release's `uninstall.sh`, or:

```sh
./uninstall.sh --legacy --tools /path/to/verified-release/bin --yes
```

Source cleanup builds its own offline tools if no trusted installed tools are
available. Live unreceipted daemons must be stopped through their owner first;
the cleanup script does not kill a process merely because its name matches.

Default uninstall preserves chats, Kura, settings and app data. For a fresh
application state:

```sh
./uninstall.sh --purge --yes
./install.sh --source --yes --harness omp,codex
```

**Purge is destructive:** it removes Ryoni's own private data, including Kura's
sealed credentials and remembered-unlock entries. Back up anything you need
first. A reachable, unlocked session keyring is needed to finish clearing
remembered unlocks; unavailable keyrings are reported, not silently skipped.
Authored Git repositories/worktrees block purge: move them or remove them with
Git first so their registrations and your work stay intact. Purge does not
authorize deleting unrelated projects, the shared Ryoku vault, harness accounts
or SSH keys. For a custom prefix, pass the same `--prefix` to installation and
removal. Repeating the ordinary install command updates or reinstalls the app.

An older embedded Ryoku shell may still own Oni's startup socket. Update and
restart that shell before the standalone runtime takes over; the installer
must not steal a live socket or terminate the desktop.

## Source and preserved work

| Path | Purpose |
|---|---|
| `cmd/`, `internal/`, `client/`, `wire/` | Oni daemon, CLI, protocols, Gate, Kura, Shield and tools |
| `app/` | Native Gio app |
| `desktop/runtime/` | Independent supervisor, desktop bridge and runtime QML dependencies |
| `desktop/oni/`, `desktop/ask/`, `desktop/browser/` | Approvals, helper, machine view and browser extension |
| `wayland/` | Pointer and keyboard helpers with their local build inputs |
| `lib/` | Bundled shared libraries; no Hyperion checkout replacements |
| `knowledge/` | Bounded shipped guidance for harness requests |
| `scripts/`, `packaging/`, `release/` | Build, install/remove and release delivery |
| `docs/` | Product/CLI guides, authored design research and inherited pending work |
| `e2e/` | Isolated daemon, harness and desktop integration scenarios |

This repository retains the original Rashin history; the pre-extraction tree
is preserved on `archive/rashin-before-extraction`. The current app and Oni
source were gathered from Ryoku's Hyperion line, including its `oni-revision`
work. Authored helper studies are under `docs/research/`; third-party extension
bundles, browser profiles, private signing keys and local credentials are not
part of the source distribution. Historical `ryoku/oni` data-directory names
remain compatible; they are not a runtime dependency on Ryoku.

See [the full guide](docs/oni.md), [CLI reference](docs/cli.md) and
[inherited pending work](docs/ryoni-todo.md). Existing sample-data destinations
remain labelled in the app rather than being presented as live integrations.

## License

GPL-3.0. Third-party notices and font/icon licenses travel with the sources and
release payloads; see `NOTICE` and `app/packaging/THIRD-PARTY-NOTICES`.

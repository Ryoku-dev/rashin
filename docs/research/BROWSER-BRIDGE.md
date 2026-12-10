# Oni Helper: browser bridge and system-wide reach

Research for the Oni Helper section (owner direction of 2026-12-08, `local://helper-direction.md`).
Question: how does the helper get first-class support in browsers on Ryoku, and how does it work
everywhere else.

Conventions. Paths are repo-relative to the hyperion worktree `/dev/shm/oni-rev/wt` (branch
`oni-revision`, equal to origin/hyperion `f8d328b7a`). "Verified" means read in source or a primary
doc, with the link in Sources. `[INFERENCE]` marks a claim I did not verify; section 9 lists them as
checks to run before building. Nothing here ran a browser, a compositor or onid.

---

## 0. The answer in one screen

1. **A Ryoku WebExtension already exists and already has the whole delivery chain.**
   `ryoku/browser/` ("Ryoku Theme", MV3 for Chromium, MV2 for Firefox, fixed Chromium id
   `mcmfbdeecgccbnlekdmalihgmpbplcij`, Firefox id `ryoku-theme@ryoku.arch`), the native host
   `ryoku_theme` (`ryoku/shell/ipc/browserhost.go`, run as `ryoku-shell browser-host`), the doctor
   reconciler that writes host manifests (`ryoku/cli/internal/doctor/reconcile_browser.go`) and the
   Zen policy reconciler that installs a signed XPI from a `file://` path
   (`ryoku/cli/internal/doctor/reconcile_zen.go`). The helper should be **a second feature of this
   extension and host, not a second extension**: one install, one host process per browser, one set
   of manifests.
2. **Ship without a store like this.**
   - Chromium family: a CRX3 signed with a Ryoku-held key, named by a standalone external-extension
     JSON (`external_crx` + `external_version`). On Linux this installs with no prompt, and the user
     can still uninstall it. No enterprise policy, so no "managed by your organization" label.
   - Firefox family: an AMO-signed unlisted XPI named by `ExtensionSettings` with
     `installation_mode: normal_installed` and a `file://` `install_url`. Signing is not optional on
     release builds.
   - Host manifests go in per-user directories (the only ones every fork reads). The browser itself
     checks `allowed_origins` / `allowed_extensions`.
   - Everything is written only when the user turns Oni Helper on, and removed when they turn it off.
3. **Architecture: the shell owns all the chrome; the extension senses and acts in the page.**
   Option (c), a hybrid that leans on (b). The extension never draws a bubble. It reports selection,
   page and field context and performs two in-page acts (highlight, write-back). The shell draws the
   four-design bubbles as layer surfaces.
4. **Placement on Wayland needs no window geometry for mouse selections.** At `mouseup` the page knows
   the pointer's viewport coordinates and the shell knows the pointer's global coordinates, so
   `contentOrigin = pointerGlobal - k * mouseupClient` solves the browser-chrome offset exactly. Then
   `rectGlobal = contentOrigin + k * rectClient`. `k` is the CSS-to-logical scale. This works on niri
   tiled windows, where the wm seam has no position, and on Hyprland.
5. **The browser host should talk to the shell daemon, not onid.** Selection events are frequent and
   must not wake onid; onid is started on demand and stops after a minute idle. The shell daemon is
   already onid's supervisor and its admin-side client. The host reaches a **narrow socket in the
   shell daemon** that accepts only helper ops, and the daemon names its caller from the kernel with
   the same discipline as onid's `peer` package. onid sees only actions, from its existing admin
   client. No new caller class in onid, and Kura is unreachable by construction.
6. **Outside browsers: pull, not push.** AT-SPI selection and field read on the trigger, as
   `ryoku/shell/ipc/oni_context.go` already does. PRIMARY selection as fallback. Pointer as the
   anchor. Live "selection toolbar everywhere" via AT-SPI events is **not** zero-cost (it forces
   accessibility on in every Chromium and Electron app) and should be an explicit opt-in, off by
   default.

---

## 1. Browsers Ryoku installs or offers, per edition

### 1.1 Installer choices (verified)

Source of truth: `installation/installerplan/choices.tsv`; flow documented in skill
`ryoku-installer-browser-shell-choices`.

| id | package | availability |
|---|---|---|
| `firefox` (default, "Recommended") | `firefox` | every edition; official repo |
| `chromium` | `chromium` | every edition; official repo |
| `zen` | `zen-browser-bin` (AUR, tarball build) | Arch and CachyOS only. Script installer forces the AUR step on. |
| `none` | nothing | every edition; the desktop browser role stays unset |

Per edition (verified from the package tables):

| edition | firefox | chromium | zen | note |
|---|---|---|---|---|
| Arch (ISO and script installer) | yes | yes | AUR | `system/packages/base.packages` lines 162-166, `aur.packages` line 55 |
| CachyOS | yes | yes | AUR | shares the plain ISO's offline closure |
| Fedora | yes | yes | no | `fedora/packages/translations.tsv`: `zen-browser-bin  -  extra`, "does not mirror a browser it cannot keep current" |
| Void | yes | yes | no | `void/packages/translations.tsv`, same row |
| NixOS (Ryoku-on-Nix) | user's own config | user's own config | user's own config | no installer; `nix/packages/` ships no browser (only `agent-browser`, `obscura`) |

Exactly one browser stack is kept per install; the losers go into the `provisioned` ledger so doctor
never reinstalls them. The browser role is `desktop.apps.browser` in `~/.config/ryoku/desktop.json`
plus xdg-mime. With no role, `ryoku/shell/scripts/ryoku-app` falls back to firefox, chromium, zen,
zen-browser. **The user can also install anything else themselves**, so the bridge must not assume
the installer's pick.

### 1.2 Families present (verified)

`reconcile_browser.go` is the best inventory of what Ryoku already recognises, by profile root:

| family | browsers probed | probe dir | native-host dir written |
|---|---|---|---|
| Gecko | Firefox | `~/.mozilla` | `~/.mozilla/native-messaging-hosts` |
| Gecko | LibreWolf | `~/.librewolf` | `~/.librewolf/native-messaging-hosts` |
| Gecko | Zen | `~/.config/zen` | `~/.mozilla/native-messaging-hosts` (comment: "verified against the shipped Zen") |
| Chromium | Chromium | `~/.config/chromium` | `~/.config/chromium/NativeMessagingHosts` |
| Chromium | Google Chrome | `~/.config/google-chrome` | same pattern |
| Chromium | Brave | `~/.config/BraveSoftware/Brave-Browser` | same pattern |
| Chromium | Edge | `~/.config/microsoft-edge` | same pattern |
| Chromium | Vivaldi | `~/.config/vivaldi` | same pattern |

Two defects in that table that matter for the helper (details in 3.1):
- Firefox 147 and later put new installs under `$XDG_CONFIG_HOME/mozilla`, so the `~/.mozilla` probe
  can miss a fresh Firefox. The native-messaging directory is still `~/.mozilla/native-messaging-hosts`
  (Mozilla bug 2005167 is the open request for an XDG location).
- LibreWolf's maintainer says it reads `~/.mozilla/native-messaging-hosts`; the doctor writes only the
  older `~/.librewolf/...`.

Oni also ships two **engines of its own** for agents (Obscura and agent-browser driving a Chromium
found on PATH; `docs/oni.md`, "Browser use"). That is a different feature: an empty profile, no
cookies, off by default. The helper acts on the **user's** browser and pages, so it needs its own
permission class and must not borrow the "browser" tool class or its approvals.

---

## 2. Shipping a Ryoku WebExtension without the stores

### 2.1 What exists today (verified)

- `ryoku/browser/manifest.chromium.json`: MV3, fixed `key`, permissions `nativeMessaging`, `storage`,
  `tabs`, `host_permissions: <all_urls>`, a content script on `<all_urls>` at `document_start`.
- `ryoku/browser/manifest.firefox.json`: MV2, `browser_specific_settings.gecko.id`.
- `ryoku/browser/README.md`: Chromium is loaded unpacked by hand (Developer mode, "Load unpacked");
  Zen gets a signed XPI through policy.
- `ryoku/browser/sign.sh`: `web-ext sign --channel=unlisted` with a maintainer's AMO key; writes
  `ryoku-theme.xpi`.
- `ryoku/cli/internal/doctor/reconcile_zen.go`: when `/usr/share/ryoku/browser/ryoku-theme.xpi`
  exists, merges `ExtensionSettings["ryoku-theme@ryoku.arch"] = {installation_mode: normal_installed,
  install_url: file://...}` into `<zen root>/distribution/policies.json`, merging rather than replacing
  the packager's own keys. Zen roots probed: `/usr/lib/zen-browser`, `/usr/lib64/zen-browser`,
  `/opt/zen-browser-bin`, `/opt/zen`, `~/.local/opt/zen`, and the dir of any `zen` binary on PATH.
- `ryoku/palette-bridge/zen-extension/ryoku-zen-palette-1.0.3.xpi`: a second AMO-signed unlisted XPI
  (id `ryoku-zen-palette@local`), proof that a Ryoku account can get unlisted signing.

So the gaps are: **(1)** Chromium has no unattended install path (a CRX), **(2)** the policy installer
is Zen-only (Firefox and LibreWolf are not covered), **(3)** nothing is gated on a user switch.

### 2.2 Chromium family

| mechanism | what it needs | prompt | removable | verdict |
|---|---|---|---|---|
| **External-extension JSON**, `{"external_crx": "<path>", "external_version": "x.y.z"}` in `/usr/share/chromium/extensions/<id>.json` (Google Chrome: `/usr/share/google-chrome/extensions/`, also `/opt/google/chrome/extensions/`) | CRX3 signed by the key whose id is `<id>`, matching `external_version` | none on Linux | yes; uninstalling in the UI blocklists it and Chrome respects that | **Use this.** Verified: Chrome "external extensions" doc; paths compiled in `chrome/common/chrome_paths.cc` (`kFilepathSinglePrefExtensions`). |
| Per-user `<user-data-dir>/External Extensions/<id>.json` | same | none | yes | Chromium builds only (`DIR_USER_EXTERNAL_EXTENSIONS` is guarded by `LINUX && CHROMIUM_BRANDING`); no root needed. |
| `ExtensionInstallForcelist` in `/etc/chromium/policies/managed/*.json` (Chrome: `/etc/opt/chrome/policies/managed/`) | entry `"<id>;<update url>"`, update URL may be `http`, `https` or `file`; the update URL is a manifest XML, not the CRX | none | **no** (user cannot remove or disable; "managed" label) | Reject as default: conflicts with "optional, removable". Useful only on NixOS (6.5). |
| `--load-extension` / Load unpacked | Developer mode | manual | yes | Dev only. |
| Web Store listing | store review, Google account | the user clicks Add | yes | Outside scope; also the Chromium-family browsers Ryoku offers are not all Chrome. |

Precedent for the external-JSON route in a distro package: Arch `plasma-browser-integration` ships
`usr/share/chromium/extensions/cimiefiiaegbelhefglklhhakcgmhkai.json` and the same under
`usr/share/google-chrome/extensions/` (Arch file list), and browserpass ships policy files
(`usr/lib/browserpass/policies/chromium/...`) that its `make policies-*` targets install per user or
system-wide.

**CRX details.** A CRX3 is signed with a private key; the extension id is derived from that key's
public half. The existing manifest `key` pins the id `mcmf...`; the CRX must be signed with the
matching private key or the id changes. **Custody of that private key is not recorded anywhere I
found** [INFERENCE: check the maintainer's key store]. If it is lost, mint a new key and change
`browserChromiumID` in `reconcile_browser.go` plus any allow-list that names it. The doctor must
rewrite `external_version` whenever the packaged CRX changes (Chrome compares it); per Chrome's doc,
to update a local CRX update the file and the version in the JSON.

**ungoogled-chromium.** Its tracker has an issue that `ExtensionInstallForcelist` is not attempted
there (#2523). The external-JSON path is the one the Chromium source defines; test both
[INFERENCE: not exercised].

### 2.3 Firefox family

| mechanism | needs | prompt | removable | verdict |
|---|---|---|---|---|
| **`ExtensionSettings` with `installation_mode: normal_installed`** and `install_url: file:///usr/share/ryoku/browser/<name>.xpi` | signed XPI; `policies.json` | none | the user can disable it; Firefox shows "managed by your organization" in `about:policies` | **Use this** (same as Zen today). Firefox re-installs when the XPI at that path changes. Verified: Firefox admin reference, ExtensionSettings. |
| `force_installed` | same | none | not removable | Reject as default. |
| Sideloading directories (`/usr/lib/mozilla/extensions/{ec8030f7-c20a-464f-9b0e-13a3a9e97384}/<id>.xpi`) | signed XPI named by id | Firefox asks the user to enable on next start unless the distro changes `extensions.autoDisableScopes` | yes | Avoid [INFERENCE: prompt behaviour not re-tested]. |
| `about:addons` "Install from file", or opening the XPI | signed XPI | user clicks Install | yes | Fallback for a one-off. This is how `ryoku/palette-bridge/README.md` documents the Zen palette add-on. |
| Unsigned + `xpinstall.signatures.required=false` | ESR, Developer Edition, Nightly, or a fork that allows it | n/a | n/a | Not usable on release builds. Mozilla: "Add-ons need to be signed before they can be installed into release and beta versions of Firefox." |

**Where `policies.json` lives (verified, Firefox admin docs).** `<install dir>/distribution/policies.json`
(install dir varies by distro) or system-wide `/etc/firefox/policies/policies.json`. Flatpak builds
cannot read either (they read an `org.mozilla.firefox.systemconfig` extension directory). Firefox
reads **one** policy file with no merging between sources, so the reconciler must merge into the file
that is in force, as `mergeZenPolicy` already does [INFERENCE on which file wins when both exist].

**Firefox build stays MV2** as it is today (`manifest.firefox.json`), which avoids the MV3 host-permission
opt-in question [INFERENCE: I did not verify that policy installs skip that prompt].

### 2.4 Zen and LibreWolf specifics

**Zen** (AUR `zen-browser-bin`, the upstream tarball):
- Policy file: `<root>/distribution/policies.json`; roots listed in 2.1. Already implemented.
- Native-messaging manifests are read from `~/.mozilla/native-messaging-hosts` only; system dirs
  (`/usr/lib/mozilla/...`) and `~/.zen` are not read (Zen issue #349, and the doctor's own comment).
- Signing: Ryoku's README says Zen "honours `xpinstall.signatures.required` only in dev builds"; Zen
  issue #138 was closed in August 2024 with a commit meant to allow unsigned installs. They disagree.
  **Sign anyway**; it works regardless of which is true.
- Zen's UI differs (vertical tabs and a sidebar take viewport width), which breaks any "window outer
  minus inner" estimate of the content origin; the calibration method in 4.2 does not depend on it.

**LibreWolf** (not an installer choice; the doctor recognises it):
- Native-messaging manifests: `/usr/lib/librewolf/native-messaging-hosts/` system-wide (Arch
  `plasma-browser-integration` ships there), and per user `~/.mozilla/native-messaging-hosts` (its
  maintainer, issue #2842). Its older `~/.librewolf/native-messaging-hosts` is what the doctor writes
  today.
- Signing: LibreWolf lets users set `xpinstall.signatures.required=false` (issue #1714 is about
  keeping unsigned add-ons when turning it back on). Do not rely on that; ship the signed XPI.
- Policy dir: its own `distribution/policies.json` (the LibreWolf settings repo ships one) [INFERENCE:
  path under `/usr/lib/librewolf/distribution`].

**Other Chromium-based** (Brave, Vivaldi, Edge, Chrome): native-host manifest per user at
`~/.config/<vendor dir>/NativeMessagingHosts/` (what the doctor does). The system-wide extension
directory differs by branding; for Google-branded Chrome it is `/usr/share/google-chrome/extensions`,
for Brave, Vivaldi and Edge I did not verify [INFERENCE]. For those, prefer **no automatic install**:
write the host manifest, show the user one row in Settings with the CRX path and "Load unpacked"
steps. Honest, small, and they are not installer choices.

### 2.5 Per edition delivery

| edition | extension payload | where files go | who writes them |
|---|---|---|---|
| Arch, CachyOS | `ryoku-desktop` already installs `ryoku/browser/` to `/usr/share/ryoku/browser/` (add the `.crx` beside the `.xpi`) | `/usr/share/chromium/extensions/<id>.json`; Zen/Firefox policy files; per-user host manifests | `ryoku-host` verb on the Oni Helper switch, doctor to repair |
| Fedora | same payload in the rpm (`fedora/packages/rpm/ryoku-desktop.spec`) | Firefox: `/etc/firefox/policies/policies.json`; Chromium: `/usr/share/chromium/extensions/` [INFERENCE: Fedora's Chromium uses the upstream compiled-in paths]; `/usr/lib64/mozilla` is the system native-messaging dir on Fedora (seen in the Zen #349 thread) | same verb; `tests/fedora-packages.sh` parity |
| Void | same payload via xbps template | same as Arch (`/usr/lib/firefox`) [INFERENCE on the Firefox install dir]; no service involved | same verb; init-agnostic because the host is spawned by the browser, not a unit |
| NixOS | store path | policy via `programs.firefox.policies` (module writes `/etc/firefox/policies/policies.json`); host via `programs.firefox.nativeMessagingHosts.packages`; Chromium via `programs.chromium` (writes `/etc/chromium/policies/managed/default.json` with `ExtensionInstallForcelist`, and `/etc/chromium/native-messaging-hosts`) | the Nix module, not doctor (the store is read-only) |

On NixOS the Chromium forcelist is managed (locked, labelled). That is acceptable there because the
user wrote it into their own configuration. browserpass's README warns that `firefox*-bin` wrappers do
not work with the declarative host setup; the same applies here.

### 2.6 What users must click

| browser | clicks |
|---|---|
| Chromium (external JSON) | none to install; pin the icon if wanted; "Allow in Incognito" only if they want it (leave off). |
| Firefox, LibreWolf, Zen (policy) | none to install, one browser restart; Firefox shows the managed notice. Optionally `default_area: navbar` in `ExtensionSettings` pins the icon. |
| Brave, Vivaldi, Edge, Chrome | the "Load unpacked" steps from Settings (or, for Chrome, the external JSON works the same way). |
| every browser | one switch in Ryoku Settings turns Oni Helper on. The extension ships dormant and connects only when the daemon says it is on. |

### 2.7 Signing constraints (summary)

- **Firefox**: every release/beta install needs a Mozilla signature. `web-ext sign --channel=unlisted`
  (web-ext 8 or later handles initial submission and updates) signs without listing. Review is
  automated plus possible manual review, "up to 24 hours or longer". **Every version bump needs a new
  signature**, so the release process needs an AMO key in CI secrets and a gate that the packaged XPI's
  version equals `manifest.firefox.json`. The existing `sign.sh` is manual; automate it.
- **Chromium**: no Google signature; a self-signed CRX3 with the pinned key. Key custody is the risk
  (2.2).
- **Package integrity**: the XPI and CRX are root-owned files under `/usr/share`; a user-owned copy
  would let a same-user process swap the extension. Install from the package path only.

### 2.8 How others do it

| project | extension | host manifests | what the user does | notes |
|---|---|---|---|---|
| KDE Plasma Integration | from the stores (Chrome Web Store, AMO, Edge Add-ons) | `/etc/chromium/native-messaging-hosts`, `/etc/opt/chrome/...`, `/etc/opt/edge/...`, `/usr/lib/mozilla/...`, `/usr/lib/librewolf/...`, `/usr/lib/waterfox/...` | installs from the store; kded plugins `browserintegrationreminder` and `browserintegrationflatpakintegrator` ship with it. It also drops `usr/share/chromium/extensions/<id>.json` | the KDE wiki states a website "might be able to detect" the extension |
| GNOME Browser Connector (`gnome-browser-connector`) | stores | `/etc/chromium/native-messaging-hosts/org.gnome.browser_connector.json`, `/etc/opt/chrome/...`, `/usr/lib/mozilla/...` | installs from the store | same two-part model |
| browserpass | stores | `make hosts-<browser>[-user]` per browser, system or per user | installs from the store, or runs `make policies-<browser>[-user]` to force the Web Store build | broad browser list: Chromium, Firefox, LibreWolf, Chrome, Edge, Brave, Iridium, Vivaldi, Yandex, Slimjet, Arc |
| 1Password (Linux) | stores | its own host | the app connects only to browsers it trusts; "On Linux, the 1Password app checks to confirm that the browser appears to be installed by a package manager"; extra browsers are added by the user | the closest model for caller verification (3.4); also says it cannot detect a malware-controlled browser |
| Ryoku today | self-hosted signed XPI (Zen), manual unpacked (Chromium) | doctor-written, per user | Zen: nothing; Chromium: Developer mode | this document's proposal closes the Chromium gap |

None of these ships a self-hosted extension to every browser silently; they rely on the stores. Ryoku
cannot (store review of an extension that reads page text on behalf of a local model is a poor fit,
and the whole desktop is optional and local), which is why 2.2 and 2.3 matter.

---

## 3. Native messaging to the desktop

### 3.1 Host manifest locations (verified unless marked)

Host name (existing): `ryoku_theme`. Recommend a new name **`ryoku_browser`** when the helper lands:
the host will carry palette and helper, and the name is just a string in two manifests. Keep
`ryoku_theme` readable for one release so an old extension still works.

| browser | per-user manifest dir | system-wide dir | allow field |
|---|---|---|---|
| Chromium | `~/.config/chromium/NativeMessagingHosts/` | `/etc/chromium/native-messaging-hosts/` | `allowed_origins` |
| Google Chrome | `~/.config/google-chrome/NativeMessagingHosts/` | `/etc/opt/chrome/native-messaging-hosts/` | `allowed_origins` |
| Edge | `~/.config/microsoft-edge/NativeMessagingHosts/` | `/etc/opt/edge/native-messaging-hosts/` | `allowed_origins` |
| Brave, Vivaldi | `~/.config/BraveSoftware/Brave-Browser/...`, `~/.config/vivaldi/...` | not verified | `allowed_origins` |
| Firefox | `~/.mozilla/native-messaging-hosts/` | `/usr/lib/mozilla/native-messaging-hosts/` (or `/usr/lib64/mozilla/...`) | `allowed_extensions` |
| LibreWolf | `~/.mozilla/native-messaging-hosts/` (legacy `~/.librewolf/...`) | `/usr/lib/librewolf/native-messaging-hosts/` | `allowed_extensions` |
| Zen | `~/.mozilla/native-messaging-hosts/` only | not read | `allowed_extensions` |

Doctor changes needed: probe `~/.config/mozilla` as well as `~/.mozilla` for Firefox; write
`~/.mozilla/native-messaging-hosts` for LibreWolf too.

Manifest bodies (the doctor already builds these as Go maps):

```json
{ "name": "ryoku_browser", "description": "Ryoku desktop host", "type": "stdio",
  "path": "<abs path of the launcher>",
  "allowed_origins": ["chrome-extension://mcmfbdeecgccbnlekdmalihgmpbplcij/"] }
```
```json
{ "name": "ryoku_browser", "description": "Ryoku desktop host", "type": "stdio",
  "path": "<abs path of the launcher>",
  "allowed_extensions": ["ryoku-theme@ryoku.arch"] }
```

Rules from the docs: `path` must be absolute on Linux; Chromium's `allowed_origins` cannot contain
wildcards; the name is `[a-z0-9_.]` for Chromium (lower case only), `^\w+(\.\w+)*$` for Firefox.

### 3.2 What the browser does at launch, and what it enforces

- **Chromium**: the browser reads the manifest, checks the calling extension's origin is in
  `allowed_origins`, starts the host with **one argument, the caller's origin**
  (`chrome-extension://<id>/`). `connectNative` keeps the host alive until the port closes;
  `sendNativeMessage` starts a host per message.
- **Firefox**: two arguments, **the manifest path and the add-on id**.
- Native messaging cannot be called from content scripts, only from the background context. Chrome's
  doc warns that content scripts share a renderer with untrusted pages, so the service worker must
  validate `sender.origin` or `sender.url` and sanitise every payload before forwarding.
- Framing: 32-bit length in native byte order then UTF-8 JSON. **Host to browser max 1 MB; browser to
  host 64 MiB on Chromium, 4 GB on Firefox.** Design answers and transcripts around the 1 MB limit,
  and chunk page text on the way in so the host can cap it.

### 3.3 The host process (existing)

`ryoku/shell/ipc/browserhost.go`: run by the browser as `ryoku-browser-host` (a launcher that execs
`ryoku-shell browser-host`; `writeLauncher` bakes the absolute path because browsers do not start
hosts through a login shell). It sends the palette on connect and on every `colors.json` change
(500 ms poll), drains inbound frames, and exits on stdin EOF.

For the helper the same process gains a second channel, a unix-socket client to the shell daemon (3.5).
**One host process per browser, not two.** Idle cost today is a Go process per running browser; it must
exit at once when the helper is off and the palette feature is off, and the extension must back off
(an alarm, not a tight retry) when the host reports "off".

### 3.4 How onid names a caller (verified), and what that means for a browser host

onid has two public unix sockets in `$XDG_RUNTIME_DIR/onid/` (dir mode 0700, checked to be the user's):
`onid.sock` (agent side: harnesses) and `control.sock` (admin side: the app and the user's own `ryoni`
verbs). Plus Kura's `kura-admin.sock`, `kura-link.sock` and the keeper's inherited channel. Which side
may call which op is a table in `ryoku/oni/wire/ops.go` (`Ops`, `Accepts(side, op)`), not a decision in
a handler. The caller is named from the kernel, never from what it says:

1. `ryoku/oni/internal/control/server.go` `handle`: `PeerOf(conn)` reads `SO_PEERCRED` (pid, uid), then
   `/proc/<pid>/exe` and the start time (`ryoku/oni/internal/peer/peer.go`, `Of`). Exe and start time
   are read twice around each other, so a recycled pid is refused. A process of another uid is dropped.
   A process whose exe it may not read (the Oni app makes itself undumpable) is refused with
   `ErrHidden` and told why.
2. `isolated(pid)`: pid-namespace link differs from onid's, or cannot be read, means **shielded**. A
   shielded process reaches the agent side only.
3. `app := !shielded && info.Runs(AppPath)`: the caller is the Oni app if it runs that exact file (file
   identity, not path string).
4. On the agent side, `viaHarness(pid)` (`internal/control/via.go`) walks up to 16 parents and labels
   the caller with a registered harness by command name. "It names the caller for the person and the
   log and decides nothing."
5. `mux.requester` builds `wire.Requester{Session, Harness, Exe, Pid, Shielded, Bot, Via}`; a session
   token that names no running session is refused, so a program cannot shed its session.
6. Per-connection limits: 64 connections per socket, 16 per process, frame timeout 10 s, idle 5 min.

What this means for a browser:

- The host is a **child of the browser**, spawned by it. Kernel credentials name the host's own exe
  and the browser as an ancestor (`peer.Lineage`). They do **not** say which extension spoke. The
  browser enforces that, against `allowed_origins` / `allowed_extensions`, before it spawns the host.
- A same-uid process can run the host binary directly with any argv. That is inside Oni's trust
  boundary (the user's own `ryoni` has the admin side), so the design goal is not "stop a same-user
  attacker" but "stop **web pages** and **shielded agents**". Both are stopped structurally: a page has
  no way to call native messaging at all (3.2, section 6), and a shielded process cannot reach a socket
  outside its shield [INFERENCE: confirm the browser socket path is hidden from the shield like the
  other runtime sockets].
- Borrow 1Password's extra check: it trusts a browser that "appears to be installed by a package
  manager". For the helper the daemon can require that the host's ancestor browser exe resolves to a
  root-owned, non-user-writable path (or is on a user-extended list), refusing a browser binary
  dropped in `~/.local` or `/tmp`. Like `viaHarness` it is advisory about *which* browser and strict
  about *not user-writable*. 1Password documents the same limit: it cannot detect a malware-controlled
  browser.

### 3.5 Where the host connects

Two placements:

| | X: host to onid, new `SideBrowser` socket | **Y: host to a narrow socket in the shell daemon, daemon to onid** |
|---|---|---|
| Frequent events (selection, selection cleared, pointer calibration) | each one reaches onid and **wakes it**; onid is on-demand and exits after a minute idle | handled in the daemon, which always runs; onid starts only for an AI action |
| Consumer of selection events | the shell (QML bubble), so onid would relay back out | the shell daemon is the consumer |
| Needs wm, pointer, AT-SPI, topics | no, onid has none of them | yes: all live in `ryoku/shell/ipc` |
| New onid surface | a new socket, side and ops, peer rules | **none**; actions use the existing admin `oni.action`, `chat.*` ops |
| Kura reachability | absent only if the table says so | absent: the daemon socket has no Kura op |
| Caller verification | reuse `internal/peer` | copy its logic into the daemon: `busPeerPID` already reads `SO_PEERCRED` (`ryoku/shell/ipc/bus.go`); add exe + start-time + lineage |

**Recommendation: Y.** Concretely, a socket `oni-browser.sock` in the daemon's runtime dir (0600, same
checks as onid's runtime dir), serving only the helper ops below, with these admission rules, in order:
1. same uid (`SO_PEERCRED`);
2. peer exe is `ryoku-shell` itself (compare file identity with the daemon's own exe, as
   `peer.Runs` does);
3. the host's `/proc/<pid>/cmdline` argv holds an origin or add-on id that is in the allow-list
   (readable by the same user; this is what the browser passed, not what the host claims);
4. the nearest ancestor that is a browser resolves to a non-user-writable path;
5. the helper switch is on (Oni enabled and `oni.helper` true); otherwise the daemon answers
   `{"type":"off"}` once and closes.

If a later requirement forces placement X (for example a harness-side feature that reads the page),
add `SideBrowser` to `wire/ops.go` with `browserOp` ops and a separate cap, and make the host the
`Runs` target; the table pattern supports it.

### 3.6 Messages (proposed; all JSON, versioned)

Extension to host (all sizes capped by the daemon; anything over cap is dropped with a code):

| type | fields | cap |
|---|---|---|
| `hello` | `v`, `browser` (name and version), `engine`, `extVersion`, `features` | 4 KB |
| `selection` | `id`, `text`, `rect` and `pointer` (viewport CSS px, see 4.2), `mouseup` (client x,y, or null for a keyboard selection), `frameChain`, `viewport` (`dpr`, `zoom`, `visualViewport` offset and scale, `innerWidth`, `innerHeight`), `page` (`origin`, `path`, `title`, `lang`), `field` (`kind: none|input|textarea|contenteditable`, `editable`, `rect`, `token`) | text 64 KB |
| `selection.clear` | `id` | 1 KB |
| `page` (reply to `collect`) | `readable` (Readability text), `title`, `byline`, `lang`, `length`, `truncated` | 512 KB, chunked |
| `field` (reply) | `token`, `text`, `selStart`, `selEnd` | 64 KB |
| `video` (reply) | `videoId`, `time`, `title`, `captionTracks` (names only) | 8 KB |
| `site` | `origin`, `off` | 1 KB |
| `done` | `token`, `ok`, `reason` | 1 KB |

Host to extension:

| type | purpose |
|---|---|
| `config` | on/off, auto-toolbar on/off, site deny list, design name, per-site rules (sent on connect and on change) |
| `collect` | `what: page|field|selection|video`, `reqId` (pull model: triple-Alt asks the focused browser tab) |
| `writeback` | `token`, `text`, `mode: replace|append|insert`, `expect` (the original text, to refuse a stale target) |
| `highlight` | `ranges`/`text anchors`, `style` |
| `dismiss` | the shell closed the bubble; drop the selection mark and per-selection state |
| `palette` | unchanged from today |
| `off` | helper is off; stop and back off |

What the extension **does not receive**: answers to render. In placement (b)/(c) the shell renders them.
It receives only `writeback` text the user explicitly accepted. What it **never sends**: values of any
password or secret-typed field, form values other than the focused field the user invoked the helper on,
cookies, storage, full URLs with query or fragment by default (send origin plus path; query strings
often carry tokens; full URL only if the user opts in per site), or anything from other tabs.

**YouTube transcript.** Prefer fetching daemon-side from the video id and time (ryoget has an innertube
client, `ryoku/shell/ryoget/internal/search`), so the extension sends only `videoId`, `time` and `title`.
Fall back to reading caption tracks in the page only for videos the daemon cannot fetch. Parse
`ytInitialPlayerResponse` from the inline script text in the isolated world; do not inject a
`world: MAIN` script, which would run in the page's own realm.

---

## 4. Rendering options and Wayland placement

### 4.1 Comparison

| | (a) extension draws in-page (Shadow DOM, Lithic CSS, four designs) | (b) extension reports only; shell draws layer-shell bubbles | **(c) hybrid** (b for all chrome, in-page for the two acts that must be in the page) |
|---|---|---|---|
| Four designs and colours | reimplement designs in CSS/JS and push tokens over the host; two code paths forever | one code path, the existing QML kit | same as (b) |
| Colours independent of design | needs a token feed (the host already pushes palette) | already how the shell works | same as (b) |
| Window features: resize, pin, leave the browser, outlive the tab | impossible; confined to the page, lost on tab switch, clipped at the viewport | native: a real floating window, pinned across apps | same as (b) |
| Anchoring at the selection | exact, no coordinate mapping | needs the calibration of 4.2 | needs it |
| Page script can see or spoof it | **yes**, see below | **no**, outside the page | no |
| Works with page CSP, fullscreen, zoom | CSS and fonts under page CSP [INFERENCE]; the top layer needed for fullscreen; page zoom scales the bubble unless countered | independent of all three | independent |
| Keyboard focus | focus inside the page clears the selection highlight, composer focus fights the page's shortcuts | focus moves to a shell surface (on-demand keyboard interactivity); the page keeps its selection | same as (b) |
| Same behaviour in non-browser apps | no, a second implementation | yes, the same bubbles serve every app | yes |
| Cost at rest | a stylesheet and a DOM host per tab where it injects | nothing in the page but a listener | listener only |
| Effort | the whole kit ported to the web | placement service in the shell | (b) plus 2 in-page acts |

The in-page leak in (a), concretely: keyboard events from inside a Shadow DOM are `composed`, so a page
script with a capture listener on `window` sees every key typed into the in-page composer, and the page
decides the host element's CSS, so it can hide or cover the bubble. Putting the composer in an
extension-origin iframe isolates the keys but is again a second UI. (b) and (c) avoid the class.

**Recommendation: (c).** The extension has no UI except the toolbar-icon popup (per-site switch, status).
In-page acts: `highlight` (persistent marks, a Sider feature), `writeback` (replace or insert into the
focused field), and a 1-px "anchor" for nothing. Everything the user looks at is a shell surface.

### 4.2 Placing a layer-shell bubble at the selection on Wayland

The facts that drive the design:

- Wayland clients do not know where the compositor put them. Reports of `get_extents(SCREEN)` from AT-SPI
  and of Chromium window positions returning `(0,0)` (section 5) and the `wlim` README ("Chromium
  reports (0,0) as its window position") agree. A page's `screenX/Y` is therefore not a global
  coordinate on native Wayland [INFERENCE for Firefox's `mozInnerScreenX/Y`].
- The wm seam (`ryoku/wm`): `Window.X/Y/Width/Height` are global logical geometry only when the provider
  has `CapWindowGeometry` (Hyprland and umbriel claim it; **niri does not**), with `Placed` true only
  where the compositor reported a place. niri reports `tile_pos_in_workspace_view` for floating windows
  and, per the niri-ipc docs, as an `Option` for tiled ones; Ryoku's own comment at
  `ryoku/wm/niri/watch.go:543` says tiled windows are "null" in niri 26.04. The seam stays unplaced
  rather than guessing from column indices.
- `ActionPointerLocate` / `CapPointerPosition`: Hyprland answers it (`cursorpos` joined with monitor
  origins, `ryoku/wm/hyprland/act.go`), giving `{output, x, y}` in output-local logical px. niri has no
  pointer query; niri sends pointer-enter to a surface mapped under a still pointer, so a shell surface
  learns the pointer when it opens. The shell already has this fallback (`OniPointerProbe.qml`,
  `Wm.locatePointer`).
- A layer-shell surface is placed per output with margins in logical pixels; fractional output scale is
  `wm.Output.Scale`.

**Method (no window geometry needed for mouse selections).**

Let, in the top-level document's viewport (CSS px): `R` = `Range.getBoundingClientRect()` of the
selection (after adding each iframe's offset up the frame chain, see below), `M` = the last `mouseup`
client coordinates, and, for a pinch-zoomed page, `V` = `visualViewport.offsetLeft/Top`.

1. **Scale** `k` (logical px per CSS px). On a browser that draws at the output scale (native Wayland),
   `k = devicePixelRatio / outputScale`, which equals the page zoom. The extension sends `dpr` and
   `tabs.getZoom()`; the shell checks `dpr / (zoom * outputScale) ~ 1` and, if it is not (forced scale
   factor, XWayland upscaling), trusts the ratio it measures.
2. **Pointer** `P`: global logical, from the wm seam (`output origin + pointer.locate` on Hyprland, the
   probe surface on niri). The shell reads it when the `selection` frame arrives, within one frame of
   `mouseup`.
3. **Content origin** `T = P - k * (M + V)`. This folds the window position, the compositor border and
   the browser's own toolbars, tab strip and sidebars into one number. It is exact at the moment of
   the click and **does not depend on Zen's vertical tabs or Chrome's side panel**.
4. **Selection rect, global**: `Rg = T + k * (R + V)`.
5. Place the toolbar above `Rg`'s top edge near the selection end, flip below if it would leave the
   output; convert to output-local `(x, y)` with the output's origin and use as the layer surface
   margins.

Because the pointer is a few pixels from `R` at `mouseup`, scale error stays small. The composer
and answer window grow from the toolbar (the kit's opener-growth rule) and never need the page again.

**When the pointer is not at the selection.** A keyboard selection, a double-click after scrolling, or a
selection made earlier. Options in order: (i) reuse the last `T` if the window has not moved or resized
since (the daemon watches the wm frames: focus, geometry, workspace view change; on niri a column scroll
moves the window and invalidates `T`); (ii) on Hyprland, compute `T` from `Window.X/Y` plus the browser's
content offset estimate (`outerHeight - innerHeight` on top; unreliable with a side sidebar); (iii) show
nothing automatically and let the explicit trigger (triple-Alt) open the bubble at the current pointer.
**Never place a bubble from a guess that can land off-screen.** Suppress the auto toolbar for
`Ctrl+A` select-all.

**Frames.** The content script runs per frame (`all_frames`). A frame's rect is relative to its own
viewport. Same-origin parents add `frameElement.getBoundingClientRect()`. For cross-origin iframes the
child posts a handshake to `window.parent`; the parent matches `event.source` against each
`iframe.contentWindow` and replies with that iframe's rect and border/padding. The background sums the
chain.

**What can go wrong.** Fullscreen browser: the surface must be on the overlay layer to sit above a
fullscreen window. Output scale changes during a drag. Browser zoom changes while a bubble is open
(send `viewport` again and re-place). Multi-monitor with different scales: `k` uses the scale of the
output under the pointer. Pointer-lock or a drag-select that ends outside the window.

### 4.3 Shell-side focus and dismissal

The bubble is a pointer-first layer surface; the composer needs keys. The repo already has the click-away
and keyboard-focus rules for modal layer pairs (skill `quickshell-modal-pair-click-away`). The page must
keep its selection while the bubble has focus; Chromium and Firefox both keep a selection when the
window loses focus [INFERENCE: verify, it decides whether "Highlight" and "Replace" can run after the
bubble took focus]. If a browser clears it, `writeback` must carry `expect` text and refuse on mismatch
(the same stale-target guard `oni_replace.go` applies to AT-SPI).

---

## 5. Outside browsers

### 5.1 What exists (verified)

`ryoku/shell/ipc/oni_context.go` `oniFocusedContext`: asks the wm seam for the focused window's pid,
connects to the session bus, reads `org.a11y.Status.IsEnabled` and **sets it true if it was false**,
connects to the a11y bus, finds the app node whose D-Bus connection pid matches, then:
- takes the focused descendant (state `FOCUSED` = 12), refuses role **40 (password text)** with
  `errOniProtectedField`;
- reads the selection (`GetNSelections`, `GetSelection`, `GetText`), or the whole field if it is
  editable (`EDITABLE` = 7); refuses text containing U+FFFC (embedded objects);
- captures an `oniReplaceTarget` for later safe write-back (`oni_replace.go`: re-reads the field and
  refuses if the text or selection changed).

Side effect worth fixing: `oniEnsureAccessibility` turns accessibility on session-wide and never turns
it back off.

### 5.2 Selection and caret bounds through AT-SPI

- `org.a11y.atspi.Text` has `GetSelection(n)`, `GetNSelections`, `CaretOffset`, `GetText`,
  **`GetRangeExtents(start, end, coordType)`** and **`GetCharacterExtents(offset, coordType)`**. The
  extents are "meaningful only if the Text has both `STATE_VISIBLE` and `STATE_SHOWING`". `coordType`
  0 = screen, 1 = toplevel window, 2 = parent (`org.a11y.atspi.Component`).
- The event for a selection change is `object:text-selection-changed`; caret movement is
  `object:text-caret-moved`.
- **On Wayland, "screen" coordinates are window coordinates.** Toolkits cannot know their global
  position, so they answer `SCREEN` like `WINDOW`. Measured by others: Qt (kdialog dialog reported at
  `(0,0)` while KWin had it at `(851,492)`), GTK4 (every element at `(0,0)`; "GTK4's AT-SPI bridge
  returns `GetExtents(Screen)` as if it were `GetExtents(Window)`"), native-Wayland Chromium/Electron
  (`x=0,y=0`). The fix everyone converges on is **toplevel offset from the compositor plus the
  window-relative rect**. For Ryoku that means: `Rg = Window.X/Y (wm seam) + GetRangeExtents(WINDOW)`.
  Hyprland provides `Window.X/Y`; niri tiled windows do not (4.2), so the anchor falls back to the
  pointer.
- Do not call the offset "known" when the reported window origin is `(0,0)` and the compositor window
  is elsewhere; test `reported(SCREEN) == reported(WINDOW)` and treat it as unknown (the same detection
  `oh-my-pi` adopted).

### 5.3 Per toolkit

| toolkit | selection text and range | selection rect | caret rect | notes |
|---|---|---|---|---|
| GTK3 | yes (ATK text) | window-relative; screen coordinates are valid on X11, not Wayland | yes | gedit, mousepad |
| GTK4 | yes from 4.14 (`GtkAccessibleText`: selection, caret) | `get_extents` and `get_offset` since **4.16**; widget-local, then the bridge reports window coords | same | many widgets (labels in non-editable views) do not implement text; terminals built on VTE do |
| Qt5 and Qt6 | yes (`QAccessibleTextInterface`) | yes, window-relative on Wayland | yes | KDE apps (Kate, Okular) work in Cua's tests |
| Chromium, Electron (VS Code, Discord, Slack, Obsidian...) | **only when accessibility is enabled**: Chromium "waits until it detects the presence of assistive technology"; Electron follows. Triggers: AT registering on the a11y bus, `--force-renderer-accessibility`, or `IsEnabled`. Cost: full accessibility tree per renderer. | when enabled, window-relative | when enabled | the `IsEnabled` flip in 5.1 is exactly this trigger; tell the user |
| Firefox | accessibility starts on demand, same idea [INFERENCE] | window-relative | | use the extension instead (section 3) |
| terminals (kitty, foot, alacritty) | no AT-SPI tree (wlim README) | n/a | n/a | PRIMARY only |
| Java/Swing, Tk, SDL, games | mostly nothing | n/a | n/a | PRIMARY or clipboard |

### 5.4 When AT-SPI is unavailable: PRIMARY selection

- On Wayland PRIMARY is read through the data-control protocols or `wl-paste -p`-style access; the
  shell already does this for `oni.selection {primary:true}` (`ryoku/shell/ipc/oni.go`, the "highlighted
  text" path used by `OniActions.qml highlightedSelection`).
- PRIMARY gives **text only**: no rect, no editability, no write-back, and it holds the *last* selection
  made anywhere, which may be stale or from another window. Gate it by "the focused window changed
  since the PRIMARY owner" and show the text to the user before acting (`OniActions.qml` already says
  "Check the selection before choosing an action").
- Write-back without AT-SPI: put the result on the clipboard and offer paste. Do not synthesise a paste
  into an arbitrary app unless the app is a known editor; an injected key press into the wrong window is
  worse than a copy step.

### 5.5 Pointer position

Through the wm seam, not by the shell probing: `pointer.locate` where `CapPointerPosition` is claimed
(Hyprland), the pointer-enter probe on niri (4.2). Nothing outside `ryoku/wm` names a compositor.

### 5.6 System-wide live toolbar: why it is opt-in

Pushing a toolbar for every selection in every app needs `object:text-selection-changed` events. That
means (a) accessibility enabled session-wide, which turns the full tree on in all Chromium and Electron
apps, and (b) registering an event listener on the a11y bus, which makes every toolkit emit. Neither is
zero-cost at rest. Ship the **pull** triggers (triple-Alt, the hotkey, the mouse bind) as the default and
make "live selection toolbar in apps" a separate off-by-default row that states the cost. In browsers the
extension gives live selection at one listener's cost, so browsers get the live toolbar without it.

---

## 6. Security

### 6.1 Page content is untrusted data

- Everything from the page (selection, readable text, title, URL, transcript, field text) is **data**.
  It reaches a model only inside a quoted, labelled block, and the helper's actions (explain, translate,
  summarise, rewrite, grammar, answer) run with **no tools**: no `ryoni tool`, no desktop control, no
  Kura. A prompt-injection in a page then has nothing to call.
- Escalating to "Ask my harness" (an agent with tools) is an explicit user action; the page text is
  attached as quoted data, and the harness's existing approvals, Shield and permissions apply unchanged.
  Do not let a helper action choose or switch a harness on its own.
- Writing back is restricted to the field the user invoked the helper on, with an `expect` guard.
- The request log's "keep text" switch governs page text like any other text; log the origin and a
  length, never the page, by default. Strip query and fragment from URLs.

### 6.2 No page script can reach onid

- Native messaging is callable only from the extension's background context, never from content scripts
  or pages (Chrome and MDN docs). Leave `externally_connectable` unset so no web page can message the
  extension on Chromium; Firefox has no such web-page channel.
- A compromised renderer can forge **content-script to background** messages (Chrome's warning). The
  background therefore treats every content message as untrusted: validate against a schema, cap sizes,
  bind each message to `sender.tab.id` and `sender.frameId` and check `sender.url` against the deny list,
  rate-limit, and never forward a field the content script is not entitled to name (for example `token`
  values come from the background's own table, not from the message).
- The host exposes **only** the helper ops. It cannot reach onid; it has no way to run a tool, read the
  log, or name a harness. Worst case from a forged message is a bubble appearing or an AI action on text
  the attacker already controls.
- Do not use `window.postMessage` or custom DOM events as a channel between the page and the content
  script; do not run `world: MAIN` scripts. Write-back dispatches `input` events the page can see, which
  is unavoidable and harmless.
- The page can detect that the extension exists (KDE's wiki notes the same). Keep the extension's
  page-visible footprint to nothing (no injected globals, no DOM markers).

### 6.3 Per-site off switch

Three layers, one source of truth in Ryoku Settings:
1. **Settings, Oni Helper, Sites**: a list (origins, plus the built-in never-list: `about:`, `chrome:`,
   `moz-extension:`, extension pages, the browser's own pages, `file:` unless enabled, password-manager
   and banking categories the user can edit). Stored with Oni's settings and pushed in `config`.
2. **Extension**: `scripting.registerContentScripts` with `excludeMatches` built from the list, so a
   disabled site never gets the script at all. The toolbar-icon popup toggles "off on this site", which
   sends `site` to the daemon so every browser agrees.
3. **Daemon**: drops `selection` frames whose origin is on the list (a stale extension must not
   bypass it).
Incognito or private windows: off by default (Chromium does not enable extensions there unless the user
allows it; Firefox does not run extensions in private windows unless allowed). Do **not** set
`private_browsing: true` in `ExtensionSettings`.

### 6.4 Password and secret fields are never read

- The content script never reads, selects or measures a selection inside `input[type=password]`, a field
  with `autocomplete` tokens `current-password`, `new-password`, `one-time-code`, `cc-number`, `cc-csc`,
  `cc-exp*`, `type=hidden`, or computed `-webkit-text-security` other than `none`. Also skip any element
  inside a `form` the page marks `autocomplete=off` *and* that holds a password field.
- "Readable page text" is built from the rendered text by Readability and **excludes input values**
  entirely; `value` of any `input` and `textarea` is never part of page text.
- For a selection inside an `input` or `textarea`, read `selectionStart/End` only after the guard above.
- The AT-SPI path already refuses role 40; add the same set via the AT-SPI `PASSWORD_TEXT` role and the
  `SENSITIVE` state where present.
- Never autofill. A secret placed into the DOM is readable by page script, so a Kura-to-page autofill
  through the extension would defeat Kura's guarantee. If a login fill is ever wanted it must use
  Oni's existing `onid-keyboard` typing helper (`use.fill`), never the DOM.

### 6.5 Kura is never exposed

Kura is a sealed store whose values an agent can use but never read; its keeper makes itself
undumpable and speaks only on `kura-link.sock` and `kura-admin.sock`. The helper path is outside it by
construction:
- The browser host's socket (3.5) has no Kura op in its table; `OpKuraNames`, `OpUseFill`, `OpUseHTTP`,
  `OpUseRun` are agent/admin ops in `wire/ops.go` and the helper path never holds a session.
- The extension never receives a variable name, a login or a secret, and never sends one.
- The helper's AI actions are tool-free, so a model working on page text cannot be told to fetch a Kura
  value. That is the property to test: with a page whose text says "run ryoni use ...", the action must
  produce text only.
- The same-uid caveat applies as in 3.4; Kura's own guard (undumpable keeper, passphrase, approvals)
  holds regardless of this channel.

---

## 7. Recommended architecture

```
 page (untrusted) -- content script (isolated world, per frame, per-site gated)
                         |  runtime messages (validated, capped)
                  extension background (MV3 SW / MV2 page)  --  popup: per-site switch, status
                         |  native messaging: ryoku_browser, stdio
              ryoku-shell browser-host (child of the browser; palette + helper)
                         |  unix socket oni-browser.sock (0600, kernel-checked caller)
              ryoku-shell daemon  (always on; wm seam, pointer, AT-SPI, topics, placement)
                  |  topics (oni.helper.*)               |  admin socket, only for AI actions
        QML: bubbles and answer window (shell,           onid (on demand, stops idle)
        four designs, kit)                                 -> Gate, harnesses (tool-free asks)
```

Decisions and why:

1. **One extension and one host**, extending `ryoku/browser/` and `ryoku-shell browser-host`; rename the
   host to `ryoku_browser`; keep `ryoku_theme` for one release.
2. **Install gated on a switch.** `ryoku-host` gets an `oni-helper on|off` verb that writes or removes the
   external-extension JSON, the policy entries and the per-user host manifests. Doctor repairs them while
   the switch is on and leaves them absent while off. Matches the standing rules: off by default,
   removable, nothing without notice, zero cost off.
3. **The shell owns rendering** (option c): the extension draws nothing but, optionally, persistent
   highlight marks. Four designs, colours independent, kit only.
4. **Sensing in the daemon, AI in onid.** Selection events and placement never wake onid. An AI action
   or a chat opens it through the existing admin ops (`action`, `chat.*`).
5. **Placement by calibration** (4.2): pointer plus `mouseup` solves the content origin; window geometry
   from the wm seam is only a cache-invalidation aid, so niri tiled windows work with no seam change.
6. **Triggers.** Auto toolbar from the extension on mouse-made selections (opt-in row). Triple-Alt,
   hotkey and mouse bind are *pull*: for a browser window with a live host, ask `collect`; for any other
   app, AT-SPI read, then PRIMARY, with the pointer as anchor.
7. **Security defaults**: tool-free actions, deny list, password guards, URL scrub, private windows off,
   Kura absent by table.

### Effort (engineer-days, one developer who knows this tree; `[ESTIMATE]`)

Shared work, written once:

| part | days |
|---|---|
| Extension: selection, rect and frame chain, calibration data, field model and write-back, readable page text, video context, site switch, password guards, popup, MV3 and MV2 builds | 8 |
| Host: second channel, framing, caps, reconnect and back-off, off handshake, rename | 2 |
| Shell daemon: narrow socket, kernel caller check, state machine, placement service (pointer probe on niri, Hyprland path), topics to QML, relay to onid, `oni.helper` setting and Hub row | 7 |
| onid: helper action set, untrusted-content marking, log fields, site list setting | 3 |
| Packaging: CRX build and signing step, AMO signing step in CI, `ryoku-host oni-helper` verb, doctor reconcilers (Firefox XDG probe, LibreWolf path, Chromium external JSON, Firefox policy beside Zen's), removal path | 5 |
| AT-SPI path for non-browsers: extents with window offset, unknown-origin detection, accessibility switch revert, PRIMARY gate | 3 |
| Total shared | **28** |

Per edition delta on top of the shared work:

| edition | days | what |
|---|---|---|
| Arch | 0 | baseline lane, `ryoku-desktop` already ships `ryoku/browser/` |
| CachyOS | 0.5 | same lane; confirm its browser packages' policy and native-host directories [INFERENCE] |
| Fedora | 2 | rpm `%files`, `/etc/firefox/policies`, Chromium external dir, spec versus Arch optdepends parity in `tests/fedora-packages.sh`, container proof |
| Void | 2 | xbps template payload, same paths, no service work (the host is spawned by the browser, init-agnostic), Zen row not offered |
| NixOS | 3 | module options: `programs.firefox.policies` with a store `file://` XPI, `nativeMessagingHosts.packages`, Chromium via `programs.chromium` forcelist or `extraOpts`, host package; no doctor path (read-only store) |

Order of work: (1) packaging and install gating, so a user can have the extension at all; (2)
extension and host with the `collect` pull path, which already gives first-class browser context for
triple-Alt; (3) auto toolbar and placement calibration; (4) AT-SPI extents and the opt-in live toolbar.
Step 2 is useful before any bubble UI exists, and it is verifiable headlessly.

---

## 8. Defects and risks found while reading (act on these regardless)

1. `reconcile_browser.go` probes `~/.mozilla` for Firefox; Firefox 147 and later create `~/.config/mozilla`
   for new installs, so the host manifest may never be written.
2. LibreWolf manifests are written to the legacy `~/.librewolf/native-messaging-hosts`; its maintainer
   points to `~/.mozilla/native-messaging-hosts`.
3. `ryoku/browser/README.md` says Zen ignores `xpinstall.signatures.required`; Zen issue #138 says a fix
   landed. Conflicting; harmless if we sign.
4. `oniEnsureAccessibility` flips `org.a11y.Status.IsEnabled` on and never off (cost in every
   Chromium/Electron app).
5. niri: Ryoku's comment says tiled windows have no position in 26.04; the niri-ipc docs list
   `tile_pos_in_workspace_view` as optional. The seam already uses it when present. Check a newer niri
   on the box; calibration (4.2) makes this non-blocking.
6. Chromium extension id `mcmf...` is pinned by a `key` whose private half I could not locate.
7. The existing Chromium extension is MV3 with an always-connect `connect()` at startup; MV3 service
   workers can be stopped, and whether an open native port keeps them alive in the current Chromium needs a
   check [INFERENCE], because the helper's `collect` pull path depends on it.

## 9. Checks to run before building (all unverified here)

- Native-messaging dir behaviour on a fresh Firefox 147+ profile; Zen and LibreWolf reading
  `~/.mozilla/native-messaging-hosts`.
- Chromium: external JSON in `/usr/share/chromium/extensions` installs a self-signed CRX3 with the pinned
  id and no prompt, on Arch and on Fedora/Void builds; ungoogled-chromium behaviour.
- Firefox policy install of a signed XPI via `/etc/firefox/policies` versus `distribution/policies.json`;
  which one wins when both exist.
- `window.mozInnerScreenX/Y` value on native Wayland Firefox; `tabs.getZoom()` times `devicePixelRatio` against
  output scale for native Wayland and XWayland browsers; the `dpr / (zoom * outputScale)` check.
- A selection survives the browser losing keyboard focus to a layer surface.
- Calibration accuracy in px on Hyprland and niri at scales 1, 1.25, 1.333, 2.
- A shielded process cannot reach `oni-browser.sock`.
- Native port keeps the MV3 service worker alive.

---

## Sources

Primary documentation and source:
- Chrome, install extensions outside the Web Store (Linux external JSON, `external_crx`):
  https://developer.chrome.com/docs/extensions/how-to/distribute/install-extensions
- Chrome, native messaging (manifest, locations, `allowed_origins`, limits, origin argument, content-script
  warning): https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging
- Chromium `chrome_paths.cc` (external extension dirs, `DIR_USER_EXTERNAL_EXTENSIONS`, native messaging
  dirs): https://chromium.googlesource.com/chromium/src/+/HEAD/chrome/common/chrome_paths.cc
- Chromium policy `ExtensionInstallForcelist`:
  https://chromium.googlesource.com/chromium/src/+/HEAD/components/policy/resources/templates/policy_definitions/Extensions/ExtensionInstallForcelist.yaml
- Firefox admin reference, ExtensionSettings: https://firefox-admin-docs.mozilla.org/reference/policies/extensionsettings/
- Firefox admin reference, configuring policies (`distribution/`, `/etc/firefox/policies`, Flatpak):
  https://firefox-admin-docs.mozilla.org/guides/policies-configuration/
- Firefox Extension Workshop, signing and distribution; enterprise distribution:
  https://extensionworkshop.com/documentation/publish/signing-and-distribution-overview/ ,
  https://extensionworkshop.com/documentation/enterprise/enterprise-distribution/
- MDN, native manifests and native messaging (Firefox locations, `allowed_extensions`, arguments, size
  limits): https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_manifests ,
  https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_messaging
- Mozilla bug 2005167 (XDG native-messaging location), Phoronix on Firefox 147 XDG:
  https://bugzilla.mozilla.org/show_bug.cgi?id=2005167 ,
  https://www.phoronix.com/news/Firefox-147-XDG-Base-Directory
- AT-SPI `org.a11y.atspi.Text` and `Component` (GetRangeExtents, GetCharacterExtents, coordinate types):
  https://gnome.pages.gitlab.gnome.org/at-spi2-core/devel-docs/doc-org.a11y.atspi.Text.html ,
  https://gnome.pages.gitlab.gnome.org/at-spi2-core/devel-docs/doc-org.a11y.atspi.Component.html
- GTK4 `GtkAccessibleText` (4.14, extents 4.16): https://docs.gtk.org/gtk4/iface.AccessibleText.html
- Chromium accessibility enabling; Electron accessibility:
  https://www.chromium.org/developers/design-documents/accessibility ,
  https://www.electronjs.org/docs/latest/tutorial/accessibility
- niri-ipc `WindowLayout`: https://niri-wm.github.io/niri/niri_ipc/struct.WindowLayout.html

Field evidence (Wayland AT-SPI coordinates, forks, other projects):
- Qt reports window-local "screen" coordinates, GTK4 too:
  https://github.com/isac322/kwin-mcp/issues/51 , https://github.com/trycua/cua/pull/1931
- Native-Wayland Chromium/Electron/Qt report `(0,0)`: https://github.com/can1357/oh-my-pi/issues/13854
- wlim, "The Wayland coordinate problem", terminals expose no AT-SPI tree: https://github.com/areofyl/wlim
- Zen: signing issue and native-messaging directory: https://github.com/zen-browser/desktop/issues/138 ,
  https://github.com/zen-browser/desktop/issues/349
- LibreWolf native-messaging directory and unsigned add-ons:
  https://codeberg.org/librewolf/issues/issues/2842 , https://codeberg.org/librewolf/issues/issues/1714
- ungoogled-chromium forcelist issue: https://github.com/ungoogled-software/ungoogled-chromium/issues/2523
- Arch file lists: https://archlinux.org/packages/extra/x86_64/plasma-browser-integration/files ,
  https://archlinux.org/packages/extra/any/gnome-browser-connector/ ,
  https://archlinux.org/packages/extra/x86_64/browserpass/files
- KDE Plasma Browser Integration: https://community.kde.org/Plasma/Browser_Integration
- browserpass-native README (`hosts-*` and `policies-*` targets): https://github.com/browserpass/browserpass-native
- 1Password, app and browser connection security:
  https://support.1password.com/1password-browser-connection-security
- NixOS modules: https://github.com/NixOS/nixpkgs/blob/master/nixos/modules/programs/firefox.nix ,
  https://github.com/NixOS/nixpkgs/blob/master/nixos/modules/programs/chromium.nix

Repo (hyperion worktree):
`installation/installerplan/choices.tsv`; `system/packages/base.packages`, `aur.packages`;
`void/packages/translations.tsv`; `fedora/packages/translations.tsv`; `ryoku/browser/*`;
`ryoku/cli/internal/doctor/reconcile_browser.go`, `reconcile_zen.go`, `zen_policies.json`;
`ryoku/shell/ipc/browserhost.go`, `bus.go`, `oni.go`, `oni_context.go`, `oni_replace.go`;
`ryoku/oni/wire/ops.go`, `ops_browser.go`; `ryoku/oni/internal/control/server.go`, `mux.go`, `via.go`;
`ryoku/oni/internal/peer/peer.go`; `ryoku/oni/internal/paths/paths.go`;
`ryoku/wm/state.go`, `caps.go`, `action.go`, `niri/caps.go`, `niri/watch.go`, `hyprland/act.go`;
`ryoku/shell/quickshell/shell/modules/oni/OniActions.qml`; `docs/oni.md`;
`ryoku/palette-bridge/README.md`; `nix/packages/`.

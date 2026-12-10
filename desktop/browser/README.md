# Ryoni Helper browser bridge

The extension brings selected page text to Oni Helper and applies approved text replacements back to the original tab. It connects to `ryoni-service native-host` through the native-messaging host `ryoni_helper`. The standalone service must be running and both Oni and Oni Helper must be enabled. Nothing is sent from a disabled site or protected field.

This bridge is independent of Ryoku's palette extension. Its Firefox ID is `ryoni-helper@ryoku.dev`; its Chromium developer ID is `mkeoecnacbcjcanceakfbcbpmeocpjbm`. It never registers `ryoku_theme` or removes Ryoku's extension.

## Build and install

```sh
sh build.sh
ryoni-service browser install
ryoni-service browser status
```

The installer places this directory under `share/ryoni/browser`. `browser install` registers the per-user native host and reports the method supported by each installed browser. A browser needing a system policy requests authentication through polkit. Unsigned builds honestly report developer-mode instructions instead of claiming an automatic install succeeded:

- Chromium: enable developer mode and load `share/ryoni/browser/dist/chromium` unpacked.
- Firefox: load `share/ryoni/browser/dist/firefox/manifest.json` using `about:debugging`, where supported by that browser. Release Firefox requires a signed XPI for a persistent installation.

`ryoni-service browser remove` removes matching native-host manifests, the unchanged launcher, and the extension changes recorded for Ryoni. Modified manifests, policies and extension files are retained. State is kept in `~/.local/share/ryoni/browser.json` and `/var/lib/ryoni/browser.json`, not Ryoku's browser receipts.

## Signed releases

`sign.sh` accepts explicitly supplied `WEB_EXT_API_KEY`/`WEB_EXT_API_SECRET` for an unlisted Firefox signature and `RYONI_CRX_KEY` for Chromium. No existing Ryoku signing key is searched for or reused. The checked-in Chromium public key pins an unsigned developer identity; its private half is not shipped or retained. Before a signed Chromium release, supply a dedicated release key and update both the public key in `manifest.chromium.json` and the corresponding `ChromiumID` in `desktop/runtime/internal/browserext/browsers.go`. The signing script refuses a mismatched key.

Signed outputs retain the payload filenames `ryoku-theme.xpi` and `ryoku-theme.crx` inside Ryoni's own directory. These filenames are not extension identities.

## Protocol

Native messaging uses a four-byte little-endian JSON length followed by the JSON bytes. The extension receives helper settings and sends selection/page events. Host-to-service calls are admitted using kernel peer credentials and the host executable; replacement acts are routed only to the originating host and tab. The helper still supports per-site disable, original-field replacement, undo, page collection and browser-aware anchors.

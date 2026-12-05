# Shugo

**Grant the action. Keep the key.**

Oni could slip through any door in Ryoku. That was useful, right up until it started carrying the keys.

So Ryoku called on Shugo, the keeper of the Vault. When Oni needs to pass a gate, it tells Shugo what it came to do. If you’ve granted it passage, Shugo opens the gate. The key never leaves the Vault.

Shugo doesn’t fight Oni. They work together, but neither gets to decide what doors should open. You do.

## Run the desktop preview

This is the native Gio app from Hyperion, extracted from `171b0fc543`, the last Ryoku snapshot before Rashin was removed. The preview uses the original Lithic UI and in-process sample data. It does not install or start the old daemon, connect to Oni, or read a real credential vault. Don’t enter real keys.

Build on Linux with Go 1.26 or newer, a C toolchain, `pkg-config`, and the Wayland, xkbcommon, EGL and GLES development libraries. The Go dependencies are included in `vendor/`.

```sh
CGO_ENABLED=1 go build -mod=vendor -tags nox11 -o build/shugo ./cmd/shugo
./build/shugo --route vault
```

## What the production Vault must enforce

The approval is for an operation, not for access to a token. For “Check Ryoku’s open issues,” the card should read **Oni → GitHub → Read issues → Allow once** and show the target repository. A trusted connector makes that exact approved request and returns the issue list, not the token. A denial, expired grant or reused grant must not make a request.

Keep credentials out of prompts, logs and the agent environment. Encryption at rest protects the stored key, but it does not isolate a running agent. The agent’s shell must also be unable to access the Vault files, keyring or trusted connector identity directly. These guarantees and the GitHub connector are not implemented in the desktop preview.

## License

GPL-3.0-only. See [LICENSE](LICENSE) and [NOTICE](NOTICE) for the retained upstream credits and third-party terms.

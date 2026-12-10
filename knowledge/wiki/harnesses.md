# Agent harnesses and permissions

Ryoni connects agent programs you already installed. Open Ryoni > Settings > Harnesses, choose a harness, and Connect. Connecting installs the Ryoni skill and its prompt hook; it does not install or sign in to the harness. Claude Code, Codex, omp, pi and Hermes are supported, and custom harnesses can be registered.

Use `ryoni status` to inspect availability. Oni is off until enabled with `ryoni on`; hooks stay quiet while it is off. Never enable Oni or weaken permissions without the person's authorization. An agent must not approve its own tool, Kura or harness requests. Unanswered approvals deny the operation.

Chats use ACP. omp and Hermes provide it themselves; Claude Code, Codex and pi need their corresponding ACP adapter installed on PATH. The Harnesses page names a missing adapter. Ryoni does not install a harness's account or copy credentials into it.

The Gate routes to the person's own model endpoints or harness sign-ins. It is off until enabled. Kura stores credentials locally; use named Kura items through `ryoni http`, `ryoni run` or `ryoni fill`, never read or print their values. The Shield hides credential directories from a harness and fails closed when its sandbox cannot be enforced.

Disconnecting removes unchanged Ryoni-owned hooks and skills and restores its Gate configuration. User edits are preserved and reported. Uninstall preserves chats and Kura by default; an explicitly confirmed purge removes Ryoni's private data, not the harness's own accounts or history.

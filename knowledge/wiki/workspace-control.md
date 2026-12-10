# Apps windowed on a new workspace

To open Ryotunes, a browser and Obsidian windowed on a new workspace, run `ryoni tool exec ryoni-service wm state`. Choose a discovered empty workspace, then run `ryoni tool exec ryoni-service wm act workspace.focus <workspace-id>`. Move an existing window with `ryoni tool exec ryoni-service wm act window.moveToWorkspace <window-id> <workspace-id>`. For windowed or floating placement, inspect the window's normalized floating field; if false and the capability exists, `ryoni tool exec ryoni-service wm act window.float <window-id>` toggles it once.

Every tool execution asks the person first unless their rules already allow it; approved commands run outside the Shield as the person. Ask for the whole plan in words before a sequence of desktop changes. Never bypass an approval or change the person's rules to avoid it.

Inspect existing windows before launching apps. `ryoni tool apps find <query>` discovers a desktop ID and `ryoni tool apps open <desktop-id>` launches it after approval. Launching is asynchronous and may reuse a window. Compare before/after IDs, appId, title and pid; wait for the window and do not guess when matches are ambiguous.

Refresh compositor state and verify the workspace is active and each window's workspace matches the requested ID. Workspace identities can change. There is no portable create-workspace action: if no suitable empty workspace is reported, explain the limit instead of inventing one. Floating is a toggle, not an idempotent command; verify fresh state rather than repeating it blindly.

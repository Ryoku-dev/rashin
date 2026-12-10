package harness

// Every installed file carries the integration version, so a person can
// tell which release wrote it; refresh compares the whole text.

const oniHook = `// Ryoku Oni integration. Installed only by explicit user action.
// ryoku-oni integration 4
import { constants } from "node:fs";
import { open } from "node:fs/promises";
import { homedir } from "node:os";
import { join } from "node:path";

async function oniEnabled() {
  let file;
  try {
    const config = process.env.XDG_CONFIG_HOME || join(homedir(), ".config");
    file = await open(join(config, "ryoku", "shell.json"), constants.O_RDONLY | constants.O_NONBLOCK);
    const stat = await file.stat();
    const limit = 1024 * 1024;
    if (!stat.isFile() || stat.size > limit) return false;
    const data = Buffer.allocUnsafe(stat.size + 1);
    let length = 0;
    while (length < data.length) {
      const { bytesRead } = await file.read(data, length, data.length - length, null);
      if (bytesRead === 0) break;
      length += bytesRead;
    }
    if (length > stat.size) return false;
    const settings = JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(data.subarray(0, length)));
    return settings?.oni?.on === true;
  } catch {
    return false;
  } finally {
    if (file) await file.close().catch(() => {});
  }
}

export default function (pi) {
  pi.on("before_agent_start", async () => {
    if (!(await oniEnabled())) return;
    return {
      message: {
        customType: "ryoku-oni",
        content: "For local Linux desktop, system, browser or application requests, use the ryoku-oni skill when appropriate. Oni may be disabled; do not assume it is available or bypass permissions.",
        display: false,
      },
    };
  });
}
`

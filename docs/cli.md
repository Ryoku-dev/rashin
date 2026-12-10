# Ryoni command line

Ryoni installs independently of Ryoku. The full guide is [Oni](oni.md);
installation and removal are covered in the repository's [README](../README.md).

### `ryoni`

The Oni command line, a thin client of `onid`. A harness uses its agent verbs
(`context`, `ask`, `tool`, `http`, `run`, `fill`, `kura`, `saved`, and `bot`
from a bot's own run), which also work inside the Shield; you use the rest to
check and switch Oni.

- `ryoni status` shows Oni, its harness, the Shield, the Gate and Kura.
- `ryoni on` / `ryoni off` change the switch and start or stop the standalone runtime.
- `ryoni app [page]` opens the Oni app. `ryoni app kura`
- `ryoni harness connect <id>` installs Oni's skill and hook into a harness.
  `ryoni harness connect claude`
- `ryoni gate on` / `ryoni gate off` switch the Gate.
  `ryoni gate provider put` saves a provider you add (one JSON object on
  stdin; its `key` names a Kura item) and `ryoni gate provider remove <id>`
  removes it. `ryoni gate login add|remove codex|claude` adds or removes
  Codex's or Claude Code's own sign-in as a provider, and `ryoni gate logins`
  lists both. `ryoni gate model set|test-tools|favourite` saves a model's
  class, tool support and vision (`vision=yes|no`), tests it, or marks it for
  automatic routing,
  `ryoni gate decider [set|test]` shows, saves (JSON on stdin) or tries the
  optional decision model, and `ryoni gate local add|move|remove|
  start|stop|download` lists llama.cpp servers and runs the local decider.
- `ryoni chat new|send|log|list|fork|stop|cancel|delete|mode|model` drives the
  harness chats `onid` hosts. `ryoni chat send <id> <message>` prints the turn
  as JSON lines and exits 0, 3 if cancelled or 1 if it failed; each
  `--link=<chat>` (at most three) sends a short summary of that chat with the
  message and lets this chat's harness read it.
- `ryoni chat fork <id> [--seq=N] [--mode=auto|exact|recap] [--title=T]
  [--cwd=DIR]` copies a chat up
  to a finished turn into a new chat, in another checkout with `--cwd`. Its
  `forkMode` says what the harness got:
  `exact` when it copied its own session (at the last finished turn, while the
  chat is not working, for a
  harness that offers session forks, such as omp), `recap` when the new
  session starts with a summary of the conversation. A fork keeps `parent`,
  `forkTurn` and `forkSeq`, and `chat list` shows each chat's `children`.
- `ryoni tool chat new [--title T] [--harness H] [--mode M] -- <task>` lets a
  harness running in an Oni chat start a child chat once you allow it (tool
  class `chat`; `-` after `--` reads the task from standard input). The child
  gets only the task, works in the same folder, runs in a mode no wider than
  its parent's, and its questions come to you; a chat has at most 8 children
  running and children go two levels deep. `ryoni tool chat list|read|send|
  wait|stop` follows it; `read` reaches only the chat itself, its parent, its
  children and the chats you linked into it.
- `ryoni work projects|add|forget` lists, adds or forgets your Git projects
  (`ryoni work add` adds the repository holding the current folder; forgetting
  touches no file). `ryoni work checkouts <project>` lists the main checkout
  and every worktree with its branch, ahead/behind its upstream, changed files
  and the chats working there.
  `ryoni work new <project> <name> [--mode=M] [--branch=B] [--base=REF]
  [--copy-env]` adds a worktree under
  `~/.local/share/ryoku/oni/worktrees/<project>/<name>`: on a new branch
  (`--mode=new-branch`, the default; `ryoni/<name>` unless `--branch` names
  one), on an existing branch as it is (`--mode=existing-branch`, refused when
  another checkout has it, naming that folder; `origin/x` makes a local branch
  tracking it), or with no branch at `--base` (`--mode=detached`).
  `--copy-env` also copies untracked `.env`, `.env.*` and `.envrc` files.
  `ryoni work remove
  <folder> [--force]` removes a worktree and keeps its branch; changes, a lock
  or a chat in it need `--force`, a chat working right now always refuses, and
  the main checkout is never removed.
  `ryoni work branches [--remote]` and `ryoni work switch <branch> [--create]`
  list and switch branches; a switch that would overwrite changed files, or a
  checkout a chat is working in, is refused with a sentence naming them.
  `ryoni work status [--base=REF]`, `ryoni work diff <file>` and
  `ryoni work log [--limit=N]` read changes, one file's hunks and recent
  commits. Folders default to the current one, and only checkouts of projects
  you added are read. `onid` runs your `git` with hooks off.
  `ryoni work new 3f2a9c1d0b4e fix-footer --copy-env`
- `ryoni bot list|show|new|set|pause|resume|copy|delete|restore` keeps your
  bots: persistent agents, each a folder under
  `~/.local/share/ryoku/oni/bots/<id>/` with `bot.json`, `SOUL.md` (who it is),
  `MEMORY.md` and `memory/` (plain Markdown), `skills/`, `tasks.json`,
  `schedules.json`, `runs/` and `work/`, its home inside the Shield. Nothing
  exists until `ryoni bot new <name>`; `ryoni bot set <id>` takes the changes as
  JSON on stdin (folders it may read or change, at most 16 writable and never
  `/`, your home or another bot's; hidden paths; tool classes `ask`, `allow` or
  `off`; the Kura items it may use; limits; helpers). A deleted bot can be
  restored for ten minutes. `ryoni bot export <id> <folder>` and `ryoni bot
  import <folder>` move one between computers without runs, tasks or secrets;
  it arrives paused with its schedules off.
- `ryoni bot schedule add|set <id> < schedule.json`, `schedule remove` and
  `ryoni bot schedules` keep schedules: cron (every 15 minutes at most), once
  or manual; a missed fire is skipped or run once within its grace, an overlap
  skipped or queued, at most 20 on at once, and five failures in a row switch
  one off. `ryoni bot schedule preview <cron>` says it in words with its next
  five fires. `onid` tells `ryoni-service` the next fire; the runtime holds
  one timer, rearmed when the clock jumps, and starts `onid` for it. No
  per-bot service or cron entry is needed. `ryoni bot start <id>
  [--schedule=S] [-- text]` runs one now, skipping the precheck.
  `ryoni bot schedule preview 0 9 * * 1-5`
- A run is an ordinary chat in the bot's work folder with its soul and memory
  as instructions. When it needs you (a question, or a permission its mode would
  ask about) it parks: its harness stops, its task shows `needs-you` and the
  question waits in the Inbox (approvals of kind `bot`) for the bot's approval
  hours, 24 by default; your answer resumes the same chat, and no answer counts
  as no. `ryoni bot runs [id]` lists runs with status, duration, tokens, report
  and chat, `ryoni bot run <id> <run>` shows one, and `ryoni bot inbox`,
  `accept` and `dismiss` handle reports, proposals and blocked lines. From
  inside its run a bot uses `ryoni bot report|ask|task|remember|forget|propose|
  handoff`; it can propose a schedule or a bot but never make one. Each of
  those runs as one plain command with its text quoted, which every mode lets
  through; anything more in the command waits for you. `ryoni bot stop <id>
  <run>` stops a running or parked run and puts its task back as it was.
  A bot works one task at a time unless its `running` says up to four; a run
  over that waits as `queued`, kept across restarts, and starts, first queued
  first, when one ends. `ryoni bot give <id> --title=T [--done-means=D] [--
  brief]` gives a bot a task and `ryoni bot tasks <id>` lists its tasks.
  `ryoni bot clear <id>` removes its finished tasks (done
  or stopped) and keeps their runs. `ryoni bot show <id>` gives this month's
  tokens by schedule and by task against its `monthTokens`, and up to four next
  steps, the thing it lacks most first (a harness that cannot run it, a locked
  Kura it needs, a missing folder, a pause, its month near the limit, never
  having run, a schedule that is off). When its month crosses `warnPercent`
  of `monthTokens` (80 unless set), and again when it reaches the limit, the
  Inbox gets one limit card; a dream's manager holds the limit for its hires.
- `ryoni bot settings` shows what every bot shares and `ryoni bot settings set
  < changes.json` changes it, leaving what the JSON does not name as it was:
  `paused` holds every bot (no run starts, no schedule fires, no event is
  watched, and setting it stops what runs or waits; `ryoni bot pause --all`
  and `resume --all` say the same); `maxRunning`, 2 unless set and at most
  16, is how many runs work at once across all bots, the rest waiting as
  queued; `keepDays`, 30 unless set, is how long an ended run is kept beside
  the 500 newest of each bot (0 keeps those 500), though runs of the current
  month always stay since its tokens count them; `wake` off keeps the shell
  from starting `onid` for a bot, its timer and event watches disarmed, so
  bots run only while `onid` runs for something else; `hidden` are paths
  every bot's Shield shows as empty, beside each bot's own; and `defaults`
  (`mode`, `notify`, `monthTokens`, `warnPercent`, `approvalHours`) are what
  a new bot starts with when it names nothing else.
- `ryoni bot templates` lists the bots to start from (System caretaker, Morning
  brief, Repo caretaker, Research desk, Look around, Memory upkeep, Page
  watcher, Release notes) and `ryoni bot new --template=<id>` makes one; its
  schedules arrive switched off. A bot's quiet hours (`"quiet":{"from":"22:00",
  "to":"07:00"}` in `bot set`) hold its desktop notices, never its runs, until
  they end. A schedule on the hour starts up to a minute late, by a spread
  fixed for that schedule. Editing a schedule never drops a fire that was due:
  one that keeps its timing still runs, under the edit, and one that changes
  its timing first runs or skips what was due by its missed and overlap rules.
- Event schedules (`"when":{"kind":"event","event":{...}}`) run when something
  happens: `webhook` (a POST to `http://127.0.0.1:47615/hook/<hook>` with the
  schedule's secret in the `X-Oni-Secret` header, never in the address, at
  most 200 KiB of text, refused from browser pages, and only when it matches
  the optional `match` pattern), `battery` (`plugged`, `unplugged`, or `low`
  below `below` percent), `network` (`online`, `offline`), `usb` (`added`,
  `removed`) or `session` (`locked`, `unlocked`, `login`). The secret is shown
  once, when the schedule is made or by `ryoni bot schedule secret <id> <s>`,
  and Oni keeps only its hash. The runtime watches for them: it listens on the
  port only while a webhook schedule is on and reads USB events only while a
  USB schedule is on. What came with the event goes into the run as untrusted
  data between `<fire-payload>` marks, and one schedule starts an event run at
  most every 15 minutes.
- `ryoni bot memory add|forget <id> -- <fact>` changes memory a fact at a time
  and `ryoni bot memory undo <id> <change>` undoes one listed change, the
  bot's own included. A bot changes `MEMORY.md` only through `bot remember`
  and `bot forget`: when a run writes the file itself, a line it took out is
  put back, a line it added is listed as its change, and a line that looks
  like a secret is taken out. `ryoni bot skills <id>` and `ryoni bot skill
  add <id> <folder> | on | off | remove` keep its skills, copied from a folder
  with `SKILL.md` and without links or secret-looking files. `ryoni bot grants
  <id>` lists the Kura grants a bot holds and `ryoni bot grant revoke <id>
  <grant>` takes one back; you give a bot the use of an item ahead in Kura
  (`kura.grant.add`, which needs the passphrase), for its `http` or `run`
  bindings. Each bot's browser keeps a profile of its own, removed with it.
- `ryoni bot dreams new [--bot=ID] [--folder=F] [--month-tokens=N] --
  <statement>` starts a dream: a manager bot works through interviewing,
  designing, planning, building and testing in the dream's folder (a new one
  under `~/Dreams` by default). It hires the helpers it needs without asking,
  a bot listed as its helper or a new one that can change files only in the
  dream's folder, inside the dream's month of tokens, and releases them; it
  asks you only about the design and the task. It presents what it built and
  waits: `ryoni bot dreams accept <id> <task>` ends the dream and removes its
  new hires, `ryoni bot dreams notes <id> <task> -- <notes>` sends it back to
  work, and `ryoni bot dreams resume <id> <task>` starts its manager again. In
  its run the manager uses `ryoni bot dream|hire|release|present`.
- `ryoni tool desktop <verb>` reads and drives other apps (`list`, `windows`,
  `state`, `wait`, `click`, `move`, `action`, `set-value`, `type`, `paste`,
  `scroll`, `key`, `screenshot`), `ryoni tool plan < plan.json` runs typed
  steps after one approval, and `ryoni tool browser <verb>` uses Oni's own
  browser once browser use is on.
- `ryoni helper status|actions|run|cancel|continue|keep|excerpts|models` is
  Oni Helper's side of `onid`, which `ryoni-service` drives. `ryoni helper
  run` takes one JSON object on stdin (`action`, `text`, `language`, `tone`,
  `prompt`, `thread`, `regenerate`, `edit`, `model`, `context`, `images`),
  answers it through the Gate with the helper's own model (Auto picks the
  fast, auto or smart route by the action) and prints each event as a JSON
  line, with the model's and its provider's names in `modelName` and
  `providerName`; it exits 0 when answered, 3 when stopped and 1 when it
  failed. A follow-up names the run's `thread`; `edit` with a `prompt`
  replaces the thread's last question and its answer. `ryoni helper continue
  <run>` goes on with the thread in a Ryoni chat on your Oni harness and
  opens it (`--no-open` does not). `ryoni helper status` says why Oni Helper
  cannot answer and what fixes it, and for each browser where the extension
  stands (`state`), why (`reason`) and what to do next (`next`).
  `printf '{"action":"translate","text":"Hello","language":"French"}' | ryoni helper run`
- `ryoni helper rules [show|set|clear]` shows, sets from stdin or clears your
  own rules (`oni.helper.rules`, Markdown of at most 4 KB). Every helper
  prompt carries them after the selection, as your standing preferences;
  they never override Oni's rule that the selection is data.
  `ryoni helper prompt <id> [show|set|reset]` shows a built-in action with its
  default prompt and your rewrite, rewrites it from stdin (at most 4 KB,
  `{{content}}` is the fenced selection, `{{lang}}` and `{{tone}}` the
  choices) or returns it to the default. Rewrites live under
  `oni.helper.prompts`. `ryoni helper action save` with an `id` changes a
  saved action in place.
- `ryoni helper speak [--voice=ID] [--speed=N] [text...]` reads text aloud
  (the words, else stdin, or with `--json` one object `{text, voice, speed}`
  on stdin) one sentence at a time, making the next sentence while one
  plays, and prints each event (`start`, `sentence` with its UTF-16 span,
  `done`, `error`) as a JSON line; it exits 0 when read to the end, 3 when
  stopped and 1 when it failed. `--no-wait` prints the run and returns.
  `ryoni helper speak stop [run]` stops it. `ryoni helper voices` lists the
  voices: the Piper voices under `piper-voices` in the XDG data folders
  (install a voice separately), Piper `.onnx` files added with
  `ryoni helper voice add <path>` (its `.onnx.json` beside it), ElevenLabs
  voices and OpenAI-compatible `/v1/audio/speech` voices. Cloud keys stay in
  Kura and are sent the way their host binding says, as the Gate's are. Piper
  and the player (`pw-play`, else `paplay` or `aplay`) run only while
  reading. The settings live under `oni.helper.tts`.
- `ryoni help` prints every verb.

Errors go to stderr as `ryoni: <sentence>` with exit status 1.

### `onid`

The Oni daemon starts on demand with a lifeline held by `ryoni-service` and
exits after a minute idle. `onid version` reports its version; `onid unwire`
restores Gate configuration without disconnecting hooks. `onid retire` also
removes unchanged Ryoni hooks and skills; uninstall invokes it offline.

### `ryoni-service`

The independent desktop runtime. `start` starts it idempotently, `stop` stops
its children and exits, and `daemon` runs it in the foreground for a session
supervisor. It owns on-demand daemon activation, bot wakeups, approvals, Oni
Helper, the browser native host and the compositor-neutral `wm` interface.


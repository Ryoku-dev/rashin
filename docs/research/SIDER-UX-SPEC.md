# Sider 5.35.11 in-page helper: interaction spec (clean-room)

Subject: Chrome extension `difoiogjjojoaoomphldepapgpbgkhkb`, version 5.35.11, installed at
`~/.config/chromium/Default/Extensions/difoiogjjojoaoomphldepapgpbgkhkb/5.35.11_0`.
Method: static reading only (extension never run). Bundles were formatted with
`bunx prettier@3 --parser babel --print-width 120`; "L12345" below means a line of the formatted
`content-all.js` (or the named file). No code is reproduced; behaviour, numbers and strings are.
Date of study: 2026-12-07. Evidence: `evidence/sider-5.35.11/` (index in section 13).

Legend: **[V]** read from the shipped client code/CSS/locale. **[I]** inferred from code, not observed live.
**[U]** unverifiable statically (server data, antd defaults, runtime). **[P]** a proposal for Oni, not a Sider fact.

---

## 0. Corrections to the owner's reading of the three screenshots

1. The **⊕ beside the answer-window title is "New Prompt"** (tooltip `optionPage.promptManage.newPrompt`), a
   PlusCircle icon that saves the typed question as a reusable prompt (opens a prompt-create dialog pre-filled with
   the question). It is **not "new chat"**. It only exists when the answer came from free typing (no prompt key), has
   an input, and was not saved yet. [V L214530-214545]
2. **"Regenerate ▾" is a split button.** Left half: Regenerate (retry same prompt/model) when the answer errored or
   the provider is not Sider API; otherwise it advertises a *different advanced model* ("Compare with <model>", or
   "Smarter with <model>" for free-tier users on a level-1 model). Right half (8 px chevron): a model picker that
   re-runs the same prompt on the chosen model. [V L215007-215137]
3. The toolbar's mark button is the **Ask AI composer opener** (tooltip "Ask AI" + keycaps of the user shortcut,
   default Ctrl/Cmd+J). [V L215598-215621]
4. The model chip + gear live **inside the ⋮ menu footer**, below a hairline, not on the toolbar. [V L215726-215771]
5. The window's **pin keeps the window open on outside clicks** (a global persisted flag). It does not follow the
   page, dock, or stay on top of anything else. [V L214577-214591, 214305-214310]

---

## 1. Layer model shared by every in-page surface

### 1.1 Host, isolation, order
- The content script (`content-all.js`, all URLs, `document_end`, all frames incl. about:blank; plus
  `all-frames.js` at `document_start` in every frame) creates **one custom element `chatgpt-sidebar` appended to
  `document.documentElement`** with an **open shadow root**; all CSS lives in that shadow root, so page CSS cannot
  leak in. The root container class is `chat-gpt-quick-query-container`. A previous instance is removed first. [V raw file char offset 3694507]
- UI is rendered **only in the top frame**. Frames run a thin tracker that forwards selection and "can insert" state
  to the top frame with iframe-origin offsets added (`get-iframe-pos` postMessage handshake). [V all-frames.js L89472-89683]
- z-order: `z-max` = **2147483645**, `z-max2` = 2147483646, `z-max3` = 2147483647. Toolbar/composer/answer/TTS/image/
  FAB all sit at z-max; the answer window adds an inner `z-[9999]` holder for its popups. [V css]
- `@media print` hides the container. Container text: 14 px, line-height 1.5, colour `text-primary-1`,
  user-select none except where a surface re-enables it. [V css `.chat-gpt-quick-query-container`]
- Pages can opt a subtree out with attributes: `data-ext-context-menu="no"` (selection toolbar),
  `data-ext-inject="no"`, `data-ext-link-preview="no"`, `data-ext-input-trans="no"`, `data-ext-text-inserter="no"`. [V L179604-179607]
- A sentinel `<meta name="sider-selection-tags">` is added (used to mark the page for translator exclusion). [V]

### 1.2 Coordinate model (important for reimplementation)
- Selection events carry two pointer points: **begin** (pointerdown pageX/pageY) and **end** (pointerup). In iframes
  the client coords are used and the iframe offset is added. [V L178399-178431]
- **The selection toolbar is positioned in document (page) space** (absolute, scrolls with the page). **The Ask-AI
  composer, the answer window and the read-aloud pill are viewport-fixed** (they receive `x - scrollX, y - scrollY`
  once at creation, then never follow scrolling). [V L216296-216300 vs 216266-216267, 216285-216286]
- Placement is always relative to the **pointer-up point, not the selection rectangle**. Keyboard-extended selections
  therefore re-use the stale last pointer-up point. [V L178430, I: no keyboard fallback exists]
- "Below vs above" flag `below = (beginY <= endY) OR (beginX <= endX)`; it is false only when the drag ended up-and-left
  of where it began. [V L216130]

### 1.3 Theme and tokens (extracted to `css-tokens-light-dark.txt`)
Light / dark values that the surfaces use:

| token | light | dark |
|---|---|---|
| `grey-layer2-normal` (card bg) | `#ffffff` | `#1e1f2b` |
| `grey-layer3-normal` (menu popup bg) | `#ffffff` | `#2e2f3c` |
| `grey-layer1-white` (highlight mini-bar) | `#ffffff` | `#151622` |
| `darken3` (composer border) | rgba(0,0,0,.06) | (page var, unverified) |
| `text-black-2` (image pill/menu fill, always dark glass) | rgba(6,8,31,.88) | same |
| `grey-overlay1` (scrim) | rgba(12,13,25,.2) | .64 |
| `grey-fill1-hover` / `-click` | rgba(114,118,139,.08) / .16 | .16 / .08 |
| `grey-fill2-normal` / `-hover` | .06 / .12 | .12 / .24 |
| `grey-line1-normal` / `line2-normal` | .08 / .16 | .16 / .32 |
| `text-primary-1` | rgba(0,0,0,.96) | #fff |
| `text-primary-2/3/4/5` | .88 / .60 / .45 / .18 (tinted 6,8,31 / 10,13,51) | 220,223,249 .92 / 214,218,255 .56 / .40 / .16 |
| `brand-primary-normal` / `-hover` | #6128ff / #6a3fff | #7f60ff / #937dff |
| `brand-primary-focus` (selected menu row) | rgba(122,89,255,.16) | .32 |
| `brand-primary-bg` | .08 | .16 |
| `error-normal` | #e55649 | #f57365 |

- Light/dark follows the extension theme (`gpt-light` / `gpt-dark` class on an inner wrapper; `data-gpts-theme`).
  `theme` setting is `light|dark|auto` (auto follows `prefers-color-scheme`). It does **not** sample the page. [V detectDark.js, L432169]
- **Shadow `shadow-black-middle`** (all floating cards): `0 0 0 1px #ffffff1f, 0 4px 16px 0 shadow-8, 0 2px 8px -4px shadow-12, 0 8px 32px 8px shadow-4`;
  shadow colours light `#0c0d1914 / #0c0d191f / #0c0d190a`, dark `#0c0d197a / #0c0d19b8 / #0c0d193d`. [V css]
- Radii (Tailwind scale, px): md 6, lg 8, xl 12, 2xl 16, 3xl 24. Text: xs 12, sm 14, base 16, lg 18, xl 20. [V css]
- Font stack: `D-DINExp, DM Sans, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, Helvetica Neue, Arial, Noto Sans, sans-serif, emoji faces`;
  fonts shipped as woff2 (`fonts/`: D-DINExp, DM Sans 400/600/800, Noto Sans, Poppins). [V css, fonts/]
- Default transition: 150 ms `cubic-bezier(.4,0,.2,1)` (`transition-colors|all|transform`); `click-scale:active` = `scale(.98)`;
  `fadein` = opacity 0→1 over **0.3 s ease-in-out** (`animate-fade-in`); `fadein2` = fade + `translateY(10px → 0)` 0.3 s (`animate-fade-in2`,
  used by the usage/upgrade tip at the window's bottom); spinner 0.66 s linear; scan-light 1.5 s linear infinite. [V css]
- Scrollbars: 4 px thumb (8 px "wide" variant), fully rounded, track margin from `--scrollbar-margin-block`. [V css]

### 1.4 Shared primitives
- **Icon button** (type "icon"): 32 × 32 (the toolbar uses 26 × 26), radius 8, transparent, text `text-primary-3`, hover bg `fill1-hover`
  + text `text-primary-1`, active bg `fill1-click`, 150 ms colour transition, `scale(.98)` on press. Default button: bg `fill2-normal`;
  primary: bg `brand-primary-normal` / hover `-hover` / click `-click` with white text. [V L174930-174965]
- **Dropdown list ("mc")**: popup container `p-2`, radius **16**, shadow-black-middle, bg `grey-layer3-normal`. Rows `px-2 py-1`
  radius 8, 2 px gap, selected row `brand-primary-focus`, keyboard/hover cursor row `fill2-normal` (hover tracked by mouse **or** keyboard; whichever moved last wins).
  Optional search field on top (32 px high, radius 8, bg fill2, magnifier icon, 12 px text, placeholder "Search"), list `max-h 310` (276 with search).
  Keys: ↑/↓ move (wrap, skip dividers), → open the row's sub-list, ← close it, Enter choose, Esc close (sub-list first). Rows may carry
  `children` (sub-list) opened by the hover-revealed 24 px "switch" chevron button (tooltip "Switch", 0.5 s delay) or → . [V L179108-179470]
- **Tooltip delays** that are explicit in code: pin/unpin and switch chevrons `mouseEnterDelay .5 s`, `mouseLeaveDelay 0`; input-dot logo `.15 s`. Others use
  antd defaults [U, antd default is 0.1 s enter / 0.1 s leave].
- **Disable dropdown ("UI")**: `Hide until next visit` / `Disable on this site` / `Disable on all sites` (keys once/site/global); each call site passes
  its own subset (see 3.6). Choosing `site` writes host→`{favicon, enable:false, timestamp}` into the surface's host map (via background message
  `TOGGLE_HOST_TRANSLATOR_FAB`; re-enabling deletes the entry; the key is `location.host`, port included). Choosing `global` writes the surface's boolean `false`. [V L179496-179547, background L85447-85470]
- **Debounce helper** is lodash `debounce` (trailing by default, `{leading:true}` where noted). [V L114328-114390]
- **Outside-click helper**: capture-phase `click` on window; ignores clicks during the first N ms after mount (N = 100 everywhere here), ignores clicks
  whose composed path hits the surface root (popups are portalled *into* the surface so they count as inside); closes otherwise. [V L181995-182015]
- **Drag helper**: pointer capture on a handle element; moves the target with `translate(x,y)`; on release clamps inside the viewport and animates
  the correction with `transition: transform 0.2s`. Right-button presses ignored. [V L181886-181994]
- **Viewport clamp helper**: ResizeObserver on `<html>`; if the surface leaves the viewport it adds a translate: left/top overflow → shift in with a
  **20 px** margin; right overflow → shift left by overflow + 20; bottom overflow → shift up by overflow + **60 px** (3 × the margin). Uses the surface's
  `data-max-height` (answer window = 475) as its height. [V L181821-181857]

---

## 2. Selection tracking (what makes anything appear)

Source: class at L178396-178495, hook at L178502-178572, content gate at L216178-216232.

### 2.1 Events and timing
- Listens on window `pointerdown` / `pointerup`, document `selectionchange` and `select` (for `<input>`/`<textarea>`). [V]
- **Mouse selection**: on `pointerup` a **0 ms timeout** reads the selection (so the toolbar appears right after mouse-up). While the pointer is down,
  `selectionchange` is ignored. [V L178424-178434, 178453-178457]
- **Keyboard/other selection** (shift+arrows, select-all, programmatic): `selectionchange` **debounced 100 ms (trailing)**; skipped while pointer down;
  skipped for ~300 ms after a click that landed on the extension's own UI (so clicking the toolbar doesn't re-trigger). [V L178395, 178453-178457]
- Text read: for `Range` selections `selection.toString().trim()`; for inputs/textareas `value.slice(selectionStart, selectionEnd).trim()`.
  Truncated to **100 000 chars**. Also captures *context text* = innerText of the nearest block ancestor spanning start and end elements. [V L178443-178501]
- **Minimum selection: none** other than non-empty after trim (a single character qualifies). [V L216226: `I` truthy]
- Ignored when active element is the extension's own host, on Google Docs, in `[data-ext-context-menu="no"]` subtrees, while IME composition is active
  (`compositionstart/end` guard on the forwarding side), and during the *input-translate* replace (temporary flag `__FlagTmpDisalbeSelectionFunc__`). [V]
- A cleared selection (empty text) hides the toolbar immediately (no linger delay). [V L216226]

### 2.2 Two modes
`mode = canInsert ? "write" : "read"`. `canInsert` is true when the selection start sits in a visible, enabled `input[type=text|url|search|password]`,
`textarea` (enabled and not read-only), or a `contenteditable` ancestor (walks ≤ 10 parents up; picks the outermost editable). `display:none`, `visibility:hidden` or `opacity:0`
containers don't count. `canInsert` is re-evaluated on a 300 ms leading+trailing debounce from selectionchange/click/pointerup. [V L178597-178817]
- **Read mode** (page text): toolbar actions answer into a window with Copy / "Continue in chat".
- **Write mode** (editable): answer window offers Insert / Replace into the field. Different pinned set and different disable flag.

### 2.3 Gate (all must hold for the toolbar to render) [V L216226]
mode flag on (`quickActionSelectionEnable` for read / `quickActionInputSelectionEnable` for write), host not disabled
(`translatorHostConfig[host].enable !== false`), not Google Docs, trigger element not inside `[data-ext-context-menu="no"]`, selection text non-empty,
toolbar visibility state true (set whenever new text arrives, cleared by outside click / × / action), not currently auto-selecting, no temporary-disable flag,
and the mode is not in the "hidden until next visit" list (in-memory only). If `quickActionEnable` is false it is reset to true and both mode flags to false.

### 2.4 Modifier-gated display (setting `quickActionDispalyModifier`, default empty)
When set to `Alt`, `Ctrl` (Cmd on Mac) or `Shift`: text selection alone shows nothing. The toolbar opens only when that modifier is pressed while text is
selected (modifier press forwarded from every frame as `KEYBOARD_MODIFIER_KEY`). For `Ctrl/Cmd` it waits **250 ms** and cancels if the next key is `c`, `v` or `x`
(so copy/paste does not pop it). [V L216185-216216]

---

## 3. The selection toolbar

### 3.1 Appearance [V L215591-215809]
Outer: `rounded-xl` (12), 0.3 s fade-in. Inner row: flex, gap 4, padding 2, bg `grey-layer2-normal`, radius 8, `shadow-black-middle`, overflow hidden.
Contents, left to right:
1. **Ask-AI mark** — 26 × 26 button (radius 8, logo 16 px), tooltip "Ask AI" + keycaps of the ask shortcut. Click → composer (section 5), toolbar closes.
2. **Pinned actions** — gap 6 between items. Each is a 26 px-high button (min-w 26, `px-1`, radius 8, icon 14). When **≤ 2** items are pinned they show icon + label
   (label 14 px, max-w 80 truncate) and no tooltip; with **3+** they are icon-only with a 12 px tooltip carrying the full name. Special items always have tooltips:
   Translate shows `Translate into: <lang>` and is followed by a **10 × 26 chevron** (8 px) that opens the language list; Read aloud shows `Read aloud: <voice>`;
   Change tone shows `<name>: <current tone>`.
3. **⋮ more** — 26 × 26, icon 14, label "More actions". Opens the action menu (section 4).
4. **Divider** — 16 × 1 px (`grey-line1-normal`), vertical.
5. **× Disable** — 26 × 26, icon 14, `text-primary-4`, hover `error-normal` text with **no hover background**; tooltip "Disable". Click opens the disable dropdown (3.6).

Visual order of pinned items = **the order they were pinned** (stored array order), not menu order. [V L215462-215497, 215624]

### 3.2 Position [V L215594, 215542-215544, 215501]
- Below: `top = pointerUpY + 15`, `left = pointerUpX − measuredWidth/2` (width measured once after first render with ≥ 1 pinned item). Above:
  `top = pointerUpY − 40`, `left = pointerUpX`. Anchor is page-space, so it scrolls away with the content.
- After mount the viewport clamp helper (1.4) nudges it fully into the viewport once (and again on document resize).
- Not draggable: there is **no drag handle** on the toolbar. [V — no drag hook in the toolbar component]
- Swallows `wheel` (stops propagation) so scrolling over it doesn't leak. [V L216245]

### 3.3 Lifecycle / dismissal
- Appears: 0 ms after mouse-up, ~100 ms after keyboard selection (2.1). Fade-in 0.3 s. No intro delay beyond that. [V]
- Disappears when: selection empties; **any click outside** (after the first 100 ms; clicks inside the toolbar/its popups don't count; also suppressed while a modal is open
  such as the voice-change confirmation); `contextmenu` event anywhere (capture); an action is chosen; × used. After an outside click the toolbar stays hidden until a *new* selection text
  arrives. [V L215536-215559, 216214-216216]
- No timeout/auto-hide. No Esc handler on the toolbar itself (global Esc only closes the sidebar). [V all-frames L89437-89440]

### 3.4 Actions available on the bar (toolbar can pin any menu row)
`copy`, `highlight` (read only), `tts` (Read aloud), `explain_this`, `translate`, `summarize`, `answer_this_question`, `explain_codes`, `improve_writing`,
`fix_spelling_grammar`, `make_shorter`, `make_longer`, `change_tone`, `continue_writing`, plus user custom prompts. Prompt rows beyond the first three
(copy/highlight/tts) come from the server list (4.4) [U for exact set; the screenshot set matches].
- **Copy**: copies the raw selected text, closes the toolbar. [V L215504-215507]
- **Highlight**: closes the toolbar and asks the wisebase highlighter to paint the selection (needs login). [V L215508-215511, 216322-216324]
- **Read aloud**: closes, starts the read-aloud pill (section 7). Needs login.
- **Any prompt row**: closes the toolbar and opens the answer window (section 6) with that prompt key; `translate` expands to `translate/<lang>`;
  `change_tone` expands to the currently remembered tone child. Needs login when provider is Sider API. [V L216306-216308]

### 3.5 Pinning (persistence) [V L215362-215585, background L2937605]
- Storage keys `quickActionPinnedReading` / `quickActionPinnedWriting` (arrays of keys). Defaults seeded when empty:
  **read = `copy, highlight, explain_this`** (cut to 3); **write = `copy, improve_writing`** (cut to 2). Older installs migrated to include `tts` and `highlight`.
- Pin toggle lives on each menu row (4.2); you **cannot unpin the last remaining item** (button disabled, `not-allowed`).
  Keys no longer present in the menu are silently dropped from the stored list.
- Read and write pin sets are independent.

### 3.6 × menu (disable) [V L215779-215804]
Items offered: **Disable on this site**, **Disable on all sites** (`itemKeys: [site, global]`; "Hide until next visit" exists in the shared control but the
selection toolbar does not offer it). Choosing either also closes the toolbar. `global` sets the **per-mode** flag
(`quickActionSelectionEnable` when in read mode, `quickActionInputSelectionEnable` in write mode), so disabling while reading leaves the writing toolbar on.
`site` adds the host to `translatorHostConfig` (shared by both modes). Re-enable from Options (section 9.3). The × also appears with the same menu on the input dot,
the FAB, the image pill.

---

## 4. The action menu (⋮)

### 4.1 Container [V L215695-215778, 179126, 179412-179425]
- Click ⋮ → popup (trigger `click`), outer width **276 px**, inner list `max-h 276`, popup radius 16, padding 8, shadow-black-middle,
  bg `grey-layer3-normal`. The sub-list pops **beside** it as its own popup (translate list 200 px wide, `max-h 242`, with a search field; voice list rows 220 px;
  other sublists `max-h 276`). On the very first open the popup focuses itself so ↑/↓/Enter work immediately. [V]
- Opening also records the "more" click for analytics only. Popup flipping/placement is the antd popup default [U].

### 4.2 Rows
Row layout (`ps-2 pe-1 py-1`, min-height 24): `[icon 14] [label 14px, truncate]  [switch chevron 24, hover-only, if sublist] [pin 24]`.
- Label for **Translate**: "Translate into: " + secondary-colour language name (`text-primary-3`). **Read aloud**: "Read aloud" + ":" + **20 px voice avatar**.
  **Change tone**: "Change tone: <tone>". Others plain.
- **Pin button** (24 × 24, radius 6): outline pin icon visible on row hover only (via the `hover` class from mouse/keyboard cursor); filled brand pin when pinned (always visible). Tooltip "Pin"/"Unpin"
  (hidden when it is the last pinned item; button then `cursor-not-allowed` and brand colour disabled). Click toggles and persists immediately (stopPropagation: does not trigger the action). [V]
- Divider row after **Read aloud**.

### 4.3 Order (read mode) [V L215338-215344]
`Copy` · `Highlight` · `Read aloud` · divider · then the user's `readVisiblePromptKeys` in stored order. Screenshot: Explain, Translate into: English, Summarize, Answer this question, Explain codes.
**Write mode**: `Copy` · `Read aloud` · divider · `writeVisiblePromptKeys`.

### 4.4 Prompt list data [V background L50415-50527; U for content]
- Fetched from `/v1/prompt/list_all` (+ `/v1/prompt/list?type=special`) in the UI language, cached in `allPromptList`, refreshed every **6 h** (the periodic refresh is explicit; refetch on language change is [I]).
  A prompt record = `{id, key, isCustom (no key or key starts "custom"), name, shortName, content (template), icon (svg string or prompt-key), placeholder, usedIn (chat/read/write), children[], parentKey}`.
  Sorting: server `sort` desc, `improve_writing` forced to the top group, zero-sort last. [V]
- **Visible lists** (`chatVisiblePromptKeys`, `readVisiblePromptKeys`, `writeVisiblePromptKeys`): if the user never set them, built as *custom prompts first*, then the server's recommended order for that surface
  (`ReadingAssistant`, `WritingAssistant`, `ChatAsk`), then every other prompt that is `usedIn` that surface. User order from account settings (`ChitChat_Ext`) wins when present.
- **User/custom prompts** appear in the same menu, same pin toggles, same sublist rules; managed in Options > Prompts (tabs chat / read / write with "Show in list" and "Hide from list" lists; edit, check, delete-with-confirm). [V i18n `optionPage.promptManage.*`]
- **Template variables**: the prompt content may contain `${content}` (aliases `${selection}`, `${input}`, `${text}`) and `${lang}` (and `${context}` for dictionary lookups). If no content variable is present the selection is appended as
  `"""<content>"""` at the end. A prompt that *requires* input but there is no selection becomes a chip in the composer (5.3). [V L215139-215160 area; `Gje`]
- Prompt rows can carry an SVG icon from the server; fallback is the generic glyph.

### 4.5 Translate row behaviour [V L180897-180943, 215481-215497, 215287]
- Target list = **recently-used first (max 5, key `LRULanguages`, most-recent first)**, divider, then all remaining languages starting with the UI language. Entries are two-line: localized name (14, `text-primary-1`) over native name (12, `text-primary-4`); the list has a filter box.
- Default target = first LRU, else the UI language (`language`). If the **detected source language** (`i18n.detectLanguage`, accepted only above 30 % confidence) equals the target's base language, the target flips to the first
  language in `[UI language, ...LRU]` with a different base. [V `switchTargetLang`]
- Choosing a language in the sub-list or the toolbar chevron runs translate immediately, moves that language to the head of `LRULanguages`, and closes the menu.
- Translation prompts of a **single word/short phrase** (one line; CJK ≤ 4–5 chars; ≤ 4 space-separated words) switch to the *dictionary card* (6.8) with ±1000 chars of surrounding context. [V `qbe`, L215139]

### 4.6 Read-aloud row [V L215486-215494, 215516-215522, 210474-210680]
- Sub-list = voice list from the server (cached, refreshed every **7 days**), first voice is the always-free local "Robot" (system TTS). Each voice row: 30 px avatar (VIP voices carry a diamond badge, the free one a tiny "Free" tag), bold name, and a hover-revealed **Sample** pill button (plays a demo, becomes Stop while playing, spinner while loading).
- Choosing a voice: persists `lastVoiceRole`, starts reading with it, closes the menu. First change to a non-free voice shows a confirmation modal once (`__FlagShowTTSChangeVoiceTip__`); trial/quota errors open a upgrade modal. The row label shows the remembered voice. [V]

### 4.7 Footer [V L215726-215771]
Below the list: 8 px gap, a full-width hairline (`grey-line1-normal`), then a row: **model chip** (left; module `quickAction`; height 30, `px-1`, bg `fill2-normal`; opens the model picker *upward*) and a **settings gear** (26 × 26, icon 16, tooltip "Options") on the right. Gear opens the Options page at the quick-action section. Clicks on the chip don't blur the page selection (`mousedown` default prevented). The chip's choice is stored per module under `quickAction:provider:siderApi` = `{model}` and is used by every action started from the toolbar.

### 4.8 Model picker groups [V L175359-175606]
Sections with 11 px extra-bold `text-primary-4` headers, 32 px high: **Best value** (category/level 1), **Advanced** (2), **Most intelligent** (3, shown only if any), then a hairline and an **Other models** row (folded models) with a right chevron opening a second list. Rows show provider icon + display name + a cost hint (credits or "N× per token"). Popup `min-w 180`, `p-2`, gap 2, `max-h` = the larger of space above/below minus 20 px, selected row scrolled into view. Hover tooltip on the chip says "Switch model". Items with `must_new_plan` open an upgrade modal instead. Think-variants (`*-think`) and `NOT_DISPLAY` models are hidden. Default model name is `sider` = **Sider Fusion** (level 1, category 1, cost basic ×2). [V L138359 area]
Provider modes: `siderApi` (the above), `chatgpt` (web-app mode: model list + "Recommended GPTs" / "My GPTs"), `gpt3` (BYO keys: groups per vendor). [V L213755-213768]

---

## 5. The Ask-AI composer bubble ("quick launch")

### 5.1 Opening [V L216249-216343, 216185-216213]
- From the toolbar's mark button; or the shortcut (**Ctrl/Cmd+J**, setting `translatorShortcut`, "Open quick ask", enabled by default) which toggles it.
  Via shortcut in **write mode with a focused field**, it first selects the *entire* field contents (waits up to 200 ms for the selection event) so the field text becomes the quote and the default prompt list is shown.
  With no selection at all it opens centered.
- Position: with a selection, same anchor as the answer window — `top = y + 15` (below) / `y − 100` (above); `left = x − 225` (below) / `x` (above); width **450**.
  Without a selection: `top: 15%`, horizontally centered, width **640**. Fixed to the viewport, viewport-clamped (1.4). [V L214148-214151, 213786-213787]

### 5.2 Layout [V L214046-214158]
Card: bg `grey-layer2-normal`, radius 12, 1 px `darken3` border, `shadow-black-middle`, 0.3 s fade-in, overflow hidden. Rows:
1. **Quote line** (only if a selection exists): `ps/pe 16, pt 16`, one line, truncated, 14 px, `text-primary-3`, full text in the title attribute. (In the in-window variant the quote is not repeated.)
2. **Input row**: height **60**, `px 16`, gap 8, items centered: `[model chip] [prompt chip?] [text input] [send]`.
   - **Model chip**: pill radius 20, height 28, `px 6`, bg `fill2-normal` (hover/active step up), avatar-only (name hidden), 16 px icon, ▾ chevron; the model picker (4.8) opens below. Same persisted per-module model.
   - **Prompt chip** (when a "needs input" prompt was picked from the slash list): height 24, max-w 120, radius 6, tinted bg, truncated name.
   - **Input**: borderless 14 px text, height 28, auto-focused, placeholder **"Ask AI with the above content"** when quoting, else **"Ask AI anything"**. IME-safe (ignores keys while composing).
   - **Send**: 28 × 28, radius 6, icon 14; `brand-primary-hover` colour when the field is non-empty, otherwise grey and non-interactive. Mouse-down doesn't steal focus.
3. **Suggestion/slash list** (dropdown under the card, same width): shown when (a) the user types (filters all prompts by keyword, case-insensitive substring over name/title/value, debounced 100 ms, leading+trailing; trailing divider/group stub trimmed), or (b) write-mode + selection on open: shows the *visible prompts* immediately. Prompts with children get the hover sub-list chevron (inside mode: the child list replaces the right 70 % beside the parent). Dropdown can only open ≥ 50 ms after mount.

### 5.3 Keyboard & submit [V L213875-213935]
- **Enter**: if a prompt chip is active → submit prompt with the typed text; elif no list row is highlighted (`cursor −1`) → free-form ask with the typed text; elif a row is highlighted → choose it. Whitespace-only input does nothing.
- **↑/↓/→/←/Enter/Esc** inside the list as 1.4. **Esc** closes the composer. **Backspace** on an empty input removes the prompt chip.
- Choosing a prompt row: if its template needs content/input and no selection exists, it becomes a chip and focus stays in the input; otherwise it submits immediately.
- Translate/Change tone rows resolve to the remembered child (`translate/<target>`, current tone).
- Outside click (after 100 ms) closes it. Submit closes it and **opens the answer window** at the same anchor; free-form questions build the request as `"<selection>"` + newline + `<typed text>, Do not wrap responses in quotes.`; with no selection just the typed text. Needs login for Sider API.
- **In-window variant** (`isInCompose`): the same input row rendered inside the answer window footer (write mode "Continue"): left a 32 px square ✕ back button, input height 32, send 32, no model chip, no quote line; submitting refines the **current answer text** as the new selection (follow-up on the output).

---

## 6. The floating answer window

Component L214188-215006; constants L214164-214187.

### 6.1 Geometry & chrome
- Position: `position: fixed`, anchored like the composer (`top = y+15` below | `y−100` above, `left = x − width/2` below | `x`). Created with no selection (shortcut-only): `top 15%`, centered.
- **Width** = stored `__QUICK_ACTION_PANEL_WIDTH__` or **450**; **min width 435**. **Min height 350**; height auto until the user resizes (then stored in `__QUICK_ACTION_PANEL_HEIGHT__`). Both stored values are written with a **150 ms debounce** while dragging the grip and **persist across windows and sessions**. No hard maximum other than the viewport clamp (the clamp assumes 475 px height).
- Card: bg `grey-layer2-normal`, radius **16**, overflow hidden, `shadow-black-middle`, 0.3 s fade-in, column flex.
- **Resize grip**: bottom-right, 20 × 20 box at 2 px inset, icon 16 (`text-primary-5` → `-4` on hover), `cursor: nwse-resize`, pointer-capture. Setting an explicit height lifts the answer-body max-height cap. [V L214981-214987]
- **Drag**: the whole header row (`cursor: move`, `grabbing` while pressed). On release, only if an edge ended up **beyond** the viewport, the window animates (0.2 s transform) back to leave 10 px (left, top, bottom) or 20 px (right) inside. Window position is **not** persisted. [V L214264-214285]
- Keyboard focus: the card is focusable (tabindex 1); handled keys only when it has focus (it takes focus on open and after streaming ends).

### 6.2 Header (padding 20 left / 16 right / 16 vertical) [V L214517-214608]
Left (flex-1, truncating): **title** 18 px bold = **the prompt's display name** (e.g. "Explain", "Translate") **or the typed question** for free-form asks; if typed free-form and unsaved, the **New-Prompt (⊕) icon button** (26 px, 14 px icon) follows; for Translate prompts a **language select** (small pill, height 26, 12 px) follows so the target can be switched in place (re-runs and appends a new page; also updates `LRULanguages`).
Right: **history pager** `‹ 2/3 ›` (appears when ≥ 2 pages; disabled while streaming; wraps around; switching pages stops any reading), then **Pin** (26 px; tooltip Pin/Unpin; filled brand pin when on) and **× Close** (26 px, tooltip "Press 'Esc' to close").
- **Pin semantics**: persisted global boolean `quickActionPinned`. While true, outside clicks no longer close any answer window (Esc/× still do). It does not detach, resize or reposition anything. [V L214305-214310, 214585]
- Closing aborts the stream, stops TTS, disconnects.

### 6.3 Quote block [V L214609-214658, 208941-209022]
Shown for non-dictionary answers that have quoted content. Margin `ms 20 / me 16 / mb 12`. Box: 1 px `grey-line2-normal` border, radius 8 (12 default), padding 6, text 12 px `text-primary-4`, **collapsed to one line (max 18 px) with ellipsis**; if the text overflows it becomes click-to-expand (cursor pointer, border hover tint): height animates `max-height` over **300 ms ease-in-out**, collapsed/expanded text cross-fade over **700 ms**. Expanded text is 14 px `text-primary-2`, max height `(windowHeight − 120) × 0.48`, scrolls. A drag-select inside the box does not toggle it. Top-right of the box (hover or while reading) a 26 px **read-aloud/copy mini control** for the quote; reading the quote stops reading the answer and vice-versa.

### 6.4 Answer body [V L214659-214812]
Flex area `ps 20 / pe 16`, scrollable (custom 4 px scrollbar), max-height **250** until the user sets a height. Rendering:
- Waiting for first token: a loading placeholder (exact look [U]) while the footer shows the **Stop generating** pill.
- Streaming: markdown renderer with a blinking **●** caret appended to the last block (`.writing`, 12 px). Text is *appended* chunk-by-chunk from the SSE stream; `DONE` ends it. Scroll-to-end only for `continue_writing`.
- **Dictionary card** (single words): bold translation 16 px, one-line explanation, then a rounded (8) block `px 20 py 16` on `fill2` with the word (bold), phonetic (`text-primary-3`), per-sense rows: part-of-speech with a 2 × 12 px brand bar, definition, example sentence in which the word is highlighted with `brand-secondary-normal`; plus a read-aloud mini control. Dictionary lookups on Sider API always use the cheap model `gpt-6-luna` regardless of the chip.
- **Error card** (`X2`): `py-3 px-4`, radius 12, tinted per error class (server error code → message text with inline links, e.g. quota, login, model busy), shown under the partial text; message is `error.message` from the stream when JSON, else the raw string. When the last page has an error the regenerate control reads "Regenerate" (6.6). A user stop writes "User canceled the request." as the error text if nothing arrived.
- **Usage/upgrade tip**: absolute at the bottom (`bottom 16`, `left/right 16`, max-w 300, z 999) with the 0.3 s rise-and-fade; appears when quota is low. [V L214998-215003]
- After streaming (not dictionary): footer line inside the body — left **"By <model name>"** (12 px `text-primary-4`, with the model icon), right the regenerate split button; a hidden 1-line spacer prevents layout jump.

### 6.5 Footer actions (padding 20) [V L214813-214975]
- **Generating**: only a centered **Stop generating** pill (height 32, full radius, 12 px text, white-card with 1 px line + 3-layer soft shadow, stop glyph 14, `px 8/12`, hover fill1, click fill1-click). Esc also stops.
- **Read mode, finished**:  `[Continue in Hand/chat]` · right group: `[Save as note (note icon, 26-32)]` `[Read-aloud speaker control (32, voice dropdown opens bottom-right)]` `[Copy + ↵ chip]`.
  - *Continue in chat*: pill-ish button (h 32, `px 12`, radius 8, fill2, logo 14 + brand label, max 175 px); closes the window and opens the sidebar chat with `Q: <prompt>\n\nA: <answer>` prefilled with provider/model carried over.
  - *Copy*: label "Copy" → "Copied" with a 16 × 16 `↵` key chip; Enter does the same.
- **Write mode, finished**: `[Continue (compose icon + label)]` · right group: `[Save as note]` `[speaker control]` `[Copy icon]` `[Insert icon (↑ arrow)]` `[Replace + ↵ chip]`.
  - *Insert*: puts the answer **after** the original selection (adds a newline unless the field is empty or on Notion); *Replace*: swaps the selection; both **close the window**. Enter = Replace.
  - Insert/Replace use `execCommand('insertText')` first (keeps undo history), then falls back to `setRangeText` for inputs and Range manipulation for contenteditable, with site special cases (Gmail, Discord, Reddit). The field is re-focused and the original selection range restored before writing. Refused if another instance last owned the insert target.
- **Continue (write)** toggles the in-window composer (5.3) replacing the action row.
- Error/empty: the row is hidden until there is text.

### 6.6 Regenerate split button [V L215007-215137]
Height 26, text 12 px `brand-primary-normal`; left part `px 8`, radius 6, hover fill1: **Regenerate** (icon 13 + "Regenerate") when errored/empty or non-Sider provider; else a lottie "model" icon (14, animates on hover) with "Compare with <model>" (or "Smarter with <model>" for free-tier level-1). The candidate is the first *advanced*, non-folded, non-think model different from the current one. Right part = 10 px wide chevron that opens a model list (placement bottom-right) to re-run on any listed model. Choosing an advanced model without credits opens the upgrade modal (inside the window, centered, mask-closable). Any choice **appends a new page** (answers are never overwritten).

### 6.7 Pages (answer history) [V L181779-181818]
Each run, regeneration, model switch, language switch and in-window follow-up pushes an entry `{prompt key/name, prompt text, input, quote, lang, model, text, dictionary object, display mode…}` into a list and moves the pager to it; an entry that has no text yet is overwritten instead of pushed. The pager navigates entries (wraps). State is **in-memory**, gone on close.

### 6.8 Streaming protocol (client side) [V L214415-214451]
Request = `{multiContent:[{type:"text", text:<prompt>}], from:"quick-action", scene:"selection_action", promptKey, model[, sPromptTmpl for dictionary/explain special prompts]}` sent over a long-lived port to the background; callbacks deliver `{text}` deltas (appended to `prevText`), `{error}` (JSON or string), `{event:"DONE"}`. Dictionary mode parses the streamed JSON progressively (partial-JSON repair) for the card. [V]

### 6.9 Window-level keyboard [V L214461-214479]
- **Esc**: while generating → stop and refocus; else if > 1000 ms since the last stop → close. (The delay prevents the same Esc that stopped from closing.)
- **Enter** (when an answer exists): read mode → copy; write mode → replace and close.

### 6.10 Relationship to the selection
The page selection is left as-is when the window opens in read mode; for TTS the selection is cleared. Opening a window closes the toolbar. Clicking page content outside the window (unless pinned) closes it **and** the next click re-selects normally. Several windows cannot coexist (one `E_t` instance). [V/I]

---

## 7. Read-aloud pill (TTS player)

L215819-216107. Created from the toolbar/menu with the chosen voice.
- Position: fixed; `top = y + 20` (below) / `y − 60` (above); `left = x − 75.5` (below) / `x`. Card: border 1 px `grey-line1-normal`, bg `grey-layer2-normal`, radius 12, `shadow-black-middle`, fade-in; inner row height **38**, `ps 8 / pe 4`, `py 4`.
- Left to right: **voice avatar button** (32 px; a 20 px lottie equalizer badge hangs off the bottom-right while playing, red error glyph on error) opening the voice list (sample buttons per voice, picking one restarts from the top); **play/pause/replay/retry** 32 px button (spinner while loading; margins `ms 8 me 4`); **speed** text button `1.0x` opening 2.0 · 1.75 · 1.5 · 1.25 · 1.0 · 0.75 · 0.5 · 0.25 (persisted `lastPlaySpeed`, default "1.0"; applies live); 1 × 16 divider; **× close** 26 px (`text-primary-4`, hover red).
- A **drag handle** (20 × 26, radius 6, grabber icon) fades in on hover on the *outside left* edge (`start −28 px`); drag clamps with margins 20/20/10/10 and a 0.2 s settle. [V L215997-216003, 215876-215884]
- Reading **highlights the sentence and word in the page** (CSS paint-worklet rounded rects, radius 4 default) via sentence/word callbacks; surrounding block text (innerText of the common ancestor) is passed as context for better prosody. The selection is cleared when playback starts. [V L215946-215973; assets/highlight-painter.js]
- Closes on: × ; outside click only when status is `end` or `error` (100 ms ignore window); `beforeunload`; replay of another voice. Errors (quota, character limit — "AI Read Aloud has a N-character limit…" — login) open an upgrade modal with a "switch to free voice" action.
- Scene `web_page`, scene id = `origin+pathname`; volume 1.

---

## 8. Other in-page surfaces

### 8.1 Input-box "dot" writing assistant (`quick-action-compose-trigger`) [V L179610-179765, css]
- Appears inside **textareas and contenteditables** (not `<input>`, not Google Search/Docs/Gmail, not inside `[data-ext-inject=no]`) at least **20 px high and 70 px wide**; mounted as a `sider-quick-compose-btn` custom element inside the field's parent and overlaid by an absolutely positioned box that tracks the field's rect (resize observer, window resize, 150 ms debounce).
- Visual: an **8 px brand-coloured dot** at the bottom-right inset 1 px (when the field is < 40 px high: vertically centered, `end 8px`, scaled .75). After **600 ms of hover** it expands to a pill (`px 8 py 4`, radius full, 1 px `grey-line2-normal`, bg `grey-layer2-normal`) holding **[× disable dropdown | 1 × 12 divider]** and the **16 px logo** (the dot's circle grows 8→16 and the icon fades in, 200 ms). It collapses 50 ms after the pointer leaves (unless the dropdown is open). The logo tooltip shows the shortcut (delay .15 s).
- Click → composer in write mode (auto-selects the field's whole text, shows the prompt list; opens with `showDefaultPrompt`). The ✕ dropdown offers site/global (keys `quickActionInputIconDisabledHost` / `quickActionInputIconEnable`).
- Settings: Options > "For input boxes" card: "Show dot icon in an input box to enhance writing". [V i18n `optionPage.webAsstInputBox*`]

### 8.2 Input translate (triple-tap) [V L430112-430355]
- Off by default (`inputTranslationEnable=false`), only when logged in; excluded on Notion/Google Docs and `[data-ext-input-trans=no]` and `inputTranslationDisabledHost`.
- Trigger: **3 consecutive identical `keyup` events of the trigger key, each ≤ 250 ms after the previous** (IME composition ignored). Default trigger key **Space**; full-width punctuation twins are matched for `, . ; : /`.
- Takes the field's text, **requires it to end with the typed trigger repeats**, strips them; skips if detected language already equals the target; target = `inputTranslationTargetLang` or (UI is English ? Spanish : English). Prompt = the server `translate` template with `${content}`/`${lang}`; model = module `inputTranslation` (default `sider`; folded/think models are swapped for the nearest level 1–2 model).
- Feedback: a **scan-light shimmer** (90° gradient transparent → rgba(114,118,139, .32 or .16 on dark text) → transparent, 1.5 s linear loop, skewed −20°) over a transparent overlay that mirrors the field's rect, padding, border radius; the page selection highlight is temporarily made transparent. Result is written back by select-all-in-field + insert (so the browser's own **Ctrl+Z undo** restores the original; the options text says "undo with {{key}}").
- Errors surface in a modal (top frame) or by message to the top frame when inside an iframe.

### 8.3 Image hover tools [V L429540-430104]
- **Qualifying image**: `<img>` fully loaded, `currentSrc` set, rendered ≥ **150 × 150** and natural ≥ **150 × 150** and not (both natural sides < 300), visible (opacity/visibility), not inside `[data-ext-inject=no]`. Per-site adapters exist (Instagram, X/Twitter overlay layouts). Disabled on Figma file pages and Sider's own creator page; disabled via `enableWebAssistantImage` / `webAssistantImageDisabledHost`.
- Appears on `mouseover`/`mousemove` (capture, passive) over a qualifying image; the pill is anchored to the first image corner (order **top-left → top-right → bottom-left → bottom-right**) whose 16 px-inset point is actually hit-tested to the image (so overlays don't hide it); placement is kept while moving within the same image. Tracks scroll/resize/layout shift via observers.
- **Pill**: min 32 × 32, radius 8, `px 9`, gap 9, backdrop blur 15, white text on `text-black-2` translucent fill, 14 px logo (greyscale/brightened) + label **"AI Tools"**. Collapsed to the logo; **expands on hover with a 150 ms grid-column transition (ease-in-out)**, expansion has 150 ms *delay on leave*, 0 on enter. A 14 px grey circular **×** (`#8B8F91`) appears at the top-right (−7,−7) after 150 ms hover and opens the site/global dropdown.
- **Menu** (hover popover below, dark glass: radius 8, padding 4, gap 4, blur 15, 1 px `#FFFFFF26` border, rows 32 high, radius 4, `px 8`, hover fill `rgba(255,255,255,.10)`): **Chat with Image**, **Extract Text**, **Image Tools ▸** (hover sub-menu to the right: **Background Remover, Text Remover, Inpaint, Photo Eraser, Background Changer, Image Upscaler**; rows greyed `#FFFFFF59` when the image violates the tool limits: inpaint ≤ 16 777 216 px, replace-background and remove-background ≤ 26 214 400 px, remove-text ≤ 16 777 216 px, upscale needs `w·h·4 ≤ 2048²` and `w·h·16 ≥ 512²`), **Save to Wisebase** (spinner then toast with "View"). Login required for all (a login modal opens).
- Same eight ops exist in the Chrome right-click menu (8.9).

### 8.4 Highlights on page (Wisebase) [V L432040-432215]
- "Highlight" (toolbar/menu/context menu) paints the selection permanently (CSS paint-worklet rounded rects) and stores it against the page URL; a MutationObserver (debounced **1 s**) re-anchors; highlights re-apply on `visibilitychange`.
- Hovering/clicking an existing highlight shows a **mini toolbar** at its location: bg `grey-layer1-white`, padding 2, radius 8, 0.3 s fade-in, shadow-black-middle: **[unhighlight icon 26 px] | [1 × 12 divider] [Wisebase ↗ button h 26]**.
- Also: "save page" via context menu/FAB, page-state sync with the sidepanel.

### 8.5 FAB / sidebar opener [V L419137-419310, css `.chatgpt-quick-query-float`]
- Pill stuck to the right (or left) viewport edge, `bottom: 30 px`, `z-max`; slides in **0.3 s ease** after a 0.2 s delay (translate from off-screen); padding 8/10 (hover 8/14, `0.3 s`), radius 999 on the screen-edge-facing corners only, logo 20 px, soft 4-layer shadow; at hover a 16 px **× close** (glass fill, blur) appears at the bottom-left (bottom-right when on the left side) with the site/global dropdown (keys `sidebarFab`, `sidebarFabDisabledHost`).
- Click (if moved ≤ 10 px) toggles the sidebar. **Drag** is **vertical only** (never above its 10 px top margin; offset ≤ 0), horizontal move decides the side at release (centre of viewport) → saves `sideBtnOffset` and `sidebarLocation`; `dragging` state turns it into a full circle with padding 8 and a move cursor.
- Re-clamped on resize/focus (if the stored offset exceeds the viewport it is pulled to `−innerHeight + 66`). Visibility is driven by a parent `visible` prop (hidden e.g. in fullscreen YouTube) [I]. When logged in it also shows a hover popover of page tools (page translate, save page, YouTube summary) [I].
- Selected text can auto-fill the sidebar input (`showSelectedTextInSidebarEnable`, "Auto-quote selected text in input box"), with a transient indicator for 3 s. [V L419364-419378]

### 8.6 Link preview (drag a link) [V L430363-431300]
Dragging a link (`dragstart`) opens a floating preview window with a blurred scrim (blur 6 px, `#6C708533`, 400 ms fade). Min size **400 × 476**, user-resizable by edges/corners, draggable, "open in new tab", collapsible "summary" sheet with auto-summarize (`linkPreviewAutoSummrize`, default on) and a bottom sheet that can minimize. Disable: `enableLinkPreview`. A first-use guide video explains it.

### 8.7 OCR / screenshot capture
- **Crop overlay** (`sider-crop-area-mask`): full-viewport fixed layer at z-max, **50 % black scrim with a transparent hole**, hole outlined by a **6 px dashed (8,8) brand stroke**, custom cross cursor image (hotspot 15,15). Drag defines the rect (any drag direction), pointer-up emits rect in device pixels (zoom-corrected via `visualViewport`) to the background which captures the visible tab and crops (a worker, `crop.worker.js`). Entry: sidepanel/OCR panel buttons; a video-capture helper answers with the first visible `<video>` ≥ 200 × 200 that is fully inside the viewport. [V L216353-216493]
- **Screenshot annotate** layer (open/done/cancel events): rectangle, arrow and text tools, handles with 4 px min size, hit tolerance 8, default stroke `#FF4D4F` (alt `#18c964`), arrow head 20/10, text 24 px min width, output JPEG quality **0.85**, max 1024 px on the long side. [V L216499-216520; detail U]
- OCR result panel: text/number/equation extraction with an "AI OCR" fallback ("AI OCR can make mistakes"), empty state "No text recognized" / "Sorry, I can't find text in this image." [V i18n]

### 8.8 Page and video entry points (in-page widgets)
- **YouTube** (`youtube.com/watch`, embeds): summary card injected in the page's secondary column: *Summary* tab (preview: cached text + collapsed key moments with timestamps and a fade-out gradient, button **"Make a Full Summary"**; unsummarized: **"Summarize Video"** full-width 36 px button), *Subtitles* tab (bilingual subtitles, language target, expand-all), highlights / **Watch Highlights** narrated playback, share-to-comment, playback speed. Subtitle fetch uses innertube; fallback transcription costs credits ("1 Advanced Credit/10 min"). Controlled by `enableWebAssistantVideo`, `enableBilingualSubtitle`. [V i18n `webEnhance.*`, L426600-426710; layout detail U]
- **Q&A sites** (StackOverflow, StackExchange, Quora, Zhihu): an **Answer** button (`webEnhance.askQuestionBtn`) (`enableWebAssistantQA`). [V]
- **Code blocks** (GitHub etc.): an **Explain code** button (`enableWebAssistantCode`) that runs the server `explain_codes` prompt. [V L429074 area, L9585900 raw]
- **Gmail**: "AI Reply" button + translate-email + reply ideas, tone/length/role pickers (`enableWebAssistantEmail`). [V i18n `emailEnhance.*`]
- **ChatGPT / Google Translate**: "Compare with" injection (`optionPage.webAsstAISites*`, `webAsstTranslationSites*`). **Meetings**: quick-record panel on Meet/Teams.
- **Search pages** (~200 engines): AI answer card in the SERP right column. **Page translation**: bilingual/original/underline/weaken display styles, `Alt+A`.
- **Agent activity** glow border + "agent is operating" indicators on tabs the agent drives (`sider-agent-glow-border`).

### 8.9 Browser context menus (Chrome `contextMenus`) [V background L124376-124421]
- Action icon: "Open Full Page Chat".
- Page/link: **Sider ▸ Open Full Page Chat · Summarize the page · Translate to {lang} · Save the page to wisebase**.
- Selection: **Sider ▸ Chat with selected text · Highlight selected text**.
- Image: **AI Image Tools ▸ Chat with Image · Extract Text · Remove Background · Remove Text · Photo Eraser · Inpaint · Replace Background · Upscale**.
Titles are re-localized into the stored UI language at runtime. All but "Open Full Page Chat" require login.

### 8.10 Keyboard shortcuts (defaults) [V all-frames L17202-17209, manifest]
| action | default | setting | notes |
|---|---|---|---|
| Open quick ask (composer) | **Ctrl/Cmd + J** | `translatorShortcut` | enabled; toggles; tooltip on the mark button |
| Translate page | **Alt + A** | `pageTranslateShortcut` | enabled |
| Open sidebar | Ctrl/Cmd + P (**disabled**); options template shows Ctrl+Shift+O | `sidebarShortcut` | |
| Start a new chat | Ctrl/Cmd + Shift + O | `openNewChatShortcut` | enabled |
| Record tab | **Alt + Shift + R** | manifest command `Record-Tab` | browser-level |
| Close sidebar | **Esc** | — | skipped while a combobox is open |
| Send message | Enter (or Ctrl+Enter) | `submitShortcut` | |
Validation: must include Cmd/Ctrl, Shift or Alt (or be a lone F-key); collision with another Sider shortcut → "Already in use, try another"; each row has a clear and a restore-default button. A page can set `data-preventsidershortcut` to opt out.

---

## 9. Settings

### 9.1 Storage keys relevant to the in-page surfaces (all `chrome.storage.local`)
Template defaults come from `L72295-72353` (data dump in `settings-keys-defaults.txt`); effective call-site defaults in brackets.

| key | default | meaning |
|---|---|---|
| `quickActionEnable` | true | master; if false the code resets it to true and turns both mode flags off |
| `quickActionSelectionEnable` | true | selection toolbar, **read** mode |
| `quickActionInputSelectionEnable` | true | selection toolbar, **write** mode |
| `quickActionDispalyModifier` (sic) | `""` | `""` = show on select; `Alt`/`Ctrl`/`Shift` = show when held |
| `quickActionDispalyModifierLocal` | first option | remembered modifier for the radio |
| `quickActionPinnedReading` | `[]` → seeded `copy, highlight, explain_this` | pinned toolbar items (ordered) |
| `quickActionPinnedWriting` | `[]` → seeded `copy, improve_writing` | |
| `quickActionPinned` | false | answer window pinned (no outside-click close) |
| `quickActionInputIconEnable` | true | input dot global |
| `quickActionInputIconDisabledHost` | `{}` | input dot per-host map |
| `translatorHostConfig` | `{}` (+ example) | per-host `{favicon, enable:false, timestamp}` for the **selection toolbar**; deletion = enabled |
| `translatorShortcut` | Ctrl/Cmd+J | ask composer shortcut object `{key,keyCode,metaKey,ctrlKey,altKey,shiftKey,disabled}` |
| `translatorPinnedTemplates` | `[]` | legacy pinned templates |
| `readVisiblePromptKeys` / `writeVisiblePromptKeys` / `chatVisiblePromptKeys` | `[]` → computed | menu content/order per surface |
| `allPromptList` / `specialPromptList` | fetched | prompt catalogue (6 h) |
| `LRULanguages` | `[]` | recent translate targets (max 5, MRU first) |
| `LUChangeToneIndex` | 0 | remembered tone child |
| `outputLanguage` | `auto` | `auto` = UI language |
| `lastVoiceRole` | `""` (free "Robot") | read-aloud voice; `voiceRoleList` cached 7 days |
| `lastPlaySpeed` | `"1.0"` | read-aloud speed |
| `quickAction:provider:siderApi` | `{model:"sider"}` | toolbar/composer/answer model (per module) |
| `provider` | `siderApi` | `siderApi` \| `chatgpt` \| `gpt3` (BYO key) |
| `__QUICK_ACTION_PANEL_WIDTH__` / `_HEIGHT__` | 0 → 450 / auto | persisted window size |
| `__FlagTmpDisalbeSelectionFunc__` | false | transient, set during input-translate write-back |
| `inputTranslationEnable` | **false** | input translate |
| `inputTranslationTriggerKey` | `" "` | |
| `inputTranslationTargetLang` | `""` | → en/es |
| `inputTranslationDisabledHost` | `{}` | |
| `enableWebAssistantImage` | true | image pill; `webAssistantImageDisabledHost` `{}` |
| `enableWebAssistantVideo` / `enableBilingualSubtitle` / `enableWebAssistantQA` / `enableWebAssistantEmail` / `enableWebAssistantCode` / `enableWebAssistantArticle` | true | |
| `enableLinkPreview` / `linkPreviewAutoSummrize` | true / true | |
| `sidebarFab` / `sidebarFabDisabledHost` / `selectionSidebarFab` | true / `{}` / true | FAB; `selectionSidebarFab` has no reader found [U] |
| `sideBtnOffset` / `sidebarLocation` | 0 / `right` | FAB position |
| `sidebarDisplayOption` | `overlay` (`expand`) | |
| `sidebarOnStartup` | `new` (`auto` = resume within 10 min, `last`) | |
| `showSelectedTextInSidebarEnable` | true | auto-quote selection into sidebar input |
| `submitShortcut` | `Enter` | |
| `theme` | light/dark/auto | |
| `language` | UI language (53 locales) | prompts re-fetched on change |

### 9.2 Options page layout for these surfaces (`options.html`; section names are [I], card contents [V])
- **Quick-action card** ("Context menu"): intro "The context menu provides quick actions for selected text on a webpage (reading) or in an input box (writing)." Two **cards (352 px preview image + 64 px footer with label and toggle)**: *Reading* (`quickActionSelectionEnable`) and *Writing* (`quickActionInputSelectionEnable`). Below (only if either is on): card "Show context menu" with a radio group — **"when text is selected"** / **"when text is selected and [Alt ▾] is pressed"** (select: ⌥ Option|Alt, ⌘ Cmd|^ Ctrl, ⇧ Shift) — then a row **"Manage prompts for reading"** (→ `/options.html?section=prompt#read|write`), then the **Disabled sites** list (add a site; "No sites added"; "Invalid URL" validation) bound to `translatorHostConfig`. [V L88282-88481]
- **Input box card**: toggle `quickActionInputIconEnable` + "Disabled on sites" (`quickActionInputIconDisabledHost`). [V L90553-90575]
- **Web assistants**: per-surface cards with illustration + toggle: For YouTube / For search / For code / For images / For Q&A / For email / For input box / For link previews / For meetings / Compare models on ChatGPT / Compare models on Google translate. [V i18n `optionPage.webAsst*`]
- **Sidebar**: "Always show Sider icon on page" (+ "can be dragged"), "Auto-quote selected text in input box", location, display mode (Overlay/Expanding), "When opening the sidebar" (auto/last/new). 
- **Keyboard shortcuts** card: Send message, Launch sidebar, Start new chat, **Open quick ask**, Translate page (shortcut recorder rows).
- Input-translate card: switch, trigger key, model, target, "Never translate on these sites".
- TTS: default voice and default speed (`optionPage.defaultVoice/defaultSpeed`).

---

## 10. Interaction timing summary
| what | value |
|---|---|
| toolbar after mouse-up | 0 ms (timeout 0) |
| toolbar after keyboard selection | 100 ms debounce |
| toolbar/composer/window/TTS fade-in | 300 ms ease-in-out |
| outside-click grace after mount | 100 ms |
| modifier-gated + Ctrl/Cmd | 250 ms wait, cancelled by c/v/x |
| Esc-after-stop guard (window) | 1000 ms |
| size persist debounce | 150 ms |
| drag settle | 200 ms |
| quote expand | 300 ms height, 700 ms text cross-fade |
| input-dot expand / collapse | 600 ms hover / 50 ms leave; 200 ms visual |
| image pill expand | 150 ms (enter 0 delay, leave 150 delay) |
| FAB slide-in | 300 ms ease, 200 ms delay |
| input-translate key window | 250 ms between 3 identical key-ups |
| prompt-filter debounce | 100 ms |
| selection own-UI click suppression | 300 ms |
| highlight re-anchor | 1000 ms debounce |
| prompt list refresh | 6 h; voice list 7 d |
| pin/switch tooltips | 500 ms |

---

## 11. Reconciliation with the 72-feature study (re-mapped to today's homes)

Reference: `evidence/sider-study-2026-11-18/sider__ryoku-features-and-recommendations.md` (verdicts there were relative to the old Sight/Rashin; they are re-homed here).

Homes: **OH** = Oni Helper (system-wide shell surface, the redesigned Oni Actions: toolbar, composer, answer window, read-aloud, image/review, field assist); **RY** = Ryoni app (chat, Inbox, Work, Bots, Oni, Settings, Index/Memory/Learning); **KU** = Kura; **GT** = the Gate; **BOT** = bots (schedules, runs, dream); **DR** = dictation/recorder; **RS** = ryoshot (+ Beautify); **BX** = Ryoku browser extension (exists as a theme extension with a native-messaging host; the natural seam for DOM-level browser support); **—** = skip.

| # | Feature | Old | OH | RY | other | note |
|---|---|---|---|---|---|---|
| 1 | Screenshot into chat | COVERED | **yes** | attach | RS | tap → ryoshot analyze already exists |
| 2 | OCR + equations | BUILD | **yes** (Read text; add equation) | | RS | AI fallback via harness |
| 3 | Math solver | BUILD | **yes** (Solve on image) | Memory/Index | | no separate bank |
| 4 | Chat with/describe image, quote to re-ask | ADAPT | **yes** (describe/ask/count exist) | chat attach | | |
| 5 | Image tools (erase, inpaint, bg, upscale) | BUILD | entry only ("Edit in ryoshot") | | **RS** Beautify + GT image models | |
| 6 | Translate text in image | ADAPT | **yes** | | RS overlay | text-only default |
| 7 | Selection quick-actions + tones | BUILD | **core** | | GT model | the toolbar/menu/pins |
| 8 | Persistent highlights | ADAPT | "Keep excerpt" | **Index/Memory** | BX paints in pages | system-wide painting impossible |
| 9 | Context menu | COVERED | = toolbar | | BX context menus | |
| 10 | Auto-quote selection | COVERED | **yes** (composer quote) | "Send to Ryoni" | | |
| 11 | Per-site disable | ADAPT | **yes** (per-app + per-site) | Settings page | BX site rules | |
| 12 | Summarize page | COVERED | **yes** (window/page) | chat | BX reader text | |
| 13 | Deep-read tools | BUILD | **yes** (analysis menu group) | | | |
| 14 | Gamify/quiz | BUILD opt | | **Learning** (opt-in) | | off by default |
| 15 | Link drag preview | SKIP | — | | BX later | |
| 16 | Full-page translation | ADAPT | — | | **BX** | window-level plate only later |
| 17 | Selection translate + dictionary | BUILD | **core** | | | dictionary card rule 4.5 |
| 18 | Input translate (3×key) | BUILD | **yes** (field assist; uses `oni.replace`) | | DR seam | undo = replace-undo |
| 19 | Translation prefs | BUILD | **yes** | Settings | | LRU 5 |
| 20 | Compare with | SKIP | — | | | |
| 21 | Compose panel | ADAPT | write-mode actions | **Skills** | | |
| 22 | Grammar | ADAPT | **yes** (exists) | | | |
| 23 | Input-box dot | ADAPT later | opt-in affordance | | **BX** (DOM), AT-SPI later | |
| 24 | Gmail reply | SKIP | — | | BOT/BX later | |
| 25 | SERP card | SKIP | — | | | |
| 26 | Search agent progress | ADAPT | step line in window | **chat** | | |
| 27 | Web access toggle | COVERED | | chat tool toggle | Oni browser | |
| 28 | Deep Research | BUILD | "Research this" entry | | **BOT (dream)** | |
| 29 | Multi-model compare | BUILD | model chip + "Compare with" | **chat columns** | GT | |
| 30 | Model catalog + think | COVERED | chip groups Best value/Advanced/… | | **GT** | groups from class |
| 31 | Access modes / BYO | COVERED | | Harnesses | **GT + KU** | |
| 32 | GPTs | SKIP | — | | | |
| 33 | History | ADAPT | page pager (in-memory) | **chat list** | | |
| 34 | Share chat | ADAPT | copy / card | **share** | | |
| 35 | Hand-offs | COVERED | **"Continue in Ryoni"** | chat | | |
| 36 | Dictation | COVERED | composer mic | | **DR** | |
| 37 | Read aloud | BUILD | **yes** (pill) | | local TTS daemon (new) | |
| 38 | Custom instructions | COVERED/ADAPT | | Memory/Settings | | |
| 39 | Prompt manager | ADAPT | **menu rows + pin** | **Skills** | | |
| 40 | Browser automation | ADAPT later | | Inbox approvals | Oni browser, KU | |
| 41 | Scheduled tasks | BUILD | | | **BOT** | |
| 42 | Steer/follow-up | BUILD | | **chat** | | |
| 43 | MCP | COVERED/ADAPT | | Settings | **KU** | |
| 44 | Connectors | ADAPT later | | | KU | |
| 45 | OpenClaw/channels | SKIP | — | | BOT channels later | |
| 46 | Own plan for agent | COVERED | | Harnesses | GT (codexpass) | |
| 47 | Snapshots/disk | ADAPT | | **Work** | Shield | |
| 48 | Agent tool surface | COVERED | | | harnesses | |
| 49 | Site edits | SKIP | — | | | |
| 50 | Script gallery | COVERED | | | RyoStore | |
| 51 | Codex OAuth | COVERED | | | GT | |
| 52 | Artifacts repair loop | BUILD | | **chat/Work** | | |
| 53 | Mind maps | ADAPT | | artifact | | |
| 54 | Slides | ADAPT later | | skill | | |
| 55 | Data analysis | COVERED/ADAPT | "Analyze this file" entry | chat | Shield | |
| 56 | Image generation | ADAPT | | chat | GT | |
| 57 | Video gen | SKIP | — | | | |
| 58 | Music gen | SKIP | — | | | |
| 59 | REC note | COVERED/ADAPT | | | **DR** | |
| 60 | Notes + transcript minutes | BUILD | | chat | **DR** | |
| 61 | Audio file → text | BUILD | | chat attach | DR | |
| 62 | YouTube summary | ADAPT | video URL entry | chat | BX | |
| 63 | Bilingual subtitles | SKIP | — | | | |
| 64 | Watch highlights | ADAPT later | | | read aloud | |
| 65 | Playback speed | COVERED | | | Ryotunes | |
| 66 | Wisebase | BUILD | "Save to Ryoni" | **Index/Memory** | | |
| 67 | Roast & Boast | SKIP | — | | | |
| 68 | Quick-record on meetings | COVERED | | | DR | |
| 69 | Sidebar UX | COVERED | **FAB equivalent** (summon) | window | | |
| 70 | Settings | ADAPT | | Hub/Ryoni Settings | | |
| 71 | REPL sandbox | BUILD ref | | | Shield | |
| 72 | DNR iframe | SKIP | — | | | |

**Belongs to the system-wide Oni Helper:** 1, 2, 3, 4, 6, 7, 10, 11, 12, 13, 17, 18, 19, 22, 35, 36 (mic), 37, 39 (menu side), plus selection/composer/answer window/read-aloud/pins (the Sider "context menu" family), and *entry points* for 5, 8, 21, 23, 26, 28, 29, 55, 62, 66.
**Ryoni-only:** 14, 24 (if ever), 27, 33, 34 (full), 38, 40, 42, 43, 44, 47, 52–56, 61, 70, plus the full chat/History/Skills/Index/Memory/Learning places.
**Elsewhere:** 5 → ryoshot Beautify; 41 → bots; 28 → bots (dream); 31/30/29(routing)/51 → the Gate; 31/43/44 (secrets) → Kura; 59/60/61/36 → dictation/recorder; 16/23/9(page menus)/62 → Ryoku browser extension (DOM data) when "browsers first-class" is built; 71 → Shield.

---

## 12. Mapping to the Oni Helper redesign [P — proposals, not Sider facts]

### 12.1 What Sider gets right and should become *interaction rules* (not looks)
1. **Three tiers that unfold from the same anchor**: pill (≤ 6 controls) → list/composer → answer window, each growing from the previous one's position. Everything anchored to the *pointer-up point*, 15 px off, flipping above only when the gesture went up-left.
2. **Pinned shortcuts + full menu**: 3 pins in the pill, the rest in one menu; the *pin icon lives on each row*, appears on hover, never removes the last pin; read and write contexts keep separate pin sets with seeded defaults.
3. **The pill's last two controls are disable controls**: a divider then ×, with per-site and global choices; × turns the *danger colour only on hover*.
4. **Answer window pin = "don't dismiss on outside click"**, nothing more; Esc always works, with a 1 s guard after Stop so one Esc never both stops and closes.
5. **Insert/Replace/Copy trio in write context, Copy only in read context**, Enter = primary (Replace or Copy) with a visible ↵ chip.
6. **History as pages** (n/N pager) instead of a thread in the small window; the long thread belongs in the big app ("Continue in Ryoni").
7. **Persistent size, not position**; viewport clamp with margin; drag snaps back with 200 ms.
8. **Language list = MRU 5 then everything**, auto-flip when source = target; single words become a dictionary card.
9. **Read aloud as its own pill** with sample-able voices, live speed, sentence+word highlight (system-wide highlight needs a Wayland overlay; in-page highlight only via BX).
10. **Model chip in the footer of the menu**, grouped list (Best value / Advanced / Most intelligent / Other), per-module memory.

### 12.2 Where a *system-wide* helper must differ
- **Selection detection**: Sider has the DOM. System-wide, `oni.selection` (daemon, `ryoku/shell/ipc/oni_context.go`, `oni.go`) already reads the **focused accessible node over AT-SPI** (its selected text → `source: "selection"`, else the whole editable field → `source: "field"`, with a capture target for later Replace), refuses password fields, and falls back to the Wayland PRIMARY/clipboard (`wl-paste`, `source: "clipboard"`) when the user chooses "Use highlighted/copied text". The pointer comes from `Wm.locatePointer`. AT-SPI's text interface can also report a selection's extents for toolkits that implement it **[I, not checked]**, which would give a real anchor instead of the pointer. Auto-popping on every selection is hostile and costs wakeups; keep the **explicit summon** (triple-tap Alt, Super+Shift+O) as default and offer Sider's two other trigger modes as opt-in settings: *show on selection* and *show on selection + modifier*. Zero cost when off.
- **Reading vs writing mode**: Sider gets this from the DOM (`isContentEditable`). Oni gets it from AT-SPI states (focused + editable) and already distinguishes `source === "field"`; keep the read/write split with separate pins.
- **Placement**: use the same 15 px/above-left rule against the compositor-reported pointer position (`Wm.locatePointer`); keep current `placement.js` gap of 12 only if the Lithic grammar wants it, otherwise adopt 15.
- **Browsers (first class)**: PRIMARY selection works in Chromium/Firefox on Wayland but cannot give selection rect, field geometry, page URL, readable page text, image src, or the highlight canvas. The existing `ryoku/browser` WebExtension (content script + native-messaging host `ryoku_theme`) is the seam: add a second native host or extend the daemon bridge so the content script can send `{selection, rect, mode(read|write), url, title, contextText}` and receive `{insert, highlight, readAloudSentenceRange}`; per-site disable lists then live in one place (shell settings) and sync to the extension. **[I]**
- **No account/login/quota branches**: delete every "Log in required / upgrade / credits" path; model groups come from the Gate (by class); Kura holds credentials; approvals flow through the Inbox.
- **Ownership**: the answer window is a *view of an onid ask* (the harness chosen "Use this harness for Oni"); "Continue in Ryoni" creates/opens a Ryoni chat seeded with Q/A; "Save to Ryoni" writes to Index/Memory.

### 12.3 Gap list vs today's Oni Actions (OniActions.qml, 466 lines)
Today: one panel, plaque rows Translate / Rewrite / Fix grammar / Continue writing / Use highlighted text / Use copied text; image review (Describe, Read text, Count, Ask); result (Replace/Insert, Copy result, Retry); no pins, no composer, no model chip, no pages, no read aloud, no dictionary card, no tones, no summarize/explain, no prompt menu, no persistent size, no disable controls, no drag, no pin. The Sider spec above defines each missing piece. Today's strengths to keep: image review gating ("anything covering it is included"), field Replace/Insert via `oni.replace`, selection provenance messages, focus ring order, per-state controls.

### 12.4 Items to decide before building [open]
1. Auto-on-selection default (recommend off).
2. Where TTS comes from (no engine in the stack; dictation is STT). A local TTS daemon would be new and must be zero-cost at rest.
3. Whether highlights are in scope outside the browser (recommend: browser only via BX, plus "Keep excerpt" into Index everywhere).
4. Model chip scope: Gate classes only, or also harness-native models.
5. Prompt catalogue: Sider's is server-side; Oni needs a local, editable list (Skills) with keys, `usedIn` (read/write), children (language, tone), and the `${content}`/`${lang}` variable rule + triple-quote fallback.

---

## 13. Unverifiable or not read (honest limits)
- Server-driven data: the exact prompt list names/order (menu rows beyond the screenshot), tone names, voice list, model list/cost labels, quota rules, error-class → colour map (`UUo`), error message wording per code. [U]
- antd default tooltip/popup delays and flip behaviour (library defaults). [U]
- Whether the toolbar can be reached by Tab, and focus handling after open (only the window grabs focus; no toolbar focus code found). [I]
- Exact YouTube card geometry/injection point, SERP card, Gmail button position, page-translation display styles — only strings/structure sampled. [U]
- `selectionSidebarFab` has no reader in the content script (likely dead/legacy). [U]
- Screenshot-annotate toolbar layout beyond constants. [U]
- Behaviour when the toolbar is shown and the page scrolls: toolbar scrolls with the page (document-space absolute), window/pill do not. [I from L216296 vs L216266]
- Nothing was run; all timings are source constants, not measured frame times.

## 14. Evidence index (`evidence/sider-5.35.11/`)
- `en-i18n-flat.txt` — all 2 976 English UI strings of `i18n/en.json` flattened (`key<TAB>value`).
- `i18n-in-page-surface-subset.txt` — the subset used by the surfaces above.
- `css-tokens-light-dark.txt` — 119 `--sds-*` design tokens, light and dark.
- `css-extracts.txt` — z-index, shadow, animations, radii, FAB/dot/model-chip/container rules.
- `settings-keys-defaults.txt` — template defaults object (data literals).
- `constants.tsv` — every constant in this spec with its source line (formatted-bundle line numbers).
- `NOTES.md` — how to reproduce the formatted bundles and where each surface lives.

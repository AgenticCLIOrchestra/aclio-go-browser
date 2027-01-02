# aclio-go-browser

Browser automation for [aclio-go](https://github.com/AgenticCLIOrchestra/aclio-go): an agentic CLI (Claude Code, Codex or opencode) decides what to do on a web page, and your Go program does it.

The agent never touches the browser or the network, and it can read nothing outside its own working directory. Each turn it is shown the page (a screenshot and the DOM, or a screen-reader view of the focused element) and answers with **structured output**: a list of actions such as `click`, `type` or `goTo`. This library checks every action against what the agent was allowed to do, performs the ones that pass, and reports the outcome back next turn. Anything the agent can affect goes through an action you chose to offer.

```
go get github.com/agenticcliorchestra/aclio-go-browser
```

> **Status: early, pre-1.0.** The API may still move between minor versions.

## Quick start

```go
// Once, before the first run: download the Playwright driver and Chromium.
if err := browserinstall.Ensure(browserinstall.Opts{}); err != nil { … }

res, err := browser.Run(browser.Request{
    Task:      "Find the price of the cheapest plan and tell me what it includes",
    StartURLs: []string{"https://example.com/pricing"},
    Agent:     aclio.Request{Provider: aclio.Claude},
})
// res.Completed, res.Answer, res.Turns, res.CostUSD, res.Dirs (where the files are)
```

`Run` opens the browser, lets the agent work turn by turn until it reports the task done, and closes the browser. You never handle the browser yourself. When you want to, every layer below `Run` is public too (see [Running it yourself](#running-it-yourself)).

## Packages

| Package          | What it gives you                                                                                                                                                        |
|------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `browser` (root) | `Run` (one call does a whole task), `Loop` and `Perform` (the same loop on a browser you manage), `Options`, `ResolveDirs`                                               |
| `session`        | One live browser: `Open` / `Close`, `Perform`, `Snapshot`, `Tabs`, `Focused`, `Navigate`. The only package that talks to Playwright                                      |
| `agent`          | The agent's side of each turn: `Initial` / `Subsequent`, our prompt templates, the response schema, examples                                                             |
| `action`         | Every action an agent may request, as a `{type, data}` union; the JSON schema for any mix of them; `Validate`                                                            |
| `preset`         | Agent personas: which actions are offered, how elements may be targeted, what page state is perceived and how it is described. Built-ins plus a public type for your own |
| `engine`         | The `Browser` enum (`Chromium`, `Firefox`), re-exported from the root                                                                                                    |
| `browserinstall` | Opt-in `Ensure` that downloads the Playwright driver and the browsers you ask for, if they're missing                                                                    |

## Running a task

```go
type Request struct {
    Task             string         // required
    StartURLs        []string       // one tab each, first active; empty: a blank tab
    Preset           *preset.Preset // nil: preset.Default()
    Agent            aclio.Request  // Provider (required), Model, Name, Stream, LogWriter, Stderr, …
    InitialPrompt    *string        // nil: agent.DefaultInitialPrompt
    SubsequentPrompt *string        // nil: agent.DefaultSubsequentPrompt
    MaxTurns         int            // 0: DefaultMaxTurns (50); in ModeMCP, its acts
    Mode             Mode           // ModeTurns (the zero value) or ModeMCP, see MCP mode
    MCPPrompt        *string        // ModeMCP's prompt; nil: agent.DefaultMCPPrompt
    Options          Options
}
```

- **The request is checked before anything happens.** A bad request creates no directory and launches no browser.
- **`Agent`** is an ordinary aclio-go request. You choose the provider, model, run name, streaming, log writer and the CLI's stderr; this library sets the working directory, the prompt, the schema and the session the task runs on, and **always** sets the agent's tools (see [agent](#agent)). Debug dumps go to `{WorkingDir}/debug` unless you set `ClaudeOpts.TempDir` / `CodexOpts.TempDir` / `OpencodeOpts.TempDir`.
- **Each turn**, every action the agent returns goes through `preset.Check`. The first one the preset doesn't allow is refused (reported back as `refused: <reason>`) and the batch stops there, just as it stops at the first action that fails while running.
- **One session per task.** `Run` and `Loop` open one aclio-go session for the whole task (`agent.StartSession`) and run every turn on it. With Claude, one `claude` process serves every turn, instead of a new process resuming the conversation each turn; if it dies, aclio-go resumes the conversation in a new one. With Codex and opencode, each turn is still a run resuming the previous thread (session).
- **The response schema is in the provider's dialect** (`aclio.SchemaDialect`). Claude gets a `{type, data}` action whose `data` merges every allowed payload's fields, all optional. Codex's `--output-schema` is OpenAI's strict structured output, which needs every property required: it gets the strict dialect, each action an `anyOf` variant of its own (`type` fixed to that action, `data` its payload alone), every field required and the optional ones nullable (`null` decodes as the field left out), and `actions` and `answer` nullable. opencode has no schema flag: it gets Claude's dialect, in the prompt, and aclio-go checks each reply against the schema itself, resuming the session with the errors until one is valid (`OpencodeOpts.StructuredRetries`, default 2 more tries). Turn mode works on all three.
- **`Result`** is filled in as far as the run got, even when an error comes back: `Completed`, `Answer`, `Turns`, `SessionID`, `Dirs`, and the cost and tokens summed over every turn. Reaching `MaxTurns` without finishing returns an error wrapping `browser.ErrTurnLimit`.

### MCP mode

`Mode: browser.ModeMCP` (opt-in; Claude, Codex or opencode) runs the task as **one** agent run with browser tools instead of turns. The tools are an MCP server that owns the browser: it opens the browser, the start URLs and the screen reader exactly as the turn loop does, and closes them when the run ends.

| Tool                   | What it does                                                                                                                                                                                        |
|------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `mcp__browser__observe` | The page state, as a turn shows it for the preset.                                                                                                                                                  |
| `mcp__browser__act`     | A batch of actions, in order (the preset's action schema, in Claude's dialect on every provider, each through `preset.Check`), answered with each action's outcome and the page state after them. A failed action stops the batch. |
| `mcp__browser__finish`  | Ends the task, with `answer` when it asked for information.                                                                                                                                         |

- **The same presets, checks and page state as turns**; only the agent's way of asking changes.
- **Claude**: besides the browser tools it may only Read and Grep its working directory, and the CLI loads no other MCP server (strict MCP config). `MCP_TIMEOUT` / `MCP_TOOL_TIMEOUT` give the browser 120 s to open and an act 900 s.
- **Codex**: the browser server is Codex's own (`CodexOpts.MCPServers`, passed as `-c mcp_servers.browser.…`), with only its three tools enabled and approved up front, and the same 120 s / 900 s timeouts. The run uses `--ignore-user-config`, so none of your own Codex MCP servers start, and a read-only sandbox, in which its shell can read files (the snapshots in its working directory, and anywhere else on the machine) but write none. Codex starts the server with a cleared environment, so the names of `Agent.Env`'s variables are passed on to it (`env_vars`), and of `DISPLAY`, `WAYLAND_DISPLAY`, `XAUTHORITY`, `XDG_RUNTIME_DIR`, `DBUS_SESSION_BUS_ADDRESS`, `PLAYWRIGHT_BROWSERS_PATH`, `PLAYWRIGHT_DRIVER_PATH`, `PLAYWRIGHT_NODEJS_PATH`, `PLAYWRIGHT_CLI_PATH` and `LD_LIBRARY_PATH` when they are set. Unlike Claude's, the server's configuration is on Codex's command line, so it shows in the process list: the preset's name, start URLs, directories and options. `--ignore-user-config` also skips your `config.toml`'s default model, reasoning effort, profiles and other settings: set `Agent.Model` when the model matters, and give the other settings you need (a custom `model_provider` and its `model_providers.<id>` entry, say) as `CodexOpts.Config`, which Codex takes as `-c key=value` overrides that apply all the same (only `model_provider`, `model_providers`, `model_reasoning_effort`, `model_reasoning_summary`, `model_verbosity`, `model_context_window`, `request_max_retries`, `stream_max_retries` and `stream_idle_timeout_ms` keys are accepted, any other is an error: the tools are fixed).
- **opencode**: the browser server is opencode's own (`OpencodeOpts.Config`'s `mcp`: a local server, with Code Mode off so the tools are offered directly, and the same 120 s / 900 s timeouts), its tools named `browser_observe`, `browser_act` and `browser_finish`. As in turns, the run's configuration (`OPENCODE_CONFIG_CONTENT`) allows the agent only its read and grep tools and the browser's, twice over: permissions deny every other tool, so opencode doesn't offer it, and policies, which no agent's rules or saved approvals lift, deny every other tool, MCP server and skill. The server inherits opencode's environment, `Agent.Env` included, so its configuration is in that environment, not on a command line or in opencode's configuration. Your global opencode configuration and any project's aren't loaded (see [agent](#agent)).
- **The server is your own executable**, started again by the CLI (`os.Executable()`), with the task's configuration in its environment. Call `browser.ServeMCPIfAsked(resolve)` first thing in `main`, and return when it reports `true`. `resolve` turns the preset's name back into the preset (nil: `browser.BuiltinPreset`), so a preset of your own must have a name `resolve` knows.
- **`Result`** is as for turns: `Turns` counts the acts, and the cost and tokens are the run's.

```go
func main() {
    if browser.ServeMCPIfAsked(nil) { // started as the MCP server: serve the browser tools, nothing else
        return
    }
    res, err := browser.Run(browser.Request{
        Mode:      browser.ModeMCP,
        Task:      "Find the price of the cheapest plan",
        StartURLs: []string{"https://example.com/pricing"},
        Agent:     aclio.Request{Provider: aclio.Claude}, // or aclio.Codex, aclio.Opencode
    })
    …
}
```

### Running it yourself

Each layer under `Run` is public, and the higher ones are built only from the lower ones:

| Layer                                             | Owns the browser?                          | Prompt                     |
|---------------------------------------------------|--------------------------------------------|----------------------------|
| `browser.Run(req)`                                | yes: opens and closes it                   | optional (ours by default) |
| `browser.Loop(b, req, dirs)`                      | no: you `session.Open` and `session.Close` | optional (ours by default) |
| `browser.Perform(b, preset, actions)`             | no                                         | none                       |
| `agent.Initial` / `agent.Subsequent`              | never touches a browser                    | **required**               |
| `session.Open` / `Perform` / `Snapshot` / `Close` | `Open` and `Close` do                      | none                       |

```go
dirs, _ := browser.ResolveDirs(opts)
b, err := session.Open(session.Opts{ /* VideoDir, ArtifactsDir, … */ })
if err != nil { … }
defer session.Close(b)

_ = session.Navigate(b, "https://example.com")
res, err := browser.Loop(b, req, dirs)
```

## session

One `*session.Browser` is one live browser: its own Playwright driver, browser, tabs and directories.

- **`Open(opts)`** launches Chromium or Firefox. With a `UserDataDir` it uses a persistent context; without one, a fresh context with no profile directory at all. Playwright's video recording is always on. Options are checked before anything launches, and anything half-started is shut down again on failure. With `Opts.ConsoleLog` / `Opts.NetworkLog` set it keeps a [console log](#console-log) / [network log](#network-log).
- **`Close(b)`** closes the context (which finishes the video), the browser and the driver. Closing twice is fine.
- **`Perform(b, actions)`** runs `action.Validate` on every action, performs them in order, and stops at the first failure. Failures come back in each action's `Reason`, not as an error, so they can go straight to the agent. After each action that touches the page it waits for the page's load event, then gives the page `session.ActionDelay` (default 150 ms, and at least two animation frames) before the screen readers announce what happened and the next action runs. Without the pause, keys sent back to back could arrive before the page reacted to the last one, e.g. a focus guard that passes focus on in the next frame, which a person never outpaces. `wait` gets no extra pause. Set `ActionDelay` to 0 to send actions back to back, or raise it for slow apps; it applies to every session. `javascript` returns its result as JSON.
- **`Snapshot(b, perception, dir)`** captures only what the preset perceives. A preset that perceives neither screenshot nor DOM (e.g. `Blind()`) writes no files at all.
- **`LogTurn(b, n)`** writes a turn marker to the console and network logs; it does nothing when there are none.
- **`StartAnnouncing(b, language)` / `TakeAnnouncements(b)`** record what the screen readers say as it happens (focus changes and live regions), and hand it over as `[]preset.Announcement`, each item marked with whether VoiceOver, NVDA or both spoke it (emptying the store); see [Screen reader announcement](#screen-reader-announcement). Chromium only.
- **`Tabs`, `Focused`, `Navigate`.** `Tabs` lists every open tab, the active one flagged: a tab the page opens itself during an action (a `target=_blank` link or form, `window.open()`) becomes the active one, as Chrome brings it to the front, unless Enter with Control (Command on a Mac) and without Shift or Alt opened it in the background; when the page closes it (`window.close()`), the tab that opened it is active again (see [Screen reader announcement](#screen-reader-announcement)). `Navigate` is for you (e.g. the start page), so unlike the agent's `goTo` it accepts any URL. `Focused` needs Chromium: the focused element's `role`, `name`, `nameSources`, `value`, `description`, states and properties and `context` (and, except `context`, its active descendant's) come from Chromium's own accessibility tree, the one a screen reader is given. `role` is the explicit role when valid and otherwise the implicit one (a `<button>` is `button`, a plain `<div>` `generic`). For the few elements Chromium gives one of its own internal roles instead of an ARIA one, the nearest ARIA role is reported: `textbox` for the date and time inputs, `button` for `<summary>` and the colour input, `math` for `<math>` ([HTML-AAM](https://www.w3.org/TR/html-aam-1.0/#el-math)), and `generic` for those with no corresponding ARIA role (`<video>`, `<audio>`, `<canvas>`, `<iframe>`, `<label>`, `<dl>`, `<legend>`, `<figcaption>`, `<ruby>`, …: every other element Chromium gives an internal role, `<math>` apart). `name` is the one accessible name a screen reader announces (`""` when there is none), and `nameSources` lists every source that had a value (`aria-labelledby`, `aria-label`, `labelfor`, `contents`, `title`, …) in precedence order, marking the outranked ones `superseded`. `value` is what a screen reader reads as the value: the text in a field (masked for a password), a drop-down's selected text, a slider's number; it is absent for checkboxes, radios, buttons and links. `description` is the accessible description a screen reader reads after the rest: the text of the `aria-describedby` targets (even hidden ones), else `aria-description`, else a `title` the name didn't already use. The states and properties (`preset.AXState`: `checked` as `"true"`, `"false"` or `"mixed"`, `pressed`, `selected`, `expanded`, `disabled`, `readOnly`, `required`, `invalid`, `level`, `hasPopup`, `multiselectable`, `orientation`, `valueMin` / `valueMax` / `valueText`, `autocomplete`, `keyShortcuts`, `roleDescription`, `modal`, `current` (`aria-current`: `page`, `step`, `location`, `date`, `time` or `true`), `sort` (a row or column header's `aria-sort`: `ascending`, `descending` or `other`), `placeholder` (when the name came from elsewhere), `errorMessage` (the `aria-errormessage` target's text, while invalid), `details` (each `aria-details` target's kind: `comment`, `doc-footnote` or `""`), `multiline`, `protected` (a password field), `visited` (a link to a page in the tab's history), `ignored` / `ignoredReasons`) are the same for native and ARIA markup and reflect what the user did. Chromium leaves `required` out for some controls (e.g. a required checkbox), so the DOM's `required` stands in then, on a native control that takes it (a `<select>`, a `<textarea>`, an `<input>` other than hidden, range, color, button, submit, reset and image); `aria-required` counts only as Chromium reports it, so on a role that doesn't support it (e.g. a button) `required` is left out, as a screen reader leaves it out. The tree has `readOnly` only for a grid, a grid cell, a text field, a column or row header and a tree grid, so it is also worked out from the DOM as Chromium does for screen readers: a `<textarea>` or text-field `<input>` (text, search, email, tel, url, password, number) with `readonly`, else `aria-readonly` on a role that supports it (a check box, combo box, list box, radio group, slider, spin button, switch, …; not a button, tab or tree), never when disabled. An element the tree leaves out (`ignored`, e.g. an active descendant with `aria-hidden` or `display:none`) is reported as only that and its `ignoredReasons`, since a screen reader announces nothing for it. Chromium never leaves out the focused element itself, even inside `aria-hidden`. `context` is the focused element's ancestors in the tree, outermost first, as `{role, name, description}` (a description is the ancestor's accessible description, or the text of a dialog NVDA reads it of; `activeDescendant.context` is its ancestors inside the focused element): the landmarks, groups, lists, tables and dialogs a screen reader announces when focus moves into them (e.g. `main`, `form` "Prefs", `group` "Sort by" for a radio in a fieldset). Generic wrappers, ignored nodes and the document itself are left out. With focus inside an iframe, `Focused` is the element focused in the frame's document, and `context` goes on through the page: the `<iframe>`'s context, then `iframe` (named by its `title`) and `frameDocument` (named by the frame's title). A screen reader announces only the ones focus has just entered; `context` has them all, every turn. `aria` keeps only the aria-* attributes none of these cover (e.g. `aria-valuetext`, `aria-setsize`, `aria-controls`), which the tree doesn't report.

Artifacts are reached only through an `os.Root` on the artifacts directory, so neither a crafted name nor a planted symlink can reach outside it. Creating an artifact that exists fails. `readArtifact` refuses binary files and files over 1 MB.

## agent

```go
turn, err := agent.Initial(agent.InitialRequest{
    Prompt:  agent.DefaultInitialPrompt, // required: ours, or your own template
    Task:    "…",
    Preset:  preset.Default(),
    State:   state,                      // from session.Snapshot
    Request: aclio.Request{Provider: aclio.Claude, Dir: agentDir},
})
// turn.Response.TaskComplete, turn.Response.Actions, turn.Response.Answer, turn.SessionID
```

- **The prompt is required** at this level; `DefaultInitialPrompt` and `DefaultSubsequentPrompt` are ours to pass in. `RenderInitial` / `RenderSubsequent` return the prompt text without running anything.
- **Templates** may use any subset of the placeholders, which are exported as constants: `{task}` (required in the initial template), `{page_state}`, `{response_schema}`, `{examples}`, `{artifacts}` and `{screen_reader}` for the first turn; `{performed_actions}` and `{page_state}` after that. Any other `{snake_case}` token is an error, so a typo fails instead of reaching the model. `{artifacts}` and `{screen_reader}` are empty when the preset has nothing for them: `{screen_reader}` explains the screen readers' output and the focused element only to a preset that perceives the focused element, so Default and Motor aren't told about screen readers they don't hear.
- **The agent's tools are fixed, whatever the request asks for.** Claude gets only `Read(./**)` and `Grep(./**)`, the Read and Grep tools limited to its working directory, and no MCP server: a request's `MCPServers` are dropped, and `StrictMCPConfig` keeps the user's and the project's own out too. Codex runs in a read-only sandbox with `--ignore-user-config`, so neither a request's MCP servers nor those of your `~/.codex/config.toml` start; that also skips its default model, reasoning effort, profiles and other settings, so set `Agent.Model` when the model matters and give the other settings you need as `CodexOpts.Config` (`-c key=value` overrides, which apply all the same and are kept as you give them, except that only the `model_provider`, `model_providers`, `model_reasoning_effort`, `model_reasoning_summary`, `model_verbosity`, `model_context_window`, `request_max_retries`, `stream_max_retries` and `stream_idle_timeout_ms` keys are accepted, and any other is an error, since it could give the agent a Codex tool or MCP server of its own). opencode gets only its `read` and `grep` tools, inside its working directory, and no MCP server or skill, fixed both by `permissions` (what it offers the model) and by `policies` (hard denies that no agent, `OpencodeOpts.Agent` included, nor saved approval lifts; they also block reads outside the working directory) in the configuration it's given (`OpencodeOpts.Config`). Sharing is disabled, permission requests are rejected (`Auto` off), and neither your global configuration (`IgnoreUserConfig`) nor a project's (`OPENCODE_DISABLE_PROJECT_CONFIG=1`, with `OPENCODE_CONFIG` cleared) is loaded, so set `Agent.Model` when the model matters; your credentials (`opencode auth login`, or provider keys in `Agent.Env`) still apply. `OpencodeOpts.Config` may hold only the `providers`, `identities`, `compaction`, `tool_output`, `timezone` and `username` keys (any other is an error, since it could give the agent a tool or change its rules), and `OpencodeOpts.MCPServers` are dropped. (In MCP mode, the browser tools are added: see MCP mode.) Your `ClaudeOpts` / `CodexOpts` / `OpencodeOpts` are copied, never modified.
- **Snapshot paths must be inside the agent's working directory.** They are shown to the agent relative to it, and a path outside it fails the turn up front, since the agent couldn't read it.
- **Sessions.** `agent.StartSession(request, preset)` opens an aclio-go session for a whole task, with the agent's tools and the preset's response schema (in the request provider's dialect) fixed as for a single turn. Set it as `InitialRequest.Session` and `SubsequentRequest.Session` to run every turn on it (`SubsequentRequest.SessionID` is then not needed), and close it with `aclio.CloseSession`. `Request.Dir` must still be the session's working dir, since snapshot paths are made relative to it. Without a session, each turn is its own CLI call, and `Subsequent` resumes `SessionID`.
- **Examples** shown to the agent are filtered with `preset.Check`, so it never sees an example it isn't allowed to follow. `DefaultExamples()` are ours; pass your own in `InitialRequest.Examples`.

## action

Every action has exactly one payload shape, and every JSON name is camelCase.

| Group         | Types                                                                                                                                                                                                                                                                                                                                                               |
|---------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Pointer       | `click`, `doubleClick`, `hover`, `mouseDown`, `mouseUp`, `scroll`                                                                                                                                                                                                                                                                                                   |
| Keyboard      | `type` (keystrokes, appends; or composed through an input method with `composition`), `fill` (replaces an input's value), `press` (a key or chord like `Shift+Tab`)                                                                                                                                                                                                 |
| Page          | `wait`, `goTo`, `javascript`                                                                                                                                                                                                                                                                                                                                        |
| Tabs          | `tabOpen`, `tabSwitch`, `tabClose`                                                                                                                                                                                                                                                                                                                                  |
| Artifacts     | `screenshot`, `createArtifact`, `readArtifact`, `listArtifacts`: create-only files in the artifacts directory (never edited or overwritten)                                                                                                                                                                                                                         |
| Screen reader | `nvdaChangeMode`: sets the simulated NVDA's mode (`mode`: `Focus`, the default, `Browse`, `One-key pass-through`, `Sleep`, `Input help`, `Review` or `Native selection`; NVDA's speech mode isn't one of them, see NVDA+S below). VoiceOver, a separate program, stays on in every mode. Only for a preset that perceives the focused element (`preset.Validate` refuses it otherwise); `action.IsScreenReader` tells it apart. `voGesture`: a VoiceOver trackpad gesture (`gesture`: one of `action.VOGestures`, e.g. `flickRight`; `modifier`, optional: `Command`, `Option`, `Shift` or `Control`, for a gesture a preset's `VoiceOverCommands` assigns), VoiceOver's alone, as a VO key; see Trackpad Commander below. `nvdaTouch`: one of NVDA's touch screen gestures (`gesture`: one of `action.NVDATouchGestures`, e.g. `flickRight`; `point`, viewport CSS pixels, for `tap`, `hoverDown` and `hover` alone), NVDA's alone, for a preset whose `NVDASettings.TouchScreen` is on; see NVDA touch interaction below. The same rules apply to them |

Elements are picked with a `Target`: a CSS `selector` **or** a viewport `point`, never both.

```go
// What the agent may emit: any mix of types, plus which target kinds it may use,
// in the schema dialect of the provider it goes to (Claude's, which opencode takes too, or Codex's strict one).
schema, err := action.Schema(
    []action.Type{action.TypeClick, action.TypeType, action.TypeGoTo},
    action.Targeting{Selector: true},
    aclio.SchemaDialect(aclio.Claude),
)

// What comes back is decoded from {"type": "...", "data": {...}}.
var a action.Action
err = json.Unmarshal(raw, &a)

// Always validate before performing.
if err := action.Validate(a); err != nil {
    // report err back to the agent instead of performing a
}
```

`Validate` checks that the payload matches the type and follows that type's rules. Two of them are safety rules, so they apply whatever the agent sends:

- **`goTo` only navigates to http(s) URLs, `about:blank` or relative URLs.** `javascript:` (including spellings padded with whitespace or tabs), `file:`, `data:`, `chrome:`, every other `about:` page (e.g. Firefox's `about:config`) and every other scheme are refused, so turning off the `javascript` action can't be bypassed through navigation. A relative URL must also resolve to http(s), so it can't inherit `about:` or `file:` from the current page.
- **Artifact file names must be plain names.** No path separators of either kind, no `:`, no `.`/`..`, no NUL, at most 255 bytes (including `.png` for screenshots). `"../../.bashrc"` is refused.

## preset

A `Preset` is plain data you can inspect, copy and build yourself:

```go
type Preset struct {
    Name      string
    Actions   []action.Type      // what the agent may do
    Targeting action.Targeting   // selector and/or point
    Perceive  preset.Perception  // screenshot, DOM, focused element, tabs
    Describe  func(preset.State) string // how the page state is put to the agent
    Language  preset.Language    // VoiceOver's English: LanguageEnUS (default) or LanguageEnGB
    VoiceOverLocale *voiceoverlocale.Locale // the language VoiceOver speaks in (nil: English), from Chromium's files for it; NVDA's is NVDALocale
    VoiceOverHintsOff bool       // VoiceOver speaks no hints after a pause (on by default, as in VoiceOver)
    VoiceOverBraille bool        // VoiceOver also shows each item its cursor or focus lands on on a braille display, "VoiceOver braille: …", with the items beside it on its visual line and dots 7-8 under it: aria-braillelabel / aria-brailleroledescription in place of the name / role word (off by default; low confidence beyond the two attributes)
    VoiceOverBrailleLayout preset.VoiceOverBrailleLayout // Braille > Layout: SingleItem ("Show multiple items" off), CursorDotsOff ("Use dots 7 and 8" off), WordWrapOff ("Use word wrap" off); each on by default
    NVDABraille bool             // NVDA also shows what it reports (focus, browse mode lines, review, live regions, its messages: "no next heading") on a braille display, "NVDA braille: …", in NVDA's braille: "btn", "lnk", "edt", "h2", "⣏⣿⣹" / "⣏⣀⣹", aria-brailleroledescription in place of the role, never aria-braillelabel (off by default)
    NVDABrailleCells int         // NVDABraille's display width in cells (0: NVDA's defaultCellCount, 40; 20 to 160): the window it shows, its routing keys braille:routing1 to braille:routingN
    VoiceOverInstructionsOff bool // Hints > "Speak instructions for using the item in the VoiceOver cursor" off: the hint is the help tag alone (on by default)
    VoiceOverHelpTags preset.VoiceOverHelpTags // Hints > "When an item has a help tag": "speak help" (default), "speak notification", "do nothing"
    VoiceOverCustomActions preset.VoiceOverCustomActions // Hints > "When an item has custom actions" (aria-actions): "speak actions" (default), "play sound", "do nothing"
    VoiceOverMoreContent preset.VoiceOverMoreContent // Hints > "When an item has more content" (no effect on Chrome's aria-describedby / aria-description description, said under every value): "speak custom content" (default), "play sound", "do nothing" (low confidence)
    VoiceOverPhoneticCharacters bool // Hints > "Append phonetic pronunciation to single characters": "a alpha" (off by default)
    VoiceOverSpeakSummary bool   // a page that loads: VoiceOver counts its rotor lists' items (off by default)
    VoiceOverAutoSpeak bool      // a page that loads: VoiceOver reads it from the top (off by default)
    VoiceOverPageLoading preset.VoiceOverPageLoading // Web > General > "While a webpage loads": "speak progress" (default), "play tone", "do nothing"
    VoiceOverPunctuation preset.VoiceOverPunctuation // Verbosity > Text > Punctuation: "some" (default), "all", "none", or a custom group's name
    VoiceOverPunctuationGroups []preset.VoiceOverPunctuationGroup // Punctuation > Customize: named groups on a base level, entries "ignore" / "replace" / "remove"
    VoiceOverPronunciations []preset.VoiceOverPronunciation // Speech > Pronunciation: Text said as Substitution in the page's text, whole words, IgnoreCase (none by default)
    VoiceOverTypingEcho  preset.VoiceOverTypingEcho  // "While typing speak": "characters and words" (default), "characters", "words", "nothing"
    VoiceOverCapitals    preset.VoiceOverCapitals    // "When reading a capital letter": "change pitch" (default), "play tone", "speak cap", "do nothing"
    VoiceOverDeleting    preset.VoiceOverDeleting    // "When deleting text": "change pitch" (default), "play tone", "speak", "do nothing"
    VoiceOverLinks       preset.VoiceOverLinks       // "When encountering a link/attachment": "speak" (default), "change pitch", "play tone", "do nothing"
    VoiceOverTextAttributes preset.VoiceOverTextAttributes // "When text attributes change": "do nothing" (default), "play tone", "speak attributes"
    VoiceOverRepeatedPunctuation preset.VoiceOverRepeatedPunctuation // "Repeated punctuation": "always" (default), "with a count", "a specific number of times"
    VoiceOverRepeatedSpaces preset.VoiceOverRepeatedSpaces // "Repeated spaces": "speak count", "play tone", "do nothing" (default)
    VoiceOverIndentation    preset.VoiceOverIndentation    // "Line Indentation": "speak spaces and tabs", "speak level", "play level tone", "do nothing" (default)
    VoiceOverMovingCursor   preset.VoiceOverMovingCursor   // "When moving the cursor": "speak text the cursor passes" (default), "speak text to the right of the cursor"
    VoiceOverMisspelled     preset.VoiceOverMisspelled     // "When encountering a misspelled word": "do nothing" (default), "play tone", "speak attributes", "change pitch"
    VoiceOverNumbers        preset.VoiceOverNumbers        // "Read numbers as": "words" (default), "digits"
    VoiceOverSpeechVerbosity preset.VoiceOverSpeechVerbosity // Verbosity > Speech > "Default Speech Verbosity": "high" (default), "medium", "low" (kept; speech stays as at High, but Low doesn't name an activity as a website switches to it and, for a control at Default, leaves out a radio button's selection state and "clickable" on text; Medium speaks as High)
    VoiceOverControlVerbosity map[string]preset.VoiceOverControlSetting // Speech > "Additional options", by control ("checkbox", "radio button", "button", "link", "text field", "pop-up button", "heading", "image", "text", "table" (the table verbosity: below High blank columns are passed over), …): Verbosity "default" (default), "low", "medium", "high" (kept, winning over the default level; speech stays as at High, but a radio button at Low leaves out its selection state and text at Low "clickable") or "custom" with an Order of VoiceOver's parts "name", "status", "content", "type" ("role" and "value" accepted as aliases of type and content)
    VoiceOverStatusChanges   preset.VoiceOverStatusChanges   // Announcements > "When status text changes under VoiceOver cursor": "speak text" (default), "play tone", "do nothing"
    VoiceOverProgressChanges preset.VoiceOverProgressChanges // "When progress indicator changes under VoiceOver cursor": "speak update" (default), "play tone", "do nothing"
    VoiceOverRowChanges      preset.VoiceOverRowChanges      // "When number of rows change under VoiceOver cursor": "speak update" (default), "play tone", "do nothing"
    VoiceOverSizeUnits       preset.VoiceOverSizeUnits       // "Speak size and position in": "inches" (default; medium-low confidence), "millimeters", "points": the unit of VO+Fn+F4 twice, VO+Fn+F5 twice / three times and VO+Fn+Command+F3 / F2
    VoiceOverCapsLockOff bool // "Announce when the Caps Lock key is pressed" off: VoiceOver no longer says "caps lock on" / "caps lock off" (on by default, taken as VoiceOver's)
    VoiceOverModifierKeys bool // "Announce when a modifier key is pressed" on: a lone Shift / Control / Alt / Meta says "shift" / "control" / "option" / "command" (off by default)
    VoiceOverModifier preset.VoiceOverModifier // General > "VoiceOver modifier": "control option" (default here; "" too), "caps lock or control option" (Apple's default, opt-in so NVDA hears Caps Lock as before), "caps lock": with Caps Lock in it and NVDASettings.CapsLockNVDAKey off, CapsLock+<key> is VO+<key>, a lone Caps Lock does nothing and two in a row toggle it
    VoiceOverTableRowHeaderOff bool // "Speak header when navigating across a table row" off: a cell reached across its row leaves out its column header (on by default)
    VoiceOverDialogTextOff bool // "Automatically speak text in dialog boxes" off: a dialog opening says only its focused control, not its title, "dialog" or message (on by default; medium-low confidence)
    VoiceOverSpeakUnderMouseOff bool // "Speak text under mouse after delay" off: a hover is silent for VoiceOver unless VoiceOverMousePointer is "moves" (on by default, medium-low confidence: a hover says the item under the pointer as VO+Fn+F5 does, the VoiceOver cursor staying)
    VoiceOverNavigateBy preset.VoiceOverNavigateBy // Web > Navigation > "Navigate webpages by": "dom order" (default), "grouping items" (VO+ArrowRight / VO+ArrowLeft by paragraph-level groups read whole, a list of more than one item one stop; low confidence); the Commands menu's "Toggle Web Navigation DOM or Group" switches it for the session
    VoiceOverNavigateImages preset.VoiceOverNavigateImages // Web > Navigation > "Navigate Images": "with descriptions" (default), "never", "always"
    VoiceOverWebAnnouncementsOff bool // "Enable Web Announcements" off: VoiceOver ignores live regions and ariaNotify (on by default: Apple, "Web Announcements are turned on by default"; the Commands menu's "Toggle announcements for web region" silences one region or the page)
    VoiceOverRowColumnNumbersOff bool // "Speak column and row numbers" off: no "row R of N, column C of M" in a cell's speech (on by default)
    VoiceOverGroupTableItems bool // "When navigating web tables: Group items within" on: VO+ArrowRight / VO+ArrowLeft step over a table, said by its summary (off by default; VO+Command+= toggles it for the table the cursor is in)
    VoiceOverAlwaysAllowKeyboardNav bool // "Always allow keyboard commands to navigate websites" on: Quick Nav takes its keys in a widget that handles them too (off by default, low confidence: Quick Nav then leaves the arrows in a list box, grid, tree, menu, … and every key in a role="application" to the page)
    VoiceOverWebRotor []preset.VoiceOverRotorList // Web > Web Rotor: the rotor's lists, in order; nil is the default (Headings, Links, Window Spots, Form Controls, Tables, Landmarks, Frames, Web Spots, Articles); may add Visited Links, Images, Buttons, Text Fields, Checkboxes, Radio Groups, Lists, Static Text, Live Regions, Non-Visited Links, Auto Web Spots, Lines. Headings, Links, Form Controls and Landmarks hold what Chromium's heading, link, control and landmark search predicates find (doc-subtitles; DPUB links; any focusable non-link; articles, applications and forms named or not)
    VoiceOverCommands []preset.VoiceOverCommandAssignment // Commands > "Command set" at User: commands (by their Commands menu description, "Open the VoiceOver rotor", "Find the next heading"; an earlier one, "Open the rotor", still works) given a VO key ("key", "VO+Shift+Y"), an Option-key command ("optionKey", "Option+J"), a Quick Nav key ("quickNav", "y", "Shift+ArrowUp", "ArrowLeft+ArrowDown") or a modified gesture ("trackpad", "Command+flickRight"); nil is Built-in
    VoiceOverQuickNavTypingOff bool // Commands > Quick Nav > "Always allow typing in text fields" off: with single-key Quick Nav on, a character key in a focused text field is Quick Nav's unless VoiceOver interacts with the field (on by default, low confidence)
    VoiceOverQuickNavLeftRight preset.VoiceOverQuickNavLeftRight // Commands > Quick Nav > "Left and right arrow keys": "arrow" (default, low confidence: toggle arrow-key Quick Nav), "single", "both", "nothing"
    VoiceOverQuickNavToggleTone bool // Commands > Quick Nav > "When toggling Quick Nav" at Play Tone: "(sound: quick nav on)" / "(sound: quick nav off)" in place of the words (Speak by default, low confidence)
    VoiceOverTrackpadScrollContent bool // Commands > Trackpad Options > "Scroll gesture moves content instead of scroll bar" on: each three-finger flick scrolls the opposite way, threeFingerFlickDown scrolling up (off by default; needs voGesture)
    VoiceOverTrackpadAutoSelect bool // Commands > Trackpad Options > "Automatically select items in lists and tables" on: touch, tap or drag on an option, row or cell of a list box, grid or tree selects it as the finger lifts (only when the cursor is on the item itself, not a control inside it) (off by default, low confidence; needs voGesture)
    VoiceOverTrackpadPauseSpeech bool // Commands > Trackpad Options > "Pause speech when not touching the trackpad" on: a drag's speech is paused as its finger lifts, resumed by the next touch, drag (which pauses it again as it lifts) or twoFingerTap (off by default, low confidence; needs voGesture)
    VoiceOverOptionKeyCommands bool // Commands > "Also control VoiceOver with" Option Key ("Use an Option key to control VoiceOver") on: the session starts with Option-key commands on, as after VO+Shift+K, which still turns them off and on (off by default)
    VoiceOverWhichOptionKey preset.VoiceOverWhichOptionKey // Commands > "Which option key": "right" (default, "" too: Apple, "By default, use the right Option key"), "left", "either"; the Option key whose assigned Option-key commands run, the other side's typing as ever
    VoiceOverNumPadCommander bool // Commands > "Also control VoiceOver with" NumPad ("Use NumPad keys to control VoiceOver") on: the session starts with NumPad Commander on, as after VO+Clear, which still turns it off and on (off by default)
    VoiceOverTrackpadCommander bool // Commands > "Also control VoiceOver with" Trackpad ("Use trackpad gestures to control VoiceOver") on: the session starts with Trackpad Commander on, as after the VO two-finger rotate clockwise; the VO rotations still turn it off and on (off by default; needs voGesture)
    VoiceOverInitialPosition preset.VoiceOverInitialPosition // Navigation > "Initial position of VoiceOver cursor": "keyboard focused item" (default, low confidence), "first item in window"
    VoiceOverGrouping preset.VoiceOverGrouping // Navigation > "Grouping behavior": "standard" (default, low confidence), "bookend groups", "announce groups", "ignore groups" (no stop on a group; tables still need VO+Shift+ArrowDown)
    VoiceOverCursorTrackingOff bool // "Synchronize keyboard focus and VoiceOver cursor" off: each tab starts with cursor tracking off (on by default)
    VoiceOverMousePointer preset.VoiceOverMousePointer // Navigation > "Mouse pointer": "ignores" (default), "follows" (the pointer goes to each cursor item), "moves" (a hover moves the cursor)
    VoiceOverCursorWrapping bool // "Allow cursor wrapping" on: VO+ArrowRight / VO+ArrowLeft past the last / first item go to the first / last; VO+ArrowDown / VO+ArrowUp likewise when navigating by grouping items; "(sound: wrap)" before the item, not the boundary sound (off by default)
    VoiceOverSkipRedundantLabels bool // "Skip redundant labels" on: a control's name VoiceOver just said is left out (off by default)
    VoiceOverTabInteractOff bool // "Automatically interact when using tab key" off: Tab to a slider, stepper, splitter or text field only focuses it, with no interaction (on by default, as Apple's vo2753 says)
    VoiceOverFastSearching bool // "Enable fast searching" on: Command+letter jumps to the next item starting with the letter, with Shift the previous (off by default)
    VoiceOverFastSearchKey preset.VoiceOverFastSearchKey // "Enable fast searching"'s key: "left" ("Left Command Key", the default, "" too, low confidence) or "right" ("Right Command Key"); the other Command key behaves normally
    VoiceOverMuteSounds bool // Sound > "Mute sound effects" on ("Turn off VoiceOver sound effects. This option doesn't affect VoiceOver speech or the audio of other apps"): every "(sound: …)" item (boundary, not found, interact, …) is left out of VoiceOver's feed; its speech and NVDA's sounds are unaffected (off by default)
    VoiceOverMacSelectKeys bool // a closed native <select> takes Chrome's macOS keys: ArrowUp / ArrowDown, Space, F4 and Alt+ArrowUp / ArrowDown open its menu ("menu, 3 items, Medium, checkmark") and the value changes only when an option is chosen; the page's behaviour, not a VoiceOver setting, so NVDA hears it in its own words (off by default)
    VoiceOverMacColorPanel bool // <input type="color"> opens AppKit's shared "Colors" window (Red, Green and Blue sliders, a "Hex Color #" field) in place of Windows' Color dialog; the browser's behaviour, so NVDA hears it in its own words; needs Perceive.Focused (off by default)
    VoiceOverMacPrintPreview bool // Chrome's print preview is the Mac's: destination "Save as PDF", so the action button is "Save", where focus lands, and Cancel comes before Save (tab order and VO+ArrowRight walk: Destination, Cancel, Save); the browser's behaviour, so NVDA hears it in its own words; needs Perceive.Focused (off by default)
    VoiceOverDetectLanguagesOff bool // Speech > Voices > "Detect Languages" off: no "(voice: French)" / "(voice: English)" markers before text in another language (on by default, low-medium confidence: Apple states none)
    VoiceOverActivities []preset.VoiceOverActivity // Activities: named sets of Verbosity, Voices (Detect Languages) and Web > Navigation settings tied to websites (origins or URL prefixes), used over the settings above while the active tab is on one (VoiceOver says its name as a site switches to it, but at Low verbosity); VO+X opens the Activity Chooser, VO+X+X switches to the previous activity; nil for none
    BrowserSpellcheckOff bool // Chrome's own spell checker off: neither NVDA nor VoiceOver hears spelling errors in editable fields but the page's own (on by default, as in Chrome)
}
```

### Built-ins

| Preset      | Actions                                                                             | Targeting       | Perceives                                                               |
|-------------|-------------------------------------------------------------------------------------|-----------------|-------------------------------------------------------------------------|
| `Default()` | everything except the artifact actions, `nvdaChangeMode` and `voGesture` (`javascript` included) | selector, point | screenshot, DOM, tabs                                                   |
| `Full()`    | everything except `nvdaChangeMode` and `voGesture`                                 | selector, point | screenshot, DOM, tabs                                                   |
| `Blind()`   | `type`, `press`, `wait`, tabs, `nvdaChangeMode` (not `Sleep`), `voGesture`, NVDA+S: talk / on-demand | none            | what two screen readers say, VoiceOver and NVDA (focused element), tabs |
| `Motor()`   | `Blind`'s actions plus `goTo`                                                       | none            | screenshot, DOM, tabs                                                   |

**`Blind()` runs on Chromium only.** Any preset that perceives the focused element (`Blind()` and every copy of it, renamed or not) is refused on Firefox: its screen-reader view comes partly from Chromium's own accessibility tree (the computed `role`, the accessible `name`, the `value`, the `description`, the states and properties and the `context`), which Firefox doesn't expose. `Run` refuses before creating any directory or launching the browser; `Loop` refuses before the first turn. `Default()`, `Full()` and `Motor()` run on either browser.

### Screen reader announcement

`Blind()` is told only what two screen readers, VoiceOver and NVDA, said since its last turn (`State.Announcement`, rendered by `DescribeAnnouncement`), plus the open tabs: one spoken item per line, in order, VoiceOver's feed first, then NVDA's.

The two hear the same events, each in its own wording and order (see below), but they differ in a few ways:

- **NVDA's live region rules:** NVDA reads live regions its own way, as its in-process support (nvdaHelper's `ia2LiveRegions`) hears Chromium's IA2 text events on Windows. Chromium reports what it guesses each object's text gained: from the first difference to the last, widened to whole runs of text, with each child element one embedded object that only matches the same element. White space alone between child elements is only in that text where Blink keeps it, between inline elements (`<b>a</b> <i>b</i>`). Next to a block, an inline-block, a `<br>` or a cell Blink leaves it out, so appending messages to an indented `role="log"` speaks only the new messages. NVDA speaks that when the object's region is polite or assertive, the region root isn't `aria-busy` and the object isn't editable. Where it differs from VoiceOver (the live region rules below):
  - **Repeats:** an element replaced by one with identical text (a re-render that remounts a chat log's messages, say) is new to NVDA and spoken. Text set to what it already reads isn't, even as a new text node. So a page that re-announces its whole log on every re-render, a real defect for NVDA users, is heard.
  - **Removals:** never spoken, whatever `aria-relevant` says. But text left in a run something was removed from, or added to, is the whole run to Chromium, so appending " world" to "Hello" speaks "Hello world".
  - **`aria-relevant`:** "text" speaks the text inserted, "additions" the elements inserted (so "additions" alone ignores bare text); it's read from the region root.
  - **`aria-atomic`:** the whole element is spoken when the changed element is itself atomic (its own `aria-atomic`, or `alert` / `status`), or when the region root is atomic, then the nearest atomic ancestor, whatever `aria-atomic="false"` is in between. An atomic element inside a region that isn't doesn't apply.
  - **`aria-busy`:** only the region root's silences it, and when busy ends NVDA says nothing.
  - **Names and descriptions:** when an element's accessible name or description changes in a region, NVDA speaks the new one (when "text" is relevant), whatever changed it: `aria-labelledby`, `aria-label`, `alt` or `title` for a name; `aria-describedby`, `aria-description` or `title` for a description; or the text of an element its `aria-labelledby` or `aria-describedby` points to, even outside the region. Chromium fires `EVENT_OBJECT_NAMECHANGE` only for a name that doesn't come from contents (a button's text is its text events), and `EVENT_OBJECT_DESCRIPTIONCHANGE` whenever the description differs. So `img.alt = 'Done'` says "Done", a new `title` on `<button>x</button>` (its description) says the title, and removing a button's `aria-label` so its name falls back to its text says nothing. Name and description follow Blink's order: `aria-labelledby`, `aria-label`, an image's `alt`, contents, `title`; and `aria-describedby`, `aria-description`, then `title` when it isn't the name or the text. A referred element added, removed or whose `id` moves counts too. A generic `div` or `span`'s name isn't spoken; a text field's changes aren't, an input button's are. VoiceOver says nothing for these changes.
  - **Order with a change of the focus:** when one change of the page both changes the focused element in place (its `aria-expanded`, say, NVDA's "expanded") and updates a live region, NVDA speaks the live text first. Its in-process hook puts the text on NVDA's event queue at once, while the state change is an ordinary win event that waits for NVDA's next core pump (up to 10 ms, `PUMP_MAX_DELAY`) and is queued behind it. So a disclosure that inserts text into a `role="log"` says "Checked travel, payroll and software spend by quarter.", then "expanded". This also covers what NVDA alone hears of the focus (a focus ancestor's state, a description, a header's sort), and live text given within those 10 ms of the change. NVDA's alert events keep their place. VoiceOver keeps the order the page made them in, but for an expanded or collapsed change it is heard saying only the live text (below).
  - **Alerts:** an inserted or revealed `alert` (or an element given the role) is NVDA's alert event, not a live region change. NVDA speaks it as an object: its name, "alert", and its text as its description (NVDA's dialog text). Then it speaks its focusable parts ("Undo", "button"), or, for an alert with no text of its own, its headings, lists and list items too. It's spoken even if `aria-busy` or `aria-live="off"`, but not when focus is in it. Chrome's form validation bubble is an alert too: after the invalid field's focus speech, NVDA says the message and "alert" (see Chrome's form validation message).
  - **Revealed by CSS, a popover or `<details>`:** an element that goes from not rendered to rendered without a `hidden`, `aria-hidden` or `role` change (a class taken away, Bootstrap's `d-none` or an `.is-hidden`; `style.display` or `style.visibility` set; `showPopover()`; a `<details>` opened) is, to Chromium, the same tree change as a `hidden` removal: the node becomes unignored (`ax_event_generator.cc`, `OnIgnoredChanged`, which fires its alert event for an alert, the visibility:hidden→visible case) or is created. So an alert revealed that way is NVDA's alert event (above), and content revealed inside an active `aria-live` / `status` / `log` region is text inserted into its parent, under the rules above (an opened `<details>`' content in a log, say; bare text in it follows the summary's object, so Chromium's guess reads the summary too). Content that stays hidden (another class still hides it), a busy region root and identical text stay silent as always. The page notes the outermost elements not rendered in or around each live area when announcing starts, as content is inserted and on each change to `class`, `style`, `open` or `hidden` and each popover toggle, as records carry only old attribute values; a reveal by a change it doesn't watch (a stylesheet inserted, a media query) is missed. VoiceOver hears these reveals as it hears a `hidden` removal (Chromium's `BrowserAccessibilityManagerMac` posts `kAXLiveRegionCreatedNotification` and then `kAXLiveRegionChangedNotification` for the alert, and `kAXLiveRegionChangedNotification` for a region's new content): `(sound: alert)` and an alert's text, a region's added text (its whole text when atomic), a region revealed already filled silent with an atomic one's text remembered, under its live region rules below. Reveals inside a shadow root too (see Shadow DOM below).
  - **`ariaNotify`:** `document.ariaNotify(text)` (or an element's) is spoken by both readers. Chrome on Windows raises
    it as a UI Automation notification, which NVDA speaks as a message whatever it reads Chrome with, and on macOS posts
    it to VoiceOver as an announcement. NVDA speaks it by the UI Automation notification processing Chrome raises it
    with (`event_UIA_notification`): `{ interrupt: "all" }` (`MostRecent`) and `{ interrupt: "pending", priority:
    "high" }` (`ImportantMostRecent`, which Chrome resolves as `"all"`) cut off what NVDA was still saying first, except
    during a say all, when NVDA speaks it at once and the say all goes on after it, not cut off. `{ priority: "high" }`
    (`ImportantAll`) cuts nothing off and is spoken next (`Spri.NEXT`), as an assertive live region; anything else,
    `"pending"` alone included, is queued, as a polite one. During a say all, NVDA speaks a high-priority one after the
    chunk being read and a normal one after the chunks queued, as live regions. (With Chrome's UI Automation provider
    off, Chrome puts it in hidden live regions instead.) VoiceOver speaks `{ priority: "high" }`
    (`NSAccessibilityPriorityHigh`) at once, cutting off what it was saying; anything else
    (`NSAccessibilityPriorityMedium`, `interrupt` unread on macOS) only when it is silent: while VoiceOver still has
    speech in the batch not cut off (a Read All, focus speech, a hint), it drops it. It says nothing for it, VO+N doesn't
    list it, and the action's result says "VoiceOver dropped …". So after Tab, `ariaNotify('x')` is NVDA's alone, and
    of two normal calls in a row VoiceOver says only the first. Medium confidence: macOS has no priority that waits
    behind current speech ([AccessKit #852](https://github.com/AccessKit/accesskit/issues/852), macOS 27.0.1: "VoiceOver
    drops a medium-priority announcement that arrives while it is speaking", a native `NSButton`'s too, with delays
    not helping and nothing signalling the drop). See "VoiceOver's cut-off speech".
  - **VoiceOver's "Enable Web Announcements"** (VoiceOver Utility's Web > Navigation, "Have VoiceOver speak automatic
    updates on webpages, such as live scores or messages"): on by default (Apple: "Web Announcements are turned on by default"). With
    `Preset.VoiceOverWebAnnouncementsOff` (`session.SetVoiceOverWebAnnouncements(b, false)`) VoiceOver says nothing
    for a live region's change or an `ariaNotify` call, cuts nothing off for them, and its Notifications menu (VO+N)
    doesn't list them. Chrome delivers the two differently, a live region as the native
    `kAXLiveRegionChangedNotification` VoiceOver reads the region from and an `ariaNotify` call as an announcement
    (see "VoiceOver's cut-off speech"), but Apple's wording covers both (medium confidence for `ariaNotify`). A
    busy region is still tracked meanwhile. The exception is a live `role="status"` under the VoiceOver cursor, which the
    cursor speaks (see "When status text changes under VoiceOver cursor"). NVDA speaks them as ever.
  - **VoiceOver's "Toggle announcements for web region"** ([vo34654](https://support.apple.com/guide/voiceover/by-web-announcements-vo34654/mac),
    [vo15627](https://support.apple.com/guide/voiceover/vo15627/mac)): "Turn off Enable Web Announcements to silence
    announcements from a single area of a webpage or from the entire page." Apple binds no key to it (its web commands
    table, vo27972); it is under Web in the Commands menu (VO+H+H, ArrowLeft to Web, type to filter, Return), as Apple's
    "Commands Help > Web > Toggle announcements for web region". With the VoiceOver cursor on or in a live region
    (`aria-live` polite or assertive, or role alert, status, log, marquee or timer) it silences that region for
    VoiceOver; anywhere else ("leave the VoiceOver cursor on the web area") the whole page, `ariaNotify` included ("Some
    web announcements are not associated with live regions, so you need to toggle announcements for the whole
    webpage"). Running it again turns it back on ("Select the command again to re-enable it"). A silenced region (and
    any region inside it) is as with the switch off, for it alone: nothing said, nothing cut off, nothing in VO+N, its
    busy state still tracked. "VoiceOver remembers your choice for that website": for the session, by origin, the page
    by origin alone and a region by its `id`, else its path of tags, so a reload or another page of the site keeps it.
    Apple prints no words for it: VoiceOver says "Announcements off for region" / "Announcements on for region" (or
    "for page"), low confidence, and the action's result says what was toggled. A silenced status under the VoiceOver cursor
    or a silenced watched hot spot counts as not live, so the cursor speaks it, as with the switch off; Chrome's find bar
    count keeps to the switch alone. NVDA speaks every region and `ariaNotify` call
    as ever.
  - **Tooltips:** a `role="tooltip"` that appears isn't announced. NVDA reports a tooltip as it shows only for Windows'
    own tooltips (its `ToolTip` behaviour is for the `tooltips_class32` window class), and only with `reportTooltips`
    on, off by default. A tooltip that describes the focused element (`aria-describedby`) is read as its description.
- **Live regions behind a modal dialog:** while focus is in an open `aria-modal="true"` dialog (or alert dialog), a live region outside it is spoken by NVDA and not by VoiceOver. Chromium on macOS removes everything outside the active modal dialog from what VoiceOver gets (its `ariaModalPrunesAXTree` setting, on for Mac and Android only); on Windows nothing is removed, and NVDA has no `aria-modal` handling of its own. The rules follow Blink's: the dialog becomes active when focus moves inside it, stays active while focus is on it or on an element containing it, and stops when focus moves elsewhere or the dialog is removed, hidden or no longer modal. NVDA's browse mode can still read the content behind the dialog, as real NVDA can. The same active dialog confines the rest of VoiceOver (see "VoiceOver's keys and the VoiceOver cursor"): the cursor, the find commands, Quick Nav, the rotor, the Item Chooser, VO+A and the spots reach nothing outside it.
- **"not selected":** NVDA says it for a selectable item that isn't selected, when focus (or the active descendant) lands on it and when it is deselected in place, as its own state rules do: an option, tree item, row, grid cell or column / row header whose `aria-selected` is false, and an option with no `aria-selected` at all. It does so whether or not the list is multi-selectable, but only for an item that can take focus (Chromium's focusable state, which an active descendant and an ARIA `gridcell` always have to NVDA: `_processNegativeStates` needs `SELECTABLE` and `FOCUSABLE`), so a row with `aria-selected` but no `tabindex`, as in a mail list, says none under object navigation; and never as focus enters an ancestor, as the mouse enters an item (`reportObjectRoleOnMouseEnter`), or when a focus ancestor (a row around the focused button) is deselected, which says nothing (NVDA says it on a change only for the focus itself; "not checked" likewise). VoiceOver says nothing for an unselected item. For a selected one, VoiceOver says `selected` on arrival; NVDA says it only when the item becomes selected, not on arrival, since its state rules leave out `selected` for a list, tree or menu item focus lands on; a selected grid cell or header says it on arrival only when another item of its grid is selected too (see NVDA's States).
- **Cut-off speech:** NVDA cuts its own speech off, and the feed marks it (`NVDACutOff`, shown to the agent as "(cut off)"). The item stays, as what the page tried to say. This happens within one batch of actions (one `Perform`), where events come milliseconds apart, so what NVDA started saying is still being said when the next one comes. Speech from before the batch, or before a `wait` in it, counts as heard in full. As NVDA's source has it:
  - **A key NVDA gets** cancels all its speech: every pressed key, every typed character (so typing echoes only the last character in full) and a mode change, as NVDA+Space would. A modifier alone cancels too: Control, Alt, Windows (`Meta`), the NVDA key (`Insert`) or Caps Lock as one (`executeGesture` cancels before it drops a modifier), so a lone Control stops NVDA's speech, say all included, leaving the cursor where say all started. A volume key, or any key in sleep mode, doesn't; nor does the key NVDA passes through after NVDA+F2 (one-key pass-through; NVDA's keyboard hook passes it on before `executeGesture`): it cuts nothing off, doesn't stop say all, and Shift passed doesn't pause speech; NVDA+F2 itself cancels, as any command does, so its "Pass next key through" is heard (when the mode is set by `nvdaChangeMode`, through `type` too, only the first character is passed). With `NVDASettings.SpeechInterruptForCharacters` off (NVDA's `speechInterruptForCharacters`, on), a typed character (a character key with Shift at most, the space) and Caps Lock, Num Lock or Scroll Lock (Caps Lock as the NVDA key too) don't either, only command keys, which a lone Control, Alt, Windows or NVDA key is; with `SpeechInterruptForEnter` off (`speechInterruptForEnter`, on), Enter doesn't (`speechEffectWhenExecuted`). In input help every key does.
  - **Shift alone pauses** NVDA's speech (`speech.pauseSpeech`), and pressed again resumes it. What it paused is marked cut off unless Shift comes again before NVDA says anything new: new speech cancels paused speech first (`speech.speak`), as does a key that cancels. A say all paused and never resumed is never heard, and leaves the cursor where it started. With `SpeechInterruptForCharacters` off, Shift does nothing.
  - **Focus moving to another element** cancels the focus speech of the elements it left, as when the page moves focus twice. Live region speech isn't cut off by focus moving. With `NVDASettings.CancelExpiredFocusSpeech` No (the Advanced panel's "Attempt to cancel speech for expired focus events:", `featureFlag.cancelExpiredFocusSpeech` 2; Default (Yes) and Yes cancel), NVDA attaches no `FocusLossCancellableSpeechCommand` (`speech.manager._shouldCancelExpiredFocusEvents`), so that speech is heard in full; keys, Shift, menus and `event_selection` cut off as before.
  - **Focus entering a menu bar, a menu or a menu item** cancels all of it (NVDA's `event_focusEntered`), live region speech and what it said for the ancestors entered before the menu included; so does an item becoming selected inside what the focused element controls (`event_selection`).
  - **Priorities don't cut anything off:** an assertive live region goes before speech waiting, after what is being said; an alert interrupts it, and what it interrupts resumes.
- **VoiceOver's cut-off speech:** VoiceOver cuts its own speech off in the same batches (one `Perform`, speech before it or before a `wait` heard in full), and the feed marks it apart (`VoiceOverCutOff`, shown in VoiceOver's feed as "(cut off)"); NVDA's marking and order stay their own. Apple doesn't publish VoiceOver's interruption rules, so confidence is medium; the model follows VoiceOver's commands and what Chromium on macOS hands it:
  - **A key VoiceOver takes** (a `VO+` key, its Quick Nav, its menus' keys) starts a new utterance, cutting off all it was saying; so does Control alone (VoiceOver's "stop speaking") and a typed key reaching the page (a character, the space, Enter, Backspace or Delete, with Shift at most), so typing echoes only the last character in full.
  - **The VoiceOver cursor or focus landing on another item** cuts off all VoiceOver was still saying, as Tab, Tab over two links cuts off the first link's speech. So does the cursor moving onto a menu shown without focus (`kAXMenuOpenedNotification`, see "Menu shown without focus"): a button's "expanded" in the same script is cut off by the menu's speech, and focus landing elsewhere later in the batch cuts the menu's speech off in turn.
  - **An assertive live region** (an alert's too) cuts off all VoiceOver was saying; a polite one is queued, and cuts nothing off but the speech for an expanded change it came with (next). During a VoiceOver Read All still being said in the batch (VO+A, VO+B, the page's auto-speak), VoiceOver drops a polite one instead: it says nothing for it, VO+N doesn't list it (the braille announcement history still gets it, as Roselli found it "acts assertive in Braille displays"), and the action's result says so; NVDA speaks it as ever. Medium confidence: [Adrian Roselli](https://adrianroselli.com/2026/01/live-region-support.html) found with Safari that "aria-live=\"polite\" is not announced during read-all (Ctrl + Opt + A)", while assertive and `role=alert` interrupt, and Chrome hands VoiceOver the same native notification WebKit does; nobody has tested Chrome. One given with an expanded or collapsed change (next) is still heard. This is VoiceOver's own reading of the region's `AXARIALive`, at lower confidence: in an ordinary Chrome window Chromium hands VoiceOver no text and no priority for a live region, only the native `kAXLiveRegionChangedNotification` on the changed node, 20 ms after the change (`kLiveRegionChangeIntervalMS`, "same value as in Safari's WebKit") and only if the node is still there; VoiceOver reads the region itself from `AXARIALive`, `AXARIARelevant`, `AXARIAAtomic` and `AXARIABusy`. An alert posts `kAXLiveRegionCreatedNotification` first. Only in an app-shim (PWA) window, an `NSAccessibilityRemoteUIElement`, does Chromium post a live region as an announcement (`PostAnnouncementNotification`, assertive at `NSAccessibilityPriorityHigh`, polite at `NSAccessibilityPriorityMedium`); that window isn't simulated.
  - **Live text given with an expanded or collapsed change** of the focused element (`aria-expanded` set in the same change of the page; the live text is taken as given with it up to 20 ms later, an unmeasured bound: only live text given in the same task was measured) cuts off VoiceOver's speech for that change (the control read again, "Reasoning, expanded, button"), whether the region holds the control or not, polite or assertive: so a "Reasoning" disclosure in a `role="log"` that inserts its paragraph says only "Checked travel, payroll and software spend by quarter.". Measured with real VoiceOver (macOS 27.2.1) and Chrome for live text given in the same task; VoiceOver's reading of the region is what is heard. An expanded change with no live text reads the control again (see Focus stayed on the same element). Not measured, so as before: a checked or pressed change with live text, a row or tree item's expansion (Chromium posts other notifications for it), live text given later (an async fetch), and an editable combo box's expansion (said with its list).
  - **A high-priority `ariaNotify`** cuts off all VoiceOver was saying: Chromium posts `ariaNotify` as an announcement (`PostAnnouncementNotification`), `priority: "high"` at `NSAccessibilityPriorityHigh` and anything else at `NSAccessibilityPriorityMedium`, which cuts nothing off and is dropped while VoiceOver still has speech in the batch not cut off (a Read All, focus speech, a hint), spoken only when VoiceOver is silent: macOS has no priority that waits behind current speech ([AccessKit #852](https://github.com/AccessKit/accesskit/issues/852); medium confidence). A dropped one isn't said or listed by VO+N, and the action's result says "VoiceOver dropped …". It doesn't read `interrupt` on macOS, so `{ interrupt: "all" }` or `{ interrupt: "pending" }` alone is Medium too; NVDA still cuts off for them (above).
  - Both are in Chromium's `BrowserAccessibilityManagerMac` (`FireGeneratedEvent`'s `LIVE_REGION_CHANGED` and `ALERT`, `FireAriaNotificationEvent`): https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm

`preset.AnnounceAll` gives a focus announcement for both readers; `preset.Announce` stays VoiceOver's and `preset.AnnounceNVDA` is NVDA's. Each `preset.Announcement` in `State.Announcement` is one spoken item with its `Text`, whether `VoiceOver` and `NVDA` spoke it, whether NVDA cut itself off from it (`NVDACutOff`) and whether VoiceOver did (`VoiceOverCutOff`): what both say (a name, a live region's text) is one item marked for both, and a word only one of them uses is marked for that one. `preset.VoiceOverSaid` and `preset.NVDASaid` give each feed. For example, tabbing to a checkbox after a chat log re-rendered:

```
VoiceOver said, in order:
- Agree
- unchecked
- checkbox
NVDA said, in order:
- Q A
- Agree
- check box
- not checked
```

When NVDA said the same, its part is one line, `NVDA said the same.`

**VoiceOver's keys and the VoiceOver cursor** (`session/voiceover.go`; Apple's VoiceOver
[navigation commands](https://support.apple.com/guide/voiceover/navigation-commands-cpvokys03/mac)). VoiceOver's
modifier, VO (Control-Option or Caps Lock on a Mac), is written `VO+` in a `press` key: by default `CapsLock+` and
`Control+Alt+arrows` stay NVDA's. A `VO+` key goes to VoiceOver alone: it never reaches the page, and NVDA doesn't hear
it (it cuts none of NVDA's speech off, counts no repeat, says nothing). What VoiceOver says for it is recorded as VoiceOver's alone,
so NVDA's feed is empty for it. VoiceOver is a separate program: its keys work whatever NVDA's mode (see below),
`Browse` and `Sleep` included.
- **Caps Lock as VO** (VoiceOver Utility's General > "VoiceOver modifier", `Preset.VoiceOverModifier`,
  `session.SetVoiceOverModifier`; `session/vokeyannounce.go`). Apple: "By default, you can use either Caps Lock or
  Control-Option as the VoiceOver modifier" ([vo2681](https://support.apple.com/guide/voiceover/control-your-mac-with-keyboard-commands-vo2681/mac)),
  and "When you use Caps Lock as the VoiceOver modifier, to type uppercase letters, you must quickly press the Caps
  Lock key twice". The choices are "caps lock or control option" (Apple's default), "control option" and "caps lock";
  the zero value here is "control option", as before: both screen readers share one keyboard, and with Caps Lock
  VoiceOver's a lone press would no longer toggle Caps Lock or make NVDA say "caps lock on", so Apple's default is
  opt-in. With "caps lock" or "caps lock or control option" (the same here, as `VO+` is VoiceOver's under each and
  `Control+Alt+` stays the keys it is) and `NVDASettings.CapsLockNVDAKey` off:
  - `CapsLock+<key>` is `VO+<key>` from the start: `CapsLock+ArrowRight` is VO+ArrowRight,
    `CapsLock+Shift+ArrowDown` VO+Shift+ArrowDown, `CapsLock+W` twice VO-W-W. It reaches neither NVDA nor the page,
    as any VO key, and works in the VO lock (`CapsLock+Semicolon`) and keyboard help (`CapsLock+K`), which names it
    as the VO key it is ("Control-Option-Right Arrow"; Apple prints no name for a Caps Lock combination).
  - A lone `CapsLock` does nothing: Caps Lock doesn't toggle, VoiceOver says nothing, and neither NVDA nor the page
    gets it.
  - Two lone presses in a row, with no other action between, in one `Perform` (the rule NVDA's own double-pressed
    Caps Lock follows), toggle Caps Lock once: the second press is a Caps Lock press as without the setting, so
    VoiceOver says "caps lock on" / "caps lock off" (unless `VoiceOverCapsLockOff`), and NVDA, which shares the
    keyboard, reports it too. A third press does nothing again, a fourth toggles.

  With `CapsLockNVDAKey` on, Caps Lock stays NVDA's modifier whatever this setting says, so NVDA is unchanged. With
  it off, NVDA no longer hears what VoiceOver takes: `CapsLock+<key>` and the first of each pair of lone presses.
- **The VoiceOver cursor** is VoiceOver's own, one per tab, apart from focus and from NVDA's browse mode cursor. Its
  items come from the page's accessibility tree (iframes included) in DOM order, VoiceOver Utility's default
  ([Web › Navigation](https://support.apple.com/guide/voiceover/navigation-tab-cpvouwebnavigation/mac)): static text,
  and each element read as one item (heading, link, button, image, form control, list item, cell, anything
  focusable); generic containers and paragraphs give their contents in their place. "Navigate Images" is "With
  Descriptions" by default, "VoiceOver navigates only to images with alt text", which is to say images Chrome hands
  a description (`AXDescription`). An `<img>` without alt text has one: Chromium's `accessibilityLabel`
  (`ax_platform_node_cocoa.mm`) gives an image with an empty name "the base part of the filename", its URL tail (see
  **Unlabeled images** below), so the cursor lands on it, said by that tail then "image": `<img
  src="/img/red%20apple.png?v=2">` is "/red%20apple.png?v=2", "image", spoken through VoiceOver's punctuation
  setting ("slash red percent 20apple.png?v equals 2" at Some, the default). TetraLogical heard "file src name +
  'image'" for it with VO+ArrowRight and no settings changed (macOS 15.5, Chrome 139); medium confidence that "With
  Descriptions" lands on it, as no recording shows how VoiceOver tells a description from a URL. An image with no name
  and no URL (an unlabelled `<svg>`, `role="img"` on a `<div>`) has none and is no item.
  `Preset.VoiceOverNavigateImages` (`session.SetVoiceOverNavigateImages`) changes it: "never" makes no image an item
  (an image that takes focus stays one, as any focusable element), "always" makes every image one, one with neither
  a name nor a URL said as "image" ("graphic" for an `<svg>` Chromium keeps as `SvgRoot`) (an `<img alt="">` is
  presentational to Chromium, never an item). The rotor's Images list and Quick Nav's G are unchanged by it (Apple
  doesn't say they change; low confidence).
  **No-break spaces:** a text run made only of no-break spaces (U+00A0) is a stop of its own, said "space"
  (`voWords["space"]`, English by default): `<p>Call<span>&nbsp;</span>now</p>` is "Call", "space", "now", and a
  `::before { content: "\00a0" }` the same. Chromium exposes such runs, an `&nbsp;` or a pseudo-element's, as
  standalone static text, which VoiceOver with Chrome reads; WebKit merges or ignores them, so Safari says nothing
  ([NHS.UK Frontend issue #2270](https://github.com/nhsuk/nhsuk-frontend/issues/2270), 21 Dec 2026: "Heading level 2
  'space' … Immediate action required: 'space'"; a single report naming no versions, medium-low confidence). It is
  said so by VO+ArrowRight / VO+ArrowLeft, VO+A, VO+B, VO+Shift+W, VO+L and the rotor's Static Text list (an `&nbsp;`'s;
  a pseudo-element's text, with no DOM node, isn't listed, as no generated text is). Empty alt text
  (`content: "\00a0" / ""`) takes the run out of the tree, so there is no stop. A run of ordinary white space is no
  stop (Chromium leaves it out anyway), and a heading's, link's or control's name, as Chromium computes it, is spoken
  as before: `<h2>Search<span> all content</span></h2>` with the pseudo-element spaces is still one heading. NVDA,
  reading its own buffer, is unchanged.
  **Unlabeled images:** with a screen reader running, Chrome's renderer always runs its image annotator
  (`AXImageAnnotator`; Google's image descriptions off, the default), which gives VoiceOver more than CDP's tree has
  (`session/voimage.go`). An image qualifies when it isn't ignored; its name is blank or trivial (fewer than 3
  codepoints left once Chrome's image stopwords, `ax_image_stopwords.cc` (copied), and words of 2 or fewer Latin or
  Devanagari codepoints are dropped, splitting on ASCII digits, spaces and the punctuation Chrome lists: `alt="the"`,
  `alt="Logo"`, `alt="a1b"`; not `alt="IMG_2041.jpg"`, which leaves "IMG", nor `alt="Graphic"`) but not `alt=""`; its
  box is at least 16x16 CSS px; it has a src; and its document's origin (the window's, `origin`) is http, https, file or
  data (an opaque origin, as a `data:` page or a sandboxed frame has, is none; an `about:blank` or `srcdoc` frame has
  its parent's). Whatever holds it, a link included, it is still an image of its own. The first image to qualify in a
  frame takes the frame's eligible slot for good, as Chrome's `first_unlabeled_image_id_` does (it keeps it when
  script later gives that image alt text or removes it); it is eligible: Chrome adds "To get missing image
  descriptions, open the context menu." to its name (after ". " when it has one: "the. To get missing image
  descriptions, open the context menu."), which VoiceOver gets as its description, so under "With Descriptions" the
  cursor lands on it ("To get missing image descriptions, open the context menu.", "Unlabeled graphic"). Every
  other one is silently eligible: no prompt and no name, so Chrome hands VoiceOver its URL tail as its description,
  as for any `<img>` without alt text, and the cursor lands on it under "With Descriptions" too ("/b.png",
  "Unlabeled graphic"; medium confidence for the pair, `accessibilityLabel` and `accessibilityRoleDescription` each
  giving its part). Both are "Unlabeled graphic" (Chrome's `IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION`, not
  lowercased) in focus speech, the cursor, the rotor's Images list ("/b.png Unlabeled graphic" for a silently
  eligible one), VO+Command+G, Quick Nav's G and i, hints ("You are currently on an Unlabeled graphic, …") and
  VO+Fn+F3. A link or document that holds exactly one such image (within
  three levels, no other node with a name; a link named by `aria-label` isn't) has the image's status too, as Chrome
  sets it on the container: a link whose only content is such an image is read with the image's name and
  "Unlabeled graphic" in place of "link", since `accessibilityRoleDescription` looks at the status alone. The wording
  is medium confidence for the prompt (heard with NVDA and Chrome 143; the Mac's string wasn't read) and
  medium-high for the role (`voUnlabeledImageWords` in `preset/announce.go`; with a `Preset.VoiceOverLocale` both are Chrome's in that language, the role the non-Windows string, see **VoiceOver's language** below). A VoiceOver custom label replaces
  the prompt. Chrome's "Get Image Descriptions from Google" context-menu item is not simulated. NVDA hears the
  annotation too, as Chrome on Windows gives it (`nvdaImageFocused` and `nvdaAnnotateNodes` in `session/voimage.go`):
  the same status, and the same prompt in the name of the eligible image, or of a link or document holding it
  (`AXPlatformNodeBase::GetName` looks at the status alone); but the role description "Unlabeled graphic"
  (`IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION`'s Windows string) only on an image itself, Chromium's `kImage`
  (`GetRoleDescriptionFromImageAnnotationStatusOrFromAttribute`), not an `<svg>`, a link or a document, handed to NVDA
  as the IA2 `roledescription` attribute, which NVDA speaks as the role text as it is (`Ia2Web._get_roleText`, not
  lowercased), in place of "graphic" and over an `aria-roledescription`. So a link holding only such an image stays a
  "link" to NVDA. Focus speech, NVDA+Tab, object navigation, the mouse, braille and NVDA's buffer (by line, say all,
  quick navigation, the Elements List) have it: a focused eligible image is "To get missing image descriptions, open
  the context menu.", "Unlabeled graphic", as are the first G and its line. NVDA's buffer renders an eligible image by
  that name, where it would have skipped it or named it from a URL, and a graphic with the role description inside a
  link or button as a graphic of its own, even as its only content: a button holding only an image with `alt="x"` reads
  "button", "Unlabeled graphic", "x" by line and "x", "Unlabeled graphic", "button" by quick navigation and focus, as
  [PowerMapper](https://www.powermapper.com/tests/screen-readers/labelling/button-img-no-alt/) heard NVDA 2023.3–2026.3
  with Chrome 120–159 say a button holding only an eligible image ("Button, unlabeled graphic, to get missing image
  descriptions open the context menu."; "To get missing image descriptions open the context menu, unlabeled graphic,
  button" tabbing), and a link holding only the eligible image reads "link", "Unlabeled graphic" and the prompt. A
  silently eligible image has no name from Chrome, so NVDA's buffer still names it from a URL (`nameForURL`) where it
  renders it: "Unlabeled graphic", "team-photo"; "link", "Unlabeled graphic", "docs" in a link. With
  `Preset.VoiceOverLocale` (Chrome's language) the prompt is VoiceOver's and the role Windows' string, which some
  languages word otherwise than the Mac's (`preset.NVDAUnlabeledImageRoleIn`, message 7533959249147584474). G doesn't stop on a graphic
  inside a link, as it doesn't on one with alt text there.
  **The URL tail** is what Chromium's `-[AXPlatformNodeCocoa accessibilityLabel]` returns for an image (Chromium's
  `isImage`: an image role, no canvas fallback, no children) whose name is empty: `url.substr(url.rfind('/'))` of
  Blink's `kUrl` (`AXNodeObject::Url`: an `<img>`'s resolved `src`, or the `srcset` candidate chosen), so everything
  from the last '/' on, the slash kept (although Chromium's comment says "baz.png"), with the query and fragment,
  nothing percent-decoded; the whole URL when it has no '/', "/" for a path ending in one.
  `https://example.com/img/red%20apple.png?v=2#x` gives "/red%20apple.png?v=2#x". A `data:` or `blob:` URL is no
  exception: Blink serialises `kUrl` whole, cut to 10,000 UTF-8 bytes (`kMaxStringAttributeLength`, `ax_object.cc`),
  so an inline SVG's `…height='10'/%3E` gives "/%3E" and a base64 one the piece of base64 after its last '/' (low
  confidence in what VoiceOver says for it: no recording). Only an `<img>` has a `kUrl`: `role="img"` on a `<div>`,
  an `<svg>` and an image Chrome gives its prompt or a custom label names get no tail. VoiceOver reads it everywhere
  it reads the image's name: the cursor, focus speech (Tab to `<img src="/img/team-photo.jpg" tabindex=0>` is
  "/team-photo.jpg", "Unlabeled graphic"), the rotor's Images list, the Item Chooser, VO+Command+G, Quick Nav, VO+Fn+F3
  and VO+Fn+F4 (`voImageURLTail` in `session/voiceover.go`). How VoiceOver pronounces the slash and the query is low
  confidence: it goes through VoiceOver's punctuation setting as any text ("slash team-photo.jpg" at Some). NVDA is
  unchanged: its buffer names an unlabelled image in a link, or a focusable one, by its own `getNameForURL` rules
  ("team-photo", see **Links and graphics without a name** below), and its focus speech has no URL.

  "Navigate webpages by" is "DOM order" by default; `Preset.VoiceOverNavigateBy` (`session.SetVoiceOverNavigateBy`)
  set to "grouping items" moves by paragraph-level groups instead (see **Grouping items** below). A list, table, row,
  group, toolbar, form, article, figure, landmark or iframe with content (any group with items of its own) is an
  item of its own, with its items after it. A figure with no accessible name and no `<figcaption>` isn't: VoiceOver
  doesn't say "figure" for it, its contents (an image, its text) being the items in its place, and focus moving into
  it says nothing for it, nor does a hint name it as the container; one named by `aria-label` or `aria-labelledby`,
  or with a `<figcaption>` as a direct child (which only makes it count: Chromium names no figure from it, on macOS
  either), is said "<name>" if it has one, "figure" (TetraLogical's VoiceOver with Chrome; medium confidence). NVDA is unchanged. Each item is said as `preset.Announce` words it (name, value,
  states, role, position, description: "Welcome", "heading level 1"; "Logo", "image"; "list"); a list group adds its
  count of list items ("list", "2 items"; heard in Safari and Chrome, Apple doesn't print it: medium confidence);
  a description list (`<dl>`) group adds its count of terms and definitions the same way ("definition list",
  "4 items" for two terms and two definitions; those in a `<div>` count, a nested list's don't): TetraLogical's
  VoiceOver with Chrome results say it "with X items" without saying whether X counts its terms alone or every item,
  and Chromium gives VoiceOver a `<dl>` as an AXList whose children are its `<dt>`s and `<dd>`s, so every item is
  counted (low confidence; the alternative is its terms alone, as a term's "1 of 2" counts them; "with" isn't said,
  as for a list, low confidence too);
  an iframe is its title then "frame" ("Checkout", "frame"), an untitled one "frame" and its 1-based number among
  the page's iframes the cursor stops at (not hidden, with content), in document order ("frame 2"; TetraLogical,
  Chrome 139 and macOS 15.5, records "'frame' + the frame number" but not how the number is said: low confidence),
  its hint "You are currently on a frame, …" and the group's "To enter this frame, …" (NVDA's frame wording is
  unchanged); a static text is its text; a list item or cell with no name of its own is named by its text
  ("Apples", "1 of 2"). It starts before the first item of each document.
- **The VoiceOver cursor scrolls the item it lands on into view**, as VoiceOver asks Chrome to (`AXScrollToVisible`;
  Apple's commands say "scrolling if necessary",
  [Navigation commands](https://support.apple.com/guide/voiceover/navigation-commands-cpvokys04/mac); Chromium added it
  because "VoiceOver navigation didn't scroll off-screen elements into view unless they were focusable",
  [codereview 2365263003](https://codereview.chromium.org/2365263003)): best effort, `DOM.scrollIntoViewIfNeeded` on
  the item's DOM node (a text run's nearest element). It does for every item keyboard focus doesn't follow onto
  (those `focus()` scrolls already): VO+ArrowRight / VO+ArrowLeft and their Shift forms, VO+Home / VO+End,
  VO+ArrowUp / VO+ArrowDown (the rotor's list or grouping items), rotor and Item Chooser jumps, Quick Nav, the
  VO+Command find commands, VO+F / VO+G, VO+J, web spots, hot spots, frames and auto web spots, table cell moves,
  VO+Shift+PageDown / PageUp, VO+Command+PageDown / PageUp, VO+Shift+Fn+F4, VO+Shift+Fn+F5, and each item VO+A or a
  page's auto-speak reads. It moves no focus, clicks nothing and says nothing: what the move says is unchanged,
  and both readers hear only what the page does on the scroll (an `IntersectionObserver` or scroll handler loading
  more content, a live region it fills), as for any page change. NVDA's keys, speech and browse mode cursor are
  unchanged.
- **Deletions, insertions, highlights, suggestions, comments and blockquotes** are given to VoiceOver as Chromium's
  macOS accessibility gives them (`ax_platform_node_cocoa.mm`: an `AXGroup` each, a `<del>` with the
  `AXDeleteStyleGroup` subrole, an `<ins>` with `AXInsertStyleGroup`, the text in a `<mark>` and a suggestion
  annotated). A `<del>`, `<ins>`, `<mark>`, `role="suggestion"` or `role="comment"` in running text is an item of
  its own, its word, then its text: `<p>Price <del>$10</del> <ins>$8</ins></p>` is "Price", "deletion", "$10",
  "insertion", "$8" with VO+ArrowRight ("$" said by the punctuation level). The words are Chromium's role
  descriptions (`ax_strings.grd`: "deletion", "insertion", "comment", "suggestion"); TetraLogical heard "deletion" and
  "insertion" with the text (macOS 15.5, Chrome 139: medium confidence), and "highlighted" for a `<mark>`, where
  Chromium's word is "highlight" (medium-low confidence; `voHighlightWord` in `preset/announce.go`). A suggestion's and
  a comment's word is taken to be said the same way (low confidence), and the word before the text (low confidence).
  One with a link or control in it leaves those items of their own. VO+L, VO+P, VO+S, VO+A and a group read by
  grouping items say the same word before the run's text (low confidence on its placement; `voRunWord` in
  `session/voiceover.go`). A focusable one says its role after its name ("Old", "deletion"); focus moving into one
  says no word for it. A `<blockquote>` is read as normal text, as TetraLogical heard VoiceOver with Chrome 139 on
  macOS 15.5 ("Reads content as normal text", "No additional semantics conveyed"): no word, no group, no hint, its
  content the items; VO+Command+Q / W still find it. Chromium gives it the role description "blockquote"
  (`IDS_AX_ROLE_BLOCKQUOTE`), so this follows TetraLogical over Chromium's strings, as for `<summary>` and `<hr>`
  (medium-low confidence: no Chrome-specific note; `voHeardWords` in `preset/announce.go`). NVDA reads them as before.
- **Outputs, abbreviations, videos, audio, embedded objects, canvases and option groups** are read as TetraLogical
  heard VoiceOver with Chrome 139 on
  macOS 15.5 (one table, `voHeardWords` in `preset/announce.go`, with each word's confidence), by the cursor and
  focus speech alike: a named `<output>` (or `role="status"`) is its value, its text, then "status", its name not
  said ("42", "status"; "VO only recognises the element as "output/status" if the output element has an accessible
  name", medium confidence), an unnamed one its text alone ("42"); an `<abbr title="World Health Organization">WHO</abbr>`
  is one item, its title, "group", then its text ("World Health Organization", "group", "WHO"; a focusable one,
  which Chromium names from its text and describes with its title, too; medium-low confidence), an untitled one
  its text; a named `<video>` is its name then "group" ("Intro", "group"; Safari's "video player"), a group whose
  controls VO+ArrowRight goes on into, and an unnamed one is ignored, its controls read one by one ("The `video`
  element is ignored by VO unless an accessible name is provided", medium confidence); a named `<audio>` is its
  name then "audio" ("Podcast", "audio"; medium-low confidence, TetraLogical notes the announcements are inconsistent
  across browsers) and an unnamed `<audio controls>` a "group" (TetraLogical's "Audio Controls, group": Chrome gives
  it no name, so only "group" is kept, low confidence on the rest), each a group whose controls are items of their
  own, as a named video's; an `<embed>` and an `<object>` are a "frame" (its title or label first; "Announces as
  'frame'", medium confidence, where Chromium's role description would be "embedded object"), one item to the
  cursor (a group when what it shows is in the tree), in the rotor's Frames list and reached by VO+Command+F; a
  `<canvas aria-label="Chart">` without fallback content is its name then "image" ("Chart", "image"; Chromium gives
  it as an `AXImage`, medium confidence), one item, in the Item Chooser and the Images list; one with fallback
  content (Chromium's group) has that content read in its place, as before, as does an unnamed one, and one with
  neither is skipped; the rotor, the Item Chooser and the hints ("You are currently on a frame") word them the
  same; an `<optgroup>` in a list box
  labelled by `aria-label` or `aria-labelledby` is its label then "dimmed" ("Fruit", "dimmed", with no hint, as the
  cursor reaches it; an ARIA group in a list box so labelled too; medium-low confidence; focus entering it says it as
  any group in a list box, see Focus moved), one
  labelled by its `label` attribute still a group. Chromium names a `<video>` it can't play "Unable to play
  media.", which counts as a name. NVDA keeps its own words ("grouping" for a video or audio, "embedded object",
  its own abbreviation handling); its canvas is Chromium's Windows one (see Roles).
- **VO+ArrowRight / VO+ArrowLeft** move to the next / previous item of the page in DOM order, interacting with web
  groups automatically, as VoiceOver does on a web page by default (Apple's
  [interaction commands](https://support.apple.com/guide/voiceover/cpvokys07/mac); "Group items within" web tables is
  off by default, so VoiceOver "automatically interact[s] with a table and read[s] its contents, cell by cell"):
  coming to a group they say it ("list", "2 items"), the next press goes on into its first item ("Apples", "1 of
  2"), and after its last item on past the group (a list stopping on "end of list" first, a table walked cell by
  cell on "end of table": see Grouping behavior below). A landmark (a banner, complementary, content information, main,
  navigation or search, and a form or region only with a name: a named `<section>`, not an unnamed one) is read
  through: coming to it they say its name and role ("Primary", "navigation"), its hint has VoiceOver already in it
  ("You are currently in a navigation.", no instruction to enter it), and after its last item they stop on its end,
  "end of" its name and role ("end of Primary navigation", "end of navigation" unnamed), a stop of its own before the
  next item, innermost first for nested landmarks; VO+ArrowLeft crosses the same stops going back. As VoiceOver
  (macOS 27.2.1) with Chrome did with default settings, going right (high confidence; going left, nested landmarks and
  the end of `<main>` weren't measured). VO+ArrowLeft comes into a group at its last item. At the first or
  last item of the page the cursor stays, with VoiceOver's boundary sound, `(sound: boundary)` (see "Sounds" below).
- **Inside an active `aria-modal` dialog** (a role `dialog` or `alertdialog` with `aria-modal="true"`, or a native
  `<dialog>` opened with `showModal()`), the VoiceOver cursor's page is that dialog: Chromium on macOS removes
  everything outside it from what VoiceOver gets (Blink's `ariaModalPrunesAXTree`, on for Mac and Android only;
  `IsBlockedByAriaModalDialog`), keeping the dialog and its ancestors, ignored. Which dialog is active follows
  Blink's `UpdateActiveAriaModalDialog`, as for live regions (see "Live regions behind a modal dialog";
  `session/livemodal.go`): focus moving inside it makes it active; focus on it keeps it only if it already was; focus
  on an element containing it (the body, once focus is lost) keeps it; focus elsewhere, `aria-modal` taken away, or
  the dialog hidden or removed, ends it. The dialog is the cursor's first item ("Settings", "dialog") and its last item
  the page's last: VO+ArrowRight there, and VO+ArrowLeft on the dialog, play `(sound: boundary)`. VO+Home / End,
  VO+A, the grouping moves, fast searching, the webpage summary and VO+Shift+I, the find commands (VO+Command+H,
  VO+Command+Shift+H, …), single-key and arrow-key Quick Nav (heading levels 1-6 included), the rotor, the Item
  Chooser, VO+Command+N / F, the window and hot spots and VO+] / [ reach nothing behind it. Once it closes, they reach
  the whole page again. A native modal `<dialog>` makes the page behind it inert in CDP's tree too. NVDA, on Windows,
  is unchanged: its browse mode still reads behind the dialog, as real NVDA can.
- **Grouping items** (VoiceOver Utility's Web > Navigation > "Navigate webpages by", set by
  `Preset.VoiceOverNavigateBy: preset.VoiceOverNavigateGrouping`, "grouping items"; Apple: "Move the VoiceOver cursor
  from one group of information to the next, such as from one paragraph to the next paragraph", moving in any
  direction to give context) makes each paragraph-level group one item: a paragraph, block quote, caption or figure
  caption, a list item with links or controls in it, or a run of text in an element with text of its own and no block
  inside (the accessibility tree doesn't say which elements are blocks: a `<div>` with its own text is the run);
  headings, cells and list items with only text are items already. VO+ArrowRight / VO+ArrowLeft step from group to
  group, each read whole as VO+P splits and reads it, "link" before each link's text ("Read the link report now."),
  a list item's marker first; one with links or controls is a group they step over, VO+Shift+ArrowDown interacts with
  it to reach them one by one, and VO+ArrowRight from inside it goes on to the next group. VO+ArrowUp / VO+ArrowDown
  (outside a table's cells and a control VoiceOver interacts with) move to the group above or below by its box on the
  screen, one overlapping the cursor's across first, in place of the rotor's list; with none that way,
  `(sound: boundary)`. VO+A, VO+B and VO+Shift+W read each group once. Apple prints nothing VoiceOver says for a group,
  nor what a group is beyond a paragraph: low confidence.
  A list of more than one item is one stop, said as its role and count ("list", "3 items"), that VO+ArrowRight /
  VO+ArrowLeft step over as VO+Shift+ArrowRight does (Apple,
  [vo2711](https://support.apple.com/guide/voiceover/by-dom-or-group-mode-vo2711/mac): "If a webpage contains lists,
  interact with the list to navigate the list items", "You don't need to interact with groups that contain only one
  item", and VoiceOver "indicates the number of items in the list and when it has reached the end of the list").
  VO+Shift+ArrowDown interacts with it, onto its first item; VO+ArrowRight / VO+ArrowLeft then keep to its items, and
  VO+ArrowRight on its last says "end of list", the cursor staying (low confidence on the words: the bookend
  grouping's); on its first VO+ArrowLeft plays `(sound: boundary)`; VO+Shift+ArrowUp stops interacting. A single-item
  list is walked into, as in DOM order; DOM order is unchanged.
  **"Toggle Web Navigation DOM or Group"** switches "Navigate webpages by" between DOM order and grouping items on
  the tab for the session (Apple, vo2711: press "VO-H-H to display the Commands menu", type "dom", choose it; here
  type it in the Commands menu's Web category, ArrowLeft from its first, and press Return). Apple binds no key to it
  ([vo28035](https://support.apple.com/guide/voiceover/use-the-trackpad-gestures-rotor-vo28035/mac): you "can assign
  the 'Toggle Web Navigation DOM or Group' command to a trackpad gesture"): a User command set can give it a VO key,
  an Option key, a Quick Nav key or a modified gesture (`preset.VoiceOverToggleWebNavigationCommand`). VoiceOver says
  "Groups, web navigation" switching to grouping items (medium-low confidence: Kevin Yank's recording) and "DOM, web
  navigation" switching back (low confidence, by analogy); it cuts off its speech and drops a waiting hint, as other
  VO commands do, and a cursor on a group of information goes on from its first item in DOM order. An activity's
  NavigateBy, or one chosen with VO+X, applies again when it comes into force on a page change, as its other
  settings do. NVDA is unchanged: VO keys and the Commands menu never reach it.
- **VO+Command+=** (Apple's "Turn the grouping of items within a table on or off", VO-Command-Equals; Playwright's `Equal` works too)
  turns "Group items within" on or off for the web table the cursor is on or in only, as Apple says (other tables keep the setting; off a table it does nothing), remembered for that table (by page and place, across reloads) for the session ("Hear a summary of a table and a summary of each
  cell as you navigate the table using the arrow keys"), saying "Table item grouping on" / "Table item grouping off"
  (Apple prints no words for it: low confidence). `Preset.VoiceOverGroupTableItems`
  (`session.SetVoiceOverGroupTableItems`) starts the session with it on. With it on, VO+ArrowRight / VO+ArrowLeft take
  a table (or grid) as one item: coming to it they say its name, "table" and its size ("Scores", "table", "2 columns, 3
  rows", then its hint), and the next press steps over it as VO+Shift+ArrowRight does (from inside the table, they
  go on from the table). Only VO+Shift+ArrowDown enters it, where its cells are said as without grouping (what a
  cell's "summary" is Apple doesn't say: low confidence). NVDA's tables are unchanged.
- **VO+Shift+ArrowRight / VO+Shift+ArrowLeft** move to the next / previous item at the cursor's level without
  interacting with a group ("Navigate without automatically interacting with a group on a webpage"): a list is
  stepped over; inside a group they stay in it (at its last or first item, the cursor stays, with the boundary sound). **VO+Home / VO+End**
  go to the first / last item at that level, **VO+Shift+Home / VO+Shift+End** to the first / last item of the web
  page ([webpage tables](https://support.apple.com/guide/voiceover/webpage-tables-vo27958/mac)), as do
  **VO+Command+Home / VO+Command+End** ("Move to the top of a window, the first item in the Dock, or the first item
  on your desktop, depending on your location", "Move to the lower-right corner of a window, …",
  [navigation commands](https://support.apple.com/guide/voiceover/cpvokys04/mac)) in a web page.
- **VO+Shift+ArrowDown** interacts with the group under the cursor, onto its first item, playing VoiceOver's interact
  sound first, `(sound: interact)`; **VO+Shift+ArrowUp** stops, back on the group, playing `(sound: stop interacting)`
  then saying "out of" and its role ("out of list"; Apple doesn't document the phrase). A `<math>` is such a group,
  its parts the items, VO+ArrowRight / VO+ArrowLeft staying among them (see VoiceOver's math, after NVDA's).
- **VoiceOver Utility's Navigation category** (`session/vonav.go`;
  [Apple](https://support.apple.com/guide/voiceover/navigation-category-cpvounav/mac)) is simulated by the preset's
  fields below, each by a `session.SetVoiceOver…` setter. Apple states a default only for Mouse pointer (Ignores
  VoiceOver cursor); each other default is taken as the behaviour described above (low confidence), so the zero
  values change nothing. NVDA is unchanged by every one, and the keys VoiceOver takes reach neither NVDA nor the page.
  - **Grouping behavior** (`Preset.VoiceOverGrouping`): "standard" (the default) is the above, landmarks bookended
    with their "end of <name> <role>" stop (measured, under default settings). In DOM order a list of more than one
    item (a `<ul>`, an `<ol>`, `role="list"`, or a `<dl>`) gets such a stop too, after its last item: "end of list",
    "end of definition list" for a `<dl>`, never with the list's name, innermost first when a nested list or a
    landmark ends with it ("end of list", then "end of navigation" for a `<ul>` ending a `<nav>`). VO+ArrowLeft from
    the item after the list stops on it first, VO+Shift+ArrowRight / VO+Shift+ArrowLeft step over it with the list,
    focus stays where it is, it has no hint or help tag, Mouse pointer "Follows" moves the pointer to the list, and
    VO+A doesn't speak it. Apple: VoiceOver "indicates the number of items in the list and when it has reached the
    end of the list" ([vo2711](https://support.apple.com/guide/voiceover/by-dom-or-group-mode-vo2711/mac));
    [a11ysupport.io](https://a11ysupport.io/tests/tech__html__ul) recorded VoiceOver with Safari saying "end of
    list" (and "end of description list" for a `<dl>`) with VO+Right, the reverse with VO+Left. Not recorded with
    Chrome: medium confidence that Chrome gets the stop (VoiceOver builds the landmark's, measured with Chrome, from
    the accessibility tree), medium-high for the words "end of list", low for "definition list" (Chrome's role
    description; Safari says "description list"). A table walked cell by cell (a `<table>`, `role="table"`, and a
    grid or tree grid walked as a table; not Chromium's layout tables, a group to VoiceOver, nor a table grouped as
    one item by "Group items within" web tables or a Grouping behavior other than Standard) gets the same stop after
    its last cell, "end of table", never with its name, innermost first with list and landmark ends ("end of table",
    then the landmark's end for a table ending a `<main>`), with the same rules for VO+ArrowLeft,
    VO+Shift+ArrowRight / VO+Shift+ArrowLeft, focus, hints, the pointer and VO+A. VoiceOver with Safari said "end of
    table" after a web table's last cell with VO+Right, with the hint "You are currently on a table, inside of web
    content." (vocaro/EPUBLib's harness logs, now gone), and a VoiceOver user with Chrome heard it
    ([AppleVis](https://www.applevis.com/comment/165131)): medium-low confidence that Chrome gets the stop (the real
    VoiceOver and Chrome recording of a table, `TestE2EVoiceOverCursorCaptionedTable`, never leaves it), medium for
    the words (`voWords["tableStopEnd"]`). Interacting with a table (VO+Shift+ArrowDown) keeps its boundary sound at
    its edge. A one-item list has none (not measured), nor have list boxes, menus and trees;
    navigating by grouping items keeps its own "end of list" inside a list it interacts with. "bookend groups"
    ("VoiceOver marks where an area or group starts and ends"), "announce groups" ("announces when you enter or leave
    an area or group") and "ignore groups" ("doesn't identify or announce areas or groups") never stop on a group:
    VO+ArrowRight / VO+ArrowLeft (and VO+Shift+ArrowRight / VO+Shift+ArrowLeft, VO+Home / VO+End) go straight to its
    items, with no interaction step. Bookend says the group's role as the cursor enters it and "end of" its role as it
    leaves ("list", then "end of list"), Announce its role and "out of" its role ("list", "out of list"), Ignore
    nothing. Apple prints none of these words (low confidence). "Tables always require interaction": a table is one
    item, said by its name, "table" and its size, and VO+Shift+ArrowDown alone enters its cells (VO+Command+= then
    changes nothing). A group of information navigating by grouping items is unaffected.
  - **Allow cursor wrapping** (`Preset.VoiceOverCursorWrapping`, off by default): VO+ArrowRight on the last item of
    the page goes to the first, VO+ArrowLeft on the first to the last (VO+Shift+ArrowRight / VO+Shift+ArrowLeft
    likewise at their level; VO+ArrowDown / VO+ArrowUp past the last / first group when navigating by grouping
    items; in Chrome's window, among its items, the tab strip's tabs and the toolbar's controls too), with no
    `(sound: boundary)`: VoiceOver plays `(sound: wrap)` in its place, before the item it lands on (before "end of
    list" / "end of table" when that is the stop it lands on), and the result says so next to "it wrapped around".
    Apple's [Getting Started guide, Navigating Content](https://www.apple.com/uk/voiceover/info/guide/_1133.html):
    with wrapping on VoiceOver "treats the items in a window as a continuous loop … You hear cues when you wrap to the
    next line, or wrap from top to bottom or from bottom to top"; a VoiceOver user on
    [AppleVis](https://www.applevis.com/blog/yo-human-tweaking-my-mac-accessing-life-adaptive-technology): it "makes
    a nice wrapping sound effect as it wraps"; Apple's [current page on the
    option](https://support.apple.com/guide/voiceover/cursor-tracking-and-wrapping-vo15534/mac) doesn't mention the
    sound. Medium confidence that the cue plays with Chrome, low on what it sounds like (Apple doesn't name it).
    "Mute sound effects" (`VoiceOverMuteSounds`) silences it as it does the boundary sound. NVDA is unchanged.
  - **Synchronize keyboard focus and VoiceOver cursor** (`Preset.VoiceOverCursorTrackingOff` turns it off; on by
    default): each tab's cursor starts with cursor tracking off, as VO+Shift+Fn+F3 turns it off (which turns it on
    again, "Cursor tracking on").
  - **Mouse pointer** (`Preset.VoiceOverMousePointer`): "ignores" (the default); "follows" moves the real pointer to
    each item the VoiceOver cursor moves to (mouseover, no click), as VO+Fn+Command+F5 does; "moves" has a hover move
    the VoiceOver cursor to the item under the pointer and say it, as VO+Shift+Fn+F5 does (nothing when the cursor is
    on that item already). With "ignores" or "follows" a hover still says the item under the pointer, the cursor
    staying, by Verbosity > Announcements > "Speak text under mouse after delay" (below). NVDA's mouse tracking hears
    the hover as ever, not VoiceOver's pointer moves.
  - **Skip redundant labels** (`Preset.VoiceOverSkipRedundantLabels`, off by default): a control whose name VoiceOver
    has just said (its label's text, read by the VoiceOver cursor) is said without it ("edit text", not "Email",
    "edit text"), on focus as from the cursor; NVDA still says it. Low confidence.
  - **Initial position of VoiceOver cursor** (`Preset.VoiceOverInitialPosition`): "keyboard focused item" (the
    default) leaves the cursor on the web area when a page loads or a tab is entered with nothing focused; "first item
    in window" puts it on the page's first item, said after the web area ("Shop", "web content", "Welcome", "heading
    level 1"). A page that focuses an element is followed there either way.
  - **Automatically interact when using tab key** (`Preset.VoiceOverTabInteractOff` turns it off; on by default, as
    Apple's [Tab key page](https://support.apple.com/guide/voiceover/vo2753/mac) says: "you immediately interact with
    the item", and to stop it, uncheck the option): Tab focusing a slider, stepper, splitter or text field starts
    interacting with it, `(sound: interact)` after its focus speech, as VO+Shift+ArrowDown would (VO+Shift+ArrowUp
    stops). VO+ArrowRight / VO+ArrowLeft then read the field's words and its ends give `(sound: boundary)`. Off, Tab
    only focuses it and the VO arrows move on to other items. Medium-high confidence.
  - **Enable fast searching** (`Preset.VoiceOverFastSearching`, off by default): Command+letter (`Meta+s`) out of a
    text field moves the VoiceOver cursor to the next item whose text (its name, or a group's own name) starts with
    the letter, with Shift the previous one; with none, `(sound: not found)`. In a text field the key is the field's.
    Apple's [Navigation category](https://support.apple.com/guide/voiceover/navigation-category-cpvounav/mac): "Quickly
    search for the next or previous element on the screen that begins with a specified letter". Its key pop-up
    (`Preset.VoiceOverFastSearchKey`, `session.SetVoiceOverFastSearchKey`) picks "Left Command Key" (`"left"`) or
    "Right Command Key" (`"right"`); Apple's [navigate by letters](https://support.apple.com/guide/voiceover/by-letters-text-or-attributes-vo14100/mac)
    page: "Press the specified Command key and the letter. For example, press Left Command-S", and with Shift
    ("Left Command-Shift-S") the previous item. Only that side's Command+letter searches: AppleVis's
    [Deep Dive into VoiceOver Utility](https://www.applevis.com/guides/deep-dive-voiceover-utility-mac) says "When
    fast searching is enabled, the other command key will behave normally", so the other side's goes on as with
    fast searching off, to Chrome's shortcut (Command+L the address bar, Command+F find, Command+R reload, Command+T
    a new tab) or the page's key. Apple states no default; it is Left (`""` too), listed first and Apple's example
    (low confidence). A bare `Meta+s` or `Command+S` is the left key, `RightCommand+S` or `MetaRight+s` the right
    (key syntax below). NVDA is unchanged: it hears either Command key as the Windows key.
- **Interacting with a control** (`session/vocontrol.go`; Apple's
  [sliders, steppers and splitters](https://support.apple.com/guide/voiceover/mchlp2700/mac): "Start interacting with
  the control (press VO-Shift-Down Arrow …)", "Then increase or decrease the setting (use the VO and arrow keys …)",
  "stop interacting with the control (press VO-Shift-Up Arrow …)"): **VO+Shift+ArrowDown** on a slider, a stepper (spin
  button), a splitter (a focusable separator with a value), a text field, a text area or a contenteditable plays
  `(sound: interact)` and the cursor remembers the control, as their hints say ("To begin interacting with this
  slider/stepper/splitter, press Control-Option-Shift-Down Arrow."); **VO+Shift+ArrowUp** stops, the cursor staying on
  it, with `(sound: stop interacting)` and "out of" and its role ("out of slider", "out of stepper"), as for a group.
  Moving the cursor off the control (or focus moving it) stops interacting too. While VoiceOver interacts:
  - with a slider or stepper, **VO+ArrowUp / VO+ArrowRight** do Chromium's Increment action and **VO+ArrowDown /
    VO+ArrowLeft** its Decrement, as the Actions menu does (a native range or number input steps its value, firing
    `input` and `change`; an ARIA one gets the arrow key Chromium synthesizes). The new value is said as focus speech
    says a value change ("7"; a number input's as VoiceOver's editing echo says the text put in), or as a change under
    the VoiceOver cursor (below) when the control isn't focused; nothing at its limit. NVDA hears the change too (except a native number input's, which NVDA leaves to editing), as it does for the
    Actions menu's Increment. Chromium gives a splitter no Increment or Decrement action, so the keys do nothing on one;
  - with a text field (Apple's [text commands](https://support.apple.com/guide/voiceover/cpvokys06/mac)),
    **VO+ArrowRight / VO+ArrowLeft** "Read the next word" / "Read the previous word" (word segments with a letter or
    digit, as VO+W finds them) and **VO+ArrowDown / VO+ArrowUp** "Read the next line" / "Read the previous line" (as
    laid out: a text area's wrapped lines, a contenteditable's lines as VoiceOver's rich text echo has them; "blank"
    for an empty one), from VoiceOver's own position in the text, which starts before its first word (after a line,
    VO+ArrowRight reads that line's first word). The caret doesn't move: the cursor doesn't drive it. Past either end
    VoiceOver plays `(sound: boundary)` and stays. **VO+Return** ("Start and stop text selection in a text field (text
    selection tracking must be on)"; tracking is taken as on) starts a VoiceOver text selection at the word or line
    read last, saying "Start text selection"; pressed again it stops it, saying the text from there to the word or
    line read last, then "selected" ("End text selection" when it holds none). That text then becomes the field's
    real selection: Apple's [Select text](https://support.apple.com/guide/voiceover/mchlp2741/mac) says "The text that
    was read is selected". VoiceOver sets the field's `AXSelectedTextRange`, which Chromium applies as the document's
    selection (`ax_platform_node_cocoa.mm`; medium confidence on the mechanism, high that the text ends up selected).
    So an input or text area gets `setSelectionRange`, and a contenteditable a DOM Range over the same text (its
    characters other than white space matched in order to the text VoiceOver read). Focus doesn't move, and
    VoiceOver says nothing more for the change. Delete, Command+C or typing then act on that text: Backspace deletes
    it, with VoiceOver's deletion echo. NVDA doesn't hear the key, but in a focused field in focus mode its auto
    select detection hears the selection change ("… selected"), as it hears a script's `setSelectionRange`.
    Apple prints none of the words: low confidence, in `voWords`. While VoiceOver interacts with a text field, the
    rotor offers **Characters, Words and Lines** ahead of the web lists: Apple's Select text page lists "the
    Characters, Words, Headings, Lines, or Static Text list", and its
    [rotor page](https://support.apple.com/guide/voiceover/mchlp2719/mac) says VO+Command+ArrowLeft / ArrowRight pick
    modes "such as Links, Window Spots, or Characters", which depend on where the VoiceOver cursor is.
    **VO+Command+ArrowLeft / ArrowRight** (or arrow-key Quick Nav's `ArrowLeft+ArrowUp` / `ArrowRight+ArrowUp`) say
    the list's name. **VO+Command+ArrowDown / ArrowUp** (or Quick Nav's ArrowDown / ArrowUp) then move VoiceOver's
    position in the text to the next / previous character, word or line and say it, as VO+C, VO+W or VO+L would,
    with `(sound: boundary)` past either end. With arrow-key Quick Nav on, **Shift+ArrowDown** ("select an item by
    pressing Shift-Down Arrow") adds the item just read to the field's real selection, extending the one VO+Return
    or Shift+ArrowDown made, and **Shift+ArrowUp** ("Shift-Up Arrow deselects") takes it out. Each says the item, then
    "selected" or "unselected". Off a text unit list, or not interacting, Shift+ArrowDown / ArrowUp reach the page
    as before. Apple prints nothing said beyond the list names, nor their order (low confidence, in `voWords`).
    NVDA hears none of these keys; in focus mode it hears the selection changes, as above. **VO+Home / VO+End** ("Move to the beginning / end
    of text, scrolling if necessary") move VoiceOver's position to the text's first / last word and **VO+Shift+Home /
    VO+Shift+End** ("Move to the first / last visible word") to the first / last word of the lines the field's box
    shows, saying the word ("blank" when there is none); the caret doesn't move and the field isn't scrolled. Apple
    prints nothing said beyond the word: low confidence. **VO+L / VO+P / VO+S / VO+W / VO+C** ("Read the line in the
    VoiceOver cursor", …) read the line, paragraph, sentence, word or character of the field's text at VoiceOver's
    position (its first word before any was read; after a line, that line's first word), not the field's label.

  VO+L / VO+P / VO+S / VO+W / VO+C on a text field VoiceOver isn't interacting with read its text too: at the caret
  when it is focused (VoiceOver's cursor follows the caret: medium confidence; the word the caret is just after counts
  as the word there), else from the start of its text. An empty line or field is "blank", as for the VO arrows; the
  text is said at VoiceOver's punctuation, number and capitals settings, and VO+W+W spells the word, VO+W+W+W and
  VO+C+C phonetically. A password field says nothing (not the secure character sound VoiceOver plays for a character
  typed; low confidence), so its text isn't revealed.

  The keys are listed again in the Commands menu (VO+H+H) under Interaction ("Increase the setting of a slider or
  stepper") and a Text category ("Read the line in the VoiceOver cursor", "Read the next word", "Move to the first
  visible word", …); keyboard help (VO+K) still says their navigation command.
  They are VO keys: neither NVDA nor the page gets them; NVDA's feed is empty for the text keys, but a slider's or stepper's new value is heard by NVDA too, except a native number input's, which NVDA leaves to editing (as for the Actions menu's Increment).
- **VO+Space** performs the item's default action, as Chromium's AXPress: a text field is focused, a native `<select>`
  opens its dropdown (Blink's `AXObject::OnNativeClickAction`, then `HTMLSelectElement::AccessKeyAction`: a focus and a simulated click, pointerdown, mousedown, pointerup, mouseup, click, whose mousedown opens it; a page cancelling pointerdown or mousedown keeps it shut: "menu", "3 items", the selected option, "checkmark", as
  the emulated menu says it; pressed again it closes), anything else clicked (a static text's element). It says nothing
  itself; what the page does is heard as any page change.
- **Changes under the VoiceOver cursor**: Chromium on macOS posts its value changed notification (checked state, range
  value, selected value, a text field's value), its expanded changed notification (row expanded / collapsed on a row
  or tree item) and its row count changed notification (on a row or tree item's expanded change) for every element, not only the focused one
  ([`browser_accessibility_manager_mac.mm`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm)),
  and VoiceOver speaks those of the item under its cursor, per VoiceOver Utility's Verbosity > Announcements
  ([Announcements verbosity](https://support.apple.com/en-au/guide/voiceover/cpvouverbann/10/mac/27)). So when the item
  under the cursor isn't focused (focus speech already says the focused element's changes, and its active
  descendant's), VoiceOver alone, in any NVDA mode, says:
  - its value or state change as focus speech words the same change of the focused element: VO+Space on an
    unfocusable `<div role="checkbox">` "checked", "Agree", "checkbox", VO+Backslash on an unfocusable `aria-expanded` button
    "More", "expanded", "button", a new value (medium confidence), whether an attribute or a script's change that sets
    none made it (`.checked`, a range's or `<select>`'s `.value`, `form.reset()`, `ElementInternals`' `ariaChecked`,
    `ariaExpanded`, ..., heard through the page side's setter hooks), and so nothing for the states Chromium posts no
    notification for (`aria-selected`, visited, `aria-current`, `aria-haspopup`, required, disabled); the full re-read of
    an item whose selection toggles in a multi-selectable container is the focus's alone; and nothing for the item
    the cursor was on when focus moved away in the same step with the cursor following it (cursor tracking on):
    Chromium fires the focus event before the other elements' events it holds back, so a menu button that moves
    focus into its menu as it expands says no "expanded" after the menu's item (with tracking off, the cursor stays
    on the button and the button is read again after the item, "Actions", "menu pop-up", "expanded", "button", not measured);
  - a progress bar's new value as VoiceOver says it: its `aria-valuetext`, else its value as a percentage of its
    range, "40 percent" (as focus speech says it, see VoiceOver's wording below; "When progress indicator changes
    under VoiceOver cursor");
  - how the table's row count changed when a row or tree item of the table (grid, tree grid) it is on or in expands
    or collapses and the count changed, "2 rows added" or "3 rows removed" (Chromium posts no row count change for
    rows inserted or removed, only for an expanded state change; the wording is AppleVis's macOS Sequoia 15.3
    verbosity guide's, medium confidence, and "1 row added" / "1 row removed" for one row a guess, low confidence;
    VoiceOver's own words, which the punctuation and number settings leave alone; "When number of rows change under
    VoiceOver cursor");
  - the text of the status (`role="status"`) it is in as it changes ("When status text changes under VoiceOver
    cursor"). A status is a polite live region, which VoiceOver's live region speech says already: the text is said
    only for one that isn't live (`aria-live="off"`), so it is never said twice.

  Apple's guide says VoiceOver announces these changes by default, so not Do Nothing ([Hear changes in progress or
  status](https://support.apple.com/guide/voiceover/vo14110/mac): "By default, VoiceOver announces when the progress
  bar or status text in the VoiceOver cursor changes"). It gives both a spoken example ("Installation 45 percent
  completed") and a ticking sound (Play Tone), and Speak Text / Speak Update is taken over Play Tone (medium-low
  confidence). TetraLogical's test (VoiceOver with Chrome 139, macOS 15.5,
  [VO-mac.html](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)) notes "VO does not announce
  the new value of the progress bar if the `value` attribute is updated"; it doesn't say where the VoiceOver cursor
  was, and a tester changing the value from a button leaves the cursor on the button, outside this setting, so Apple's
  default is kept over it. Apple says nothing of the row count: Speak Update is taken as its default (low
  confidence). Apple prints none of the words. The preset's `VoiceOverStatusChanges`, `VoiceOverProgressChanges` and
  `VoiceOverRowChanges` (`session.SetVoiceOverStatusChanges` and the others) set Play Tone, which records
  VoiceOver's sound, `(sound: status tone)`, `(sound: progress tone)`, `(sound: rows tone)` (names of low
  confidence), or Do Nothing. NVDA is unchanged: its progress bar beeps and focus speech are its own.
- **Keys and a table row's header** (the rest of Verbosity > Announcements,
  [Announcements tab](https://support.apple.com/guide/voiceover/announcements-tab-cpvouverbann/mac); `session/vokeyannounce.go`):
  - "Announce when the Caps Lock key is pressed" ("Hear when you press the key that makes all letters uppercase"):
    Caps Lock toggling makes it say "caps lock on" / "caps lock off", in any NVDA mode, beside NVDA's own report.
    Apple states neither the default nor the words: on, and these words, are what users commonly report
    (medium-low confidence). Num Lock and Scroll Lock, which a Mac keyboard lacks, say nothing in VoiceOver's feed.
    `Preset.VoiceOverCapsLockOff` (`session.SetVoiceOverCapsLock(b, false)`) turns it off.
  - "Speak text under mouse after delay" ("Have VoiceOver wait for several seconds before speaking the text that's
    under the pointer"): a `hover` that leaves the pointer on an item, with the Mouse pointer setting "ignores" (the
    default) or "follows", makes VoiceOver say the item as VO+Fn+F5 describes it ("Settings", "heading level 1"), in
    any NVDA mode, the VoiceOver cursor and keyboard focus staying where they were ("moves" already says it, moving
    the cursor). Apple states no default; it is taken as on, since a High Sierra setup guide has users uncheck it so
    VoiceOver stays quiet as the mouse moves (medium-low confidence). The item said last under the mouse in the tab,
    hovered again, and a hover over only the web area (the page's, or a frame's blank part) say nothing (both low
    confidence). The delay is no timer: the speech is cut off as any of VoiceOver's is (a VoiceOver key, a cursor
    move). NVDA's mouse tracking is unchanged, and neither screen reader cuts the other off.
    `Preset.VoiceOverSpeakUnderMouseOff` (`session.SetVoiceOverSpeakUnderMouse(b, false)`) turns it off.
  - "Announce when a modifier key is pressed" ("Hear when you press a modifier key"): with
    `Preset.VoiceOverModifierKeys` (`session.SetVoiceOverModifierKeys(b, true)`; off by default, low confidence),
    a `press` of `Shift`, `Control`, `Alt` or `Option` (`Opt`) or `Meta` (Command) alone says "shift", "control",
    "option", "command" (low confidence, in `voWords`). `Option` alone is the Mac's key, pressed as Alt; `Alt` alone
    is Windows' too, which also focuses Chrome's app menu button for NVDA (see Chrome's toolbar and app menu below).
  - "Speak header when navigating across a table row" ("Hear header text in a table row"; taken as on by default):
    with `Preset.VoiceOverTableRowHeaderOff` (`session.SetVoiceOverTableRowHeader(b, false)`;
    `preset.VoiceOverOptions.TableRowHeaderOff`), a cell reached across its row (focus, the active descendant or the
    VoiceOver cursor coming from another cell of the same row) leaves out its column's header text: "Oslo row 2 of 3,
    column 3 of 3" (the VoiceOver cursor: "Oslo column 3 of 3"). A cell reached from another row, or from outside the
    table, still says it, and VO+C reads it.
  - "Automatically speak text in dialog boxes" ("Hear labels and other text in dialogs"; taken as on by default):
    with `Preset.VoiceOverDialogTextOff` (`session.SetVoiceOverDialogText(b, false)`), a JavaScript dialog, the file
    chooser's Open dialog (and its "File not found" box) and Chrome's permission prompt say, as they open, only the
    focused control as any focus change says it ("OK", "button"; `prompt()`'s field "Name?", "Ann", "edit text"),
    leaving out the dialog's title, "dialog" (the file chooser's "sheet") and its message. VO+ArrowRight / VO+ArrowLeft still reach them. Apple
    prints no words for off: this reading is of medium-low confidence. NVDA's dialog speech doesn't change.
  - "Speak size and position in" ("Choose how you want to hear size and position: Inches, Millimetres, or Points"):
    `Preset.VoiceOverSizeUnits` (`session.SetVoiceOverSizeUnits`), `"inches"`, `"millimeters"` or `"points"`, is the
    unit of VO+Fn+F4 twice (the insertion point), VO+Fn+F5 twice and three times (the pointer) and VO+Fn+Command+F3 /
    F2 (an item's or the window's size and position), below. Apple doesn't print the default: its own example
    ("Insertion point is two inches right, five inches down from top-left corner of edit text") and users'
    reports ([AppleVis](https://applevis.com/forum/macos-mac-apps/help-obtaining-positional-info-documents)) use
    inches, so `""` is Inches (medium-low confidence). A CSS pixel is taken as a macOS point (zoom 100%), an inch as
    72 points (the user-space point) and a millimetre as an inch / 25.4. Inches are said to two decimals, millimeters to one and points whole, trailing zeros dropped, as real VoiceOver speaks decimals ("0.39 inches", "1.7 millimeters"; Apple's "two
    inches" is only an example), low confidence, kept in `voWords` and `voLength`: "width 3 inches, height 1 inch", "width 70.6
    millimeters, height 14.1 millimeters", "width 200 points, height 40 points".

  All five are VoiceOver's alone: NVDA's toggle key report ("caps lock on", in every mode it had it), its lowercase
  beep and its table speech are unchanged.
- Apple's [interaction commands](https://support.apple.com/guide/voiceover/cpvokys07/mac) on the item under the cursor
  (a static text's element). None says anything itself but as noted; what the page does is heard as any change:
  - **VO+Shift+Space** ("Click the mouse") clicks the mouse at the centre of the item, scrolled into view: a real
    click, with pointer events, unlike VO+Space's accessibility press; the pointer stays there (NVDA's mouse tracking
    doesn't hear it). Pressed again right after (VO-Shift-Space-Space), a double-click.
  - **VO+Command+Shift+Space** ("Perform a sticky mouse down or mouse up") is the sticky mouse, for dragging: the first
    press moves the pointer to the centre of the item, scrolled into view, and holds the mouse button down there; the
    second moves it, still down, to the centre of the cursor's item then (VO-arrows in between move the cursor) and
    lets it go, so the page gets a real drag, with pointer and drag events (an HTML `draggable` item drops). Neither
    press says anything, and NVDA's mouse tracking doesn't hear the moves.
  - Drag and drop ([Apple](https://support.apple.com/guide/voiceover/vo14056/mac)): **VO+Comma** ("Mark an item for
    drag and drop") marks the item under the cursor, per tab. Move the cursor (VO-arrows) to the target, then
    **VO+Period** ("Drop the marked item on the cursor location"), **VO+<** / VO+Shift+Comma ("… in front of the
    cursor location") or **VO+>** / VO+Shift+Period ("… after the cursor location") drags it there: the mouse button
    is pressed at the marked item's centre (scrolled into view), moved, still down, and let go at the centre of the
    cursor's item, or just inside its top left / bottom right corner for VO+< / VO+> (where Apple doesn't say: low
    confidence). The page gets a real drag, with pointer and drag events (an HTML `draggable` item drops), as with the
    sticky mouse. The cursor stays where it is, and the item stays marked for another drop until another item is
    marked, a new document loads, or the item is removed or hidden. Neither key says anything; with nothing marked a
    drop plays the not-found sound (low confidence). Holding VO+Comma for the Drag and Drop menu of modifiers isn't
    simulated. "Drop Marked Item" has no key: a User command set (`VoiceOverCommands`) can give it one, and the
    Commands menu runs it; VoiceOver then asks for a hot spot's number ("Press the number key for the hot spot", low
    confidence), and the number key drops the marked item on that hot spot, the cursor staying where it was. NVDA
    hears only what the page does with the drag.
  - **VO+Return** ("Select a menu or list item") clicks an option, list item, menu item or tree item; anything else
    is left alone.
  - **VO+Command+Return** ("Start multiple selection in a list or table, and select each item") on a selectable item
    (an option, row, grid cell or tree item of a list box, grid, tree grid or tree, or an item Chromium gives a selected
    state; on a plain list item or table cell it does nothing) starts multiple selection there, which
    "temporarily turns cursor tracking off" (as VO+Shift+Fn+F3 does; what it was is kept), and selects the item.
    While it is on, VO+Command+Return toggles the item under the cursor ("Deselect an item: Press VO-Command-Return"),
    and **VO+Command+F4** ("VoiceOver deselects all items except the one in the VoiceOver cursor") deselects the
    list's other selected items; off it, VO+Command+F4 does nothing (VO+Fn+Command+F4 is still "Move the keyboard
    focus to the VoiceOver cursor"). Escape or Fn+Tab (which still reach the page), VO+Shift+ArrowUp out of the list,
    the cursor leaving it any other way, or a new document stop it, cursor tracking back as it was (unless
    VO+Shift+Fn+F3 changed it meanwhile; that choice is kept). Chrome on macOS
    has no settable `AXSelected` or `AXSelectedRows` (`ax_platform_node_cocoa.mm` has them as getters only, and no
    `kSetSelection` for an option or row), so each selection is a Command-click (Meta; Meta and Control off macOS,
    where Chromium toggles on Control) at the item's centre with real pointer events, which toggles a
    `<select multiple>` option and an ARIA list box's that follows the platform's convention. VoiceOver says nothing
    of its own for any of it (Apple prints no words: low confidence); the selection change is heard as any change,
    and NVDA, which never hears the VO keys, hears only that, through its own rules.
  - **VO+Backslash** ("Open or close a disclosure triangle") clicks a `<summary>` (Chromium's `DisclosureTriangle`)
    or an element with `aria-expanded`, toggling it; its new state is heard as when the page's own key toggles it.
  - **VO+Command+Slash** ("Read additional content") reads the item's custom content: the description Chromium sends
    VoiceOver as `accessibilityCustomContent` (from `aria-describedby` or `aria-description`; a title is the help tag
    instead), labelled "description" as Chromium labels it ("description", "Has no notes"). With none it says nothing.
    It reads it whatever "When an item has more content" (`VoiceOverMoreContent`) is, as that setting leaves Chrome's description alone.
  - **VO+Shift+L** ("Describe an image or photo") says an image's name, or "No description" for an image without one
    (low confidence on the wording); on anything else it says nothing. Real VoiceOver describes the image with Apple
    Intelligence (Apple's
    [VoiceOver Recognition](https://support.apple.com/guide/voiceover/voiceover-recognition-category-vocbaf20181f/mac);
    less detailed with On-Device Mode on; Apple doesn't say whether the alt text is left out or read too). The
    simulation has no vision model and substitutes the accessible name, and the result says so.
  - **VO+Shift+R** ("Open the image recognition menu", new in macOS 27:
    [AFB](https://afb.org/watchos-macos-features-27), [AppleVis](https://www.applevis.com/blog/macos-golden-gate-new-features-changes-improvements-bugs-blind-low-vision-users))
    opens the image recognition menu, as the Actions menu opens: VoiceOver says its name and first item ("Image
    Recognition", "Image Description"). ArrowUp / ArrowDown move through Image Description, Screen Description and
    Ask About Image, typing filters, Return (or Space) runs the selected item and Escape (or Fn+Tab) closes it; keys
    go to it while it is open, reaching neither the page nor NVDA. Image Description is VO+Shift+L. Screen
    Description (a description of the whole screen; Apple doesn't say how it works) and Ask About Image (a typed
    question about the image, answered with Apple Intelligence) need a vision model the simulation lacks: they say nothing,
    and the result says they aren't simulated and what VoiceOver would do. Apple prints neither the menu's title nor
    what it says as it opens: low confidence, in `voWords`. NVDA is unchanged.
  - **VO+Command+Space** opens the **Actions menu** with the item's actions as Chromium gives them
    (`ax_platform_node_cocoa.mm`, in its order): Press for a clickable item (a link, button, form control, …, and
    any element with a click, mousedown or mouseup listener of its own, as a `<div onclick>`: Chromium adds Press when
    `HasImplicitAction`, `AXNodeData::IsClickable()`, is true; VoiceOver says such an element "clickable", see
    VoiceOver's wording below; a `<span>` inside a clickable `<div>` gets Blink's `kClickAncestor`, which isn't, and
    has none), Decrement and Increment for a slider or spin button, Show menu for a pop-up button or `<select>`. VoiceOver says
    "Actions" and the first action; ArrowUp / ArrowDown move through it, Return (or Space) performs the selected one
    (Press and Show menu as VO+Space does, Increment / Decrement step a native slider's value, firing `input` and
    `change`, or send an ARIA one the arrow key Chromium synthesizes), Escape closes it. Like the rotor, keys go to it
    while it is open. An item with none says nothing. The words (medium to low confidence: Apple doesn't print them)
    are in one table, `voWords`. After them come the item's **custom actions**, one for each of its `aria-actions`
    targets (the attribute's IDREFs, or `ariaActionsElements` on the element or its `ElementInternals`), named by
    the target's accessible name: Chromium on macOS gives them VoiceOver as `NSAccessibilityCustomAction`s
    (`accessibilityCustomActions` in `ui/accessibility/platform/browser_accessibility_cocoa.mm`, keyed on
    `kActionsIds`; `aria-actions` ships on desktop in Chrome 151), each named by the target's name, and its handler
    does the target's default action. So `<div role="tab" aria-actions="close1">Inbox <button id="close1"
    aria-label="Close">x</button></div>` lists "Press" then "Close", and Return on "Close" clicks the close button,
    focusing it and clicking it, as Chromium's default action does; focus moves to the target and the VoiceOver cursor follows it. The targets are those
    Chromium keeps (Blink's `ActionsForSerialization`: each once, named, clickable, focusable and not ignored; a
    role such as generic or paragraph has none), read from Chromium's tree (its `actions` property) for the focused
    element, its active descendant and the item the VoiceOver cursor lands on (`AXState.Actions`, not in the JSON);
    one with no name is dropped, as Chromium drops it. The item's hint says "Actions available" (see Hints). NVDA is
    unchanged: its Windows mapping of `aria-actions` (IA2 / UIA) is a separate question, and it gets none of this.
  - **Chrome's window, above the web area** (`session/vowindow.go`). Apple: "To exit an area or group, press
    VO-Shift-Up Arrow", "press VO-Shift-Escape to jump to the top level of the app you're in"
    ([keyboard commands](https://support.apple.com/guide/voiceover/control-your-mac-with-keyboard-commands-vo2681/mac)).
    **VO+Shift+ArrowUp** at the page's top level (interacting with no group), and **VO+Shift+Escape** ("Jump to the top level") from
    anywhere in the page, unwinding every level at once (a control or table VoiceOver interacts with too), play
    `(sound: stop interacting)` and say "out of web content", as VO+Shift+ArrowUp says "out of <role>" for a group,
    then the web area as the cursor's item: its title, "web content". The cursor is then on the web area among the
    window's children: the tab strip, the toolbar and the web area, in that order (low confidence, one table,
    `voWindowParts`). There **VO+ArrowRight** / **VO+ArrowLeft** (VO+Shift+ArrowRight / ArrowLeft too, arrow-key Quick
    Nav's Right / Left, the flickRight / flickLeft gestures) move among them, `(sound: boundary)` at either end (cursor
    wrapping as elsewhere). **VO+Shift+ArrowDown** on the tab strip or the toolbar interacts with it
    (`(sound: interact)`): Chromium (`ax_platform_node_cocoa.mm`) gives a views tab list NSAccessibilityTabGroupRole
    ("tab group"), a tab NSAccessibilityRadioButtonRole with NSAccessibilityTabButtonSubrole ("tab") and the toolbar
    NSAccessibilityToolbarRole ("toolbar"). Tabs are said "<title>", "selected" for the active one, "tab", "1 of 2";
    the toolbar's controls are NVDA's toolbar's (Back, Forward, Reload, the address bar, Downloads once there are
    downloads, the app menu button), in VoiceOver's wording: "Back", "dimmed", "button" with no page to go back to,
    "Reload", "button", "Address and search bar", the address, "edit text", "Chrome", "menu pop-up", "button".
    VO+Shift+ArrowUp (or VO+Shift+Escape) stops interacting: "out of toolbar", then "toolbar". **VO+Space** activates
    a tab (heard as a tab switch), presses Back, Forward or Reload (their commands, as Enter on them for NVDA; the
    cursor goes back into the page with focus as it loads), focuses the address bar (all of it selected, spoken as
    Command+L has it; the cursor stays there, and VO+ArrowRight goes on to the next control, focus with it); Downloads
    and the app menu button (Chrome's NSMenu on a Mac) aren't simulated, and a dimmed button does nothing. Keyboard
    focus follows the cursor onto an enabled button: Chrome's toolbar has focus there (plain keys then go to it as
    after F10), silently for NVDA. VO+Shift+ArrowDown on the web area goes back into the page (`(sound: interact)`,
    the cursor's item said again, where it was); so does focus going back to the page (Escape from the toolbar or the
    address bar, a click, a load). Hints say "You are currently on a toolbar, inside of Shop." (the window by its
    title; "inside of a toolbar" for its controls, "inside of a tab group" for a tab), with the item's instructions
    and no web area to exit; the web area's is "You are currently on web content, inside of Shop.", "To enter the web
    area, press Control-Option-Shift-Down Arrow." (egghead's recording, Safari's). The page's other VO commands (the
    rotor, find, VO+A, …), the rotor's gestures and single-key Quick Nav do nothing there, as in Chrome's address bar
    (the result says so). The wording beyond Chromium's roles and names is low confidence, in `chromeUIWords` and
    `preset.VoiceOverWindowHint`. NVDA hears none of the cursor's moves or the toolbar's focus moves (a tab switch or load VO+Space sets off is heard as any is), and its toolbar keys (F10, Alt, Shift+Alt+T) are unchanged.
  - **VO+Shift+S** ("Interact with scroll bars"; Apple's
    [scrolling procedure](https://support.apple.com/guide/voiceover/vo2702/mac)) starts scrolling. Chromium gives VoiceOver no
    scroll bars for a web page's native scrolling, so what it scrolls is this project's mapping: the document, or the
    nearest scrollable ancestor of the cursor's item when it is in one (low confidence). VoiceOver says "Scrolling" (Apple
    prints no words: low confidence, in `voWords`). Then ArrowUp / ArrowDown / ArrowLeft / ArrowRight scroll (40 pixels,
    Chrome's own arrow step), PageUp / PageDown a page vertically, Shift+PageUp / Shift+PageDown a page horizontally,
    silently; at the limit `(sound: boundary)` ("a sound effect means you can't scroll any farther"). Escape or Fn+Tab
    stops. "Other VoiceOver commands are unavailable while you scroll": every key (a type action's characters too) goes
    to VoiceOver and reaches neither NVDA nor the page, as the rotor's keys; the scrub gesture is Escape. NVDA hears only
    what the page does when it scrolls (`session/voscroll.go`).
  - **VO+Shift+M** ("Open a shortcut menu", AXShowMenu: Chromium's `kShowContextMenu`) dispatches a `contextmenu` event
    (right button) at the centre of the item, as a right-click fires it. If the page cancels it, Chrome opens no menu
    (the result says so) and the page's own menu is heard as any change. Otherwise Chrome opens its context menu for
    that item, not for keyboard focus: a link's, a text field's, a selection's or the page's, as for NVDA, but the Mac's
    NSMenu: the Mac's titles ("Open Link in New Tab", "Copy Link Address", "Back", "Reload", "View Page Source",
    "Inspect"), no key equivalents (a Mac context menu shows none) and no access letters. VoiceOver says "menu" and the
    first enabled item, each item as its title then "menu item". ArrowUp / ArrowDown move between the enabled items,
    wrapping; letters typed close together, or in one `type` action, select the first enabled item starting with them
    (type-select); Return or Space chooses, and the items do what NVDA's do (Open Link in New Tab opens a background
    tab): Print… opens Chrome's print preview as Command+P does (VoiceOver saying "Print", "dialog", "Print",
    "button"), and a text field's Undo, Redo, Cut, Copy, Paste, Paste and Match Style (the clipboard's plain text, as
    Paste) and Select All run Chrome's editing commands on it, the page getting its `cut` and `paste` events and able to
    cancel them. Focus stays in the field, and VoiceOver echoes the change as after Command+Z, Shift+Command+Z,
    Command+X, Command+V or Command+A (from the field's value change Chromium posts, `computeTextEdit`): the pasted
    text, the cut or undone text as "When deleting text" has it, the selection; Copy says nothing. The result says what
    happened, as Windows' does ("Chrome's context menu: chose Cut, which cut "apple pie" to the clipboard…"), a cancelled
    `cut` or `paste` too; Escape closes, focus back where it was, VoiceOver saying nothing more. Every key goes to the menu, reaching
    neither NVDA nor the page; NVDA hears only what a chosen item does to the page. Only "Search with Google Lens" and
    VoiceOver's "menu" / "menu item" are low confidence (`chromeMenus`, `chromeUIWords` in `session/chromeui.go`); the
    Mac's own items (Look Up, the text services) aren't simulated. On a pop-up button (a button with `aria-haspopup` other
    than false) or a native `<select>`, AXShowMenu is the default action instead (Chromium's
    `AlsoUseShowMenuActionForDefaultAction`, as the Actions menu's Show menu): VO+Shift+M presses it as VO+Space does, no
    `contextmenu` event fires and Chrome's context menu doesn't open. A closed `<select>` opens its Mac menu ("menu", "3
    items", the selected option, "checkmark"), a menu button is clicked and the page's menu is heard as any change; a
    disabled `<select>` is pressed too (Chromium finds it clickable by its role), which does nothing. An editable combo box
    or an ARIA `combobox` isn't a pop-up button and still gets the context menu.
- **VO+A** reads from the cursor to the end of the document, groups' items included; the cursor ends on the last item.
  Cut off in the same batch (Control, a VO or Quick Nav key, a typed key, focus moving, an assertive live region or
  alert, a high-priority `ariaNotify`), the cursor is left on the item VoiceOver was reading, with no timing model the
  reading's first, as the page's auto-speak leaves it too: `VO+A, Control, VO+ArrowRight` goes on to the item after it,
  while a VO+A heard in full (the batch ended, or a `wait`) keeps the cursor on the last item. Focus doesn't move.
  Medium-low confidence: Apple's [Read text](https://support.apple.com/guide/voiceover/vo2706/mac) doesn't say where
  the cursor stops.
  **VO+B** reads from the top of the document to the cursor's item, the cursor staying (see the rotor's web commands
  below, with the sentence keys VO+Command+PageDown / PageUp).
- **VO+L / VO+P / VO+S / VO+W / VO+C** read the line (a static text's first drawn line; an element's text), the
  paragraph (the paragraph, heading, list item or cell around the item), the sentence, the word and the character at
  the start of the item. VO+W pressed again right after spells the word, a third time phonetically ("foxtrot",
  "romeo", …); VO+C again says the character phonetically ("alpha"). VO+L, VO+P and VO+S (and VO+Command+PageDown /
  PageUp) announce a link by saying "link" before its text: "Read the link terms before you sign". This is VoiceOver
  Utility's Verbosity > Text "When encountering a link/attachment" set to Speak
  ([Text verbosity](https://support.apple.com/guide/voiceover/cpvouverbtext/mac)). Apple doesn't state the default;
  Speak is taken as it (medium confidence). VO+W and VO+C read the word and character as they are, without "link". The
  preset's `VoiceOverLinks` (`session.SetVoiceOverLinks`), or the Verbosity rotor's Links list (VO+V), set to Do
  Nothing drops the "link" ("Read the terms before you sign"); Play Tone says "(sound: link tone)" in its place, an
  item of its own; Change Pitch ("Hear the link text or attachment name in a different voice pitch") says the link's
  text after a "(different pitch)" item, its pitch marker ("Read the", "(different pitch)", "terms before you sign").
  Apple gives no direction for that pitch, so the marker is neutral (low confidence).
- **VO+T** ("Speak text attributes", [text commands](https://support.apple.com/guide/voiceover/cpvokys06/mac)) says the
  attributes of the text at the cursor (the first text in its item, else the item's element): its size, then bold,
  italic, underline, strikethrough, its colour when it isn't black and "misspelled" for a spelling marker (a page's
  `spelling-error` highlight or Chrome's own spell checker's marker, in a text field's text too), as
  "16 point, bold" or "16 point, strikethrough, bright red text color". The facts are those NVDA+F reads (the computed
  style at the text, its colour named as `preset.NVDAColorName` names it), as Chromium hands them to VoiceOver in its
  attributed string (`ax_platform_node_cocoa.mm`: size, bold, italic, colours, underline, strikethrough, the
  misspelled marker). There is no font name: Chromium leaves the font family and name out (a TODO, crbug.com/41456329),
  so VoiceOver with Chrome can't say one, unlike the "bold, 16 point Helvetica" users report from other apps. Apple
  publishes no wording: the words are of low confidence, kept in `voWords`. The size is Chromium's CSS pixels said as
  "point" (its Cocoa node passes the pixel size on unconverted; only IA2 converts to points), so body text is "16
  point"; bold is a font weight of exactly 700 (`TextStyle::kBold`), so 600 and 900 are not bold. The cursor stays;
  NVDA hears nothing.
- **VO+Shift+PageDown / VO+Shift+PageUp** ("Read the next / previous paragraph",
  [text commands](https://support.apple.com/guide/voiceover/cpvokys06/mac)) read the next / previous paragraph from
  the cursor's item, as VO+P splits it (the paragraph, heading, list item or cell; an item outside one is its own),
  at the punctuation level and with the link word as VO+P has them. The cursor moves to that paragraph's first item,
  without focusing it; a group (a list, …) isn't a paragraph itself, its items are. At the first or last
  paragraph of the page the cursor stays, with VoiceOver's boundary sound, `(sound: boundary)` (Apple doesn't say;
  medium confidence).
- **VO+Shift+A** ("Select all text in the VoiceOver cursor") selects the text of the cursor's item in the page (a DOM
  Range over it; the page's own selection) and says it, then "selected", as VoiceOver's selection echo does. In a
  focused text field it selects all the field's text, echoed as any selection change there ("Ann Lee", "selected";
  nothing when it was all selected already). NVDA doesn't hear the key, but in a field its auto select detection
  hears the selection change, as it hears a script's `select()`.
- **Tables** ([Navigate tables](https://support.apple.com/guide/voiceover/mchlp2723/mac),
  [webpage tables](https://support.apple.com/guide/voiceover/webpage-tables-vo27958/mac)): VO+Shift+ArrowDown on a table, grid or
  tree grid lands on its first cell (VO+Shift+ArrowUp from a cell goes back to the table). With the cursor on a cell,
  VO+ArrowDown / VO+ArrowUp move up and down its column and, while VoiceOver is interacting with the table
  (VO+Shift+ArrowDown), VO+ArrowRight / VO+ArrowLeft along its row. A column with nothing in any cell is passed over
  "unless table verbosity is set to High" (Apple): the table verbosity is the "table" control of Verbosity > Speech >
  Additional options (`preset.VoiceOverControlTable`), else the default speech verbosity, which is High by default
  ([Speech tab](https://support.apple.com/guide/voiceover/speech-tab-cpvouverbgeneral/mac)). So at the defaults the
  cursor stops in a blank column, said as any empty cell is ("column 2 of 3"), and at Medium or Low it passes over it
  (`voSkipBlankColumns`). Medium-low confidence: Apple doesn't say whether "table" is its own entry in Additional
  options. A table walked into with VO+ArrowRight
  (VoiceOver entering the page's groups on its own) is walked on through, cell by cell, then stops on "end of table"
  after its last cell (a stop of its own, without the table's name; see Grouping behavior) and goes out from there:
  VO+ArrowRight goes from the table straight to its first cell, a `<caption>` the table is named from (it is the
  table's name) and the rows (`<tr>`, `role="row"` of a table or grid, not a focusable row or a tree grid's) being
  no stops. VO+Home / VO+End go to the table's first / last cell, VO+Command+Y /
  VO+Command+Shift+Y to the same row of the next / previous column. Each cell, header cells included, says what
  changed since the cell VoiceOver spoke before: "row R of N" and its row's header text when the row changed (not
  entering the table), its column's header text when the column changed (not for a column header itself), its
  content, then "column C of M" when the column changed; a header cell says no "column header" / "row header"
  (Chromium gives VoiceOver every header cell as a cell, AXCell). So VO+ArrowRight from a captioned table says "Region
  column 1 of 3", "Q1 column 2 of 3", "Q2 column 3 of 3", then "row 2 of 3 Region Europe column 1 of 3", "Q1 1,000
  column 2 of 3", and VO+ArrowDown "row 3 of 3 America 2,000", as real VoiceOver with Chrome does (recorded on macOS
  27.2.1 and 26.7.3; `cursorCellVoiceOver` in `preset/table_voiceover.go`). Not measured, so inferred: where the row
  header goes when the column changes too (before the column header), a captionless table, `aria-rowcount` /
  `aria-colcount`, and the settings below. The hint after a header cell still names its role. At the table's edge the cursor stays, with VoiceOver's boundary sound, `(sound: boundary)`. Interacting with
  a table and stopping play the interact sounds, as for a group.
- **VO+R** says the cell's row header, pressed again right after reads the row from the cursor to its end;
  **VO+C** says its column header, again reads the column from the cursor down (outside a table VO+C is the
  character, as above); **VO+Shift+T** says "row 3 of 3, column 2 of 3", again the table's size, "3 columns,
  3 rows". The cursor stays. Outside a table's cells VO+R, VO+Shift+T and VO+Command+Y do nothing, said in the
  result; VO+ArrowUp / VO+ArrowDown move by the rotor's list (below).
- **VO+|** (VO-Vertical Line, "Jump to the sort button in a column header"; Apple's
  [navigation commands](https://support.apple.com/guide/voiceover/cpvokys04/mac) and
  [Navigate tables](https://support.apple.com/guide/voiceover/mchlp2723/mac): "Press VO-Vertical Line to jump to the
  sort button in a column header, then press VO-Space bar") moves the cursor from a cell to the first button inside a
  column header of its column, from the top, or, with none, to a header with `aria-sort` itself, and says it; focus
  follows onto the button, which says the header it enters ("Title", "column header", "sort up", "Title", "button").
  VO+Space after VO+| presses that button (a control that only keeps focus in the cell isn't pressed). In a column
  with neither, or off a table's cells, VoiceOver plays `(sound: not found)` and the cursor stays. Write it `VO+|`:
  Shift with it (`VO+Shift+|`) is the page's statistics. When the cell's row has a row header too (`role="rowheader"`,
  `<th scope="row">`), VO+| opens a small header menu instead (Apple: "If a row header also exists, pressing
  VO-Vertical Line displays a menu where you choose a column or row header ... Press VO-Right Arrow until you hear the
  header you want, then press the Space bar"): it lists the column header, then the row header, each said by its text
  and role ("Math", "column header"; "Ann", "row header"); VO+ArrowRight / VO+ArrowLeft move through it, Space (or
  VO+Space, Return) goes to that header's sort button (the first button inside it, else the header with `aria-sort`)
  as VO+| does, `(sound: not found)` when it has neither, and Escape closes it, the cursor staying. While it is open
  the keys go to it, as to VoiceOver's other menus. Apple prints no words for its title: "Headers" is said before the
  first entry (low confidence). VO+| again with the cursor still on the sort button, or its header, goes back to the
  cell it left (Apple: "When you're done sorting columns, press VO-Vertical Line"), said as the table cursor says a
  cell ("row 2 of 3", "Alpha"), focus following when the cell can take it; moving off the header any other way
  forgets that cell. Apple writes the menu and the press to go back for tables in general, with app tables in mind
  (low confidence on the web). NVDA hears only the focus moves.
- **VO+ArrowUp / VO+ArrowDown** ("Move the VoiceOver cursor up / down") outside a table's cells and a control
  VoiceOver is interacting with move to the previous / next item of the rotor's current list, in DOM order, as
  VO+Command+ArrowUp / ArrowDown and arrow-key Quick Nav's Up / Down do: VoiceOver Utility's Web > Navigation
  ([Navigation tab](https://support.apple.com/guide/voiceover/navigation-tab-cpvouwebnavigation/mac))
  navigates webpages by DOM order by default, where "Moving up and down in DOM mode is based on items included in the
  VoiceOver rotor when viewing webpages" (navigating by grouping items, they move by the screen instead: see
  **Grouping items** above). The list is the one VO+Command+ArrowRight /
  ArrowLeft or VO+U last chose; before any choice, the first, Headings (Apple doesn't say which: low confidence). The
  item is focused or spoken as a rotor jump does it. With none that way the cursor stays and VoiceOver plays its
  not-found sound, `(sound: not found)`, as its other jumps do (Apple doesn't say: low confidence); on Headings with
  the cursor on no heading it says "Heading not found" instead, as the find commands do.
- **VO+J** ("Jump to a linked item (for example, from a message in the Mail messages list to the message preview)") moves the cursor to the first of the item's linked elements, as Chromium fills
  `AXLinkedUIElements` (`accessibilityLinkedUIElements` in `ax_platform_node_cocoa.mm`, in its order): its
  `aria-controls` targets, its `aria-flowto` targets, a same-page link's target (an id, an anchor's name, `#top` the
  top of the page), a radio button's group (a named radio input's, by its form; an ARIA radio's radios in its
  `radiogroup`, itself included). A target that isn't an item of its own (a panel) gives its first item. It is said,
  or focused when it can take focus, as a rotor jump; with none VoiceOver plays its not-found sound, `(sound: not found)`.
- **VO+Shift+W** ("Read the visible contents of the window") reads the items with a box in the viewport, in reading
  order, as VO+A reads them; the cursor stays. The viewport is where the cursor's last move scrolled the page (see
  **The VoiceOver cursor scrolls the item it lands on into view**), not the top of the page.
- **Focus and the VoiceOver cursor:** VoiceOver's defaults "keyboard focus follows VoiceOver cursor" and "VoiceOver
  cursor follows keyboard focus" are on
  ([VoiceOver Utility › Navigation](https://support.apple.com/guide/voiceover/navigation-category-cpvounavigation/mac)).
  The cursor landing on a focusable item focuses it, and that focus change is announced as any is, by both readers
  (as the rotor's jumps are), saying the item, with anything else it sets off (a live region a focus handler updates);
  VoiceOver doesn't say the item again. Focus moving any other way (Tab, a
  click, the page's script) brings the cursor to the focused element at the next `VO+` key, inside the groups around
  it.
  - **VO+Shift+Fn+F3** ("Temporarily turn cursor tracking on or off") turns both off for the tab, and on again, saying
    "Cursor tracking off" / "Cursor tracking on" (Apple doesn't print them: low confidence; in `voWords`). While it is
    off the cursor stays where VoiceOver's keys put it when focus moves, and the cursor landing on an item (VO-arrows,
    the rotor, find, VO+J) doesn't focus it, VoiceOver saying the item itself. It is the tab's, and lasts across its
    page loads.
  - **VO+Shift+Fn+F4** ("Move the VoiceOver cursor to the keyboard focus") moves the cursor to the focused element
    and says it (with nothing focused, to the web area: "<title>", "web content"); **VO+Fn+Command+F4** ("Move the
    keyboard focus to the VoiceOver cursor") focuses the cursor's item if it can take focus, the focus change heard as
    any is (an item that can't: nothing happens, said in the result). Both work with tracking on or off.
  - **VO+Shift+Fn+F5** ("Move the VoiceOver cursor to the mouse pointer") moves the cursor to the item under the
    pointer (where the last `hover`, NVDA's mouse keys or VoiceOver's own pointer moves left it), saying it, or
    focusing it when it can take focus, as any cursor move; with no item there, to the web area ("<title>", "web
    content"). **VO+Fn+Command+F5** ("Move the mouse pointer to the VoiceOver cursor") moves the real pointer to the
    centre of the cursor's item, scrolled into view, without clicking: the page gets mouseover / mouseenter, so a menu
    or tooltip that opens on hover opens, heard as any change. VoiceOver says nothing for the move, and NVDA's mouse
    tracking doesn't hear it (as VO+Shift+Space's).
  - **VO+Fn+F6** ("Read the selected item") reads the selected text: the focused text field's, or the page's (the
    selection NVDA+Shift+ArrowUp reads outside browse mode); with nothing selected, the not-found sound, `(sound: not found)`.
  - Fn plus a number key stands in for the function key here too (`VO+Shift+Fn+3`, `VO+Fn+Command+4`, `VO+Fn+6`),
    and Fn with an arrow for Home / End / PageUp / PageDown (`VO+Fn+ArrowRight` for `VO+End`).
- **Page load** (`session/pageload.go`): when the active tab's top document finishes loading (`goTo`, a link, a
  reload; not an iframe, not a fragment change), the tab's VoiceOver cursor starts over. Chromium posts load-complete
  (`kAXLoadCompleteNotification`) on the root web area, and VoiceOver "responds to this notification by changing
  focus" ([`browser_accessibility_manager_mac.mm`](https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/platform/browser_accessibility_manager_mac.mm)):
  unless the page put focus on an element (the cursor then follows focus there, and the focus change speaks), the
  cursor goes to the web area and VoiceOver says, as its alone, the page's title then "web content" (VoiceOver's word for
  the web area, not Chromium's role description "HTML content", as VO+Fn+F3 says it; medium-high confidence). Then, as VoiceOver Utility's
  [Web › General](https://support.apple.com/guide/voiceover/general-tab-cpvouwebpageloading/mac) "When loading a new
  webpage" options have it:
  - `Preset.VoiceOverSpeakSummary` (`session.SetVoiceOverSpeakSummary`), "Speak webpage summary": after the title and
    "web content", the page's items counted from the rotor's lists, worded as Apple's example "The Apple -
    Accessibility page has 14 headers 52 links 8 window spots 1 form control" (the same in the
    [10.9 guide](https://help.apple.com/voiceover/info/guide/10.9/English.lproj/_1199.html), "a summary (statistics)
    of the items on a webpage"): "The <title> page has", the page's title as spoken on load (without one, its address
    as VO+Fn+F2 says it), then each list's count, separated by spaces. Apple: "the summary is based on the items
    selected in the Web Rotor tab", and "The items you include in the VoiceOver rotor determine the details VoiceOver
    speaks in the webpage summary" ([vo15219](https://support.apple.com/guide/voiceover/vo15219/mac)), so every list
    `Preset.VoiceOverWebRotor` has is counted, in its order, and one it leaves out isn't. A list is worded by its rotor
    name in lower case, singular for 1 ("1 link", "8 window spots", "2 radio groups", "5 static text", "1 non-visited
    link", "3 auto web spots", "2 lines"), but Headings
    as "header" / "headers", Apple's word. A list with no items is left out (Apple's example has no tables, though
    the default rotor includes them); with none counted the sentence is "The Shop page has", and with no lists in the
    rotor nothing is said. Window Spots counts the web spots you created and the auto web spots. Medium confidence on
    the wording: Apple gives one example, worded the same in two guides.
  - `Preset.VoiceOverAutoSpeak` (`session.SetVoiceOverAutoSpeak`), "Automatically speak the webpage": the page read
    from the top as VO+A reads it, the cursor ending on the last item read.

  Apple doesn't state their defaults; both are taken to be off (low confidence), and the agent's prompt says when a
  preset turns one on.

  A sweet spot set on the tab and URL (VO+Command+Shift+} pressed twice, below) moves the cursor there instead, after
  the title, "web content" and the summary, whatever the Initial position setting, and VoiceOver says its item as the
  cursor does (Apple doesn't say what is spoken: low confidence); focus doesn't move, so NVDA hears nothing of it.
  With automatic speaking on, the page is read from the sweet spot to the end, not from the top. Apple's 10.7 guide
  ([Appendix B](https://help.apple.com/voiceover/info/guide/10.7/English.lproj/_1126.html), "position the VoiceOver
  cursor on the first item or the sweet spot (if one exists) in the webpage when the webpage opens";
  [Chapter 6](https://help.apple.com/voiceover/info/guide/10.7/English.lproj/_1134.html), "VoiceOver starts reading
  from the sweet spot") and 10.11 guide ([web spots](https://help.apple.com/voiceover/info/guide/10.11/en.lproj/vo27959.html))
  describe it, but the current Web › General page no longer mentions it: medium confidence. A reload or another page
  and back makes new nodes, so the sweet spot is kept by its place in the document too (the nearest element with an
  id, then each element's tag and nth-of-type below it, as Apple's VoiceOver finds "a new one that closely matches the
  original one"); a sweet spot inside a frame or a shadow root isn't carried over. Without one, or when its place is
  gone, the page loads as above.

  While the page loads, before that, `Preset.VoiceOverPageLoading` (`session.SetVoiceOverPageLoading`), "While a
  webpage loads", has VoiceOver speak the load's progress, Apple's stated default ("By default, VoiceOver speaks the
  percentage of the webpage that is loaded"), play a tone (`"play tone"`), or do nothing (`"do nothing"`, the
  behaviour before this setting). Chromium hands it the progress on the root web area as `AXLoadingProgress` (0 to 1,
  the tree data's `loading_progress`) and `AXLoaded`
  ([`ax_platform_node_cocoa.mm`](https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/platform/ax_platform_node_cocoa.mm)).
  VoiceOver says "<N>% loaded" ([users report "90% loaded"](https://applevis.com/forum/macos-mac-apps/fix-safari-issue-90-loaded-90-loaded)),
  "90 percent loaded" in its feed (medium-low confidence); Play Tone plays "(sound: page loading tone)" (low confidence
  on the name; WebKit bug 268772's percentage spoken despite Play Tone isn't simulated). How often VoiceOver samples
  the progress isn't published: taken as once a second from the navigation's start, so a load of a second or less
  says nothing extra. Each utterance is VoiceOver's alone and cut off by the next and by the load's own speech. The
  action ends only once the page has loaded, so the progress is rebuilt from the page's Navigation, Paint and Resource
  Timing, plus the starts of fetch and XHR noted by wrappers announcerJS puts on `fetch` and `XMLHttpRequest.prototype.send` (a request still pending at the load counts as unfinished) (CDP gives no progress number): an approximation of Blink's `ProgressTracker`, 10% at the start, 10% more
  once the response commits, 10% at DOMContentLoaded, 10% at the first contentful paint, and up to 50% for the tracked
  requests done of those started (Blink counts their bytes, and tracks only high-priority requests that start before the
  page has parsed and painted: navigation, script, link, fetch and XHR requests, CSS-loaded style sheets and fonts, and render-blocking ones here; 90% at most until it has parsed and painted
  with them done, then 100%). Only a load that started in the active tab,
  without the page putting focus on an element, speaks it, whatever NVDA's mode; a back or forward from the back/forward
  cache loads nothing.

  VoiceOver speaks in every one of NVDA's modes, after NVDA's own page load, whose browse mode (the Blind preset's,
  with `EnableOnPageLoad` on) doesn't touch it: VoiceOver is a separate program, and on a Mac Chromium posts
  `kAXLoadCompleteNotification`, and VoiceOver "responds to this notification by changing focus"
  ([`browser_accessibility_manager_mac.mm`](https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/platform/browser_accessibility_manager_mac.mm)). Only a new
  document starts the cursor over: a same-page link moves it to the element the fragment names, a `pushState` route
  keeps it, and another tab has its own. (NVDA follows a same-page link too, reading the target's line: see browse
  mode's same-page links.)
- Any other `VO+` key does nothing (its result lists the keys).

**NVDA's mode.** The `nvdaChangeMode` action sets the simulated NVDA's mode (`session.NVDAMode` reads it, and
`State.NVDAMode` carries it each turn). `Focus` is the default, but `Run` starts the start page in `Browse`, as
NVDA's first focus on a page does (see the page load). NVDA's mode is NVDA's alone: VoiceOver, a separate
program with no such modes, stays on in every one, `Browse`, `Review`, `Input help`, `One-key pass-through`, `Native
selection` and `Sleep` included: its focus speech, live regions, `ariaNotify`, hints, page load, dialogs,
notifications and editing echo (where keys reach the field) are recorded, and its keys work (where a key is both NVDA's and VoiceOver's, NVDA's
browse mode wins, see below). `DescribeAnnouncement` is the same in every mode. `Browse` is simulated in full (see below), and so is `One-key pass-through`
(also NVDA+F2, in any mode, as NVDA's `passNextKeyThrough`): NVDA says "Pass next key through", the next key goes
straight to the page whatever NVDA would do with it (a `type` action's first character, the rest going to NVDA again),
the action's result says so, and NVDA is then back in the mode it was in. `Input help` is simulated too (also NVDA+1,
as NVDA's `toggleInputHelp`): NVDA says "input help on. Press NVDA+1 again to turn it off.", and from then on every
key (and every character of a `type` action) says what it would do instead of doing it, as NVDA's `_handleInputHelp`
does: the key's name as NVDA says it ("shift+h", "ctrl+home", "down arrow", "NVDA+f2"; the NVDA key, Insert or Caps
Lock, is "NVDA", alone too, in every language; a symbol typed with Shift is Shift and its key, as NVDA's `mainKeyName` names
the key by its virtual key: "<" is "shift+,", "?" "shift+/", "!" "shift+1"), spoken at symbol level all whatever
`NVDASettings.SymbolLevel` (`_INPUT_HELP_SPEECH_SYMBOL_LEVEL`: "," is "comma" and "shift+," "shift plus comma", each recorded with the comma symbols.dic keeps after it, "[" "left bracket",
"'" "tick"), then the character it would type, only for a key with no script (`_get_inputHelpCharacter`) and when the two,
as spoken and case-folded, sound different: in focus mode with no command, Shift+H says "shift plus h" then "H", and
"!" "shift plus 1" then "bang". A capital letter or whitespace is spelled (`speakSpelling`: "cap H" with
`SayCapForCapitals`, a beep first with `BeepForCapitals`), anything else spoken at level all. In browse mode every character
key has a script (its quick navigation, or with `TrapNonCommandGestures` on `getAlternativeScript`'s
`script_trapNonCommandGesture`; none with single letter navigation off), so Shift+H says only "shift plus h", "moves to
the previous heading", and Shift+Z "shift plus z". Last comes the description of the command bound to it in the mode NVDA was in, at the user's symbol level, word for word
from NVDA's source ("moves to the next heading", "Activates the current object in the document"; the cursor movement
keys have none there, so only their name). It covers all of NVDA's keyboard commands in the desktop layout, global
ones in every mode and browse mode's in browse mode (the elements list, NVDA+F7, in focus mode too), including those
the simulation doesn't perform (NVDA's other settings dialogs, such as its braille display selection, NVDA+Control+A, ...). In the laptop layout it
describes the laptop keys (see below). Numpad keys get NVDA's names: with Num Lock off ("numpad 8"), as at the start, or on ("num Lock numpad 8", its label "numLock numpad 8" through the builtin dictionary, then the "8" it types; see the toggle keys). Caps Lock and Scroll Lock are named without toggling; Num Lock bypasses input help, toggling. Nothing else happens and no key reaches the page until NVDA+1 again (or
`nvdaChangeMode`) turns it off ("input help off"), back in the mode NVDA was in. With NVDA's braille display on (`Preset.NVDABraille`), each key input help describes is first shown as a braille message (`_handleInputHelp`'s `braille.handler.message`, before the speech, timed out and dismissed as any message): its name, the character when it is spoken and the description, as they are (not as speech processes symbols), joined with two tabs: H in browse mode shows "h\t\tmoves to the next heading", "!" in focus mode "shift+1\t\t!", Shift+Z in browse mode "shift+z" alone. NVDA+1 to leave shows its name ("NVDA+1"), which its "input help off" then replaces. NVDA's "Input help: gesture …" log line (`log.info`) isn't written to the simulated log. Input help catches keys alone (NVDA reads `inputCore.manager.isInputHelpActive` only for keys and speech): a focus change or a page load the page makes is handled in the mode under it, as without input help (browse mode's wording and its switch to focus mode for a field; a load's sound, title and say all), and NVDA+1 then goes back to the mode that left. Turned on in review mode, NVDA+1 goes back to review mode over the browse or focus mode it was over; set by `nvdaChangeMode` to `Sleep`, input help (or a pending one-key pass-through) gives way to sleep, which wakes into the mode under it, as NVDA's input help and pass-through are no modes and don't change browse or focus mode. `Review` puts the review cursor (see
below) in document review (NVDA says "Document review"; VoiceOver is unaffected); other keys do what they did in the mode
NVDA was in (browse mode's quick navigation, say, or keys reaching the page). Setting another mode leaves it, the
review cursor staying in document review. The review cursor isn't a mode in NVDA, nor are sleep, input help and one-key pass-through (an app module's `sleepMode`, `inputCore.manager.isInputHelpActive`, one key), and none of them changes the tree interceptor's `passThrough`: entered in review mode (NVDA+Shift+S, NVDA+1, NVDA+F2), they go back to review mode over the browse or focus mode it was over, so browse mode's keys (H's quick navigation, say) and wording stay; `State.NVDAMode` reports each as before. `Native selection` is browse mode with NVDA's
native selection mode on (also NVDA+Shift+F10 in browse mode, as NVDA's `toggleNativeAppSelectionMode`, which its Chrome
buffer supports): NVDA says "Native app selection mode enabled" / "disabled", mirrors its text selection (see Browse
mode below) into the page's own selection, and lets Control+C reach the page, which copies the selection itself (its
copy handlers run). Moving the cursor without selecting clears the page's selection, as NVDA's does in browse mode;
turning focus mode on by hand (NVDA+Space) first puts NVDA's selection into the page, or a caret at the cursor when
nothing is selected (NVDA's `updateAppSelection`, from `_set_disableAutoPassThrough`). Turning it off (NVDA+Shift+F10,
or setting `Browse`) leaves the page a caret, a collapsed selection, at the start of NVDA's selection, or at the cursor
when nothing is selected (`collapseAppSelection`). It lasts across switches to focus mode and back, as NVDA's does;
setting `Browse` turns it off. It belongs to the page, as NVDA's `_nativeAppSelectionMode` belongs to each browse mode
document: a new page (`goTo`, a link, a reload) starts with it off, back in `Browse` with Control+C copying NVDA's
own selection (unless `NVDASettings.NativeSelectionMode` is on), and each tab keeps its own, which switching back to
it restores.
`Sleep` puts NVDA to sleep (also NVDA+Shift+S, NVDA+Shift+Z in the laptop layout, as NVDA's
`toggleCurrentAppSleepMode`): NVDA says "Sleep mode on" and then ignores the page's events, saying nothing for focus
moves, typing, alert events, `ariaNotify`, progress bars, page loads, same-page links or the mouse (VoiceOver, a separate program, still speaks all of them),
except its live regions: in Chrome NVDA speaks those from its in-process hook (`ia2LiveRegions.cpp`, through
`nvdaControllerInternal_reportLiveRegion`), which NVDA+Shift+S's sleep mode (`True`, not `"full"`) doesn't stop, so an
`aria-live` polite or assertive region's change (or a status, log or alert's) is spoken as awake, by the same rules, in the
speech mode, kept for NVDA+X and, with NVDA's braille display on, shown as a braille message (`braille.handler.message`, which doesn't check sleep); not with dynamic content changes off (NVDA+5). Every key reaches the page, browse mode's and NVDA's commands included, except that key, the one
command NVDA allows in sleep mode. It (or `nvdaChangeMode`) wakes NVDA: "Sleep mode off", then NVDA's `gainFocus` on the focused element
(wherever keys moved focus while asleep), and NVDA is back in the mode it was in: asleep from review mode, review mode over the browse or focus mode under it, the wake spoken as that mode speaks it; asleep from input help or one-key pass-through (`nvdaChangeMode`), the mode under them. NVDA's focus followed the page while asleep
(`doPreGainFocus` calls `api.setFocusObject` before its sleep mode return), so that `gainFocus` enters no ancestor (no
`focusEntered`): in focus mode NVDA speaks the element alone, no landmark, form or list. In browse mode it reads it as
text (`speakTextInfo`, its containers against the cursor's) and moves the cursor to it; when the focus is a field browse
mode passes through, the switch to focus mode cancels speech first, cutting "Sleep mode off" off, then the field alone
and the focus mode sound. VoiceOver says nothing on NVDA's wake. If the active tab's page loaded while asleep (`goTo`, a link, a
reload, or a tab entered for the first time), it had no browse mode document (`treeInterceptorHandler.update` makes
none in sleep mode): waking creates it, and after "Sleep mode off" NVDA does what it does on a page load (see NVDA's
Page load below), from the mode it was in: the focus spoken, native selection mode with `NativeSelectionMode`, then browse mode
(its sound if NVDA was in focus mode), the title and say all (or "<title> document" and the line), or focus mode on a
focused field, or with `EnableOnPageLoad` off focus mode and the document's text. Woken by `nvdaChangeMode` into another mode than the one the load ends in, that mode change cuts the
page load's speech off and stops its say all, as NVDA+Space after NVDA+Shift+S would. VoiceOver's page load already ran
asleep (VoiceOver isn't asleep) and isn't repeated. `Preset.NVDAModes` limits the modes a preset may set (nil: all
of them; it must include `Focus`); `preset.Check` refuses the others and the schema doesn't offer them. `Run` passes
them to the session too (`session.SetNVDAModes`), so a key can't enter a mode the preset leaves out either: NVDA+Shift+S
then does nothing. `Blind()` leaves out `Sleep`: it silences NVDA for every page event, leaving the persona's NVDA feed
empty until it wakes (VoiceOver, a separate program, would still speak; the persona relies on both readers, as its speech modes leave out NVDA's off and beeps). In key names, a capital letter after a modifier is just the key (`NVDA+S` is speech mode,
`Control+C` is copy); Shift applies only when written, or to a capital letter on its own (`H`).

**Chrome's own keys** (`session/browserkeys.go`). NVDA binds none of Chrome's history, reload and tab keys, in any mode
(they are in neither `nvdaGlobalCommandDocs` nor `nvdaBrowseCommandDocs`; plain F5 is not NVDA+F5), so on Windows they
go through NVDA to Chrome, which performs them itself. Playwright's keyboard only reaches the renderer, where no browser
shortcut fires, so `press` performs them, once NVDA has declined the key (input help, NVDA's own windows, JavaScript
dialogs and sleep mode's wake key come first), as Chrome's `accelerator_table.cc` binds them: Alt+ArrowLeft /
Alt+ArrowRight go back / forward (Playwright's `GoBack` / `GoForward`), F5 and Control+R reload, Control+F5,
Control+Shift+R and Shift+F5 reload ignoring the cache, Control+Tab / Control+PageDown and Control+Shift+Tab / Control+PageUp go to
the next / previous tab, wrapping round, Control+1 … 8 to that tab, Control+9 to the last one (the numpad digits too, but only with Num Lock on, where they are Control+1 … 9; off, the numpad sends End, arrows and so on, which Chrome doesn't bind), and Control+W or Control+F4 close the
active tab. The action's result says what Chrome did (`Chrome went back to "Doc" (…)`, `Chrome switched to tab 1 of 2,
…`), or why nothing happened: no history entry that way, no such tab, already on it, or Control+W on the only tab
(Chrome would close its window; here the tab stays). Alt+F4 (no other modifier), Windows' close key, would close
Chrome's window on the page: that isn't simulated (the result says so, and nothing happens), and the page gets no keydown
for it, as Windows takes it (`WM_CLOSE`); in input help it is only named ("alt plus f 4"). In a window that isn't the
page it closes that window as Escape or Cancel does there, with the same outcome and speech: NVDA's own windows (a wx
dialog's close handler is its Cancel / escape button, a message box's its fallback action; the screen curtain's warning
has none and stays, as on Escape), the JavaScript dialogs, the Open and Color dialogs and Chrome's permission prompt
(not Chrome's print preview, where it isn't simulated) (views dialogs and Windows' common dialogs close cancelled),
NVDA then speaking the focus coming back; VoiceOver, where it reads such a window, hears what it hears after Escape,
the page's focus again. The Mac's Option+F4 is no such key. What the screen readers say is what they say for the same
change by other means: a back, forward or reload is a page load (NVDA's say all or "<title> document", the mode's
sound, the cursor kept per address; VoiceOver's "<title>", "web content" while NVDA is in focus mode), and a tab key
is `tabSwitch` / `tabClose` (`switchTab` / `closeTab`). As in Chrome, a page's keydown handler can cancel the keys Chrome
doesn't reserve (back, forward, the reloads, Control+1 … 9: the key reaches the page first, and Chrome acts only if
`preventDefault` wasn't called), but never the reserved ones (Control+Tab, Control+Shift+Tab, Control+PageDown,
Control+PageUp, Control+W, Control+F4: `IsReservedCommandOrKey`'s `kReservedCommandIds`), which don't reach the page. In input help
the key is only named; passed through (NVDA+F2) it reaches Chrome; asleep, the page loads unheard and NVDA meets it on
waking. The Mac's keys work too, for the VoiceOver user (VoiceOver runs on macOS with Chrome's Mac keys), as Chrome's
`accelerators_cocoa.mm` and `global_keyboard_shortcuts_mac.mm` bind them; write Command as `Meta+` (or `Command+` /
`Cmd+`, pressed on the page as Meta): Command+[ / Command+] go back / forward, Command+R reloads, Command+Shift+R
reloads ignoring the cache, Command+Shift+] / Command+Shift+[ and Command+Option+ArrowRight / ArrowLeft
(`Meta+Alt+ArrowRight`) go to the next / previous tab, Command+1 … 8 (and the keypad's digits) to that tab, Command+9
to the last one, Command+W closes the tab, and Command+Shift+Option+A (`Meta+Alt+Shift+a`) focuses Chrome's download bubble open without focus (see below); Command+L, Command+T, Command+Shift+T, Command+F and Command+G / Command+Shift+G
focus the address bar, open a new tab, reopen the tab closed last, open the find bar and go to its next / previous match (see below); Control+Tab,
Control+Shift+Tab and Control+PageDown / PageUp are the same keys on both. Command+ArrowLeft / ArrowRight go back / forward too, but as Chrome's delayed shortcuts, which web
content handles first: in a text field they stay the field's move to the line's start or end, on any host (see
below). Command+W and the tab
keys (and Command+T, Command+Shift+T) are reserved; back, forward, the reloads, Command+1 … 9, Command+L, Command+F and Command+G can be
cancelled by the page, as on Windows. Chrome's
interface is English, so back and forward aren't swapped as in a right-to-left locale. What VoiceOver keeps comes
first: every VO key (VO+Command+[ and so on), Command+letter on fast searching's Command key while it is on and the cursor is out of a text
field, and every key while its rotor, Find field (Command+Backspace there), label field, keyboard help, VO lock or
scroll mode has them; Command+A is not taken by press (it stays the page's select-all). What is heard is
the same as for the Windows keys: VoiceOver's page load ("<title>", "web content") or tab switch, and NVDA's page load
or tab switch, NVDA binding none of them; the find bar and address bar are the same for both readers (below). `Blind()`, which has no `goTo`, can so go back, forward and reload.

The Mac's text editing keys edit as on a Mac, on any host (`session/maceditkeys.go`). Write Option as `Option+` or
`Opt+` (the same physical key as Alt, but a Mac key: `Alt+ArrowLeft` / `Alt+ArrowRight` stay Chrome's Windows back /
forward). In a focused input, textarea or `contenteditable`, as Apple's
[Mac keyboard shortcuts](https://support.apple.com/en-us/102650) give them: Option+ArrowLeft / ArrowRight move to the
beginning of the previous word / the end of the next, Command+ArrowLeft / ArrowRight to the beginning / end of the
line, Command+ArrowUp / ArrowDown to the beginning / end of the document, with Shift each selects to there;
Option+ArrowUp / ArrowDown move to the beginning / end of the paragraph (with Shift, selecting to there), Option+Backspace deletes the word left of the caret, Option+Delete the word right of it, Command+Backspace the text to the line's start, and Command+A
selects all. Command+Z, Shift+Command+Z, Command+X, Command+C and Command+V are the Edit menu's key equivalents
(Chrome's `undo:`, `redo:`, `cut:`, `copy:` and `paste:`, which run `WebContents::Undo`, `Redo`, `Cut`, `Copy` and
`Paste` on the focused frame): they undo, redo, cut, copy and paste, with the page's trusted `cut`, `copy` and `paste`
events, which it can cancel, and the session's clipboard (what NVDA or the page copied). The key is sent with macOS's editing command (CDP `Input.dispatchKeyEvent`'s `commands`, as Playwright
sends them on a Mac host: `MoveWordLeft`, `MoveToLeftEndOfLineAndModifySelection`, `MoveToEndOfParagraph`, `DeleteWordBackward`, `DeleteWordForward`, `Undo`, `Paste`, …), which
Chromium runs as the keydown's default action, so a page's keydown calling `preventDefault` cancels the edit. Outside
an editable element they are pressed as before (Command+ArrowLeft goes back), but for Command+C, which copies the
page's selection. VoiceOver echoes them (see VoiceOver in an editable field): a paste or redo the text put in ("Hello"),
a cut or undo the text taken out as "When deleting text" says it, a copy nothing, and no "Undo Typing"-style words,
as Chromium posts only the value change (`BrowserAccessibilityManagerMac::OnAtomicUpdateFinished`, medium confidence
on the wording). NVDA, which runs on Windows and has no Option or Command key (Command is its Windows key), says
nothing for them, neither a caret echo nor a selection report, as before.

Chrome's Windows keys that take focus out of the page or open a tab are performed as well (`session/omnibox.go`; the
chromium reference lacks `accelerator_table.cc`, so they are Chrome's documented shortcuts): Control+L and Alt+D focus
the address bar, F6 / Shift+F6 go between the address bar and the page (the only panes simulated: no bookmarks bar;
the toolbar's buttons are reached with F10, Alt or Shift+Alt+T, below), Control+T opens a new tab on the New Tab page (about:blank here) with focus in its address bar,
Control+Shift+T reopens the tab closed last (its address, at the end, without its history), and Alt+Home goes to the
home page, taken as the New Tab page, focus in the address bar. Control+N and Control+Shift+N would open a window, which
isn't simulated: the result says so. Control+T, Control+Shift+T, Control+N and Control+Shift+N are reserved; the page
can cancel Control+L, Alt+D, F6 and Alt+Home. The address bar is one native text field holding the page's address
(empty on the New Tab page), simulated with the JavaScript `prompt()` field's machinery (`jsFieldKey`,
`jsFieldCaret`). Focusing it selects all of it, and NVDA says "Address and search bar" (Chromium's name,
`ax_node_position_unittest.cc`), "edit", then "selected <url>" (`speech.getPreselectedTextSpeech`). Typing, Backspace,
Delete and the caret keys are echoed with NVDA's usual editing speech, and the page gets none of the keys. Enter goes
to the address if absolute (http(s) or `about:blank`, never relative to the page, as in Chrome's omnibox; anything else
would be a search, not simulated, and focus stays), heard as `goTo`'s page load. Escape restores the page's address,
selected; with nothing to restore, Escape (like F6) gives focus back to the page, which NVDA speaks as focus returning to
its document ("<title> document" and the cursor's line in browse mode), as after its own windows. There is no browse mode
document in the address bar, so NVDA's keys are focus mode's (no browse mode commands, no quick navigation), though the
mode NVDA reports for the page is kept for focus coming back; its report commands (NVDA+Tab, NVDA+Up arrow,
NVDA+Shift+Up arrow) report the field, and its global commands that don't look at the page work as anywhere. The
review cursor reads the address there, and object navigation goes up to Chrome's tool bar and window (see **Outside the
page** under the review cursor). In input
help these keys are only named; passed through (NVDA+F2) and asleep they reach Chrome as its other keys. A click,
`goTo`, the tab actions and Chrome's history and tab keys leave the address bar silently, what they do being heard as
usual. On the Mac, Chrome's Command+L (`Meta+l`) focuses the address bar as Control+L does (the page can cancel it),
Command+T (`Meta+t`) opens a new tab as Control+T does and Command+Shift+T (`Meta+Shift+t`) reopens the tab closed last as Control+Shift+T does (both reserved), Command+P (`Meta+p`) opens Chrome's print preview as Control+P does (the page can cancel it), Chrome's documented Mac shortcuts
([support.google.com/chrome/answer/157179](https://support.google.com/chrome/answer/157179)); VoiceOver's own keys
still come first (fast searching's Command+letter outside a text field on its own Command key (the other Command key's still reaches Chrome), the rotor, its Find field, keyboard help, the
VO lock). VoiceOver, in any NVDA mode, hears the address bar as macOS hands it Chrome's views Textfield
(`ax_platform_node_cocoa.mm`), as it does the JavaScript `prompt()` field: focus landing there says its name, its text
and its role, then its echo of the selection, "Address and search bar", the address, "edit text", the address,
"selected" (`sayChromeFieldVO`; medium-low confidence in the order, which follows the `prompt()` field's); typing,
Backspace, Delete and the caret keys are echoed with its typing echo, Deleting Text, capitals and punctuation settings,
as in `prompt()`; focus back in the page (Escape, F6) is spoken as when a JavaScript dialog closes, the load Enter sets
off as any load. Focused from the page, VoiceOver's cursor commands do nothing there (the result says so; the VO lock toggle, VO+N, VO+K and VO+H still work, and Command+A selects all); its cursor reaches the field through
Chrome's window instead (VO+Shift+ArrowUp out of the web area, into the toolbar, VO+Space on the address bar: see
VoiceOver's keys above), and its VO keys are then the window's. NVDA hears Command+L, Command+T and Command+Shift+T as it hears Control+L, Control+T and Control+Shift+T. The result says what happened (`Chrome focused its
address bar (…)`, `Chrome went to "Spaces" (…) from its address bar.`). `Blind()` can so open an address as an NVDA user
does: Control+L, type it, Enter.

Chrome's find bar and its native context menu are simulated too, as NVDA reads them on Windows (the find bar as VoiceOver reads it too) (`session/chromeui.go`).
What they expose that the chromium reference doesn't hold (no `chrome/browser/ui` sources, no `IDS_` strings) is kept in
one table there (`chromeUIWords`, `chromeMenus`), low to medium confidence. **The find bar:** Control+F (in focus mode,
in browse mode, which doesn't bind it, and as NVDA+Control+F in focus mode, which reaches Chrome as Control+F) opens it:
a native text field, simulated as the address bar is, holding the last search all selected; NVDA says "Find", "edit",
then "selected <text>" (or "blank"). Typing is echoed and searches the page as it goes (case-insensitive, whitespace
runs as one space, from the top; the active match scrolled into view, the frames holding it first), and NVDA hears the
match count label's accessible name as it changes, "1 of 3" (shown "1/3") or "No results", as Chrome's polite announcement
of it makes it say it; a count that doesn't change isn't said again. Every frame is searched (same-origin,
cross-origin and `srcdoc` iframes, a script in each, as for the context menu) and the values of text fields (an `<input>`
that takes text, not a password, and `<textarea>`), as Blink searches a field's inner editor. The matches are counted in
Chrome's order: `FindRequestManager` (`content/browser/find_request_manager.cc`) walks the frame tree as
`blink::FrameTree`'s `TraverseNext` does, a frame's own matches (in document order) before its child frames', these in
the frame tree's order; so a match in an `<input>` and one in an iframe below it are "1 of 2" and "2 of 2", and the top
document's matches come before any frame's. Text is joined only within a block, as Blink's `FindBuffer` collects text up
to a block boundary: an element that isn't display inline (or contents), a field, a frame or a replaced element ends
the run a match can span (an inline-block one too, low confidence); a `<br>` is a space. Shadow trees aren't searched.
Enter, F3 and
Control+G (Command+G) go to the next match, Shift+Enter, Shift+F3 and Control+Shift+G (Command+Shift+G) to the previous one, wrapping; with the bar
closed those keys open it and search its text again. Escape closes it as Chrome ends the find session: an element
holding the match that can take focus (a link; for a match in a field's value, the field, which keeps its own
selection) is focused, heard as any focus change; otherwise the match is left as the page's (or its frame's)
selection and NVDA speaks focus returning to the document ("<title> document" and the cursor's line in browse mode). A
match in a frame focuses the frame first, as Blink's `TextFinder` makes the active match's frame the focused one.
Tab and Shift+Tab go round the field and the bar's Previous, Next and Close buttons, wrapping (Previous and Next are
disabled with no match, and skipped: low confidence); NVDA speaks each as a focus change, "Previous", "button" (the
names are `chromeUIWords`': `IDS_ACCNAME_PREVIOUS` and `IDS_ACCNAME_NEXT`, and "Close find bar", the Close button's tooltip `IDS_FIND_IN_PAGE_CLOSE_TOOLTIP`, which views' `Button` copies into its empty name), and the field coming back as "Find", "edit" and its text (on a Mac with default keyboard settings Chrome's views buttons take Tab only with Full Keyboard Access, `PlatformStyle::kDefaultFocusBehavior`, and Enter doesn't press them, `kReturnClicksFocusedControl`; the simulation has no platform, one key feeding both screen readers, so it doesn't model that). Enter or Space press the focused
button (Previous and Next as Shift+Enter and Enter, Close as Escape); Escape, Control+Enter (both are accelerators FindBarHost registers while focus is in the bar), F3 and Control+G work on a button too,
other keys do nothing there, and Control+F takes focus back to the field, all selected. Up, Down, PageUp, PageDown and Control+Home / End go to the page, its focus cleared first, while the bar keeps focus and NVDA says nothing; Control+Enter closes the bar and clicks a link holding the match (the last search is kept). The page gets no other keys while the bar has focus; NVDA's keys there are focus mode's, its report commands report
the field (or the focused button), as in the address bar. The matches aren't highlighted. A click in the page and
Chrome's other keys that take focus away (the address bar, the toolbar, the menus) leave the bar open without focus, as
Chrome does until the page navigates: Control+F, F3 or Control+G give it focus again, heard as when it opens, on its
search and count (Control+F says no count: it hasn't changed), F3 and Control+G going on from its active match (low
confidence). `goTo`, a reload or another document close it (in another tab, the keys open that tab's bar). The page can
cancel Control+F, F3 and Control+G (Command+F and Command+G) with `preventDefault`, as Chrome lets it. **The context menu:** the Applications key
(Shift too) and Shift+F10 reach the page (in browse mode after NVDA focuses the element at its cursor; see Keys passed
through), and Chromium fires its `contextmenu` event. When neither that event nor the key's keydown is cancelled,
Chrome's menu opens for what is focused: a link's (Open link in new tab, … Inspect), a text field's (Emoji, Undo, Redo,
Cut, Copy, Paste, Paste as plain text, Select all, Inspect), a selection's (Copy, Print..., Inspect) or the page's
(Back, Forward, Reload, Save as..., Print..., Cast..., Search with Google Lens, View page source, Inspect). Focus enters
it on its first enabled item (Back and Forward need history, Cut and Copy a selection in the field, the Pastes text on
the clipboard), and NVDA cancels its speech (`event_focusEntered`, as for any menu: what it said before in the action
is cut off), then says the item as a focused menu item: its name, with the accelerator Chrome shows ("Back Alt plus Left
Arrow"), and its access key ("b"). Up and Down arrow move between the enabled items, wrapping, Home and End go to the
first and last, an item's underlined letter chooses it (or moves among those sharing it), Enter chooses the selected
item, and Escape closes the menu: focus goes back where it was, NVDA saying it as focus returning to the document, the
mode kept. The renderer's late focus event for the element browse mode just focused, which before NVDA 2027.2 took
focus back from the menu, bouncing back to browse mode (#18670), doesn't: focus stays in the menu, as with 2027.2.
Back, Forward and Reload do what the keys do; Print... opens Chrome's print preview as Control+P does (no key reaches
the page, so a page cancelling Control+P's keydown doesn't stop it; NVDA says "Print", "dialog", "Print", "button", and
focus comes back to the document as the dialog closes: see Chrome's print preview below); Copy copies the field's or the
page's selection (a trusted copy event, NVDA+C then reads it); Cut copies the field's selection to the clipboard and
deletes it (a trusted `cut` event the page can cancel); Paste and Paste as plain text fire the page's `paste` event and,
unless it is cancelled, insert the clipboard's text; Undo and Redo undo and redo the field's last edit
(`document.execCommand('undo')` / `('redo')`), and Select all selects all of the field's text, as Chrome's editing
commands (`WebContents::Cut`, `Undo`, `Redo`, `PasteAndMatchStyle`, `SelectAll`) do what their keys do. Focus goes back
to the field, which NVDA says as focus returning to the document, then the change as after the keys (its auto select
detection: "selection removed" after Cut, "apple pie selected" after Select all); the result says what the command did.
Open link in new tab opens the link in a background tab, the page keeping focus. The other items close the menu, and
the result says they aren't simulated and what Chrome would do. A page that cancels `contextmenu` gets no Chrome menu,
only its own, heard as any change; the result says which happened. While the menu is open every key goes to it; NVDA's
report commands report the item. On the Mac, Command+F (`Meta+f`) opens the find bar as Control+F does, and Command+G /
Command+Shift+G (`Meta+g` / `Meta+Shift+g`) go to the next / previous match as F3 / Shift+F3 do (the page can cancel
them; VoiceOver's own keys come first, as for the address bar); NVDA hears them as those keys. VoiceOver, on in focus
mode, hears the find bar's field as the address bar's: "Find" (`IDS_ACCNAME_FIND`, as `find_bar_view.cc` names it),
its text, "edit text", then the text and "selected"; typing, deleting and the caret keys are echoed as in `prompt()`.
The match count label is a `kStatus` view whose `SetResult` calls `AnnouncePolitely`, which on macOS posts
`NSAccessibilityAnnouncementRequestedNotification` at `NSAccessibilityPriorityMedium` (`ax_platform_node_mac.mm`): VoiceOver
speaks the same words NVDA hears ("1 of 3", "No results") as a polite announcement, queued after its typing echo,
cutting nothing off, and kept for VO-N. It is silenced with `VoiceOverWebAnnouncementsOff` (a choice of low confidence:
the label is browser UI, not web content; it keeps one setting for all of VoiceOver's announcements). Escape's focus
back in the page is spoken as for the address bar, and VoiceOver's cursor commands do nothing in the find bar (the VO lock toggle, VO+N, VO+K and VO+H still work, and Command+A selects all). VoiceOver hears nothing of Tab and Shift+Tab in the bar, as before; only the match results, Chrome's for both readers, follow the frames and fields searched. VoiceOver hears none of the
context menu when it opens from the Applications key or Shift+F10; it opens Chrome's menu its own way, with VO+Shift+M
(see VoiceOver's keys above): the Mac's menu for the item under the VoiceOver cursor.

**Chrome's toolbar and app menu** (`session/chromeui.go`), as on Windows, Chrome's documented shortcuts (medium
confidence; the page gets their keydown first and can cancel them with `preventDefault`, as for Chrome's other keys it
doesn't reserve, and gets none of the keys pressed while the toolbar or the menu has focus). Alt pressed and released
alone and F10 (`IDC_FOCUS_MENU_BAR`) focus the app menu button, Shift+Alt+T (`IDC_FOCUS_TOOLBAR`) the toolbar's first
enabled control. The toolbar is Back, Forward, Reload, the address bar, the Downloads button once there are downloads,
and the app menu button; Back and Forward, disabled with no page to go to, are skipped. NVDA reads each button as a
focus change: its name, role, states and description (its tooltip, or its own description for Back and Forward): "Chrome", "menu button", "sub Menu" (its menu popup),
"Customize and control Google Chrome"; "Reload", "button", "Reload this page"; "Back", "button", "Press to go back, context
menu to see history". ArrowLeft / ArrowRight and Tab / Shift+Tab move between the controls, wrapping, Home / End go to
the first / last; moving onto the address bar focuses it, all selected, as Control+L does, and Tab / Shift+Tab go on
from it. Enter or Space presses a button: Back, Forward and Reload do what their keys do (focus goes to the page as it
loads: the simulation doesn't keep it on the button), Downloads isn't simulated, and the app menu button (ArrowDown
too) opens the app menu. Escape gives focus back to the page, which NVDA speaks as focus returning to the document.
Alt+F and Alt+E (`IDC_SHOW_APP_MENU`) open the app menu from anywhere: focus enters it on New tab, NVDA cancelling its
speech and saying the item ("New tab Ctrl plus T", "t"), as for the context menu; its items are New tab, New window,
New Incognito window, History, Downloads, Bookmarks and lists, Print..., Find..., More tools, Help, Settings and Exit
(low confidence: the chromium reference holds none of them; the zoom and edit rows, the profile, Passwords,
Extensions and Cast entries are left out), a submenu's item said with "sub Menu". New tab, Print... and Find... run
Control+T's, Control+P's and Control+F's commands (Print... opens the print preview, with no key reaching the page);
History opens its submenu (ArrowRight or Enter; ArrowLeft or Escape close it): History
Ctrl+H, then the session's recently closed tabs by address, the most recent first (Ctrl+Shift+T beside it), which
Enter reopens as Control+Shift+T does. The other items close the menu, and the result says they aren't simulated and
what Chrome would do. Escape closes the menu, focus going back where it was (the app menu button, the address bar, the
find bar or the page), which NVDA says. So F10 then Enter says "Chrome", "menu button", …, then "New tab Ctrl plus
T", "t"; Escape says the button again, and Escape again the page. NVDA's object navigation finds the buttons in
Chrome's tool bar (see Outside the page). These are Windows keys: write `Option+F` (or `Option` alone) for the Mac's
Option, which types "ƒ" as before and reaches none of this; on a Mac Chrome has a menu bar instead, which VoiceOver
reaches with VO+M (see VoiceOver's keys). VoiceOver's feed is unchanged for these keys: it says what it said for them
(a modifier's name, with its announcement on) and nothing of the toolbar's focus moves or the menu; a command an item
runs (Find..., New tab) is heard as its key's. VoiceOver reads and presses the toolbar with its own keys, from Chrome's
window (VO+Shift+ArrowUp out of the web area: see VoiceOver's keys).

**Chrome's print preview** (`session/printpreview.go`), as NVDA hears it on Windows and VoiceOver on a Mac. A page's `window.print()` (a "Print
invoice" button: Enter or Space on it, a click, or the `javascript` action), or Control+P (`IDC_PRINT`, in browse and
focus mode alike: NVDA binds no Control+P, its only `kb:control+p` being a Papenmeier braille display's; the page gets
the keydown first and can cancel it with `preventDefault`, as for Chrome's other keys it doesn't reserve; from the
address bar, the find bar or the toolbar too), opens Chrome's print preview, a tab-modal dialog over the tab. Headless
Chromium shows none: a page-side script replaces `window.print` and notes the call, and once the action is done the
session opens the dialog, held as the Color dialog is: the page is left alone until it closes (an action on the page
fails, saying so), and every key goes to the dialog. NVDA says the dialog, then its focused control: "Print", "dialog",
"Print", "button" (Chrome focuses the Print button once the preview is ready). Tab and Shift+Tab go round its
Destination combo box ("Destination", "combo box", "Microsoft Print to PDF", "collapsed"), Print and Cancel, wrapping,
each said as a focus change; its other settings (Pages, Copies, Layout, Color, More settings), the preview itself and
the destination's other options aren't simulated. Enter or Space on Print or Cancel, or Escape anywhere, closes it, and
NVDA speaks focus coming back to the document (in browse mode the document and the line at its cursor, in focus mode
the document and the focused element), as after the Color dialog. The action's result says the print preview opened
and that printing itself isn't simulated: Print prints nothing. NVDA+T says "Print"; NVDA's report, review and global
commands, its object navigation and NVDA+B work over the dialog and the three controls, as in the Color dialog. The
page's script isn't held while the dialog is open (in Chrome `window.print()` returns once it closes), Chrome's
`beforeprint` / `afterprint` events aren't fired, and a cross-origin frame's `window.print()` isn't noticed. Windows'
app menu and the page's and selection's context menus open it too with their Print... item (the result starts
"Chrome's app menu: chose Print..., and Chrome opened its print preview"), no key reaching the page; both readers say
it as after Control+P. Confidence: the words, the initial focus on Print and the
controls' order (Print before Cancel on Windows) are high, from Chromium's print preview resources
(`chrome/app/printing_strings.grdp`'s `IDS_PRINT_PREVIEW_TITLE` "Print", `IDS_PRINT_PREVIEW_PRINT_BUTTON` "Print",
`IDS_PRINT_PREVIEW_DESTINATION_LABEL` "Destination", and `IDS_CANCEL`, as `print_preview_ui.cc` maps them;
`chrome/browser/resources/print_preview/ui/`'s `button_strip.ts`, `button_strip.html.ts`, `destination_select.html.ts`
and `sidebar.html.ts`; `PrintPreviewDialogDelegate::GetAccessibleDialogTitle` naming the dialog "Print"), which the
chromium reference doesn't hold. The destination shown, Windows' "Microsoft Print to PDF" as the default printer, is low
confidence (it is the user's default printer; "Save as PDF" would make the button "Save"). How NVDA groups the dialog's
ancestors is medium-low confidence: the preview is a web document (chrome://print, titled "Print preview dialog") that
NVDA would give its own browse mode, with a say all as it loads depending on when Chrome focuses Print, and "Focus mode"
on the combo box; none of that is simulated, and NVDA reads the dialog and the focused control as in a JavaScript
dialog.

VoiceOver reads the same dialog, as Chrome on macOS opens the same tab-modal print preview, and in the same way as a
JavaScript dialog, the Colors panel or the file chooser's open sheet: as it opens, the dialog's title and role word,
then its focused control as a focus change: "Print", "dialog", "Print", "button" (it has no message), then the button's
hint after the pause ("You are currently on a button, inside of a dialog." …). With `VoiceOverDialogTextOff` it says
"Print", "button" alone. Tab and Shift+Tab are said as focus changes, the Destination box as the native `<select>` it
is ("Microsoft Print to PDF", "Destination", "menu pop-up", "collapsed", "button"), Print and Cancel as "button".
VO+ArrowRight / VO+ArrowLeft go over the title and the three controls, keyboard focus following the cursor onto a
control (NVDA hears that focus change too), with the boundary sound at either end. VO+Space presses Print or Cancel,
closing the dialog, and on Destination would open its pop-up menu of printers, which is not simulated (nothing is said). Closing it by any key, VoiceOver says the page's focus again, as after a
JavaScript dialog. On the Mac, Command+P (`Meta+p`, Chrome's macOS `IDC_PRINT`, ⌘P) opens it as Control+P does. The
page gets the keydown first and can cancel it, as for Command+L and Command+F. File > "Print…" in VO+M's menu bar opens
it too, with no key reaching the page. The one change to NVDA's feed: after Command+P, or File > Print…, NVDA says the
dialog as after Control+P, since both readers share it; before, Command+P did nothing. What NVDA says for Control+P and
inside the dialog is unchanged. By default both readers hear Windows' version of the dialog ("Microsoft Print to PDF",
Print before Cancel, in VoiceOver's tab order and VO+ArrowRight walk too, since keyboard focus is shared).

**A preset's `VoiceOverMacPrintPreview`** (off by default; `session.Opts.MacPrintPreview`) makes it the Mac's version
instead. Chromium's `button_strip.html.ts` renders Cancel before the action button everywhere but Windows
(`<if expr="not is_win">`), and `button_strip.ts` labels that button `saveButton`, "Save"
(`IDS_PRINT_PREVIEW_SAVE_BUTTON`), when the destination is Chrome's "Save as PDF" (`isPdf_()`, `PrinterType.PDF_PRINTER`),
as on a Mac with no printer installed. So the destination is "Save as PDF" and focus lands on Save: VoiceOver hears
"Print", "dialog", "Save", "button" as it opens. The tab order is Destination, Cancel, Save (Shift+Tab from Save goes to
Cancel), and VO+ArrowRight / VO+ArrowLeft walk the title, Destination, Cancel, Save in that order. VoiceOver's copy of the
Destination box says "Save as PDF", "Destination", "menu pop-up", "collapsed", "button". Enter or Space (or VO+Space) on
Save closes the dialog, and the result says Save where it would say Print (saving the PDF isn't simulated). It is the
browser's behaviour, not a VoiceOver setting: NVDA, which has no Mac version, hears the same Mac dialog in its own
unchanged words ("Print", "dialog", "Save", "button"; "Destination", "combo box", "Save as PDF", "collapsed"), as with
`VoiceOverMacColorPanel`. It needs `Perceive.Focused`. With it off, NVDA's and VoiceOver's output is as before.
Confidence: high for the Mac's order, the Save/Print rule and the initial focus; medium-low that "Save as PDF" is a Mac's
default destination (only with no printer installed, or when it was used last). The exact utterance is low confidence
(no recording of VoiceOver in Chrome's print preview exists); the strings are high confidence.

**Web notifications and Chrome's permission prompts** (`session/notifications.go`), as NVDA hears them on Windows. While
a preset announces, a script in every document replaces the page's `Notification` (its constructor, `permission` and
`requestPermission`), `navigator.permissions.query` (its state for notifications, geolocation, camera and microphone),
`ServiceWorkerRegistration.prototype.showNotification`, `navigator.geolocation`'s `getCurrentPosition` /
`watchPosition` / `clearWatch` and `navigator.mediaDevices.getUserMedia`. **The prompt:** a request opens Chrome's
permission bubble, which takes focus: a views dialog NVDA reads as the JavaScript dialogs (`AXPlatformNodeWin`, NVDA's
Dialog behaviour): "http: slash slash 127.0.0.1:8080 wants to: Show notifications" (the dialog's accessible name, `SetAccessibleTitle`),
"dialog", "Show notifications", "Allow", "button" (the site as Chrome's `FormatUrlForSecurityDisplay` shows it with
`OMIT_CRYPTOGRAPHIC`, "example.com" for https; "Know your location", "Use your microphones", "Use your cameras" for
the others, microphone before camera when both are asked). Tab and Shift+Tab go between Allow and Block, Enter or
Space press the focused one, Escape or Alt+F4 closes it unanswered (the promise settles "default", the page may ask again). The
location, camera and microphone prompts are Chrome's one-time permission prompts, with three buttons: "Allow while
visiting the site", "Allow this time" (granted like Allow, until the last tab of the site navigates to another site or closes, then it asks again) and "Never allow". The action during
which a prompt opened reports that it has focus, so a VoiceOver agent knows where its keys go. It is Chrome's UI, outside the page, as the address bar: NVDA's
keys are focus mode's there, its report commands report the button, the page gets no key. F6 and Shift+F6 go round
the panes with it while it is open: forward the page, the prompt, the address bar (low confidence in the order), so
focus that left it comes back with F6. Closing, NVDA speaks focus returning to the page. Allow or Block is remembered
per origin for the session (every document of the origin reads it, synchronously, from `Notification.permission` and
`navigator.permissions.query`; their `change` event fires); requests made while one is open wait for it; a
cross-origin frame's or an insecure context's request is denied with no prompt; the tab navigating to another
document, or closing, closes its prompt silently (done from Go, not from the page's `pagehide`). Allowed geolocation, camera or microphone is granted to the origin in the context
(`GrantPermissions`), and the browser's own API runs (the position and devices are the browser's). The strings
(`IDS_PERMISSIONS_BUBBLE_PROMPT_ACCESSIBLE_TITLE_ONE_PERM` in
[generated_resources.grd](https://source.chromium.org/chromium/chromium/src/+/main:chrome/app/generated_resources.grd),
the permissions' message fragments in
[permissions_strings.grdp](https://source.chromium.org/chromium/chromium/src/+/main:components/permissions_strings.grdp),
the buttons) come from Chromium's resources, which the chromium reference doesn't hold: medium confidence, in one table
(`permissionWords`). The media prompts' "Use available microphones (N)" count labels aren't simulated. **The toast:** with notifications allowed, `new
Notification(title, {body})` or `showNotification` has Chrome hand the notification to Windows, which shows a toast;
NVDA's `Toast_win10` (a `CoreWindow` whose automation id holds "ToastView") speaks it on its window-opened event as
`Notification.event_alert` does: with Report notifications (`presentation.reportHelpBalloons`, `ReportHelpBalloons`,
on by default) on, `speakObject` with reason FOCUS: its name, "window" (`Role.WINDOW` isn't silent on focus), then its
description ("New message", "window", "Ann: lunch?"), the description only with Report object descriptions on. The
toast is Windows' shell's, not Chrome's, so it is spoken asleep too (NVDA+Shift+S is per application), in browse and
focus mode, under the speech mode, cutting nothing off. What Windows puts in the toast's name and description (the
title and the body) is low confidence, in one table (`toastWords`). Without permission nothing is shown (`new
Notification` fires `error`, `showNotification` rejects); a notification's click, and a service worker's own
`showNotification`, aren't simulated (its `close` event fires as the page closes it, or VoiceOver closes its alert). **VoiceOver**, in any NVDA mode, meets both as on macOS. The
permission bubble is a views dialog there too, which `ax_platform_node_cocoa.mm` hands to VoiceOver as it does the
JavaScript dialogs: with "Automatically speak text in dialog boxes" on (`VoiceOverDialogTextOff` leaves out the title,
"dialog" and the text, medium-low confidence), VoiceOver says, as it opens, its accessible
title (the same `permissionWords` string, the site as Chrome prints it through VoiceOver's punctuation level, not
NVDA's symbols), "dialog", its text, then the focused button in its focus wording ("Allow", "button"; "Allow while
visiting the site", "button" for the one-time prompts). Tab and Shift+Tab are spoken as its focus changes;
VO+ArrowRight / VO+ArrowLeft move its cursor over the title, the text and the buttons (focus following onto a button,
both readers hearing the focus change; the boundary sound at either end); VO+Space presses the button under the
cursor; its other keys do nothing while the bubble has focus, and none reaches the page. Closing it, VoiceOver speaks
the page's focus again, as NVDA does. NVDA's speech, keys and F6 order in the prompt don't change. The notification is
a banner Chrome hands to Notification Center: VoiceOver says "the name of the app (such as Mail) and a brief
description" (Apple, "Use notifications with VoiceOver"), its cursor staying where it was: "Google Chrome", the title,
the site (Chrome's Mac subtitle: the origin without the scheme, its eTLD+1 when longer than 28 characters) and the
body ("Google Chrome", "New message", "127.0.0.1:8080", "Ann: lunch?"). It cuts nothing off, isn't silenced by
`VoiceOverWebAnnouncementsOff` or NVDA's `ReportHelpBalloons` (it is a system notification), and VO+N's Notifications
menu lists it while it is shown (about five seconds). The order and joining are low confidence, in one table
(`bannerWords`). A notification with `requireInteraction: true` is a macOS alert instead (Chrome's
`IsAlertNotificationMac`; its other case, a progress notification, a page can't make), as Apple's "Work with
notifications" has it: "VoiceOver says Notification Alert while the VoiceOver cursor
automatically moves to the notification; the cursor remains there until you take an action or navigate elsewhere".
VoiceOver says "Notification Alert", then the banner's items, the subtitle falling back to the eTLD+1 past 19
characters (`kMaxDomainLengthAlert`), cutting nothing off; its cursor moves onto the notification, outside the page,
and its hint after the pause names the actions ("Actions available", "Close", "Options"). There VO+Command+Space opens
the Actions menu ("Actions", "Close"; ArrowUp / ArrowDown, Return, Escape as for an item of the page): Close takes the
alert away and fires the page's `close` event on its `Notification` (a service worker registration's
`showNotification` has none to fire), the cursor going back into the page; Options (macOS's menu) isn't simulated.
VO+Fn+F3 and VO+Fn+F4 describe it, VO+Shift+N reads its hint, and its other commands do nothing there. A VoiceOver
navigation key (VO+arrows, VO+Home / End / Page Up / Page Down, VO+Shift+Fn+F4, VO+Command+Fn+F4, VO+Shift+Fn+F5,
VO+Command+Fn+F5, Quick Nav's arrows and letters) takes the cursor back into the page, where it was, and does what
it does from there; so does keyboard focus moving or a new document. VO+N lists the alert until it is closed, from
VoiceOver or by the page's `close()`, not for a banner's five seconds. The action during which it came reports that
VoiceOver's cursor is on it. The words ("Notification Alert" then the banner's items, the hint) and the actions
(Close, Options) are low confidence, in one table (`alertWords`; `session/voalert.go`). NVDA's toast is the same for
it. Without a screen reader nothing is replaced, as before.

**Downloads and Chrome's download bubble** (`session/downloads.go`), as NVDA hears them on Windows and VoiceOver on macOS. While a preset
announces, the session hears the browser's downloads through the DevTools protocol (`Browser.setDownloadBehavior`
with `eventsEnabled` on a browser session of its own, then `Browser.downloadWillBegin` and `Browser.downloadProgress`;
the behavior is "default" for the browser's default context, so Playwright's own handling of its context's downloads
stays; in a persistent context, the browser's default one, the call replaces Playwright's own override with a directory of the session's in the temporary directory, removed as the session ends, so Playwright's Download artifacts no longer point at the files). A download the page
starts (an `<a download>` clicked, a `Content-Disposition: attachment` response, a `blob:` URL) has Chrome show its
download bubble's partial view without moving focus (`DownloadToolbarUIController::ShouldShowBubbleAsInactive`: the
partial view shows up unasked) and announce `IDS_SHOW_BUBBLE_INACTIVE_DESCRIPTION` on it (`OnBubbleAnchorAssembled`,
`GetViewAccessibility().AnnounceText`), which reaches NVDA as an alert event on a role=alert view and which NVDA's
IAccessible `event_alert` speaks as an object on focus: "This dialog is not currently focused. Press Alt-Shift A to
focus this dialog.", "alert". Asleep NVDA says nothing (the bubble is Chrome's); a download that begins while the
bubble is open adds its row unannounced. With a screen reader running the bubble never closes on its timer
(`GetAutoCloseDelay` returns `TimeDelta::Max()` under `kScreenReader`); a click in the page or Escape closes it
(`BubbleCloser`). The action during which a download began reports its file name, size and state, the bubble and the
Downloads toolbar button's tooltip, its accessible name: "1 download in progress"
(`IDS_DOWNLOAD_BUBBLE_TOOLTIP_IN_PROGRESS_COUNT`), then "New download available"
(`IDS_TOOLTIP_DOWNLOAD_ICON_NEW_DOWNLOAD`) once done; NVDA's object navigation finds the button in Chrome's tool bar.
F6 or Shift+F6 (from the page, the address bar or the permission prompt) and Alt+Shift+A focus the bubble: NVDA says
its dialog, "Recent download history", "dialog", then its first row's button, named the file name and its status line
("report dot csv 8 B bullet Done", "button" at NVDA's symbol level). Tab, Shift+Tab and the arrow keys go round the
rows' buttons and their quick actions ("Show report.csv in folder", "Open report.csv"; "Pause …", "Cancel …" while
in progress); NVDA's object navigation goes over them; Escape closes the bubble, focus back in the page; F6 goes on to
the permission prompt or the address bar and Shift+F6 back to the page, the bubble closing as it loses focus (low
confidence in that order). Pressing a button (opening the file or its folder, pausing, cancelling) isn't simulated.
The strings are Chrome's English ones for Windows from
[generated_resources.grd](https://raw.githubusercontent.com/chromium/chromium/main/chrome/app/generated_resources.grd),
in one table (`downloadWords`); the status line and byte counts follow `DownloadUIModel`'s bubble status text and
`ui::FormatBytes` ("0/8 B • Starting...", "8 B • Done", then "8 B • 2 minutes ago"; CDP gives no time left, so the time left is estimated from the bytes and time between successive progress events: "↓ 4/8 KB • 10 seconds left", "Resuming..." only before a rate is known). CDP reports an interrupted download (a network failure, a full disk) as canceled, as it does a canceled one, where Chrome words the error ("Something went wrong"): the row says "Canceled" and the result "canceled or failed". **VoiceOver**, in any of NVDA's modes, hears the bubble as
on macOS: the same `AnnounceText` reaches `ax_platform_node_mac.mm`, at `kHigh` (`AnnounceAlert`), which
`PostAnnouncementNotification` posts as `NSAccessibilityAnnouncementRequestedNotification` at
`NSAccessibilityPriorityHigh`, so VoiceOver says the grd's Mac string, "This dialog is not currently focused. Press
Command-Shift-Option A to focus this dialog." (`downloadWords.inactiveMac`), at once, cutting off what it was saying
(unlike the find bar's polite count, which queues), and lists it in VO+N's Notifications menu (high confidence in the
priority on the legacy route, medium-high overall; medium-low in its order). With "Enable Web Announcements" off
(`VoiceOverWebAnnouncementsOff`) it is silenced, as the find bar's count is: the simulation takes that setting to cover
Chrome's own interface's announcements too (low confidence). Command+Shift+Option+A (`Meta+Alt+Shift+a`,
`Command+Shift+Option+A`: `IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY`, `global_keyboard_shortcuts_mac.mm`) focuses
the bubble as Alt+Shift+A does, the page getting the keydown first (a handler cancelling it stops Chrome) and NVDA's speech not hearing it (with no bubble open it does nothing).
Focus entering the bubble (that key, F6 or Alt+Shift+A) VoiceOver speaks as the permission bubble's views dialog:
"Recent download history", "dialog", then the focused row's button ("report.csv 8 B • Done", "button", the "•" read at
VoiceOver's punctuation level; with "Automatically speak text in dialog boxes" off, the button alone); Tab, Shift+Tab
and the arrow keys are spoken as focus moves; VO+ArrowRight / VO+ArrowLeft move its cursor over the controls, focus
following, its boundary sound at either end (VO+Space, pressing, isn't simulated; no VO key reaches the page); Escape
and Shift+F6 close the bubble, VoiceOver speaking the page's focus again. NVDA's speech, F6 order and Alt+Shift+A are
unchanged.

**VoiceOver's keys** (`session/voiceover.go`). VoiceOver's modifier is written `VO+` (Control+Option on a Mac), parsed
apart from NVDA's `NVDA+` / `Insert+` / `CapsLock+`; `Command+` (or `Cmd+`) is the Mac's Command key (`VO+Command+H`). A `VO+` key
never reaches NVDA or the page. VoiceOver, a separate program, is on whatever NVDA's mode (see above): a `VO+` key works
in `Browse`, `Sleep` and every other mode as in `Focus`.

- **The VoiceOver cursor** is the one of "VoiceOver's keys and the VoiceOver cursor" (one per tab, focus following
  it onto an item that can take focus), the same one the rotor moves. The find commands and single-key Quick Nav
  search the page as NVDA's virtual buffer has it, built afresh (NVDA's own cursor stays where it was): the fields
  (links, headings, buttons, form fields, graphics, lists, tables, landmarks, …) and the plain text outside links,
  headings and the other fields read as one piece, in document order. VoiceOver says the item it lands on as
  `preset.Announce` words it for its cursor ("Mid", "heading level 2"; a link name first, "Go there", "link"),
  recorded as VoiceOver's alone, and the cursor goes on from there.
- **Nothing found:** VoiceOver plays a sound and says nothing. It is recorded as VoiceOver's `(sound: not found)`.
  The exception: VO+Command+L or VO+Command+H (single-key Quick Nav's L and H too) with the cursor on the page's last
  link or heading (or inside it) says "Last link" or "Last heading", then that item again as its cursor reads it
  ("Last link", "Quarterly report", "link"; a heading its role words first: "Last heading", "heading level 1", "Welcome"), as recorded with real VoiceOver on macOS 26.7.3 with Chrome 158 and
  Safari 26.6.2; the cursor and focus stay (`voFindLast` in `session/voiceover.go`). A heading search finding
  nothing with the cursor on no heading (on text after the last heading, say) says "Heading not found" in place of
  the sound, as [Mozilla bug 1790435](https://bugzilla.mozilla.org/show_bug.cgi?id=1790435) quotes VoiceOver on
  macOS 13 for VO+Command+H / VO+Command+Shift+H and single-key Quick Nav's H / Shift+H (medium confidence), and by analogy (lower confidence; the bug quotes no words for the rotor) for the
  rotor's Headings list moved through with VO+Command+ArrowDown / ArrowUp, VO+ArrowDown / ArrowUp off a table or
  arrow-key Quick Nav's Up / Down. The cursor and focus stay; it is speech, so said with "Mute sound effects" on
  too, and VO+Z repeats it (`voFindNone`, `voWords["findNone"]`). Searching backwards from the first heading while
  on it, the heading levels (Quick Nav's 1–6), VO+Command+M and the other find commands weren't recorded, and keep
  the sound.
- **Sounds:** VoiceOver's sound effects (VoiceOver Utility › Audio, "Mute sound effects: Turn off VoiceOver
  sound effects. This option doesn't affect VoiceOver speech") go in its feed as NVDA's sounds do, `(sound: …)`,
  VoiceOver's alone: `(sound: not found)` when nothing is found, `(sound: boundary)` when the cursor can't move
  past an edge (the page's first or last item, a text field's first or last line, a table's edge), `(sound:
  wrap)` in its place as the cursor wraps round with Allow cursor wrapping on, `(sound:
  interact)` and `(sound: stop interacting)` before what VO+Shift+ArrowDown / VO+Shift+ArrowUp say, `(sound:
  secure character)` for each character typed into a password field, where no character is spoken (TetraLogical,
  macOS 15.5 with Chrome 139: "instead a noise indicates this is secure information"; none with typing echo
  "nothing", nor for deleting or moving the caret there, low confidence), `(sound: alert)`, the alert earcon,
  just before what an assertive live region says (`role="alert"` or `aria-live="assertive"`, not a polite one;
  Patrick H. Lauke's live region tests: "prefixed with earcon"), `(sound: rotor click)` before each setting a
  two-finger rotate turns the trackpad gestures rotor to (Apple: "As you 'turn' the rotor, VoiceOver speaks each
  setting and plays a clicking sound"; said of the gesture only, so VO+Command+ArrowRight / ArrowLeft play none).
  Apple names none of them, so which play, and their names, are low confidence (medium that the alert earcon
  plays). A sound is not speech: VO+Z doesn't repeat it, VO+Shift+C doesn't copy it, the punctuation level leaves
  it alone, and it is never marked cut off nor cuts off speech.
  A preset's `VoiceOverMuteSounds` turns "Mute sound effects" on (off by default): every one of VoiceOver's
  `(sound: …)` items is left out of its feed, these and the tones the Verbosity "Play Tone" options play (`(sound:
  link tone)`, `(sound: attribute tone)`, `(sound: status tone)`, `(sound: page loading tone)`, the indentation
  tones, …; Apple doesn't say whether those count as sound effects, low confidence), so
  VO+ArrowRight past the last item says nothing. VoiceOver's speech and NVDA's sounds and beeps don't change;
  the three-finger double-tap still mutes VoiceOver's speech alone. An action's result words it the same way:
  where VoiceOver would play a sound, it says VoiceOver says nothing.
- **Voices** (VoiceOver Utility › Speech › Voices, [Detect Languages](https://support.apple.com/guide/voiceover/cpvouspvoices/mac):
  "When VoiceOver recognizes the language of the text that it's reading, it automatically switches to a voice for that
  language"): Chromium gives VoiceOver each element's language as `AXLanguage`
  (`browser_accessibility_cocoa.mm`'s `language`, from Blink's `AXObject::Language`: its `lang` inherited, not `xml:lang`).
  The text's language is found as for NVDA, except that only its nearest non-empty `lang` counts (not `xml:lang`),
  else its document's own, compared by its root ("fr" for "fr-CA") with VoiceOver's own, `Preset.VoiceOverLocale`'s
  (English with none; a German VoiceOver's feed marks English text `(voice: English)` and switches back with
  `(voice: German)`; `"zh-CN"` and `"zh-TW"` share the root `"zh"`, so neither marks the other's text). Where VoiceOver reads the page's text (the VoiceOver cursor's items, as it moves and with VO+A, VO+B,
  VO+Shift+W and the mouse; VO+L, VO+P, VO+S and VO+W; focus speech's name and value; live regions), its feed has, before
  text in another language, the voice it switches to, `(voice: French)` (the language's English name), and
  `(voice: English)` as it switches back, for its own wording (role words, states, hints, counts, its reports stay in
  its language) or English text: "(voice: French)", "Allons-y", "(voice: English)", "heading level 2". French text
  with no `lang` (or only `xml:lang`) is read in the English voice, with no marker: the emulation follows `AXLanguage`
  alone, an assumption (low confidence), as Apple's "recognizes the language of the text" may also mean recognising it
  from the text itself, so a missing marker isn't proof of what a real VoiceOver does.
  Apple prints no words for the switch (you hear another voice), so the marker is low confidence, its wording kept in
  `voWords`. Like a sound it isn't speech: VO+Z doesn't repeat it, VO+Shift+C doesn't copy it, the punctuation level
  leaves it alone, it is never marked cut off, and a muted VoiceOver (three-finger double-tap) has none; "Mute sound
  effects" keeps it. It is VoiceOver's alone: NVDA's language switching, symbols and "(not supported)" are unchanged.
  Apple states no default; it is taken to be on, as the checkbox commonly is (low-medium confidence). A preset's
  `VoiceOverDetectLanguagesOff` (or `session.SetVoiceOverDetectLanguages`) turns it off: no markers, and the agent's
  prompt says so.
- **Find commands** (Apple's [VoiceOver commands for finding items](https://support.apple.com/guide/voiceover/cpvokys08/mac)):
  VO+Command and a letter jumps to the next item of a type, with Shift the previous one. X list, T table, J control, G
  graphic, H heading, M heading of the same level as the cursor's, L link, V visited link, P plain text, E misspelled
  word (Chromium's spelling marker), Q blockquote, W blockquote of the same level, D a different kind of item
  (its role), S the same kind; B / I / U bold / italic / underlined text, C / K / O a style / colour / font change.
  B, I and U find each item the cursor stops on whose own computed style is bold (weight 700), italic or
  underlined, an element or text, as Chrome's `AccessibilityTextStyleBoldPredicate` / `Italic` / `Underline` do
  (`node->HasTextStyle(kBold)`; Blink's `SerializeStyleAttributes` in `ax_object.cc` sets `kTextStyle` on every node
  from its own style, not compared with its parent's): a bold-by-default `<h2>` is found and said as the cursor says
  it ("Mid", "heading level 2"), and each of two adjacent bold runs is found, not only where bold starts. High
  confidence. P, C, K and O move to the next / previous item of any kind, as VO+ArrowRight / VO+ArrowLeft's item:
  Chrome answers `NSAccessibilityPlainTextSearchKey`, `StyleChangeSearchKey`, `FontColorChangeSearchKey` and
  `FontChangeSearchKey` with no predicate (`nullptr`, `// TODO(dmazzoni): implement this.`), and a search with none
  matches every node that isn't invisible or ignored (`OneShotAccessibilityTreeSearch::Matches`); each keeps its name
  and its "(sound: not found)" past the last item. Medium-low confidence that VoiceOver passes that answer through. E
  is unchanged: Chrome has no misspelled-word predicate either, but newer VoiceOver probably asks for misspellings
  through `AXRangesForSearchPredicate` ([WebKit's change](https://www.mail-archive.com/webkit-changes@lists.webkit.org/msg218148.html)), which Chrome doesn't implement (low confidence). Single-key Quick Nav's P, U,
  K and O are these commands. X, G and W find what Chrome answers to VoiceOver's search keys
  (`PredicateForSearchKey` in Chromium's `browser_accessibility_cocoa.mm`, with the predicates of
  `one_shot_accessibility_tree_search.cc` and the role sets of `ax_role_properties.cc`): X a list, a description list
  (`<dl>`), a list box or a `doc-bibliography` (`IsList`, as the rotor's Lists list); G an image, an `<svg>`, a
  `graphics-symbol`, a named `<video>` or a `<canvas>` (`IsImageOrVideo`, as the rotor's Images list, but G skips a graphic inside a link, which Images lists); W any
  blockquote, whatever its depth and wherever the cursor is, as Q does: Chrome answers
  `NSAccessibilityBlockquoteSameLevelSearchKey` with the plain blockquote predicate (`// TODO(dmazzoni): implement the
  "same level" part.`; medium-high confidence, taking VoiceOver to filter nothing on top). Single-key Quick Nav's X and
  G match the same. VO+F opens VoiceOver's Find field ("Find"): the next keys or typed
  text go into it, Enter finds it (any case) from the cursor, in an item's text or name, its description or its control's value (a text field holding "two" is found by "two", a slider with aria-valuetext "Medium" by "medium" and not by its number, a colour well by "100% red", not its hex value, a button described as "Deletes the draft" by "draft", each said as the cursor says it), as Chrome answers VoiceOver's `AXSearchText` (`InitializeAccessibilityTreeSearch` in Chromium's `ui/accessibility/platform/browser_accessibility_cocoa.mm`; `OneShotAccessibilityTreeSearch::Matches` in `one_shot_accessibility_tree_search.cc` matches the name, the description and `GetValueForControl()`, high confidence; medium-low confidence that VO+F's field goes through `AXSearchText`, which Apple's guide doesn't say), and Escape closes it; VO+G / VO+Shift+G find it again
  forwards / backwards (Escape or an empty field keeps the last search). The field is a native text field, so VoiceOver
  echoes typing in it as in any text field, at the session's typing echo, capitals, punctuation and phonetics settings
  ("t", "w", "o", then "two" when a space finishes the word, by default), and Backspace says the deleted character as
  `VoiceOverDeleting` has it. VoiceOver keeps its own past searches for the session (most recent first, no duplicates
  in any case, 20 kept; separate from NVDA's Find history): in the open field ArrowUp / ArrowDown, and VO+ArrowUp /
  ArrowDown alike, step through them (the VoiceOver cursor stays where it is), each said by its text alone and put in
  the field, "(sound: boundary)" past either end, Return finds the one shown, and Command+Backspace (`Meta+Backspace`;
  Apple's Command-Delete) deletes it, leaving the field empty (the deletion is echoed as `VoiceOverDeleting` has it; on
  typed text, with no past search shown, it clears the text the same way; other Command keys and Fn keys do nothing in
  the field, and other VO keys keep their own commands) ([Apple: Use VoiceOver to navigate by
  Find](https://support.apple.com/guide/voiceover/vo14100/mac): "To review past searches, press VO-F to display the
  search panel, then press the Up Arrow or Down Arrow key", "Repeat a previous search: Press Return", "Delete a search:
  Press Command-Delete"; [Apple's navigation commands](https://support.apple.com/guide/voiceover/cpvokys04/mac): "While
  finding text, cycle through search item history", VO-Up Arrow or Down Arrow; Apple prints no words for these, so the
  wording, the ends' sound, the cap of 20 and the field left after a deletion are low confidence). Nothing typed in the
  field reaches the page or NVDA. VO+Shift+F opens the Find Commands menu, which lists these commands (see VoiceOver's
  help and command menus below).
- **Quick Nav** (Apple's [Use Quick Nav](https://support.apple.com/guide/voiceover/vo27943/mac)), both off by default,
  their toggles said ("Quick Nav on" / "off", "Single-Key Quick Nav on" / "off"):
  - **Arrow-key Quick Nav**, VO+Shift+Q (or `ArrowLeft+ArrowRight`, Left and Right together, as in older macOS):
    ArrowLeft / ArrowRight are VO+ArrowLeft / VO+ArrowRight, Shift+ArrowLeft / Shift+ArrowRight are
    VO+Shift+ArrowLeft / VO+Shift+ArrowRight (over groups: "If Quick Nav is turned on, press Shift-Right Arrow or Left
    Arrow"), `ArrowRight+ArrowDown` / `ArrowLeft+ArrowDown` are
    VO+Shift+ArrowDown / VO+Shift+ArrowUp (start / stop interacting), `ArrowUp+ArrowDown` is VO+Space (press the item),
    `ArrowLeft+ArrowUp` / `ArrowRight+ArrowUp` turn the rotor to the previous / next list, saying it, as
    VO+Command+ArrowLeft / ArrowRight do (the rotor VO+U opens: Headings, Links, Form Controls, …, see below), and
    ArrowUp / ArrowDown move to the previous / next item of that list, as VO+Command+ArrowUp / ArrowDown do. These
    arrows don't reach the page.
  - **Single-key Quick Nav**, VO+Q: outside a text field (where they type), character keys are VoiceOver's and don't
    reach the page. Apple's examples: `b` / `B` next / previous button (a button, pop-up or toggle button, or a
    switch: Chrome's `AccessibilityButtonPredicate`, as the rotor's Buttons list), `1` / `!` next / previous heading of level 1
    (likewise 2–6, Shift giving `@ # $ % ^`). The others are VoiceOver Utility's Quick Nav Commander defaults, not
    published by Apple. `w` / `W` next / previous landmark, as the rotor's Landmarks list matches them (medium
    confidence; the [W3C APG landmarks page](https://www.w3.org/WAI/ARIA/apg/example-index/landmarks/at.html): "W
    (Quick Nav): Go to next landmark"); `r` text field, `c` form control, `i` image and `s` static text, matched as
    the rotor's Text Fields, Form Controls, Images and Static Text lists (low to medium confidence, a
    [community table](http://www.blindcarefoundation.org/mac-voiceover-keyboard-commands)); `m` / `M` next /
    previous item of the same type, matched as the find command VO+Command+S matches it (medium confidence: the
    community table and the California Department of Education's
    [Quick Nav page](https://srt.csb-cde.ca.gov/voiceover/mac/mac-12.0-quicknav.html)); H heading, L link, T table
    (medium confidence;
    [AAT Solutions' VoiceOver tutorial](https://aatsolutions.uk/resources/screen-reader-tutorials/voiceover)), and
    the find commands' other letters (X, J, G, V, P, E, Q, D, U, K, O). They are one table in the code
    (`voSingleKeys`), and the VO+Command find commands keep their letters (VO+Command+M stays heading of the same
    level). Another character key does nothing.
  - **User Quick Nav keys** (`Preset.VoiceOverCommands`, `session.SetVoiceOverCommands`; Apple's Quick Nav page: you
    can "view and change the default single-key assignments, and add your own", and
    [Customize key commands and trackpad gestures](https://support.apple.com/guide/voiceover/vo14096/mac): a "Quick
    Nav" input is "one or more keys (such as a letter key with the Shift key)"): a VoiceOver User command set's
    `quickNav` assignment gives a command a character key (with Shift at most), taken while single-key Quick Nav is
    on outside a text field, or an arrow (Shift with it at most) or two arrows together, taken while arrow-key Quick
    Nav is on. It overrides the key's default (`b` reassigned to "Find the next link" no longer finds buttons; `Shift+B`
    still finds the previous one) or extends the table (`y` given "Find the next heading"); Left+Right stays the
    toggle. The command runs as its own key does where the cursor is ("Find the next button" as `b`, "Open the
    VoiceOver rotor" as VO+U), saying what that key says; keyboard help and the Quick Nav category of the Commands menu list the
    user's keys. The key reaches neither the page nor NVDA.
  - **Quick Nav options** (VoiceOver Utility's Commands > Quick Nav,
    [Apple](https://support.apple.com/guide/voiceover/commands-category-voe7adb19917/mac); `session/voquicknav.go`).
    Apple states no default for any of them: each default is the behaviour above (low confidence).
    - "Always allow typing in text fields" ("Type text instead of entering commands when the VoiceOver cursor is
      focused on a text area"; [AppleVis](https://applevis.com/bugs/mac/cannot-use-first-letter-navigation-tables-single-key-quick-nav-when-always-allow-typing)
      dates it to macOS 14.2): on by default, a focused text field takes the character keys single-key Quick Nav
      would. `Preset.VoiceOverQuickNavTypingOff` (`session.SetVoiceOverQuickNavTyping`) turns it off: while
      single-key Quick Nav is on, a character key in a focused text field is its Quick Nav key ("single key quicknav
      might activate and try to move the cursor to a different element") and doesn't reach the field, and the `type`
      action goes key by key through VoiceOver ("VoiceOver took N of the typed characters…"). Once VoiceOver
      interacts with the field (VO+Shift+ArrowDown on it), keys type again, until VO+Shift+ArrowUp. Chrome's address
      bar and find bar, and a `role="application"` (with "Always allow keyboard commands to navigate websites" off),
      still get them. Keyboard help and the Commands menu follow it.
    - "Left and right arrow keys": what `ArrowLeft+ArrowRight` does. `Preset.VoiceOverQuickNavLeftRight`
      (`session.SetVoiceOverQuickNavLeftRight`): `arrow`, the default, toggles arrow-key Quick Nav; `single` toggles
      single-key Quick Nav, saying "Single-Key Quick Nav on" / "off" as VO+Q does; `both` turns both on when both
      are off, otherwise both off, saying "Quick Nav on" / "off" (low confidence: Apple doesn't say what it does when
      only one is on); `nothing` leaves the two arrows to the page while arrow-key Quick Nav is off, and does nothing
      while it is on. The Commands menu's and keyboard help's entry for the chord follows it ("Turn single-key Quick
      Nav on or off", "Turn arrow-key and single-key Quick Nav on or off", none for `nothing`; low confidence).
    - "When toggling Quick Nav": Speak, the default, says the words above. `Preset.VoiceOverQuickNavToggleTone`
      (`session.SetVoiceOverQuickNavToggleTone`) sets Play Tone: VO+Q, VO+Shift+Q and `ArrowLeft+ArrowRight` play
      `(sound: quick nav on)` / `(sound: quick nav off)` (Apple names no sound: low confidence, in `voWords`) in place
      of the words. They are sounds: VO+Z doesn't repeat them, and "Mute sound effects" (`VoiceOverMuteSounds`)
      mutes them.

    They aren't among the settings an Activity carries (Apple lists Verbosity, Voices, Navigation and Hot Spots).
    NVDA is unchanged: VO keys and Quick Nav keys never reach it, and in its modes that take the keys (browse mode
    and the others) keys go where they went before.
- **Trackpad Commander** (Apple's [VoiceOver gestures on Mac](https://support.apple.com/guide/voiceover/vo27992/mac)
  and [trackpad commands](https://support.apple.com/guide/voiceover/cpvokys10/mac)), VoiceOver driven by trackpad
  gestures: the `voGesture` action, `{"gesture": "flickRight"}`, one of a fixed set of gesture names (validated in the
  `action` package, `action.VOGestures`; the blind preset allows it). An optional `modifier` (`Command`, `Option`,
  `Shift` or `Control`) makes a gesture a VoiceOver User command set assigns (see VoiceOver's User command set
  below); with none assigned it does nothing. Like a VO key a gesture is heard only while
  VoiceOver is on (NVDA in focus mode), cuts VoiceOver's speech off, and never reaches NVDA or the page: NVDA's feed is
  empty for every gesture. It is off by default: `voTwoFingerRotateClockwise` (VO with a two-finger rotate clockwise)
  turns it on, `voTwoFingerRotateCounterclockwise` off, said "Trackpad Commander on" / "Trackpad Commander off" (Apple
  prints no words for them: low confidence, kept in `voWords`); every other gesture does nothing until it is on. Most
  gestures run the handler of the VO key whose command Apple gives it (`session/votrackpad.go`), so their words and
  sounds are that key's; touch, tap and drag speak the cursor's item, and `twoFingerFlickUp` reads from the top:
  - `flickRight` / `flickLeft`: VO+ArrowRight / VO+ArrowLeft, the next / previous item.
  - `touch`, `tap`, `drag`: speak the item in the VoiceOver cursor, or play `(sound: blank area)` when it is on no item (Apple: "play a sound effect to indicate a blank area"; the sound's name is a guess).
  - `doubleTap`, `splitTap`: VO+Space. `twoFingerFlickRight` / `twoFingerFlickLeft`: VO+Shift+ArrowDown /
    VO+Shift+ArrowUp, start / stop interacting (`(sound: interact)` / `(sound: stop interacting)`).
  - `twoFingerRotateClockwise` / `twoFingerRotateCounterclockwise`: VO+Command+ArrowRight / ArrowLeft, the rotor's next
    / previous list, said after the rotor's click, `(sound: rotor click)` (Apple: "As you 'turn' the rotor, VoiceOver
    speaks each setting and plays a clicking sound"; the keys play none; the sound's name is a guess, and "Mute sound
    effects" silences it). `flickDown` / `flickUp`: the rotor's next / previous item, as VO+Command+ArrowDown /
    ArrowUp (silent when there is none, as the keys are); on a slider or stepper VoiceOver interacts with, VO+ArrowDown
    / VO+ArrowUp, which decrease / increase it.
  - `twoFingerFlickDown`: VO+A, from the cursor to the end. `twoFingerFlickUp`: the page from the top, as VO+A reads
    from before its first item. `tripleTap`: VO+Fn+F3.
  - `threeFingerFlickDown` / `threeFingerFlickUp` ("Three-finger flick up or down": scroll one page) scroll the page
    down / up by one viewport height, `threeFingerFlickRight` / `threeFingerFlickLeft` ("Three-finger flick in any
    direction": move content or the scroll bar) right / left by one viewport width, as VoiceOver Utility's "Scroll
    gesture moves content instead of scroll bar" is by default (off: the gesture moves the scroll bar, so a flick down
    scrolls down; `Preset.VoiceOverTrackpadScrollContent` turns it on, see Trackpad Options below). They say nothing;
    where the page can't go further, `(sound: boundary)`.
  - `threeFingerTap` ("Read the current scroll page"): "Page N of M", N = floor(scrollTop / clientHeight) + 1 and M =
    ceil(scrollHeight / clientHeight) of the document (N = M once scrolled to the end, the same for X / Y), with " and Horizontal page X of Y" only when it scrolls
    sideways (Apple's example, "Page 4 of 15 and Horizontal page 1 of 2": medium confidence, in `voWords`).
  - `twoFingerScrub`: Escape, to VoiceOver's open rotor menus, Item Chooser, Actions or help menus, Find field, custom
    label field, keyboard help or scrolling (VO+Shift+S) (closing it), or stopping multiple selection; Escape sent on
    to the page isn't simulated, as the gesture reaches neither NVDA nor the page.
  - `twoFingerTap` ("Pause or resume speaking"): pauses what VoiceOver said so far in the batch, marked cut off
    (`VoiceOverCutOff`), as NVDA's Shift pauses its speech; a second `twoFingerTap` before VoiceOver says anything new
    resumes it, heard whole. New VoiceOver speech, anything else cutting VoiceOver off, a wait or the end of the
    actions drops the paused speech.
  - `threeFingerDoubleTap` ("Mute or unmute VoiceOver"): VoiceOver's speech is muted until a second one: its spoken
    items are left out of its feed (an item both readers speak keeps NVDA's share). Its sound effects still play:
    Apple doesn't say whether the mute silences them too (VoiceOver Utility mutes them with a separate setting), so
    this is low confidence.
  - Apple prints no words for the pause or the mute: VoiceOver says nothing, and the action's result says what
    changed ("VoiceOver's speech is paused" / "resumed", "muted" / "unmuted").
  - `threeFingerTripleTap` ("Turn the screen curtain on or off") toggles VoiceOver's screen curtain, the one
    VO+Shift+Fn+F11 toggles: VoiceOver says nothing, and the action's result says it is now on or off and has no
    audible effect.
  - The two-finger double-taps near the trackpad's edges run the key NumPad Commander maps to the same command, so the
    words and results are that key's: `twoFingerDoubleTapTop` ("Two-finger double-tap near the top of the trackpad":
    go to the menu bar) is VO+M, Chrome's Mac menu bar ("menu bar", "Apple", "menu bar item");
    `twoFingerDoubleTapBottom` (go to the Dock) is VO+D, which leaves the browser and
    says nothing, as the key does; `twoFingerDoubleTapLeft` (open the Application Chooser) is VO+Fn+F1+F1;
    `twoFingerDoubleTapRight` (open the Window Chooser for open windows and system dialogs) is VO+Fn+F2+F2.
  - In VoiceOver's open menus (Chrome's Mac menu bar VO+M and context menu VO+Shift+M open, the rotor menus, the Item Chooser, the Actions menu, the help, Commands and
    Notifications menus, the Hot Spot, Activity, Window and Application Choosers) `flickDown` / `flickUp` are ArrowDown
    / ArrowUp, moving the selection, and `doubleTap` / `splitTap` Return, choosing it (performing the action, jumping
    to the rotor item), said as the keys are; `twoFingerScrub` is Escape. For the Actions menu this is medium
    confidence ([AFB, macOS 27](https://afb.org/watchos-macos-features-27): "It is now possible to use the trackpad to
    activate the Actions menu", a vertical swipe moving through it and a double-tap choosing); for the other menus it
    is low confidence, by analogy. Other gestures do nothing in a menu, and with Find, the label field, keyboard help
    or scrolling open, gestures other than the scrub do nothing.
  - Command-drag (`drag` with `modifier` `Command`: "Press Command while dragging your finger around on the trackpad
    in a text field or while interacting with a text element", "Change the granularity with which VoiceOver reads
    text (by word, line, sentence, or paragraph)"), on a text field or a text element (a static text or paragraph)
    the VoiceOver cursor is on, interacting with it (`twoFingerFlickRight`, VO+Shift+ArrowDown) or not, steps that
    item's reading granularity word → line → sentence → paragraph → word, saying the new unit's name ("Line",
    "Sentence", "Paragraph", "Word"; low confidence: Apple prints no words for it). The granularity is the
    cursor's, kept on its item: stopping interaction keeps it, and the cursor leaving the item resets it, the flicks
    moving by item again.
    - In a text field VoiceOver interacts with, `flickRight` / `flickLeft` then read the next / previous line,
      sentence or paragraph from VoiceOver's own position in the text, as VO+L, VO+S or VO+P reads it there ("blank"
      for an empty one; the boundary sound past either end; the caret doesn't move); at word they read words, as
      VO+ArrowRight / VO+ArrowLeft do there.
    - On a text field or text element without interacting, `flickRight` / `flickLeft` read the next / previous
      word, line, sentence or paragraph of its text instead of moving the cursor, from VoiceOver's own position in
      that text, as VO+W, VO+L, VO+S or VO+P reads it, the cursor staying on the item (the boundary sound past
      either end). That position starts where those readers read: a text field's caret when it is focused, else the
      start of its text; for a text element, its paragraph's text (as VO+P reads it, "link" before a link's text,
      laid out in the lines it is drawn on), from the item's own start in it.
    - VO+ArrowRight / VO+ArrowLeft on the keyboard keep to words in a field VoiceOver interacts with, and to items
      elsewhere (low confidence: Apple doesn't say whether the gesture changes them too). Low confidence too: that
      the flicks are what reads by the chosen unit. Apple's row says only that Command-drag changes the granularity
      VoiceOver reads text by, and lists flickRight / flickLeft as "Move the VoiceOver cursor to the next / previous
      item"; they were chosen because they are the gestures that step through text, and the drag itself reads
      nothing. Elsewhere, unless the User command set assigns it, nothing is said and the result says so.
  - Trackpad Options (VoiceOver Utility > Commands > Trackpad Options, Apple's
    [Commands category](https://support.apple.com/guide/voiceover/commands-category-voe7adb19917/mac);
    `session/votrackpadoptions.go`). Apple states no default for any of them; each is off by default, the behaviour
    above, and each needs a preset that allows `voGesture` (`preset.Validate` refuses one turned on otherwise). The
    agent's prompt names those turned on. NVDA doesn't change: the gestures never reach it, and its feed is the same
    with them on.
    - "Scroll gesture moves content instead of scroll bar" (`Preset.VoiceOverTrackpadScrollContent`,
      `session.SetVoiceOverTrackpadScrollContent`). Apple: "When you scroll, by default content moves in the opposite
      direction of the direction you're scrolling". On, the content follows the finger, so each three-finger flick
      scrolls the opposite way: `threeFingerFlickDown` moves the content down, revealing what is above, so the page
      scrolls up a page; `threeFingerFlickUp` scrolls down, `threeFingerFlickRight` left, `threeFingerFlickLeft`
      right. The boundary sound and the result are as above.
    - "Automatically select items in lists and tables" (`Preset.VoiceOverTrackpadAutoSelect`,
      `session.SetVoiceOverTrackpadAutoSelect`). Apple: "Have VoiceOver automatically select the list or table item
      you're touching when you lift your finger from the trackpad". On, `touch`, `tap` and `drag` on an option, row,
      grid cell or tree item of a list box, grid, tree grid or tree (or an item Chromium gives a selected state; the
      items VO+Command+Return selects) also select it after saying it: a click at its centre, real pointer events, as
      VO+Return selects (Chromium's Cocoa bridge exposes no settable selection, so the page's own pointer handling
      selects). While VO+Command+Return's multiple selection is on in that list, it is a Command-click adding the
      item, and an item already selected is left alone. VoiceOver says nothing of its own: the page's selection change
      is heard as any change, as after VO+Return, and the result says it selected the item. Flicks and the keyboard's
      VO keys don't select.
    - "Pause speech when not touching the trackpad" (`Preset.VoiceOverTrackpadPauseSpeech`,
      `session.SetVoiceOverTrackpadPauseSpeech`). Apple: "Have VoiceOver pause speech when you lift your finger off
      the trackpad while dragging". The gestures are discrete, so it is modelled narrowly (low confidence): on, what
      `drag` says is paused as its finger lifts at its end, marked cut off (`VoiceOverCutOff`) as `twoFingerTap`
      pauses it, and the result says so. The next `touch` or `drag` (the finger back on the trackpad) resumes it,
      heard whole, and says nothing new, the VoiceOver cursor being on the same item; a resuming `drag` lifts at its end too, so it pauses the speech again (only a `touch` leaves it resumed); `twoFingerTap` resumes it too.
      New VoiceOver speech, a wait or the end of the actions drops it. `touch` and `tap` aren't paused.
- **NumPad Commander** (Apple's [general commands](https://support.apple.com/guide/voiceover/cpvokys01/mac): VO-Clear
  "turn the option to control VoiceOver with numeric keypad keys on or off", "only available if your keyboard has a
  designated Clear key"; [VoiceOver Utility > Commanders > NumPad](https://support.apple.com/guide/voiceover/cpvounum/mac);
  the [NumPad Commander chart](https://help.apple.com/voiceover/vo/en/VONumPad.html); `session/vonumpad.go`),
  VoiceOver driven by the numeric keypad. It is off by default. VO+Clear (`VO+NumLock` too, the Mac keypad's Clear key
  by its code) turns it on or off for the session, said "NumPad Commander on" / "NumPad Commander off" (Apple prints no
  words for them: low confidence, kept in `voWords`). While it is on, Playwright's keypad keys (`Numpad0` …
  `Numpad9`, `NumpadAdd`, `NumpadSubtract`, `NumpadMultiply`, `NumpadDivide`, `NumpadDecimal`, `NumpadEnter`,
  `NumpadEqual`, and `Clear` or `NumLock` for the Clear key), alone, with one modifier (`Command+Numpad7`,
  `Option+…`, `Control+…`, `Shift+…`) or with Keypad 0 held (`Numpad0+Numpad4`), are VoiceOver's, with Apple's default
  assignments. Most run the handler of a VO key the session has, as that key does where VoiceOver is (in its menus,
  Find field and scrolling too), so their words and sounds are that key's, and a key whose command leaves the browser
  keeps that key's answer; the result starts "NumPad Commander, Numpad8 (Move up): ":
  - No modifier: Clear the Dock (VO+D), `=` the menu bar (VO+M), `/` the Window Chooser (VO+Fn+F2+F2), `*` the
    desktop (VO+Shift+D), 7 / 9 stop / start interacting (VO+Shift+ArrowUp / ArrowDown), 8 / 2 / 4 / 6 move up / down
    / left / right (VO+arrows), 5 the default action (VO+Space), `−` the VoiceOver Help menu (VO+H), `+` the shortcut
    menu (VO+Shift+M), 1 the Item Chooser (VO+I), `.` Escape (closing VoiceOver's menu, Find field, label field or
    scrolling, or stopping multiple selection, after which the Escape reaches the page as plain Escape does;
    with nothing of VoiceOver's open, Escape reaches the page, VoiceOver saying nothing of its own and NVDA hearing
    only what the page did, such as a dialog closing and its focus returning; not in Chrome's address bar or find
    bar); 3, 0 and Enter are unassigned.
  - Command, reading text: Clear / `=` the previous / next sentence (VO+Command+PageUp / PageDown), 7 / 8 the previous
    / next word and 4 / 5 the previous / next line (the Text table's VO+ArrowLeft / ArrowRight and VO+ArrowUp /
    ArrowDown), `/` and `*` the previous / next underline, 9 and `−` italic, 6 and `+` bold (the find commands,
    VO+Command+Shift+U / VO+Command+U, I, B), 3 Find (VO+F), Enter select the text in the VoiceOver cursor
    (VO+Shift+A), `.` text attributes (VO+T); 0 is unassigned. 1 / 2 read the previous / next character. No VO key
    does that (Apple's text commands have only VO+C, the character under the cursor), so these keys move VoiceOver's
    own position in the text by one character and say it as VO+C words it ("(higher pitch)", "H" for a capital).
    They step by the same character unit as the rotor's Characters list, whatever the rotor is on. Past either end
    VoiceOver plays its boundary sound and its position stays. In a text field VoiceOver interacts with, they start
    from VoiceOver's position there: right after VO+Shift+ArrowDown, the first Command+Numpad2 says the first
    character. On a text field VoiceOver doesn't interact with, or on a static text or paragraph, they step through
    the item's text from where VO+C reads (the caret of a focused field, the start of the field's text, or the static
    text's own start in its paragraph). That case is low confidence, because Apple doesn't say what these keys do
    there. On any other item they aren't simulated. Saying each character as VO+C does is medium confidence, because
    Apple prints no wording for these keys. The caret never moves, so NVDA hears nothing.
  - Option, positioning: 1–9 move to a spot of a 3×3 grid on the screen, not simulated (the session has no screen);
    Clear and `=` resize the item or window (VO+Command+~, VO+~), `/` and `*` move it (VO+Command+`` ` ``, VO+`` ` ``),
    `−` and `+` report the item's size and position (VO+Fn+Command+F3, VO+Fn+Command+F3+F3) (medium confidence in
    which of each pair is the item's).
  - Control: 5 clicks the mouse (VO+Shift+Space); the rest are unassigned.
  - Shift: Clear / `=` / `/` / `*` link the VoiceOver cursor, keyboard focus and mouse (Clear: the cursor to the mouse, VO+Shift+Fn+F5; `=`: the mouse to the cursor, VO+Fn+Command+F5; `/`: the cursor to the keyboard focus, VO+Shift+Fn+F4; `*`: the keyboard focus to the cursor, VO+Fn+Command+F4), 5 row and column numbers
    (VO+Shift+T), 1 / 3 the row / column description (VO+R / VO+C), on a table cell only, `+` a disclosure triangle
    (VO+Backslash), `−` VoiceOver Utility (VO+Fn+F8), `.` the window's contents (VO+Shift+W), 7 the parent row in an outline (VO+Command+Backslash: on a tree item
    or a treegrid row or cell; elsewhere it leaves the browser, as the key does); 9 (header) and Enter (header
    description) aren't simulated; 8, 4, 6, 2 and 0 are unassigned.
  - Keypad 0 held, web searching, previous / next: Clear / `=` tables, `/` / `*` images, 7 / 8 controls, 4 / 5
    headings, 1 / 2 links, 3 / Enter visited links (the find commands, VO+Command+Shift+letter / VO+Command+letter), 9
    / `−` web spots (VO+Command+[ / ]), 6 / `+` auto web spots (VO+Command+Shift+N / N), `.` the web rotor (VO+U).
  - An unassigned key, modifiers held together, and a command that isn't simulated do nothing, and the result says
    so. Every keypad key cuts VoiceOver's speech off and reaches neither NVDA, in any of its modes (as with the VO
    lock), nor the page: no digit is typed. **While it is on NVDA no longer hears its numpad review and object
    navigation keys** (Numpad7 / 8 / 9 …, below); NVDA+ keys (NVDA+Numpad5) stay NVDA's. Off, the keypad is NVDA's
    and the page's as before. Keyboard help (VO+K) says a keypad key's name ("Keypad 8", "Command-Keypad 7", "Keypad
    0-Keypad 4") and command, and the Commands menu (VO+H+H) lists the assignments in a "NumPad Commander" category
    after General (and Quick Nav), Return running one; both only while it is on (the key names and the category are
    low confidence). A User command set's VO key doesn't change what a keypad key runs.
- **Braille Keyboard Input** (macOS 26; Apple's [Braille Keyboard Input](https://support.apple.com/guide/voiceover/braille-keyboard-input-vo1caec52b00/mac):
  "With VoiceOver on, press VO-Y to turn Braille Keyboard Input on or off", to "type braille and execute braille
  commands—just like you would on an external braille display"; `session/vobraille.go`), VoiceOver driven by braille
  chords on the home row. It is off by default. VO+Y turns it on or off for the session, said "Braille keyboard input
  on" / "Braille keyboard input off" (Apple prints no words for them: low confidence, kept in `voWords`). The dots are
  the Perkins layout ("On a U.S. English keyboard, use ASDF and JKL; for the 8 braille dots"; AppleVis's
  [macOS Tahoe article](https://www.applevis.com/blog/macos-tahoe-new-features-changes-improvements-bugs-blind-deafblind-low-vision-users):
  "F, D, S, J, K, L, A and semicolon act as braille dots 1–8"): `f` `d` `s` dots 1 2 3, `j` `k` `l` dots 4 5 6, `a`
  dot 7, `;` dot 8. While it is on, the keys pressed together are written as one key, as arrow chords are (`f+j`,
  `d+k+Space`; any order, each key once), and a `type` action's characters go one at a time, each a key alone (`fd`
  is dot 1, then dot 2). The result starts "Braille keyboard input, d+k+Space (Dots 2-5 + Space, Open Shortcut
  Menu): ".
  - Without Space a chord types a character. "By default, VoiceOver uses uncontracted six-dot braille to display
    braille output and interpret braille input" ([vo15607](https://support.apple.com/guide/voiceover/use-braille-displays-with-voiceover-vo15607/mac)),
    so dots 1–6 are a cell of uncontracted English braille (UEB grade 1, kept in one table, `voBrailleCells`): a = 1,
    b = 12, c = 14, d = 145, e = 15 … z = 1356, and `,` 2, `;` 23, `:` 25, `.` 256, `!` 235, `?` 236, `'` 3, `-` 36;
    dot 6 alone (the capital indicator) makes the next letter a capital, dots 3-4-5-6 (the numeric indicator) make a
    to j the digits 1 to 0 until a space (a comma and a period go on with the number, "1,3"; any other cell ends it); Space alone types a space. The character goes into the focused text field as
    if typed: the field's input events fire (no key events: VoiceOver isn't a keyboard), and VoiceOver echoes it at its
    typing echo (`Preset.VoiceOverTypingEcho`). Outside a text field, in Chrome's address bar or find bar, for a cell
    with no character, or with dots 7 or 8 among others, nothing is typed, and the result says so. With VoiceOver's
    menus, Find field, label field or scrolling open, the character goes to them as its key (it filters the Item
    Chooser); in Chrome's context menu or the menu bar VO+Shift+M / VO+M opened, as that key too.
  - With Space a chord is one of Apple's [braille display commands](https://support.apple.com/en-us/103560), each
    running the session's handler for it, said as that key says it: Dot 1 / Dot 4 + Space the previous / next item
    (VO+ArrowLeft / ArrowRight), Dot 3 / Dot 6 + Space up / down (VO+ArrowUp / ArrowDown), Dots 1-2-3 / 4-5-6 + Space
    the first / last item (VO+Home / End), Dots 2-3-6 / 3-5-6 + Space start / stop interacting (VO+Shift+ArrowDown /
    ArrowUp), Dots 3-6 + Space the item's action (VO+Space), Dots 2-3 / 5-6 + Space the previous / next rotor setting
    (VO+Command+ArrowLeft / ArrowRight), Dots 2-4 + Space the Item Chooser (VO+I), Dots 2-3-4 + Space the menu bar
    (VO+M), Dots 2-5 + Space the shortcut menu (VO+Shift+M), Dots 1-2-3-4-5 + Space QuickNav (VO+Shift+Q), Dots 1-2 +
    Space Escape (closing VoiceOver's menu, Find field, label field or scrolling, or stopping multiple selection,
    after which the Escape reaches the page as plain Escape does; with nothing of VoiceOver's open Escape reaching
    the page, as with NumPad Commander). Dots 2-3-4-5 + Space is Tab, Dots 1-4-5 + Space or dot 7 (alone or
    with Space) Delete, Dots 1-5 + Space or dot 8 (alone or with Space) Return: these keys reach
    the page (VoiceOver echoing what they did in a field: Delete the deleted text, Return submitting a form), NVDA
    not hearing them.
  - More commands run the VO key Apple's command is, said and done as that key: Dots 1-2-4 + Space Find (VO+F; the
    chords after it type into the Find field, as any character goes to it, and Dots 1-5 + Space or dot 8 is its
    Return), Dots 1-2-3-5 + Space reads the VoiceOver cursor (VO+A), Dots 2-3-4-5-6 + Space its text attributes
    (VO+T), Dots 2-3-5-6 + Space selects all the text in the VoiceOver cursor (VO+Shift+A, Apple's [text
    commands](https://support.apple.com/guide/voiceover/cpvokys06/mac)), Dots 1-2-5 + Space VoiceOver Help (VO+H),
    Dots 1-3 or 1-3-7 + Space keyboard help (VO+K; while it is on, the chords after it are described, not run, as keys
    are), Dots 1-2-3-4-6 + Space a custom label (VO+Slash), Dots 1-2-3-4-5-6 + Space the screen curtain
    (VO+Shift+Fn+F11). Dots 1-3-6 + Space (VoiceOver Utility, VO+Fn+F8) and Dots 2-5-6-7 + Space (the desktop,
    VO+Shift+D) give that key's answer: it leaves the browser, which isn't simulated.
  - Those with no VO key do what Trackpad Commander's gesture for them does: Dots 1-2-3-4 + Space pauses or continues
    VoiceOver's speech (the two-finger tap), Dots 1-3-4 or 1-3-4-7 + Space turns it off or on (the three-finger
    double-tap; muted, VoiceOver says nothing until it is on again), Dots 2-4-6 / 1-3-5 / 3-4-5-6 / 1-4-5-6 + Space
    scroll the page one page left / right / up / down (as a three-finger flick, silently, the boundary sound when it
    can't go farther), and Dots 3-4 + Space says the page number ("Page 2 of 5", and the horizontal page when it
    scrolls sideways; the three-finger tap). Scrolling and the page number do nothing at the window level, and these
    commands do nothing while VoiceOver's menus, Find field, label field or scrolling, or Chrome's context menu or
    menu bar, have the keys.
  - Panning (Dot 2 / Dot 5 + Space) does nothing with `Preset.VoiceOverBraille` off: there is no braille display to
    pan, and the result says so. With it on, it moves the display one window (40 cells, fewer where word wrap ends it
    before a word) left or right along the line VoiceOver shows (see **Braille display output** below), saying
    nothing and leaving the VoiceOver cursor where it is; past the line's end it shows the next line, past its start
    the previous one, and at the page's first or last line it stays. Move to next item (Dot 4 + Space) is apart: it
    moves the VoiceOver cursor.
  - Dots 2-4-5-6 + Space reads the page starting at the top: the VoiceOver cursor goes to the page's first item and
    VO+A's reading ("Read from the current location on a webpage to the end of the page",
    [vo27972](https://support.apple.com/guide/voiceover/web-commands-vo27972/mac)) goes on from there, the cursor
    ending where it stops, as Trackpad Commander's two-finger flick up (medium confidence).
  - Select left / right (Dots 2-3-5 / 2-5-6 + Space) press Shift+ArrowLeft / Shift+ArrowRight in a focused text field:
    the key goes on as a `press` of it does, so VoiceOver's selection echo says the selected text and "selected" and
    NVDA hears that key (never the chord), as it would the same `press`. Outside a text field they do nothing and the
    result says so (low confidence: Apple gives the names only).
  - Dots 1-3-4-5 + Space toggles the announcement history
    ([vo15621](https://support.apple.com/guide/voiceover/review-announcements-vo15621/mac)): with
    `Preset.VoiceOverBraille` on the display shows VoiceOver's last 30 announcements (the live region and `ariaNotify`
    announcements VO+N's Notifications menu keeps its last 20 of, and web notifications' banners and alerts), the most
    recent first, as a "VoiceOver braille: …" announcement. While it is shown, ArrowUp or Dot 3 + Space goes toward the
    oldest and ArrowDown or Dot 6 + Space toward the most recent (where NVDA's mode doesn't take the arrows), VoiceOver
    saying nothing (braille only, low confidence); the chord again closes it and shows the current line again. With
    the display off there is nothing to show it on, and the result says so, as with panning. Router keys, and the
    status cell's dots for unread announcements, aren't simulated (status cells are off).
  - Mapping a braille key to Shift, Command, Control, Option or Fn: Dots 4-7, 1-7, 3-7, 2-7, 5-7 + Space add that
    modifier to the next chord's key; Dots 4-8, 1-8, 3-8, 2-8, 5-8 + Space latch it until the same chord comes again.
    The keys that take them are a character chord (its character, a capital as Shift with the letter), Space, Tab,
    Delete, Return and Escape: Dots 1-7 + Space then Dot 1 presses `Meta+a`, which goes on as that `press` would
    (NVDA hears `Meta+a`, the page gets it). Fn makes Delete Forward Delete and is otherwise dropped. Any other command
    chord takes no modifier and drops the one-key mapping. VoiceOver says nothing (low confidence); the result says
    what is mapped and latched. VO+Y off forgets them.
  - Left out, doing nothing (the result says the command isn't simulated): volume up / down (3-4-5, 1-2-6), translate
    (4-5) and contracted braille (1-2-4-5), each + Space. A chord with Space Apple's list lacks does nothing either.
  - Every chord cuts VoiceOver's speech off and reaches neither NVDA nor the page as a key; NVDA hears only its
    effects through its own rules (the text a field got, a focus change). Where NVDA's browse mode (or another mode
    that looks at the keys) would take the keys, it wins, as over Quick Nav (see "When both readers would take a key"):
    the keys are NVDA's there, as with the mode off. Keys with a modifier, arrows, VO keys, Command keys and the other
    letters keep their meaning. Off, every key reaches NVDA and the page as before. Keyboard help (VO+K) says a chord's
    name ("Dots 1-4-5 + Space", "Dot 7", "Dots 1-4"; low confidence) and its command or the character it types, and the
    Commands menu (VO+H+H) lists Apple's commands in a "Braille Keyboard Input" category after General (and Quick Nav
    and NumPad Commander), Return running one; both only while it is on. A `type` action into Chrome's context menu,
    menu bar, address bar or find bar still types its letters as letters.
- **Braille display output** (`Preset.VoiceOverBraille`, `session.SetVoiceOverBraille`; off by default, and with it
  off every feed is unchanged). VoiceOver shows what its cursor is on on a refreshable braille display
  ([vo15607](https://support.apple.com/guide/voiceover/use-braille-displays-with-voiceover-vo15607/mac),
  [vo15620](https://support.apple.com/guide/voiceover/vo15620/mac),
  [vo15621](https://support.apple.com/guide/voiceover/vo15621/mac)). With it on, each item the VoiceOver cursor or
  focus lands on, VoiceOver speaking it, is shown too: an announcement with `Braille` set (in neither reader's
  feed), which `DescribeAnnouncement` gives as "VoiceOver braille: …" after VoiceOver's feed.
  - An item is the parts VoiceOver speaks of it (its text and role word), joined by spaces, its sounds left out,
    with the name replaced by the element's `aria-braillelabel` and the role word by its
    `aria-brailleroledescription` when present: Chromium gives VoiceOver both verbatim, for braille alone
    (`kAXBrailleLabelAttribute` / `AXBrailleLabel`, `kAXBrailleRoleDescriptionAttribute` / `AXBrailleRoleDescription`
    in `ax_platform_node_cocoa.mm`; read from the DOM into `preset.AXState.BrailleLabel` / `BrailleRoleDescription`,
    not in the JSON). When focus lands on an element, the ancestor context VoiceOver speaks with it has its own two
    attributes substituted too (a group's `aria-brailleroledescription` for "group").
  - Multiple items: "By default, VoiceOver shows multiple items on a braille display and not just where the
    VoiceOver cursor is focused", "text to the left and right of the VoiceOver cursor". The line is the items
    VO+ArrowLeft / VO+ArrowRight walk through on the same visual line of the page as the cursor's (an item's line
    boxes overlapping the one before's), joined by one blank cell. So with
    `<a href="#">Home</a> <button aria-braillelabel="OK" aria-brailleroledescription="btn">Okay</button> <a href="#">News</a>`
    on one line, VO+ArrowRight onto the button says "Okay", "button" and shows "Home link OK btn News link".
  - The cursor: "In multi-item mode VoiceOver raises dots 7 and 8 to indicate the position of the VoiceOver cursor".
    The announcement then has a second row, after a newline, of `⣀` (dots 7-8) under each of the cursor's item's
    cells (`DescribeAnnouncement` lines it up under them). In a focused text field the insertion point is dot 8
    (`⢀`) under the cell before it and dot 7 (`⡀`) under the cell after it, read when focus lands in the field: moving the caret or typing afterwards doesn't refresh it. On focus the cursor's item is worded as its neighbours are (name, then role word), not as the focus speech with its context. A line reads at most 20 items each side of the cursor's, which bounds the per-item page reads only: with the display on, every focus change also reads the whole VoiceOver tree, so on a page of 4,000 items a Tab press measured about 0.5 s (one button per paragraph) to 1.2 s (links in one paragraph) against 0.17-0.2 s with it off. A panned-past line cut at 20 items goes on with the rest of the same line.
  - The display shows the window of the line the cursor (or the insertion point) is in, as it "pans when necessary
    to follow" the cursor. "VoiceOver wraps long words that don't fit on the current braille line to the next
    line, which is displayed after you pan": a window never ends inside a word (a word longer than the display is
    split). Braille Keyboard Input's panning chords (Dot 2 / Dot 5 + Space) move it a window at a time, "even
    wrapping to the previous or next line", saying nothing and leaving the VoiceOver cursor where it is.
  - The announcement history (Braille Keyboard Input's Dots 1-3-4-5 + Space,
    [vo15621](https://support.apple.com/guide/voiceover/review-announcements-vo15621/mac)): VoiceOver "stores up to
    30 announcements in the history, with the most recent one listed first", and the display shows one at a time
    (its first window, no dots 7-8 row) until the chord again brings the current line back. See **Braille
    Keyboard Input** above for the keys.
  - VoiceOver Utility > Braille > Layout ([cpvoubralayout](https://support.apple.com/guide/voiceover/cpvoubralayout/mac))
    is `Preset.VoiceOverBrailleLayout` (`session.SetVoiceOverBrailleLayout`), each option on by default as Apple's:
    `SingleItem` turns "Show multiple items" off ("only the item in the VoiceOver cursor is shown", without the dots
    7-8 cursor; panning past it shows the item before or after), `CursorDotsOff` turns "Use dots 7 and 8 to indicate
    VoiceOver cursor" off, `WordWrapOff` turns "Use word wrap" off (a window is then always 40 cells). Its Auto
    Advance Duration (the seconds before the display advances to the next line on its own) isn't simulated: the
    display moves only when panned or when the cursor or focus moves.
  - Apple prints no cell contents or role abbreviations, so beyond the two attributes the rendering is low
    confidence, kept in one table (`preset/voiceover_braille.go`): VoiceOver Utility's Default Braille Verbosity
    High ([cpvouverbbraille](https://support.apple.com/guide/voiceover/cpvouverbbraille/mac)), one cell a character
    (uncontracted), a 40-cell display, one blank cell between items, the dots 7-8 row's characters, and no status
    cells (they are optional: [cpvoubrastatus](https://support.apple.com/guide/voiceover/cpvoubrastatus/mac)).
    Braille verbosity and status cells can't be set.
  - NVDA never speaks either attribute. Its own braille display, with its own wording, is `Preset.NVDABraille`
    (**NVDA braille display output** below); it shows `aria-brailleroledescription` but never `aria-braillelabel`.
- **NVDA braille display output** (`Preset.NVDABraille`, `session.SetNVDABraille`; off by default, and with it off
  every feed, result and golden is unchanged; VoiceOver's braille is the same either way). NVDA's braille differs from
  its speech, and with it on what NVDA's braille handler shows is given as an announcement with `NVDABraille` set (in
  neither reader's feed), which `DescribeAnnouncement` gives as "NVDA braille: …" after NVDA's feed. Its wording is
  NVDA's own (`preset/nvda_braille.go`, from `source/braille/labels.py` and `braille/regions/properties.py`):
  - Roles are `roleLabels`' abbreviations: "btn", "lnk", "edt", "chk", "rbtn", "cbo", "lst", "dlg", "mnuitem",
    "tvitem", "gra", "prgbar", "lmk navi" for a navigation landmark (`landmarkLabels`), and so on; a role it has
    none for shows its spoken label. A heading with a level is "h2", a visited link "vlnk" (its visited state
    dropped), a multi-select list "mslst" (with `reportMultiSelect`), a browse mode list its item count after it
    ("lst3"); a silent role (a named list item, menu item or tree item) shows none.
  - States are `positiveStateLabels` / `negativeStateLabels`: checked "⣏⣿⣹", not checked "⣏⣀⣹", half checked
    "⣏⣸⣹", pressed "⢎⣿⡱", not pressed "⢎⣀⡱", on / off "⣏⣿⣹" / "⣏⣀⣹", "sel" / "nsel", "ro", "-" / "+" (expanded /
    collapsed), "submnu", "req", "invalid", "...", "mln", "smp" (a same page link); one with no label shows its
    spoken label ("unavailable", "opens list").
  - The order is `getPropertiesBraille`'s: name, value, states, role, error message, description, details ("has
    cmnt"), keyboard shortcut, position ("2 of 5", "lv 3"), current, placeholder; a text field's text at its caret
    follows (its line, with its cursor or selection). So
    `<button aria-braillelabel="OK" aria-brailleroledescription="bttn">Okay</button>` focused shows "Okay bttn" for
    NVDA, where VoiceOver's display shows "OK bttn".
  - The author's `aria-brailleroledescription` replaces the role: Chromium gives NVDA the IA2 attribute
    `brailleroledescription` (`ax_platform_node_base.cc`), which `Ia2Web._get_roleTextBraille` reads on focus and
    `virtualBuffers/gecko_ia2.py` keeps as the buffer's `roleTextBraille` in browse mode. It wins over a landmark's
    label, which wins over `aria-roledescription`. `aria-braillelabel` is never used: NVDA's source has no reference
    to it, so the name stays the accessible name.
  - Focus, in focus mode: the focus ancestors that changed (`braille.focusContextPresentation`'s default
    "changedContext": the display scrolls back only to the first new ancestor), each its own text, then the focused
    object: Tab into `<nav aria-label="Main">` onto a link shows "Main lmk navi Home lnk", the next link "News lnk".
    The focused object changing (a check box checked) shows it again after the context (`handleUpdate`). Menus,
    which NVDA's speech cancels for, are shown.
  - Browse mode: the line at the caret, as moving by line, by character or word, quick navigation, a focus change
    and say all (each line it reaches) take it there, with ⣀ (`cursorShapeFocus`, the focus tether's) under the
    caret's cell (a field's text before its content maps to the content's first character): each field's text where it starts, before its content ("h1 Top", "Main lmk navi smp
    lnk Home bttn Okay", "⣏⣿⣹ chk Agree"), "clk" before a clickable element that is otherwise layout, "lst end" /
    "tbl end" where a container ends on the line, a table cell its "r2 c3" and column header text.
  - A focused text field, in focus mode (`handleCaretMove`, the field's `TextInfoRegion` updated in
    `_handlePendingUpdate`): typing, Backspace / Delete, the caret keys (arrows, Home / End, Page Up / Down, by
    word, line, paragraph or sentence) and selecting with Shift show the field's region again whenever its text or
    caret changed: its properties as on focus, then the line at the caret (on focus too, the cursor marked at once:
    `_doNewObject`'s `scrollToCursorOrSelection`; Tab onto an empty `<input aria-label="Name">` shows "Name edt" with ⣀
    under the blank cell after it). Under it, on a row of its own that
    `DescribeAnnouncement` lines up, ⣀ (dots 7-8) marks the cursor (`cursorShapeFocus` 192, `showCursor` on), under
    the caret's cell, the blank cell after the text when the caret is at its end; with a selection no cursor, each
    selected cell marked instead (`SELECTION_SHAPE`, `showSelection` on), the selection restricted to the line its
    moving end is on. Typing "cat" into `<input aria-label="Name">` ends with "Name edt cat" and ⣀ after the "t";
    ArrowLeft moves it under the "t"; Shift+Home marks "ca". A textarea's (or rich editor's) text region is
    `focusToHardLeft`: the window starts at its text, so Tab onto `<textarea aria-label="Notes">` shows "one", the
    properties "Notes mln edt " before it a scrollBack away. On its line other than its first the line is the whole
    buffer (`hidePreviousRegions`): ArrowDown onto "two" shows "two"; back on the first, the window is restored to
    the text region's start (`saveWindow` / `restoreWindow` keep it relative to its region). The field's text changing otherwise
    (the focus object updating) shows it the same way. Not in browse mode, nor with braille tethered to review.
    A rich text editor's (a contenteditable's) line has its control fields' braille in it, as browse mode's line has
    (`TextInfoRegion._addTextWithFields` over Chromium's compound text, `getControlFieldBraille`): "h2 Notes", "See smp
    lnk the docs now", a list's "lst2 • One" … "• Two lst end", "clk" before a clickable layout element, each
    following the Document Formatting settings, only the fields inside the editor (`ia2TextMozilla`'s `rootObj` is
    the editor: its own role, and what is around it, never), a container that started on an earlier line not again.
    The cursor stays under the caret's character, never on field text (`shouldMoveCursorToFirstContent`; on the
    space before a link, the blank cell before "lnk"), and on the line's last cell when it ends in field text (no
    blank cell after it); a selection marks its text, field text between included, not field text before or after
    it. Field text maps to its content's start, its end text to its content's last character (`_addFieldText`).
  - Review: the line the review cursor moves to (by line, word or character), with ⢀ (dot 8, `cursorShapeReview`)
    under its cell, and the object object navigation moves the navigator to.
  - Messages (`braille.handler.message`): these `ui.message`s, which NVDA always brailles too
    (`ui.py`), whatever the tether: quick navigation's "no next heading" (and the other quick navigation errors),
    "Pass next key through" (NVDA+F2), "Speech mode …" (NVDA+S), "Sleep mode on/off" (NVDA+Shift+Z), NVDA+F12's time and date, "No next occurrence" (NVDA+F3), the toggle keys' "caps lock on", the
    setting toggles' messages (NVDA+5 "report dynamic content changes off", those bound with
    `NVDASettings.Gestures`), "Focus mode" / "Browse mode" with `passThroughAudioIndication` off (with it on, the
    default, only the sound plays: nothing is shown), braille's, the magnifier's and the configuration's keys'
    messages ("Braille tethered to focus", "Configuration saved"), and NVDA's other messages: "Single letter
    navigation off/on", "Native app selection mode enabled/disabled", "Not in a container", "No next paragraph",
    "input help on…" / "input help off", input help's key descriptions (each key's name, the character when it is
    spoken and the description, joined with two tabs, before the speech: "h\t\tmoves to the next heading"; NVDA+1's name
    before "input help off"; braille display keys' and touch gestures' too, `_handleInputHelp`), "speak command keys on/off", "Symbol level …", "Speak typed characters/words
    …", "Nothing to copy", "Refreshed", "No selection", "No location information", "No shortcut key", "No caret",
    "No formatting information", "Not in a table cell", "Edge of table", "Configuration profile triggers
    enabled/disabled", the content recognition's, the math's, the mouse keys', the screen curtain's and the synth
    settings ring's messages, "Move focus", "Activate", the review copy's ("Start marked", "No text to copy", …).
    A copy says "Copied to clipboard: …" (from 1024 characters on, their number) but shows "Copied: …" with the
    whole text (`ui.reportTextCopiedToClipboard`'s `brailleText`); "Unable to copy" is a message too. Review's and
    object navigation's messages (`ui.reviewMessage`: "Top", "Bottom", "Left", "Right", "No next", "No previous",
    "No containing object", "No objects inside", "Movement by page not supported", "No next review mode", the review
    mode's name, "No start marker set" moving to the mark) are shown only while braille isn't tethered to focus
    (tethered to review, or automatically). "Move to focus" (`speech.speakMessage`) and "selection removed" stay
    speech alone. A live region's text is a message too
    (`nvdaControllerInternal_reportLiveRegion`), asleep too (it returns early only for sleep mode `SLEEP_FULL`, the
    secure desktop's, while NVDA+Shift+S sets it to `True`, and `braille.handler.message` doesn't check sleep);
    `reportDynamicContentChanges` (NVDA+5) turns it off along with the speech. An `ariaNotify` call's text is one
    (`event_UIA_notification`'s `ui.message`: `document.ariaNotify('Saved')` shows "Saved"), not when NVDA drops
    it with one of its own windows in front. An alert NVDA speaks (IAccessible's `event_alert`: one the page
    inserts or reveals, Chrome's form validation bubble, the download bubble's "This dialog is not currently
    focused…") shows `getPropertiesBraille(name, role)`: its name and "alert" (Role.ALERT has no braille label),
    its text, which NVDA speaks as the description, left out, so an unnamed `<div role=alert>Saved</div>` shows
    "alert" alone and one with `aria-label="Upload failed"` "Upload failed alert". A toast (`new
    Notification(...)`, `Notification.event_alert`) shows its title and "wnd" ("New message wnd"), only with
    Report notifications (`ReportHelpBalloons`) on, asleep too (the toast is the shell's, and
    `braille.handler.message` doesn't check sleep). None of these depends on the speech mode: on-demand and off show them too. Object
    and text speech (focus, a line) isn't a message. Not asleep (a live region's text and a toast aside), nor with the braille mode on speech output.
    `braille.showMessages` (the Braille panel's Show messages, `NVDASettings.BrailleShowMessages`): Disabled shows none, live region text
    included; Use timeout (the default) shows each for `braille.messageTimeout` seconds (Message timeout (sec),
    `BrailleMessageTimeout`, 4, 1 to 20); Show indefinitely keeps it up. Meanwhile what the display gets goes
    behind the message, not shown, unless NVDA got a key since the message came: then the next thing shown (the
    line ArrowDown moves to, the focus Tab moves to) dismisses it (`_doNewObject`, `_handlePendingUpdate`:
    `keyboardHandler.keyCounter` past `_keyCountForLastMessage`; a key NVDA passes through isn't counted). When
    the timeout ends, what went behind the message is shown, if anything did.
  - `braille.tetherTo` (NVDA+Control+T) decides what it follows: automatically (the default) focus, the caret and
    the review cursor; to focus not the review cursor; to review not focus or the caret. With the braille mode on
    speech output (NVDA+Alt+T) the display shows NVDA's speech, already its feed, so nothing is added.
  - The display is `defaultCellCount` cells wide, 40 (`Preset.NVDABrailleCells`, `session.SetNVDABrailleCells`, 20
    to 160 as NVDA's `configSpec` allows), and the announcement is only the window of the `BrailleBuffer` it shows
    (`braille/buffers.py`): a row ends at the last space within it (`_calculateWindowRowBufferOffsets`, the default
    `textWrap` "At word boundaries"; a word with no space before it is cut a cell early, the 40th cell ⣀
    `CONTINUATION_SHAPE`), so a 60 cell link line "lnk Read about refreshable braille cells and their dot pins."
    shows "lnk Read about refreshable braille cells" and its blank cell, the rest a scroll away.
    `NVDASettings.BrailleTextWrap` is `braille.textWrap` (NVDA 2026.3's `featureFlag` with `BrailleTextWrapFlag`,
    the Braille panel's "Text wrap"; `""` or `DEFAULT` behave as `AT_WORD_BOUNDARIES`): `NONE` ("Off") fills every
    cell and cuts a word with no mark; `MARK_WORD_CUTS` ("Show mark when words are cut") fills every cell but, where
    both cells around the cut are non-blank (`_isMidWordCut`), ends a cell early with ⣀ after it;
    `AT_WORD_BOUNDARIES` ("At word boundaries") is the above; `AT_WORD_OR_SYLLABLE_BOUNDARIES` ("At word or syllable
    boundaries") first does the same, and when that ends the window before the display's edge it splits the word cut
    there (up to the next blank cell, punctuation and all) at its last hyphenation point still before the edge, ⣀
    after it, the next window starting with the rest of the word: on 40 cells "lnk Read about refreshable braille
    cellular and dot pins." shows "lnk Read about refreshable braille cel⣀", then "lular and dot pins."
    (`textUtils.hyphenation.getHyphenPositions`: Pyphen 0.18.1's Liang algorithm with its default two characters at
    either end, package `hyphenation`, over the `hyph_*.dic` patterns NVDA ships). The language is the text's at the
    word's start (`_getLanguageAtBufferPos`): a browse mode or review line's text its `lang` (the document's, else the
    browser's), as speech has it, a field's text the field's, field text such as "lnk" NVDA's own language, and
    anything else the region's default, the output table's (English NVDA's automatic table, UEB, is "en"); it
    resolves to a dictionary as NVDA's `LocaleDataMap` and Pyphen's `language_fallback` do ("en" and "en_AU" to
    British English, "en_US" to American). Only Pyphen's two English dictionaries are embedded (`hyphenation/dict`),
    so text in another language wraps at the word as At word boundaries, where NVDA may hyphenate it with that
    language's patterns; NVDA does the same with no blank cell after the edge (a text region's own blank cell after
    its text counts, an object region has none) and for a language Pyphen has no dictionary for. `braille:scrollForward` starts
    the next window where the last ended (`_nextWindow`); `braille:scrollBack` (`_set_windowEndPos`) goes back a
    display's width exactly with Off and Show mark when words are cut, and with the other two after the first block
    of blank cells from a cell before there, so as not to split a word (and, reading by paragraph, back to the
    paragraph start marker when it would start just after it, a step Off and Show mark when words are cut skip). A
    message wraps the same way, and the routing keys follow the window's edges (`windowPosToBufferPos`: a key past
    the window's last cell, the mark's included, is on its last cell). VoiceOver's braille (`WordWrapOff`) is
    unchanged. A new object's
    window is on its last region, scrolled back to show as much context as fits unless the region is
    `focusToHardLeft` (`BrailleBuffer.focus`); an update keeps the window where it was (`saveWindow` /
    `restoreWindow`); either way it then scrolls to the cursor or the selection's start
    (`scrollToCursorOrSelection`), and the cursor row covers only the window's cells.
  - The display's keys, as the agent's `press` keys `braille:…` (named in its prompt only with `Preset.NVDABraille`
    on; with it off they say there is no braille display, and nothing else changes): `braille:scrollForward` /
    `braille:scrollBack` (`braille_scrollForward` / `braille_scrollBack`) pan the window, and past the buffer's end
    / start move the last region to its next line / the previous line's end (`nextLine` / `previousLine`); a
    message up scrolls instead, its timeout starting again. `braille:routing1` … `braille:routing40`
    (`braille_routeTo`, one per cell; a cell past the window's text is its last, `windowPosToBufferPos`; a key past
    the width is refused) stop automatic scrolling, dismiss a message, and route: in a focused text field the caret
    moves to that character (`setSelectionRange`, the review cursor following), in browse mode the caret
    (`CursorManagerRegion`, the page scrolled to it), in review the review cursor only (`ReviewTextInfoRegion`,
    `reviewRoutingMovesSystemCaret` "Never" by default: see below); routing onto the cursor's own cell activates it (`_routeToTextInfo`:
    Enter in browse mode). Nothing is said, unless the Braille panel's "Speak character when routing cursor in text"
    is on (`NVDASettings.BrailleSpeakOnRouting`, off by default): then the
    character is spelt (`_speakOnRouting`). On an object region it calls the object's default action (`doAction`:
    a link, button, check box or other control Chromium gives an action), else nothing happens.
    `braille:previousLine` / `braille:nextLine` move the last region's cursor by line: in a focused text field its
    caret, in browse mode its caret, in review the review cursor. Silently by default; with the Braille panel's
    "Speak when navigating by line or paragraph" on (`braille.speakOnNavigatingByUnit`,
    `NVDASettings.BrailleSpeakOnNavigatingByUnit`, off by default) NVDA cancels its speech and says the line moved to,
    as moving by line does (`_speakOnNavigatingByUnit`: `speakTextInfo` by line, reason caret; the field's line in a
    field); the scroll keys moving on to a line do the same. `previousLine` on the first line does nothing, saying
    nothing. `braille:toFocus` shows the focus again (`braille_toFocus`).
    `braille:reportFormatting1` … `braille:reportFormatting40` (`braille_reportFormatting`, a routing key with
    another key on most displays) say the formatting of the text under that cell as NVDA+F says the caret's
    (`_reportFormattingHelper(info, False)`: one message, shown as a braille message too): in a focused field the
    field's, in browse mode and review the text node's under the cell. On an object's region, or with a message up
    (`getTextInfoForWindowPos` gives no text), NVDA says "No formatting information".
    Two or more routing keys at once, `braille:routing3+routing9` (`braille_selectRange`, the `multiRouting`
    gesture NVDA 2026.3 binds on most drivers), select the text from the first cell's character up to the last's (the
    lowest and highest cell; the two `getTextInfoForBraillePos` positions are collapsed, so the last cell's character
    isn't selected): in browse mode NVDA's own selection (`VBuf_setSelectionOffsets`, the caret at its start, the
    display showing its line), put into the page's selection in native selection mode (NVDA+Shift+F10); in document
    review the same; in a focused text field the field's selection (`setSelectionRange`), which NVDA's auto select
    detection then says. The change is spoken as `speech.speakSelectionChange` speaks it (`reportSelectionChange`,
    NVDA 2027.1's #21086): "Hello selected", "llo unselected", a single character spelt. Neither cell on text: "No
    selectable text under routing keys"; only one: "Selection must start and end in text"; screen review's text, which NVDA can't select
    (`DisplayModelTextInfo.updateSelection` raises `NotImplementedError`): "Unable to
    select text in this control" (each a message, `ui.message`). A rich text editor's selection by routing keys isn't
    simulated. In input help
    (NVDA+1) each says its `globalCommands` description, first showing it as a message after the gesture's name and two
    tabs (`BrailleDisplayGesture.displayName`, its id and its cells: "routing2\t\tRoutes the cursor to or activates …",
    "multiRouting2+5", "reportFormatting2", "nextLine"; a braille keyboard gesture's "dot 1 2" or "space"), the scroll
    keys still scrolling (`bypassInputHelp`). Asleep
    they do nothing; braille gestures aren't counted as keys for messages (`keyboardHandler.keyCounter`).
  - The braille keyboard's modifier toggles (`SCRCAT_KBEMU`, "Emulated system keyboard keys"): `braille:toggleShift`,
    `braille:toggleControl`, `braille:toggleAlt`, `braille:toggleWindows` (the left Windows key),
    `braille:toggleNVDAKey`, `braille:toggleControlShift`, `braille:toggleAltShift`, `braille:toggleWindowsShift`,
    `braille:toggleNVDAKeyShift`, `braille:toggleControlAlt` and `braille:toggleControlAltShift` (`braille_toggle…`,
    `braille.input.handler.toggleModifiers`). Text pending is translated first (`_translate(True)`, which lets go of
    the modifiers held); then each modifier is held, NVDA saying it ("shift", "ctrl", "alt", "left windows", "nvda":
    `keyLabels.getKeyCombinationLabel`), or, held already, let go of ("ctrl released"). The next character typed on
    the braille keyboard is then pressed as a shortcut with them (`emulateKey`: `braille:toggleControl` then
    `braille:dots1` is Control+A), in a text field too, its echo not spoken; more than one character at once is
    dropped; then the modifiers are let go of, as on a focus change (`flushBuffer`). They run in input help too
    (`bypassInputHelp`).
  - The Input Gestures dialog lists `braille_reportFormatting` and `braille_selectRange` under Braille and the toggles
    under "Emulated system keyboard keys", and `NVDASettings.Gestures` can bind a keyboard key to any of them: a
    toggle then works from the keyboard (in input help too), while the two routing scripts do nothing (a keyboard key
    has no braille cells, `gesture.cellIndexes`).
  - Each display key cancels NVDA's speech as a keyboard key does (`inputCore.executeGesture`, the gesture's
    `speechEffectWhenExecuted`), in input help too; not asleep, nor a key the display doesn't have (an unknown
    name, a routing key past the width). With the Braille panel's "Interrupt speech while scrolling" Disabled
    (`braille.interruptSpeechWhileScrolling`, `NVDASettings.BrailleInterruptSpeechWhileScrolling`, a feature flag
    whose default is enabled) `braille:scrollForward` / `braille:scrollBack` leave NVDA's speech running
    (`BrailleDisplayGesture._get_speechEffectWhenExecuted` returns None), in input help too; the other keys still
    cancel it. A display key cancelling say all doesn't make the next keyboard key resume it (skim reading is the
    keyboard's). The agent's prompt names either setting when it differs from NVDA's default (with
    `Preset.NVDABraille` on).
  - Braille keyboard input (`brailleInput.handler`, the default uncontracted English table `en-ueb-g1`):
    `braille:dots1+2` (one key per chord, dots 1 to 8), `braille:space`, `braille:dot7` (`eraseLastCell`),
    `braille:dot8` (`enter`), `braille:dot7+8` (`translate`). Each cell is back-translated at once and typed into
    the focus (a field in focus mode: its text and caret, its region shown again); a cell that makes no text yet (a
    capital or number sign) stays untranslated, shown at the cursor between "⣏" and " ⣹" (`INPUT_START_IND`,
    `INPUT_END_IND`); a number goes on until a space. Input help says the dots ("dot 1 2").
  - The Braille panel's presentation settings (`NVDASettings`, NVDA's `configSpec` defaults; each saved and reverted
    with NVDA+Control+C / NVDA+Control+R, and a configuration profile can override it):
    - Show cursor (`braille.showCursor`, `BrailleShowCursor`, on): off, no cursor row is shown (`_displayWithCursor`
      leaves the cell as it is); a selection is still marked. Cursor shape for focus / for review
      (`cursorShapeFocus` 192, `cursorShapeReview` 128; `BrailleCursorShapeFocus` / `BrailleCursorShapeReview`, the
      panel's `CURSOR_SHAPES` "Dots 7 and 8" ⣀, "Dot 8" ⢀ and "All dots" ⣿, any dot pattern 0 to 255 allowed): the
      shape is the current tether's, so browse mode's caret and a field's cursor have the focus shape, the review
      cursor the review shape.
    - Show selection (`braille.showSelection`, `BrailleShowSelection`, a feature flag whose default is enabled):
      Disabled, a selection isn't marked (`SELECTION_SHAPE` left out), and with no cursor in a selection its cells show
      nothing under them.
    - Focus context presentation (`braille.focusContextPresentation`, `BrailleFocusContextPresentation`):
      "changedContext" ("Fill display for context changes", the default) shows the ancestors that changed; "fill"
      ("Always fill display") all of them each time, the window scrolled back as far as fits; "scroll" ("Only when
      scrolling back") all of them too, but the window stays on the focused object's region (`BrailleBuffer.focus`
      returns early), its containers a `braille:scrollBack` away.
    - Unicode normalization (`braille.unicodeNormalization`, `BrailleUnicodeNormalization`, a feature flag whose
      default is disabled): Enabled, what the display shows, messages included, is NFKC-normalised as
      `UnicodeNormalizationOffsetConverter` does ("ﬁx" shows "fix"), the cursor and selection under the cells their
      characters went to and each cell routing back to the character it came from.
    - Read by paragraph (`braille.readByParagraph`, `BrailleReadByParagraph`, off) and Paragraph start marker
      (`paragraphStartMarker`, `BrailleParagraphStartMarker`: none, a space or ¶, enabled with read by paragraph):
      on, the reading unit is the paragraph: browse mode's lines a long paragraph wrapped into (`maxLineLength`)
      shown as one, a text field's text up to a hard line break; the marker and a space before it (`¶ word …`,
      `getParagraphStartMarker`; a window never starts within it); `braille:previousLine` / `braille:nextLine` move
      by paragraph and speak it with "Speak when navigating by line or paragraph" on.
    - Move system caret when routing review cursor (`braille.reviewRoutingMovesSystemCaret`,
      `BrailleReviewRoutingMovesSystemCaret`: Default (Never), Never, Only when tethered automatically, Always;
      disabled with braille tethered to focus): in document review over browse mode's document (a focused text
      field's own caret isn't moved), routing the review cursor moves the caret there too with braille tethered automatically and anything
      but Never, or tethered to review and Always (`_routingShouldMoveSystemCaret`); otherwise the review cursor
      only.
    - Formatting display (`braille.fontFormattingDisplay`, `BrailleFontFormattingDisplay`, NVDA's
      `FontFormattingBrailleModeFlag` feature flag: Default (Liblouis), Liblouis, Tags; in the panel right after Show
      selection): what shows the font attributes reported in braille (the braille bit of the Document Formatting
      panel's font attributes, `fontAttributeReporting`'s `OutputMode.BRAILLE`, "Braille" or "Speech and braille")
      and spelling and grammar errors (`reportSpellingErrors2`'s braille bit, toggleReportSpellingErrorsInBraille).
      With Tags, `getFormatFieldBraille` adds formatting tags (`braille/formatting.py`) to the text where its
      formatting changes: between ⣋ and ⣙ (`FormatTagDelimiter`), the start marker of each attribute that starts and
      the end marker (dot 7 added) of each that ends, in NVDA's order: bold ⠃ / ⡃, italic ⠊ / ⡊, underline ⠥ / ⡥,
      strikethrough ⠎ / ⡎, spelling error ⠑ / ⡑, grammar error ⠛ / ⡛, each only with its braille bit set
      (`FormattingMarker.shouldBeUsed`): "Some ⣋⠃⣙ bold ⣋⡃⣙ text", "⣋⠃⠊⣙" for bold italic. A tag is field text: a
      blank cell before it (after text) and after it, its cells mapped to the start of the text it precedes (a
      routing key there goes to that text; the cursor never sits on it). It shows in browse mode's line and
      review's, a rich text editor's line, and a focused `<input>`'s or `<textarea>`'s line (its font attributes as
      NVDA+F reads them, and Chrome's spelling markers: "⣋⠑⣙ teh ⣋⡑⣙  cat", the field's own space kept after the
      tag's blank cell); a list marker's text has none, but a control's own text (a link's, a button's) is a format
      field like any other text and gets its tags after the control's field text ("lnk ⣋⡃⣙ link"). The tags are worked out against the format of the text rendered last, which
      NVDA keeps on the object (`_brailleFormatFieldAttributesCache`: the browse mode document, or the focused
      field, emptied when it gains focus) across lines and renderings: an end tag shows before the next text
      without the attribute, none at a line's end, so the line after a run of bold that ends a line starts with
      "⣋⡃⣙", and so does that line shown again. With Liblouis (the default) NVDA passes bold, italic and underline to
      liblouis as typeforms (`_getTypeformFromFormatField`) and spelling errors not at all; the simulated display
      shows print characters, not liblouis' cells, so nothing of the formatting shows. With Tags and a braille bit set,
      the text's formatting is taken with the buffer, as it is for speech's font settings.
    The agent's prompt names each when it differs from NVDA's default (with `Preset.NVDABraille` on).
  - Not simulated: formatting other than the tags (liblouis' typeforms with the default Liblouis formatting
    display), contracted braille input, the display's own key names in input help, and the Braille Viewer
    (toggleBrailleViewer).
- **The Verbosity rotor** (VO+V; Apple's [Hear punctuation](https://support.apple.com/guide/voiceover/mchlp2703/mac)
  and [Change typing echo](https://support.apple.com/guide/voiceover/mchlp2708/mac), and
  [General commands](https://support.apple.com/guide/voiceover/cpvokys01/mac)) changes VoiceOver Utility's Verbosity >
  Text settings and the default speech verbosity for the session. It opens on the list used last (Verbosity the first
  time), saying the list's name and its current setting ("Verbosity", "High"); ArrowRight / ArrowLeft go to the next /
  previous list (round), saying the same; ArrowUp / ArrowDown say each setting in turn; Space (or Return) selects the
  one said, saying it again, and the rotor stays open; Escape or Fn+Tab closes it. Every key goes to it while it is
  open (a `type` action's characters too), reaching neither the page nor NVDA. The first list, Verbosity (High,
  Medium, Low; its name is low confidence), is Verbosity > Speech > "Default Speech Verbosity"
  ([Speech](https://support.apple.com/guide/voiceover/cpvouverbgeneral/mac): "Choose the default verbosity level—High,
  Medium, or Low—for items on the screen", and "To use the Verbosity rotor to change the default verbosity level while
  working, press VO-V"); High is the default ("By default, VoiceOver provides a high level of detail",
  [vo27984](https://support.apple.com/guide/voiceover/vo27984/mac)). The one thing Apple documents Low leaving out is
  the activity's name as a website switches to it (VoiceOver "identifies the activity (if verbosity is set to Medium
  or High)"; see VoiceOver's Activities). Users report two more, for a control at Default (medium-low confidence: user
  reports on AppleVis, not Apple): at Low VoiceOver doesn't say a radio button's selection state ("by default,
  VoiceOver doesn't announce the status of radio buttons when verbosity is set to Low", [Radio Button Status on Mac
  with Low Verbosity](https://www.applevis.com/forum/macos-mac-apps/radio-button-status-mac-low-verbosity)): Tab onto
  a checked one says "Express", "radio button", "1 of 3", with no "selected" or "unselected", on focus, on the
  VoiceOver cursor and after checking one; nor "clickable" on text ([What does 'Clickable'
  mean](https://www.applevis.com/forum/macos-mac-apps/what-does-clickable-mean): setting the Text control to Low drops
  it; one commenter remembers the opposite): `<div tabindex=0 onclick>Open settings</div>` says "Open settings" alone.
  No source says what Medium leaves out, or what else Low does, so the level is kept (`voSpeechVerbosity`, the place to
  add the omissions from evidence; `voOptions` passes it to preset's `voControlLow` as `VoiceOverOptions.SpeechVerbosity`)
  and speech stays as at High otherwise; the
  result of selecting Medium or Low says so, as does the agent's prompt. The preset sets it as
  `VoiceOverSpeechVerbosity` (`session.SetVoiceOverSpeechVerbosity`). Its "Additional options" ("Display a list of
  controls for which you can individually set a verbosity level ... (Default, Low, Medium, or High)") are the preset's
  `VoiceOverControlVerbosity` (`session.SetVoiceOverControlVerbosity`), keyed by control: `preset.VoiceOverControls`,
  named by VoiceOver's role words (button, checkbox, combo box, heading, image, link, menu item, pop-up button, radio
  button, slider, switch, tab, table, text, text field; table is the table verbosity, which speaks no element: below
  High VO+ArrowRight / VO+ArrowLeft pass over a table's blank columns, at High they stop in them (medium-low
  confidence, Apple not saying whether it is its own entry), and validation refuses Custom for it; text is static text, or a generic or paragraph with text, that
  VoiceOver says without a role word (Chromium exposes generic and paragraph as AXGroup, so those count as text by inference, low confidence), from AppleVis, medium-low confidence; braille stays as at High; its Custom parts are name and status, and
  validation refuses content, type or an order without name). Apple's [Speech tab
  page](https://support.apple.com/guide/voiceover/cpvouverbgeneral/mac) says the tab sets "a verbosity level for
  items, such as apps, checkboxes, headings, images, and more", so headings and images are medium-high confidence;
  the other form controls are low confidence, since Apple names no more. A heading is any `heading` role (its type
  is "heading level N"); an image is an `image` / `img` (type "image"), a `graphics-symbol` ("graphics symbol"), a
  `doc-cover` ("cover"), a named `<canvas>` ("image"), an `<svg>` Chromium keeps as `SvgRoot` ("graphic"), or an image
  VoiceOver says as "Unlabeled graphic" (that type), though a link or button holding only such an image stays a link or
  button. Content isn't one of their parts, so a Custom order for them reorders name, status and type (low confidence:
  AppleVis lists the parts only in general). VO+Command+H or the rotor's Headings list onto `<h2>Pricing</h2>` with
  type, name says "heading level 2", "Pricing"; an image with name alone says its alt text alone. voSayLast's "Last
  heading" keeps its own "heading level 1", name order whatever the heading's Custom order. A control's level is kept
  like the default level (Default follows it; a control's own level wins: a radio button at Medium with the default at
  Low says "selected" again, text at Medium keeps "clickable"), and speech stays as at High but for a radio button's
  selection state and text's "clickable" at Low. Custom ("To customize or reorder the
  information VoiceOver provides (for example, to hear Status first), choose Custom") takes an `Order`
  of the parts in VoiceOver's own list, as AppleVis's [verbosity guide for macOS Sequoia
  15.3](https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover) gives it (reordered with Command-Up
  and Down Arrow; medium confidence, Apple prints no names): `preset.VoiceOverSpeechParts`, name, status (the
  state words: checked or unchecked, selected, expanded or collapsed, required, invalid data, dimmed, visited,
  and "clickable"; "required" and "invalid data" only for the roles Chrome gives them for, see VoiceOver's
  wording below), content (the value or an empty field's placeholder; "This option only applies for links, text
  areas, and text fields", so another control's value stays where VoiceOver's default speech puts it) and type (the
  role word). It says that control's parts in it, leaving out a part not listed: a checkbox with status, name says
  "checked", "Agree", with no "checkbox", as AppleVis's "Allow VoiceOver to be controlled with AppleScript, checked"
  with Type off. The position in a set, the description and key shortcuts aren't parts of VoiceOver's list: they are
  always said, after the ordered parts. "role" and "value", the names this simulation first used, are kept as aliases
  of type and content, so older presets still validate; "position" and "description" fail validation, saying they
  aren't parts and are always said. It applies to that control's focus speech and its rotor and Item Chooser entry
  (name and type in the order), not to other controls; with no entries the order is VoiceOver's own. An unknown
  control, level or part, a part listed twice (an alias counts as its part), Custom without an `Order`, an `Order`
  without Custom or a Custom `Order` with neither name nor type fails the preset's validation. The role word "out of
  …" names keep VoiceOver's own wording whatever the order. The Verbosity rotor's result for its Verbosity list names
  the per-control levels and orders, and the agent's prompt does too. NVDA doesn't read them: its speech is unchanged,
  and in the merged feed the items both say still pair as far as the two orders allow. The Text lists: Punctuation
  (All, Some, None, then the preset's custom punctuation groups by name), Typing Echo (Characters and Words, Words,
  Characters, Nothing) and Text Attributes (Do Nothing, Play Tone, Speak Attributes), which Apple documents, then
  Capitals (Change Pitch, Play Tone, Speak Cap, Do Nothing), Deleting Text (Change Pitch, Play Tone, Speak, Do Nothing)
  and Links (Speak, Change Pitch, Play Tone, Do Nothing), of medium confidence. Then Repeated Punctuation (Always,
  With a Count, A Specific Number of Times), Repeated Spaces (Speak Count, Play Tone, Do Nothing), Line Indentation
  (Speak Spaces and Tabs, Speak Level, Play Level Tone, Do Nothing), Moving the Cursor (Speak Text the Cursor Passes,
  Speak Text to the Right of the Cursor), Misspelled Words (Do Nothing, Play Tone, Speak Attributes, Change Pitch)
  and Numbers (Words, Digits): Apple describes these settings but names neither their menus nor their defaults, so the
  names are its descriptions (low confidence) and each default keeps what was simulated before. The
  settings' names are VoiceOver Utility's (low confidence beyond them, and on Typing Echo's order, taken so ArrowDown
  goes from the default to Words). What they change is in "VoiceOver in an editable field" (Other settings) and VO+L
  above. Text Attributes ("When text attributes change") acts before text whose bold, italic, underline or font size
  differs from the text VoiceOver read before, as the cursor moves (VO+arrows and its other moves), VO+A reads, VO+L
  reads a line and the caret's echo passes text in a field: Speak Attributes says what changed first ("bold",
  "not bold", "italic", "24 point"; low confidence, `voWords`), Play Tone "(sound: attribute tone)", Do Nothing
  nothing. Do Nothing is taken as the default (Apple doesn't state it). A font family change is none, as Chromium gives
  VoiceOver no font name; set from the rotor, the text at the cursor is the text read before. The preset sets the same
  settings (`VoiceOverPunctuation`, `VoiceOverTypingEcho`, `VoiceOverCapitals`, `VoiceOverDeleting`,
  `VoiceOverLinks`, `VoiceOverTextAttributes`, `VoiceOverRepeatedPunctuation`, `VoiceOverRepeatedSpaces`,
  `VoiceOverIndentation`, `VoiceOverMovingCursor`, `VoiceOverMisspelled`, `VoiceOverNumbers`;
  `session.SetVoiceOverPunctuation` and the others). NVDA's own settings don't change.
- **When both readers would take a key:** NVDA's browse mode wins. VoiceOver stays on in browse mode, but there (and in
  NVDA's other modes that look at the keys themselves: native selection, input help, one-key pass-through, review from
  browse mode) its Quick Nav waits, on or off, and every letter, arrow and arrow chord does what it does for NVDA.
  So do Braille Keyboard Input's chords (VO+Y): the keys are NVDA's there.
  VO keys, and the keys VoiceOver's open menus, rotor, Find field, label field, keyboard help, scrolling or VO lock
  take, stay VoiceOver's in every mode. In
  focus mode NVDA hands letters and arrows to the page, so a Quick Nav that is on takes them first (an arrow then
  doesn't move a text field's caret, and NVDA says nothing for it), except where the page's widget handles them
  itself: with VoiceOver's Web › Navigation "Always allow keyboard commands to navigate websites" off (taken as the
  default: Apple states none, low confidence), Quick Nav leaves the arrows to the page while focus (or the widget
  holding the active descendant) is in a list box, grid, tree grid, tree, menu, menu bar, tab list, radio group,
  slider, spin button or combo box, and every key, letters too, in a `role="application"` (Chromium's
  `AXWebApplication` subrole). Apple doesn't say how VoiceOver tells such a site, so the roles are an inference, low
  confidence, kept in one table (`voKeyWidgetRoles`). The key then reaches NVDA and the page exactly as with Quick
  Nav off: ArrowDown in a list box moves its selection and both readers say the new option, while ArrowRight on a
  paragraph still moves the VoiceOver cursor. Two arrows together and VO keys stay VoiceOver's.
  `Preset.VoiceOverAlwaysAllowKeyboardNav` (`session.SetVoiceOverAlwaysAllowKeyboardNav`) turns the setting on:
  Quick Nav then takes its keys everywhere, as Apple warns ("websites that use keyboard commands may not function as
  expected"). NVDA's own windows (its Elements List, Find dialog,
  message windows) have the keys before VoiceOver; the content recognition Result document isn't one, its own keys aside.

**NVDA's review cursor and navigator object** (NVDA's `review.py` and globalCommands' `script_review_*` /
`script_navigatorObject_*`) work in every mode NVDA takes keys in, as in NVDA. Their numpad keys are NVDA's with Num Lock
off (as each session starts), so they don't reach the page; with Num Lock on they type digits on the page instead (see the toggle keys).
While VoiceOver's NumPad Commander is on (VO+Clear; off by default) the keypad's keys are VoiceOver's, and NVDA no
longer hears them, as with the VO lock; NVDA+ keys stay NVDA's.
- **Review keys:** Numpad7 / Numpad8 / Numpad9 the previous / current / next line, Numpad4 / 5 / 6 the word, Numpad1 /
  2 / 3 the character, Shift+Numpad7 / Shift+Numpad9 the top / bottom line, Shift+Numpad1 / Shift+Numpad3 the start /
  end of the line, NumpadAdd say all (by sentence from the review position, as the caret's, moving only the review
  cursor). NVDA+PageUp / NVDA+PageDown say "Movement by page not supported" (a virtual
  buffer has no page unit). At the edges NVDA says "Top" / "Bottom" (lines, words) or "Left" / "Right" (characters)
  and reads what's there again; characters stay on the line, words cross lines. Words are NVDA's, as by
  Control+ArrowRight in browse mode (ICU's or cppjieba's as the Word Segmentation Standard says, punctuation a word of
  its own, a one-character word spelled: "Hello, world." is "Hello", "comma", "world", "dot") in document review; in
  a window's text in object review too (a field there takes ICU's, the setting playing no part: NVDA's edit controls
  are pinned to Uniscribe); object review of a page object takes ICU's (Chromium's IAccessibleText word,
  `IA2TextTextInfo`), the setting playing no part.
- **Review modes:** object review (the default) reads the navigator object's text: a field or link's own text
  ("cats"), by line (a field's line breaks and where a textarea wraps, so Numpad7 / Numpad9 move through its lines), a
  container's lines. Document review reads the whole virtual buffer. Screen review reads what NVDA's display model gets
  from Chrome's window, which draws its text without it: "blank". NVDA+Numpad7 / NVDA+Numpad1 switch to the next /
  previous mode, saying its name and the line there ("Document review", "No next review mode").
- **Following:** moving the browse mode cursor (any movement key) puts the review cursor there, in document review
  (NVDA's `handleCaretMove` switches object review to it; screen review doesn't follow). Moving focus makes the focused
  element the navigator object, with the review cursor on it (`followFocus` / `followCaret`, on by default); in focus
  mode document review becomes object review (`api.setNavigatorObject`). In object review a focused text field is
  reviewed from its caret (`review.getObjectPosition`), and each key the field has in focus mode (typing, arrows, Home,
  End) moves the review cursor with the caret, unless `followCaret` is off (NVDA+6) or the navigator object is another:
  after typing "hello world", Numpad5 says "world". It moves when a review key next needs it, so focus changes cost
  nothing extra.
- **Object navigation** (simple review mode, `NVDASettings.SimpleReviewMode`, on by default: layout objects such as
  unnamed sections, paragraphs and groupings, and empty text, are passed through, as their content isn't):
  - NVDA+Numpad8 / NVDA+Numpad2 / NVDA+Numpad4 / NVDA+Numpad6 move to the parent / first child / previous / next object.
    At the end NVDA says "No containing object", "No objects inside", "No previous" or "No next". Above the
    document is Chrome's window (see **Outside the page** below): NVDA+Numpad8 from the document goes on to its client
    pane (with simple review mode off; an unnamed pane is layout) and the window ("<title> - Google Chrome", "window"),
    the top here ("No containing object": the desktop above it isn't simulated). **Back from another window:** these
    objects are reachable but never spoken as focus comes back to Chrome (from NVDA's own windows, a JavaScript dialog,
    the Open dialog, the Color dialog and the Mac Colors panel, Chrome's download bubble and permission prompt, the address or find bar). The window is oleacc's `ROLE_SYSTEM_WINDOW` object, a `WindowRoot`:
    content for object navigation, but a `GenericWindow`, whose `isPresentableFocusAncestor` is False; Chromium gives
    its own objects under it `ROLE_SYSTEM_PANE` or `ROLE_SYSTEM_CLIENT`, both `Role.PANE`, layout. So NVDA says, in
    browse mode, "<title> document" and the line; in focus mode, browse mode's `_replayFocusEnteredEvents` speaks the
    new focus ancestors, the root document first: "<title> document", the page's containers, then the focus. With
    simple review mode off (`reviewCursor.simpleReviewMode`,
    the Review Cursor panel's "Simple review mode" check box) they walk the plain tree (`parent`, `firstChild`,
    `previous`, `next`), on the laptop keys too: each layout object is an object of its own, spoken as NVDA speaks any
    object (an unnamed `<p>`, Chrome's IA2_ROLE_PARAGRAPH, says "paragraph"; a `<div>` "section"), and previous / next
    stay among the object's siblings ("No next" after a paragraph's last child). NVDA gives its toggle
    (`toggleSimpleReviewMode`) no key; `NVDASettings.Gestures` can give it one, as NVDA's Input Gestures dialog does
    ("Simple review mode off" / "Simple review mode on").
  - NVDA+Numpad3 / NVDA+Numpad9 move to the next / previous object in a flattened view, passing through layout objects
    whatever simple review mode is, as NVDA's `nextInFlow` / `previousInFlow` do.
  - NVDA+Numpad5 says the current object, its role always, as NVDA+Tab says the focus (`OutputReason.QUERY`): "focused"
    only when it is Chromium's focus ("terms link linked" for a link that isn't). Pressed twice, it spells the object's
    text (its name, then its selection or the line at its caret, joined by a space; nothing when that's blank); three
    times, it copies that text ("Copied to clipboard: …", the clipboard NVDA+C reads).
  - NVDA+NumpadSubtract moves back to focus ("Move to focus").
  - NVDA+Shift+NumpadSubtract moves focus to it ("Move focus"). Pressed twice, it moves the caret to the review cursor
    and reads that line: the browse mode cursor in the document (the review cursor following it), or the caret of the
    focused field the review cursor reviews; "No caret" when there is no text there, and in screen review.
  - NVDA+NumpadEnter activates what is at the review cursor ("Activate").
  - Each object is spoken as NVDA speaks an object (name, role, value, states, …), and the review cursor moves to it.
- **Outside the page:** these are global commands, tied to no browse mode document, so they work in every window NVDA
  is in (`session/winreview.go`), over an object tree of its own, each object spoken as on the page (moving to one as
  `speakObject` with `OutputReason.FOCUS` does, NVDA+Numpad5 as a query):
  - **A JavaScript dialog or the Open dialog:** the dialog, then its static text (the message, not in a prompt, where
    Chrome hides it; the "File not found" box's) and its controls, as NVDA+B reads them. From OK in a `confirm()`:
    NVDA+Numpad8 says "<site> says", "dialog", "Delete?"; NVDA+Numpad2 "Delete?", which Numpad7 / 8 / 9 read;
    NVDA+Numpad6 the buttons. The dialog is a top-level window: "No containing object" above it.
  - **NVDA's own windows** (its message windows and Log Viewer, Elements List, settings dialog and its message boxes,
    Find dialog and "0 matches" box, menu, Exit dialog, "Factory Defaults Restored" box, screen curtain warning): the
    window, its property pages and groupings, its controls (a list's or tree's items, a message window's lines in its
    document). NVDA's menu is its innermost open menu and that menu's items.
  - **Chrome's own UI:** Chrome's window ("<title> - Google Chrome"), its tool bar with Back, Forward (each
    "unavailable" with no page to go to), Reload, the address bar (its text the address), the Downloads button once
    there are downloads, and the app menu button, "Chrome", its last object (see Chrome's toolbar and app menu), the
    find bar's field and the buttons Tab reaches there while it is open, and its client pane with the page's document, which NVDA+Numpad2 walks into as
    above; Chrome's context menu, app menu and permission prompt are popups of their own (the menu and its items, the
    prompt and its buttons). With the address bar, a toolbar button or the find bar focused the navigator starts on
    it; with the toolbar focused, NVDA+NumpadMinus focuses a button and NVDA+NumpadEnter presses it. Chrome's
    extensions and profile buttons and the find bar's match count are not simulated.
  - Object review reads the navigator object's text as `NVDAObjectTextInfo` has it (`basicText`: its name, value and
    description), a field's own text from its caret. Only a message window's document (its web view, in browse mode)
    has a document to review: there, on the document or its text, document review reads the message from the
    navigator object's line (`review.getDocumentPosition`), the message's caret moving takes the review cursor there,
    in document review (`review.handleCaretMove`), and NVDA+F10 selects in it as on the page. Elsewhere there is none
    (`review.getDocumentPosition` needs a tree interceptor): document review reads the object as object review does,
    and NVDA+Numpad7 / NVDA+Numpad1 skip it, between "Object review" and "Screen review" (blank, as on the page). The
    navigator follows focus as it moves between the window's controls (`followFocus`), and goes back to the page's
    focus when the window closes. NVDA+NumpadEnter clicks the object (`TextInfo.activate`'s click at its start;
    `NVDAObjectTextInfo`'s is the object's location): "Activate", then the click focuses a control and presses a
    button, check box, radio button or menu item as its own key does (OK closes the dialog, a menu item is chosen).
    NVDA+Shift+NumpadSubtract focuses a control focus reaches (not the address bar from the page: the simulation
    moves focus there by its keys only); pressed twice, it puts a dialog field's, the address bar's or the find bar's
    caret at the review cursor ("No caret" elsewhere). NVDA+Shift+F says "No formatting information"
    (`NVDAObjectTextInfo` has no format fields); NVDA+F10 selects the marked range in a field (the prompt() field, address bar, find bar), as its own TextInfo can, and says "Can't select text, press twice to copy" for other objects; it copies on
    its second press; NVDA+Alt+Home / End go to the focused field's selection.
- **Copying:**
  - NVDA+F9 marks the start ("Start marked"). NVDA+Shift+F9 goes back to it ("No start marker set" when there's none,
    or it was marked in another review mode or object).
  - NVDA+F10 selects from it up to and including the review cursor ("Wel selected", in document review; elsewhere
    "Can't select text, press twice to copy"). Pressed again right after (the same key with no other key between, the
    simulation's double press), it copies it ("Copied to clipboard: Wel") and clears the mark.
- **Formatting:** NVDA+Shift+F reports the formatting at the review cursor, as NVDA+F does at the caret.
- **To the selection:** NVDA+Alt+Home / NVDA+Alt+End (`review_startOfSelection` / `review_endOfSelection`) move the
  review cursor to the first / last character of the selection and say it ("No selection" with none). In browse mode
  that is browse mode's selection, the review cursor then in document review; in focus mode the focused field's, the
  review cursor then reviewing the field, as NVDA makes it the navigator object.
- **Content recognition (NVDA+R, `recognizeWithUwpOcr`; `contentRecog/recogUi.py`):** in browse, focus and review
  mode (asleep the key reaches the page; input help still only describes it). It recognises the navigator object:
  "Content is not visible" when it has no box or an empty one (a width or height of 0; an object scrolled out of view
  still has a box, as in NVDA, and gives an empty result: one browse mode's cursor moved to is scrolled into view, see
  **The page scrolls to the cursor**); "Already in a content recognition result" in a result;
  otherwise "Recognizing", then NVDA's focus goes to a fake document of its own, spoken as a document gaining focus:
  "Result", "document", its first line (or "blank"). It is a fake focus object, as in NVDA: the operating system
  focus stays in the page, so only its own keys (below) go to it. Any other key goes the normal way: a global command
  (the review cursor and object navigation keys included) runs, and the rest reaches the page (Tab moves the page
  focus, which dismisses the Result; a letter is typed into a focused field in focus mode). VoiceOver's Quick Nav is
  not involved. As NVDA's `cursorManager`: the arrows, Control+Left / Right (words; a word runs to the next word's
  start), Control+Up / Down (paragraphs: each line is one), Alt+Up / Down (sentences), Home / End (End reads the
  line's "line feed"), Control+Home / End and Page Up / Down read and move; past the last line is an empty one
  ("blank"). Shift with them selects ("… selected" / "… unselected"), Control+A selects all, Control+C copies.
  NVDA+Up arrow reads the line, NVDA+Shift+Up arrow the selection, NVDA+Tab the document, NVDA+Down arrow reads to
  the end. Enter or Space ("Activates the text at the cursor if possible") click the page at the word at the cursor,
  at its top left (NVDA's `TextInfo.activate` clicks `pointAtStart`, the word rectangle's top left, not its centre),
  1 px inside it, the pointer put back after; what the page does is heard as any change, and focus moving with the
  click dismisses the result. NVDA+Control+F, NVDA+F3 and NVDA+Shift+F3 say "Not supported in this document". NVDA+F5
  ("Refresh the recognition result") recognises the same rectangle again, the cursor kept, silently. Escape ("Dismiss
  the recognition result") gives focus back to the page, spoken as focus coming back from NVDA's Elements List
  ("<title> document" and the cursor's line in browse mode); focus moving anywhere else, or another page loading,
  dismisses it too. A failure says "Recognition failed" (or, on NVDA+F5, "Refresh of recognition result failed").
  NVDA+R sets `OCRLanguage` to `en-US` when none is set (`getConfigLanguage`). **Windows OCR's settings**
  (`[uwpOcr]`, the Windows OCR panel; both off by default, so nothing above changes):
  - `OCRAutoSayAllOnResult` (`autoSayAllOnResult`): as the Result first gets focus, after "Result", "document" and its
    first line, say all reads it from the caret to its end, the first line again included, the caret following
    (`event_gainFocus`'s `sayAll.SayAllHandler.readText(CURSOR.CARET)`).
  - `OCRAutoRefresh` (`autoRefresh`, every `autoRefreshInterval`, 1500 ms): the same rectangle is recognised again
    while the Result has NVDA's focus (`RefreshableRecogResultNVDAObject._scheduleRecognize`), the cursor kept, and
    LiveText (`NVDAObjects/behaviors.py`, started by `event_gainFocus`) speaks each new line (`speech.speakText`), with
    `ReportDynamicContentChanges` on; a single new line of one character is dropped (taken for a typed one). NVDA+F5
    then says "The result of content recognition is already automatically updated" and recognises nothing; a failed
    refresh says "Refresh of recognition result failed", stops LiveText and schedules no other. The simulation has no
    timer: the recognition runs once after each later action (a `wait` included, once whatever its length) while the
    Result has focus, not every 1.5 s. A Result whose focus went to one of NVDA's windows (a message window opened from
    it, the settings dialog, …) stops LiveText, and the recognition due then is dropped with the ones after it, as
    NVDA's `_recognize` drops it; a message window closing gives it focus back and LiveText watches again, but the automatic refresh has stopped:
    nothing is recognised or spoken until it is toggled off and on (or NVDA+R is used again).
    toggleAutomaticRefreshOfRecogResult in the Result schedules a recognition, on or off: turned on, it is recognised
    again from then on, but LiveText only watches from its next focus, so nothing new is spoken until then; turned
    off, the one scheduled still runs, and LiveText, still watching, speaks what NVDA+F5 then brings.
  - The new text is found as NVDA's LiveText finds it with its default diff (`diffHandler.DiffMatchPatch`): the old
    and new results are diffed character by character (Google diff-match-patch's `diff_main` with no time limit and
    line mode, then `diff_cleanupSemantic`, as `fast_diff_match_patch.diff` runs them; a Go port in
    `session/chardiff.go`), and only the inserted text is spoken, line by line, lines empty or only spaces left out.
    A line changed in part speaks the inserted part ("busy" for "Status: idle" becoming "Status: busy"), a new line
    the whole line, and a single inserted line of one character nothing ("Items: 4" becoming "Items: 5"). NVDA's
    `terminals.diffAlgo` setting (the Advanced panel's "Diff algorithm:" combo box, which keeps and saves it) isn't
    simulated: the character diff is used whatever it is (its default, auto, is the character diff; Difflib would
    diff by line). As the
    text comes from Chromium's text boxes (below), automatic
    refresh follows the page's text changing inside the rectangle (a chat's new message, a status), not text drawn
    in a canvas or an image. The rectangle stays the one NVDA+R captured: a box that grows has its new lines past it
    left out, as on screen.

  **Source of the text (an approximation, medium-low confidence).** There is no Windows OCR, and no OCR engine runs:
  the lines are built from
  the text Chromium rendered inside the navigator object's rectangle, cut to the viewport (a
  `DOMSnapshot.captureSnapshot`'s layout text boxes, frames' included), grouped into lines by vertical overlap, left
  to right, words cut at spaces (their rectangles estimated in proportion to their characters) and joined where two
  boxes touch mid-word. The rectangle is captured as NVDA captures it (`Page.captureScreenshot` with a clip; its
  failure is "Recognition failed"), but no OCR reads the image. **Text drawn in images, canvas or SVG shapes isn't
  recognised** (an `<img>` of text gives "blank", where Windows OCR would read it), and text Windows OCR couldn't see
  still is (covered by another element, transparent, scrolled out of its own scroll box); OCR's misreadings, merged
  columns and odd word breaks aren't simulated. The words are those of the page's text, where real OCR would have
  mistakes. VoiceOver is unchanged: NVDA+R is NVDA's key only.

**NVDA's keyboard layout.** `Preset.NVDAKeyboardLayout` (`session.SetNVDAKeyboardLayout`, which `Run` calls) is
`desktop` (the default) or `laptop`, as NVDA's keyboard layout setting. In the laptop layout, each laptop key from
NVDA's source is read as its command's desktop key, and a desktop-only key does nothing. The review cursor is on
NVDA+arrows, NVDA+Shift+. / NVDA+Control+. / NVDA+. and NVDA+Home / End. Objects are on NVDA+Shift+arrows,
NVDA+Shift+O and NVDA+Backspace; review modes on NVDA+PageUp / PageDown. Say all is NVDA+A, the current line NVDA+L,
the selection NVDA+Shift+S, and sleep mode NVDA+Shift+Z. The numpad keys work in both layouts (with Num Lock on, they type in both). The agent's prompt
lists the laptop keys when its preset uses that layout. A key `NVDASettings.Gestures` binds to `toggleKeyboardLayout`
switches the layout while NVDA runs, without saving it (see the bindable global scripts in the browse mode section).
`Default()`, `Full()` and `Motor()` hear no screen reader, so they don't get the action.

**NVDA in an editable field** (focus mode; NVDA's `editableText` scripts and `speech.speakTypedCharacters`, with its
defaults). An editable field's value changes are silent to NVDA; the keys speak instead. The field's text and caret are
read before and after each key, so what's spoken is what the browser did. VoiceOver echoes the keys its own way (see
VoiceOver in an editable field below).
- **Typing:** each typed character is spoken as it is typed (`speakTypedCharacters` is "only in edit controls" by
  default, `speakTypedWords` off): "c", "space", "comma", by NVDA's symbol names (its `symbols.dic`, then its `cldr.dic`: "🎉" is "party popper"). In a password
  field every character is "star" (`PROTECTED_CHAR`), while moving through its text reads Chromium's mask, a "bullet"
  for each UTF-16 code unit (an emoji is two), whatever `-webkit-text-security` the page sets (Chrome forces disc on
  a password input). `type` types character by character there; `press` of a
  character key echoes it too.
- **Typing echo settings,** in every mode, as NVDA's `speech.speakTypedCharacters` applies them, starting from
  `NVDASettings.SpeakTypedCharacters`, `SpeakTypedWords` and `SpeakCommandKeys` (NVDA's defaults: `editControls`, `off`,
  off), which the keys change:
  - **NVDA+2** cycles typed characters through "Off", "Only in edit controls" and "Always" ("Speak typed characters
    Always"). With "Always", a character typed with focus on anything in focus mode (a button, say) is spoken too.
  - **Outside focus mode** the echo goes on for every character that reaches the page while NVDA is awake and not
    in input help, as NVDA's `event_typedCharacter` fires on the focus whatever the mode (browse mode has no handler
    of its own; sleep mode drops it). This covers single letter navigation off, `TrapNonCommandGestures` off, the key
    one-key pass-through (NVDA+F2) passes from browse mode, and a field still focused after NVDA+Space. The focus
    decides: a still-focused text field echoes by default, while the page's document doesn't (Chromium makes it
    read-only, `ShouldHaveReadonlyStateByDefault`), so with "Always" only. Caps Lock's lowercase beep plays there
    too, whatever the echo setting. Keys NVDA keeps (quick navigation, trapped keys) aren't echoed. The field's own
    speech (caret, selection, deleted text) stays focus mode's. VoiceOver, on in any NVDA mode, echoes only keys that
    reach the field, as before.
  - **NVDA+3** cycles typed words the same way ("Speak typed words Only in edit controls"). A word is letters, marks
    and digits, and Backspace takes one off. It's spoken as soon as anything else is typed: a space, punctuation,
    Enter or Tab ("h", "i", "hi", "space"). Moving the caret or focus forgets the word, and in a password field words
    aren't spoken.
  - **NVDA+4** turns "speak command keys" on and off ("speak command keys on"). When on, NVDA says the name of every
    key that isn't a typed character ("tab", "home", "NVDA+t"), as input help names it, before the key does
    anything. Modifiers on their own and Caps Lock, Num Lock and Scroll Lock aren't named (NVDA says their new state
    instead, see below).
- **NVDA and an input method** (`session/ime.go`): `type` with `composition` composes `text` through an input method
  (an IME, as for Chinese, Japanese or Korean) instead of typing it key by key. Each step is the input method's whole
  composition string at that point (`{"text": "にほ"}`), or its reading string (`"reading": true`). A step can show a
  candidate list (`"candidates"`, with `"selected"`, 1-based). `text` is the result it commits. Validation refuses a
  step with no text, a candidate list without a selected candidate within it, a selected candidate without a list, and
  an empty candidate or one with a line break.
  - **The page** gets each composition step as Chrome's composition (CDP `Input.imeSetComposition`, the caret at its
    end): `compositionstart`, then `compositionupdate` and an `input` event with `isComposing` for each step. The
    commit is CDP `Input.insertText`, which updates the composition once more and ends it (`compositionend` with the
    result). No key events fire. A reading string stays in the input method's own window (IMM's `GCS_COMPREADSTR`),
    so the page doesn't get it. Composing needs Chromium and focus in a text field, a textarea or an editable element,
    with the keys reaching the page: it fails in Firefox, in NVDA's browse mode, one-key pass-through, input help or
    one of its windows, in VoiceOver's menus and fields, in Chrome's address bar, find bar and menus, and while a
    JavaScript dialog is open.
  - **NVDA's speech** comes from NVDAHelper's in-process IME hooks, as NVDA handles them (`NVDAObjects/inputComposition.py`,
    `NVDAHelper/__init__.py`). Chromium's own composition event (`AXPlatformNodeWin::OnActiveComposition`) isn't the source:
    - Composing: a step speaks only the characters it inserted, at symbol level all (`InputComposition.reportNewText`,
      `calculateInsertedChars` on the old and new strings stripped of U+3000): "に", "ほ", "ん", then "日本" as "にほん"
      becomes "日本". It speaks only when Speak typed characters or Speak typed words isn't off. With Report changes to
      the reading string, or to the composition string, off, that kind of string says nothing. Entering the
      composition says nothing (`InputComposition.reportFocus`).
    - Candidates (`handleInputCandidateListUpdate`, `CandidateItem`): with Automatically report all available
      candidates, a list that shows or changes is read through ("1 日本, 2 二本, 3 にほん, "). Nothing is read for a
      list of one. Then the selected candidate is spoken with Announce selected candidate: "1 日本", plus its other
      descriptions for a single character. Candidates are numbered from 1. With Always include short character
      description, each character of a candidate is "日 as in …", from its first description in NVDA's speech
      language (`getFormattedCandidateName`), and a description in parentheses is said bare. A character with no
      description is said alone, so in English "日本" is "1 日, 本". The same candidate again says nothing. While a
      candidate is selected, a composition update speaks only with Announce selected candidate off. A step without a
      list closes it silently.
    - Commit (`handleInputCompositionEnd`): the result is spoken at symbol level all, with leading U+3000 and spaces
      stripped (an empty result falls back to the composition string). This happens whatever the typing echo
      settings, and the result isn't echoed again as typed characters or a typed word.
    - Each step and the commit is a key that cuts NVDA's speech off as a typed character does (which key commits
      isn't known; low confidence). NVDA says nothing asleep, and its speech mode applies as to all its speech. The
      Boshiami input method's candidates counting from 0 (`LIUNT.IME`) isn't simulated.
  - **VoiceOver** doesn't change: it hears the committed text arrive in the field as it does for text inserted
    there, at its typing echo ("日本"), and none of the composition or the candidates.
- **Toggle keys** (keyboardHandler's `TOGGLE_KEYS` and `_reportToggleKey`): each session's keyboard starts with Caps
  Lock, Num Lock and Scroll Lock off. Pressing one toggles it and NVDA says its new state, "caps lock on", "num lock
  off", "scroll lock on" (in NVDA's language), cutting its speech off as any key does. VoiceOver, in any NVDA mode, says Caps Lock's alone, "caps lock on" /
  "caps lock off" (its "Announce when the Caps Lock key is pressed", see the VoiceOver cursor's announcements;
  `VoiceOverCapsLockOff` silences it), and nothing for Num Lock or Scroll Lock. Asleep or in one-key pass-through the
  key toggles without a word. In input help Caps Lock and Scroll Lock are named ("caps
  lock") without toggling; Num Lock bypasses input help, as in NVDA: it toggles and NVDA reports it. With
  `CapsLockNVDAKey` Caps Lock alone is NVDA's key and does nothing, but the second of two presses in one batch, which
  toggles it, NVDA saying its new state (asleep, without a word; VoiceOver says nothing of it); see the NVDA key alone.
  - **Caps Lock** on, a letter key types its capital and Shift with a letter its lowercase letter, in `press` and
    `type` alike, whatever reads the page (VoiceOver hears the capital too: it's the text typed). Quick navigation
    still gets the key as pressed. With `BeepForLowercaseWithCapsLock` (on) a lowercase letter typed then plays
    "(sound: lowercase with caps lock beep)" after its echo (`event_typedCharacter`'s `tones.beep(3000, 40)`): a tone,
    not speech, so like NVDA's other sounds it plays in every speech mode, and whatever the echo setting, in browse
    mode too for a letter that reaches the page (single letter navigation off, say).
  - **Num Lock** on, the numpad's digit and decimal keys are NVDA's `numLockNumpad0`…`9` and `numpadDecimal`, and Num
    Lock is a modifier of its / * - + keys. No command is bound to them, in either layout, so they reach the page and
    type their character ("8", echoed as typed), in focus mode and in browse mode alike (they aren't character keys to
    NVDA, so neither quick navigation nor `TrapNonCommandGestures` takes them). Input help names them as NVDA does
    ("num Lock numpad 8", then "8"; "num lock plus numpad plus"). Off, the numpad is NVDA's review and object navigation
    keys.
- **Moving the caret:** the arrows and Home / End speak the character at the caret ("blank" past the end or on a line
  break). Control+ArrowLeft / ArrowRight speak the word Chromium gives NVDA at the caret (`IA2_TEXT_BOUNDARY_WORD`:
  from Blink's last word start to its next, a line break alone): a run of punctuation is a word of its own and the
  spaces after a word belong to it. In "Hello, world." the words are "Hello", ", ", "world" and "."; "e-mail" is "e", "-"
  and "mail". A word of one character alone is spelled ("comma", "dash"). These are Blink's own word starts
  (`AXObject::GetWordBoundariesForText`, tested in `ax_inline_text_box_test.cc`). Control+Backspace reads the word
  before the caret the same way ("mail" in "e-mail"). Blink's words are ICU's with its dictionaries, as in browse mode:
  "ภาษาไทย" is "ภาษา" and "ไทย", whatever NVDA's Word Segmentation Standard. Chrome's ICU breaks "example.com" at the dot;
  ICU's own word rules (the simulation's) don't. ArrowUp / ArrowDown,
  Page Up / Page Down and Control+Home / End speak the line ("blank" when it's empty). A textarea's lines are the
  lines drawn, as Chromium gives them (its IA2 line boundary): a long line it wraps is read a drawn line at a time,
  by line, NVDA+ArrowUp, indentation and say all by line, the wraps found by laying its text out again with its
  font and width (up to 10000 characters). Control+ArrowUp / ArrowDown
  speak the paragraph the page moved to (the text between line breaks, however it wraps, with no indentation, which
  NVDA reports only by line);
  with `ParagraphStyle` `singleLineBreak` or `multiLineBreak` NVDA moves the caret itself instead, the key not
  reaching the page, to the next or previous line after a line break or run of lines after a blank line, speaking it
  ("No next paragraph" / "No previous paragraph" when there is none). In a rich text editor too, over its lines as
  NVDA reads them: a paragraph it wraps is one line there.
  Alt+ArrowDown / ArrowUp move by sentence as NVDA does when Chrome leaves the caret where it was (as on Windows):
  NVDA moves it to the next sentence's start, or the start of the one before the caret, never across a line break
  without stopping, and reads that sentence; past either end the caret stays and the sentence is read again. The
  move is taken from the caret before the key (Playwright on macOS makes Option+ArrowUp a move to the paragraph's
  start). In a rich text editor the same, the sentence read with the fields it enters and leaves, as a move by line
  reads them ("Two same page link docs here.").
- **Rich text editors** (a contenteditable; NVDA's `Ia2Web` editor and its compound TextInfo) are read through their
  fields, as browse mode reads them, with the editor's own containers and format cache: a line says the lists, links
  and headings it enters and leaves ("list bullet One", "out of list End"), and its lines are the
  virtual buffer's, so a paragraph's margin isn't a blank line; a character or word move says the fields it enters
  and leaves ("same page link t", "out of link space", "list item level 1 b" into the next item). The fields are
  the editor objects' own (`CompoundTextInfo._getControlFieldForObject`), not the browse mode buffer's
  (`gecko_ia2`'s `_normalizeControlField`): a list has no item count ("list", not "list with 2 items"; braille
  "lst", not "lst2"), and nothing inside the editor says or shows clickable, aria-current or a placeholder, which
  only the buffer adds. A button that isn't editable in an editable parent (an address chip, NVDA #16631) reads its
  name as its content. Browse mode on the same page still reads the buffer's fields. Tab into a plain
  `<div contenteditable>` with no role says "section multi line editable" and its first line (Chromium's
  IA2_ROLE_SECTION, editable and multi line; NVDA keeps EDITABLE on a focusable object that isn't an edit field).
  Selecting (Shift with the arrows), Backspace and Delete read
  the same text, the buffer's lines each ending in a line break, not the editor's `innerText` and the page source's
  white space: Shift+ArrowDown from the start of a paragraph is "One two selected". Everything inside the editor is
  content, not fields of its own, and not clickable: only the contenteditable element gets Chromium's click action.
  The editor is a document with table navigation (NVDA's `Ia2Web.Editor` is a `DocumentWithTableNavigation`): in a
  table inside it, Control+Alt with the arrows, Page Up / Page Down and Home / End move its caret by cell, and
  NVDA+Control+Alt with the arrows read a row or column, as in browse mode (see Table navigation), the key not
  reaching the page ("row 2 Ann"; "Not in a table cell" outside one).
- **Enter** (editableText's `caret_newLine`): once the caret moved, the new line from its start to the caret, blank
  left unsaid: so a plain Enter says nothing, and a line the page starts, an editor's continued numbering ("2."),
  is read. In a field where Enter doesn't move the caret (a single-line one), nothing.
- **Deleting:** Backspace speaks the character it deleted, Control+Backspace the word, before what the page did
  meanwhile (a combo box collapsing, a live region), as NVDA's script speaks it before its queued events run. Delete
  speaks the character now at the caret, Control+Delete the word.
- **Suggestions:** a field whose suggestions open or close as you type (a combo box's `aria-expanded`) gets "expanded" /
  "collapsed" after the character, NVDA speaking the focused element's state change. NVDA's suggestion sounds play
  only for UI Automation's controllerFor event, which a browser's IA2 content never fires, so there are none.
- **Selecting:** NVDA speaks every change to the field's selection, whatever made it: Chrome's fields are NVDA's
  `EditableTextWithAutoSelectDetection`, and Chromium sends a selection change as a caret event
  (`IA2_EVENT_TEXT_CARET_MOVED`), on which NVDA compares the selection with the one it saw last
  (`detectPossibleSelectionChange`) and speaks the difference (`speech.speakSelectionChange`). It starts from the
  selection the field has as it gains focus. After a key, the change comes after the key's own speech (its script's
  `_hasCaretMoved` leaves the page's events queued).
  - Shift with those keys, and Control+A, say the text newly selected or no longer selected ("b selected", "a
    unselected"); a plain arrow, Home or End collapsing a selection says the character or line first, then what is
    no longer selected ("blank", "ab unselected").
  - When the text changed since the last selection (NVDA's `generalize`), it speaks more generally: the whole new
    selection when anything was newly selected ("… selected"), "… selected instead" when a selection is replaced,
    "selection removed" when none is left. So a letter, Backspace or Delete over a selection (a prefilled field
    reached with Tab has its text selected) says the key's echo, then "selection removed"; Backspace's echo is the
    character before the caret, the selection's active end ("s" for "Paris"). An inline autocomplete that selects
    its completion as you type "C" says "C", then "anada selected"; typing on "a", "a", then "nada selected instead".
  - The page's own script selecting text in the focused field (`input.select()`, `setSelectionRange`, or a
    `contenteditable`'s selection) is spoken the same way, from its `select` / `selectionchange` events, unless focus
    moved on meanwhile.
  - A single character is spelled ("space selected"); a rich text editor's text is read from its lines in NVDA's
    buffer. VoiceOver's selection echo, below, is its own.

Moving by character, the review cursor's characters and the browse mode cursor spell characters by NVDA's symbol
names too ("comma", "dot", "star").

**VoiceOver in an editable field** (VoiceOver Utility > Verbosity > Text, described with its defaults;
see Other settings below). Chromium on macOS tells VoiceOver only what a key did: a value change carries the text
inserted and the text deleted (`AXTextChangeValues`), a caret move the old and new selection. So VoiceOver doesn't
re-read the field's value when it changes (an editable field, one NVDA counts as editable and not read-only);
it echoes the keys, worked out from the field's text and caret read before and after each key, as NVDA's are. The
echoes are VoiceOver's alone, so NVDA's feed is unchanged, and like the rest of VoiceOver's speech they are heard
only in NVDA's focus mode.
- **Typing** ("While typing speak: Characters and Words"): each typed character is spoken as typed, a capital as the
  letter after "(higher pitch)" (see Capitals below), and a space or punctuation speaks the word it finishes. For "hi
  there": "h", "i", "hi", "t", "h", "e", "r", "e", and "there" once a space or punctuation follows. A space (or line
  break) after a word says the word alone, not "space"; punctuation says the word then its name ("there", "period";
  "full stop" in British English); either with no word before it is named alone ("space", "comma"). A password field
  speaks no character: each one typed plays `(sound: secure character)` instead ("instead a noise indicates this is
  secure information", TetraLogical); typing echo "nothing" leaves it silent too (low confidence), and deleting and
  moving the caret there say nothing.
- **Deleting** ("When deleting text: Change Pitch"): the text deleted, a character by its name ("e", "space"),
  after "(lower pitch)", the marker of the pitch VoiceOver says it at ("Hear the text you're deleting in a different
  voice pitch than other text"; the direction is medium-low confidence). Backspace speaks the character before the caret, Delete
  the one after it, a word deletion the word.
- **Moving the caret** ("When moving the cursor: Speak text the cursor passes"): the arrows speak the character the
  caret passed, a word move the word passed ("there"), Home / End the text passed, and ArrowUp / ArrowDown and Page
  Up / Page Down the line arrived on ("blank" when it's empty). A caret that didn't move says nothing. The Mac's
  editing keys, which edit as on a Mac on any host (see Chrome's Mac keys above), echo the same way: Option+ArrowLeft
  / ArrowRight the word passed, Command+ArrowLeft / ArrowRight the text passed, Command+ArrowUp / ArrowDown the line
  arrived on when the caret went to another line (else the text passed; so for Option+ArrowUp / ArrowDown, the paragraph), Option+Backspace, Option+Delete and Command+Backspace the
  text deleted, and with Shift (or Command+A) the selection's change below. Apple prints no words for these echoes:
  they follow VoiceOver's rules for the other keys, at the same confidence. NVDA says nothing for any Option or Command
  key, and reports no selection they change. In a rich text
  editor (a `contenteditable`) the lines are its blocks, as NVDA's browse mode lays them out, so the line arrived on
  and the text passed are read from those (a move onto another line passes "new line"), not from the editor's
  `innerText` with its blank lines between blocks.
- **Selecting**: Chromium posts `NSAccessibilitySelectedTextChangedNotification` with the new selected range
  (`kAXSelectedTextMarkerRangeAttribute`), and VoiceOver says how the selection changed. Extending it (Shift with the
  arrows, by word, to Home / End or by line, Shift with the Mac's Option and Command arrows, or select-all: Control+A
  but on a Mac host, Command+A on any) says the text newly
  selected, then "selected" ("h", "selected"; "hello", "selected"); shrinking it says the text that left it, then
  "unselected"; a plain arrow collapsing it says the text deselected, then "unselected". A single character is named
  as when typed ("space", "comma"); a password field says nothing. In a rich text editor the text is read from its
  lines as NVDA's buffer has them. Apple doesn't print these words: they are what users hear (medium confidence,
  lower for collapsing). NVDA's own selection speech ("b selected", see above) is apart from it.
- **Other settings** ([Text verbosity](https://support.apple.com/guide/voiceover/cpvouverbtext/mac)): the preset's
  `VoiceOverTypingEcho`, `VoiceOverDeleting`, `VoiceOverCapitals` and `VoiceOverPunctuation` (or the Verbosity rotor,
  VO+V, for the session) change the above. Typing echo "characters" names every typed character, a space after a
  word too ("h", "i", "space"), and no word; "words" says only the word a space or punctuation finishes ("hi" for
  "hi "); "nothing" says nothing as keys type. Deleting "speak" says "deleting" before the deleted text ("deleting", "c";
  in page fields, the VO+F Find field and a `prompt()` field alike), as Apple's Text verbosity page gives it ("Hear
  “deleting,” then the text you're deleting"). AppleVis's
  [verbosity guide](https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover) for macOS Sequoia 15.3
  heard "Delete" instead ("Delete f"); Apple's wording wins, with medium confidence (Apple's guide may describe the
  option rather than quote the speech); "deleting" is VoiceOver's own word (`voWords`), so
  the punctuation, number and phonetic settings leave it alone while the deleted text goes through them as before.
  Change Pitch, the default, says the deleted text after "(lower pitch)" ("(lower pitch)", "c"); "play tone"
  says "(sound: delete tone)" instead and "do nothing" nothing. Capitals at Change Pitch, the default ("Hear the letter
  or word in a different voice pitch than lowercase text"), put "(higher pitch)" before a capital letter said alone
  (typed, deleted or passed, VO+C, VO+W-W's spelling, VO+Fn+F3's character: typing "Hi" is "(higher pitch)", "H",
  "i"; a capital deleted is "(lower pitch)", "(higher pitch)", "B"), as NVDA's capital pitch is marked; a word in
  capitals isn't marked (Apple's "or word" isn't sourced enough), and the direction is medium confidence (users hear
  capitals raised; Apple says only "different"). "speak cap" says "cap" before the letter instead ("cap H"); "play
  tone" puts "(sound: capital tone)" before it; "do nothing" adds nothing. The pitch markers (VoiceOver's words in
  `voWords`) aren't speech, like the "(voice: …)" marker: VO+Z doesn't repeat them, VO+Shift+C doesn't copy them,
  the punctuation and number settings leave them, cutting VoiceOver off doesn't cut them, "Mute sound effects" keeps
  them (a pitch isn't a sound effect) and a muted VoiceOver (three-finger double-tap) has none. They are VoiceOver's
  items alone: NVDA's own "(higher pitch)" stays an item of NVDA's. Punctuation "all" names each punctuation mark and symbol in the text echoed (passed,
  pasted, selected, the line arrived on) and read by VO+L / VO+P / VO+S and VO+Command+PageDown / PageUp ("Hello
  comma world period"); "none" leaves them out but between letters or digits ("Hello world", "don't", "3.5"); "some",
  the default, reads the text as it is; a custom punctuation group reads it as its base level but for its entries
  (see VoiceOver's punctuation level below). A character named alone ("comma") is named at every level and in every
  group. NVDA's echo and its
  own settings (NVDA+2, NVDA+3, NVDA+P) are unchanged.
- **Phonetic characters** ([Hints](https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac): "Append phonetic pronunciation to single characters", "when VoiceOver reads text by character, it says 'a alpha n november t tango.'"): the preset's `VoiceOverPhoneticCharacters` (`session.SetVoiceOverPhoneticCharacters`; off by default) has every single character VoiceOver says followed by its phonetic word: the typed character ("a alpha", "1 one"), the character deleted or passed, VO+C ("F foxtrot"; VO+C-C still says "foxtrot" alone), VO+W-W's spelling ("F foxtrot", "r romeo", …; VO+W-W-W still says the phonetic words alone) and VO+Fn+F3's character in a text field ("c charlie"). A character with no phonetic word (punctuation, a space) is said as before ("period"), a capital with "cap" first as set ("cap A alpha"), and a word is said as it is (also a one-letter word, moved over, selected or deleted by word: Control with an arrow or Backspace, Alt on macOS). NVDA's echo is unchanged.
- **The rest of the Text settings** ([Text verbosity](https://support.apple.com/guide/voiceover/cpvouverbtext/mac);
  the preset's `VoiceOverRepeatedPunctuation`, `VoiceOverRepeatedSpaces`, `VoiceOverIndentation`,
  `VoiceOverMovingCursor`, `VoiceOverMisspelled` and `VoiceOverNumbers`, `session.SetVoiceOverRepeatedPunctuation` and
  the others, or the Verbosity rotor). Apple describes them but states neither their defaults nor the words VoiceOver
  says: each default keeps what was simulated before (low confidence), and the words ("4 spaces", "1 tab", "indent
  level", "misspelled") are kept in `voWords` (low confidence), the sounds named as VoiceOver's others are.
  - **Repeated punctuation** ("always, with a count, or a specific number of times"): Always (the default) says each
    mark as the punctuation level has it; With a Count says a run of two or more of the same mark as its count and
    name ("Wow!!!" is "Wow 3 exclamation points"); A Specific Number of Times says no more than 3 of them (VoiceOver
    Utility's chosen number isn't simulated).
  - **Repeated spaces** ("as a count or sound effect, or … not"): Speak Count says two or more spaces inside text as
    "4 spaces" (spaces alone passed by the caret too), Play Tone "(sound: spaces tone)"; Do Nothing (the default)
    leaves them unspoken. AppleVis's verbosity guide (macOS Sequoia 15.3) heard "Two Space" and notes that "it
    should say Two Spaces": low confidence, so the plural is kept.
  - **Read numbers as**: Words (the default) reads a number as written; Digits digit by digit ("123" is "1 2 3").
    These three act on everything VoiceOver reads but its own wording, as the punctuation level does: the echo, VO+L /
    P / S / W, VO+A and the cursor's moves. Digits also leaves whole any text that looks like VoiceOver's own counts
    ("3 of 12", "12 items", "level 2", "row 3", "column 4", "12 spaces"), because those words reach it mixed with
    the page's text: a page that writes "15 items left" itself is not split either.
  - **Line Indentation** ("the number of spaces and tabs, or … the level of indentation (spoken or sounded)"): before
    the line the caret arrives on in a field (and a line VoiceOver reads interacting with a text area), Speak Spaces and
    Tabs says its leading white space ("4 spaces", "1 tab 2 spaces"), Speak Level its level ("indent level 1": a tab or
    4 spaces a level, Customize Level not simulated), Play Level Tone "(sound: indent level 1)"; Do Nothing (the
    default) nothing. A line without indentation, or under a level, says nothing of it.
  - **When moving the cursor**: Speak Text the Cursor Passes is the default (above); Speak Text to the Right of the
    Cursor says, after an arrow, the character to the right of the caret instead of the one passed ("b" for
    ArrowRight from the start of "abc"), after a move past more than one character (a word move, Home / End) the word
    there; nothing at the end of the text. A line move still says the line arrived on.
  - **When encountering a misspelled word**: Speak Attributes says "misspelled" before a misspelled word VoiceOver
    reads (VO+L / P / S / W, VO+A, VO+arrows) or the caret passes in a field ("misspelled", "t"; "my misspelled teh";
    "misspelled teh cat" for VO+L in a `<textarea>`); Play Tone "(sound: misspelled tone)" there; Change Pitch ("Lower
    the pitch") "(lower pitch)" there, an item of its own just before the word ("my", "(lower pitch)", "teh"); Do
    Nothing (taken as the default) adds nothing. A misspelled word is text under a
    spelling marker, which Chromium hands VoiceOver in its attributed string (`ax_platform_node_cocoa.mm` sets
    `NSAccessibilityMarkedMisspelledTextAttribute`; VO+T's "misspelled", VO+Command+E): the page's own `spelling-error`
    highlights, and Chrome's own spell checker's markers (`MarkerType::kSpelling`), worked out as for NVDA (see Chrome's
    spell checker below: the same fields, the same timing, none under `spellcheck="false"` or with the preset's
    `BrowserSpellcheckOff`), in a `<textarea>`'s or `<input>`'s text as in a rich text editor. Chromium hands VoiceOver
    no grammar marker, so VoiceOver hears no grammar errors.

  NVDA's echo, its symbol level and its own settings (indentation and spelling error reporting) are separate and don't
  change.

**NVDA's report commands.** NVDA's `globalCommands` that report something work in browse and focus mode alike (and
in review mode, as in the mode NVDA was in). In browse mode they look at the browse mode cursor, otherwise at the
focused element, as NVDA does. They change nothing on the page (NVDA+Shift+D and NVDA+Alt+S change NVDA's own audio settings), and the key doesn't reach the page.
- **NVDA+Up arrow** (`reportCurrentLine`) reads the line. In browse mode that's the cursor's line, read as moving to it
  reads it. Otherwise it's the line of the focused text field the caret is on, or the start of the element's text; in
  a rich text editor, read with its fields as moving by line reads it. An empty line is "blank".
- **NVDA+Shift+Up arrow** (`reportCurrentSelection`) reads the selection: browse mode's, or the focused field's or
  the page's. It says "… selected", or from 512 characters on "N characters selected" (NVDA's
  `maxSelectionReportingLength`, `NVDASettings.MaxSelectionReportingLength`), or "No selection".
- **NVDA+Tab** (`reportCurrentFocus`) reads the focused element alone, or its active descendant, with its role always
  spoken (`preset.NVDAReportFocus`), as NVDA asks for it: with `OutputReason.QUERY`, whose state rules keep what focus
  drops (`processAndLabelStates` returns early). It says "focused" (Chromium's `STATE_SYSTEM_FOCUSED`, also on a
  visible menu bar and on the selected item of a single-select list box or menu whose parent is the focus), "linked" on
  every link, "modal", "off screen" (Chromium's `IsOffscreen`: none of it within the viewport or a box clipping it),
  "selected" on any role, "read only" on any role (Chromium's restriction, or its read-only default on articles,
  documents, images, lists, list items, progress bars, toolbars, tool tips, …) and a submenu item's (`aria-haspopup`
  `true` or `menu`) expanded or collapsed state, in NVDA's state order ("Home link focused visited linked"), and never
  "not selected" ("not checked", "not pressed" and "off" stay). A table, grid or tree grid says its size ("Scores table
  focused with 3 rows and 2 columns", `aria-rowcount` / `aria-colcount` first), and NVDA then forgets the table it
  spoke last, so the next cell is read as entering a new one. With nothing focused it reads the document,
  Chromium's focus then: "<title> document focused read only", in focus mode followed by its text, its first line
  or "selected …" (see focus lost's "The document's text"; in browse mode NVDA reads no text for the root of its
  browse mode document).
- **NVDA+T** (`title`) reads Chrome's window title, "<title> - Google Chrome", or the page's address when it has no
  title.
- **NVDA+K** (`reportLinkDestination`) reads the link's address, "Link has no apparent destination" or "Not a link.";
  pressed twice, it shows the address in a browseable message.
- **NVDA+F** (`reportFormattingAtCaret`) reads one message in NVDA's format field order (`preset.NVDAFormatting`), with
  colors named as NVDA names them (`preset.NVDAColorName`): font, size in points, "{color} on {background}", "marked",
  bold, italic, strikethrough, underlined, superscript / subscript, alignment, and "spelling error" / "grammar error".
  Example: "Times New Roman 12 pt black on white align left".
  - **Font:** the one Chrome rendered the text in, from its own font lookup (`CSS.getPlatformFontsForNode`), which is
    what Blink gives NVDA (its primary font). So it is this machine's font ("Times" on macOS where Windows has "Times
    New Roman"). When Chrome reports none, it's the one a Windows Chrome would use: a web font the page loaded, a font
    Windows ships, else the generic family's Windows default.
  - **Alignment:** as Blink computes it: `start` is left and `end` right whatever the direction.
  - **Text markers:** Chromium gives NVDA a spelling error, a grammar error or a highlight from the text's markers. Here
    they come from the page's CSS Custom Highlight API ranges: type `spelling-error`, `grammar-error`, or any other
    ("marked"). Both errors at once is Chromium's `spelling,grammar`, which NVDA reads as neither (VoiceOver still says misspelled for Chrome's own spelling marker there, as Chromium hands it each marker on its own). Chrome's own spell
    checker's markers are reported too (see Chrome's spell checker below). `aria-invalid="spelling"` or
    `"grammar"` on text isn't a marker either: Chromium gives no text attribute for it, only a field's "invalid entry".
    Reading reports them too (see browse mode's text markers).
  - **Chrome's spell checker** (`session/spellcheck.go`): on Windows Chrome spell-checks editable text by default, and
    Chromium hands its markers to NVDA as the IA2 text attribute `invalid:spelling` (`spelling,grammar` with a grammar
    error there too; `browser_accessibility.cc`'s `GetSpellingAndGrammarAttributes`, which gathers a native text
    field's markers onto the field), which NVDA reads as a spelling error (`invalid-spelling`). The page and CDP can't
    see those markers, and a headless or Linux Chrome may have no dictionary, so they are emulated as Chrome would set
    them:
    - **Words:** Hunspell's en_US dictionary (`session/spelldict/`, SCOWL's, under SCOWL's licence; see its README),
      checked by Hunspell's affix and case rules. It stands in for the Windows spell checker Chrome uses there by
      default, which accepts and rejects some words differently (Hunspell's en-US dictionary is only Chrome's
      fallback). Chrome checks in the browser's language whatever the page's `lang`, so German text is marked. A run
      of letters with apostrophes inside is a word; one with a digit or a letter of another script isn't checked.
    - **Fields:** a `<textarea>`, a contenteditable (each text node by its parent's setting) and a text, search, URL,
      telephone or e-mail `<input>`, with spell checking on: the nearest `spellcheck` attribute, inherited
      (`HTMLElement.spellcheck`), on when there is none. Never a password, read-only or disabled field.
    - **Timing:** a field is checked once focus has been in it, all its text (Chrome's idle check), but the word the
      last edit left the caret at the end of, which is checked once the caret leaves it (a space, punctuation, an
      arrow), as Chrome waits for a word to be finished. A `<textarea>`'s or contenteditable's markers stay after focus
      leaves; an `<input>`'s go (Chrome checks an input only while it is focused).

    The markers go through the same pipeline as the `spelling-error` highlights, so `ReportSpellingErrors`,
    `SpellingErrorReport` and `AlertForSpellingErrors` apply: typing "teh " plays "(sound: text error)", moving onto the
    word by character or word, reading its line (by line, NVDA+ArrowUp, in browse mode) says "spelling error", and
    NVDA+F reports it, in a plain `<input>` or `<textarea>` as in a rich text editor. Moving by paragraph reports none,
    as NVDA leaves spelling errors out there. A word split between elements is checked piece by piece, and a
    single-line field read in browse mode is read as its value, without markers. The preset's `BrowserSpellcheckOff`
    (`session.SetBrowserSpellcheck`) turns the emulation off, as turning off Chrome's spell check does; it is separate
    from `NVDASettings`, being Chrome's. VoiceOver hears these markers too, as Chromium on a Mac hands them to it as
    misspelled text: VO+T's "misspelled", VO+Command+E and its misspelled word setting (see there); `BrowserSpellcheckOff`
    turns them off for it as well.
  - **Paragraph indentation:** none in browse mode. Chromium gives a paragraph's CSS `text-indent` as an object
    attribute, which NVDA's virtual buffer doesn't take (it copies only `text-align`), so NVDA+F, which reports
    paragraph indentation, says nothing of it. Focused text has it (IAccessible's `FORMAT_OBJECT_ATTRIBS`): NVDA+F in
    focus mode says "first line indent 0.50 inches" (in inches, the United States' measurement system), and with
    `ReportParagraphIndentation` on (NVDA's `reportParagraphIndentation`, off) a rich text editor's paragraphs say it
    as it changes, "no first line indent" back at none. A plain text field's is an object attribute of the field, the
    same all through it: the first move by character, word, line, paragraph or sentence after focusing the field says
    it (NVDA's format field cache, emptied as focus moves), then nothing while it stays. A fixed length only (not a
    percentage).
  - **Background:** blends ancestors' backgrounds down to the white canvas.
  - **`<mark>`:** not a formatting attribute to NVDA but highlighted content (see browse mode).
- **NVDA+D** (`reportDetailsSummary`) reads the summary of an `aria-details` target of the element at the cursor, else
  of the focused element, or "No additional details".
  - **Cycling:** the first target first. Pressed again with the same element there (whatever came between, as NVDA's
    `_annotationNav` remembers it), the next one, and after the last the first again. Another element starts over.
  - **The summary:** NVDA's (`summarizeInProcess`: nvdaHelper's `getTextFromIAccessible`), computed over Chromium's
    accessibility tree. That's the target's text with each object in it replaced by that object's text, so an image is
    read by its alt text and a field by its value. An object with no text of its own is read by its name and
    description, and an `aria-live="off"` part is left out ("First chart note, total 42").
- **NVDA+C** (`reportClipboardText`) reads the clipboard: what NVDA copied (Control+C in browse mode) or the page did
  last. That's a copy or cut, with the page's own `clipboardData` if a handler set it, else the selection; or
  `navigator.clipboard.writeText`. Otherwise it says "There is no text on the clipboard", or from 1024 characters on,
  how many. The system clipboard itself is never read.
- **NVDA+End** (`reportStatusLine`; laptop NVDA+Shift+End): "No status line found", as Chrome's window has no status
  bar object for NVDA to find.
- **NVDA+F12** (`dateTime`): the time ("3:04 PM", no seconds, as Windows' clock shows by default); pressed twice, the
  date ("Wednesday, December 2, 2026"), in US English formats.
- **Shift+Numpad2** (`reportFocusObjectAccelerator`; laptop NVDA+Control+Shift+.): the focused element's shortcut key
  (`aria-keyshortcuts`, "Alt plus Q") or "No shortcut key".
- **NVDA+Numpad Delete** (`reportCaretLocation`; laptop NVDA+Delete): where the text at the caret is on screen,
  "Positioned at 120, 340" in screen pixels: in browse mode the top left of the element the cursor is in (a virtual
  buffer's point is its field's object's location), otherwise of the focused element. **NVDA+Shift+Numpad Delete**
  (`reportReviewCursorLocation`) gives the review cursor's, or, reviewing an object, its edges as parts of the screen
  ("Object edges positioned 2.0 percent from left edge of screen, …"). Screen pixels are the page's CSS pixels offset
  by the window's place and frame, times the device pixel ratio. With no location, "No location information".
  Pressed again (and a third time; `caretPos_currentDimensions` and `navigatorObject_currentDimensions`), NVDA+Numpad
  Delete gives the focus object's edges (`reportFocusObjectLocation`: the focused element's, or with nothing focused
  the document's, its web area's, the viewport) and NVDA+Shift+Numpad Delete the navigator object's
  (`reportCurrentNavigatorObjectLocation`), "Object edges positioned …".
- **NVDA+Shift+B** (`say_battery_status`): "No system battery", as Windows reports for a desktop (`_powerTracking`'s
  `NO_SYSTEM_BATTERY`).
- **NVDA+Control+F1** (`reportAppModuleInfo`): " chrome.exe is currently running." (spoken "chrome dot exe is currently
  running."), as NVDA has no app module for Chrome. In NVDA's own browseable message window, whose process is NVDA's,
  " nvda module is loaded.  nvda.exe is currently running."
- **NVDA+Shift+D** (`cycleAudioDuckingMode`): an installed NVDA supports audio ducking, so it moves on to the next mode
  and says it. From NVDA's default (No ducking): "Duck when outputting speech and sounds", "Always duck", "No ducking".
- **NVDA+Alt+S** (`cycleSoundSplit`): moves on to the next of `includedSoundSplitModes` and says it. With NVDA's
  default modes: "NVDA on the left and applications on the right", "NVDA on the left and applications in both
  channels", "Sound split disabled". Every audio session is stereo, so no warning follows. The ducking mode, sound split
  state and the modes cycled through are part of NVDA's configuration, which NVDA+Control+C saves and NVDA+Control+R
  puts back, and the Audio settings panel (NVDA+Control+U, see NVDA's settings below) shows and changes them. Neither
  changes anything audible here.
- NVDA+Shift+B and NVDA+Control+F1 speak in on-demand speech mode; NVDA+Shift+D and NVDA+Alt+S change their setting
  silently there (their scripts aren't `speakOnDemand`). All four work in every mode, and in NVDA's message windows and
  a JavaScript dialog, and keep the key from the page.
- **NVDA+B** (`speakForeground`, "Reads all controls in the active window"; `session/foreground.go`) reads the
  foreground window's objects with say all over objects (`SayAllHandler.readObjects`, `startedFromScript`): the window,
  then its descendants depth first through `simpleFirstChild` / `simpleNext` (the simple walk, layout objects skipped,
  whatever simple review mode is), each spoken as NVDA speaks an object for `OutputReason.SAYALL`
  (`preset.NVDASayAllObject`: name, role, value, states, description, … as focus speaks them, an edit's line instead
  of its value, but no "focused", "not selected" or table size, and a math object's role left out), through symbol
  processing and the speech mode. As each object's speech starts the navigator object moves to it, so the next key
  cuts it off, as any say all, the navigator object on the last object reached; a key in the same batch, before any of
  it was heard, leaves it where it was. In off and beeps speech mode the first object's speech is dropped (beeps: one
  beep) and the walk stalls, nothing moved; NVDA+X still repeats that speech. It speaks in on-demand mode
  (`speakOnDemand`), in every mode NVDA takes keys in. The foreground window is:
  - **Chrome's**, on a page: Chrome's window, as object navigation has it above the document (Chrome's window, see
    above, and Outside the page / Chrome's own UI): the window ("<title> - Google Chrome", "window"), its tool bar
    ("tool bar") and the tool bar's controls in tree order (Back and Forward, "unavailable" with no page to go to,
    Reload, the address bar with its text, the Downloads button once there are downloads, the app menu button
    "Chrome"), the find bar's field and buttons while it is open, then the client pane (layout, skipped) and the page's
    document from its root on (browse mode gives the root no text content;
    in focus mode, and review mode entered from it, "<title> document" is followed by the root's text, as
    `getObjectSpeech` reads it: "selected …" for a selection, else the line at the caret, the page's first line,
    "blank" when blank, its child objects' embedded object characters unspoken), as
    NVDA+Numpad2 walks into it (text leaves are objects too). The navigator object moves to the window's objects as to
    the page's (NVDA+Numpad5 says the last reached); read to the end, it is on the page's last
    object, as NVDA+Numpad2 from the window leaves it. Chrome's tab strip and its extensions and profile buttons are
    not simulated; the result says so. With no page, the window and its tool bar alone. In beeps mode the one beep
    stands for the window's speech, which NVDA+X repeats.
  - **NVDA's own windows** (its settings dialog and the message boxes it opens, its message windows and Log Viewer,
    Elements List, Find dialog and "0 matches" box, Exit dialog, "Factory Defaults Restored" box, screen curtain
    warning) and Windows' **Open** dialog: the window itself, then its
    controls in tab order, each after the containers it is in (a property page, a grouping, a list with its items,
    the Elements List's tree with its shown items) and, in a message box, the message as a text object of its own
    ("0 matches dialog text … not found", "text … not found", "OK button"); disabled buttons say "unavailable". The
    Open dialog has only its simulated controls (File name, Open, Cancel). The navigator object moves to each object
    read, as on the page (see **Outside the page** above).
  - **NVDA's menu**, while it is open: NVDA shows it as a popup (`#32768`) after `prePopup` raises its hidden main frame,
    and a popup never becomes the foreground window, so NVDA reads that frame, not the menu. The simulation has no
    objects for the frame: nothing is read, and the result says so.
  - **A JavaScript dialog**: its own objects (the dialog, its message but in a prompt, its field, its buttons). In
    Chrome the dialog is tab-modal inside the browser window, which stays the foreground object; the simulation has
    none of that window's other objects, and the result says so.

  A list or tree item's level goes first only when it differs from the last one said, and a table cell says its row
  and column as they changed, carried from object to object and on to the focus speech after it (`oldTreeLevel`,
  `oldRowNumber`, `oldColumnNumber`). An object with nothing to speak would stop the walk (NVDA prefixes its callback
  only to non-empty speech).
  VoiceOver hears none of it: NVDA+B is NVDA's own key and never reaches the page.

**NVDA+F1** (`navigatorObject_devInfo`, Tools; `session/devinfo.go`) logs developer info for the navigator object and
opens NVDA's **Log Viewer** on it, in any mode with a page. VoiceOver hears none of it.
- **The log entry:** at INFO, NVDA's default log level, so it is logged. Its header is
  `INFO - globalCommands.GlobalCommands.script_navigatorObject_devInfo (15:04:59.123) - MainThread (7316):` (the
  time as `%H:%M:%S.%03d`). Then comes "Developer info for navigator object:" and one line per devInfo item, in
  NVDA's field names and order:
  - `NVDAObject._get_devInfo`: name, role (`controlTypes.Role`'s name: BUTTON, LINK, EDITABLETEXT, …, from the
    table NVDA's speech uses), processID, roleText (`aria-roledescription`), states (comma-joined), isFocusable,
    hasFocus, Python object, Python class mro, description, location (`RectLTWH(…)` in screen pixels, as NVDA+Shift+
    Numpad Delete measures them), value (cut at 250 characters, " (truncated)") and TextInfo.
  - The app module's lines. NVDA has no app module for Chrome, so the base one:
    `AppModule(appModuleHandler, appName='chrome', …)`, productName 'Google Chrome', the browser's real version,
    appArchitecture 'AMD64'.
  - `Window`'s lines: Chrome's 'Chrome_RenderWidgetHostHWND', windowText 'Chrome Legacy Window', displayText ''.
  - `IAccessible`'s lines: accName, accRole (`ROLE_SYSTEM_…`), accState (`STATE_SYSTEM_…` names, then the number;
    `STATE_SYSTEM_VALID` with any state set, as NVDA's loop over oleacc gives it), accDescription, accValue (a link's
    URL, the document's URL), and IAccessible2's uniqueID, role (`IA2_ROLE_…`, or the MSAA role when Chromium gives
    none), states (`IA2_STATE_…`), attributes and relations (`labelledBy * 1`, …).
- **What Chrome exposes:** Chromium's `MSAARole`, `ComputeIA2Role`, `MSAAState`, `ComputeIA2State`,
  `ComputeAttributes` and relations (`ax_platform_node_win.cc`), built from the snapshot's node and the element's DOM.
  The attributes, in Chromium's order: display, tag, xml-roles (the `role` attribute, or a landmark's role),
  placeholder, autocomplete, roledescription, description and description-from, keyshortcuts, level, setsize,
  posinset, checkable, live, relevant, atomic, busy, the container-live ones, name-from, explicit-name, haspopup,
  current, sort, valuetext, class, id, html-input-name, src, text-model, text-input-type, details-from, details-roles,
  link-target, maxlength. NVDA's states are mapped from Chrome's MSAA and IA2 states as `IAccessibleHandler`,
  `IAccessible`, `ia2Web` and `chromium.py` do it: an indeterminate check box is HALFCHECKED, a toggle button loses
  CHECKABLE, a link into its own page is INTERNAL_LINK, an `aria-haspopup="listbox"` is HASPOPUP_LIST.
- **Left out:** text-align, text-indent, table-cell-index and the table attributes, text-input-type for date and time
  inputs, memberOf and popup-for relations.
  Overlay classes beyond Ia2Web, chromium's Document, Editor and ToggleButton, ia2Web's EditorChunk and Switch are left out
  too: the object gets Ia2Web's. name-from for a document's `<title>` is "related-element", at low confidence.
- **Stand-ins:** values only a running Windows, Chrome and NVDA know are fixed and shaped as NVDA logs them. That's
  processID 7412, windowHandle 1312346, windowControlID 1159264, windowStyle 1445986304, extendedWindowStyle 32,
  windowThreadID 11592, NVDA's MainThread 7316, the Python object's address `0x000001F2C3D4E5F0`, IAccessibleObject
  `<POINTER(IAccessible2) ptr=0x1f2c3d4e600 at 1f2c3e0a1c0>`, IAccessibleChildID 0, helperLocalBindingHandle
  `c_long(1923456)`. The IA2 uniqueID (and the event parameters' childID) is the node's DOM node id, negated.
  Python prints a set's states in its hash order; here they come in `controlTypes.State`'s order.
- **The Log Viewer** (`gui.logViewer`): a window of NVDA's titled "NVDA Log Viewer", holding a read-only multi-line
  edit, which takes focus. It isn't a browseable message: no "dialog", no say all. NVDA says the title, then
  "edit", "read only", "multi line" (states in value order), then the line at the caret. That's the entry's header:
  logHandler moves the caret to the end of the log before writing. The log's earlier entries (NVDA's start-up) are
  left out: the text is the new entry only, ending in an empty line.
  - **Keys** go to it, not the page, with NVDA's editable text scripts (`editableText.EditableText`), as in any edit:
    - Up and Down arrow, Page Up and Down (a page of lines, as in browse mode) move the caret, at the same column, and NVDA reads the line ("blank" for the empty
      one); at the first or last line the caret stays and NVDA reads it again. Control+Home and Control+End go to the
      start and end, read the same way.
    - Left and Right arrow move a character and NVDA reads the character at the caret, by its symbol name ("dash");
      Home and End go to the line's start and end, read the same way. On a line's end, or the text's, NVDA says
      "blank".
    - Control+Left and Right arrow move a word and NVDA reads it ("blank" on a line's end). The words are ICU's
      (`winWordUnit`, standing in for the rich edit's), a line feed a word of its own. Control+Up and Down arrow go
      to the paragraph's start or the next one (a line here) and read it.
    - Shift with any of these, and Control+A, select, NVDA saying what changed ("… selected", "… unselected"); moving
      the caret drops the selection, "… unselected" (auto select detection). Left or Right arrow over a selection
      collapses it to its start or end.
    - Control+C copies the selection to the clipboard and NVDA says nothing: copying is the edit's own, not a script
      of NVDA's.
    - NVDA+Up arrow reads the line (spelled pressed twice), NVDA+Down arrow reads on to the end, NVDA+Shift+Up arrow
      reports the selection ("No selection" with none), NVDA+T says the title. Object review reads the edit from its
      caret, which it follows (`review.handleCaretMove`).
    - Escape (`onOutputKeyDown`) or Alt+F4 (the frame's `onClose`) closes it, and focus comes back as from NVDA's other windows: the focused element in
      focus mode, "<title> document" and the cursor's line in browse mode.
    - Alt+Up and Down arrow and other keys aren't simulated there. The global commands that work in
      a message window work there too.
  - In on-demand speech mode the window opens silently (NVDA+F1 isn't `speakOnDemand`).
- Input help describes the key without opening anything. NVDA+Control+Shift+F1 isn't simulated (see below).

**NVDA's last speech** (its `_lastSpeech`):
- **What's kept:** the text of NVDA's last utterance (speak call), its sounds and beeps left out. It's kept before the
  speech mode applies, as NVDA does, so even in "off" or "beeps". A focus change's last utterance is the element (or
  its active descendant), not the containers it entered first.
- **NVDA+X** (`repeatLastSpokenInformation`, spoken on demand too) says it again. Pressed again right after, NVDA
  shows it in its "Last spoken information" window (see browseable messages below).
- **NVDA+Control+X** (`copyLastSpokenInformation`) copies it, its pieces joined by two spaces ("Copied to clipboard:
  main landmark  heading  level 1  Welcome"), or says "Nothing to copy".

**Pressing twice or three times**, as NVDA's `getLastScriptRepeatCount`: the same key again, with no other action
between, within one batch of actions, is a repeated press. NVDA counts a repeat only when the same script runs again
within its multiple key press timeout (`multiPressTimeout`, half a second by default): presses in one batch are
`ActionDelay` apart, within it, but the agent's turns are seconds apart, so a key pressed again in the next batch is a
first press. NVDA+Up arrow at the end of one turn and again in the next reads the line twice, and NVDA+T over three
turns never copies. VoiceOver's repeats (VO-W-W) are counted as before.
- **Second press:** NVDA+Up arrow, NVDA+Shift+Up arrow (a selection under `MaxSelectionReportingLength`, 512, characters), NVDA+Tab (the focused
  element's name), NVDA+T, NVDA+C and the review cursor's current line and word (Numpad8, Numpad5) spell what they
  report. Each character is said separately (in one speak call), by its symbol name: "D", "o", "c", "space", "dash".
- **Third press:** the same with character descriptions (NVDA's English `characterDescriptions.dic`, letters only:
  "Whiskey", "Echo", "Lima"; other characters by name).
- **The review cursor's character (Numpad2):** the second press gives its description ("Whiskey"), the third its value
  ("87,", then "0", "x", "5", "7").
- **NVDA+T:** the third press copies the title ("Copied to clipboard: Doc - Google Chrome").
- **NVDA+Shift+Up arrow:** the fourth press shows the selection in a browseable message ("NVDA Message").
- **NVDA+F and NVDA+Shift+F** (`reportOrShowFormattingAtCaret`, `reportFormatting`): the second press shows the
  formatting in a browseable message titled "Formatting", one attribute per line; with no formatting it says "No
  formatting information" again. A third press does nothing.
- **NVDA+K:** the second press shows the destination in a browseable message ("Destination of: terms", "Graphic" for a
  link with no text).
- **The NVDA key alone** (`Insert` with `NVDASettings.InsertNVDAKey`, `Numpad0` with Num Lock off with `NumpadInsertNVDAKey`, both on by default, `CapsLock` with `CapsLockNVDAKey`, and `NVDA`, the first of them that is one): NVDA
  keeps a first press, which does nothing and doesn't reach the page (keyboardHandler traps an NVDA modifier with no
  script; `Shift+Insert` and the like too, and asleep). The second press, alone, is an ordinary key
  (`_processKeyDownEvent`'s `bypassNVDAModifier`): Insert (either) reaches the page, and Caps Lock toggles Caps Lock, NVDA
  saying "caps lock on" / "caps lock off" (see the toggle keys). The third press is NVDA's again, the fourth passed:
  kept, passed, kept, passed. In input help the first press is named "NVDA", the passed one by its own key ("caps lock", "insert", "numpad insert"), and the Input Gestures dialog takes it as that key's gesture; in one-key pass-through (NVDA+F2) the key
  goes straight to the page, Caps Lock toggling without a word.

**Browseable messages** (`ui.browseableMessage`) are a dialog of NVDA's own, with the message in a web view NVDA reads
in browse mode, and Copy and Close buttons. As it opens, NVDA says the dialog ("Formatting", "dialog") and, as on any
page load, the document's name, then reads the message through, a line at a time (`autoSayAllOnPageLoad`), the
cursor ending on its last line. Keys go to it, not the page:
- **Its document** is read with browse mode's keys (`cursorManager`, as in the content recognition Result):
  - Up and Down arrow, Control+Up and Down arrow (paragraphs: its lines), Page Up and Down, Control+Home and End read
    by line; at the last line Down arrow reads it again (a virtual buffer doesn't move past its end).
  - Left and Right arrow read the character ("dot", by its symbol name), Home and End the line's first and last
    character; there is no character between two lines (NVDA's buffer has none), so Right arrow at a line's end reads
    the next line's first.
  - Control+Left and Right arrow read by word (browse mode's words, the Word Segmentation Standard's, within the
    line), Alt+Up and Down arrow by sentence.
  - Shift with any of these, and Control+A, select, saying "… selected" / "… unselected" as on the page
    (`_selectionMovementScriptHelper`); moving the caret drops the selection ("… unselected"), starting from its end
    less a character when it was selected forwards (`_caretMovementScriptHelper`).
  - Control+C copies the selection ("Copied to clipboard: Hel", the number of characters from 1024 on), or says "No
    selection" (`script_copyToClipboard`).
- **Its buttons:** Tab and Shift+Tab move between the document and its buttons ("Copy", "button", "Alt plus C";
  "Close", "button"; back in it, "<title> document" and its line). Alt+C or Copy copies the whole message ("Copied to
  clipboard"), and Escape, Alt+F4 or Close closes it, back in the page ("<title> document" and the cursor's line), or, opened
  over a JavaScript dialog, back on the dialog's focused control (see **JavaScript dialogs** below).
- **NVDA's global commands** work there: those that don't look at the page as anywhere (NVDA+X, NVDA+Control+X,
  NVDA+C, NVDA+End, NVDA+F12, NVDA+S, the setting keys, NVDA+Control+C and NVDA+Control+R), the report commands at the
  window's own cursor (NVDA+Up arrow its line, NVDA+Down arrow say all from its line on, NVDA+Shift+Up arrow its
  selection, "No selection" with none, both spelled pressed twice; NVDA+Tab "<title> document", NVDA+T its title).
- **The review cursor** and object navigation work over its objects (the dialog, its document with the message's lines
  as text objects, Copy, Close; see **Outside the page** under the review cursor). Its document is a browse mode
  document, so document review reads the message there, and the review cursor follows its caret, switching from object
  to document review (`review.handleCaretMove`).
- Other NVDA commands aren't simulated there. In on-demand speech mode the window opens silently, as its speech isn't
  a command's report, while its reports speak.

**JavaScript dialogs** (`alert()`, `confirm()`, `prompt()` and a `beforeunload` prompt) stay open while a preset
announces, as Chrome's own tab-modal dialog (views) on Windows: titled "<site> says" (the page's host, "This page says" without
one), its message as static text, OK, or OK and Cancel, buttons, and for `prompt()` a text field before them holding the
default value, selected; `beforeunload` is "Leave site?", "Changes you made may not be saved.", with Leave and Cancel.
Chrome's views UI reaches NVDA as any dialog (`AXPlatformNodeWin`, NVDA's Dialog behaviour), so as focus lands in it
NVDA says the dialog with its text (`Dialog.getDialogText`), then the focused control: "127.0.0.1:8080 says", "dialog",
"Saved", "OK", "button"; for `prompt()` the field, named with the message, which Chrome hides from the dialog itself ("Name?", "edit", "selected Ann"). These strings come from Chromium's
resource strings (`IDS_JAVASCRIPT_MESSAGEBOX_TITLE`, `IDS_BEFOREUNLOAD_MESSAGEBOX_TITLE`, …), which the simulation keeps
in one place (`session/jsdialog.go`), with medium confidence. The action that opened it returns at once, saying a dialog
is open and which keys close it: the page is frozen until it closes, so nothing reads it meanwhile (the snapshot has no
screenshot or DOM then, and its focused element is the dialog's control) and any other action on the page fails. Keys go
to the dialog: Tab and Shift+Tab move between its controls, NVDA speaking each ("Cancel", "button"); Enter or Space
presses the focused button (OK or Leave accepts, Cancel dismisses; Enter in the field is OK), Escape or Alt+F4 dismisses (`beforeunload`: Cancel, staying); in
`prompt()` OK passes the field's text to the page. The field is a views text field, which reaches NVDA through
`AXPlatformNodeWin` with IAccessibleText, so NVDA treats it as any editable text (its `editableText` scripts and
`EditableTextWithAutoSelectDetection`), as a page's field in focus mode: its default text starts selected with the caret
at its start (Chrome's `SelectAll(true)`; Tab back into it selects it with the caret at its end); typing replaces the
selection or goes in at the caret, echoed as NVDA echoes typing (typed characters, and typed words with NVDA+3);
ArrowLeft / ArrowRight / Home / End speak the character at the caret ("blank" at the end), Control+ArrowLeft /
ArrowRight the word, Delete (Control+Delete) the character (word) now at the caret, Backspace (Control+Backspace) what
it deleted; with Shift those keys, and Control+A (or Command+A), say "… selected" / "… unselected"; typing, Backspace or
Delete over a selection says its echo, then "selection removed" ("x", "selection removed"). Up / Down arrow and Page Up
/ Down leave the caret (NVDA reads the line), Control+Home / End move to its ends, Control+Page Up / Down does nothing, and Shift+Up / Down arrow select to them. NVDA's report commands report the dialog: NVDA+Up arrow the field's text (a button's
name), NVDA+Shift+Up arrow its selection ("x selected", "No selection"), NVDA+Tab the focused control, NVDA+T the
dialog's title as the window's ("127.0.0.1:8080 says"), NVDA+C the clipboard, each spelled pressed again. NVDA+T pressed
three times copies the title ("Copied to clipboard: 127.0.0.1:8080 says"), and NVDA+Shift+Up arrow pressed four times
shows the selection in NVDA's message window ("NVDA Message"); NVDA+X repeats the last speech, pressed twice showing it
in the "Last spoken information" window, NVDA+Control+X copies it ("Copied to clipboard: …", or "Nothing to copy"), and
NVDA+End, NVDA+F12, NVDA+S and the setting keys (NVDA+2 … 7, P, U, M), NVDA+Control+C and NVDA+Control+R work as
anywhere. The page is frozen, so NVDA writes the clipboard itself: NVDA+C and Chrome's Paste have the text at once, the
page's system clipboard once the dialog closes. The message window opens over the dialog and has the keys (see
**Browseable messages**); Escape, Alt+F4 or its Close button gives the focus back to the dialog's control, NVDA saying the
dialog again, then the control ("127.0.0.1:8080 says", "dialog", "Name?", "edit", "selected Ann"), as focus returns. So do the review cursor and object navigation (the numpad keys, NVDA+NumpadEnter, NVDA+NumpadSubtract, NVDA+F9 / F10, NVDA+Shift+F), over the dialog's objects: the dialog, its message as a static text, its controls (see **Outside the page** under the review cursor); NVDA+NumpadEnter on a button presses it. As it closes NVDA speaks the page's focus again, as when its own dialogs close ("<title> document" and the
cursor's line in browse mode, "<title> document" and then the focused element in focus mode); a focus move the dialog froze before it was heard (a
clicked button) is heard then. VoiceOver, in any NVDA mode, reads the same dialog as Chrome on macOS
hands it over (views through `ax_platform_node_cocoa.mm`), with VoiceOver Utility's "Automatically speak text in dialog
boxes" taken as on (its default; low confidence; `VoiceOverDialogTextOff` turns it off): its title, its role word, its message, then the focused control as its
focus speech words it, name then role ("127.0.0.1:8080 says", "dialog", "Saved", "OK", "button"; for `prompt()` "Name?",
"Ann", "edit text"). With it off, VoiceOver says only the focused control ("OK", "button"; the prompt's field as
above), the title, role word and message still under its cursor (Apple prints no words for off: medium-low
confidence). Apple prints no words: the order is of medium confidence, the role word ("dialog", Chrome's dialog
role description, kept in `voWords`) of medium to low. Tab and Shift+Tab are spoken in its words too ("Cancel",
"button"), and typing in `prompt()` is echoed as its typing echo has it; so are Backspace and Delete, as its Deleting
Text setting has the deleted text, through its field echo of a text change (`voiceOverEdit`). A move of the caret or the
selection is echoed as in a page's field (`voiceOverEcho`; Chrome's views Textfield posts the same selected-text-changed
notification): the arrows say the character passed, Control with them the word (no phonetic word), Home and End
(Control with them too) the text passed, as Text verbosity's "When moving the cursor" has it, with its Capitals,
Punctuation and phonetics settings; Shift with them the text newly selected, then "selected", or the text that left the
selection, then "unselected", and a plain arrow collapsing a selection its text, then "unselected" (Control+A, select
all, is echoed "… selected" as before). VO+ArrowRight / VO+ArrowLeft move its cursor
over the title, the message and the controls (focus following it onto a control, both readers hearing the change; its
boundary sound at either end), and VO+Space presses the button it is on; its other VO keys do nothing there. As the
dialog closes it speaks the page's focus again, as NVDA does. "When system dialogs are displayed" (a tone every 30
seconds) isn't simulated: the dialog is the tab's, not the system's. The page's reaction (what it does with the answer)
is heard by both, as any page change is. Without a preset that announces, Playwright dismisses every dialog as before (`confirm()` is false,
`prompt()` null, `beforeunload` accepted); a dialog of a tab that isn't active is answered the same way.

**The file chooser** (`session/filechooser.go`). Activating an `<input type="file">` (Enter or Space on it in focus
mode, Enter or Space in browse mode, a click) opens Windows' common "Open" dialog while a preset announces: Playwright's
`filechooser` event, registered on each page the announcer attaches to, is held in the JavaScript dialogs' gate, so the
page is left alone, keys and `type` go to the dialog, any other page action fails, and the action that opened it says
it is open and how to use it. Chromium's part ends once the page asks for a chooser; the dialog is Windows UI, which
NVDA reads through its foreground and focus events: "Open", "dialog", then its focused File name field, an editable
combo box ("File name:", "combo box", "blank"). Typing is echoed with NVDA's edit field rules, as in `prompt()`'s
field (caret keys, Backspace, Delete, selection); Tab and Shift+Tab go round File name, the Open button and Cancel
(its folder view, file type list and panes aren't simulated). Enter in File name, or Open, picks the file named there,
handed to `FileChooser.SetFiles`: it must be a plain artifact name (no path separators, as for the artifact actions),
read only through the `os.Root` on the artifacts directory (a symlink out of it is refused), under 50 MB in total; with a
`multiple` input, several names each in double quotes (`"a.txt" "b.txt"`). A folder input (`webkitdirectory`) opens a
folder picker in Chromium, which isn't simulated: nothing opens for it, and its `cancel` event fires, as when the browser's own picker is dismissed. The same goes for a chooser from another tab, or one while a dialog is open. A name that isn't there opens Windows'
"File not found" message box over the dialog ("Open", "dialog", "a.txt File not found. Check the file name and try
again.", "OK", "button"); Enter, Space, Escape or Alt+F4 closes it, back in File name with its text selected. Escape, Alt+F4 or
Cancel closes the dialog choosing nothing (the input's `cancel` event fires). As it closes NVDA speaks the page's focus again,
as after a JavaScript dialog, then the page's `change` / `input` reaction is heard like any page change. NVDA+T says
the dialog's title ("Open"); its report commands report the focused control; input help, sleep mode, NVDA+F2 and
NVDA's global commands behave as in a JavaScript dialog. The Windows strings ("Open", "File name:", "Cancel", the
message box's text) are Windows UI text that neither NVDA's nor Chromium's source holds: low confidence, kept in one
table. VoiceOver (in any NVDA mode) reads it as Chrome shows it on a Mac: AppKit's open panel (an `NSOpenPanel`,
`components/remote_cocoa/app_shim/select_file_dialog_bridge.mm`), run as a sheet on the browser window
(`beginSheetModalForWindow:`). Chrome sets no title on it (an `<input type=file>` passes none) and leaves its buttons
AppKit's "Open" and "Cancel". The dialog's model (the gate, the controls, the keys, the upload) is shared with NVDA's;
only VoiceOver's words, and one Mac key, are its own. VoiceOver Utility's "Automatically speak text in dialog boxes"
("Hear labels and other text in dialogs") taken as on (with `VoiceOverDialogTextOff`, File name alone, and for the
message box its OK button alone; medium-low confidence), as it opens it says AppKit's sheet role description
(`NSAccessibilitySheetRole`, "sheet"), no title, then File name in its focus wording ("sheet", "File name:", "list box
pop-up", "combo box", then its hint after the pause); Tab and Shift+Tab speak each control in its words ("Open",
"button"; "Cancel", "button"); typing, Backspace, Delete, the caret and selection keys are echoed as in `prompt()`'s
field; the "File not found" message box is said as the sheet with its text ("sheet", "no.txt File not found. Check the
file name and try again.", "OK", "button"), closing it the sheet and File name again; VO+ArrowRight / VO+ArrowLeft go
over the message box's text while it is open and the controls (the sheet has no title to stop on), keyboard focus
following onto a control, and VO+Space presses the button it is on (Open picks the file, as Enter does). The Mac way to
type a path works too: Command+Shift+G (`Meta+Shift+g`, a key NVDA doesn't use) opens AppKit's "Go to the folder:"
field over the sheet, which VoiceOver says as a sheet ("sheet", "Go to the folder:", "edit text"); typing an artifact's
name there and pressing Return goes to it (the field closes, File name holds the name, focus back in it), and Return
again presses Open, uploading it; Escape closes the field, File name as it was. NVDA says nothing of that field and echoes nothing typed or edited in it (its
Windows dialog has none, and its focus stays on what it was). VoiceOver's hint after the pause for every control says
"inside of a sheet" (the sheet unnamed), not "inside of a dialog". Closing the dialog, VoiceOver speaks the page's focus again, then hears the page's reaction
like any change. The panel's sidebar and column browser (macOS UI outside Chromium's accessibility tree) aren't
simulated. VoiceOver's words here are low-medium confidence: AppKit's role descriptions are the source, Apple prints no
transcript, and newer macOS shows the Go to field unlabelled. NVDA's speech and keys don't change. Without a preset that
announces, no listener is registered and nothing opens, as before.

**Form popups** (`session/formpopup.go`). Chrome draws three form popups itself, outside the page, and headless
Chromium doesn't show them. With Chromium they are emulated in the page, key for key as Chrome has them on Windows,
and NVDA hears them in focus mode as it hears Chrome's (Chrome makes the highlighted row its focus, so NVDA speaks each
new row as a focus change: the list or table it enters, then the row's name, states and position).
- **`<datalist>` suggestions** (Chrome's autofill popup): ArrowDown or ArrowUp (Alt+ArrowDown too) in a text-like
  `<input list>` opens it when the options filtered by the field's text leave any (each word typed in the option's
  value or label; options with no value and disabled ones left out), its first row highlighted. A row is named as
  Chrome names it for assistive technology: the value, then the label when it differs, joined by a space. NVDA says
  "list", "Apple", "1 of 3". ArrowDown / ArrowUp move the highlight, wrapping round; Page Up / Page Down go to the first
  and the last row; Enter fills the field with the highlighted value (firing `input` then `change`) and closes it, NVDA
  speaking the field again with its new value; Tab fills it too and moves focus on; Escape closes it. Other keys go to
  the page with it open (a character with Control, Alt or Meta closes it). Typing, Backspace or Delete change the text
  and filter the rows again by the same rule, as Chrome refilters as you type: Chrome rebuilds the rows with none selected
  (`PopupViewViews::OnSuggestionsChanged`), so no row is highlighted, NVDA hears the field again, and the next ArrowDown
  says "list", "Apple", "1 of 3" ("ap" leaves "Apple", "Grape", "Apricot"). An empty value, a caret not at the end of
  the text, selected text (`AutofillAgent::ShowSuggestions`) or no row left closes it. NVDA echoes no typed character
  while a row is its focus (its typed-character echo is for edit controls); VoiceOver echoes them as before. Focus
  leaving the field closes it.
- **The date and time pickers** (Blink's `calendar_picker.js` and `time_picker.js`): Alt+ArrowDown, F4 or Space on a
  date or time input, or Enter or Space on its "Show date picker" / "Show time picker" button, opens it; open, it takes
  every key. The calendar's arrows move the day by a day or a week, Page Up / Page Down by a month (the month kept
  within min's and max's, then the same day or the nearest valid one; with a min from 1970-01-02 on they do nothing,
  as Chrome compares a month with it), Home / End to the month's first and last day, always to the nearest valid day
  that way: within min and max and on the input's `step` (`step="7"` with a Monday min moves Monday to Monday; the
  step base is min, else the `value` attribute), each move putting the day into the input (`input`); Enter closes
  it (`change` when the value changed), Escape puts the first day back, then closes it. In a language written right to
  left (the browser's, such as `he` or `ar`, as Blink's `isLocaleRTL`; the input's `lang` and `dir` don't count, as `LangAttributeAwareFormControlUI` is off), ArrowLeft
  moves forward a day and ArrowRight back, in every calendar (the time columns' arrows aren't swapped). NVDA says
  "table", "Monday, January 15, 2024", "selected", "row 3", "column 2" (Intl's long date, "current date" on today),
  then only the row or column that changed ("column 3" after ArrowRight), as its focus speech does with table cell
  coordinates on: Chromium finds the calendar's rows and cells through the generic containers between them
  (`AXTableInfo`), so it gives NVDA their row and column numbers, and the weekday labels, which have no role, are no
  column headers. The column is medium confidence; the row low, as it is the row element's place among the six rows
  Blink's `ListView` shows from the month's first, which a scroll animation or rows added out of order could change.
  A new popup is a new table, so its first cell says both again. VoiceOver's words stay as they were, without the
  place. Tab goes from the grid to the calendar's Clear and Today buttons (inside the grid, in DOM order; Today is
  disabled, and skipped, when today is outside min / max). Tab past Today (or a datetime-local's last column) and Shift+Tab from the grid would wrap to the header's buttons, which aren't simulated, so they do nothing, except in the month picker, which wraps round its grid, Clear and Today; NVDA and VoiceOver say "Clear", "button".
  Enter or Space on Clear empties the input (`input`) and closes it (`change`); on Today it puts today's date in
  (`input`, the selection unchanged when today isn't on the step) and closes it (`change`; Blink waits 100 ms). The
  calendar's keys leave a focused button alone; Escape still reverts, then closes. The time picker's columns (Hours, Minutes,
  Seconds when the step isn't a whole minute or the value has them, Milliseconds when the step or value has them, AM/PM in a 12-hour language, the input's own) are list boxes of two-digit options, built from the step and the input's min as Blink's `granularityForColumn` does (step="900" gives 15, 30, 45, 00 in Minutes; a step that is a whole multiple of the column gives one cell), opening on the column of the input's focused field (the first word of its name, as Chrome passes its index): ArrowUp /
  ArrowDown move in a column, round its values, Home / End to its ends, ArrowLeft / ArrowRight to the next column, each
  move putting the time in; NVDA says "Hours", "list", "09", "9 of 12".
- **The month, week and `datetime-local` pickers** (Blink's `month_picker.js`, `calendar_picker.js` and
  `datetimelocal_picker.js`): opened the same way (Alt+ArrowDown, F4 or Space on the input; Enter or Space on its
  "Show month picker" / "Show week picker" / "Show local date and time picker" button), each move key putting
  the value into the input (`input` when it changes; even an unmoved key fills an empty input); Enter commits it
  (`change` when the value changed), Escape puts the first value back, then closes it. The month picker is a grid
  of months: ArrowLeft / ArrowRight move a month, ArrowUp / ArrowDown four (a row), Page Up / Page Down a year,
  Home / End to January / December (of the year before / after from there), always to the nearest valid month (within
  min and max, on the step) that way; NVDA says "table", "January 2024", "selected" (Blink's medium month format,
  Intl's long month and year; no row or column: its rows, three for each year Blink's list shows, aren't
  simulated). The week picker is the calendar selecting whole weeks: every arrow moves a week, Page Up / Page Down
  the month (the week at the same place among its Mondays; with a min, nothing, as for a date), Home / End to the
  week of the month's first / last day, each to the nearest valid week; NVDA says "table", "Week 03, 2024, starting
  on Monday, January 15, 2024", "selected", "row 3", "column 1" (Chrome's week description, the Monday as Blink's
  `Day.format`; the week number cell is each row's first, so after that only "row 4"). The month and week pickers'
  Today buttons are "This month" and "This week" (disabled when this month isn't valid, or this week is outside min
  / max); the month picker's buttons are beside its grid, so Shift+Tab back says "table" again, and its move keys on
  a button still put the month into the input. The `datetime-local` picker is the calendar (its days as a date's) and
  the time columns (as a time's), the value the date, "T", the time; it opens on the time column of the input's
  focused field, else the grid, and Tab / Shift+Tab go from the grid to Clear, Today, then each column (Shift+Tab
  from Hours to Today enters the grid again: "table", "Today", "button"). Its Today puts today's date in with the
  columns' time (`input`) and stays open (Blink's `setSelectionAndCommit` returns early for it); Space on Clear
  empties the input and closes it, but Enter there commits the date and time, as Blink's own Enter handler closes the
  popup before the button's click (low confidence); Home / End on a button put the value in. The header's buttons
  (month switcher, previous and next month), before the grid, aren't simulated: Shift+Tab from the grid does
  nothing.
- **The colour chooser** (`session/colorchooser.go`): activating an `<input type="color">` (Enter or Space in focus
  mode, a click) opens the Windows "Color" dialog, held in the JavaScript dialogs' gate like the file chooser: keys and
  `type` go to it, any other page action fails. NVDA says "Color", "dialog", "OK", "button". OK, Cancel and the Red:,
  Green: and Blue: fields (0 to 255, the input's colour) are simulated, Tab and Shift+Tab going round them; tabbing
  into a field selects its number ("Red:", "edit", "selected 255"), and typing is echoed as in a page's field. Enter, or
  OK, gives the input the fields' colour (a number over 255 is 255, anything else 0), firing `input` and `change`;
  Escape, Alt+F4 or Cancel leaves it as it was. Closing it NVDA speaks the page's focus again, then the new value. NVDA+T says
  "Color". Its colour boxes, matrix and Hue:, Sat: and Lum: fields aren't simulated. VoiceOver reads it as Chrome's
  colour panel on a Mac: Chrome opens AppKit's shared colour panel and makes it key
  (`[[NSColorPanel sharedColorPanel] makeKeyAndOrderFront:nil]`, `components/remote_cocoa/app_shim/color_panel_bridge.mm`), a
  window (`NSAccessibilityWindowRole`, "window") titled "Colors". The model (the gate, the controls, the keys, the
  colour applied) is shared with NVDA's: VoiceOver says the panel's title and role, and the shared controls in their
  Windows words (the panel's own wheel, sliders and swatches aren't simulated). As it opens VoiceOver says "Colors",
  "window", then "OK", "button" and the button's hint, which now ends "inside of a window", not "inside of a dialog" (with `VoiceOverDialogTextOff`, OK alone); Tab and Shift+Tab are spoken in its focus wording, a field as
  "Red:", "255", "edit text" and its hint (VoiceOver's focus wording has no word for the selected number, as for the
  Open dialog's File name); typing, Backspace and the caret keys are echoed as in `prompt()`'s field. VO+ArrowRight /
  VO+ArrowLeft go over the title ("Colors") and the controls, focus following onto a control (a field's number
  selected), and VO+Space presses the button the cursor is on (OK chooses the colour, Cancel leaves it). Closing the
  dialog, VoiceOver speaks the page's focus again ("Paint", "number sign ff0000", "color well"), then the new value
  ("number sign ff8000"). Low-medium confidence for VoiceOver's "Colors" and "window": AppKit's title and role
  descriptions are the source, and Apple prints no transcript; NVDA's speech and keys don't change. That is the
  default, for both readers. **A preset's `VoiceOverMacColorPanel`** (off by default; `session.Opts.MacColorPanel`,
  `session/colorpanel.go`) opens a model of the Mac panel instead, as Chrome on a Mac does it
  (`color_panel_bridge.mm`: the panel seeded with the input's colour, `setShowsAlpha:NO`, `setTarget:`,
  `setAction:@selector(didChooseColor:)`, `makeKeyAndOrderFront:`). It is a window titled "Colors" with no OK and no
  Cancel. VoiceOver says "Colors", "window", then the focused "Red", "255", "slider" and its hint. Its controls are
  AppKit's RGB Sliders mode: the Red, Green and Blue sliders (0 to 255) and the "Hex Color #" field (six upper-case
  hex digits, its text selected as Tab reaches it). The mode, the names, their order and the first focus on Red are
  low confidence: they are AppKit UI strings, and Apple prints no transcript. Tab and Shift+Tab go round them. On a
  slider, ArrowRight / ArrowUp raise it by 1 and ArrowLeft / ArrowDown lower it, both readers saying the new value
  ("254"). In the field, typing is echoed as in `prompt()`'s field, and Return, or focus leaving it, applies six hex
  digits (anything else is put back). Each change gives the input its colour at once and fires `input`, the panel
  staying open, as every `didChooseColor:` sends `DidChooseColorInColorPanel`. Command+W or Escape (low confidence)
  closes the panel, which ends the chooser (`windowWillClose:`, `DidCloseColorPanel`) and fires `change` once if the
  colour changed. VoiceOver then speaks the page's focus again ("Paint", "number sign 00ff80", "color well"), with no
  separate value change, since the value changed while the panel was the key window. VO+ArrowRight / VO+ArrowLeft go
  over the title and the controls, and VO+Space on a control focuses it. NVDA+T says "Colors". The panel's wheel, other
  modes, eyedropper and swatches aren't simulated. **Page actions:** the panel is non-modal on a Mac, but it is the key
  window, so the page gets no keys while it is open (keys and `type` go to the panel). A click, double click or
  mouse press on the page makes the browser window key, which closes the panel (`windowDidResignKey:`): the session
  closes it first (`change` if the colour changed, the page's focus spoken again), then performs the click. Any
  other page action (scroll, hover, fill, script, navigation, tabs, gestures) fails until the panel is closed. The
  agent's prompt describes the panel when the option is on. NVDA, which has no Mac version, hears the same panel
  and page in its own unchanged wording ("Colors", "dialog", "Red", "slider", "255"; the field as "Hex Color number",
  "edit"), as with `VoiceOverMacSelectKeys`. Off, both readers get the Windows dialog above, unchanged.

The wording is NVDA's own focus speech (medium confidence); the names come from Chromium's and Blink's source (the
suggestion rows' names, the picker labels and the day format: medium-high); the field coming back after the
suggestions close being spoken as a focus change is low confidence, as are the Color dialog's strings (Windows UI
text, in neither source). A new `preset.FocusedElement` field, `NVDAPopup`, carries the highlighted row as NVDA's
focus. **VoiceOver hears the popups too:** on a Mac the suggestions are Chrome's own Views popup and the date and
time, month, week and `datetime-local` pickers Blink's page popups, as on Windows, and Chrome makes the highlighted row the platform focus there as well
(TetraLogical has VoiceOver with Chrome arrowing through a `datalist`'s suggestions). `VoiceOverFocus` takes
`NVDAPopup`, so VoiceOver speaks each new row as focus speech, from the same row data as NVDA: entering the
suggestions "list box", "3 items", then "Apple", "selected", "1 of 3", and each later row "Banana Yellow", "selected",
"2 of 3"; a calendar day "table" then "Monday, January 15, 2024", "selected" ("current date" on today); a time column
"Hours", "list box", "12 items", "09", "selected", "9 of 12". A row has no hint, and a calendar or time move is no
longer heard as the field's value changing. Closing a popup, VoiceOver speaks the field again with its new value (its
containers not entered again), then its hint after the pause. Low confidence for this wording: no recording of
VoiceOver in these popups was found (the table is in `preset/announce.go`'s `voPopupRow`). The colour input's chooser
is the simulated Windows Color dialog for VoiceOver too (see above), not macOS's colour panel, unless a preset's
`VoiceOverMacColorPanel` opens the Mac's Colors panel instead (see above). The native
`<select>` menu isn't simulated for a Mac (see [`NativeSelectMenus`](#options)): on a Mac ArrowUp, ArrowDown and Space on a closed `<select>`
open Chrome's macOS menu and leave the value as it is, which changes only when an option is chosen there; by default
the simulation changes the value on the arrow keys, as Chrome on Windows does, and VoiceOver hears that change (for
a Small / Medium / Large `<select>` on Medium, "Large"), so its speech for a `<select>` driven by the arrow keys
isn't what a Mac user hears. A preset's `VoiceOverMacSelectKeys` (off by default; `session.Opts.MacSelectKeys`) gives
a closed `<select>` Chrome's macOS keys instead (`select_type.cc`, `LayoutThemeMac::PopsMenuByArrowKeys` true and
`PopsMenuByReturnKey` false): ArrowUp, ArrowDown, Space, F4 and Alt+ArrowUp / ArrowDown open the menu as Space does,
VoiceOver saying "menu", "3 items", "Medium", "checkmark", and the value, with its input and change events, changes
only when an option is chosen there (ArrowDown, ArrowDown, Enter). ArrowLeft / ArrowRight, Home / End and PageUp /
PageDown leave a closed `<select>` alone and scroll as on any element that doesn't take them, Enter doesn't open it
but submits its form implicitly (a click on the form's first enabled submit button), and type-ahead letters
still pick an option. The open menu is unchanged, and the agent's prompt says the mode is on. It is the page's
behaviour, so NVDA, which has no Mac version, then hears the page behave as on a Mac, in its unchanged words; off,
nothing changes for either reader. Firefox is left alone. So is a customizable `<select>` (computed `appearance:
base-select` on the select and on its `::picker(select)`, Chrome 135 on), in either mode: Chrome never shows a
macOS menu for it but its in-page `::picker(select)` popover, which Chromium's own keys open (the arrow keys,
Space, F4, Alt+arrows, a click) and which moves focus to the selected option, so VoiceOver reads Chromium's tree,
the combo box and then the focused option ("Green, selected, 2 of 3"), not "menu", "checkmark" or "Closing menu"
(see [`NativeSelectMenus`](#options)).

In beeps speech mode a report beeps once, a spelling too; in on-demand mode it speaks.

**VoiceOver's report commands.** VoiceOver's keys are written with its own modifier, `VO+` (Control+Option on a Mac),
parsed apart from NVDA's `NVDA+` / `Insert+`. A VO key is VoiceOver's alone: it reaches neither the page nor NVDA
(it doesn't cut NVDA's speech off, and NVDA's last speech, clipboard reports and repeat counts are as they were), and
what VoiceOver says goes in its feed only. VoiceOver is on whatever NVDA's mode (see NVDA's mode): a VO
key works in browse mode and sleep mode too. Fn plus a number key stands in for the function key (`VO+Fn+3` for `VO+Fn+F3`); without Fn, F2 …
F7 are the Mac's media keys and no VoiceOver command. Fn with ArrowLeft / ArrowRight / ArrowUp / ArrowDown is Home /
End / PageUp / PageDown, as on every Mac keyboard, so Apple's spellings for keyboards without those keys ("VO-Fn-Left
Arrow" for VO-Home, "VO-Shift-Fn-Right Arrow" for VO-Shift-End, "VO-Command-Fn-Left Arrow" for VO-Command-Home) do
what the keys written out do: `VO+Shift+Fn+ArrowDown` reads the next paragraph, `VO+Command+Fn+ArrowDown` the next
sentence, keyboard help (VO+K) names the key as written ("Control-Option-Fn-Left Arrow") with the command it stands
for, and repeats count across both spellings. Apple's text commands page lists the Fn forms of Home and End with Shift
swapped (VO-Fn-Left Arrow for VO-Shift-Home); the physical keys and the navigation page are followed instead. Only VO
keys, and the keys VoiceOver's menus and Quick Nav take, are rewritten: NVDA and the page get any other key as it was.
From Apple's VoiceOver guide (navigation and general commands):
- **VO+Z** repeats VoiceOver's last spoken phrase: its last utterance (a focus change's whole announcement, a live
  region's text), not NVDA's.
- **VO+Shift+C** copies the last spoken phrase to the clipboard, its parts joined by ", " ("Agree, checked,
  checkbox"), the clipboard NVDA+C reads. Apple documents no spoken confirmation, so VoiceOver says nothing.
- **VO+Fn+F3** (the item in the VoiceOver cursor, see "VoiceOver's keys and the VoiceOver cursor") and **VO+Fn+F4**
  (the item with keyboard focus) describe that item as it is now, its state included, in full as `preset.Announce`
  words it from nothing, without the containers it is in ("Agree", "checked", "checkbox"). The VoiceOver cursor
  follows keyboard focus (its default), so the two are the same until VoiceOver's own keys move it. With nothing
  there, it is the web area: "<title>", "web content".
- **VO+Fn+F4 twice** (the same key again, with no other action or key between, counted apart from NVDA's repeats): where
  the insertion point is in the focused text item, in Apple's words
  ([cpvokys03](https://support.apple.com/guide/voiceover/cpvokys03/mac): "In text, you hear the location of the
  insertion point relative to the top-left corner of the text item in which the insertion point is located"):
  "Insertion point is 1 inch right, 0.39 inches down from top-left corner of edit text" (Apple's example: "Insertion
  point is two inches right, five inches down from top-left corner of edit text"). The distances are the caret's
  offset from the top left of the item's box, in the "Speak size and position in" unit (`Preset.VoiceOverSizeUnits`,
  inches by default; singular for 1): the caret's rectangle is a collapsed Range's in an editable element, a mirror's
  of the field's box and text in an `<input>` or `<textarea>`, less its scroll offset. The last words are the item's
  role as VoiceOver speaks it ("edit text", "text entry area", "search text field", "secure edit text"). In anything
  else, the item is described again.
- **VO+Fn+F5** describes the item under the mouse pointer as VO+Fn+F3 describes the cursor's ("Settings", "heading
  level 1"; nothing there but the page: "<title>", "web content"). Twice (VO-Fn-F5-F5) it says the pointer's x and y
  on the screen, from its top left, a third time (VO-Fn-F5-F5-F5) in the window, in Announcements' "Speak size and
  position in" unit (`Preset.VoiceOverSizeUnits`; inches by default): "x 2 inches, y 5 inches" ("x 120 points, y 340
  points" in points). The window's chrome is taken as above the page (a headless
  window has none, so both are the page's); page zoom isn't counted. Apple doesn't document the words: low
  confidence, kept in `voWords`. A fourth press describes the item again.
- **VO+Fn+Command+F3** ("Hear the dimensions of the current item and the section of the screen where it's located",
  [cpvokys03](https://support.apple.com/guide/voiceover/cpvokys03/mac)) says the width and height of the VoiceOver
  cursor's item, its box in the "Speak size and position in" unit (inches by default), then the ninth of the screen
  the part of it on the screen is centred in ("not on the screen" when none is): "width 3 inches, height 1 inch",
  "top left of the screen" ("center of the screen" in the middle; "width 200 points, height 40 points" in points).
  Twice (VO-Fn-Command-F3-F3, "Hear the position of the current item and whether anything overlaps it") it says its
  box's top left on the screen as VO+Fn+F5-F5 words the pointer's, "x 2 inches, y 5 inches", then "nothing overlaps it", or "overlapped by" and the name of each other item (up to three, not one it
  is in or holds, nor one inside an item already listed: a dialog counts once, not with each item in it) whose box covers part of it and is painted above it (not one drawn beneath it; a
  click-through `pointer-events: none` overlay counts, and so does one below the fold: the order is the page's own
  paint order from a DOM snapshot, which the page's
  MutationObservers can't see). Apple doesn't document the words: low confidence, kept in `voWords`.
- **VO+Fn+F3 in a text field VoiceOver interacts with** (VO+Shift+ArrowDown; Apple's text commands,
  [cpvokys06](https://support.apple.com/guide/voiceover/cpvokys06/mac): "Reads the current word and character in the
  VoiceOver cursor") says the word at VoiceOver's own position in the text (the one VO+arrows read last, else the first)
  and its character there ("cd", "c"). Twice ("Reads the total number of lines and the number of visible lines in a
  document") it says the text's lines as laid out and how many the field shows: "3 lines", "2 visible" (low confidence
  on the words). Off a text field, VO+Fn+F3 describes the item as above.
- **VO+Fn+F2** summarises the window: its title, which Chrome on a Mac gives without " - Google Chrome"
  (`Browser::GetWindowTitleForCurrentTab` adds no application name on Mac), or the page's address when it has no title.
  Twice (VO-Fn-F2-F2, "Open the Window Chooser to access open windows and system dialogs",
  [cpvokys03](https://support.apple.com/guide/voiceover/cpvokys03/mac)) it opens the **Window Chooser** ("Window
  Chooser", then the selected window): the simulated Chrome window, one, by that title. It filters, moves and closes as
  the Hot Spot Chooser does; Return (or Space) keeps the window, the active one already, saying nothing.
- **VO+Fn+F1** ("Hear a summary of open apps") says the one app the simulation has and its windows: "Google Chrome", "1
  window". Twice (VO-Fn-F1-F1, "Open the Application Chooser") it opens the **Application Chooser** ("Application
  Chooser", "Google Chrome"), which works as the Window Chooser does.
- **VO+Fn+Command+F2** ("Hear the dimensions of the current window and the section of the screen where it's located")
  says the browser window's width and height in the "Speak size and position in" unit and the ninth of the screen its
  centre is in, worded as VO+Fn+Command+F3 words an item's: "width 18 inches, height 10 inches", "center of the
  screen". Twice (VO-Fn-Command-F2-F2, "Hear the position of the current window and whether anything overlaps it")
  its top left on the screen, worded as VO+Fn+F5-F5 words the pointer's, "x 0 inches, y 0 inches", then "nothing overlaps it" (the simulation has no other window).
- **VO+Shift+Fn+F2** (bring the VoiceOver cursor's window to the front) and **VO+Shift+Z** (save the last spoken phrase
  and the crash log to a file on the desktop) say nothing: the window is in front already, and there is no desktop; the
  result says so. So does **VO+Command+Escape** ("Close the current window or the selected desktop in Mission Control",
  [cpvokys07](https://support.apple.com/guide/voiceover/cpvokys07/mac)): it would close Chrome's only window, ending
  the session, which isn't simulated. Its cursor stays and the key reaches neither the page nor NVDA; keyboard help
  names it "Control-Option-Command-Escape" and the Commands menu lists it under Interaction. Escape alone keeps its
  meaning. Apple's window and object keys (cpvokys07) are handled the same way: **VO+~** ("Resize a window",
  VO-Tilde, also written `VO+Shift+Backquote` or VO+Shift+`), **VO+`** ("Move a window", VO-Accent, "also called
  Grave Accent"; `VO+Backquote` too), **VO+Command+~** ("Resize an object") and **VO+Command+`** ("Move an object").
  VoiceOver says nothing, its cursor stays, the key reaches neither the page nor NVDA, it cuts VoiceOver's speech off
  and drops a waiting hint, and the result says resizing or moving Chrome's window or an object by VoiceOver isn't
  simulated. Keyboard help names them "Control-Option-Tilde", "Control-Option-Grave Accent" and so on, and the
  Commands menu lists them under Interaction.
- **VO+M** ("Move to the menu bar") moves VoiceOver to Chrome's Mac menu bar (`session/vomenubar.go`; Apple's
  [Use menus](https://support.apple.com/guide/voiceover/vo27974/mac)), on the Apple menu: VoiceOver says "menu bar",
  "Apple", "menu bar item". The menus are Chrome's (`main_menu_builder.mm`), after the Apple menu: Chrome, File, Edit,
  View, History, Bookmarks, Profiles, Tab, Window and Help, their items the English `IDS_*_MAC` titles with their key
  equivalents (`accelerators_cocoa.mm`), in one table (`macMenuBarItems`). ArrowLeft / ArrowRight move across the
  menus, wrapping, each said as its title and "menu bar item"; ArrowDown or VO+Space opens one, saying its first item
  as the context menu's are said, with its key equivalent as VoiceOver reads it and "submenu" for an item that opens
  one ("New Tab", "Command-T", "menu item"; "Find", "menu item", "submenu"). ArrowUp / ArrowDown move through the
  enabled items, wrapping (Back and Forward with no page to go to, Reopen Closed Tab with no closed tab and Stop are
  dimmed and skipped; the Edit items are all enabled, as Chrome leaves them with the page focused, so the menu opens on
  Undo, and a command with nothing to act on says nothing changed); letters
  typed close together, or in one `type` action, select the first enabled item starting
  with them; ArrowRight, Return, Space or VO+Space on an item with a submenu opens it (Edit's Find, Spelling and
  Grammar, Substitutions, Transformations, Speech; View's Developer), ArrowLeft or Escape closes it; ArrowRight /
  ArrowLeft on another item open the next / previous menu, saying its title and first item. Escape closes a menu,
  VoiceOver back on its title in the bar; Escape there leaves the bar, saying nothing more. Return, Space or VO+Space
  chooses an item, the bar closing: New Tab, Reopen Closed Tab and History's recently closed tabs (by address),
  Open Location… (the address bar, as Command+L), Close Tab, Print… (Chrome's print preview, as Command+P), Find… /
  Find Next / Find Previous, Reload This Page,
  Home, Back, Forward, Select Next Tab and Select Previous Tab run Chrome's commands as their keys do. The Edit menu's
  Undo (Command-Z), Redo (Shift-Command-Z), Cut (Command-X), Copy (Command-C), Paste (Command-V), Paste and Match
  Style (Shift-Command-V), Delete and Select All (Command-A) run Chrome's `undo:`, `redo:`, `cut:`, `copy:`, `paste:`,
  `pasteAndMatchStyle:`, `delete:` and `selectAll:` on the page's focus, as the context menu's items do: the page gets
  its `cut` and `paste` events and can cancel them, Delete deletes the field's selection (medium confidence: Chrome's
  `IDC_CONTENT_CONTEXT_DELETE`, AppKit's `delete:`), Select All outside a field selects the page's text, focus stays
  where it was, and VoiceOver echoes the field's change as after the keys (the pasted text, the cut, deleted or undone
  text as "When deleting text" has it; Copy says nothing). The result says what happened ("Chrome's menu bar: chose
  Edit > Paste, which inserted …"). The other items
  aren't simulated, and the result says what Chrome (or macOS, for the Apple menu) would do. VO+M again right after
  VO+M is VO-M-M (the status menus, below); later it goes back to the Apple menu. Every key goes to the bar, reaching
  neither NVDA nor the page; NVDA hears only what a chosen command does. Left out: separators, the Option-key
  alternates, the items a feature, a device or AppKit adds (Start Dictation…, Emoji & Symbols, the window list, Help's
  Search field), History's recently visited pages and the bookmarks. VoiceOver's words ("menu bar", "menu bar item",
  "submenu", "Apple", "Command-T"), the Apple and Profiles menus' items and the "Settings…" title AppKit gives
  "Preferences…" are low confidence (`chromeUIWords`).
- **The keys that leave the browser**: VO+D (the Dock), VO+Shift+D (the desktop), VO-M-M (the menu bar's status
  menus), VO+O (Notification Center), VO+Shift+O (Control Center), VO+Shift+J (an input method or autocorrection
  panel), VO+Command+Backslash (the parent folder; not on a tree item or a treegrid row or cell, where it jumps to the
  parent row, next item), VO+Fn+F8 (VoiceOver Utility),
  VO+Fn+Command+F8 (the VoiceOver Tutorial) and VO+Question Mark (`VO+?` or `VO+Shift+Slash`, the VoiceOver User
  Guide). VoiceOver says nothing, its cursor stays, and the result says the key leaves the browser and isn't simulated.
  Keyboard help and the Commands menu give each Apple's description.
- **The parent row in an outline (VO+Command+Backslash)**: Apple's
  [tables page](https://support.apple.com/guide/voiceover/mchlp2723/mac): "In an outline view, to jump to the parent
  level of the current cell, press VO-Command-Backslash." Chromium gives VoiceOver a tree as an outline, its tree items
  as outline rows (`AXRow`, `AXOutlineRow`) and a treegrid's rows with their disclosure level (`aria-level` − 1);
  "the first parent that is a treeitem" is a comment in `accessibilityDisclosedByRow`
  (`ax_platform_node_cocoa.mm`), which returns `nil`, so Chrome gives VoiceOver no disclosing row, and `kTreeGrid` maps to
  `NSAccessibilityTableRole`, so a treegrid is a table to VoiceOver, not an outline. That VoiceOver jumps at all in
  Chrome, a treegrid especially (inferred from the disclosure level), is inferred, not documented: low confidence, as
  the result text says. With the VoiceOver cursor
  on, or inside, a tree item or a treegrid row or cell, the key moves the cursor to the parent row: a tree item's
  nearest ancestor tree item (`role="group"` nesting or `aria-owns`), else the nearest row before it with a lower
  `aria-level` (a flat tree's or a treegrid's). It is read as the cursor reads an item: a focusable row takes focus and
  focus speech says it (heard by both readers, as any focus change), otherwise VoiceOver says it, and it is scrolled
  into view. On a top-level row VoiceOver plays `(sound: boundary)` and the cursor stays (low confidence: Apple
  documents nothing for it). Anywhere else the key leaves the browser, as above. NumPad Commander's Shift+7 ("Move to
  parent row") does the same. Keyboard help (VO+K) and the Commands menu's Interaction category give Apple's "Jump to
  the parent level of the current cell" on such a row, "Jump back to a parent folder" elsewhere. The key reaches
  neither the page nor NVDA, whose own handling doesn't change.
- **VoiceOver's User command set** (`Preset.VoiceOverCommands`, `session.SetVoiceOverCommands`; Apple's
  [Customize key commands and trackpad gestures](https://support.apple.com/guide/voiceover/vo14096/mac): VoiceOver
  Utility > Commands > "Command set" is "Built-in: Use the default VoiceOver commands" or "User: Use your custom
  VoiceOver commands"). nil is Built-in. Each assignment names a command by its description in the Commands menu
  (`preset.VoiceOverCommandNames`: "Open the VoiceOver rotor", or a find target, "Find the next heading", "Find the
  next button", "Find the next heading level 2"; "Toggle announcements for web region", "Toggle Web Navigation DOM or
  Group", "Drop Marked Item", "Move to Next Section" / "Move to Previous Section" and "Fast forward during Read All" /
  "Rewind during Read All", which have no key, can get one: see the Web commands below)
  and gives it one input of the Command Assignments browser's four kinds. The descriptions a command had before
  the Commands menu took Apple's current words still name it (`preset.VoiceOverCommandAliases`: "Open the rotor",
  "Move to next item", "Read the link address", "Create a web spot", …): such a set still validates and runs the same
  commands. Apple's hot spot commands name no number ("Jump to a hot spot"): that name runs hot spot 1's, and the
  earlier "Jump to hot spot 3" (likewise "Set or remove hot spot 3", "Hear a description of hot spot 3", "Toggle
  watching hot spot 3 for changes") names one number's. Two keys sharing a description ("Navigate without
  automatically interacting with a group on a webpage", VO+Shift+ArrowRight and VO+Shift+ArrowLeft; "Read webpage
  statistics", VO+Shift+I and VO+Shift+|) run the first's; their earlier names ("Move to previous item without
  interacting with groups") name each:
  - `key` ("Listen for key"): a VO key, `VO+Shift+Y`. Pressed (or with the VO lock), it runs its command instead of
    what the key did by default; a key written pressed twice (`VO+H+H`) stays built-in.
  - `optionKey` ("Option Key"): `Option+J` (Alt+ and Opt+ are Option too; Shift, Command and Fn may join).
    **VO+Shift+K** ("Turn the option to control VoiceOver with Option keys on or off", Apple's general commands)
    turns Option-key commands on or off for the session, saying "Option key commands on" / "Option key commands off"
    (Apple prints no words for it: low confidence, kept in `voWords`). While on, an assigned Option key runs its
    command and reaches neither the page nor NVDA; an unassigned one, and every Option key while off, reaches them
    as before. VO+Shift+K used to be one of the keys that leave the browser.
    VoiceOver Utility's Commands category sets the same from a preset
    ([vo2681](https://support.apple.com/guide/voiceover/control-your-mac-with-keyboard-commands-vo2681/mac): "click
    the Commands category, then select Option Key next to 'Also control VoiceOver with'"):
    `Preset.VoiceOverOptionKeyCommands` (`session.SetVoiceOverOptionKeyCommands`) starts the session with Option-key
    commands on, VO+Shift+K still turning them off and on. "Which option key" (`Preset.VoiceOverWhichOptionKey`,
    `session.SetVoiceOverWhichOptionKey`) picks the side: "right" (the default, "" too; Apple: "By default, use the
    right Option key"), "left" or "either". While Option-key commands are on, an assigned command runs only for
    the side it picks. The other side's Option keys reach the page and NVDA as typed keys, as with the commands
    off, so Left Option+E still types under "right". Apple doesn't say what that key does; on a Mac it keeps its
    Option meaning, so this is inferred (medium confidence). Keys name a side with `RightOption+J` (`RightOpt+`,
    `OptionRight+`) or `AltRight+J` (`RightAlt+`), sent as CDP `code` AltRight, `location` 2, and `LeftOption+J`
    or `AltLeft+J` (code AltLeft, location 1). A bare `Option+J` or `Alt+J` is the left key, as Playwright presses
    it: on a Mac keyboard a plain Option press doesn't say which side it is, and the left key is the one every
    keyboard has. So under the default "right", an `optionKey` assignment written `Option+J` is pressed as
    `RightOption+J`; the assignment's key names no side, and "Which option key" decides. The Command key names
    its side likewise, for fast searching's key (`Preset.VoiceOverFastSearchKey`): `RightCommand+L` (`RightCmd+`,
    `CommandRight+`) or `MetaRight+l` (`RightMeta+`) is the right key, sent as code MetaRight, location 2, and a
    bare `Meta+l` or `Command+L`, as `LeftCommand+L` and `MetaLeft+l`, the left (code MetaLeft, location 1,
    Playwright's Meta); Chrome's shortcuts take either, and NVDA hears either as the Windows key. The same category's
    `Preset.VoiceOverNumPadCommander` (`session.SetVoiceOverNumPadCommander`; "select NumPad next to 'Also
    control VoiceOver with'") and `Preset.VoiceOverTrackpadCommander` (`session.SetVoiceOverTrackpadCommander`,
    needs `voGesture`) start the session with NumPad Commander or Trackpad Commander on; VO+Clear and the VO
    two-finger rotations still turn them off and on. Apple states no default for the three switches, and each
    is off, as before. The agent's prompt says which are on and which Option key is VoiceOver's. They aren't in
    Activities, whose categories Apple lists without Commands. NVDA is unchanged: it still hears every Option key
    VoiceOver doesn't take (with NumPad Commander on, the keypad's keys are VoiceOver's, as after VO+Clear), its
    gestures don't name a side, and its own gestures (`NVDASettings.Gestures`) are separate.
  - `quickNav` ("Quick Nav"): see User Quick Nav keys under Quick Nav above.
  - `trackpad` ("Trackpad"): a modifier (`Command`, `Option`, `Shift` or `Control`) and a gesture,
    `Command+flickRight`, made by the `voGesture` action with that `modifier` while Trackpad Commander is on. The
    standard gestures can't be changed: a gesture with no modifier, or the VO rotations, is refused.

  A command runs as its built-in key does where the VoiceOver cursor is, with that key's words and sounds; the
  result names the input and the command. Keyboard help (VO+K) says a user's VO key's command (and an Option key's
  while Option-key commands are on), and the Commands menu (VO+H+H) lists the user's VO keys and Option-key commands
  under their commands' categories (a find target under Find), a built-in VO key a user's replaces left out.
  `preset.Validate` refuses an unknown command, input, key or gesture, a standard gesture reassigned and an input
  given twice. NVDA is unchanged: VO keys and Quick Nav keys never reach it, and its own gestures are
  `NVDASettings.Gestures` (its Input Gestures dialog), separate from these.
- **VoiceOver's Activities** (`Preset.VoiceOverActivities`, `session.SetVoiceOverActivities`,
  `session/voactivity.go`; Apple's [Activities category](https://support.apple.com/guide/voiceover/activities-category-cpvouactivities/mac):
  "Select the checkbox for the settings (such as Verbosity or Voices) you want to include in the activity", "Apps and
  Websites: Choose apps and websites to associate with an activity"). Each `preset.VoiceOverActivity` has a `Name`,
  its `Websites` (an origin, `https://example.com`, matches every page of it; a URL with a path or query, a prefix,
  the pages whose URL starts with it) and the settings it includes, each the plain field it names, left out when zero
  (`""` or nil): Verbosity > Text (`Punctuation`, which may name a custom group, `TypingEcho`, `Capitals`,
  `Deleting`, `Links`, `TextAttributes`, `RepeatedPunctuation`, `RepeatedSpaces`, `Indentation`, `MovingCursor`,
  `Misspelled`, `Numbers`), Speech (`SpeechVerbosity`, and `ControlVerbosity`, the per-control "Additional options":
  with any entry it is the whole list while the activity is in force, a control it leaves out at Default), Hints
  (`Hints`, `HelpTags`, `CustomActions`, `MoreContent`, `PhoneticCharacters`), Announcements (`ModifierKeys`, `CapsLock`,
  `TableRowHeader`, `DialogText`, `StatusChanges`, `ProgressChanges`, `RowChanges`, `SizeUnits`, `SpeakUnderMouse`;
  the booleans named for the option being on, as `Hints` is), Voices'
  `DetectLanguages` and Web > Navigation (`NavigateBy`, `NavigateImages`, `WebAnnouncements`, `RowColumnNumbers`,
  `GroupTableItems`, `AlwaysAllowKeyboardNav`), and Hot Spots (`HotSpots`: when true, the activity has its own hot
  spots). Apple says the Verbosity category can be included but doesn't list its contents setting by setting, so
  carrying every Announcements option and the per-control verbosity is medium confidence.
  - Hot Spots: Apple's [10.9 appendix](https://help.apple.com/voiceover/info/guide/10.9/English.lproj/_1199.html)
    lists "Verbosity, Voices, and Hot Spots" among an activity's settings and prints nothing more, so this is low
    confidence. With `HotSpots: true`, while the activity is in force (by its website, or chosen with VO+X), every hot
    spot key uses the activity's own hot spots, kept per tab and URL as the session's are: VO+Shift+number,
    VO+number, VO+Command+number, VO+Command+Shift+number, the Hot Spot Chooser (VO+Shift+X), VO+} / VO+{ and
    dropping a marked item on a hot spot. Once it stops being in force the session's own hot spots are back. Hot
    spots set under the activity are kept for the session, so they are back when it is in force again. A watched hot
    spot of the set not in force isn't announced: on a switch the page stops watching the old set's items and
    watches the new set's. What VoiceOver says is unchanged. Nil or false keeps the session's hot spots.
  - While the active tab's top document is on an activity's website (the first activity matching; checked as a page
    loads, the page navigates or the tab changes), the settings it includes apply over the session's own, and
    VoiceOver says the activity's name ("If you switch to or open an app or website that you associated an activity
    with, VoiceOver identifies the activity (if verbosity is set to Medium or High)",
    [Use VoiceOver activities](https://support.apple.com/guide/voiceover/use-voiceover-activities-vo35752/mac)): on a
    page load before the page's title and "web content" (Apple gives no order: low confidence), and not when the
    speech verbosity in force after the switch is Low (so an activity setting `SpeechVerbosity: low` itself isn't
    named; low confidence). Leaving the site gives the settings back, saying nothing (Apple describes switching to an
    activity alone); so does the same activity staying in force, a VO+X choice still in force, or
    `session.SetVoiceOverActivities`. NVDA hears none of it. A setting it leaves out stays the session's, as changed meanwhile (by
    the Verbosity rotor too). `session.VoiceOverActivity` names the one in force.
  - **VO+X** ("Open the Activity Chooser", Apple's [interaction commands](https://support.apple.com/guide/voiceover/cpvokys07/mac))
    opens a menu like the Hot Spot Chooser: "Default" (VoiceOver's own settings) and the activities, the one in force
    selected; "Activity Chooser" and the selected one are said. Enter or Space uses the selected one, saying its name,
    until the page changes (another URL, or a reload), when the site's own is used again.
  - **VO+X+X** ("Switch to the previous activity"): X again with the chooser open, or `VO+X+X` written as one key,
    goes back to the activity in force before the current one, saying its name, until the page changes.
  - Apple prints no words for the chooser or a switch: "Activity Chooser", "Default" and the name are low
    confidence (`voWords`). Keyboard help and the Commands menu (Interaction) give Apple's descriptions; the agent's
    prompt says which activity is in force on which sites. `preset.Validate` refuses an empty, padded, duplicate or
    "Default" name, a website that isn't an http(s) or file URL with a host or is given twice, an activity including
    no setting, and an unknown setting. NVDA is unchanged: its configuration profiles (`session/profiles.go`,
    `NVDASettings.Profiles`) are separate, and VO keys never reach it.
- **The screen curtain and VoiceOver's visuals** (Apple's [general commands](https://support.apple.com/guide/voiceover/cpvokys01/mac);
  `session/vovisual.go`): VO+Shift+Fn+F11 ("Turn the screen curtain on or off") toggles VoiceOver's screen curtain
  for the session, and again turns it off, as does VoiceOver going off (NVDA leaving focus mode; [vo2726](https://support.apple.com/guide/voiceover/vo2726/mac)); the
  three-finger triple-tap of Trackpad Commander toggles the same curtain. The result says it is now on or off and has
  no audible effect; the page is untouched. VO+Fn+Command+F11 (hide or show the VoiceOver cursor and the caption or
  braille panels), VO+Fn+Command+F10 / VO+Shift+Fn+F10 (hide or show / resize or move the caption panel),
  VO+Fn+Command+F9 / VO+Shift+Fn+F9 (the braille panel's) and VO+Fn+F10 (tile visuals) change only what is shown on
  the screen, and the result says so. VO+Clear (`VO+NumLock` too, the Clear key's code on a Mac keypad) turns
  NumPad Commander on or off (see NumPad Commander above). VO+Y turns Braille Keyboard Input on or off (see Braille
  Keyboard Input above). Fn with a number key stands
  in for F9 and F10 (`VO+Fn+0` is VO+Fn+F10); F11 is written `F11`. Apple prints no words VoiceOver speaks for the
  others, so it says nothing (low confidence); each cuts its speech off, drops a waiting hint and reaches neither the
  page nor NVDA. Keyboard help and the Commands menu (under General) give each Apple's description. NVDA's own screen
  curtain (NVDA+Control+Escape) is separate and unchanged.
- Keys pressed twice can be written as one key, Apple's way, as `VO+H+H` is: `VO+Fn+F2+F2`, `VO+Fn+F1+F1`,
  `VO+Fn+Command+F2+F2`, `VO+Fn+Command+F3+F3`, `VO+Fn+F4+F4`, `VO+Fn+F5+F5`, `VO+Fn+F5+F5+F5`, `VO+M+M` (the
  doubles and the triple the table lists). Apple prints none of the words VoiceOver speaks for the window and app commands: the
  counts, the choosers' names and the window's size and place are low confidence, kept in `voWords`.
- **VO+Fn+F7** reads the date and time, in macOS's long format: "Sunday, December 6, 2026 at 3:45 PM". Twice and three
  times (VO-Fn-F7-F7, VO-Fn-F7-F7-F7) it reads the Mac's battery and network status: the simulation has neither, so
  VoiceOver says nothing and the result says so.
- **VO+Slash** ("Create a custom label", [cpvokys07](https://support.apple.com/guide/voiceover/cpvokys07/mac);
  [vo27942](https://support.apple.com/guide/voiceover/vo27942/mac)) opens a label field for the element or link in the
  VoiceOver cursor (`session/volabel.go`): VoiceOver says "Label" (low confidence: Apple prints no words for the
  dialog, `voWords`). Typed keys and `type` actions go into it, Return saves the label, Escape cancels; VO keys stay
  VoiceOver's. VO+F, a VO key that moves the VoiceOver cursor off the item, or one that opens a menu or keyboard help
  (VO+H+H included) closes the field unsaved, and the result says so ("VoiceOver's custom label field closed,
  unsaved."). While the label exists VoiceOver says it in place of the element's accessible name: focus speech, the
  VoiceOver cursor, VO+Fn+F3, the rotor and the Item Chooser (an unnamed icon button labelled "Close" is "Close",
  "button"). Labels are kept per tab and URL (its fragment aside), by the element's backendDOMNodeId, as hot spots are,
  for the session: an element the page replaces loses its label, as Apple says a moved one may. VO+Slash on a labelled
  element renames it; saving an empty field removes the label (Apple documents neither: low confidence). "You can't
  create labels for toolbars or groups": on one, no field opens, nothing is said, and the result says so. The page,
  the DOM and NVDA's speech are untouched.
- **VO+Tab** makes VoiceOver ignore the next key: a VO key then reaches the page as the keys it is, Control+Alt with
  it ("Control+Alt+z"); any other key goes on as ever.

**VoiceOver's help and command menus** (`session/vohelp.go`; Apple's
[general commands](https://support.apple.com/guide/voiceover/cpvokys01/mac)). Apple lists these commands but not what
VoiceOver says for them, so the words below (the menus' names and contents, the key names, the toggles) are low
confidence; the commands' descriptions follow Apple's command tables (navigation, interaction, finding, web, general),
kept in one table (`voCommandTable`), medium to low confidence.
- **VO+K** starts keyboard help ("keyboard help on"), as NVDA's input help does for NVDA: each key (and each character of
  a `type` action) says its name the way Apple writes keys ("Control-Option-Right Arrow", "Tab"), and a VO key also the
  description of its command ("Move the VoiceOver cursor to the right", "Find the next heading"; a key written pressed
  twice or three times, `VO+Fn+F2+F2`, `VO+W+W+W`, that press's: "Control-Option-Fn-F2-F2", "Open the Window Chooser
  to access open windows and system dialogs"; "Control-Option-W-W-W", "Spell the word at the cursor phonetically"),
  without doing it. With VoiceOver's cursor on a table cell, VO+C and VO+C+C are described as Apple's interaction
  table describes them there ("Read the column header in a table", "Read the contents of a table column from the
  location of the VoiceOver cursor to the bottom of the column"), elsewhere as the character's ("Read the current
  character", "Read the character at the cursor phonetically"); VO+R, VO+R+R, VO+Shift+T and VO+Shift+T+T, which do
  nothing off a table, are always described as the table's. Escape leaves it ("keyboard help off").
- **VO+H** opens the VoiceOver Help menu ("Help"), its six items (set and order low confidence; Apple's [VoiceOver Help
  menu](https://support.apple.com/guide/voiceover/mchlp2687/mac) page lists none): Online Help, Commands (Apple's "Commands Help"),
  Keyboard Help, Sounds Help, Quick Start Tutorial and Getting Started Guide. Online Help, Quick Start Tutorial (as
  VO+Fn+Command+F8) and Getting Started Guide (as VO+?) take VoiceOver out of the browser, which isn't simulated:
  nothing is said, the cursor stays and the result says so. Commands runs VO+H+H, Keyboard Help VO+K. **Sounds Help** is
  a submenu (Return, Space or ArrowRight opens it, saying "Sounds Help", its item count and the first item; ArrowLeft goes back,
  Escape or Fn+Tab closes the menu): one item for each sound VoiceOver plays here, its name and what it marks ("Boundary:
  there is no more content in that direction"; not found, blank area, boundary, wrap, interact, stop interacting, secure
  character, alert, rotor click, then the Play Tone tones for links, capitals, deletions, attributes, misspellings,
  spaces, indentation, progress, status and rows, the page loading tone and Quick Nav on / off), and Return or Space
  plays the selected sound ("(sound: boundary)") and closes the menu. Apple publishes neither the sounds' list nor its
  wording: low confidence. NVDA is unchanged. VO+H again (VO-H-H; `VO+H+H` as one key)
  opens the **Commands menu** ("Commands"): every simulated VO command, under Apple's categories General, Orientation
  (Apple's [orientation commands](https://support.apple.com/guide/voiceover/cpvokys03/mac), in its order: VO+Fn+F1 and
  F1-F1, VO+Fn+F2 and F2-F2, VO+Fn+Command+F2 and F2-F2, VO+Fn+F3, VO+Fn+Command+F3 and F3-F3, VO+Fn+F4 and F4-F4, VO+Fn+F5, F5-F5 and F5-F5-F5, VO+Fn+F6, VO+A,
  VO+Shift+W, VO+Z, VO+Shift+C, VO+Shift+Z; VO+Fn+F7 stays under General), Navigation, Interaction, Text (the keys a
  control VoiceOver interacts with takes), Find and Web (ArrowRight / ArrowLeft change category, saying it), each item
  its description and key ("Move the VoiceOver cursor to the right, Control-Option-Right Arrow"; a key pressed twice
  "Open the Window Chooser to access open windows and system dialogs, Control-Option-Fn-F2-F2", which Return runs as
  its second press). The commands Apple binds no key to, "Toggle announcements for web region" and "Toggle Web
  Navigation DOM or Group" (Web), are listed by their descriptions alone, which Return runs; keyboard help describes
  them on the key a User command set gives them.
  The descriptions are Apple's current ones, each under the category of Apple's table that lists it: Navigation
  ([cpvokys04](https://support.apple.com/guide/voiceover/cpvokys04/mac)) has "Open the VoiceOver rotor", "Move to the
  top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary" and
  its VO+End, VO+Shift+Home and VO+Shift+End rows, VO+Command+Home / End, "Jump to a linked item (for example, …)",
  the hot spot commands ("Set or remove a hot spot", "Jump to a hot spot", "Hear a description of a hot spot",
  "Toggles watching a hot spot for changes") and the window spots you create (VO+Command+Shift+} / { "Create a
  window spot" / "Remove a window spot", VO+Command+] / [ "Move to the next window spot (only spots you created)" /
  "…previous…"; the web spots below, until now under Web). Interaction (cpvokys07) has "Double-click the mouse"
  (VO+Shift+Space+Space), VO+Shift+ArrowLeft / ArrowRight "Navigate without automatically interacting with a group on
  a webpage", the table commands (VO+R "Read the row header in a table", VO+R+R, VO+C "Read the column header in a
  table", VO+C+C, VO+Shift+T "Read row and column numbers in a table", VO+Shift+T+T "Read the number of columns and
  rows (the dimensions) in a table") and the window and object keys. Text (cpvokys06) has "Spell the word at the
  cursor alphabetically" (VO+W+W), "…phonetically" (VO+W+W+W), "Read the character at the cursor phonetically"
  (VO+C+C) and "Read the total number of lines and the number of visible lines" (VO+Fn+F3+F3). General has "Read the
  battery status of your Mac" (VO+Fn+F7+F7) and "Read the network status of your Mac" (VO+Fn+F7+F7+F7), both saying nothing. Web
  ([vo27972](https://support.apple.com/guide/voiceover/vo27972/mac)) has VO+B "Read from the beginning of a webpage to
  the current location", VO+A "Read from the current location on a webpage to the end of the page", VO+Shift+U "Read
  a link address (URL)", VO+Shift+I and VO+Shift+| "Read webpage statistics", VO+Command+= "Turn the grouping of items
  within a table on or off", VO+Command+Y / VO+Command+Shift+Y "Move to the next column" / "Move to the previous
  column" (until now under Navigation, whose table doesn't list them) and VO+Q "Turn single-key Quick Nav on or off",
  under General too, as Apple's two tables list it (a User command set naming it runs the General entry; keyboard
  help gives General's description).
  The keys that leave the browser are listed with Apple's descriptions too, under General and Navigation. While Quick
  Nav is on, a **Quick Nav** category follows General (Apple: "When Quick Nav is on, the Quick Nav arrow-key and
  single-key commands are included in the Commands menu"): with arrow-key Quick Nav the arrows, in Apple's words
  where it gives them ("Perform the default action on the item in the VoiceOver cursor, Down Arrow-Up Arrow", "Go to
  the previous category, Left Arrow-Up Arrow"), with single-key Quick Nav each letter and heading level, next and
  previous, worded as the find commands ("Find the next heading, H", "Find the previous heading, Shift-H"); Return
  runs one as its key does; a User command set's Quick Nav keys replace or join these. Off, the category is absent; its name and items' words are low confidence. Keyboard help
  describes the Quick Nav keys the same way while Quick Nav is on.
- **VO+Shift+F** opens the **Find Commands menu** ("Find Commands"): the VO+Command+letter find commands, next and
  previous ("Find the next heading, Control-Option-Command-H").
- **VO+N** opens the **Notifications menu** ("Notifications"): the banners of web notifications still on the screen
  and their alerts not yet closed (Apple: it "lists notifications that are currently displayed on the screen"), then VoiceOver's recent live region
  and ariaNotify announcements (the last 20 VoiceOver spoke), each newest first; Return reads one again
  (low confidence on its contents).
- The menus work as the rotor's do: ArrowUp / ArrowDown move, typing filters, Backspace shows all again, Return (or
  Space) runs the selected item as its key would (Return on "Find the next heading" jumps as VO+Command+H does), Escape
  or Fn+Tab closes.
- **VO+Semicolon** (or `VO+;`) locks the VO modifier ("VO lock on"): every key (a `type` action's characters too) is
  taken as VO and that key, so ArrowRight is VO+ArrowRight. VO+Semicolon (or Semicolon alone) unlocks it ("VO lock
  off").
- **VO+Command+Shift+ArrowLeft / ArrowRight** and **VO+Command+Shift+ArrowUp / ArrowDown** are the speech settings in
  the rotor (Apple's [Change the VoiceOver voice](https://support.apple.com/guide/voiceover/unac009/mac) and the
  macOS 10.13 [changed commands](https://support.apple.com/bn-in/guide/voiceover/new-and-changed-voiceover-commands-cpvokysdelta/8/mac/10.13):
  "Cycle through speech settings (such as voice, rate, or pitch) in the rotor", "Increase or decrease the current
  speech setting (such as voice, rate, or pitch) in the rotor"). The settings are Voice, Rate, Pitch, Volume and
  Intonation, in that order, round; the percentages start at 50. Left / Right say the setting and its value ("Rate 50
  percent"): the first press says the setting adjusted last (Rate before any; Apple: "If the last adjustment you made
  was to pitch, that's the first setting you hear"), the next ones, with no other key or action between (the keys
  held), move to the next / previous setting. Up / Down change the setting by 10, within 0 to 100, and say the new
  value ("60 percent"); at a limit VoiceOver plays "(sound: boundary)" and says nothing. Voice has one voice,
  "Samantha", so Up / Down there play the boundary sound. The settings are VoiceOver's alone, for the session, and
  change nothing else: the feed is text, with no voice, rate, pitch or volume, and the result says so. NVDA's synth
  settings ring (NVDA+Control+arrows) is apart, and NVDA says nothing. Low confidence: the order, the step, the
  voice's name and the silence at a limit. VO+Command+arrows without Shift stay the web rotor's.
- While a menu is open, keyboard help or the VO lock is on, keys go to VoiceOver: they reach neither the page nor NVDA
  (NVDA+ keys stay NVDA's), and they cut VoiceOver's speech off and drop a waiting hint as VO keys do, in every NVDA
  mode, browse mode included. NVDA's input help (NVDA+1) and feed are unchanged.

Any other VO key isn't simulated: nothing happens, and the result says so. Without the screen readers (not announcing),
a VO key reaches the page as Control+Alt with it.

**NVDA's speech mode.** How NVDA speaks isn't a mode: it applies in all of them, as NVDA's `speech.SpeechMode` does.
NVDA+S (a key, with the `press` action) cycles it in NVDA's order, as its `script_speechMode` does: `off`, `beeps`,
`talk` (the default), `on-demand`, saying "Speech mode on-demand" and so on in talk mode as it switches; browse, focus
or review mode stays as it was. `off` records nothing from NVDA; `beeps` records one `(beep)` instead of each utterance,
NVDA's speak calls (a focus change is one per ancestor focus enters, as NVDA's `focusEntered` events, plus one for the
element and one for its active descendant; a line, a quick navigation jump or a message is one);
`on-demand` records NVDA only for the commands that report something (`speakOnDemand` in NVDA's source: say all, the
report commands, the review cursor's current line, word and character, its say all and formatting, the current navigator object), and everything
while input help is on (`speech.speak`'s `isInputHelpActive`: what it says, and a focus change or live region that comes meanwhile). It changes only NVDA: VoiceOver, a
separate screen reader, goes on talking, and NVDA's browse / focus mode sounds play in any speech mode.
Say all moves the cursor only as each chunk's speech starts (a `CallbackCommand` at its start, `say-all:lineReached`,
which also asks for the next chunk), so where the speech mode drops say all's speech (`speech.speak` returns before the
synthesizer) it moves nothing and stalls: in `off` and `beeps`, NVDA+Down arrow (browse mode, a focused field, a rich
text editor), Numpad plus (the review cursor) and NVDA+Control+Alt+arrows (a table) leave the cursor, review cursor or
caret where it was; `beeps` records one `(beep)`, for the first chunks `speakWithoutPauses` speaks, `off` nothing, and
the result says NVDA read nothing and didn't move. Say all then waits until the next key stops it (a skim reading key
resumes it, stalling again). With `AutoSayAllOnPageLoad`, a page that loads isn't read in `off`, `beeps` or
`on-demand` (its say all isn't started from a script, `startedFromScript`): the title and the say all are dropped (one
`(beep)` each in `beeps`), and the cursor stays where the load put it (the top, the focused element, or where it was
left). In `on-demand`, a say all started from a key reads as in `talk`.
`session.NVDASpeechMode` reads it, `State.NVDASpeechMode` carries it each turn, and while it isn't `talk`,
`DescribeAnnouncement` reminds the agent first (`NVDA's speech mode is "on-demand" (NVDA+S changes it): …`).
`Preset.NVDASpeechModes` limits the modes NVDA+S cycles through, as NVDA's `excludedSpeechModes` setting does (nil:
all of them; it must include `talk`), and `Run` passes it to the session (`session.SetNVDASpeechModes`). `Blind()`
cycles between `talk` and `on-demand` only: `off` and `beeps` leave a blind user nothing to hear.

**NVDA's synth settings ring** (`synthSettingsRing`; laptop NVDA+Shift+Control with the same keys): the settings of
NVDA's default synthesizer on Windows 10 and 11, OneCore, that are in the ring: Voice, Rate, Rate boost, Pitch,
Volume, starting on Rate. NVDA+Control+ArrowRight / ArrowLeft move to the next / previous one, NVDA+Control+ArrowUp /
ArrowDown change it by its step (5), NVDA+Control+Page Up / Page Down by 20, each saying "<setting> <value>" ("Rate
55", "Rate boost on", "Voice Microsoft David - English (United States)"). The numbers start at 50, within 0 to 100,
and the voices are OneCore's English (United States) ones. Nothing else changes: the transcript has no rate, pitch
or voice. The voice picks which voice speech dictionary applies (see NVDA's speech dictionaries). They are the
synthesizer's settings, the ones the Speech panel's Voice, Rate, Rate boost, Pitch and Volume show and change (at once,
Cancel putting them back; see NVDA's settings dialog), so a change in either is in the other; NVDA+Control+C and
NVDA+Control+R save and revert them, each configuration profile its own (see NVDA's configuration profiles). With the No speech synthesizer (the Select Synthesizer dialog, NVDA+Control+S) the
ring has no settings: each key changes nothing and says "No settings", which No speech doesn't speak; back on Windows
OneCore voices, OneCore's values are as they were and the ring starts on Rate.

**NVDA's saved configuration** (`script_saveConfiguration`, `script_revertConfiguration`): NVDA keeps a saved copy of
its configuration: its settings (`NVDASettings`), keyboard layout, the speech modes NVDA+S cycles through, the
synthesizer (`speech.synth`, which the Select Synthesizer dialog switches) and the synth settings ring's values (with
OneCore's Natural pause after punctuation), the audio ducking mode and sound split state NVDA+Shift+D and NVDA+Alt+S cycle, and the screen
curtain's `enabled` (its `warnOnLoad` and `playToggleSounds` are `NVDASettings`' `ScreenCurtainWarnOnLoad` and
`ScreenCurtainPlayToggleSounds`; see the screen curtain, under Keys; a reset turns off a curtain it doesn't have
enabled). It starts
as the preset's, as `Run` and `Loop` set them (`session.SetNVDASettings`, `SetNVDAKeyboardLayout`,
`SetNVDASpeechModes`). In every mode, and in NVDA's message windows, its own dialogs and a JavaScript dialog:
- **NVDA+Control+C** saves the current configuration into it: "Configuration saved".
- **NVDA+Control+R** puts the saved configuration back: "Configuration applied". Pressed three times
  (`getLastScriptRepeatCount() == 2`), it puts back NVDA's factory defaults (`preset.NVDADefaults()`, the desktop
  layout, every speech mode in the cycle, OneCore and the ring's defaults) instead: "Configuration restored to factory defaults".
  The saved copy stays as it was. The second press, and the fourth and later ones, do nothing.
- Either reset restarts speech, as NVDA's `core.resetConfiguration` does, so the speech mode goes back to talk and the
  ring back to Rate before the message is spoken.
- The NVDA menu's (NVDA+N) Save configuration and Revert to saved configuration do as NVDA+Control+C and NVDA+Control+R;
  its Reset configuration to factory defaults resets and then offers to undo it (see the NVDA menu, under Keys).
- NVDA's settings dialog applies its changes without saving them, as NVDA's does, so NVDA+Control+R undoes them too.
  The Speech panel's driver settings apply as they change, and NVDA+Control+C pressed with the dialog open saves them
  (`pre_configSave`), so its Cancel then keeps them.
- NVDA's language stays as it was: its factory default, "Windows", is the machine's language.
- NVDA's speech dictionaries' entries are its `.dic` files, not `nvda.ini`: they are neither saved nor reverted, and
  factory defaults keep them. Which dictionaries are used (`speech.speechDictionaries`) is saved and reverted, factory
  defaults using both the default and the voice's.
- NVDA's user symbol pronunciations (`NVDASettings.UserSymbols`) are its `symbols-<locale>.dic` files, which the
  symbol pronunciation dialog's OK writes at once: NVDA+Control+C doesn't save them, NVDA+Control+R doesn't revert them,
  and factory defaults keep them (`core.resetConfiguration` only reloads `characterProcessing`, which reads the file as
  it is).
- With configuration profiles (`NVDASettings.Profiles`), NVDA+Control+C saves the normal configuration and each
  profile's changes to its own file; NVDA+Control+R (factory defaults too) deactivates every profile and drops their
  unsaved changes (`config.conf.reset`), the profiles and their triggers staying: see NVDA's configuration profiles.

**NVDA's configuration profiles** (`config.conf`'s profile stack, `gui/configProfiles.py`), from
`NVDASettings.Profiles`; VoiceOver doesn't read them and is unchanged:
- **The stack:** the normal configuration at the bottom, the active profiles over it; a setting is the topmost active
  profile's that overrides it, else the normal configuration's. A profile activated by hand stays on top (one at a
  time); a triggered one goes under it, else on top. The profile on top is the one being edited: a key that changes a
  setting (NVDA+2 to NVDA+7, NVDA+P, NVDA+U, …) or the settings dialog's OK writes the change into it, only where the
  value differs (`AggregatedSection.__setitem__`), and the settings dialog's title names it ("NVDA Settings: Speech
  (Reading)") except on the panels of NVDA's base-only sections (General, Magnifier, …). `session.NVDASettings` are the
  effective settings. The speech section isn't base-only: the synthesizer (`speech.synth`) and OneCore's settings (the
  synth settings ring's voice, rate, rate boost, pitch and volume, and natural pause after punctuation) are a profile's
  too. NVDA+Control+arrows, the Speech panel and the Select Synthesizer dialog write them into the profile being edited,
  where the value differs, and a profile activated or deactivated (by hand, `"app:chrome"`, `"sayAll"`) switches to
  the synthesizer and voice the stack has (`handlePostConfigProfileSwitch`), the ring staying on its setting: the voice
  dictionary applied follows the voice, and a profile set to No speech silences NVDA while it is active (a `"sayAll"`
  one: say all stalls, silent, and the key that stops it finds the profile gone).
- **Triggers:** `"app:chrome"` is entered as the preset sets the settings, Chrome having the focus, and again as focus
  comes back to the page from NVDA's own windows, which suspend triggers while they have the focus (a profile active
  as one opened stays so). `"sayAll"` is entered as say all starts (NVDA+Down arrow, Numpad plus, the table say all
  keys, say all in a field and on a recognition result, `AutoSayAllOnPageLoad`) and exited as it stops, so the reading
  is in its settings and the keys after it aren't. **toggleConfigProfileTriggers** (unbound; see `Gestures`) disables
  the triggers, taking the triggered profiles off ("Configuration profile triggers disabled"), and enables them again
  ("Configuration profile triggers enabled"); enabling applies none by itself.
- **The Configuration Profiles dialog** (NVDA+Control+P, or the NVDA menu's Configuration profiles...), a window of
  NVDA's own like the settings dialog (global commands work in it; the profile stays as it opened): titled
  "Configuration Profiles", focus on its unnamed profile list, "(normal configuration)" then the profiles' names
  (sorted ignoring case), each with its states ("Reading (editing, manual)", "Web (triggered)"), the edited one
  selected. The arrows, Home and End choose, F2 renames and Delete deletes. The Applications key, Shift+Applications
  and Shift+F10 pop up its context menu (`onContextMenu`): "New" and "Triggers...", then, on a profile (not the normal
  configuration), "Manual activate" (or "Manual deactivate" for one activated by hand, with no letter), "Rename" and
  "Delete". NVDA says "context menu" as it opens, then its items with their letters; the arrows move (wrapping), Enter
  or an item's letter chooses one, doing what its button does, and Escape closes it, back on the list. The Profile
  Triggers dialog's list has none. Then
  Manual activate / Manual deactivate (the default button: Enter on the list), &New, &Rename, &Delete, &Triggers...,
  the "Temporarily d&isable all triggers" check box and Close (Escape and Alt+F4 too), which disables or enables the triggers as
  the check box says and goes back to the page. Rename, Delete and Manual activate are disabled on the normal
  configuration.
  - **New** opens "New Profile": "Profile name:", "Use this profile for:" (Manual activation, "Current application
    (chrome)", Say all; a trigger fills in the name while it holds the last one's), OK and Cancel. A trigger another
    profile has asks first ("Warning", Yes / No); an empty name says "You must choose a name for this profile.", one
    that exists (ignoring case) "That profile already exists. Please choose a different name." ("Error" boxes). For
    manual activation and say all, "Manual Activation" asks whether to activate it now (Yes closes the dialogs with it
    active by hand); for the current application both dialogs close and the trigger enters back on the page.
  - **Rename** opens "Rename Profile" ("New name:"; "A profile cannot have an empty name.", or the exists error);
    **Delete** asks "Confirm Deletion" ("The profile {name} will be permanently deleted. This action cannot be
    undone.", OK / Cancel, Cancel the default); **Triggers...** opens "Profile Triggers": the triggers list, the
    "Profile" choice of the selected trigger's profile ("(normal configuration)" for none) and Close.
  - Opening it while it is open says so; opening it alongside another of NVDA's windows isn't simulated. A created,
    renamed or deleted profile, and the triggers, are written at once, as NVDA does; a profile's settings only by
    NVDA+Control+C.

**NVDA's speech dictionaries** (`speechDictHandler`): before its builtin dictionary, NVDA runs every utterance through
its user speech dictionaries, in this order: the temporary one, the voice's, then the default one
(`speechDictHandler.processText` over `definitions._speechDictDefinitions`). Their entries are `NVDASettings`'
`TemporaryDictionary`, `VoiceDictionaries` (by voice, one of `preset.NVDAOneCoreVoices`: the synth settings ring's voice
picks the one applied, as NVDA loads `oneCore-<voice>.dic` for it; with the No speech synthesizer, which has no voice
setting, its voice dictionary is `silence.dic`, which the Voice dictionary dialog then edits under the key `"silence"`)
and `DefaultDictionary`, all empty by default.
- **Which apply:** the temporary dictionary is mandatory, so always applied; the voice's and the default one only while
  `UseVoiceDictionary` and `UseDefaultDictionary` are on (the Speech panel's "Speech dictionaries" check list,
  `speech.speechDictionaries`, both by default).
- **Everywhere NVDA speaks:** as `speech.speak` puts each string through `processText`, they reach all of NVDA's speech:
  browse and focus mode, say all, review, typing echo, input help, its own messages and spelled characters, in every
  speech mode NVDA speaks in. VoiceOver's speech is unchanged: its pronunciations are `Preset.VoiceOverPronunciations`.
- **An entry** (`preset.NVDASpeechDictEntry`, NVDA's `SpeechDictEntry`) has a pattern, a replacement, a comment, case
  sensitive (off, NVDA's entry dialog's default, matches ignoring case) and one of NVDA's seven types, each entry applied
  in order to what the one before left. Each type's pattern is as `SpeechDictEntry.__post_init__` builds it:
  - Anywhere (0): the pattern as it is.
  - Regular expression (1): the pattern itself; its replacement is `re.sub`'s template (`\1`, `\g<name>`, `\g<0>`,
    `\n`; a group that didn't match is empty).
  - Whole word (2): `\bpattern\b`.
  - Part of word (3): `(?<=\w)pattern|pattern(?=\w)`, after or before a word character.
  - Start of word (4): `\bpattern(?=\w)`, at a word's start, a word character after it.
  - End of word (5): `(?<=\w)pattern\b`, at a word's end, a word character before it.
  - Unix shell-style wildcards (6): `fnmatch.translate`'s, its end anchor removed (`*`, `?`, `[…]`, `[!…]`).

  The pattern is escaped in all but types 1 and 6, and other types' replacements are literal (NVDA escapes their
  backslashes). The patterns run on `regexp2`, which reads Python's syntax for all but a few constructs (numbered
  backreferences are renumbered to match Python's). Known differences: `\Z` and a lazy pattern that could match empty or
  non-empty at the same spot.
- **The regular expression engines:** NVDA compiles each entry with one of two engines
  (`speechDictHandler.types._selectRegexEngine`): the word types (2 to 5) always with the `regex` module in its VERSION1
  mode; regular expressions (1) with Python's `re` while `NVDASettings.SpeechDictsUseModernRegex`
  (`featureFlag.speechDictsUseModernRegex`, a BoolFlag: `""`/`DEFAULT`, `DISABLED` or `ENABLED`; Default behaves as
  Disabled) isn't Enabled, with `regex` VERSION1 when it is; Unix shell-style wildcards (6) always with `re`. As
  `regexp2`'s own `\w` is .NET's (letters, Mn, Nd, Pc), `\w`, `\W`, `\b` and `\B` (outside a character class, and `\w`,
  `\W` inside one) are rewritten to the engine's word characters, `\b` and `\B` as lookarounds: for `re`, letters, Nd, Nl,
  No ("²", "Ⅻ") and `_`, no marks; for `regex` VERSION1, Alphabetic, every mark (Mn, Mc, Me), Nd, Pc and Join_Control.
  So a `\w+` → "X" regular expression turns "אָב" into "XָX" by default and into "X" with the flag Enabled, and a whole
  word "रा" doesn't match in "राम" (its ा, U+093E, is a spacing mark, a word character to VERSION1). Validation and the
  entry dialog's OK compile with the flag's engine too. Only those four escapes get `regex` behaviour: the rest of the
  pattern is still `regexp2`'s, so VERSION1-only syntax differs, with the flag Enabled and in the word types: nested
  sets and set operations (`[[a-z]--[aeiou]]`, `[\w&&\d]`), the property forms `regexp2` lacks (`\p{Script=Hebrew}`,
  `\p{Alphabetic}`, which the dialog's OK and validation refuse though NVDA accepts them), and the full case folding
  VERSION1 turns on with ignore-case ("ß" matching "SS"). NVDA picks the engine once, when an entry is created or
  loaded, and doesn't recompile the loaded dictionaries when the flag changes (only entries added or edited afterwards,
  and the rest after the voice dictionary reloads or NVDA restarts); here the flag is read at every utterance, so a
  change applies at once.
- **Validation** refuses what NVDA's entry dialog does: an empty pattern ("A pattern is required."), a regular expression
  that doesn't compile, a replacement whose group references the pattern hasn't; and an unknown type or voice.
- **The dictionary dialogs** (`gui/speechDict.py`): the NVDA menu's Preferences > Speech dictionaries > Default
  dictionary..., Voice dictionary... and Temporary dictionary..., and the scripts `activateDefaultDictionaryDialog`,
  `activateVoiceDictionaryDialog` and `activateTemporaryDictionaryDialog` ("Shows the NVDA default dictionary dialog",
  …; `Gestures` binds them; "Action unavailable while a dialog requires a response" while a modal message box waits)
  open NVDA's dictionary dialog, a window of its own (keys go to it, not the page; VoiceOver hears none of it), on
  the preset's entries as they are now. Opening one already open goes back to it; one alongside another of NVDA's
  windows isn't simulated, and says so.
  - **The dialog** is titled by the dictionary ("Default Dictionary", "Temporary dictionary", "Voice dictionary
    (oneCore-Microsoft David - English (United States).dic)" for the synth settings ring's voice). While it is open
    NVDA's speech dictionary processing is off (`globalVars.speechDictionaryProcessing`): no dictionary applies, the
    builtin one included, to anything NVDA says, until OK or Cancel. Focus starts on its "Dictionary entries" list
    ("Default Dictionary dialog Dictionary entries list Alt plus D"), an item read as NVDA reads a report list view's:
    its columns that aren't empty, "; " between them, headed while table headers are reported for columns ("Pattern:
    lol; Replacement: laughing; case: off; Type: Whole word 1 of 2"). The arrows, Home and End move the selection,
    Enter on an entry edits it, Delete removes it (focus going to the entry after it, not selected). The
    Applications key, Shift+Applications and Shift+F10 pop up its context menu (`onContextMenu`), "Edit" and
    "Remove", whether or not an entry is selected: "context menu" as it opens, then its items with their letters; the
    arrows move (wrapping), Enter or an item's letter chooses one, doing what its button does, and Escape closes it,
    back on the list. Then the "Add", "Edit", "Remove" and "Remove all" buttons (Alt+A, Alt+E, Alt+R press them),
    OK and Cancel. Edit does nothing without a selected entry; Remove all asks "Are you sure you want to remove all
    the entries in this dictionary?" ("Remove all", Yes and No, No focused). OK (Enter) replaces the dictionary's
    entries with the list when it changed, so the next utterance goes through them; Cancel (Escape or Alt+F4) drops it.
  - **The entry dialog** ("Add Dictionary Entry", "Edit Dictionary Entry"): the "Pattern", "Replacement" and
    "Comment" edits (focus on Pattern, its text not selected; Tab into an edit selects its text), "Case sensitive"
    (unchecked) and the "Type" radio box (Anywhere, Whole word, Part of word, Start of word, End of word, Regular
    expression, Unix shell-style wildcards; the arrows or a radio button's access key choose one), OK and Cancel. OK
    refuses what `preset.Validate` does, in a "Dictionary Entry Error" message box: "A pattern is required.",
    `Regular Expression error in the pattern field: "…".` and `Regular Expression error in the replacement field:
    "…".` (`regexp2`'s words for the error), focus going back to the field at fault. An added entry is the list's
    last, selected and focused.
  - NVDA's global commands that don't look at the page, NVDA+N, NVDA+Q, the report commands (NVDA+T says the
    dialog's title), input help and sleep work there as in NVDA's settings dialog. NVDA+Control+C and NVDA+Control+R
    don't touch the entries (see NVDA's saved configuration). VoiceOver's pronunciations stay
    `Preset.VoiceOverPronunciations`.

**NVDA's symbol level.** Everything NVDA says goes through its symbol processing, as NVDA's own
(`characterProcessing`, over its English `symbols.dic`) does, at its symbol level: `NVDASettings.SymbolLevel`, `some` by default. NVDA+P cycles the
level from there, in every mode, as its `script_cycleSpeechSymbolLevel` does: `most`, `all`, `none`, then `some` again ("Symbol
level most").
- **NVDA's builtin speech dictionary first:** as NVDA's `speech.processText` does, before the symbols it applies its
  mandatory `builtin.dic`, always on whatever the user's dictionaries: a space between a lowercase and a capital letter
  ("GitHub" is "Git Hub", "iPhone" "i Phone"), between an all-caps word and a capitalised one ("HTMLElement" is "HTML
  Element") and between a letter and a digit ("Step2" is "Step 2"; in input help "NVDA+f2" is "NVDA plus f 2").
  As its regular expressions have it (Python's `re`), the letters of the first two are ASCII `A-Z` / `a-z`, and the
  third takes any Unicode letter, a number that isn't a decimal digit or `_` before a decimal digit. The builtin dictionary doesn't change a spelled
  character, each its own item; the user's dictionaries apply to it as to any item.
- **At or below the level:** a symbol is spoken by its name. At `some`, "Q&A #1" is "Q and A number 1",
  "name@example.com" is "name at example dot com" and "50%" is "50 percent". Input help speaks a key's name (and the
  character it types) at `all` whatever the level, as NVDA's `_handleInputHelp` does: "NVDA+t" is "NVDA plus t", "," "comma".
- **Above the level:** a symbol is dropped, unless NVDA keeps it in the text, as for the synthesiser to pause on. A full
  stop ending a sentence, the colon ending a phrase, commas, brackets, dashes and a word's apostrophe are kept. So
  "Close (Esc)", "Saved." and "don't" are unchanged at `some`, and quotes are dropped.
- **NVDA's special cases** apply too: a decimal point, a negative number's minus ("minus 2" at every level) and runs of
  one symbol. Any run of two or more of one character symbol (CLDR's included) is matched after the complex symbols
  and before the multi-character and single ones; from "Count repeated symbols from"
  (`speech.symbolRepeatAnnounceThreshold`, `NVDASettings.SymbolRepeatAnnounceThreshold`, 4) on it is a count ("4
  star", kept or dropped below the symbol's level as before). A shorter run, or any with the setting at 0 (off), is
  each of its characters processed on its own, without the text around it (`_regexpRepl`): at `some` "Loading..." is
  "Loading dot dot dot", the lone dots being neither a sentence ending nor the `...` symbol (`all`, kept), and with the
  setting at 0 "****" is "star star star star". "Hello...." is still "multiple dots" at `all`, a complex symbol, tried
  first.
- **The user's symbol pronunciations first** (`NVDASettings.UserSymbols`, NVDA's `symbols-<locale>.dic` user files,
  empty by default): `SpeechSymbolProcessor` puts them ahead of the locale's `symbols.dic` and `cldr.dic` (and
  English's), field by field. An entry (`preset.NVDAUserSymbol`) names a symbol (a character, a longer text, or a
  complex symbol by its identifier, "! sentence ending") and sets any of its replacement, level (`none`, `some`,
  `most`, `all`, `char`) and preserve (`never`, `always`, `norep`, "only below symbol's level"); a field left `""`
  ("-" in the file) is the built-in one's. So `{Symbol: "#", Level: "none"}` has "#1" read "number 1" at every level,
  and `{Symbol: "@", Replacement: "at sign"}` reads "name@example.com" "name at sign example dot com" at `some`, "@"'s
  level. A symbol only the user has is new, level `all` and preserve `never` unless set: a character joins the ones
  whose runs are counted ("4 bullseye"), a longer one is matched before the built-in characters ("->" "arrow"); one
  without a replacement is dropped. They are by NVDA's code for the locale of the processor they change: `"en"` for
  NVDA's own English, another locale's (the first of its locales with symbols of its own, "de" for a "de_CH" without)
  for text NVDA reads with it; English's aren't a fallback for other locales. They apply to all of NVDA's speech
  (browse and focus mode, say all, review, typing echo, input help, its messages) and to a spelled or typed character
  ("@" spelled "at sign"), not to VoiceOver. Validation refuses an empty locale or symbol, a symbol twice in a locale,
  a tab or line break in a symbol (but as its first character) or a replacement, and an unknown level or preserve.
- **The symbol pronunciation dialog** (`SpeechSymbolsDialog`): the NVDA menu's Preferences > Punctuation/symbol
  pronunciation... and the script `activateSpeechSymbolsDialog` ("Shows the NVDA symbol pronunciation dialog";
  `Gestures` binds it; "Action unavailable while a dialog requires a response" while a modal message box waits) open
  it, a window of NVDA's own (keys go to it, not the page; VoiceOver hears none of it), on the symbols of the language
  NVDA speaks in. Opening it already open goes back to it; alongside another of NVDA's windows isn't simulated.
  - It is titled "Symbol Pronunciation (English)" (the language's description). Its "Filter by:" edit lists the
    symbols whose display name or replacement holds its text, ignoring case, the selected one kept selected when it
    still is listed. The "Symbols" list has every symbol the processor computed, complex ones first, then the user's,
    then `symbols.dic`'s and `cldr.dic`'s, an item read as NVDA reads a report list view's ("at ; Replacement: at;
    Level: some; Preserve: never 51 of 4773"; columns Symbol, Replacement, Level, Preserve). Focus starts on it, its
    first symbol selected; the arrows, Home and End move the selection, Delete removes a symbol the user added. The
    Applications key, Shift+Applications and Shift+F10 pop up its context menu (`onContextMenu`, NVDA 2027.2): one
    item, "Remove", on a symbol the user added, which removes it as the Remove button does ("context menu" as it
    opens, then "Remove m"; Enter or M chooses it, Escape closes it, back on the list); on a built-in symbol it is
    empty, and nothing pops up. Page Up and Page Down move by a page of ten symbols, stopping at either end, and typing
    selects the next symbol whose display name (the Symbol column) starts with the letters typed together, or with the
    same letter again (the list view's incremental search; it beeps with no match, as for "s" among English's built-in
    symbols); NVDA reads the symbol as for the arrows.
    In the "Change selected symbol" group, the "Replacement"
    edit and the "Level" (none, some, most, all, character) and "Send actual symbol to synthesizer" (never, always,
    only below symbol's level) combo boxes change the selected symbol; with nothing listed they are disabled. "Add"
    opens "Add Symbol" ("Symbol:" edit, OK, Cancel): a symbol listed already is refused (`Symbol "#" is already
    present.`, titled "Error", the symbol then selected); a new one is added last, selected, with no replacement yet.
    "Remove" (Alt+M) is enabled for a symbol the user added only.
  - OK (Enter) removes the removed symbols' entries and sets in each symbol's entry the fields that differ from what
    the processor computed (all of them for one added; a symbol left without a replacement is dropped), as
    `updateSymbol` does, and writes them at once: NVDA's next utterance goes through them. Cancel (Escape or Alt+F4) drops it
    all. NVDA's global commands that don't look at the page, NVDA+N, NVDA+Q, the report commands, input help and
    sleep work there as in its settings dialog.

- **Emoji and other characters by name:** under `symbols.dic`, NVDA's default `cldr` symbol dictionary
  ("Unicode Consortium data (including emoji)", `speech.symbolDictionaries`) names what the Unicode CLDR's
  annotations name, at every level, `none` included: "✅ Saved" is "check mark button Saved", an icon button
  "🔍" is "magnifying glass tilted left button", "👍🏽" is "thumbs up medium skin tone" and "🇩🇪"
  is "flag Germany". A sequence (a skin tone, a flag, a ZWJ sequence) is named as a whole, the longest first; a
  run of four or more of one emoji (by default) is "4 party popper". A symbol `symbols.dic` names keeps its own
  name and level ("✓" is "check", dropped at `none`). Spelling (moving by character, typed characters) names
  an emoji the same way, and a character a symbol names isn't spelled normalized ("ℹ" is "information", not
  "i"). The variation selector (U+FE0F) after an emoji, which CLDR's names leave out, stays in the text. The data
  is NVDA's English `cldr.dic` from its `nvda-cldr` submodule, Unicode CLDR data under the Unicode License, kept
  apart from the code in `session/cldr/` (its `README.md` says where it comes from). With `NVDASettings.CLDRSymbols`
  off (the dictionary left out), emoji are left as they are.

An item whose text this changes is NVDA's alone, beside VoiceOver's, which keeps the page's text.

**NVDA's language.** NVDA speaks English unless `Preset.NVDALocale` (or `session.SetNVDALocale`) gives it another of its
locales, as NVDA's language setting does. VoiceOver's language, `Preset.VoiceOverLocale`, is separate. A locale is loaded with
`nvdalocale.Load` from NVDA's own files for it: its message catalogue (`nvda.po`), symbols (`symbols.dic`), CLDR symbols
(`cldr.dic`, `Files.CLDR`) and character descriptions (`characterDescriptions.dic`). This library carries none of NVDA's text. NVDA's files are GPL-2, as NVDA is,
and [aclio-go-browser-nvda-locales](https://github.com/AgenticCLIOrchestra/aclio-go-browser-nvda-locales) has all 73 of
its locales, from one of its releases, but not `cldr.dic`: that is Unicode CLDR data, in the `locale/{code}/cldr.dic`
files of [nvda-cldr](https://github.com/nvaccess/nvda-cldr)'s `main-out` branch, which a caller passes as `CLDR` (a
locale without one names no emoji, English's included). A program that imports it takes on the GPL:

```go
import (
	nvdalocales "github.com/agenticcliorchestra/aclio-go-browser-nvda-locales"
	_ "github.com/agenticcliorchestra/aclio-go-browser-nvda-locales/locales/de"
	_ "github.com/agenticcliorchestra/aclio-go-browser-nvda-locales/locales/en"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

files := func(code string) nvdalocale.Files {
	l, _ := nvdalocales.Get(code)
	return nvdalocale.Files{Code: l.Code, Messages: l.Messages, Symbols: l.Symbols, CharacterDescriptions: l.CharacterDescriptions}
}
// The locale, then its language for a regional one ("de_CH", then "de"), English last, as NVDA falls back.
loc, err := nvdalocale.Load(files("de"), files("en"))
p.NVDALocale = loc
```

In a locale, NVDA follows that locale's files, as NVDA does:
- **Wording:** roles, states, landmarks, positions ("{number} of {total}"), levels, table and list sizes (its plural
  forms), formatting and colour names, its messages and command descriptions, and key names are all looked up in its
  catalogue by NVDA's own English text and context. A message the catalogue lacks stays English, as in NVDA.
- **Symbols:** processed with its symbols, over English's, as NVDA merges them: the locale's `symbols.dic`, its
  `cldr.dic`, then English's `symbols.dic` and `cldr.dic`, each symbol's field from the first that sets it (a locale's
  `cldr.dic` leaves its levels to English's), its complex symbols included, which run on `regexp2` for the
  lookarounds NVDA's regular expressions use.
- **Spelling:** spelled with its symbol names and character descriptions, English's where it has none. A lone
  character takes all its descriptions, joined by an ideographic comma.
- **NVDA's default language:** symbols and spelling are the locale's only when NVDA processes its own text in the
  locale's language. NVDA processes it in `speech.getCurrentLanguage()`: with "Trust voice's language when
  processing characters and symbols" on (`trustVoiceLanguage`, on by default: `NVDASettings.TrustVoiceLanguage`),
  the synthesizer's voice's language, else NVDA's language. OneCore's voice is its default one (`_getDefaultVoice`),
  the first in NVDA's language, which `OneCoreVoiceLanguages` must list ("de-DE" for a German NVDA), else the
  Windows language's, English (United States). eSpeak NG's is NVDA's language. So by default, under a German NVDA with
  only English voices, text without a language of its own (a live region, NVDA's messages and names, a field's
  text in the default language), typed characters, spelling and character descriptions, a keyboard shortcut's key
  names, input help, review_currentSymbol, the Punctuation/symbol pronunciation dialog (it opens on the default language's symbols, as `SpeechSymbolsDialog` does) and MathCAT's language comparison are English's ("Q and A"); with a German
  OneCore voice, or the setting off, German's ("Q und A"). The wording (roles, states, messages) is the locale's
  either way, and so is a line's indentation (`getIndentationSpeech` uses NVDA's language). The setting is in the
  Speech panel, saved and reverted with the configuration, and a profile can override it.

The agent's prompt says that NVDA speaks another language. The page's own text is as the page has it.

**Text in another language** (NVDA's `autoLanguageSwitching`, on: `NVDASettings.AutoLanguageSwitching`): Chromium gives
NVDA each text's language, its nearest non-empty `lang` attribute, else its document's (Blink's root language: the
last `<meta http-equiv="content-language">`'s first, else the HTTP `Content-Language` header's first, else the
browser's accept language, "en-US"; an iframe's document has its own, not the page's), and reading in browse mode
(and in a rich text editor) follows
it, as NVDA's speech does, the fields around the text staying in NVDA's own language: a link's or button's text is
read in its language, its role and states in NVDA's ("same page link Hilfe und Rat"):
- **Symbols:** the text is processed with its language's symbols ("Fragen und Antworten" for `lang="de"`), from
  `Preset.NVDATextLocales` (or `session.SetNVDATextLocales`), a map of NVDA's language codes to locales loaded as above;
  a language without one gets English's, NVDA's own language its locale's. Languages compare by their root ("de-DE" is
  "de"), as NVDA's `autoDialectSwitching` is off: text whose root is NVDA's default language's (the voice's, en_US by
  default; see **NVDA's default language** above) is processed in the default language, as text without one is.
- **Dialects:** with `AutoDialectSwitching` on (NVDA's `autoDialectSwitching`, off), languages compare by their whole
  code: "de-CH" and "de-DE" are two languages, named as Windows names them ("German (Switzerland) (not supported)"),
  and English (United Kingdom) is not NVDA's default English (United States), but supported, so said only with
  `ReportLanguage`. A dialect without locale symbols of its own takes its language's.
- **"(not supported)":** as reading switches to a language other than the one NVDA last reported, NVDA says "German
  (not supported)" first when its synthesizer has no voice for it (`reportNotSupportedLanguage`, speech by default;
  NVDA's `SynthDriver.languageIsSupported`, comparing the language's root with its voices' languages' roots). By
  default the synthesizer is OneCore with its English voices, so any language but English; `OneCoreVoiceLanguages`
  (Windows' locale names, "fr-FR", "de-DE"; validated, kept by NVDA+Control+R and factory defaults, not a profile's)
  lists the other OneCore voices Windows has installed, whose languages (and their dialects) are then supported.
  With **eSpeak NG** chosen in the Select Synthesizer dialog, the languages are eSpeak NG's (the list of the espeak-ng NVDA pins,
  https://github.com/nvaccess/espeak-ng/blob/c6c19ba855410c788a0afbd9b517b9ae66f19986/docs/languages.md: French, German, Spanish and almost every
  other, Chinese as `cmn`, `yue` and `hak` but not `zh`; its default language is NVDA's own "en", not OneCore's en_US), so a `lang="fr"` passage just switches voice. With **No
  speech** no language is (its voice has none): it is silent, but `beep` still beeps. The same check gives NVDA+Alt+C's
  (`reportCaretLanguage`) "(not supported)". `ReportNotSupportedLanguage` set
  to `beep` says its name then a beep ("German", "(sound: language not supported beep)"), and `off` nothing for it
  (its name only with `ReportLanguage`). With `ReportLanguage` on (NVDA's
  `reportLanguage`, off), a supported language's name is said instead ("English"). Names are in NVDA's language.
  With `ReportLanguage` on and `AutoLanguageSwitching` off, NVDA still follows the language, its symbols too, but
  names it by its whole code ("German (Germany)", then "German" for `de`) and never says "(not supported)".
  NVDA never forgets the language it last reported, only replacing it with the next it reports, and the page's own
  English counts as one: German after English text is said again, German after German isn't.
- **Spelling:** moving by character (in browse mode and with the review cursor) spells in the text's language, as
  NVDA's `getSpellingSpeech` takes it: its symbols and character descriptions (a dialect falling back to its
  language's, the default language's dialects the default language unless `AutoDialectSwitching`), the switch to it reported as
  reading's is ("German (not supported)", "und"). The spelling commands (NVDA+ArrowUp pressed twice, in browse mode
  or a text field, and the review cursor's line, word and character description pressed again) spell each run of text
  in its language too, as NVDA's `spellTextInfo` does, with no switch reported.
- **Text fields:** a focused text field's text has its language too (its nearest `lang`, else the document's), as
  Chromium gives NVDA a field's text: moving by character, word, line or sentence, NVDA+ArrowUp, Backspace and
  Delete, and say all in it read it with that language's symbols, the switch reported. Typed characters are spelled
  in NVDA's default language (`speakTypedCharacters` spells with none), and the paragraph styles' messages are
  NVDA's own. In a rich
  text editor, the text's own language (its node's): by line, sentence and say all with its fields, by character and
  word, and Backspace, Delete and selecting at the caret.
- **Live regions:** NVDA speaks a live region's text as a message, so a region in another language is read in NVDA's
  default language (see **NVDA's default language** above) and its symbols, with no language reported.
- **VoiceOver** has its own switching, "Detect Languages" (see VoiceOver's **Voices** below); NVDA's is apart from it.

**NVDA's settings.** `Preset.NVDASettings` (or `session.SetNVDASettings`) holds the settings NVDA's settings dialog has
for what it says; nil is NVDA's own defaults (`preset.NVDADefaults()`, from its `configSpec`). To change a few, start from
the defaults. `session.NVDASettings` reads them as they are now.
- **Settings panels** (NVDA+Control+G, NVDA+Control+V, NVDA+Control+U, NVDA+Control+W, NVDA+Control+K,
  NVDA+Control+M, NVDA+Control+O, NVDA+Control+B, NVDA+Control+D; globalCommands' `activateGeneralSettingsDialog`,
  `activateVoiceDialog` (`onSpeechSettingsCommand`), `activateAudioSettingsDialog`,
  `activateMagnifierSettingsDialog`, `activateKeyboardSettingsDialog`, `activateMouseSettingsDialog`,
  `activateObjectPresentationDialog`, `activateBrowseModeDialog`, `activateDocumentFormattingDialog`), in every mode
  with a page: NVDA's settings dialog opens on its General, Speech, Audio, Magnifier, Keyboard, Mouse, Object
  Presentation, Browse Mode or Document Formatting panel ("NVDA Settings: Audio (normal configuration)"), so a tester
  changes these settings mid-session as an NVDA user does. The Magnifier panel has none of its controls here (the
  magnifier's settings aren't simulated; its keys are, see Keys), so focus starts on the categories list, as for the other panels without controls. Its categories
  list reaches the others, the Privacy and Security, Review Cursor, Document Navigation, Math and Advanced panels included, which have no key.
  NVDA+Control+S (`activateSynthesizerDialog`, gui's `onSelectSynthesizerCommand`) opens NVDA's Select Synthesizer
  dialog (`SynthesizerSelectionDialog`), on the settings dialog's machinery (see the Select Synthesizer dialog below).
  The settings dialog is NVDA's own window, as the Elements List is: keys go to it, not the page (NVDA's global
  commands run there, see Keys below), and VoiceOver hears none of it (its settings and feed are unchanged).
  - **Controls:** each panel's from `gui/settingsDialogs.py` (`GeneralSettingsPanel`, `SpeechSettingsPanel` with the
    `VoiceSettingsPanel` it embeds, `AudioPanel`, `PrivacyAndSecuritySettingsPanel`, `KeyboardSettingsPanel`, `MouseSettingsPanel`, `ReviewCursorPanel`,
    `ObjectPresentationPanel`, `BrowseModePanel`, `DocumentFormattingPanel`, `DocumentNavigationPanel`,
    `MathSettingsPanel`, `AdvancedPanel` with its `AdvancedPanelControls`), in NVDA's order and with its labels, access keys and defaults (`configSpec`'s;
    through NVDA's catalogue in its language). Those marked *inert* are `preset.NVDAInertSettings`
    (`preset.NVDAInertOf`, `preset.SetNVDAInert`; not in the preset's JSON, NVDA's defaults to start with): they hold
    their value while the dialog is open, OK applies them and NVDA+Control+C / NVDA+Control+R save and revert them with
    the rest, but they change nothing said in a page, as with Chrome's IA2 NVDA reads none of them (`reportEmphasis`,
    say, is fed only by `virtualBuffers/MSHTML.py`), or they are about the synthesizer, keys and the mouse from other
    applications, Windows or NVDA itself. General (NVDA running as an installed copy, not in secure mode, with its
    update check, so all are enabled): NVDA Language (requires restart) (inert; User default, then NVDA's locales that have an nvda.mo as
    "{desc}, {lc}", "Afrikaans (South Africa), af_ZA", named as an English Windows names them, or by NVDA for Aragonese,
    Burmese, Central Kurdish, Northern Kurdish and Somali, sorted by name; low confidence for Windows' names and so the
    order), Save configuration when exiting NVDA (on: exiting or restarting NVDA saves the configuration first), Show exit options when exiting NVDA (off, NVDA+Q
    and the NVDA menu's Exit exit at once instead of opening the Exit dialog, see Keys below), Play sounds when
    starting or exiting NVDA (on: "(sound: exit)" and "(sound: start)" as NVDA exits and starts), Start NVDA after I sign in and Use NVDA during sign-in (requires administrator
    privileges) (off, as NVDA's installer leaves them; Windows' registry, not NVDA's configuration, so OK applies them
    but NVDA+Control+R leaves them), the Use currently saved settings during sign-in and on secure screens button,
    Automatically check for updates to NVDA, Notify for pending update on startup (inert, on), the Update mirror
    group's read-only text box ("No mirror") and Change... button, Prevent display from turning off during say all or
    reading with braille (inert, on). The two buttons open windows that aren't simulated: pressing one does nothing.
    Speech: the Synthesizer group (a group box) with a read-only edit showing the synthesizer's description
    (`getSynth().description`: "Windows OneCore voices", read "Windows One Core voices" through NVDA's builtin
    dictionary; Enter in it opens the Select Synthesizer dialog, `_enterTriggersOnChangeSynth`) and its Change... button
    (Alt+H, the same); then the synthesizer's own settings (`VoiceSettingsPanel.updateDriverSettings`), OneCore's
    `supportedSettings` on a Windows 11 (prosody options and punctuation silence supported): Voice (a combo box of
    OneCore's English (United States) voices), Rate, Pitch and Volume (sliders, 0 to 100, "Rate:"; the arrows step 1,
    Page Up / Page Down 10, Home 100, End 0), Rate boost and Natural pause after punctuation (check boxes; the latter
    on, not in the ring, changing nothing said). They are the synth settings ring's values: the panel shows what the
    ring left, and a change applies at once (`DriverSettingChanger`), so the ring has it while the dialog is open; OK
    keeps them, Cancel loads them back from the configuration (`onDiscard`'s `loadSettings`: as the dialog opened, or as
    NVDA+Control+C saved or NVDA+Control+R loaded them meanwhile), and NVDA+Control+C / NVDA+Control+R save and revert
    them with the ring. With No speech none of them is there. Then Automatic language switching, Automatic dialect switching, Report language changes while reading, Report
    when switching to language is not supported by synthesizer (Speech / Beep / Off; enabled with automatic language
    switching on), Punctuation/symbol level (none / some / most / all), Trust voice's language when processing
    characters and symbols (on, `TrustVoiceLanguage`), Unicode normalization (Default (Enabled) / Disabled / Enabled), Say all reads by
    (Default (Sentence where possible) / Sentence where possible / Paragraph / Line), Report 'Normalized' when
    navigating by character (enabled with normalization on), Extra dictionaries for character and symbol processing (a
    check list: Unicode Consortium data (including emoji), `CLDRSymbols`), Count repeated symbols from (0 = off) (a
    spin control, 0 to 100, `SymbolRepeatAnnounceThreshold`; 1 refused, "Count repeated symbols from must be 0 (off),
    or 2 or more.", before the speech modes are checked), Delayed descriptions for characters on
    cursor movement, Speech dictionaries (a check list: Default Dictionary, then the voice's, named by its file,
    "Voice dictionary (oneCore-Microsoft David - English (United States).dic)" for the synth settings ring's voice as
    the panel is made, "Voice dictionary (silence.dic)" with No speech; both checked; `UseDefaultDictionary`, `UseVoiceDictionary`: see NVDA's speech dictionaries), Capital pitch change percentage (a spin control, -100 to 100, 30; kept with the inert settings as `preset.NVDACapPitchChange` but not inert: it marks a spelled capital, see Capitals), Say cap before capitals, Beep
    for capitals, Use spelling functionality if supported (inert, on), Speak selected text if it has fewer characters
    than (a spin control, 1 to 10000), Modes available in the Cycle speech mode command (a check list: off, beeps,
    talk, on-demand; `session.SetNVDASpeechModes`' modes, all checked by default). Braille (`BrailleSettingsPanel`'s
    controls and those of the `BrailleSettingsSubPanel` it embeds, in NVDA's order): the Braille display group (a
    read-only edit showing "Automatic", `getCurrentAutoDisplayDescription` with the display `auto`; the simulated display
    has no driver of NVDA's to name, so it never shows "Automatic (…)"; its Change... button, and Enter in the edit,
    open the Select Braille Display dialog, which isn't simulated: nothing happens), Output table and Input table
    (inert, `translationTable` / `inputTable` auto: "Automatic (Unified English Braille Code grade 1)", named by the
    table `getDefaultTableForCurLang` gives NVDA's language (UEB grade 1 for English, which no table names), then
    NVDA's 220 output / 199 input tables, sorted by their English names case-folded whatever NVDA's language; the
    simulated display shows print characters, and its braille keyboard reads UEB grade 1 whatever the input table),
    Braille mode (follow cursors / display speech output: `braille.mode`, the mode NVDA+Alt+T toggles; choosing display
    speech output disables the follow cursors group at once, `_onModeChange`), then, in the follow cursors group
    (disabled with the dialog's braille mode on display speech output), Expand to computer braille for the word at the
    cursor (inert, `expandAtCursor`, on), Show cursor (`BrailleShowCursor`, on), Blink cursor (inert, `cursorBlink`, on;
    enabled with Show cursor) and Cursor blink rate (ms) (inert, a spin control, 200 to 2000, `cursorBlinkRate`, 500;
    enabled with Show cursor and Blink cursor, `onShowCursorChange`, `onBlinkCursorChange`), Cursor shape for focus and Cursor
    shape for review (Dots 7 and 8 / Dot 8 / All dots, `BrailleCursorShapeFocus` Dots 7 and 8, `BrailleCursorShapeReview`
    Dot 8; enabled with Show cursor, `onShowCursorChange`; a shape that isn't one of them shows with no selection and no value, as NVDA's list does, and OK saves it as `cursorShapes[-1]`, All dots), Show messages (Disabled / Use timeout / Show indefinitely, `BrailleShowMessages`, Use timeout),
    Message timeout (sec) (a spin control, 1 to 20, `BrailleMessageTimeout`, 4; enabled with Use timeout alone,
    `onShowMessagesChange`), Tether Braille (automatically / to focus / to review: `braille.tetherTo`, the tether NVDA+Control+T cycles; OK sets
    it as `onSave` does), Move system caret when routing review cursor (Default (Never) / Never / Only when tethered
    automatically / Always, `BrailleReviewRoutingMovesSystemCaret`; disabled with the dialog's Tether Braille on to focus, at once, `onTetherToChange`), Read by
    paragraph (`BrailleReadByParagraph`, off), Paragraph start marker (No paragraph start marker (default) / Double space (  ) /
    Pilcrow (¶), `BrailleParagraphStartMarker`; enabled with Read by paragraph), Focus context presentation (Fill display
    for context changes / Always fill display / Only when scrolling back, `BrailleFocusContextPresentation`), Show
    selection (Default (Enabled) / Disabled / Enabled, `BrailleShowSelection`), Formatting display (Default (Liblouis) /
    Liblouis / Tags, `BrailleFontFormattingDisplay`), Speak character when routing cursor in
    text (`BrailleSpeakOnRouting`, off), Speak when navigating by line or paragraph (`BrailleSpeakOnNavigatingByUnit`,
    off), then, outside the group and always enabled (the braille mode on speech output leaves them enabled, as NVDA's
    panel adds them to itself, not the group), Text wrap (a `FeatureFlagCombo`: Default (At word boundaries) / Off /
    Show mark when words are cut / At word boundaries / At word or syllable boundaries, `BrailleTextWrap`), Unicode
    normalization (Default (Disabled) / Disabled / Enabled,
    `BrailleUnicodeNormalization`), Interrupt speech while scrolling (a `FeatureFlagCombo`: Default (Enabled) / Disabled / Enabled,
    `BrailleInterruptSpeechWhileScrolling`), Automatic scroll rate (a slider, 0 to 100, page 10: `braille.autoScrollRate`,
    1 to 20, as a percentage of its range, `valueToPercentage`, 47 for the default 10; moved, OK writes
    `percentageToValue`'s, the rate NVDA+Alt+J / NVDA+Alt+L change) and Use Chinese word segmentation (inert,
    `useChineseWordSegmentation`, on). The braille mode, tether and scroll rate OK sets are those NVDA+Alt+T,
    NVDA+Control+T and NVDA+Alt+J / L set, saved and reverted with them (NVDA+Control+C / NVDA+Control+R); the inert
    ones are `NVDAInertSettings`: see **NVDA braille display output**. Audio (NVDA running as an installed
    copy, with audio ducking supported and Windows' audio components there, so all are enabled): Audio output device
    (inert; `getOutputDevices(includeDefault=True)`'s "Default output device" alone, the machine's own devices not
    being known here), Audio ducking mode (No ducking / Duck when outputting speech and sounds / Always duck: the mode
    NVDA+Shift+D cycles), Volume of NVDA sounds follows voice volume (inert, off), Volume of NVDA sounds (inert; a
    slider, 0 to 100, 100; disabled while it follows the voice's, `_onSoundVolChange`), Sound split mode (all eight
    `SoundSplitState`s, "Sound split disabled" first: the state NVDA+Alt+S cycles), Modes available in the 'Cycle sound
    split mode' command (a check list of the same eight; the modes NVDA+Alt+S cycles through,
    `includedSoundSplitModes`, by default Sound split disabled, NVDA on the left and applications on the right, NVDA on
    the left and applications in both channels), Time to keep audio device awake after speech (seconds) (inert; a spin
    control, 0 to 3600, 30). As `AudioPanel.onSave` does, OK writes every one of its controls, changed or not, so the
    panel opened after NVDA+Shift+D or NVDA+Alt+S shows their new value. Privacy and Security (the screen curtain
    available, the logging level not forced, the update check there, so all are enabled; base-only, so the dialog's
    title never names a profile): the Screen Curtain group's Make screen black (immediate effect) (ticked from the
    running curtain), Always show a warning when enabling Screen Curtain (`ScreenCurtainWarnOnLoad`, on) and Play
    sound when toggling Screen Curtain (`ScreenCurtainPlayToggleSounds`, on), then the General group's Logging level
    (inert; disabled / info / debug warning / input/output / debug / debug (unredacted), info) and Allow NV Access to
    gather NVDA usage statistics (inert, off). Make screen black acts as it is toggled
    (`_ensureScreenCurtainEnableState`): checked with the curtain off, with `warnOnLoad` on (the configuration's)
    it opens the screen curtain's warning dialog over the settings dialog ("(sound: asterisk)", "checked", then the
    dialog on No, as NVDA+Control+Escape does; see the screen curtain, under Keys), whose Yes stores its check box in
    `warnOnLoad` (the panel's own box reloaded from it) and enables the curtain and whose No unchecks the box; with
    `warnOnLoad` off it enables at once. Enabling is temporary (`enable(persist=False)`): "(sound: screen curtain
    on)" while `playToggleSounds` is on, and no message. Unchecked with the curtain on, it disables it ("(sound:
    screen curtain off)"). OK writes `screenCurtain.enabled` only if the box was toggled (`onSave`), so a temporary
    curtain isn't made lasting by an untouched box; Cancel puts the curtain back as it was when the panel was made
    (`onDiscard`), with its sound. OK writes a new logging level above info only after NVDA's "Warning" message box
    ("Setting the logging level above info may record sensitive information …"; "High risk logging level" for
    debug (unredacted)), a WARNING `MessageDialog` ("(sound: asterisk)", Yes and No, focus on Yes, its first
    button; Escape does nothing): Yes saves it, No keeps the level as it was, the other settings saved either way.
    Not simulated: NVDA+Control+Escape while the panel's warning dialog is open. NVDA opens the script's own second
    warning dialog over it (only the script sets `_waitingOnScreenCurtainWarningDialog`); here the panel's dialog is read again.
    VoiceOver hears none of it. Keyboard: Keyboard layout (desktop /
    laptop, `session.SetNVDAKeyboardLayout`'s), Select NVDA Modifier Keys (a check list: caps lock, `CapsLockNVDAKey`,
    numpad insert, `NumpadInsertNVDAKey`, and insert, `InsertNVDAKey`; OK writes the three, and with none checked it
    refuses, as `isValid` does (#2871): NVDA's "Invalid configuration" message box says "At least one key must be used
    as the NVDA key." for the option "Select NVDA Modifier Keys", and the dialog stays open), Speak typed characters
    and Speak typed words (Off / Only in edit controls / Always), Speech interrupt for typed characters, Speech
    interrupt for Enter key, Allow skim reading in Say All, Beep if typing lowercase letters when caps lock is on, Speak
    command keys, Play sound for spelling errors while typing (disabled with `ReportSpellingErrors` off), Handle keys
    from other applications (inert, on), Multiple key press timeout (ms) (inert; a spin control, 100 to 20000, 500).
    Mouse: Report mouse shape changes (`ReportMouseShapeChanges`), Enable mouse tracking, Text unit resolution (character / word /
    line / paragraph), Report object when mouse enters it, Play audio coordinates when mouse moves
    (`AudioCoordinatesOnMouseMove`), Brightness controls audio coordinates volume (`AudioCoordinatesDetectBrightness`), Ignore mouse input from other applications (inert, off). Review Cursor: Follow system
    focus, Follow System Caret, Follow mouse cursor, Simple review mode (`SimpleReviewMode`). Input Composition
    (`InputCompositionPanel`): Automatically report all available candidates (`AutoReportAllCandidates`), Announce
    selected candidate (`AnnounceSelectedCandidate`), Always include short character description when announcing
    candidates (`AlwaysIncludeShortCharacterDescriptionInCandidateName`), Report changes to the reading string
    (`ReportReadingStringChanges`), Report changes to the composition string (`ReportCompositionStringChanges`), all on
    by default (see NVDA and an input method). Document Formatting: the
    Font group's Font name, Font size, Font attributes (Off / Speech / Braille / Speech and braille; on is Speech),
    Superscripts and subscripts, Small Caps, Emphasis (inert, off), Highlighted (marked) text, Style (inert, off),
    Colors; Document information's Comments, Bookmarks (inert, on), Editor revisions, Spelling or grammar errors (a
    check list: Speech, Sound, Braille; `ReportSpellingErrors` and `SpellingErrorReport` with the braille bit, so it
    changes what is said); Pages and spacing's Pages (inert, on), Line numbers (inert, off), Line indentation
    reporting, Ignore blank lines for line indentation reporting (enabled with line indentation on), Indent tone
    duration (ms) (inert; a spin control, 10 to 2000, 40; enabled with tones, Tones or Both Speech and Tones),
    Paragraph indentation, Line spacing (inert, off), Alignment; Table information's Tables, Headers, Cell
    coordinates, Cell borders (inert; Off / Styles / Both Colors and Styles); Elements' Headings, Links, Link type
    (enabled with links on), Graphics, Lists, Block quotes, Groupings, Landmarks and regions, Articles, Frames, Figures
    and captions, Clickable; then, outside the groups, Report formatting changes after the cursor (can cause a lag)
    (inert, off). Document Navigation: Paragraph style (Default (Handled by application) / Handled by application /
    Single line break / Multi line break), Word Segmentation Standard (Default (Automatic) / Automatic / Chinese /
    Unicode (ICU) / Legacy (Uniscribe): NVDA's word unit, see Reading keys; saving Chinese loads cppjieba, Legacy
    (Uniscribe) isn't simulated and words follow ICU). Math (`MathSettingsPanel`, its property page described by "The
    following options control the presentation of mathematical content."; no access keys; labels and options in
    pgettext's "math" context; see the math section below): the Speech group's Impairment (Learning disabilities /
    Blindness / Low vision), Language (MathCAT 0.7.2's rules' languages in NVDA's order: German, English (United
    Kingdom) (en-GB), English, Spanish, Finnish, Indonesian, Norwegian Bokmål, Swedish, Vietnamese, Chinese
    (Traditional, Taiwan) (zh-TW), named as an English Windows names them, low confidence; choosing another one
    reloads Speech style's options, `onLanguageChange`), Decimal separator for numbers (inert, as in NVDA, which never
    gives it to MathCAT; Automatic / . / ,), Speech style (the language's styles sorted, then LiteralSpeak:
    ClearSpeak / SimpleSpeak / LiteralSpeak, zh-TW's SimpleSpeak / LiteralSpeak; saved for the language saved),
    Speech verbosity (Terse / Medium / Verbose), Relative speech rate (a slider, 10 to 100), Pause factor (a slider,
    0 to 14 on NVDA's log scale: s is `pauseFactor` 0 for 0, else round(9.5 × 1.4^s), 7 for 100), Beep at the
    beginning and end of math, Chemical formulae (Spell it out (H 2 O) / Off (H sub 2 O); AsCompound, which the
    configuration takes, shows and is saved as the first), When entering an equation (Speak / Describe overview,
    `overview`); the Navigation group's Default navigation mode (Enhanced / Simple / Character), Reset to the default
    navigation mode for each new equation (it shows `resetOverview` and writes both `resetNavMode` and
    `resetOverview`, as `onSave` does), Automatically zoom out of two-dimensional notation, Navigation verbosity
    (Terse / Medium / Verbose), Copy math as (MathML / LaTeX / ASCIIMath / Speech); the Braille group's Output code
    (inert; Automatic (UEB), named by NVDA's language's code as `getAutoBrailleCode` picks it, then ASCIIMath,
    ASCIIMath-fi, CMU, LaTeX, Nemeth, Swedish, UEB, Vietnam) and Highlight navigation focus with dots 7 and 8 (inert;
    Off / First character / Endpoints / All, Endpoints); the Application support group's Use native math support in
    Word and Outlook (inert, off). As `MathSettingsPanel.onSave` does, OK writes every one of its controls, changed or
    not, then gives MathCAT the settings (`MathCATUserPreferences.fromNVDAConfig().apply()`). A slider
    (`EnhancedInputSlider`) says "slider" and its value; ArrowUp / ArrowRight add one, ArrowDown / ArrowLeft take one
    away, PageUp / PageDown a page (wx.Slider's, a tenth of its range, at least 1), Home goes to its most and End to
    its least. Browse Mode: Maximum number of characters on one line and Number of
    lines per page (spin controls, 0 to 1000 and 5 to 150; 0 characters is no limit), Use screen layout, Enable browse
    mode on page load, Automatic Say All on page load, Include layout tables, Automatic focus mode for focus changes,
    Automatic focus mode for caret movement, Audio indication of focus and browse modes, Trap all non-command
    gestures, Keep search history (`FindHistory`: Default (Enabled) / Disabled / Enabled), Native selection mode on page
    load (Default (Disabled) / Disabled / Enabled), and Touch navigation
    elements (`TouchNavigationElements`), a checkable list of NVDA's quick navigation types ("headings", "headings level 1", …, "tables", …; Space checks one), disabled (Tab and Alt+O pass it) as NVDA has it on a Windows without touch (`touchSupported`), enabled with `TouchScreen` on. Object
    Presentation: Report tooltips (inert, off), Report notifications (`ReportHelpBalloons`: web notifications, see "Web notifications" above), Report object shortcut keys, Report
    object position information, Guess object position information when unavailable (inert, off), Report when
    objects support multiple selection, Report object descriptions, Progress bar output, Report background progress
    bars (`ReportBackgroundProgressBars`, off: see "Progress bars" below), Report dynamic content changes, Play a sound when auto-suggestions appear (inert, on). Windows
    OCR (`UwpOcrPanel`): Recognition language (Windows OCR's languages named by `getLanguageDescription`, here
    English (United States) alone, `OCRLanguage`; the first is chosen when none is set), Periodically refresh
    recognized content (`OCRAutoRefresh`) and Automatically say all on result (`OCRAutoSayAllOnResult`); as its
    `onSave` does, OK writes all three, the language too (`en-US` from then on). Advanced (its property page
    described by its warning, "Warning!" then "The following settings are for advanced users. …"): the check box
    "I understand that changing these settings may cause NVDA to function incorrectly." (not a setting: unchecked
    whenever the panel is made), the Restore defaults button (Space or Enter; it sets the panel's other controls back
    to `preset.NVDADefaults()`, focus staying on it, nothing said), then every one of `AdvancedPanelControls`, in
    NVDA's order. The NVDA Development group: "Enable loading custom code from Developer Scratchpad directory"
    (inert, off; `[development] enableScratchpadDir`, base-only: a profile can't override it) and the "Open developer
    scratchpad directory" button (it would open Explorer, not simulated), enabled as the box is checked
    (EVT_CHECKBOX) or was when the panel was made; Restore defaults unchecks the box without the event, so the
    button stays as it was. The Microsoft UI Automation group (all inert): "Registration for UI Automation events
    and property changes:" (Alt+S; Automatic (prefer selective), Selective, Global), "Use UI Automation to access
    Microsoft Word document controls" (Alt+W; Default (Where suitable), Only when necessary, Where suitable, Always),
    "Use UI Automation to access Microsoft Excel spreadsheet controls when available" (Alt+E, off), "Windows
    Console support:" (Alt+O; Automatic (prefer UIA), UIA when available, Legacy), "Use UIA with Microsoft Edge and
    other Chromium based browsers when available:" (its label split in half by a newline, as NVDA's is; Alt+C,
    which the categories list's "&Categories:" shares; `[UIA] allowInChromium`: Default (Only when necessary), Only
    when necessary, Yes, No; Default, Only when necessary and No have NVDA read Chrome through IAccessible2, as the
    simulation does, while Yes would have it use UI Automation, which isn't simulated: OK's result says so) and
    "Use enhanced event processing (requires restart)" (Alt+H; Default (Enabled), Disabled, Enabled). The
    Annotations group's Report 'has details' for structured annotations (`ReportDetails`) and Report
    aria-description always (`ReportAriaDescription`). The Braille group's "Report live regions:" (inert; Default
    (Enabled), Disabled, Enabled: NVDA reads it only for a message another program sends through its controller
    client, `nvdaController_brailleMessage`, not for a page's live regions). The Terminal programs group (all
    inert): "Speak passwords in all enhanced terminals (may improve performance)" (Alt+P, off), "Use enhanced
    typed character support in legacy Windows Console when available" (Alt+Y, on, enabled as on Windows 10 1607
    and later), "Diff algorithm:" (Alt+D; Automatic (prefer Diff Match Patch), Diff Match Patch, Difflib; see
    Windows OCR's automatic refresh) and "Speak new text in Windows Terminal via:" (Default (Diffing), Diffing,
    UIA notifications). The Speech group's "Attempt to cancel speech for expired focus events:" (Default (Yes),
    Yes, No; `CancelExpiredFocusSpeech`), Trim leading silence in speech audio (inert, on), "Use WASAPI for SAPI
    4 audio output:" (inert; Default (Enabled), Disabled, Enabled) and "Use modern regular expression engine for
    speech dictionary entries:" (Default (Disabled), Disabled, Enabled; `SpeechDictsUseModernRegex`, which picks the
    engine of regular expression speech dictionary entries: see NVDA's speech dictionaries). The Virtual Buffers
    group's "Load Chromium virtual buffer when document busy." (Default (Enabled), Disabled, Enabled;
    `LoadChromiumVBufOnBusyState`). The Editable Text group's Caret movement timeout (in ms) (inert, 100, 0 to
    2000). The Document Formatting group's Report transparent color values (inert, off: `colors.RGB.fromString`
    drops the alpha of Chromium's CSS `rgba()`, so no color in a page is transparent to NVDA). The Debug logging
    group's "Enabled logging categories" (inert, a check list of NVDA's 19 raw category names, hwIo, MSAA, UIA, …,
    magnifier, none checked, the first selected; `[debugLog]`, one bit for each, `preset.NVDADebugLogCategories`, so a configuration profile overrides them all together, where NVDA keeps a key for each)
    and "Play a sound for logged errors:" (inert, Alt+R; Only in NVDA test versions, Yes, No;
    `featureFlag.playErrorSound`). And last the "Regular expression for text paragraph navigation"
    edit box (`TextParagraphRegex`, NVDA's default shown), its text selected as Tab lands on it ("selected …"),
    typing replacing it, Backspace deleting it (spelling its last character, as NVDA's `_backspaceScriptHelper`
    does), Up and Down arrow reading it. All are disabled (Tab skips them) until the warning box is checked. OK
    with a pattern that doesn't compile shows `isValid`'s "Invalid configuration" message box ("Failed to compile
    text paragraph regular expression: …", the engine's error, `regexp2`'s here, not Python's; Option "Regular
    expression for text paragraph navigation") and keeps the dialog open. As `AdvancedPanel.onSave` has it, OK
    applies them when the warning box is checked, or when defaults were restored and every control is still at
    its default (`haveConfigDefaultsBeenRestored`), so Restore defaults then OK applies the defaults even with
    the warning box unchecked. Left out: every control of the other categories (Vision, Magnifier, Remote Access, Add-on
    Store), which the categories list still names. The Apply button is left out too: Tab goes from Cancel to the categories list.
  - **Categories list** ("Categories:", `MultiCategorySettingsDialog`'s list view): NVDA's categories, in its order
    (`NVDASettingsDialog.categoryClasses` on a Windows without touch: General, Speech, Braille, Audio, Privacy and
    Security, Vision, Magnifier, Keyboard, Mouse, Review Cursor, Input Composition, Object Presentation, Browse Mode,
    Document Formatting, Document Navigation, Remote Access, Math, Add-on Store, Windows OCR, Advanced). Shift+Tab
    from a panel's first control (or Alt+C) reaches it; ArrowUp / ArrowDown, Home and End choose a category, whose
    panel the dialog shows, its title following ("NVDA Settings: Mouse (normal configuration)"); Tab goes into it.
    Control+Tab and Control+Shift+Tab choose the next or previous category from anywhere (`onCharHook`), focus going
    into the panel when it wasn't on the list (staying on the list for a panel with no control here). A panel keeps
    the values it was left with while the dialog is open, and OK saves every panel shown.
  - **Keys:** focus starts on the panel's first control (`setPostInitFocus`). Tab and Shift+Tab move between the
    categories list, the controls, OK and Cancel, skipping a disabled control; Space toggles a check box; the arrows
    (and Home / End) choose a combo box's option; ArrowUp / ArrowDown step a spin control, and digits type a number
    over it (Backspace deletes), kept in its range as focus leaves it; the arrows, PageUp / PageDown, Home and End move
    a slider (the Math panel's); in a check list (`CustomCheckListBox`)
    ArrowUp / ArrowDown, Home and End move between its items and Space toggles one; Alt plus a label's access key goes
    to its control, toggling a check box when it is the only one with that key; a shared key moves on to the next
    control with it. Enter is OK (the default button) from any control: the panels shown are checked (`isValid`) and
    their settings applied as each `onSave` writes them (not saved: NVDA+Control+C saves, and NVDA+Control+R undoes
    them), as `session.SetNVDASettings` (and `session.SetNVDAKeyboardLayout`, `session.SetNVDASpeechModes`) would
    set them, and take effect at once. Escape, Alt+F4 (or
    Cancel) drops them. Either way NVDA speaks the document's focus again, as the Elements List's Escape does. NVDA's
    global commands work there, as in any of NVDA's windows (see the Elements List): NVDA+T says the dialog's title as
    `_getDialogTitle` makes it ("NVDA Settings: Browse Mode (normal configuration)"; a message box's own, "Warning"),
    NVDA+Tab the focused control, NVDA+Up arrow a spin control's number (another control's text: "Punctuation/symbol
    level: some") and NVDA+Shift+Up arrow the number selected as focus selects it ("100 selected"; else "No
    selection").
  - **Message boxes:** unchecking talk in the speech modes asks first (`_onSpeechModesListChange`: "Warning", "You did
    not choose Talk as one of your speech mode options. …", Yes / No; No, or N, checks it again; Tab and the arrows
    move between the buttons). OK with fewer than two speech modes, or with no sound split mode checked, saves nothing
    and says why ("Invalid configuration", "At least two speech modes have to be checked." or "At least one sound
    split mode has to be checked." with its category and option; the first panel shown that refuses,
    `_validateAllPanels`); Enter closes it, back in the dialog.
  - **Speech:** NVDA speaks the controls as it speaks any object, the dialog ("NVDA Settings: Document Formatting
    (normal configuration)", `_getDialogTitle`), the panel (a property page with its `panelDescription`; Speech,
    Keyboard, Mouse, Review Cursor, Browse Mode and Document Navigation have none) and the group box a control is in
    as focus enters them: "NVDA Settings: Document Formatting (normal configuration) dialog Document Formatting
    property page The following options control the types of document formatting reported by NVDA. Font grouping
    Font name check box not checked Alt plus F", "NVDA Settings: Speech (normal configuration) dialog Speech property
    page Synthesizer grouping edit read only multi line Windows One Core voices", "Rate: slider 50 Alt plus R", "Articles check box not checked Alt plus
    C", "Progress bar output: combo box Beep collapsed Alt plus B"; Space says "checked", an arrow the new option or
    number. A check list is a list named by its label, with its access key, its items check boxes: "Select NVDA
    Modifier Keys list Alt plus S caps lock check box not checked". The categories list's items say their place:
    "Categories: list Alt plus C Mouse 9 of 20" (of 21 with a touch screen, whose Touch Interaction category follows
    the Add-on Store), then "Review Cursor 10 of 20" as the arrow moves; switching panels,
    the dialog isn't spoken again. Labels go through NVDA's symbol processing, so "Punctuation/symbol level:" is
    "Punctuation slash symbol level:" at the default level. A spin control is read as a spin button (medium
    confidence: NVDA reads wx's spin control through its window, which the reference doesn't show). The dialog's
    static text (Dialog's `getDialogText`) isn't read.
  - **Select Synthesizer dialog** (`SynthesizerSelectionDialog`, titled "Select Synthesizer"): NVDA+Control+S opens it
    on its own (`popupSettingsDialog`; "Action unavailable while a dialog requires a response" while a modal message box
    waits, the box keeping its focus), the Speech panel's Change... button and Enter in its Synthesizer edit modal over
    the settings dialog (`onChangeSynth`). Its one control, focused (`postInit`), is the "Synthesizer:" combo box
    ("Select Synthesizer dialog Synthesizer: combo box Windows One Core voices collapsed Alt plus S"), listing
    `getSynthList`'s drivers on a stock 64-bit Windows 11, sorted by description (case-folded here, strxfrm in NVDA),
    No speech last: eSpeak NG, Microsoft Speech API version 5 (32 bit) (the 32-bit synth driver host NVDA ships, and
    Windows' WOW64 `sapi.spVoice`), Microsoft Speech API version 5 (64 bit), Windows OneCore voices, No speech
    (Microsoft Speech Platform and SAPI 4 need runtimes Windows doesn't have); then OK and Cancel. OK (`onOk`,
    `setSynth`) switches NVDA's synthesizer at once, saving the outgoing one's settings first
    (`handlePreConfigProfileSwitch`): the settings dialog's Cancel doesn't undo it, and it is `speech.synth`, which
    NVDA+Control+C saves and NVDA+Control+R reverts (factory defaults: OneCore). Over the settings dialog, the Speech
    panel then shows the new description and its voice panel is made anew (`refreshGui`: its controls from the
    configuration, changes not yet applied dropped; the voice dictionary named for the new synthesizer), and focus goes
    back to the control that opened it, NVDA speaking the settings dialog anew; on its own, focus goes back to the page.
    Cancel (Escape or Alt+F4) changes nothing. NVDA+Control+S inside the settings dialog opens it over the dialog, modeless as in NVDA (OK rebuilds the voice controls but not the Synthesizer edit, which Change... refreshes, and focus goes back to the control that has it); inside the Select Synthesizer dialog it focuses it again. NVDA's global commands, input help and sleep work there as in NVDA's other windows.
    Simulated are Windows OneCore voices and **No speech** (`silence`): no settings (the synth settings ring says "No
    settings"; the Speech panel has no driver settings; the voice dictionary is "silence.dic"), and its `speak` drops
    everything, so nothing NVDA speaks is recorded while it is the synthesizer, but NVDA's sounds and beeps (browse and
    focus mode sounds, beeps mode, progress beeps, …, which don't go through it) still are, and VoiceOver is unaffected;
    a say all stalls (No speech reaches no index, so say all's `CallbackCommand`s never run: the cursor doesn't move,
    the say all waits until the next key, as when the speech mode drops it). **eSpeak NG** is simulated for its
    languages: OK switches to it, and the languages it supports are eSpeak NG's (see "(not supported)" above), but
    its voices, variants and Inflection are the `espeak-ng-data` files NVDA ships, not in its source, so the synth
    settings ring, the Speech panel's voice controls and the voice dictionary stay OneCore's, the result saying so.
    The two SAPI 5 aren't simulated (their voices are the machine's): choosing one, OK keeps the synthesizer, the
    result saying so.
- **Object presentation:** descriptions, positions ("2 of 5", and a focused heading's, tree item's or list item's level) and keyboard
  shortcuts can each be turned off (`reportObjectDescriptions`, `reportObjectPositionInformation`,
  `reportKeyboardShortcuts`). With descriptions off, an alert's text isn't spoken either, as NVDA takes it as the alert's
  description.
- **Live regions** (`reportDynamicContentChanges`): off, NVDA says nothing for live regions, and VoiceOver goes on. An
  alert the page inserts or reveals is NVDA's alert event, so it is still spoken. While one of NVDA's own windows is in front (see
  "NVDA's own windows" below), NVDA says and brailles nothing for live regions or alerts, whatever the setting.
- **Progress bars** (`progressBarOutputMode`): when a `progressbar` or `meter` value changes, NVDA beeps once it has moved
  a percent ("(sound: progress beep 40%)"), as its `ProgressBar` behaviour does with the value Chromium gives it
  (`aria-valuetext` if any, else the number, taken as a percentage). It can also speak ("40 percent", every 10 percent),
  do both, or say nothing. NVDA keeps the last beeped and spoken percentages by the bar's centre on screen
  (`progressValueCache`'s "beep,x,y" / "speech,x,y", in the screen pixels NVDA+Numpad Delete reports), not by element,
  so a bar the page re-creates in the same place with the same value doesn't beep again. A bar off screen (Chromium's
  `STATE_SYSTEM_OFFSCREEN`, as NVDA+Tab has it: none of it within the viewport or a box clipping it, e.g. an upload bar
  below the fold) or hidden (`STATE_SYSTEM_INVISIBLE`) gets no beep or percentage, nor does a value that isn't a number
  or any bar with output off: NVDA then leaves the change to its generic value change, which speaks the new value only
  when the bar is the focus (or the active descendant). A focused bar that beeps or speaks a percentage doesn't also
  speak its value. Asleep, NVDA hears none of it. While one of NVDA's own windows is in front (see "NVDA's own windows"
  below), NVDA hears none of it either, unless Report background progress bars (`ReportBackgroundProgressBars`,
  NVDA's `reportBackgroundProgressBars`, off by default) is on: then it beeps or speaks as before (its event handler's
  `valueChange` exception), never speaking the value as the focus's.
- **Document formatting:** with links, graphics, headings, lists, tables, block quotes, groupings, landmarks (and
  regions), figures, frames or highlights turned off, NVDA reads those fields in browse mode as plain text, with no role,
  states or "out of …" (`ControlField.getPresentationCategory`'s layout). Articles are off by default, so an article
  isn't announced unless `ReportArticles` is on. Landmarks off also leaves out the landmarks focus moves into, and tables
  off an unnamed table. `ReportClickable` off leaves out "clickable", `ReportSpellingErrors` off "spelling error" and
  "grammar error" (highlights off, "marked" too). `ReportRevisions` (NVDA's `reportRevisions`, on) off makes inserted
  and deleted content (`<ins>`, `<del>`) layout: no "inserted" / "deleted", its text read alone, though A still finds
  it (NVDA's `annotation` quick navigation is by role). `SpellingErrorReport` (NVDA's `reportSpellingErrors2` flags; ""
  is `speech`, the default) is how `ReportSpellingErrors` reports an error entered: `speech` ("spelling error"),
  `sound` (NVDA's error sound, "(sound: text error)", instead), `speechAndSound` (the sound, then "spelling error") or
  `braille` (nothing spoken); "out of spelling error" is said with speech or sound. A table Chromium guesses is only for layout (its `LayoutTable` role:
  no headers, one row, …) is layout too, as in NVDA by default: its cells read as plain lines, T skips it and table
  navigation says "Not in a table cell". `IncludeLayoutTables` (NVDA's `includeLayoutTables`, off) reads it as a table; a key `Gestures` binds to `toggleIncludeLayoutTables` toggles it in browse mode ("layout tables on" / "layout tables off").
- **Font formatting while reading:** `ReportFontName`, `ReportFontSize`, `ReportFontAttributes` (bold, italic,
  strikethrough, underlined), `ReportSuperscriptsAndSubscripts`, `ReportColor` and `ReportAlignment` (NVDA's
  `reportFontName` and the rest, all off by default) have reading say what changed as it enters text formatted
  otherwise, compared with where speech last ended and in NVDA's order: "Plain bold bold no bold and", "H subscript 2
  baseline O", "bright red", "grey background", "align center". The formatting is NVDA+F's (the font Chrome rendered,
  colors as NVDA names them), taken for every text node only while one of them is on. NVDA+F reports it all whatever
  they say. NVDA's `reportEmphasis` has no setting here: only its Internet Explorer buffer (MSHTML) gives text the
  "strong" / "emphasised" attributes it reads, so in Chrome `<em>` and `<strong>` say nothing either way.
- **Page load:** `EnableOnPageLoad` (a page that loads starts in browse mode; off, it stays in focus mode, saying
  "<title> document" and the document's first line) and `AutoSayAllOnPageLoad` (it is read through), both on; see
  browse mode's page load. `NativeSelectionMode` (NVDA's "Native selection mode on page load",
  `virtualBuffers.nativeSelectionMode`, off): each page starts in native selection mode, silently, at NVDA's first
  focus on it (`_hadFirstGainFocus`): when it loads, when its tab is first entered, or, for the start page, NVDA's
  first switch to browse mode there.
- **Browse mode:** with `AutoPassThroughOnFocusChange` off, focus moving doesn't switch between browse and focus mode.
  With `AutoPassThroughOnCaretMove` on (NVDA's `autoPassThroughOnCaretMove`, off), a caret move (arrows, Home / End,
  Page Up / Down, not quick navigation) onto a field or widget NVDA can't operate in browse mode focuses it, silently,
  and switches to focus mode, its sound after the line ("Name edit ab", "(sound: focus mode)"); in focus mode an arrow
  or Page key that can't move the field's caret reads the field as usual, then runs again in browse mode from the
  field's edge, and the browse mode sound follows ("ab", "After", "(sound: browse mode)"), as `_set_selection` and
  `event_caretMovementFailed` do. (NVDA 2026.3 has no `autoFocusFocusableElements` any more.) With `PassThroughAudioIndication` off, NVDA says "Focus mode" / "Browse mode" instead of playing its sounds. With
  `TrapNonCommandGestures` off, a character key with no command reaches the page in browse mode, without the default
  beep NVDA plays for a key it traps ("(sound: default beep)"). With
  `UseScreenLayout` off (NVDA's `useScreenLayout`), a new line starts at each link, button, field and other inline
  element, as NVDA's line search stops before any element with content of its own: "Read the" then "link terms
  first.".
  `MaxLineLength` (NVDA's `virtualBuffers.maxLineLength`, 100; 0 is the default, up to 1000) is the most
  characters on one browse mode line, the space after a word counted, as NVDA counts it. A longer line breaks at the last word start or text edge within that many characters, or else right at the limit, so a longer word, or a link's or field's text, is cut there (NVDA's `getLineOffsets`). VoiceOver's buffer keeps a link or field whole. `preset.NVDAMaxLineLengthUnbounded` (-1) is NVDA
  2027.2's 0, "lines are no longer split by length" (`VBuf_getLineOffsets` wraps only when it is above 0); `LinesPerPage` (`linesPerPage`, 25; 0 is the
  default, else 5 to 150) is how far Page Up / Page Down move, selecting with Shift.
- **Review cursor:** `FollowCaret` (the browse mode cursor moves the review cursor) and `FollowFocus` (focus moves the
  navigator object). `FollowMouse` (NVDA's `followMouse`, off) moves the navigator object to the object under the
  pointer as it moves, and the review cursor to the character under it.
- **Mouse:** `MouseTracking` (NVDA's `enableMouseTracking`, on): hovering speaks the text under the pointer;
  `ReportObjectRoleOnMouseEnter` (off): an object the pointer enters says its role first; `MouseTextUnit` (NVDA's
  `mouseTextUnit`: `paragraph`, the default, `line`, `word` or `character`) is how much of the text under the pointer it
  speaks: over "Read the terms first." by word "Read", then "the", by character "R". A line is the characters drawn on
  the pointer's line in that text. `AudioCoordinatesOnMouseMove` (NVDA's `audioCoordinatesOnMouseMove`, off) beeps as
  the pointer moves; `AudioCoordinatesDetectBrightness` (`audioCoordinates_detectBrightness`, off) sets the beep's
  volume by the brightness under the pointer (see the mouse below). `ReportMouseShapeChanges` (NVDA's
  `reportMouseShapeChanges`, off) says the pointer's new shape as it moves ("Edit cursor", see the mouse below).
- **Capitals:** `SayCapForCapitals` and `BeepForCapitals` (NVDA's synthesizer settings `sayCapForCapitals` and
  `beepForCapitals`, both off) spell a capital letter, wherever NVDA spells (moving by character, typing echo, review
  and spelling commands), with "cap" around it ("cap", "B") and a beep before it ("(sound: capital beep)"), as
  `_getSpellingCharAddCapNotification` does. Wrapping both, NVDA speaks the capital at a changed pitch: the Speech
  panel's Capital pitch change percentage (NVDA's per-synthesizer `capPitchChange`, -100 to 100, 30; kept as
  `preset.NVDACapPitchChange`, read with `preset.NVDAInertOf`) marks it with "(higher pitch)" before it, or "(lower
  pitch)" for a negative value ("(higher pitch)", "(sound: capital beep)", "cap", "B"), for the `PitchCommand` NVDA
  puts around it. Under NVDA's defaults that is the only cue: "(higher pitch)", "B". The delayed
  description of a capital keeps it ("(higher pitch)", "Bravo", as `getSingleCharDescription` does, without the beep
  and "cap"). 0, or the No speech synthesizer (no `PitchCommand`), gives no marker. Like the speech it wraps, the
  marker is dropped in the off and beeps speech modes; symbols leave it as it is and NVDA+X repeats it with the capital (its window and NVDA+Control+X, which keep text alone, leave it out). Text
  that isn't spelled (lines, words, say all) is never marked. VoiceOver's own Change Pitch for capitals puts its own
  "(higher pitch)" item in VoiceOver's feed (see VoiceOver's Text settings); NVDA's marker is unchanged by it.
- **Caps Lock:** `BeepForLowercaseWithCapsLock` (NVDA's `beepForLowercaseWithCapslock`, on) plays "(sound: lowercase
  with caps lock beep)" after a lowercase letter typed with Caps Lock on (see the toggle keys below).
  `CapsLockNVDAKey` (the CapsLock bit of NVDA's `NVDAModifierKeys`, off: NVDA's default, 6, is the numpad and extended
  Insert keys alone) makes Caps Lock one of NVDA's modifier keys: `CapsLock+T` is NVDA+T, and Caps Lock pressed alone
  does nothing. Pressed twice, with no other action between, in one batch (within NVDA's `multiPressTimeout`, see
  pressing twice or three times), the second press toggles Caps Lock, NVDA saying "caps lock on" / "caps lock off",
  and typing then goes as with Caps Lock on (the lowercase beep, capitals); a third press is NVDA's key again.
  VoiceOver doesn't announce that toggle. `NumpadInsertNVDAKey` and `InsertNVDAKey` (the NUMPAD_INSERT and
  EXTENDED_INSERT bits, both on by default) make the numpad's Insert (`Numpad0` with Num Lock off) and the extended
  Insert NVDA's keys; off, the key is a plain one (`Insert` reaches the page, and `Insert+T` is Insert, then T, NVDA
  saying nothing for either but what it says for T). `preset.Validate` refuses settings with none of the three, as
  the Keyboard panel does.
- **Windows Sticky Keys:** `StickyKeys` (Windows' Sticky Keys, `SKF_STICKYKEYSON`, off by default),
  `StickyKeysAudibleFeedback` ("Play a sound when modifier keys are pressed and released", `SKF_AUDIBLEFEEDBACK`) and
  `StickyKeysLockModifiers` ("Lock modifier keys when pressed twice in a row", `SKF_TRISTATE`), both on by default as
  in Windows. They are the machine's, not nvda.ini: a configuration profile can't override them, and NVDA+Control+R
  and factory defaults keep them. NVDA's keyboardHandler reads them on every key and, with Sticky Keys on, latches
  its own key (`_handleNVDAModifierKey`): an NVDA key pressed (Insert, the numpad's Insert, Caps Lock when it is one)
  latches, beeping "(sound: sticky NVDA key beep 1984 Hz)" (`tones.beep(1984, 60)`), and the next key is an NVDA+
  gesture without the NVDA key held: `Insert`, then `t`, says the window title (NVDA+T), and the latch is gone after
  it. Shift, Control, Alt and Windows pressed alone keep it (`Insert`, `Shift`, `T` is NVDA+Shift+T). The latched key
  pressed again locks it, with the same beep, so every key is NVDA's (`t`, then `b`, are NVDA+T and NVDA+B) until a
  third press releases it, "(sound: sticky NVDA key beep 496 Hz)"; without `StickyKeysLockModifiers` the second
  press releases it. The lock and release presses run nothing: input help doesn't hear them, they cut no speech
  off and don't reach the page; only the beep is heard. Another NVDA key moves the latch to itself (Caps Lock, then
  Insert, beeps twice). `Insert+T`, the key held, is Insert's press, then T's: it beeps, and with Insert latched it
  releases (or locks) it. Typed text (`type`) gets the latched key too, a character at a time. The beeps are tones:
  every speech mode plays them, asleep too. With Sticky Keys on, NVDA's key pressed twice is no longer passed
  through (no Insert reaches the page, Caps Lock as an NVDA key never toggles): the latch and lock take its place.
  Input help names the latching press ("NVDA") and describes the latched gesture ("NVDA plus t"). Asleep NVDA
  keeps its key as before (it latches, beeps), and a latched gesture goes through sleep's handling: the page gets
  `t` without the NVDA key, and `Insert`, then `Shift+S`, wakes NVDA. One-key pass-through (NVDA+F2) passes the key
  first, neither latched nor given the latch. Turning Sticky Keys off clears the latch at the next key. Windows' own
  latching of Shift, Control and Alt is outside NVDA and isn't simulated: those keys reach NVDA and the page as
  pressed, each on its own. VoiceOver is unaffected: Sticky Keys is Windows', VoiceOver hears every key as pressed
  (a Shift after a latched Insert is still "shift" with "Announce when a modifier key is pressed"), and its own
  keys are unchanged.
- **Line indentation:** `ReportLineIndentation` (NVDA's `reportLineIndentation`: `off`, the default, `speech`, `tones`
  or `both`) has a line moved to in a text field in focus mode say its indentation first when it differs from the last
  line read there: "4 space", "tab", "no indent" back at none, or a tone a quarter tone above 220 Hz for each space
  (four for a tab), "(sound: indent tone 247 Hz)", as `getIndentationSpeech` does. `IgnoreBlankLinesForRLI` leaves
  blank lines out. In browse mode the same goes for text whose white space the page keeps (CSS `white-space` `pre`,
  `pre-wrap` or `break-spaces`: a `<pre>`'s code), moving by line, compared with the last line read in the document;
  say all reads by reading chunk, with none. NVDA+Up arrow reads by line, so it says the indentation too, in either mode.
  A rich text editor (contenteditable) keeps its own, read by line in it, and no-break spaces (what typed leading
  spaces become there) are indentation wherever they start a line.
- **Unicode normalization:** `UnicodeNormalization` (NVDA's `unicodeNormalization`, on by default) normalises all of
  NVDA's speech after its symbols, as `textUtils.unicodeNormalize` does (NFKC, and the decorative letters NFKC keeps):
  "𝐁𝐨𝐥𝐝" is read "Bold", "ﬁ" "fi", "①" "1". Moving onto such a character spells what it normalises to, then
  "normalized" (`ReportNormalizedForCharacterNavigation`, on): "f i", "normalized". NVDA's is a three-way feature flag
  (`preset.NVDAUnicodeNormalization` / `SetNVDAUnicodeNormalization`: `NVDABoolFlagDefault`, `NVDABoolFlagDisabled`,
  `NVDABoolFlagEnabled`): `UnicodeNormalization` on is Default (Enabled) unless Enabled was chosen, off is Disabled.
  Default and Enabled both normalise; the Speech panel's "Unicode normalization" combo box and a bound
  speech_cycleUnicodeNormalization keep them apart.
- **Delayed character descriptions:** `DelayedCharacterDescriptions` (NVDA's `delayedCharacterDescriptions`, off; it
  has no default key) follows a character moved onto by character (browse mode, a field, review) with its
  description, after NVDA's second's pause, which the transcript doesn't show: "b", "Bravo". It gets no "cap", and a
  character with no description (a comma), or a typed one, gets none, as `getSingleCharDescription` has it.
- **Link type:** `ReportLinkType` (NVDA's `reportLinkType`, on) off leaves out "same page" for a link into the page,
  in browse mode and the Elements List, as `processAndLabelStates` drops `STATES_LINK_TYPE`.
- **Multi-select:** `ReportMultiSelect` (NVDA's `reportMultiSelect`, off) on says "multi-select" for an element
  Chromium gives the multiselectable state (`aria-multiselectable="true"`, a `<select multiple>`): a list box, tree
  or grid, on focus and in browse mode ("Fruit list multi-select"), never for an item, row, cell or check box.
- **Details:** `ReportDetails` (NVDA's `reportDetails`, on) off leaves out "has details" / "has comment" / "has foot
  note" where NVDA speaks an object: on focus, NVDA+Tab and the mouse entering it. NVDA's browse mode text speech
  (`getControlFieldSpeech`) doesn't check the setting, so reading, say all and quick navigation still say it.
- **aria-description:** `ReportAriaDescription` (NVDA's `reportAriaDescription`, on) has an `aria-description`, which
  Chromium marks with its description-from (`aria-description` takes it only when no `aria-describedby` gives one),
  read as an annotation: in browse mode by line, character and word and in say all ("button", "Saves the draft",
  "Save"), a layout element's (a `<span>`'s) too as the cursor enters it; and on focus, quick navigation, a focus
  ancestor and the mouse entering it even with `ReportObjectDescriptions` off. Any other description (an
  `aria-describedby`, a `title`) is spoken on focus and quick navigation only, with `ReportObjectDescriptions`, as
  `getControlFieldSpeech` has it: not by line or in say all.
- **Typing alerts:** `AlertForSpellingErrors` (NVDA's `alertForSpellingErrors`, on): in an editable field, a space or
  punctuation typed after a word whose last character has a spelling error marker plays NVDA's error sound,
  "(sound: text error)" (`EditableTextBase._reportErrorInPreviousWord`). The marker is a CSS `spelling-error` highlight
  (see NVDA+F), which only a rich text editor's text can have, or Chrome's spell checker's, set as the caret leaves the
  word, in a plain `<input>` or `<textarea>` too (a typed digit belongs to Chrome's word, which then isn't checked); not with `ReportSpellingErrors` off (whatever its
  `SpellingErrorReport`, braille alone included), nor in the off and on-demand speech modes. `BeepForLowercaseWithCapsLock` (NVDA's `beepForLowercaseWithCapslock`, on): a lowercase
  letter typed while Caps Lock is on beeps, "(sound: lowercase with caps lock beep)". Caps Lock is a `press` of
  `CapsLock` on its own (NVDA's modifier keys are the Insert keys by default): NVDA says "caps lock on" / "caps lock off" (not in sleep mode), VoiceOver too in any NVDA mode (unless `VoiceOverCapsLockOff`),
  or, with `CapsLockNVDAKey`, `CapsLock` pressed twice in one batch (the second press; NVDA alone says it),
  and while it is on a letter key types the other case, as in Windows (`a` types "A", `Shift+a` "a"); `type` types
  its text as given.
- **Speech interrupt, typing echo and symbol level:** `SpeechInterruptForCharacters` and `SpeechInterruptForEnter`
  (see cut-off speech), and `SpeakTypedCharacters`, `SpeakTypedWords` (`off`, `editControls` or `always`; "" is the
  default), `SpeakCommandKeys` and `SymbolLevel` (`none`, `some`, `most` or `all`), which NVDA+2, NVDA+3, NVDA+4 and
  NVDA+P change from there (see typing and the symbol level).
- **Selection length:** `MaxSelectionReportingLength` (NVDA's `speech.maxSelectionReportingLength`, 512; 0 is the
  default, else 1 to 10000): from that many characters on, a selection is reported by how many ("600 characters
  selected") instead of its text, as it changes, by NVDA+Shift+Up arrow (which spells only a shorter one) and for a
  field's preselected text on focus. Every character counts, as NVDA's `len(text)`: a field's line feeds too.
- **CLDR symbols:** `CLDRSymbols` (NVDA's `cldr` entry of `speech.symbolDictionaries`, on) off leaves emoji and the
  other characters only `cldr.dic` names as they are ("✅ Saved"), in English and a locale's `cldr.dic` alike
  (`nvdalocale.WithoutCLDR`); `symbols.dic`'s symbols are still named.
- **Repeated symbols:** `SymbolRepeatAnnounceThreshold` (NVDA's `speech.symbolRepeatAnnounceThreshold`, "Count
  repeated symbols from", 4; 0 is the default, else 1 to 100, or `NVDASymbolRepeatAnnounceOff` (-1) for NVDA's 0,
  off): a run of one symbol that long or longer is said as a count ("4 star"), a shorter one a symbol at a time (see
  the symbol level). NVDA+Control+C saves it, NVDA+Control+R goes back to it.
- **Windows OCR:** `OCRLanguage` (`uwpOcr.language`: "" by default, `en-US` once NVDA+R has run, the only
  language here), `OCRAutoRefresh` (`autoRefresh`, off) and `OCRAutoSayAllOnResult` (`autoSayAllOnResult`, off)
  change NVDA+R's Result document (see content recognition).
- **Screen curtain:** `ScreenCurtainWarnOnLoad` (`screenCurtain.warnOnLoad`, on: enabling the curtain asks first with
  NVDA's warning dialog) and `ScreenCurtainPlayToggleSounds` (`screenCurtain.playToggleSounds`, on: enabling and
  disabling it play its sounds), so a test can start with the warning or the sounds off (see the screen curtain, under
  Keys). Base-only, as NVDA's `[screenCurtain]` section is: no profile overrides them. VoiceOver hears none of it.
- **Input gestures:** `Gestures` (NVDA's `gestures.ini`, empty by default) binds keys to browse mode's unbound quick
  navigation scripts (see bindable quick navigation in the browse mode section), to `globalCommands`' unbound
  scripts and to NVDA's default-bound commands, and unbinds those commands' default keys (`"None"`). The Input Gestures dialog (below) changes them in a session; NVDA+Control+R and factory
  defaults keep them, as NVDA reloads `gestures.ini` as it is.
  - **The Input Gestures dialog** (`InputGesturesDialog`): the NVDA menu's Preferences > Input gestures... and the
    script `activateInputGesturesDialog` ("Shows the NVDA input gestures dialog"; `Gestures` binds it; "Action
    unavailable while a dialog requires a response" while a modal message box waits) open it, a window of NVDA's own
    (keys go to it, not the page; VoiceOver hears none of it). Opening it already open goes back to it; alongside
    another of NVDA's windows isn't simulated.
    - It lists the scripts a key can be given here, those `Gestures` binds: browse mode's quick navigation without a key
      (under "Browse mode"), `preset.NVDAGlobalScripts`, and NVDA's default-bound commands the simulation runs
      (`preset.NVDABoundScripts`, with documentBase's toggleIncludeLayoutTables and browseMode's activateLongDesc), each under its category ("Browse
      mode", "Document formatting", "System caret", "System status", …; `preset.NVDAScriptCategory`), with the user's
      gestures, then its default gestures ("NVDA+f7 (keyboard, all layouts)" under the Elements List). Removing a
      default gesture saves it as `"None"` on OK, which unbinds it; adding it back drops the `"None"`. A user gesture hides the default for its key only in the same class (NVDA keys them per class); `Gestures` holds one script per key, so the dialog refuses to remove a default whose key is bound to a script of another class (and to give a key whose default is removed, saved or in this dialog, to one). NVDA's other
      scripts, whose keys aren't simulated as bindable (validation refuses them), aren't listed; "Emulated system keyboard keys" lists the braille keyboard's modifier toggles alone (not the
      system keys NVDA lets a gesture emulate). Its controls: the "Filter by:" edit,
      the tree, "Add", "Change", "Remove" and "Reset to factory defaults", then OK and Cancel.
    - The tree (`_GesturesTree`) has the focus as it opens, on its first category (a tree view takes its first item as
      it gets the focus with none selected): categories in their names' order, each script by its description ("moves to
      the next article"), its gestures under it as `{main} ({source})` ("NVDA+shift+j (keyboard, all layouts)", "j
      (desktop keyboard)"). NVDA reads a tree view item's name, collapsed or expanded, its place and its level ("level 2"
      first when it changed). The arrows, Home and End move; Right arrow expands or goes to the first child, Left arrow
      collapses or goes to the parent. Delete removes the selected gesture; Enter, the Applications key and Shift+F10 pop
      up its context menu (NVDA 2026.3: "Add" on a script, "Change" and "Remove" on a gesture, none on a category),
      "context menu" as it opens, its items with their letters. Page Up and Page Down move by a page of ten items shown,
      stopping at either end, and typing selects the next item shown (expanded) whose text (a category's name, a
      script's description, a gesture's text) starts with the letters typed together, or with the same letter again
      (the tree view's incremental search; it beeps with no match); NVDA reads the item as for the arrows.
    - The filter lists the scripts whose description has every word typed, ignoring case, a category then read "Browse
      mode (1 result)" / "(3 results)"; typing unselects the tree and collapses it, but expands every category when 10
      or fewer scripts are listed. Add is enabled on a script, Change and Remove on a gesture, none of them while a
      gesture is being entered.
    - Add puts "Enter input gesture:" last under the script, selected and focused, and NVDA takes the next key that
      isn't a modifier on its own (inputCore's capture function: before any of NVDA's commands, so Tab, Enter, Escape
      and NVDA's keys are taken too, and the key doesn't reach the page). A popup menu then names its two ids, the
      keyboard layout's and every layout's ("j (desktop keyboard)", "j (keyboard, all layouts)"; ids `kb(desktop):j`
      and `kb:j`, normalized as NVDA does: `kb:alt+j+nvda`): Enter chooses, Escape (or Enter with nothing highlighted)
      takes the first. The gesture takes the pending item's place, selected. A key the script has already opens
      "Gesture already assigned" ("This gesture is already assigned to this script."), and NVDA waits for a key again.
      Change takes the selected gesture away and waits for its replacement; Remove takes it away, the next one (or the
      one before, or its script) then selected.
    - Reset to factory defaults asks first ("Reset gestures", "Are you sure you want to reset all gestures to their
      factory defaults? …", No the default); Yes clears `Gestures` and saves that at once, whatever OK or Cancel then
      does, the tree listing every script again, unfiltered.
    - OK (Enter, but in the tree) saves the gestures removed and added to `NVDASettings.Gestures` (NVDA's
      `gestures.ini`): from the next key on they work as a preset's do, in browse mode, input help and NVDA's global
      commands. A key binds one script here: a key another script had is the new script's. A layout's gesture
      (`kb(laptop):j`) works in that layout only, and before an every-layout one for the same key, as NVDA looks a
      gesture's ids up in turn (a preset still gives only `kb:` ids). Cancel (Escape or Alt+F4) drops the changes. Saving never
      fails here: "Error saving user defined gestures" isn't simulated. NVDA's global commands that don't look at the
      page, NVDA+N, NVDA+Q, the report commands, input help and sleep work there as in its settings dialog, but for a
      key being entered.
- **Configuration profiles:** `Profiles` (NVDA's `profiles/*.ini` with `profileTriggers.ini`, none by default) are
  NVDA's configuration profiles: each `preset.NVDAProfile` has a `Name`, its `Settings` and the settings it overrides,
  `Override` (by field name, or an inert setting's key; `preset.NVDAProfileKeys` lists those a profile can have:
  not the speech dictionaries, user symbols, gestures, math or NVDA's base-only sections such as General's language
  and the screen curtain's),
  and `Triggers`, `"app:chrome"` (`preset.NVDATriggerChrome`, the current application) or `"sayAll"`
  (`preset.NVDATriggerSayAll`). Validation refuses an empty name, one with a character a file name can't have
  (`\/:*?"<>|`), a name twice (ignoring case), an unknown or repeated key, an unknown trigger or one two profiles share,
  a profile with profiles of its own, and settings that, over the normal configuration, wouldn't be valid. See NVDA's
  configuration profiles (after NVDA's saved configuration).

Five keys toggle settings in every mode, as NVDA's `globalCommands` do:
- **NVDA+5:** live regions ("report dynamic content changes off").
- **NVDA+6:** whether the browse mode cursor moves the review cursor ("caret moves review cursor off").
- **NVDA+7:** whether focus moves the navigator object ("focus moves navigator object off").
- **NVDA+U:** cycles progress bar updates: beeps (the default), then beeps and speech, none, and speech ("Beep and speak
  progress bar updates").
- **NVDA+M:** mouse tracking ("Mouse tracking off").

**The mouse** (NVDA's `mouseHandler` and `NVDAObject.event_mouseMove`). The `hover` action moves the pointer as a user
moving the mouse would, and with mouse tracking on NVDA speaks the text under it, as plain text: in the object under the
pointer (the nearest one Chromium doesn't ignore), the paragraph at the point, cut at the objects inside it, as NVDA's
IAccessible2 mouse chunk is. Over "Read the terms first." that is "Read the" before the link, "terms" on it, and
"first." after it; over a button, its text. It speaks only when that chunk changes, cutting off what NVDA was saying.
The other mouse actions (`click`, `mouseDown`, …) don't move the pointer NVDA watches, as Chrome's injected input doesn't,
so they say nothing of their own. Numpad Slash / Numpad Star (laptop NVDA+[ / NVDA+]) click the left / right button where
the pointer is ("Left click" / "Right click"), and with Shift hold it down or let it go ("Left mouse button lock" /
"unlock", "Right mouse button locked" / "unlocked"). NVDA+Numpad Slash (laptop NVDA+Shift+M,
`moveMouseToNavigatorObject`) moves the pointer to the review position's start (the top left of the object or element
the review cursor is in), which mouse tracking then hears; NVDA+Numpad Star (laptop NVDA+Shift+N,
`moveNavigatorObjectToMouse`) says "Move navigator object to mouse" and makes the object under the pointer the navigator
object, speaking it. With `ReportObjectRoleOnMouseEnter` on (NVDA's `reportObjectRoleOnMouseEnter`, off by default), an
object the pointer enters says its role and states first, without its name, value or level (`OutputReason.MOUSE`):
"heading", "Search". With `AudioCoordinatesOnMouseMove` on ("Play audio coordinates when mouse moves"; the unbound
toggleMouseAudioCoordinates script toggles it), NVDA beeps first (`mouseHandler.playAudioCoordinates`), before
anything it says of the move: a 40 ms tone, recorded as "(sound: audio coordinates 697 Hz, left 80, right 4)". Its
pitch is the pointer's height on the screen, from 220 Hz at the bottom to 880 Hz at the top, and its left and right
volumes, 85 between them, its place across, in screen pixels (the page's place on the simulated screen, its frame and
device pixel ratio, as Chromium gives NVDA locations). With `AudioCoordinatesDetectBrightness` on, both volumes are
scaled by the grey of the pixel 3 up and left of the pointer, from a tenth on black to whole on white (a pixel
outside the page's viewport is taken at its nearest edge). The beep is a tone, not speech: it plays in every speech
mode and nothing cuts it off. It plays as the hover moves the pointer with mouse tracking on, and on NVDA+Numpad Slash
even with tracking off (the script runs `executeMouseMoveEvent` itself); never asleep, and never for the clicks or
NVDA+Numpad Star, which don't move the pointer. VoiceOver hears none of it.

With `ReportMouseShapeChanges` on ("Report mouse shape changes", NVDA's `reportMouseShapeChanges`, off by default),
NVDA says the pointer's shape when it changes: "Edit cursor" as the hover or NVDA+Numpad Slash moves it onto text,
"Unknown cursor" onto a link, "Normal cursor" onto the arrow. At each move the simulation reads the CSS `cursor` of the
element under the pointer (`auto` resolved as Blink does: the I-beam over an editable element or over text that can be
selected, else the arrow; the vertical-text cursor instead of the I-beam in a vertical `writing-mode`), takes the Windows cursor Chrome shows for it (`ui/base/win/win_cursor_factory.cc`), and
that cursor's name as the Windows cursor object's accName gives it to NVDA (`IAccessibleHandler` passes the cursor's
nameChange to `mouseHandler.updateMouseShape`). A shape other than the last one becomes the last one, with the setting
off too (`curMouseShape`), and with the setting on NVDA says "<name> cursor" (`_reportShape`'s `ui.message`, 100 ms
later, so after what mouse tracking says of the move); the same shape again says nothing. Nothing on that path checks
mouse tracking or sleep mode, so it is said with tracking off and asleep too. The message comes from a timer, not a
script, so on-demand speech mode drops it and beeps mode beeps. VoiceOver hears none of it. The names, in one table
(`session`'s `mouseShapeNames`), are oleacc's from Microsoft's MSAA Cursor reference
(https://learn.microsoft.com/en-us/windows/win32/winauto/cursor): "Normal" (the arrow: `default`, `auto` off text,
`context-menu`), "Edit" (the I-beam: `text`, `auto` over text), "Wait", "App start" (`progress`), "Help", "Graphic"
(`crosshair`), "Move" (`move`, `all-scroll`), "Forbidden" (`not-allowed`, `no-drop`), "Vertical size", "Horizontal
size", "NESW size" and "NWSE size" (the resize cursors), and "Unknown" for every other cursor: the hand Chrome shows for
`pointer` (links), which that table leaves out (NVDA's issue #3519 hears "unknown cursor" over a link), the cursors
Chrome draws itself (`col-resize`, `row-resize`, `vertical-text`, `cell`, `zoom-in`, `zoom-out`, `grab`, `grabbing`,
`copy`, `alias`) and a `url()` cursor. `cursor: none` hides the pointer and loads no cursor, so NVDA hears an empty name, which it ignores: nothing is said and the last shape stays. Low confidence: neither NVDA's nor Chromium's source has these names (NV
Access's pages call the I-beam the "text cursor"), a localized Windows gives them in its language, and the shape is
read only as the simulation moves the pointer (not when the page changes under a still pointer), the first move
saying its shape even where Windows would have had it already.

In browse mode only (they're browse mode scripts), NVDA+V toggles `UseScreenLayout` ("Use screen layout off" / "on"),
and NVDA+F5 refreshes the buffer (`refreshBuffer`): "Refreshed", then the top line, the cursor there.

The agent's prompt explains the keys and progress beeps, and says how a preset's settings differ from NVDA's defaults.

**Browse mode.** In `Browse`, NVDA reads the page as NVDA users do, following NVDA's own source (`browseMode`,
`cursorManager`, the speech and presentation rules) with its defaults:

- **The virtual buffer:** the active tab as lines, built from Chromium's accessibility tree (what NVDA
  reads through Chrome) and each element's CSS `display` (a block starts a new line, inline content stays on it),
  wrapping at 100 characters (`NVDASettings.MaxLineLength`; `NVDAMaxLineLengthUnbounded`: no wrapping by length). A text's own line feeds (a `<pre>`'s, which Chromium keeps) break lines too, as NVDA's
  buffer does, so code reads line by line. A link, button, heading or form field is read as one piece, unless the 100-character limit cuts its text. The line it goes on to then says its role again with the rest of its text, as NVDA does. Its text is
  Chrome's hypertext, which NVDA's buffer copies: its text pieces as Chrome gives them, nothing added between them, apart
  only at a block child or a line break, white space then collapsed. So visually hidden (`sr-only`, out of flow) text
  runs on from the text before it, as layout drops the space next to it: `<a>Edit<span class="sr-only">revenue</span></a>`
  is "Editrevenue · same page · link" (VoiceOver reads the accessible name, "Edit revenue"). The name Chrome computed
  from that content isn't said again. A heading, link or other such field whose name is its content (no `aria-label`
  or `aria-labelledby`) and that holds a focusable element (a `role="button"` `<div>`, a link) has its content laid
  out as text and fields of their own inside it instead, as NVDA's buffer renders its children: the focusable element
  has its own place, so focus moving to it puts the cursor on it and Enter activates it. By line the heading comes
  first ("heading · level 1 · button · Rename"); on focus and quick navigation, its content first and then the heading
  ("Rename · button · heading · level 1"). One with an explicit name stays one piece, a focusable element in it out of
  the buffer, as in NVDA's. Iframes' documents
  (same-origin, cross-origin and `srcdoc` alike) are in it, inside their `<iframe>`, as in NVDA's Chrome buffer: an
  iframe is a frame container ("Pay frame" entering it, named by its `title`, "out of frame" leaving), and its
  document is layout. Reading, quick navigation, selection (native selection selects in the frame's own document),
  activation and the report commands all reach into them. Highlighted text (`<mark>`, Chrome's IA2_ROLE_MARK, NVDA's
  marked content, with `reportHighlight` on by default) is a container read within its line: "Read the highlighted
  noted out of highlighted text".
- **The page scrolls to the cursor** (`BrowseModeDocumentTreeInterceptor._set_selection`): on every collapsed caret
  move but a focus move, NVDA scrolls the object at the cursor's start into view (`scrollIntoView`, IA2
  `scrollTo(IA2_SCROLL_TYPE_ANYWHERE)`, which Chromium runs as `ScrollToNode(ScrollType::Anywhere)`, scrolling only
  when it isn't in view), unless that object is the document itself. Here that is the nearest buffer node with a DOM
  node at the cursor's line and offset, scrolled with `DOM.scrollIntoViewIfNeeded`, best effort (NVDA only logs a
  failure): after the movement keys (by character, word, line, sentence, paragraph, page, Home / End, Control+Home /
  End, even at the document's edge), quick navigation (with the keys you bind to NVDA's other quick navigation
  scripts), the container keys, table navigation, NVDA+F3 / NVDA+Shift+F3 and the Find dialog's match, the Elements
  List's "Move to". NVDA says nothing of it (`programmaticScrollMayFireEvent` is False for Chrome); what the page does
  in response (an `IntersectionObserver` loading items, infinite scroll, a live region) is heard as any page change,
  and the next key reads the buffer as it then is. A selection (Shift with a movement key) doesn't scroll, nor does a
  move by focus (Tab, focus entering the document: Chrome scrolls focus itself), activation (Enter / Space; a same-page
  link's target is Blink's own scroll, see **Same-page links**), sleep mode, a mode with no browse mode document, or
  say all (it moves the caret with `updateCaret`, which only stores the offsets, not `_set_selection`). NVDA+R and the
  mouse-position commands then work on the viewport the cursor brought into view. VoiceOver, on in any NVDA mode, says
  nothing of NVDA's cursor; a page change made then is heard as any other, its own cursor and its
  scrolling unchanged.
- **Text markers** (speech's `getFormatFieldSpeech`, with `reportSpellingErrors2` and `reportHighlight` on by default):
  text under the page's CSS highlights and Chrome's spell checker's markers (see NVDA+F) is read as NVDA reads Chromium's markers, compared with where its
  speech last ended (its format field cache, kept with the document): entering a spelling or grammar error it says
  "spelling error" / "grammar error" before the text ("I saw spelling error teh cat"), and leaving one "out of spelling
  error" only moving by character or word; entering another highlight "marked", leaving it "not marked", the next line
  included. Moving by paragraph reads no spelling or grammar errors, as NVDA leaves them out there; highlights still.
- **Clickable** (speech's `reportClickable`, on by default): entering an element Chromium gives the "click" action
  says "clickable" before its text ("clickable", "Open settings" for a `<div onclick>`). Chromium gives it to an
  element that responds to mouse clicks itself (a click, mousedown or mouseup listener, the contenteditable element, not
  its content; DOMSnapshot's `isClickable`) when its role has no action of its own: a link jumps, a button presses, a check box checks, a text
  field activates, so those never say it, and a `<label>` has no action. Only the outermost clickable entered speaks,
  until text breaks the run, and
  only when it is otherwise layout: a clickable heading says "heading" and keeps those inside it quiet.
- **Descriptions** (speech's `getControlFieldSpeech`): an element's description (`aria-describedby`'s text, a `title`
  the name didn't use) is said after its value on quick navigation and focus only, with `reportObjectDescriptions` on
  ("Name", "edit", "Enter your full name" by F), not by line, in say all or by character or word ("Name", "edit"). An
  `aria-description` (NVDA's `reportAriaDescription`, on by default, whatever `reportObjectDescriptions` says) is said
  for those too, and entering an element NVDA otherwise doesn't announce: "Visit", "capital of France", "Paris" for
  `Visit <span aria-description="capital of France">Paris</span>`. Chromium takes `aria-describedby` first, then
  `aria-description`, then `title`, and sets the IA2 `description-from` attribute to `aria-description` only for it, which
  is how NVDA tells it apart. A description that is the element's text isn't repeated (one equal to its name is).
- **Reading keys** (the `press` action): ArrowDown / ArrowUp read the next / previous line (at either end, the same line
  again), ArrowRight / ArrowLeft a character, Control+ArrowRight / Control+ArrowLeft a word, Home / End the line's
  first / last character, PageDown / PageUp move 25 lines (`NVDASettings.LinesPerPage`), Control+Home / Control+End go to the top / bottom.
  A word is NVDA's (`OffsetsTextInfo._getWordOffsets`, its `WordSegmenter` as the Document Navigation panel's Word
  Segmentation Standard picks it), NUL and no-break spaces taken as spaces, clipped to the field (text node, link,
  button) it is in (`VirtualBufferTextInfo._getWordOffsets`). By default it is ICU's (`calculateWordOffsets`): ICU's word
  boundaries, the spaces after a word kept with it. They are Unicode's (UAX #29) with ICU's dictionaries: Thai, Lao, Khmer
  and Burmese are read a dictionary word at a time ("สวัสดีครับ" is "สวัสดี", "ครับ"), and so are ideographs and kana
  ("我们是中国人" is "我们", "是", "中国人"; "日本語のテキスト" is "日本語", "の", "テキスト"). So punctuation is a word of its own:
  on "Hello, world." Control+ArrowRight from the start says "comma", "world", "dot"; "e-mail" is "e", "dash", "mail";
  "don't" and "example.com" are one word each. A word whose text (stripped) is one character is spelled, as
  `getTextInfoSpeech` does ("comma", not ","), in its language. NVDA's Chinese segmenter (cppjieba) cuts the words once
  it is loaded, which NVDA does at start and on NVDA+Control+R with the standard Chinese or a Chinese language, and when the Document Navigation panel is saved (OK) with Chinese;
  it stays loaded after. Then Chinese takes its words for every line (the spaces a word of their own: "Hello", ",", " ",
  "world", "."), and Automatic (the default) for a line with ideographs and no kana ("我们", "是", "中国", "人"). Unicode
  (ICU) always takes ICU's. Legacy (Uniscribe), Windows' own word breaker (`ScriptBreak`, native code with no port), isn't
  simulated: it is kept but words follow ICU, as closing the dialog says. The ICU and cppjieba code is ported to Go with
  their dictionaries (`wordseg`, `session/wordseg.go`).
  Moving by character or word says, before the character or word, the fields it leaves and enters (speech's
  `extraDetail`): "out of link" or "out of main landmark" for each one left, then what each one entered is, without
  its text ("same page link", "list with 2 items"). A list item counts here as it doesn't by line: "list item",
  "level 2" in a nested list.
  NVDA+ArrowDown reads to the end of the page (say all, however long), by reading chunk: a sentence (NVDA's default
  `sayAllReadingUnit`), the first from the cursor on, each within its paragraph (across wrapped lines), leaving the
  cursor at the last one's start; `SayAllReadingUnit` set to `paragraph` or `line` reads a paragraph or a line (the
  buffer's, wrapped at 100 characters) at a time instead, in browse mode, the review cursor's say all and a focused
  field (where a paragraph is a line of the field). NVDA moves
  its cursor to each chunk as it starts saying it, so a key pressed in the same `Perform` cuts say all off before any
  of it was heard and leaves the cursor where say all started (after a `wait`, or in a later `Perform`, it was heard
  to the end). With `AllowSkimReadingInSayAll` on (NVDA's `allowSkimReadingInSayAll`, off), such a key that moves the
  cursor (by line, page, paragraph or sentence, quick navigation, the container keys, NVDA+F3) is made without reading
  where it went, and say all goes on from there to the end, as NVDA's scripts with `resumeSayAllMode` do (a key that
  finds nothing still says so). In focus mode say all reads the focused text
  field instead (NVDA's caret object is then the focus): from its caret to its end, a sentence at a time (the default
  `sayAllReadingUnit`), none running past a line, blank ones silent, with no indentation, the caret left at the last
  chunk read. A rich text editor is read the same way from the virtual buffer, with the fields entered and left on the
  way ("list with 2 items bullet One"), in the editor's speech state. A focus with no text caret has nothing to read.
  Cut off by a key in the same `Perform`, say all leaves the field's caret (and the editor's speech state) where it
  started, as in browse mode; with `AllowSkimReadingInSayAll`, a move by line, paragraph, page or sentence there (Up
  and Down arrow, Page Up and Down, Control with Up, Down, Home or End, Alt with Up or Down) moves the caret unread
  and say all goes on from it.
  A live region that speaks while say all is still being said (until the next `Perform`,
  or a `wait`) is spoken within it, as NVDA's speech priorities have it: an assertive one after the sentence being
  said, a polite one after the ten say all has queued ahead, say all going on after each. NVDA's modifier is written `NVDA+`
  or as the key it is, as NVDA's Select NVDA Modifier Keys have them: `Insert+` with `NVDASettings.InsertNVDAKey` and
  `Numpad0+` (Num Lock off) with `NumpadInsertNVDAKey` (both on by default), `CapsLock+` with `CapsLockNVDAKey` (off
  by default, as in NVDA); with that key no NVDA key, the key is pressed, then the other (but `CapsLock+` is `VO+` when `Preset.VoiceOverModifier` makes Caps Lock VoiceOver's: see Caps Lock as VO): `CapsLock+T` is a Caps Lock
  press, then T, and `Insert+T` an Insert press (which reaches the page), then T, as Windows gets them; VoiceOver hears
  them as any page key, and NVDA as any keys
  (see the toggle keys).
- **Paragraphs and sentences** (cursorManager's `moveByParagraph` and `moveBySentence`): Control+ArrowDown /
  Control+ArrowUp go to the start of the next / previous paragraph and read all of it. NVDA's default paragraph style
  ("application") uses the buffer's paragraph: a line without the 100-character wrapping. From the middle of a
  paragraph, Control+ArrowUp goes to the previous one, not this one's start. Alt+ArrowDown / Alt+ArrowUp do the same
  by sentence. Sentences are ICU's (UAX #29, through `rivo/uniseg`) within each paragraph, so a heading or list item
  is a sentence of its own, and "e.g. for" doesn't end one. At either end of the document, the cursor stays and NVDA
  reads its paragraph or sentence again. A link a sentence starts or ends inside is read whole.
  `NVDASettings.ParagraphStyle` (NVDA's `paragraphStyle`; no key cycles it) is `application` by default;
  `singleLineBreak` moves the same in browse mode; `multiLineBreak` moves between runs of lines separated by a blank
  line (an empty table cell's, say), as NVDA's `moveToMultiLineBreakParagraph` does, reading the run as plain text
  ("B Three"), or says "No next paragraph" / "No previous paragraph" when there is none, as on most pages. In a
  focused text field both styles move by the field's own lines (see NVDA in an editable field).
- **Expanding a control** (browseMode's `collapseOrExpandControl`): when the innermost focusable element at the cursor
  takes Alt+ArrowDown / Alt+ArrowUp itself (a widget NVDA can't operate in browse mode, such as a combo box, or one
  that is collapsed or expanded, has auto complete or a popup), NVDA focuses it, silently as the focus is at its
  cursor, and hands it the key instead of moving by sentence. A collapsed one puts NVDA in focus mode, with its sound,
  and focus landing on it again next (its list closed) brings NVDA back to browse mode; any other focus event first,
  the document's when focus is lost included, forgets it (`currentExpandedControl`).
- **Quick navigation:** H (heading), 1–9 (heading of that level, as since NVDA 2025.2), K (link), F (form field), E (edit field), B (button),
  X (check box), R (radio button), C (combo box), L (list), I (list item), G (graphic), D (landmark), T (table),
  S (separator), Q (block quote); with Shift, backwards. When there is none: "no next heading", "no previous link", ….
  X, B and F match what NVDA's Chrome buffer searches find (`gecko_ia2.py`), by the IAccessible2 roles Chromium gives
  it: X a check box or a switch (any, read-only too); B a button or a switch (Chromium's toggle button); F a button,
  check box, radio button, switch, tab, list box or tree that isn't read-only (`aria-readonly`, which a button, tab or
  tree ignores, as Chromium does), any text field or combo box, and an editable root (a contenteditable editor, a
  number input). F skips a slider, a check or radio menu item, a spin button that isn't editable and a tree grid. B and
  F skip a colour input (`<input type="color">`, IA2_ROLE_COLOR_CHOOSER, though `Focused` reports it as a button), as F
  does a date or time input.
  G skips an image map (an `<img usemap>` with its `<map>`, IA2_ROLE_IMAGE_MAP, not ROLE_SYSTEM_GRAPHIC). The Elements
  List's Buttons and Form fields lists are the same. L finds a list, a list box and a `<dl>` description list
  (Chromium's ROLE_SYSTEM_LIST for each); entering a `<dl>` says "list with 4 items" as for any list, its items its
  `<dt>`s and `<dd>`s, and leaving it "out of list".
- **Container keys** (NVDA's `moveToStartOfContainer` / `movePastEndOfContainer`): `<` (Shift+,) moves to the start of
  the innermost container around the cursor, and `,` just past its end. A container is a field NVDA presents as one (a
  list, table, block quote, frame, named grouping or region, …; lists, tables, block quotes and frames even with their
  reporting off) or a landmark. NVDA reads the line it lands on as a focus change does, with no "out of …" for the
  container left ("Search", "heading", "level 2"). Past a container that ends the page, it says "Bottom" and lands on
  the last character.
  Outside any container, it says "Not in a container".
  The rarer ones, as NVDA's Chrome buffer searches:
  - **M (frame):** an iframe, read as the frame and its first line.
  - **O (embedded object):** an `<embed>`, `<object>`, `<applet>`, `<audio>`, `<video>` or `<figure>`, or an
    `application`, `dialog` or `alertdialog`.
  - **A (annotation):** inserted and deleted content (`<ins>` / `<del>`, or the `insertion` / `deletion` roles), which
    NVDA reads as "inserted" / "deleted" fields ("old", "deleted").
  - **V / U:** a visited / unvisited link.
  - **P (text paragraph):** the next paragraph whose text ends a sentence, by NVDA's default `textParagraphRegex`: a
    full stop or ellipsis after a word character that isn't a decimal digit (a letter, `_`, or a number such as "²" or
    "Ⅻ"; not a mark, so not after "كتابٌ"), perhaps in quotes or brackets or before a "[3]", then a space,
    a no-break space, line break or the end; a question or exclamation mark; or CJK full-width punctuation. Another
    pattern (`NVDASettings.TextParagraphRegex`, the Advanced panel's "Regular expression for text paragraph navigation";
    "" for the default, `preset.NVDADefaultTextParagraphRegex`) finds the paragraphs it matches anywhere in (`re.search`).
    It runs on `regexp2` (.NET syntax), which reads Python's lookarounds, classes and quantifiers alike; before compiling,
    `\w`, `\W`, `\b` and `\B` (in and out of character classes) are rewritten to Python `re`'s word characters (letters,
    Nd, Nl, No and `_`, no marks; `regexp2`'s own are .NET's L, Mn, Nd and Pc) and Python's named groups
    `(?P<name>…)` and `(?P=name)` to .NET's. What still differs: `\N{NAME}` (a Unicode name escape) is refused here
    though Python reads it; `\x{00A0}` and `\p{…}` are read here though Python refuses them; `\Z` also matches before a
    final line break here, at the very end only in Python; and other constructs only one of the two has. It is read whole, as a caret
    move reads it, and tested against the page's own text runs, so "new." is a sentence's end.
  - **N (past a block of links):** the text after a link that runs at least 30 characters before the next link
    (`NOT_LINK_BLOCK_MIN_LEN`), read from there to the end of its line ("no more text after a block of links").
  - **W (error):** "Not supported in this document". Chrome's buffer has no search for errors, which are text markers
    there, not elements.
- **Bindable quick navigation (Input Gestures):** browse mode's quick navigation scripts NVDA binds no key to
  (`browseMode.py`'s `addQuickNav` with `key=None`) get keys from `NVDASettings.Gestures`, as NVDA's Input Gestures
  dialog gives them: a key, as NVDA's gesture id names it (`"kb:j"`, `"kb:shift+j"`, `"kb:nvda+alt+a"`; `kb:` may be
  left out, modifiers are `nvda`, `ctrl` / `control`, `alt`, `shift`, `windows`), to a script, `next` or `previous`
  and the item type capitalised (`"nextArticle"`, `"previousToggleButton"`). Validation rejects anything else, and
  keys for other devices or one keyboard layout only (`kb(laptop):`). In a session the simulated Input Gestures
  dialog binds them as a user does (see Input gestures in the settings section), a key for one keyboard layout
  too. In browse mode such a key runs its script before
  anything else does: a letter's own quick navigation, or an NVDA command (NVDA asks the browse mode document first;
  the sleep mode key and input help come before it);
  with single letter navigation off, a bound character key reaches the page; in focus mode the bindings don't apply.
  Input help says the script's description ("moves to the next article"), and the agent's prompt lists the bindings.
  The items, as NVDA's Chrome buffer finds them (`gecko_ia2.py`'s `_searchableAttribsForNodeType`, by the IA2 role
  Chromium gives, or its MSAA role when it gives none), each with its own messages ("no next article", "no previous
  toggle button"):
  - **slider:** a slider (`<input type="range">`, `role="slider"`).
  - **clickable** ("clickable element"): an element with Chromium's click action (as `ReportClickable` says
    "clickable"), read by line (its `readUnit`): from its start to the end of its line.
  - **article:** an element with `role="article"`. Chromium gives a native `<article>` no `xml-roles`, so NVDA
    doesn't find one.
  - **grouping:** a named `role="group"` or `role="radiogroup"`, or a named `<fieldset>` (its `<legend>`).
  - **tab:** a tab.
  - **figure:** a `<figure>` or `role="figure"` (gecko_ia2's role branch is keyed `Iaccessible::role`, which never
    matches, so a plain grouping doesn't count).
  - **menuItem** ("menu item"): a `menuitem` (not a check or radio menu item, which have IA2 roles of their own), or a
    menu button (a button with `aria-haspopup` other than `dialog`, Chromium's pop-up button).
  - **toggleButton** ("toggle button"): a button with `aria-pressed`, or a switch.
  - **progressBar** ("progress bar"): a progress bar or a `<meter>`.
  - **math** ("math formula"): `<math>` or `role="math"`, read as "math" and MathCAT's speech (see the math paragraph);
    not `role="math"` on an `<img>`, a graphic in NVDA's buffer.
  - **verticalParagraph** ("vertically aligned paragraph"): the next paragraph whose left edge on screen is the
    current one's (`_iterSimilarParagraph` with `info.location[0]`): the left edge of the object at the paragraph's
    start (its element: a `<p>`, a link; not an inline element Chromium leaves out, as a `<b>`), in screen pixels as
    NVDA+Numpad Delete takes them. A paragraph with no location matches one with none. Read as the caret's paragraph,
    as P reads one.
  - **sameStyle** / **differentStyle** ("same style text", "different style text"; their messages capitalised: "No
    next same style text"): `_iterTextStyle`. From the style of the text at the cursor (going back, of the character at
    it), past the rest of the text in that style, across paragraphs, to the next run of text in the same style, or in
    another, read whole as the caret's text is; a run reaching its paragraph's end (or start, going back) goes on into
    the next paragraphs while their text keeps its style. At most 1000 paragraphs are searched, as NVDA does. A style is
    browseMode's `STYLE_ATTRIBUTES`: font, size, color, background color, bold, italic, underline, strikethrough and
    marked (a highlight, or text in a `<mark>`). NVDA turns every font setting on for it, so the formatting is NVDA+F's,
    taken from the page when no font setting is on; nothing more is spoken. Text with no text attributes of its own
    (an image's name, a control with no text) has an empty style.
  - **reference:** "Not supported in this document": references are Word's; Chrome's buffer has no search for them.

  Every item but clickable and verticalParagraph is read whole, as NVDA reads one with no `readUnit`.
  VoiceOver's Quick Nav is separate and unchanged.

  `NVDASettings.Gestures` also binds globalCommands' scripts NVDA ships without a key whose feature the simulation
  has (`preset.NVDAGlobalScripts`), named as gestures.ini's `[globalCommands.GlobalCommands]` section names them, the
  script's name without `script_` (`"kb:nvda+alt+l": "toggleReportLinks"`). A setting's script changes its setting
  and says its own message, as `globalCommands.py` words it:
  - **On / off** ("report links off" / "report links on"): toggleReportLinks, toggleReportHeadings, toggleReportLists,
    toggleReportTables, toggleReportTableCellCoords ("report table cell coordinates"), toggleReportGraphics,
    toggleReportLandmarks ("report landmarks and regions"), toggleReportArticles, toggleReportFrames,
    toggleReportFigures ("report figures and captions"), toggleReportClickable ("report if clickable"),
    toggleReportGroupings, toggleReportBlockQuotes, toggleReportFontName, toggleReportFontSize,
    toggleReportSuperscriptsAndSubscripts, toggleReportRevisions, toggleReportHighlightedText ("report highlighted"),
    toggleReportColor ("report colors"), toggleReportAlignment, toggleReportParagraphIndentation,
    toggleignoreBlankLinesForReportLineIndentation ("Ignore blank lines for line indentation reporting on"),
    toggleDelayedCharacterDescriptions ("delayed character descriptions on"), toggleReportCLDR ("report CLDR
    characters on", `CLDRSymbols`), toggleSimpleReviewMode ("Simple review mode off" / "Simple review mode on",
    `SimpleReviewMode`), toggleMouseAudioCoordinates ("Mouse audio coordinates on" / "Mouse audio coordinates off",
    `AudioCoordinatesOnMouseMove`). toggleReportLinkType says "Report link type on" / "off", and with report links off "The report
    links setting must be enabled to toggle report link type", changing nothing.
  - **Inert on / off** (`preset.NVDAInertSettings`, changing nothing said in a page: only the message is heard):
    toggleReportEmphasis ("report emphasis on" / "report emphasis off"), toggleReportStyle ("report style"),
    toggleReportPage ("report pages"), toggleReportLineNumber ("report line numbers"), toggleReportLineSpacing ("report
    line spacing"), toggleReportComments ("report comments"); the settings dialog's check boxes show the new value.
  - **Cycles:** toggleReportFontAttributes (off, speech, braille, speech and braille: "Do not report font attributes",
    "Speak font attributes", "Braille font attributes", "Speak and braille font attributes"; `ReportFontAttributes`
    is its speech, the braille bit kept beside it, as the settings dialog's combo box shows it);
    toggleReportSpellingErrors ("Report errors Off" / "Speech" / "Sound" / "Speech and sound", the braille bit kept
    as it was: `NVDASpellingBraille` alone goes to speech and braille, and back to braille alone, never off);
    toggleReportLineIndentation ("Report line indentation Off" / "Speech" / "Tones" / "Both Speech and Tones");
    toggleReportTableHeaders ("Report table headers Off" / "Rows and columns" / "Rows" / "Columns", in that order);
    cycleSpeechAutomaticLanguageSwitching ("Automatic language switching on", "Automatic language and dialect
    switching on", "Automatic language switching off"); toggleMouseTextResolution ("Mouse text unit resolution
    character", then word, line, paragraph); cycleParagraphStyle ("Handled by application", "Single line break",
    "Multi line break", never back to the default); speech_cycleUnicodeNormalization ("Speech Unicode normalization
    Disabled", "Speech Unicode normalization Enabled", "Speech Unicode normalization default (Enabled)", in that
    order, `BoolFlag`'s display strings; Default and Enabled both normalise); toggleReportCellBorders, inert
    ("Report cell borders Off" / "Styles" / "Both Colors and Styles", `ReportCellBorders`' display strings).
  - **toggleKeyboardLayout:** switches the keyboard layout between desktop and laptop, saying "laptop layout" /
    "desktop layout" (`keyboardHandler.KeyboardInputGesture.LAYOUTS`'s names). The laptop keys work from the next key
    on. Like NVDA's script it changes only the running configuration: NVDA+Control+C saves it, NVDA+Control+R goes
    back to the saved layout (`SetNVDAKeyboardLayout`'s, unless saved since).
  - **Windows OCR:** cycleOcrLanguage ("Cycles through the available languages for Windows OCR") moves
    `OCRLanguage` to the next of Windows OCR's languages (`uwpOcr.getLanguages()`; here English (United States),
    `en-US`, alone), or to the first when none is set, and says its name as `languageHandler.getLanguageDescription`
    gives it ("English (United States)"). toggleAutomaticRefreshOfRecogResult ("Toggle periodical refresh of a
    Windows OCR result") toggles `OCRAutoRefresh`, saying "Automatic refresh enabled" / "Automatic refresh
    disabled", and in a content recognition result with the focus schedules a recognition either way (see content
    recognition). Windows OCR is taken as available (`isUwpOcrAvailable`): "Windows OCR not available" is never said.
  - **Braille** (`SCRCAT_BRAILLE`, the Input Gestures dialog's Braille category; with or without
    `Preset.NVDABraille`): braille_toggleSpeakOnRouting toggles `BrailleSpeakOnRouting`, saying "Enabled speak
    character when routing cursor in text" / "Disabled speak character when routing cursor in text";
    toggleSpeakingOnNavigatingByUnit toggles `BrailleSpeakOnNavigatingByUnit` (`toggleBooleanValue`), saying "Speak
    when navigating by line or paragraph with braille on" / "… off"; braille_cycleShowMessages moves
    `BrailleShowMessages` to the next of Disabled, Use timeout and Show indefinitely, wrapping, saying "Braille show
    messages Show indefinitely" (`ShowMessages`' display strings). With the braille mode on speech output
    (NVDA+Alt+T) each changes nothing and says "Action unavailable while the braille mode is set to speech output"
    (`gui.blockAction.Context.BRAILLE_MODE_SPEECH_OUTPUT`), as NVDA+Control+T does.
    braille_toggleShowCursor toggles `BrailleShowCursor`, the display shown again with or without its cursor, saying
    "Braille cursor on" / "Braille cursor off"; braille_cycleCursorShape moves the tether's shape
    (`BrailleCursorShapeReview` tethered to review or automatically to the review cursor, else
    `BrailleCursorShapeFocus`) to the next of Dots 7 and 8, Dot 8 and All dots (Dot 8 from a shape not among them),
    saying "Braille cursor Dot 8", or "Braille cursor is turned off" with the cursor off, changing nothing;
    braille_cycleShowSelection moves `BrailleShowSelection` on (Default, Disabled, Enabled), the display shown again,
    saying "Braille show selection Disabled" / "Braille show selection default (Enabled)";
    braille_toggleFocusContextPresentation moves `BrailleFocusContextPresentation` to the next of changedContext, fill
    and scroll, the focus shown again with all its context, saying "Braille focus context presentation: always fill
    display" (its display string lower-cased); braille_cycleReviewRoutingMovesSystemCaret moves
    `BrailleReviewRoutingMovesSystemCaret` on (Default, Never, Only when tethered automatically, Always), saying
    "Braille move system caret when routing review cursor Never" / "… default (Never)", or with braille tethered to
    focus "Action unavailable. Braille is tethered to focus", changing nothing. These, as the three above, are blocked
    with the braille mode on speech output. braille_cycleUnicodeNormalization (never blocked) moves
    `BrailleUnicodeNormalization` on, saying "Braille Unicode normalization Enabled" / "… default (Disabled)".
    toggleReportSpellingErrorsInBraille (`SCRCAT_DOCUMENTFORMATTING`) toggles `reportSpellingErrors2`'s braille bit,
    saying "Report errors in braille on" / "… off"; braille only shows them with the Braille panel's Formatting display
    Tags (`BrailleFontFormattingDisplay`), as ⣋⠑⣙ … ⣋⡑⣙, from the next time the display's region is shown (the
    script leaves the display as it is).

  The others report something or open the settings dialog, changing nothing:
  - **readLineStartToCaret, readCaretToLineEnd** (NVDA 2027.2, `SCRCAT_SYSTEMCARET`): the line at the caret cut
    there, as NVDA+Up arrow reads the line: from its start up to the caret (the character at the caret left out), or
    from the caret to its end (that character included). In browse mode the browse mode cursor's line at its offset,
    with the fields and containers on it; otherwise the focused text field's line, as laid out, at its caret, or a rich
    text editor's with its fields. An empty part is "blank"; its leading white space is its indentation. Pressed twice
    it is spelled, three times with character descriptions. The cursor doesn't move. **review_readFromLineStart,
    review_readToLineEnd** (`SCRCAT_TEXTREVIEW`): the same from the review cursor, which stays (in Chrome's window
    too). Their descriptions are NVDA's ("Reads text from the beginning of the line up to the caret position. Pressing
    this key twice spells this text. …").
  - **Locations:** reportCaretLocation (NVDA+Numpad Delete's) and reportReviewCursorLocation (NVDA+Shift+Numpad
    Delete's): "Positioned at {x}, {y}"; reportCurrentNavigatorObjectLocation and reportFocusObjectLocation (the
    document's own box with nothing focused): the object's edges as parts of the screen ("Object edges positioned 2.0
    percent from left edge of screen, …"). With no location, "No location information".
  - **review_currentSymbol:** the symbol replacement of the character at the review cursor (`processSpeechSymbol`, in
    the character's language, else the synthesizer's, en_US), "and" for "&", or "No symbol replacement" for a character
    with none; pressed twice, a browseable message "Character: &" / "Replacement: and" titled "Expanded symbol
    (English (United States))".
  - **reportCaretLanguage:** the language of the character at the caret, browse mode's or the focused element's, as
    Chromium gives NVDA a text's language (its lang attribute, else its document's), named as
    `getLanguageDescription` names it: "English (United States)", or "German (not supported)" for a language the
    synthesizer has no voice for (OneCore: English and `OneCoreVoiceLanguages`; eSpeak NG: its languages; No speech:
    none), whatever `ReportNotSupportedLanguage` is; "Unknown language"
    for none. Pressed twice, a browseable message titled "Language at caret position". Its strings are in pgettext's
    "reportLanguage" context.
  - **Formatting:** reportFormattingAtCaret / showFormattingAtCaret speak, or show in a browseable message, NVDA+F's
    formatting; reportFormattingAtReview / showFormattingAtReview NVDA+Shift+F's, and reportFormatting is
    NVDA+Shift+F's own script (spoken, shown when pressed twice), on another key.
  - **reportLinkDestinationInWindow:** NVDA+K's link destination, in a browseable message at the first press ("Not a
    link." and "Link has no apparent destination" are still spoken).
  - **activatePrivacyAndSecuritySettings, activateReviewCursorDialog, activateDocumentNavigationDialog,
    activateMathSettings, activateWindowsOCRSettings, activateAdvancedSettings:** NVDA's settings dialog on its Privacy
    and Security ("Shows NVDA's privacy and security settings"), Review Cursor, Document Navigation, Math, Windows OCR
    or Advanced panel, spoken as NVDA+Control+V's panels are. activateBrailleSettingsDialog ("Shows NVDA's braille
    settings") and activateInputCompositionDialog ("Shows NVDA's input composition settings") open it on the Braille
    or Input Composition panel, focus on its first control. The other panels' commands (Vision, Remote Access, Add-on Store) are refused:
    their settings aren't simulated.
  - **activateDefaultDictionaryDialog, activateVoiceDictionaryDialog, activateTemporaryDictionaryDialog:** NVDA's
    speech dictionary dialog for that dictionary (see NVDA's speech dictionaries), blocked while a modal message box
    waits for an answer.
  - **activateSpeechSymbolsDialog** ("Shows the NVDA symbol pronunciation dialog"): NVDA's Punctuation/symbol
    pronunciation dialog (see NVDA's symbol level), blocked while a modal message box waits for an answer.
  - **activateInputGesturesDialog** ("Shows the NVDA input gestures dialog"): NVDA's Input Gestures dialog (see
    Input gestures in the settings section), blocked while a modal message box waits for an answer.
  - **mouseScrollUp, mouseScrollDown, mouseScrollLeft, mouseScrollRight** ("Scroll up at the mouse position", …,
    `SCRCAT_MOUSE`): one notch of the mouse wheel where the pointer is (`mouseHandler.scrollMouseWheel`, ±`WHEEL_DELTA`),
    the pointer the hover action and NVDA+Numpad Slash leave: a CDP `Input.dispatchMouseEvent` of type `mouseWheel`
    there, `deltaY` 100 down and −100 up, `deltaX` 100 right and −100 left (NVDA injects ±120, Chromium on Windows
    makes a notch 100 px with its default 3 lines; it turns Windows' vertical wheel round). NVDA says nothing itself
    (it ignores its own injected wheel event, and the pointer doesn't move, so mouse tracking hears nothing); what the
    page does with it (a scroll listener loading more, a live region) is heard as any page change. The result says
    whether the page scrolled there, or that nothing did (nothing to scroll that way, or the page cancelled the wheel
    event). An agent can trigger scroll-driven loading this way, as an NVDA user with such a binding would.
  - **reportActiveConfigurationProfile:** "{profileName} configuration profile active" for the profile being edited
    (the one on top of the stack), else "normal configuration profile active" (see NVDA's configuration profiles).
  - **toggleConfigProfileTriggers** ("Toggles disabling of all configuration profile triggers. Disabling remains in
    effect until NVDA is restarted"): "Configuration profile triggers disabled" / "Configuration profile triggers
    enabled" (see NVDA's configuration profiles).
  - **reportScreenCurtainState:** "Temporary Screen curtain, enabled until next restart", "Screen curtain enabled" or
    "Screen curtain disabled" (see the screen curtain, under Keys).
  - **braille_reportFormatting, braille_selectRange** (`SCRCAT_BRAILLE`): a braille display's routing scripts; a
    keyboard key has no braille cells (`gesture.cellIndexes`), so bound to one they do nothing.
  - **braille_toggleShift, braille_toggleControl, … braille_toggleControlAltShift** (`SCRCAT_KBEMU`, "Emulated
    system keyboard keys", `bypassInputHelp`): hold or let go of those modifiers for the next character typed on the
    braille keyboard, from a keyboard key too, in input help as well (see **NVDA braille display output**).

  With no page, those that need one say nothing. In on-demand speech mode the scripts `globalCommands.py` marks
  `speakOnDemand` speak (the line parts, the locations, review_currentSymbol, reportCaretLanguage, reportFormattingAtCaret,
  reportFormattingAtReview, reportFormatting, reportActiveConfigurationProfile and reportScreenCurtainState);
  the settings' scripts, showFormattingAtCaret, showFormattingAtReview, reportLinkDestinationInWindow, the mouse wheel's
  and the settings panels' don't (a browseable message's window opens either way).

  Such a key works in every mode NVDA takes keys in (the sleep mode key, input help, MathCAT's interaction and NVDA's
  own dialogs come first), its binding before NVDA's own command for the key (`getGlobalMapScripts`), after the browse
  mode document's and the focused object's, as `scriptHandler` asks them first: in browse mode a key the document has
  a script for (a quick navigation letter, an arrow, Enter, NVDA+F7) keeps it, and a character key with none is
  trapped (a beep) while `TrapNonCommandGestures` is on (`getAlternativeScript`'s `trapNonCommandGesture`); with
  trapping or single letter navigation off it runs its script. In focus mode it runs even in a text field, whose caret
  keys (arrows, Home, Backspace, …) keep their scripts, and the key doesn't reach the page. Input help says the
  script's description ("Toggles on and off the reporting of links"), and the agent's prompt lists the bindings.
  Validation rejects unbound scripts whose setting isn't simulated, each saying why:
  toggleFollowMouse (the magnifier's mouse tracking, not `FollowMouse`) and the
  magnifier's other tracking toggles, Remote Access, the Braille Viewer toggle (toggleBrailleViewer), Speech Viewer toggle, the
  Vision, Remote Access and Add-on Store panels' commands (their settings aren't simulated), the Input
  Gestures dialog, the Add-on Store (activateAddonsManager) and NVDA's developer tools (startWxInspectionTool,
  openUserConfigurationDirectory). VoiceOver doesn't read `NVDASettings`, so it is unchanged: the bindings are
  NVDA's only, and VoiceOver hears a wheel's effect on the page only as any page change.

  `NVDASettings.Gestures` also gives another key to, or unbinds, NVDA's commands it ships with a key whose feature the
  simulation runs (`preset.NVDABoundScripts`), by NVDA's script names: browse mode's (`browseMode.py`'s
  `__gestures` and quick navigation letters: `"nextHeading"`, `"previousHeading2"`, `"nextLink"`, `"elementsList"`,
  `"toggleSingleLetterNav"`, `"activatePosition"`, `"moveToStartOfContainer"`, `"movePastEndOfContainer"`,
  `"toggleScreenLayout"`, `"toggleNativeAppSelectionMode"`), cursorManager's find commands (`"find"`, `"findNext"`,
  `"findPrevious"`), virtualBuffers' `"refreshBuffer"`, the document's table navigation (`documentBase.py`'s
  `"nextRow"`, `"firstColumn"`, `"sayAllRow"`, `"speakColumn"`, …) and globalCommands' commands bound for every
  keyboard layout (`"dateTime"`, `"title"`, `"toggleVirtualBufferPassThrough"`, `"speechMode"`, `"showGui"`, the
  settings panels' `"activateBrowseModeDialog"`, …; not those bound to `kb(desktop):` / `kb(laptop):` keys). A key
  bound to one does what the command's first default key does, where NVDA would run the script: browse mode's and the
  table commands in browse mode only (the Elements List in focus mode too, `ignoreTreeInterceptorPassThrough`), a
  character key with single letter navigation off reaching the page; a global command wherever the browse mode
  document and the focused field don't keep the key. Input help says the command's description, and Speak command
  keys names the key pressed. A default gesture mapped to `"None"` (`"kb:nvda+f7": "None"`), as gestures.ini saves
  a removed default (`inputCore.py`'s `GlobalGestureMap`), runs nothing: an NVDA key reaches the page without NVDA
  ("NVDA has no command for this key"), a character key in browse mode is trapped with a beep while
  `TrapNonCommandGestures` is on, any other key reaches the page; input help names only the key. Validation accepts
  `"None"` only for a default gesture of one of these commands. NVDA's own windows (its dialogs, message windows),
  Chrome's UI, NVDA+R's Result and math interaction keep their keys. documentBase's **toggleIncludeLayoutTables**,
  which NVDA ships without a key (`"kb:nvda+shift+l": "toggleIncludeLayoutTables"`), toggles `IncludeLayoutTables`
  in browse mode only, saying "layout tables on" / "layout tables off"; its description is "Toggles on and off the
  inclusion of layout tables in browse mode", listed in the Browse mode category. browseMode's **activateLongDesc**,
  which NVDA ships without a key either (`"kb:NVDA+shift+l": "activateLongDesc"`), says "No long description" in
  browse mode only (`ui.message`: speech mode, sleep, last speech and a braille message as for NVDA's other
  messages): NVDA looks for a control at the caret with `State.HASLONGDESC`, which NVDA's buffer sets from an
  IAccessibleAction named `showlongdesc` (gecko_ia2), which Chromium never exposes, so a page's `longdesc`
  changes nothing. Its description is "Shows the long description
  at this position if one is found.", listed in the Browse mode category. The Input Gestures dialog lists
  them all under their categories (Browse mode, Audio, System status, Configuration profiles, Math navigation, …),
  each with the user's gestures, then its default gestures; Remove on a default saves it as `"None"`, and adding it
  back drops that entry. The agent's prompt lists the commands rebound and the keys unbound. VoiceOver is unchanged.
- **What it says:** line reading puts a field's role and states before its content ("link", "terms"); quick navigation
  and focus changes put the content first ("terms", "link"). Containers are announced when the cursor enters them
  ("list", "with 2 items", "main landmark", "Prefs", "form", tables "with 3 rows and 4 columns") and, except landmarks,
  when it leaves them ("out of list"). A named region and a named form aren't landmarks here (NVDA's `Role.REGION` and
  `Role.FORM`, not `Role.LANDMARK`), so leaving one by line says "out of region" or "out of form". Quick navigation,
  `<` and `,`, the Elements List and focus changes say no "out of …" for the containers the cursor left
  (`getTextInfoSpeech` skips them for `OutputReason.FOCUS` and `QUICKNAV`: D from a named region to the next landmark
  says only "Related", "complementary landmark"), only those the text read leaves. Unnamed groupings and regions are
  layout and say nothing. A tab panel
  (`role="tabpanel"`, a property page) is layout, named or not (NVDA's `getPresentationCategory`), so by line it says
  nothing entering or leaving it; but a focus change or a quick navigation key into a named one says its name and role
  first (`getControlFieldSpeech`'s case for groupings and tab pages): Tab into a focusable panel named by its tab says
  "Details", "property page", "Details content.". VoiceOver is unchanged. An unnamed `<form>` is
  a container: Chromium gives every form the IA2 attribute `xml-roles:form` but an unnamed one the role
  `IA2_ROLE_SECTION` (the comment in `ax_platform_node_win.cc`'s `IA2Role`; Blink's `GetRoleStringForSerialization`,
  `ui::IsLandmark`), and gecko_ia2 keeps "form" as its landmark attribute, so it says "section" entering and "out of
  section" leaving it, D stops on it and the Elements List's Landmarks has it as "form"; with `ReportLandmarks` off it
  is layout (D still finds it). `<` and `,` treat it as a container too, with the setting off as well. A named `<form>`
  (`IA2_ROLE_FORM`) says "form" entering and "out of form" leaving it in the buffer, as `getControlFieldSpeech` adds
  "landmark" only for `Role.LANDMARK`. Spoken as an object, every form, named or not, is "form landmark": `Ia2Web`'s
  `_get_landmark` keeps "form" as `xmlRoles[0]`, so `_get_roleText` is the landmark's. So focus entering it says
  "Prefs", "form landmark" (or "form landmark" alone, unnamed) before the field (also in focus mode; nothing with
  `ReportLandmarks` off), and so do object review, NVDA+Tab and the mouse landing on it; an `aria-roledescription`
  still takes its place. This is read from Chromium's and NVDA's code, not heard: medium-high confidence. VoiceOver is
  unchanged. List bullets are read as "bullet".
- **List boxes and trees** (NVDA's `renderSelectedItemOnly`): an interactive list box (a `<select size>` or
  `role=listbox`) and a tree show only their selected item, the first one selected (or, with none, the first item):
  "Fruit", "list", "Banana". A read-only list box (`aria-readonly="true"`) is a list container instead, "list with 2
  items", its options on their lines.
- **Tree grids** (gecko_ia2 makes an ARIA treegrid `ROLE_SYSTEM_TABLE` before anything else, so all its table logic
  applies): a treegrid isn't rendered as its selected item but as a table, as a grid is: "table", "with 4 rows and 2
  columns" entering it, its cells with their places ("row 2", "Name", "column 1"), "out of table" leaving it, T and
  Control+Alt+arrows over its cells; F doesn't find it. Each row is a tree view item (Chromium's
  `ROLE_SYSTEM_OUTLINEITEM`), layout whose start says "expanded" or "collapsed" and its level, never its role
  (`speech.getControlFieldSpeech`'s special case): "expanded", "level 1", "row 2", "Name", "column 1", "src".
  VoiceOver's buffer is unchanged.
- **Links and graphics without a name** (NVDA's `getNameForURL`): a link with no name and no text reads a name from its
  address, and so does an image without alt text in a link; a focusable image without alt text, from its `src`. The
  name is the last part of the path without its extension ("annual-report" for `/files/annual-report.pdf`, "docs" for
  `/docs/`), then the query and the anchor, cut to 30 characters; a `mailto:` or `javascript:` address is read after
  its colon, and a `data:image/` one gives nothing.
- **Names and labels** (speech's `alwaysReportName`, which NVDA's Chromium buffer sets). By line and in say all, NVDA
  says a field's name only when the reader won't meet it as text:
  - **Said:** an explicit name (Chromium's `explicit-name`: `aria-label`, `aria-labelledby`, `<label>`, `<legend>`,
    a placeholder, a title) when the element it came from isn't visible: "Search edit" for an `aria-label`, the same
    for an `aria-labelledby` target that is hidden. Landmarks and regions always say theirs.
  - **Not said:** a name from a visible `<label>`, `<legend>` or `aria-labelledby` target (the first one, as the
    `labelled-by` relation's): it is read once, as text, wherever it is on the page, so `<label>Query</label> <input>`
    is "Query", "edit", and a `<fieldset>` is "grouping", then its legend.
  - **Name as text:** links, buttons, headings, graphics, tabs and menu items show their name as their text, not
    beside it, when they have no useful text of their own (NVDA's `nodeHasUsefulContent`: none, white space, or an
    icon font's private use glyphs, up to 3 characters). So do check boxes and radio buttons without a visible label
    ("check box", "not checked", "Subscribe"), and an icon button with only an `aria-label`, or an icon font glyph,
    reads "button", "Close". An explicit name (`aria-label`, `aria-labelledby`) replaces their text too, which isn't
    in the buffer at all (gecko_ia2 doesn't render the children): `<a href="#" aria-label="Read more about exports">Read
    more</a>` reads "same page", "link", "Read more about exports", and `k` says "Read more about exports", "same
    page", "link", the label once. The Elements List and say all have the label too. A link named by its text reads as
    it was.
  - **Tables:** a table never says its name, but one without a visible `<caption>` (an `aria-label`, say) reads it as
    its summary text after "with 2 rows and 1 column".
  - **Quick navigation and focus** (including the container keys) always say the name, label or not, so a field
    whose label is on its line can be heard twice ("Query", "Query edit"), as in NVDA. A link, button, heading or
    other field whose name is its text doesn't say a name taken from its contents: it has none apart from its text.
- **Graphics inside a field** (gecko_ia2 renders a link's, button's or heading's children, a graphic among them a field
  of its own whose alt is its text): `<a href="#q"><img alt="Quarterly report"> Quarterly report</a>` reads
  "Quarterly report", "graphic", "Quarterly report", "same page", "link" on Tab and K, and "same page", "link",
  "graphic", "Quarterly report", "Quarterly report" by line. With "report graphics" off the alt is read without its
  role. A link holding only an image reads its alt as its text, "Quarterly report", "same page", "link". VoiceOver's
  buffer is unchanged.
- **Table cells** (NVDA's `PRESCAT_CELL`, as `getControlFieldSpeech` and `getPropertiesSpeech` speak it). A cell is a
  line of its own, as its `table-cell` display makes it a block in NVDA's buffer. Entering one, NVDA says:
  - **Row:** the text of the row's header cells and "row 2", only when the row changed since the last cell it spoke.
  - **Column:** the column's header text and "column 3", only when the column changed.
  - **Spans:** "through 4" for a cell spanning rows or columns, and "through row 4 column 5" for one spanning both.
  - **Then:** its states, `aria-current` and details. Leaving it says nothing. A row or column header's `aria-sort`
    is a state ("row 1", "column 1", "sorted ascending", "Name"; "sorted descending"; "sorted" for any other value
    but "none"), as Chromium's `sort` attribute and NVDA's `SORTED` states have it; focus on a header says it too.

  Entering a table makes NVDA forget the last cell, so the first cell says both. The rows, columns and spans are
  Chromium's table grid (`AXTableInfo`): rows in document order, each cell in the first free column of its row, spanning
  its `rowspan` / `colspan` (a `<td>` or `<th>`) or `aria-rowspan` / `aria-colspan`. "Table with 3 rows and 4 columns"
  counts that grid too. A column header heads each column it spans and a row header each row, never itself. Explicit
  `aria-rowindex` (on the cell or its row), `aria-colindex`, `aria-rowcount` and `aria-colcount` give the numbers NVDA
  says, as its presentational ones; `aria-colindextext` / `aria-rowindextext` don't replace them here, as NVDA's Chrome
  buffer never takes them (focus speech says them: see the table cells of `preset.AnnounceNVDA`).
  `NVDASettings.ReportTableHeaders` (rows and columns, rows, columns, or off) and `ReportTableCellCoords` (on) choose
  what's said, as NVDA's `reportTableHeaders` and `reportTableCellCoords` do. An empty cell is a space in NVDA's
  buffer, so it has a line too, read "blank".
- **Table navigation** (NVDA's `DocumentWithTableNavigation`, with its virtual buffer's cell lookup), from the cell the
  cursor is in, reading the whole cell it lands on as above. It is browse mode's, and a rich text editor's in focus
  mode (see Rich text editors); otherwise, in focus mode, an ARIA grid's Control+Alt+arrows reach the page, as NVDA's
  table commands aren't run there (only UI Automation list rows and Chrome's editor get them in focus mode):
  - **Moving:** Control+Alt+ArrowDown / ArrowUp go to the next / previous row, Control+Alt+ArrowRight / ArrowLeft the
    next / previous column, Control+Alt+PageUp / PageDown the first / last row, Control+Alt+Home / End the first /
    last column.
  - **Reading:** NVDA+Control+Alt+ArrowRight / ArrowDown read on along the row / column, moving the cursor.
    NVDA+Control+Alt+ArrowLeft / ArrowUp read the whole row / column without moving it. These speak in on-demand
    speech mode.
  - **Finding the cell:** cells go by their place in the grid, not `aria-rowindex` / `aria-colindex`. The cell at the
    destination is taken, else one covering it, searching in the direction of travel. Moving on along one axis keeps
    the column (or row) the movement started in, so a cell spanning several doesn't shift it (`_lastTableSelection`).
  - **Messages:** "Edge of table" past the edge, then the cell again; "Not in a table cell" outside one.
  - **NVDA's quirks, kept:**
    - Moving to the next column never reaches a cell spanning down from an earlier row. NVDA's search back for it only
      checks the table itself.
    - The first / last row or column is looked up exactly at row (or column) 1 or the last, then walked back from. A
      cell spanning into that position from elsewhere is missed.
    - At the edge, if the remembered starting row or column isn't where the current cell starts, NVDA can't find the
      cell again and says only "Edge of table".
- **Selecting and copying** (NVDA's cursorManager and `speech.speakSelectionChange`): Shift+ArrowRight / Shift+ArrowLeft
  select by character, Shift+Control+ArrowRight / ArrowLeft by word (NVDA's word, as Control+ArrowRight has it; at a
  line's end on to the next line's start), Shift+ArrowDown / Shift+ArrowUp by line,
  Shift+Control+ArrowDown / Shift+Control+ArrowUp by paragraph (NVDA's browse mode paragraph: a line without the
  100-character wrapping, so a long paragraph is selected whole), Shift+PageDown / Shift+PageUp by 25 lines (`LinesPerPage`),
  Shift+Home / Shift+End to the line's start / end, Shift+Control+Home /
  Shift+Control+End to the top / bottom, and Control+A everything (cursorManager's `selectAll`: the cursor goes to the
  end, and pressed again it says nothing, as nothing changed). NVDA says what became selected ("ead selected") or
  unselected ("ad unselected"), spelling a single character ("space selected"). From 512 characters on
  (`maxSelectionReportingLength`, `NVDASettings.MaxSelectionReportingLength`), it says how many instead ("539 characters selected"), counted in NVDA's text, which
  has a space where a long line wraps and keeps a `<br>`'s line break and a `<pre>`'s or a text field's line feeds
  (gecko_ia2 keeps a "\n" as buffer text), but no line break between blocks. Moving the cursor without Shift drops
  the selection ("Read unselected", after reading where it moved). Control+C copies the selection to the clipboard
  ("Copied to clipboard: …", the number of characters past 1024, "No selection" or "Unable to copy"), so pasting in a
  field later pastes it; in native selection mode the selection is the page's and Control+C reaches it instead. The
  page's selection covers exactly the text NVDA selected, even where the DOM's whitespace differs from what is read
  (runs of spaces and line breaks collapsed, whitespace at a line's start dropped).
- **Keys kept from the page:** every key above, Enter and Space (which activate what the cursor is on, as NVDA's
  `script_activatePosition` does: first the innermost focusable element at the cursor, a focusable row or card around
  the text say, gets the page's focus (`_focusLastFocusableObject`; not the document itself, an application, dialog or
  embedded object, nor the element focus is already on). NVDA set that focus itself, so its focus event overlaps the
  cursor: NVDA says nothing and stays in browse mode, a focusable table row included (`event_gainFocus` asks
  `shouldPassThrough` only of a focus that doesn't overlap), and VoiceOver hears the focus move as any. Then the
  object at the cursor is activated (`_activatePosition`): math (a `<math>`, `role="math"`, an `<img role="math">` only
  with MathML) starts NVDA's math interaction as NVDA+Alt+M does ("math", then MathCAT zooming in), with no click,
  and with no MathML nothing happens, silently; a link or button
  is clicked, an SVG element with a role too (Chromium's default action: where the element has no
  `click()`, the simulated pointerdown, mousedown, pointerup, mouseup and click `AccessKeyAction` sends); a field or a widget NVDA can't
  operate in browse mode, a combo box say, is focused and NVDA switches to
  focus mode, even when it already had focus, as NVDA's `_activatePosition` does, its focus spoken (in a
  contenteditable, the editing host's); anything that can't take focus and isn't editable, a cell of a focusable row
  say, is clicked. NVDA's Elements List's Activate does the second step alone), and any other character key, as NVDA traps keys with no command. A trapped key plays Windows' default beep
  (`script_trapNonCommandGesture`'s `winsound.MessageBeep()`), recorded in NVDA's feed as "(sound: default beep)": a
  sound, so it plays in every speech mode and isn't NVDA+X's last speech. So `type` in browse mode sends each character
  to NVDA: letters jump around instead of typing, each trapped one beeps, and the action's result says how many
  characters NVDA took. VoiceOver, on in browse mode too, doesn't beep and doesn't take them (its Quick Nav waits). Tab, Escape, function keys and the other Control/Alt shortcuts still reach the page.
- **Tab** (browseMode's `_tabOverride`): when NVDA's cursor is away from the focus, moved there by a reading key, not
  by focus moving, Tab and Shift+Tab focus the next and previous focusable element from the cursor instead of from the
  focus; one already focused, NVDA moves its cursor there and reads it. With the cursor on the focused element, or
  right after focus moved, Tab is the page's own.
- **Keys passed through** (browseMode's `passThrough`): Control+Enter, Shift+Enter, Control+Shift+Enter, Alt+Enter,
  the Applications key (Shift too) and Shift+F10 reach the page after NVDA focuses the focusable element at its cursor
  (not an application, dialog or embedded object), silently as the focus is at its cursor, so a shortcut or context
  menu acts on what the cursor is on. NVDA stays in browse mode. When the page doesn't cancel the `contextmenu` event
  the Applications key or Shift+F10 fires, Chrome's own context menu then opens (see Chrome's own keys).
- **Single letter navigation** (NVDA+Shift+Space, in browse mode; browseMode's `toggleSingleLetterNav`): turned off
  ("Single letter navigation off"), character keys reach the page, as NVDA's `getAlternativeScript` passes them on:
  a single-character key or Space, with no modifier but Shift (NVDA's `isCharacter`). That covers the quick navigation
  letters, `,` and `<`, and Space, which no longer activates. The arrows, Enter, NVDA's other commands and the
  selection keys stay NVDA's, and NVDA stays in browse mode. Pressed again, it's on. It belongs to the document's
  browse mode, so each new page starts with it on.
- **Switching:** like NVDA, it switches to focus mode by itself when focus lands on a text field or a widget it can't
  operate in browse mode (combo box, list box, option, slider, tab list, menu, menu item, tree, tree item, spin button,
  grid cell, radio button, tab, or anything in a toolbar), with VoiceOver back on, and back to browse mode when focus
  moves on to something else or on Escape. A text field is anything with Chromium's editable state (NVDA's EDITABLE),
  whatever its role: a `<div contenteditable>`, `<p contenteditable>` or `<h2 contenteditable>` with no
  `role="textbox"` switches too, and Enter on its text, which can't take focus itself, focuses the editor (the
  focusable element at the cursor, as `_focusLastFocusableObject` does) and switches. Chromium clears the state on a
  focusable tree item or option and on a native `<select>`'s options, so they decide by their role. A list item
  (`<li>`, `role="listitem"`), which Chromium makes read-only by default, keeps NVDA in
  browse mode, and Enter or Space on it clicks it, unless its list is focusable (a `tabindex` on the `<ul>` or
  `role="list"`): then the item with focus switches to focus mode, when focus lands on it or on Enter or
  Space (NVDA's #13221). With a menu item (a check or radio menu item too) or a grid or table cell focused,
  though, Escape reaches the page and NVDA stays in focus mode, with no sound, as NVDA's
  `IGNORE_DISABLE_PASS_THROUGH_WHEN_FOCUSED_ROLES` has it (ARIA menus get Escape unconditionally); a column or row
  header doesn't count. A widget that keeps focus and points at its active item with `aria-activedescendant` (a grid or
  tree grid on its active row or cell, a list box on its option) is decided by that item, NVDA's focus object (Chromium
  fires its focus event for it): Tab into a grid whose active descendant is a row, a cell or a header switches to focus
  mode, so does the active descendant moving in browse mode, and Escape on an active cell reaches the page. With no
  active descendant, or a missing or hidden one, the widget itself decides. Focus mode set by hand (`nvdaChangeMode`, NVDA+Space, the default) stays
  until changed, and Escape then reaches the page. Each switch between the two plays NVDA's sound, recorded in the NVDA
  feed as `(sound: focus mode)` / `(sound: browse mode)`. A switch caused by focus moving plays it after the focus is
  spoken (Tab onto a field: "Name", "edit", "blank", then `(sound: focus mode)`), as browse mode's `_set_selection`
  queues the report "so that it will be spoken after the actual content"; one from a command (NVDA+Space, Enter
  activating an element, Alt+ArrowDown, Escape) plays it first. In browse mode a focus change reads the focused element
  content first and moves the reading cursor to its start. It reads the whole element, as `event_gainFocus` speaks
  a text range over the whole focused object (`speakTextInfo` over `makeTextInfo(obj)`; Tab onto the element already
  focused, `_tabOverride`, too): a container spanning several lines, such as a skip link's `tabindex="-1"` target
  region, is read to its end, the fields inside it along the way ("Dashboard content", "region", "Accessibility audit
  2027", "heading", "level 3", "Time zone: Prague", "Share dashboard", "button", "Net sales: 1,204,000"), until a key
  cuts it off; the next ArrowDown reads its second line.
  Quick navigation by table, list or landmark (`readUnit` line) still reads the item's first line.
  A `role="menu"` shown without focus moving takes NVDA's focus
  (see Menu shown without focus), so browse mode switches to focus mode for it too ("Menus sometimes get focus due to
  menuStart events": `shouldPassThrough` lets a menu through unfocusable), and back when the menu hides again.
- **NVDA+Space into focus mode** (NVDA's `toggleVirtualBufferPassThrough`, then `_set_disableAutoPassThrough`'s
  `_focusLastFocusableObject`): NVDA turns focus mode on, then focuses the innermost focusable element at its
  reading cursor, since the user "probably want[s] to interact with the focus". The NVDA feed has the sound (or
  "Focus mode" with `PassThroughAudioIndication` off), then that element spoken as a focus change in focus mode (any
  focus ancestors entered, then the element: "Go", "button"), and the keys that follow reach it. Focus doesn't move
  when there is no focusable element at the cursor (plain text: only the sound), when it already has focus, or when it
  is an application, dialog or embedded object (`_shouldSetFocusToObj`). VoiceOver hears the
  focus move as any. The `nvdaChangeMode` action to `Focus` only sets the mode and doesn't move focus: NVDA has no
  such action.
- **Applications and dialogs** (NVDA's Chrome buffer's embedded apps, browseMode's `APPLICATION_ROLES`): a
  `role=application`, a `role=dialog` / `alertdialog` and an embedded object (`<embed>`, `<object>`) are outside the
  page's browse mode document:
  - **In the page:** each is a marker, its name its text and its contents left out: by line "application", "Editor";
    by quick navigation (O) "Settings", "dialog".
  - **A dialog** in the page (or in another dialog, or in a document in an application, below) is a browse mode
    document of its own (NVDA's `WebDialog` gets one when its parent is in one): focus moving into it says the dialog
    ("Settings", "dialog", its description or an alert dialog's text too) once, then the focus, and browse mode reads
    only inside it, with its own cursor; focus back in the page (or an outer dialog), that document's cursor is where
    it was, and its line there is spoken first, in caret order ("button", "Delete"), then the focus. That holds in
    focus mode too (NVDA picks the focus's tree interceptor on every focus change): focus landing in the dialog on a
    menu item or a field is in its document, so leaving it from there speaks the page's line first, and a focus moving
    on to browse mode inside it doesn't say the dialog again.
  - **An application** has no browse mode document, and neither has a dialog inside one: with focus in it, NVDA
    passes every key to the page, in focus mode but with no mode sound, as nothing reports pass-through outside a
    document. None of browse mode's commands run there: Escape and the arrows reach the application (Escape doesn't
    switch to browse mode), NVDA+F7 is unbound, and a field's caret at its edge doesn't leave it. NVDA+Space makes it
    (or the dialog in it focus is in) a browse mode document of its own ("(sound: browse mode)"), reading only inside
    it. Leaving it, NVDA is back in the mode it was in, silently. Focus moving into it speaks the enclosing landmarks,
    regions and groupings it enters, as NVDA 2027.1 does (#20753: with the focus outside the page's document, the
    page's `event_focusEntered` passes its ancestors' focus entered events on instead of dropping them), from browse
    or focus mode: Tab into `<nav aria-label="Tools"><div role="group" aria-label="Format"><div role="application"
    aria-label="Editor"><button>Bold</button>…` says "Tools", "navigation landmark", "Format", "grouping", "Editor",
    "Bold", "button". Only the containers past the focus difference level are said: from a button already in the
    landmark, Tab into an application in it says the application's name and the focus, not the landmark again.
    VoiceOver's focus speech is unchanged.
  - **A `role=document` in an application** (the message pane of a mail or chat app) is a browse mode document of
    its own, rooted at it: Chromium gives a `role=document` `STATE_SYSTEM_READONLY`, which NVDA's web `Document` wants
    for one (`shouldCreateTreeInterceptor`). Not an article, nor an editable one (`contenteditable`, which Chromium
    leaves without READONLY), nor any with `enableOnPageLoad` off; a `role=document` in the page is part of the
    page's. Focus entering it the first time is that document's first focus, as on a page load: the focus spoken
    (nothing when it is the document itself), browse mode with its sound if NVDA last reported focus mode, then the
    document's name and states and a say all from the focus (`autoSayAllOnPageLoad`; off: "Message", "document" and
    the line). On a field, focus mode instead. Coming back later from outside: "Message", "document", the line at its
    own cursor, the mode's sound, then the focus (a document left in focus mode with NVDA+Space speaks only the focus,
    with the focus mode sound if NVDA last reported browse mode). Leaving it into the page, the page's own mode returns: in browse mode the line at the page's cursor is spoken first, then the mode's sound if it differs from the one left; into the application, NVDA is back in pass-through,
    silently. Browse mode reads, and the Elements List and Find search, only inside it. VoiceOver says the same as
    before, but like for any browse mode it is off once focus enters such a document (it is on only in focus mode).
- **Leaving an application or dialog** (NVDA+Control+Space, NVDA's `moveToParentTreeInterceptor`): with focus in (or
  on) one of them, or in a `role=document`'s own document in an application, focus moves to the page's document, and
  NVDA speaks it as focus coming back ("<title> document" and the cursor's line in browse mode, the document's text in
  focus mode: see focus lost), in the page's mode. Anywhere else there is no document around the page's, so nothing
  happens.
- **Page load** (NVDA's `event_treeInterceptor_gainFocus`, the first time a new document's browse mode gains focus).
  When the active tab's page finishes loading (its `load` event; `goTo`, a link, a reload, or Chrome's own back, forward
  and reload keys, see Chrome's own keys), or a tab the page opened itself (a `target=_blank` link, `window.open()`, a
  `target=_blank` form) comes to the front with its new document (see Screen reader announcement), whatever the mode
  was:
  - **Focus on a field** or a widget NVDA can't operate in browse mode: focus mode, as for any focus change.
  - **Otherwise:** browse mode, with its sound if the mode changed (`enableOnPageLoad`). The cursor goes to the focused
    element; or, on a web address NVDA left before, where it was then (NVDA's remembered caret positions: a reload
    keeps it too); else the top. NVDA says the page's title and reads from the cursor to the end (say all,
    `autoSayAllOnPageLoad`). A key pressed in the same `Perform` cuts it off, as any NVDA speech, and the cursor stays
    where say all started.
  - **Settings:** with `NVDASettings.AutoSayAllOnPageLoad` off, it says "<title> document" and the cursor's line
    instead. With `EnableOnPageLoad` off, it goes to focus mode and says "<title> document", then the document's
    text, its first line ("blank" for an empty page; a page starting with a block, nothing more: see focus lost's
    "The document's text"). With
    `NativeSelectionMode` on, the page starts in native selection mode first, with no message (NVDA's
    `_initialize_nativeAppSelectionModeSupport`: the page's selection cleared, then NVDA's put into it); off, it starts
    with native selection mode off, whatever the page before had.
  - **An editable top document** (`session/editabledoc.go`): a page whose root web area Chromium makes editable
    (`designMode="on"`; CDP's `editable` property on it) gets no browse mode at all. NVDA's `chromium.Document`
    offers no tree interceptor class with the EDITABLE state, and `ia2Web.Document` needs the read-only state, which
    Chromium withholds from a richly editable node (`ax_platform_node_win.cc`). So: no sound and no say all; NVDA
    speaks the document as focus ("Design document editable", then the line at its caret, or its first line) and stays
    in focus mode. Keys reach the page as a rich text editor's do (typing echo, caret lines). NVDA+Space finds nothing
    to create and does nothing. NVDA+F7 and the Find commands have no document, so they are unbound and reach the page.
    The next page's sound is compared with the mode NVDA was in before (`reportPassThrough.last`). A `<body
    contenteditable>` alone leaves the root web area read-only (the body is the editor): browse mode as on any page.
    An iframe's document stays part of the top document's browse mode, as before. VoiceOver is unchanged: it speaks the
    page load as with NVDA in focus mode, and its focus stays the page's.
  - **A busy top document** with `NVDASettings.LoadChromiumVBufOnBusyState` Disabled (the Advanced panel's "Load
    Chromium virtual buffer when document busy.", `virtualBuffers.loadChromiumVBufOnBusyState`; Default and Enabled
    load it): `chromium.Document` then adds BUSY to the states that keep a document from `ChromeVBuf`, so a root web
    area busy to NVDA as its first focus comes gets no browse mode document. NVDA stays in focus mode, silently, and
    speaks the document as a focus ("Loading document busy"); its next focus once it isn't busy, or NVDA+Space, gives it
    one. Chromium exposes `STATE_SYSTEM_BUSY` on a document only while it has no children (`ax_platform_node_win.cc`,
    crbug 1292018), and Blink's root web area is busy only while it loads (`aria-busy` on `<html>` or `<body>` doesn't
    reach it), so a page that has loaded, or has content, is never busy to NVDA: in practice a still-empty document
    (`document.open()` not yet closed). VoiceOver is unchanged.

  Only loads after `StartAnnouncing` count, and a tab that loaded in the background counts when it becomes active.
  `Run`'s start page, already loaded as announcing starts, gets the same first focus from
  `session.StartPageFirstFocus`, which `Run` and the MCP server call last as they start the screen readers, once the
  preset's modes and settings are set: NVDA's `event_treeInterceptor_gainFocus` (`browseMode.py`) does this the
  first time a document gets focus, whether or not it just loaded. So a task's first turn finds NVDA in browse mode,
  having played its sound and said the title and the say all (or "<title> document" and the cursor's line), or in
  focus mode with focus on a field, or with `EnableOnPageLoad` off ("<title> document" and the document's text). The
  element focused as announcing started was spoken then, so it isn't spoken again. It does nothing on a blank tab
  (Chrome's focus is in its address bar), on a page still loading (its load does it), or once the document had its
  first focus (a switch to browse mode before). VoiceOver says nothing more: its start page feed is as before. A load in sleep mode is handled when NVDA wakes, after "Sleep mode off" (see `Sleep`
  among `nvdaChangeMode`'s modes). Nothing happens in review or input help mode, or for a preset whose modes
  leave out browse mode. `Run` gives a preset with neither `nvdaChangeMode` nor `press` focus mode alone, since it
  couldn't leave browse mode. An `autofocus` field is focused after the load event, so its page is read first and then
  focus mode takes over. What VoiceOver says when a page loads is its own (see the VoiceOver cursor's page load).
- **Same-page links** (`session/scrollanchor.go`; NVDA's Chrome buffer's `event_scrollingStart`, browseMode's
  `_handleScrollTo`): a fragment navigation in the active tab's top document (a link such as "Skip to content"
  activated in browse or focus mode, clicked or followed with VO+Space, the same one again, or a script setting
  `location.hash`) is the same document: NVDA's cursor isn't sent back to the top. Chromium scrolls to the element the
  fragment names (its `id`, else an `<a name>`) and fires `kScrolledToAnchor` on it, which NVDA gets as
  `EVENT_SYSTEM_SCROLLINGSTART`: unless its cursor is already on the target's first line, NVDA reads that line as
  ArrowDown would (the containers it enters too: "heading", "level 2", "Content") and puts its cursor at its start,
  the selection dropped and the review cursor following. Tab then goes on from the target, as after any reading key.
  The tree interceptor gets the event whatever its mode, so this happens in focus mode too. A focusable target takes
  focus as well, which NVDA speaks as any focus change, its cursor moving there, so the scroll says nothing more. One
  that can't makes Chrome clear focus from the element that had it: focus is lost, and NVDA in focus mode says
  "<title> document" and the document's text after the target's line (see focus lost).
  Nothing happens in sleep mode or for a preset whose modes leave out browse mode, or for a target that isn't in the
  buffer; in on-demand speech mode the cursor moves silently. `history.pushState` / `replaceState` and going back or
  forward don't scroll to a fragment, so they don't count. VoiceOver follows the fragment its own way (see the
  VoiceOver cursor's page load).
- **Content removed under the cursor** (`session/browse.go`'s `fitCursor` / `correctedCursor`; NVDA's
  `VBufStorage_buffer_t::replaceSubtrees`): the buffer is rebuilt on every action, and the cursor stays on the line
  its anchor (the first node of its line) starts. When the page has removed that node, the cursor goes into the
  deepest of the nodes it was in that is still there, its parent chain unchanged: the cursor remembers each of
  its ancestors with its offset relative to that ancestor's start, and is put at the start of the kept one plus
  min(that offset, its length minus 1). So with `<ul><li>A</li><li>B</li><li>C</li></ul><p>After</p>` and the cursor
  on "C", removing C leaves it at the end of "B", in the list: NVDA+ArrowUp reads "bullet", "B", and ArrowDown says
  "out of list", "After". A middle item removed leaves it on the next item, and a banner above removed with it
  doesn't send it to whatever took its old line number. The cursor each browse mode document keeps (a dialog's or
  an application's, a tab's) is corrected the same way when you come back to it. With nothing of it left it stays
  on its line number. VoiceOver's cursor is unchanged.
- **Elements List** (NVDA+F7; browseMode's `ElementsListDialog`), in any mode with a document, as NVDA's script
  ignores pass-through. NVDA's own dialog, so keys go to it and not the page (NVDA's global commands run there, see
  below), and VoiceOver hears none of it:
  - **Controls,** in tab order: the "Type:" radio buttons (Links, Headings, Form fields, Buttons, Landmarks), the tree
    of elements, the "Filter by:" field, and Activate, Move to and Cancel. A disabled button (Activate, for anything
    but links and buttons; both, with nothing listed) is skipped. Alt plus a label's access key, from NVDA's catalogue
    in its language, goes to that control, and Alt+M presses Move to.
  - **The tree:** the type's elements in document order, as its quick navigation key finds them. Headings nest by
    level, the others inside the one containing them, all expanded. Each is labelled as NVDA labels it
    (`preset.NVDAElementsListLabel`): a heading's text; "Primary; navigation"; a named region's name alone
    ("Sales": NVDA's `aria.landmarkRoles` has no region); "terms; visited"; "Query; edit;
    cats"; "Go; button". It opens on the type last activated or moved to, focus in the tree, on the element at or
    before the cursor.
  - **In the tree:** ArrowUp / ArrowDown, Home / End; ArrowLeft / ArrowRight collapse / expand, or go to the parent /
    first child. A typed letter selects the next element starting with it (the same letter again, the one after),
    and letters typed together in one `type` action search for what they spell.
  - **Filtering:** typing in the filter field (echoed as NVDA echoes typing; Backspace too) keeps the elements whose
    label contains the text, ignoring case. An element whose parent is filtered out moves to the top level, and the
    selection stays when it still matches, else goes to the first.
  - **Closing:** Enter presses the default button (Activate for links and buttons, else Move to). Activate activates
    the element. Move to reads it as quick navigation does and moves the cursor there; in focus mode it focuses a
    focusable element instead, or reads it and switches to browse mode. Escape, Alt+F4 or Cancel goes back to the document:
    "<title> document" and the cursor's line in browse mode, "<title> document" and then the focused element in focus mode
    (see **Back from another window** under NVDA's object navigation).
  - **Speech:** NVDA speaks the controls as it speaks any object ("Elements List dialog tree view level 1 terms;
    same page 1 of 1", "Type: grouping Links radio button checked Alt plus K 1 of 5"). F2 in the tree does
    nothing, silently, as NVDA vetoes the rename: only Excel's elements can be renamed, never a web page's.
  - **NVDA's global commands** run there, as in any wx window of NVDA's (`globalCommands`; the same in its Find
    dialog, "0 matches" message box and settings dialog). Those that don't look at the page work as anywhere
    (NVDA+X (pressed twice, which would open a message window over the dialog, isn't simulated there),
    NVDA+Control+X, NVDA+C, NVDA+End, NVDA+F12, NVDA+S, NVDA+Shift+B, NVDA+Control+F1 (NVDA's own app module,
    "nvda.exe"), NVDA+Shift+D, NVDA+Alt+S, the setting keys NVDA+2 … 7, P, U, M, NVDA+Control+C and
    NVDA+Control+R); a quick navigation script the user bound one of them to (Gestures) doesn't run there, with no
    browse mode document to ask. The report commands answer at the
    focused control: NVDA+Tab says it (`getObjectSpeech`, a query: "Filter by: edit focused Alt plus Y se"; pressed
    again it spells its name, a third time with character descriptions), NVDA+T the window's title ("Elements
    List"; pressed twice spelled, three times copied), NVDA+Up arrow an edit's text (the filter field's), another
    control's first line of text, its name and value (`script_reportCurrentLine`'s `POSITION_FIRST`), and
    NVDA+Shift+Up arrow an edit's selection, else "No selection". They speak in on-demand speech mode too. The review
    cursor and object navigation work over the window's objects (the numpad keys; see **Outside the page** under the
    review cursor): the dialog, the Type grouping and its radio buttons, the tree, the filter field, the buttons.
    NVDA+Space and the browse mode keys do nothing (the window has no browse mode document), and NVDA's other
    commands aren't simulated there; none of these keys reaches the page.
- **Find** (NVDA+Control+F, NVDA+F3, NVDA+Shift+F3; cursorManager's `FindDialog` and `doFindText`), in browse mode
  only, as the scripts are browse mode's (in focus mode NVDA has no command for them, so they reach the page without
  the NVDA key: NVDA+Control+F is Control+F there, which opens Chrome's find bar; see below and Chrome's own keys):
  - **The dialog:** NVDA's own, so keys go to it, not the page, but for NVDA's global commands, which run there as in the
    Elements List (NVDA+T says "Find"; NVDA+Up arrow the field's text, NVDA+Shift+Up arrow its selection, "terms
    selected" as it opens). Its controls, in tab order: the "Type the text you
    wish to find" combo box (editable; a plain edit with `FindHistory` off, see below), the "Case sensitive" check
    box (Alt+S toggles it), OK and Cancel. It opens on the text searched for last, all selected so typing replaces it,
    and NVDA says so ("Find dialog … edit selected terms"). Typing is echoed as NVDA echoes it, and ArrowDown /
    ArrowUp go through the search history (most recent first, at most 20, kept across pages). Enter (or OK) searches,
    Escape or Alt+F4 (or Cancel) goes back to the document.
  - **Keep search history:** `FindHistory` (NVDA's `virtualBuffers.findHistory`, a BoolFlag feature flag on by
    default; `preset.NVDAFindHistory` / `SetNVDAFindHistory` tell Default (Enabled) from Enabled) off, the field is a
    plain edit (`wx.TextCtrl`: "Find dialog Type the text you wish to find edit selected terms"), still on the text
    searched for last; ArrowDown / ArrowUp recall nothing (they speak the field's text, as NVDA's line movement
    does in an edit, or "blank" when it is empty), and a search isn't added to the history, which keeps what
    it had for when the setting is back on (`doFindText`). The field is as the setting was when the dialog opened.
  - **The search:** over the browse mode buffer's text, as NVDA's `OffsetsTextInfo.find` does it, from the cursor:
    forwards from one past it, backwards for the match ending last at or before it, ignoring case unless asked. A
    block's text runs straight on into the next one's, as in NVDA's buffer. Found, the cursor moves to the match's
    start and NVDA reads from there to the end of its line, announcing the containers it enters; a match inside a
    link reads "link" and the link's text from the match on.
  - **Not found:** from the dialog's OK (Enter), NVDA's "0 matches" message box opens ('text "…" not found', its OK
    button focused), after "<title> document" and the cursor's line. Enter, Space, Escape or Alt+F4 closes it, back in the
    document. NVDA's global commands run there as in the dialog, NVDA+T saying its own title, "0 matches", and
    NVDA+Tab its OK button. NVDA+F3 and NVDA+Shift+F3 open no box (`doFindText`'s `shouldUseNotFoundDialog=False`;
    NVDA 2027.2, #7422): see **Again**.
  - **Again:** NVDA+F3 searches forwards for the last text, with its case sensitivity, and NVDA+Shift+F3 backwards. With
    nothing searched for yet, either opens the dialog (Shift: searching backwards on OK). Not found, NVDA says "No
    next occurrence" (NVDA+F3) or "No previous occurrence" (NVDA+Shift+F3) as a `ui.message`, opens no window and
    leaves the cursor and the mode as they were; keys go on reaching the document. The text is remembered (and added
    to the history while Keep search history is on) as for a match. The scripts aren't `speakOnDemand`: in on-demand
    speech mode the message is silent, in beeps mode one beep; with skim reading in say all it is still spoken.
- **NVDA menu** (NVDA+N; globalCommands' `script_showGui`, `SysTrayIcon`), in every mode, and from NVDA's own windows
  (the Elements List, the Find dialog, the settings dialog, the speech dictionary dialogs, the symbol pronunciation dialog, the Configuration Profiles dialog, the Input Gestures dialog, the Log Viewer and message windows, which stay open under
  it). NVDA's own window: keys go to it, not the page, and VoiceOver hears none of it.
  - **Items,** as `SysTrayIcon.__init__` builds them for an installed copy, not in secure mode, with no pending update
    (separators passed over): Preferences (Settings..., Speech dictionaries (Default dictionary..., Voice
    dictionary..., Temporary dictionary...), Punctuation/symbol pronunciation..., Input gestures...), Tools (View log,
    Speech viewer, Braille viewer, Add-on store..., Python console, Create portable copy..., Run System Accessibility
    Repair Tool..., Reload plugins), Help (User Guide, Commands Quick Reference, What's new, NV Access web site, Help,
    training and support, NV Access shop, License, Welcome dialog..., Check for update..., About...), Configuration
    profiles..., Revert to saved configuration, Reset configuration to factory defaults, Save configuration, Donate,
    Exit; labels and access keys from NVDA's catalogue in its language.
  - **Speech:** "NVDA menu" as it opens (the popup gains focus, named "NVDA" by NVDA's app module), no item selected.
    An item is read as NVDA reads a focused menu item: its name, "subMenu" for a submenu, "not checked" for the
    Speech viewer and Braille viewer (check menu items), and its access key ("Preferences subMenu P", "View log l");
    its role is silent on focus, and no position is guessed. A submenu opening says only its first item.
  - **Keys:** ArrowDown / ArrowUp move (wrapping; the first press selects the first or last item), Home / End go to
    the first / last; ArrowRight or Enter opens a submenu on its first item, ArrowLeft or Escape closes one, back on
    its item; Escape in the menu itself closes it (Alt+F4 there is not simulated: nothing happens, as in a settings popup menu), back where focus was (the page, as the Elements List's Escape
    goes back, or the NVDA window it was over). An access letter chooses its item. NVDA's global commands that don't
    look at the page run there as in the Elements List; NVDA+T says the foreground window's title ("NVDA", NVDA's
    main frame, or the window the menu is over) and NVDA+Tab the selected item.
  - **What the items do:** Settings... opens the settings dialog on its General panel (over it already open, goes back
    to it); Speech dictionaries' Default dictionary..., Voice dictionary... and Temporary dictionary... open that
    dictionary's dialog (see NVDA's speech dictionaries; over it already open, they go back to it); Punctuation/symbol
    pronunciation... opens the symbol pronunciation dialog (see NVDA's symbol level; over it already open, goes back to it);
    Configuration profiles... opens the Configuration Profiles dialog (see NVDA's configuration
    profiles; over it already open, says so); Input gestures... opens the Input Gestures dialog (see Input gestures in
    the settings section; over it already open, goes back to it); View log opens the
    Log Viewer on the simulation's log, NVDA+F1's entries (over it already open, goes back
    to it); Revert to saved configuration and Save configuration are NVDA+Control+R's and NVDA+Control+C's
    ("Configuration applied", "Configuration saved", after the focus it goes back to). Reset configuration to factory
    defaults isn't NVDA+Control+R pressed three times: it resets and opens the modal "Factory Defaults Restored"
    message box (`FactoryResetUndoDialog`: "Your configuration has been reset to factory defaults. Choose OK to keep
    factory defaults, or Undo to restore your previous configuration.", OK focused, then Undo): OK keeps the
    defaults, Undo (Alt+U, or Escape or Alt+F4, its fallback action) goes back to the saved configuration, "Factory reset
    undone. Previous configuration restored." Exit is NVDA+Q's. Every other item closes the menu, back where focus
    was, and the result says it isn't simulated (and what NVDA would do). Settings..., View log and the dictionaries over another of
    NVDA's windows would open a second window beside it, which isn't simulated: they say so and go back to it.
- **Exit dialog** (NVDA+Q, the menu's Exit; globalCommands' `script_quit`, `gui.MainFrame.onExitCommand`,
  `gui/exit.py`'s `ExitDialog`), in every mode, from NVDA's own windows too, with "Show exit options when exiting
  NVDA" (`askToExit`, on) on: "Exit NVDA dialog What would you like to do? combo box Exit collapsed Alt plus D". Its
  choices (outside secure mode, with no pending update): Exit, Restart, Restart with add-ons disabled and debug
  logging enabled, Restart with debug logging enabled; ArrowDown / ArrowUp, Home / End choose, Tab moves to OK and
  Cancel. Enter is OK, Escape or Alt+F4 (or Cancel) closes it, back where focus was. With `askToExit` off, NVDA+Q
  and the menu's Exit exit at once. The dialog is a singleton: NVDA+Q with it open leaves it as it is. NVDA+N opens
  the menu over it. `core.triggerNVDAExit` refuses while a modal message box waits for an answer: NVDA doesn't exit.
  - **OK on Exit** (`ExitDialog.onOk`, `core.triggerNVDAExit`, then `core.main`'s shutdown): NVDA saves its
    configuration if "Save configuration when exiting NVDA" is on (`config.saveOnExit`), cancels its speech, closes its
    windows, turns a running screen curtain off (`screenCurtain.terminate`, "(sound: screen curtain off)" with its
    toggle sounds on) and plays `exit.wav` with "Play sounds when starting or exiting NVDA" on: "(sound: exit)". Then
    NVDA isn't running: its feed stays empty (no focus, typing, live region or key), its braille display shows
    nothing, its touch and braille display gestures do nothing, and every key reaches the page as pressed, its
    keyboard hook gone (NVDA+H is Insert+H, Caps Lock no NVDA key, NVDA+Shift+S and NVDA+Q the page's). `NVDAExited`
    and `State.NVDAExited` say so, `NVDAMode` is Sleep, and `DescribeAnnouncement` and the agent's prompt tell the
    agent NVDA isn't running.
  - **Starting NVDA again:** no key does. Control+Alt+N, the desktop shortcut that starts NVDA, isn't simulated (it
    reaches the page). An `nvdaChangeMode` action starts NVDA again, as a restart's new copy starts (below), then
    sets the mode asked for (a say all the start began is cut off by a mode change).
  - **OK on Restart** (`core.restart`: `triggerNVDAExit` with a new instance): the shutdown above ("(sound: exit)"),
    then a new NVDA starts with nothing of the old process: the saved configuration loaded (just written by
    "Save configuration when exiting NVDA", or else the last saved one, unsaved changes dropped; the profiles
    inactive), focus mode, talk speech mode, awake, the temporary speech dictionary empty, a screen curtain enabled
    until restart gone, no last speech for NVDA+X, no remembered caret positions, Find history or log, and no browse
    mode document in any tab (each tab's cursor, mode and native selection mode start anew on its first focus). It
    plays `start.wav` ("(sound: start)"), starts the screen curtain the configuration has enabled, shows "NVDA started"
    (or "NVDA started with screen curtain enabled") on its braille display, and the focus event
    `IAccessibleHandler.initialize` queues gives the page NVDA's first focus (`event_treeInterceptor_gainFocus`, as
    `StartPageFirstFocus` and waking from sleep mode after a load): the focus spoken, then browse mode with its sound,
    the title and say all, or focus mode on a focused field. Restart with add-ons disabled and debug logging enabled
    and Restart with debug logging enabled are plain restarts (the simulation has neither add-ons nor a debug log).
  - VoiceOver, a separate program, isn't touched: its feed is the same before, during and after NVDA's exit or
    restart.
- **Screen curtain** (NVDA+Control+Escape; globalCommands' `script_toggleScreenCurtain`, `screenCurtain`'s
  `WarnOnLoadDialog`), in browse, focus and review mode, in NVDA+R's Result and in NVDA's other windows (the Elements List, menus, message boxes; Yes and No give the focus back to the window). Nothing visible changes (the
  simulation shows no screen): NVDA says and plays what it would. The Privacy and Security panel's Make screen black
  (immediate effect) toggles it too, through the same dialog (see NVDA's settings).
  - **Enabling,** with the curtain off, on the first or second press: with `screenCurtain.warnOnLoad` on (`NVDASettings.ScreenCurtainWarnOnLoad`, on by default)
    NVDA opens its modal warning dialog, a window of its own: Windows' asterisk sound (a WARNING dialog's
    `MessageBeep(MB_ICONASTERISK)`, "(sound: asterisk)"), then "Warning dialog Enabling Screen Curtain will make the
    screen of your computer completely black. Ensure you will be able to navigate without any use of your screen
    before continuing. Do you wish to continue? No button Alt plus N". Its controls: the "Always show a warning when
    enabling Screen Curtain" check box (ticked from `warnOnLoad`; Space or Alt+S toggles it), Yes and No (Tab, Shift+Tab or the arrows;
    Enter presses the focused button, No on the check box; Alt+Y, Alt+N). Escape and Alt+F4 do nothing: the dialog has no Cancel
    button and no fallback action (`MessageDialog._onCloseEvent` vetoes the close). Yes stores the check box in `warnOnLoad`, gives the focus back (the page, or the
    Result) and enables the curtain: "(sound: screen curtain on)", then "Temporary Screen curtain, enabled until next
    restart" (pressed once) or "Screen curtain enabled" (pressed twice, the second press reading the open dialog again
    and leaving it to enable the curtain for good). No says nothing more. With `warnOnLoad` off NVDA enables at once; a
    quick second press over a temporary curtain only makes it persist: "Screen curtain enabled", no sound.
  - **Pressed again with the dialog open,** NVDA reads it again (its title, message and focused control).
  - **With the curtain on,** a first press disables it: "(sound: screen curtain off)", "Screen curtain disabled".
  - **Sounds:** "(sound: screen curtain on)" and "(sound: screen curtain off)" play only while
    `screenCurtain.playToggleSounds` is on (`NVDASettings.ScreenCurtainPlayToggleSounds`, on by default; `enable` and
    `disable` check it): off, the curtain toggles silently, its messages still said.
  - **A third or later press** says the last outcome again.
  - **Content recognition:** NVDA refuses to enable it ("Cannot enable screen curtain while performing content
    recognition") only for a result that refreshes itself (`uwpOcr.autoRefresh` on) where Windows
    Graphics Capture is unsupported (`recogUi._shouldBlockScreenCurtainEnable`); the simulated Windows supports it,
    so it is never refused here, with automatic refresh on or off.
  - **Speech modes:** the sounds play in every speech mode; the messages aren't `speakOnDemand`, so on-demand speech
    mode drops them. The unbound `reportScreenCurtainState` script (`NVDASettings.Gestures`, see Gestures) says the
    state, in on-demand mode too.
  - **Configuration:** the curtain is kept in NVDA's configuration as NVDA keeps it: a temporary curtain isn't in it,
    a persisted one is (`screenCurtain.enabled`), with `warnOnLoad` and `playToggleSounds`. NVDA+Control+C saves them; a configuration reset
    (NVDA+Control+R, the NVDA menu's revert and factory reset) applies them again, so a curtain the configuration
    doesn't have enabled goes off, with its sound, before "Configuration applied". The NVDA menu, NVDA+N, is blocked
    while the dialog waits for an answer. VoiceOver hears none of it.
- **Magnifier** (globalCommands' magnifier scripts, `_magnifier/commands.py`), in browse, focus and review mode and
  in NVDA+R's Result: the simulation shows no screen, so only what NVDA says and the state it keeps change.
  - **NVDA+Shift+W** (`toggleMagnifier`): "Magnifier enabled" / "Magnifier disabled", `magnifier.enabled` kept in
    step. While the screen curtain is on it can't start: "Cannot enable magnifier. Please disable screen curtain
    first." (`MagnifierStartError`), and `magnifier.enabled` goes off. The curtain turning on stops a running
    magnifier silently; turning it off starts it again.
  - **NVDA+Shift+= / NVDA+Shift+-** (`zoom`): `ZoomLevel.zoomMessage`, "2.5x", "2.0x", in steps of 50 percent from
    1.0x to 50.0x (past either the zoom stays, the message still said; `magnifier.zoom`). With the magnifier off,
    zooming in starts it ("Magnifier enabled") and zooming out says "Cannot zoom out when Magnifier is not active.".
  - **NVDA+Alt+arrows, NVDA+Shift+Alt+arrows** (`pan`): silent while the view moves (`panStep`, 10 percent of the
    width it shows, or to the screen's edge); "left edge", "right edge", "top edge", "bottom edge" when it can't
    (`PAN_ACTION_TO_EDGE_MESSAGES`). The view is kept within the screen and centred on NVDA's system focus position
    (the caret, browse mode's cursor in browse mode, where NVDA+Numpad Delete places it) until a pan, and again once
    that position moves. Mouse, review cursor and navigator object tracking aren't simulated.
  - **NVDA+Shift+I** (`toggleFilter`): "Color filter Grayscale", then Inverted, Normal (`magnifier.filter`).
  - **NVDA+Shift+L** (`startSpotlight`): "Showing entire screen", or "The screen overview is already active" while it
    shows; about 3 seconds on (the zoom out, the 2 second mouse idle check, the zoom back) NVDA says "Back to normal
    view", heard with whatever comes then.
  - **With the magnifier off,** a key that needs it says "Cannot pan left when Magnifier is not active." (and "pan to
    left edge", "cycle color filters", "show screen overview", …).
  - **Configuration:** NVDA+Control+C saves `magnifier.enabled`, `zoom` and `filter`; a configuration reset stops the
    magnifier and starts it again, silently, if the configuration has it enabled (not under the screen curtain,
    which turns `magnifier.enabled` off instead).
- **Braille** (no braille display is connected, unless `Preset.NVDABraille` is on: see **NVDA braille display
  output**): NVDA+Control+T (`braille_toggleTether`) says "Braille tethered to
  focus", "to review", "automatically" (`braille.tetherTo`), and with the braille mode on speech output "Action
  unavailable while the braille mode is set to speech output"; NVDA+Alt+T (`toggleBrailleMode`) says "Braille mode
  display speech output" / "Braille mode follow cursors"; NVDA+Alt+K (`toggleBrailleAutoScroll`) says "Automatic
  scrolling enabled", and "Automatic scrolling disabled" only when pressed again within the seconds its call waits
  (`braille.messageTimeout`, 4 by default, `NVDASettings.BrailleMessageTimeout`; at once with the mode on speech
  output or with `showMessages` Disabled), as no display ever scrolls. With `Preset.NVDABraille` on the scrolling
  starts once that wait has ended (`BrailleHandler.autoScroll`), and the display then scrolls forward every
  `_calculateAutoScrollTimeout()` ms, its size over `braille.autoScrollRate` (every 4 seconds for 40 cells at the default
  10 cells a second; the interval is fixed when it starts): before each action the steps the time since allows are
  caught up on, each as `braille:scrollForward` does (`BrailleHandler.scrollForward`), so the window moves on, or at the
  end of what it shows the last region moves to its next line (`nextLine`: browse mode's caret, the review cursor or
  a focused field's caret moves, spoken with `speakOnNavigatingByUnit` on), each window shown as an "NVDA braille"
  line; an object's region has no next line, so the display stays at its end. `braille:scrollForward` /
  `braille:scrollBack` start its countdown again (`_resetAutoScroll`). It stops at the document's (or the field's) end
  (`nextLine`), on a focus change or a new object shown (`_doNewObject`), on any braille message (`message`), on a
  routing key (`routeTo`), with the display turned off, and at once on the next NVDA+Alt+K ("Automatic scrolling
  disabled"); with the braille mode on speech output nothing simulated scrolls. NVDA+Alt+L / NVDA+Alt+J move
  `autoScrollRate` by 0.5 within 1 and 20 and say "Scroll rate 50" (the rate as a percentage of its range, 47 by
  default); with the display and its messages on, that braille message stops a running scroll, and with Show messages
  Disabled a running one keeps its interval, the new rate applying the next time it starts. NVDA+Control+C and NVDA+Control+R save and revert the tether, the mode and the rate, and the Braille
  panel's Show messages, Message timeout, Speak character when routing cursor in text, Speak when navigating by line
  or paragraph and Interrupt speech while scrolling and its presentation settings (`BrailleShowMessages`, `BrailleMessageTimeout`,
  `BrailleSpeakOnRouting`, `BrailleSpeakOnNavigatingByUnit`, `BrailleInterruptSpeechWhileScrolling`,
  `BrailleShowCursor`, `BrailleCursorShapeFocus`, `BrailleCursorShapeReview`, `BrailleShowSelection`,
  `BrailleFocusContextPresentation`, `BrailleTextWrap`, `BrailleUnicodeNormalization`, `BrailleFontFormattingDisplay`,
  `BrailleReviewRoutingMovesSystemCaret`, `BrailleReadByParagraph`, `BrailleParagraphStartMarker`, which a
  configuration profile can override). With `Preset.NVDABraille` on, their results tell of the simulated display instead of
  "there is no braille display": what it follows after NVDA+Control+T, that it shows NVDA's speech (so no "NVDA
  braille" lines) after NVDA+Alt+T, and how often it scrolls forward for NVDA+Alt+K, NVDA+Alt+L and NVDA+Alt+J; and what they say is shown as a braille message ("Braille tethered to focus"; not
  "Braille mode display speech output", which the speech output mode shows as speech).
- **Touch and plugins:** NVDA+Control+Alt+T (`toggleTouchSupport`) says "Touch interaction not supported": the
  simulated desktop has no touch screen, so `touch.enabled` is left as it was. With `NVDASettings.TouchScreen` on it
  toggles `TouchEnabled` instead ("Touch interaction disabled" / "Touch interaction enabled"); see NVDA touch interaction. NVDA+Control+F3 (`reloadPlugins`) says
  "Plugins reloaded".
- **NVDA touch interaction** (NVDA's `touchHandler`, opt-in): `NVDASettings.TouchScreen` (off; not a profile
  setting) gives NVDA a touch screen, as `touchHandler.touchSupported()` does on a Windows with one, and lets a preset
  allow the `nvdaTouch` action (`preset.Validate` refuses it otherwise), `{"gesture": "flickRight"}` or
  `{"gesture": "tap", "point": {"x": 40, "y": 60}}` (`session/nvdatouch.go`). `TouchEnabled` is NVDA's
  `touch.enabled`, on by default as in NVDA, so the first NVDA+Control+Alt+T says "Touch interaction disabled"; while
  it is off NVDA takes no gesture. `TouchNavigationElements` is NVDA's `touch.touchNavigationElements` (nil: NVDA's
  default, heading, table, link, formField, list; the types are `preset.NVDATouchNavigationElements()`). Gestures are
  NVDA's alone, like its keys: VoiceOver's feed gets nothing for them, only what they did on the page (focus moving
  after a double tap). NVDA starts in object mode; `threeFingerTap` (`changeMode`) cycles its available modes,
  text, object and, while NVDA is in browse mode, browse, saying the mode ("text mode", "object mode", "browse
  mode"); entering browse mode adds browse mode and switches to it, leaving it falls back to object mode
  (`post_browseModeStateChange`). Gestures are bound as NVDA binds them (`ts(mode):` before `ts:`, the browse
  document before the global commands), and a key binding runs the key's script, said as the key's command is:
  - global: `tap` and `hoverDown` read the object under the point and make it the navigator object, the review
    position there (`navigatorObject_touchExplore`; layout objects say nothing), `hover` reads it when it changed,
    `hoverUp` nothing; `doubleTap` NVDA+NumpadEnter, `tapAndHold` a right click at the review position
    (`rightMouseClick` after moving the mouse there silently, "Right click"), `twoFingerDoubleTap` the NVDA menu
    (`showGui`, NVDA+N).
  - object mode: `flickUp` / `flickDown` NVDA+Numpad8 / NVDA+Numpad2 (parent / first child),
    `twoFingerFlickRight` / `twoFingerFlickLeft` NVDA+Numpad6 / NVDA+Numpad4, `flickRight` / `flickLeft`
    NVDA+Numpad3 / NVDA+Numpad9 (next / previous in flow), `twoFingerFlickUp` / `twoFingerFlickDown` NVDA+Numpad7 /
    NVDA+Numpad1 (review modes).
  - text mode: `flickUp` / `flickDown` Numpad7 / Numpad9 (previous / next line), `flickLeft` / `flickRight` Numpad1 /
    Numpad3 (characters), `twoFingerFlickLeft` / `twoFingerFlickRight` Numpad4 / Numpad6 (words), `hoverUp` Numpad5,
    `threeFingerFlickDown` NumpadPlus (say all from the review cursor).
  - browse mode: `flickDown` / `flickUp` select the next / previous touch navigation element type, "default" then
    the enabled types in NVDA's order, saying its label ("headings", "headings level 2", "form fields"), kept per
    document; `flickRight` / `flickLeft` move to the next / previous element of it, as its quick navigation script
    does (H / Shift+H for headings, said the same, "no next heading" past the last), or with "default" NVDA's next /
    previous in flow.

  - NVDA 2026.3's gestures (`touchTracker.TouchAction`), which NVDA binds nothing to: `hold` (a finger held while
    another taps, `ts:hold+tap`, "hold + tap"; NVDA never emits a hold alone), `pinchIn` / `pinchOut`
    (`ts:2finger_pinchIn`, "2 finger pinch in") and the twelve sequential flicks, `flickRightThenLeft`,
    `flickLeftThenRight`, `flickUpThenDown`, `flickDownThenUp`, `flickRightThenUp`, `flickRightThenDown`,
    `flickLeftThenUp`, `flickLeftThenDown`, `flickUpThenRight`, `flickUpThenLeft`, `flickDownThenRight`,
    `flickDownThenLeft` (`ts:flickRightThenLeft`, "flick right then left").
  - edge gestures: `"edge": "left"` (`right`, `top`, `bottom`) makes any gesture start from that screen edge. With
    `NVDASettings.EdgeGestures` (`touch.edgeGestures`, off by default) on, it is that edge's gesture
    (`ts:left_flickRight`, "left edge flick right"; "2 finger left edge flick up", "hold + left edge tap"), which
    NVDA binds nothing to, so its default script doesn't run; off, NVDA drops the edge (`_getEdge`) and it is the
    plain gesture, the result saying so. The edge is the action's, not worked out from the point (NVDA's 15 mm
    margin is the real screen's).

  `NVDASettings.Gestures` binds touch gesture ids to NVDA's default-bound commands (`preset.NVDABoundScripts`), as
  the Input Gestures dialog saves them in gestures.ini: `"ts:flickRightThenLeft": "nextHeading"`,
  `"ts(object):2finger_pinchIn": "dateTime"`, `"ts:left_flickRight": "elementsList"`, `"ts:hold+tap": "showGui"`, in any
  case and "+" order (`normalizeGestureIdentifier`). The gesture runs the script as its key does (the browse mode
  document's in browse mode, `elementsList` in focus mode too, `globalCommands`' in any mode;
  `toggleIncludeLayoutTables` and `activateLongDesc` in browse mode), a binding of the document's before browse mode's own touch scripts,
  one of `globalCommands`' before NVDA's default touch bindings (`findScript`); an edge's binding fires only with
  `EdgeGestures` on. `preset.Validate` refuses a `ts:` id the `nvdaTouch` action can't make
  (`preset.NVDATouchGestureID`: "ts:swipe", "ts(review):flickRight", "ts:pinchIn" without its `2finger_`) and a
  touch binding to any other script ("None" included). The Input Gestures dialog lists such a binding under its
  script as NVDA shows it ("flick right then left (Touch screen)", "left edge flick right (Touch screen, object
  mode)").

  A gesture nothing binds in the mode does nothing. Input help says the gesture's name ("3 finger tap", "2 finger
  flick right", "double tap", "flick right then left", "left edge flick right") and its script's description, and
  runs nothing, showing both first on NVDA's braille display as a message, joined with two tabs ("flick right\t\tMoves
  to the next object in …", as keys are); hovering isn't reported. With Speak command keys on, the name is said before the script runs. A
  gesture cuts NVDA's speech off, hovers excepted; sleep mode drops every gesture. With `TouchScreen` on the Browse
  Mode panel's Touch navigation elements list is enabled and the settings dialog lists the **Touch Interaction**
  category after the Add-on Store (`TouchInteractionPanel`; 21 categories, "Touch Interaction 19 of 21"): "Enable
  touch interaction support" (`TouchEnabled`), "Touch typing mode" (Alt+T, `TouchTyping`, `touch.touchTyping`) and
  "Enable edge gestures" (Alt+E, `EdgeGestures`). OK writes all three and starts or stops the touch handler
  (`setTouchSupport`); they are profile settings, saved by NVDA+Control+C and reverted by NVDA+Control+R like the
  others. No keyboard command opens the panel (NVDA has none): the categories list, or Control+Tab, reaches it. Touch
  typing mode only makes a hover up press a key of Windows' touch keyboard (`script_touch_hoverUp` on a `CRootKey`),
  which isn't simulated: on a page a hover up does nothing either way, the result naming the mode. Not simulated:
  the touch keyboard, multi-finger holds, the multi-finger sequential flicks and binding a touch gesture to "None",
  to a quick navigation script NVDA has no key for or to one of NVDA's unbound global commands.
- **Blocked by a message box:** NVDA+N (`blockAction.when(MODAL_DIALOG_OPEN)` on `script_showGui`) says "Action
  unavailable while a dialog requires a response" while a modal message box waits for an answer (the Find dialog's
  "0 matches", a settings dialog's message box, "Factory Defaults Restored", the screen curtain's warning dialog),
  which keeps the focus. NVDA+Q has no
  such block (`script_quit`): NVDA would open the modeless Exit dialog over the box, which isn't simulated, so
  nothing is said and the result says so (with `askToExit` off NVDA doesn't exit: `triggerNVDAExit` refuses). In sleep mode both
  keys reach the page, and input help only describes them.
- **Exit dialog choice:** a letter chooses the next choice starting with it (a drop-down list's type-ahead).

Letters with no simulated command are kept from the page, as unbound keys are.

An NVDA+ key, in any mode, does what NVDA does with it (`inputCore.executeGesture`, `keyboardHandler`), told apart by
NVDA's bindings (the descriptions input help has, the laptop layout's keys, and the one key NVDA binds with no
description, NVDA+Control+F2):
- **Bound, but not simulated:** nothing happens, and the key doesn't reach the page ("NVDA command not simulated").
  All the global information keys are simulated (see above). Of the Tools keys, NVDA+Control+Shift+F1
  (`log_markStartThenCopy`, marking the end of NVDA's log as the start of a fragment to copy) isn't simulated: the
  simulation keeps no log but NVDA+F1's entry, and NVDA+Control+Z (the Python console) isn't either. NVDA+Alt+R and
  NVDA+Alt+Tab (Remote Access) and NVDA+Control+A (the Select Braille Display dialog) aren't simulated: each result
  names its key and what it would open. NVDA+Control+Escape toggles the screen curtain, with its warning dialog
  (see above). The magnifier keys (NVDA+Shift+W, NVDA+Shift+=, NVDA+Shift+-, NVDA+Alt+arrows,
  NVDA+Shift+Alt+arrows, NVDA+Shift+I, NVDA+Shift+L), the braille keys (NVDA+Control+T, NVDA+Alt+T, NVDA+Alt+K,
  NVDA+Alt+L, NVDA+Alt+J), NVDA+Control+Alt+T and NVDA+Control+F3 say what NVDA says (see above). NVDA+Control+S opens the Select Synthesizer dialog (see NVDA's settings above). NVDA+N and NVDA+Q
  open the NVDA menu and the Exit dialog (see above); of the menu's items only Settings..., View log, Revert to saved
  configuration, Reset configuration to factory defaults, Save configuration and Exit are simulated, and the Exit
  dialog's OK exits or restarts NVDA (see above).
- **Not bound** (NVDA+H; in focus mode, browse mode's own keys, whose scripts NVDA doesn't run while it passes keys
  through: NVDA+V, NVDA+Control+F, NVDA+F3, NVDA+Shift+F3, NVDA+F5, NVDA+Shift+F10, NVDA+Shift+Space, the
  NVDA+Control+Alt+arrows table reading keys): NVDA keeps only the NVDA key, which it never passes on, and the rest
  reaches the page. NVDA+H in a focused text field types "h", echoed as any typed character (NVDA+4 on, after the key's
  name, "NVDA+h"), and NVDA+Control+F reaches the page as Control+F, which opens Chrome's find bar. It cuts NVDA's speech off as any key does, and in
  browse mode it isn't kept from the page: with the NVDA key it isn't a character. VoiceOver hears the key reaching the
  page as any page key (its echo of the "h"). In sleep mode, NVDA+ keys reach the page the same way.
- NVDA's own windows (the Elements List, the Find dialog and its message box, the settings dialog, browseable messages,
  the NVDA menu, the Exit dialog, the "Factory Defaults Restored" message box and the screen curtain's warning dialog)
  keep their keys, as above, NVDA's global commands running there, and so does an open JavaScript dialog. While one of
  them is in front, NVDA hears none of the page's events, as its event handler (`shouldAcceptEvent`) refuses events from a
  window outside the foreground application: no live region or alert (its in-process live region hook ignores a window
  outside the foreground one, and nothing is brailled), no form validation message, no `ariaNotify` (its
  `event_UIA_notification` drops one from an application other than the focus's, and cuts no speech off) and no progress
  bar update (unless `ReportBackgroundProgressBars` is on), and no menu a `role=menu` reveals (`menuStart`). They are
  dropped, not queued: closing the window says nothing of them, and only those after it are spoken. Nor does NVDA hear
  the page's own focus moving (a failed form submit moving it to the invalid field, a script's `el.focus()`) or a state
  or name change of the focused element (`aria-expanded`): `shouldAcceptEvent` drops gainFocus, stateChange and
  nameChange too, and Chromium fires no focus event while its view hasn't the focus
  (`BrowserAccessibilityManager::FireFocusEventsIfNeeded`). When Chrome has the focus back it fires one focus event for
  the element then focused, so closing the window speaks the focus as it is by then, once, never the states in between:
  in focus mode the focused element; in browse mode the document and the cursor's line, then, when focus moved meanwhile,
  the new focus, with the switch to focus mode on a field (`autoPassThroughOnFocusChange`). The element focused before
  the window opened isn't spoken again in browse mode (browse mode's `_lastFocusObj`), its line saying its new state. A
  JavaScript dialog, the address bar or another part of Chrome's own UI is the same application: the
  page's events are heard there as before. VoiceOver has no such windows, and its feed is unchanged.

Math is spoken as NVDA speaks it, by MathCAT, the rule engine NVDA bundles (`mathPres`). The simulation runs MathCAT
itself, the version NVDA ships (0.7.2) with its own rules: the `mathcat` package embeds it built for WebAssembly
(`mathcat/mathcat.wasm`, from `mathcat/wasm`, rebuilt with `mathcat/wasm/build.sh`) and runs it with wazero, so it
needs neither cgo nor Rust. Math is a `<math>` element or a `role="math"` element; its MathML is what NVDA's
`ia2Web.Math` takes: a `<math>`'s inner HTML (Chromium's IA2 `math` attribute) in a `<math>` with the element's
language, else a `data-mathml` attribute, else a single `<math>` child's. MathCAT gets NVDA's math settings
(`NVDASettings.Math`, `preset.NVDAMathSettings`: `config.conf["math"]`), as `applyUserPreferences` gives them as
MathCAT starts and again as the Math settings panel is saved (OK, `MathSettingsPanel.onSave`) or a preset sets them
(`session.SetNVDASettings`); NVDA+Control+R puts the settings back but not MathCAT's preferences, as in NVDA. Math
already read is spoken anew under them. NVDA's defaults (`configSpec`'s `[math]`, `preset.NVDAMathDefaults`): English
(`Language`, `en`; NVDA's math language is its own setting, not NVDA's language), ClearSpeak (`SpeechStyles`, by
language: a language with none set speaks ClearSpeak if it has it, else its first style, `getConfigForSpeechStyle`;
zh-TW has SimpleSpeak alone), Medium verbosity (`Verbosity`), no sounds (`SpeechSound`), Spell it out chemistry,
Blindness, Enhanced navigation (`NavMode`) with Medium navigation verbosity (`NavVerbosity`), each new equation
spoken, not described (`Overview` off, `ResetOverview` on), zoom out automatic (`AutoZoomOut`), Control+C copying
MathML (`CopyAs`). "" and 0 stand for the defaults; `preset.Validate` takes configSpec's options and ranges (the rate
10 to 100, the pause factor 1 to 1056 or `preset.NVDAMathPauseFactorNone` for NVDA's 0) and the languages and speech
styles NVDA's panel lists (`preset.NVDAMathLanguages`, `preset.NVDAMathSpeechStyles`). SimpleSpeak, Terse or
Verbose change every word said for math: `1/(x+1)` is "the fraction with numerator 1", "and denominator", "x",
"plus 1" in ClearSpeak and "fraction", "1 over", "x", "plus 1", "end fraction" in SimpleSpeak. A beep
(`SpeechSound` Beep, "Beep at the beginning and end of math") puts "(sound: math start beep)" before math's speech
and "(sound: math end beep)" after it. The rate and the pause factor aren't heard as words (MathCAT's prosody and
breaks), though with no pauses MathCAT's runs of text are spoken as one. MathCAT speaks in SSML that NVDA turns into
its speech (`convertSSMLTextForNVDA`: each run of text an item, a character in character mode an item of its own,
breaks and prosody silent, the language switched to MathCAT's).

- **Browse mode:** NVDA's buffer renders no child of math, so a `<math>` is one line of its own (its display, `math`,
  isn't inline), read as MathCAT's speech: "x", "squared" for `x²`. By line and in say all the field says no role;
  by quick navigation (the bindable `nextMath`) and on focus it is "math" first. A `role="math"` element with no MathML
  is still math, with nothing more to say, except on an `<img>`: NVDA's buffer makes `role="math"` on an `<img>` a
  graphic, with MathML or not (gecko_ia2, #16007: publishers putting `role=math` on images with alt text), so it is
  read as any image ("graphic", then its alt text, by line; "E equals m c squared", "graphic" by G), found by G and
  Shift+G and not by `nextMath`, and isn't math to NVDA+Alt+M at the review cursor.
- **Focus and the navigator object:** NVDA's object speech ends with MathCAT's: focusing `<div role="math"
  data-mathml="…">` says "math", "a", "over", "b"; so do NVDA+Tab and object navigation. `role="math"` on an `<img>`
  with no MathML is a graphic as an object too (`ia2Web.Math._get_role`): focused it says its alt text, "graphic";
  with MathML (`data-mathml`) it is math, as any `role="math"` element.
- **NVDA+Alt+M** ("Begins interaction with math content") is NVDA's in every mode and never reaches the page. It looks
  for math with MathML around the review cursor's position, then at the navigator object; with none, NVDA says "Not
  math". On math, NVDA's focus moves to its math object, which says "math", then MathCAT zooming in ("in base", "x").
  Enter or Space on math in browse mode, and the Elements List's Activate on a link starting with math, start the same
  interaction (`_activatePosition` on a math object); on math with no MathML they do nothing, silently.
  From there MathCAT's navigation commands have the keys (`navCommands.py`): arrows move (Left / Right, Down zooms in,
  Up out), Control+arrows by table cell or digit, Shift+arrows read or change the zoom mode, Control+Shift+arrows
  describe or zoom all the way, Enter and Control+Enter say where you are, Space and its modifiers read, describe or
  toggle the speak mode, Home / End and their modifiers go to a start or end, Backspace back, digits to placemarkers
  (with Control set them, with Shift read them, with Control+Shift describe them), each spoken as MathCAT says it.
  The math settings shape it: the Default navigation mode (`NavMode`) is the mode it starts in (Character: "in
  numerator", "1"), Describe overview (`Overview`) zooms in with an overview ("fraction") instead of the expression,
  Verbose navigation (`NavVerbosity`) says the move first ("zoom in", "move right"), and `ResetNavMode` /
  `ResetOverview` and `AutoZoomOut` are MathCAT's own. Control+C copies the math at the navigation position as
  Copy math as (`CopyAs`) says (`script_rawdataToClip`): MathML ("copy as mathml"), the default; Speech, MathCAT's
  words for it with no SSML ("copy as speech"); LaTeX and ASCIIMath, which NVDA takes from MathCAT's braille in that
  code, which the simulation's MathCAT doesn't give: NVDA says "copy as latex" / "copy as ASCIIMath" and the
  clipboard is left as it is (the result says so). Escape ("Exit math interaction")
  gives focus back: in browse mode NVDA says "<title> document" when the document had focus, then the line at the
  cursor; in focus mode it speaks the focus again. Input help describes each of these keys. Other keys find no browse
  mode document around the math object, so they work as in focus mode; focus moving ends the interaction.

VoiceOver reads math its own way, not with MathCAT (whose speech is NVDA's; NVDA is unchanged; NVDA's math settings don't reach it). Apple: "VoiceOver can read
aloud math equations … encoded using MathML on the web" and "announces 'math' before it begins reading an equation"
([iOS help](https://help.apple.com/ipod-touch/7/en.lproj/iphb89056596.html)); Chromium gives the Mac the structure
(`AXMathBase`, `AXMathSuperscript`, `AXMathSubscript`, `AXMathFractionNumerator` / `Denominator`, `AXMathRootRadicand` /
`Index`, `AXMathUnder` / `Over`, `AXMathPostscripts` / `Prescripts`, in `ax_platform_node_cocoa.mm`). VO-Shift-Down /
VO-Shift-Up, VoiceOver's [interaction commands](https://support.apple.com/guide/voiceover/cpvokys07/mac), are assumed
to enter and leave an equation's parts (low confidence: Apple documents no Mac math navigation) (`session/vomath.go`):
- A `<math>` is one item, said "math", then its expression in words: a superscript 2 "squared", 3 "cubed", any other
  "to the power of n"; a fraction "a over b"; a square root "square root of …" (an `<mroot>` with index 3 "cube root of
  …", any other "root with index n of …"); a subscript "sub" ("z sub 1"); an under- or overscript "under" / "over";
  a prescript "presub" / "presuperscript". Chromium's mathematical italic letters (𝑥) are read as plain ones; operators
  are read as their symbols, which VoiceOver's punctuation names ("plus"). `<math><msup><mi>x</mi><mn>2</mn></msup></math>`
  is "math", "x squared". So say the VoiceOver cursor, focus speech (a focusable `<math>`; `FocusedElement.VoiceOverMath`,
  not in the JSON), VO+A and the Item Chooser ("math x squared"). Its hint is a group's: "You are currently on a math."
  then "To enter this math, press Control-Option-Shift-Down Arrow."
  VO+ArrowRight steps over it: its parts aren't in the walk.
- **VO+Shift+ArrowDown** interacts with it, onto its first top-level part (a `<math>` or row holding one element has
  that element's parts: x²'s are its base and exponent). **VO+ArrowRight / VO+ArrowLeft** step through the parts
  without leaving it (`(sound: boundary)` at either end), each said in the same words as its place in the expression
  has it: "x", then "squared"; a fraction's "a", then "over b"; a subscript "sub 1"; a root's index "index 3". A part
  with parts of its own (a fraction, root, script or row) is a group ("You are currently on a group, inside of a math."):
  VO+Shift+ArrowDown goes one level deeper, and **VO+Shift+ArrowUp** back out (`(sound: stop interacting)`, then "out
  of group" leaving such a part (low confidence), "out of math" leaving the `<math>` itself).
- Apple publishes none of the Mac's math words, so all of them ("squared", "cubed", "to the power of", "over", "square
  root of", "sub", …) are low confidence, kept in one table (`voWords` in `session/voiceover.go`) to be corrected. A
  `role="math"` element is as before ("math" alone; VoiceOver doesn't read `data-mathml`).

It is recorded as it happens, not worked out from where the page ends up: `Run` and `Loop` call `session.StartAnnouncing` for a preset that perceives the focused element. From then on the page queues the element focused at every `focusin`, and at every change to the focused element or its active descendant (`input`, `change`, and the attributes a screen reader announces). Some changes it queues for NVDA alone, which VoiceOver isn't told of and goes on from the element as it last heard of it: a change to the text inside the `aria-describedby` targets of the focused element or its active descendant (its description), an `aria-sort` or `aria-current`, and those attributes on any of their ancestors (a focus ancestor's states). Go turns each into an announcement, in the background as the page signals, after each action `Perform` runs, and when a turn takes them with `session.TakeAnnouncements`, which also empties the store. So a batch of actions (Tab, Tab, Space, …) is heard step by step, and so are changes the page makes by itself, such as a dialog taking focus while the agent is thinking. Switching tabs announces where focus is in the new one; NVDA, which keeps a browse mode document per tab (its mode, reading cursor, selection and the element last focused there), says on coming back to a tab it has been in what its `event_treeInterceptor_gainFocus` does: the mode's sound when the tab's mode differs from the one NVDA was in (its name, "Browse mode" / "Focus mode", after the rest in browse mode and before "<title> document" in focus mode, with `PassThroughAudioIndication` off), then in browse mode "<title> document" and the selected text ("selected …") or the line at the cursor, which reading goes on from, without re-announcing the element it last saw focused there (focus that moved while the tab was hidden is spoken, moving the cursor); in focus mode the focus, "<title> document" when it is on the document, then the document's text (its first line, or "selected …": see focus lost). Asleep it says nothing. A tab entered for the first time, or whose document changed while hidden, is met as a page load. A tab the page opens itself during an action (a `target=_blank` link activated with Enter or Space, in NVDA's browse mode too, or a click; `window.open()`; a form with `target=_blank`) becomes the active tab, as Chrome brings it to the front (`session/popups.go`): Blink's `NavigationPolicyForCreateWindow` keeps the page's own policy, a foreground tab or a popup, when the input has no modifier, and only Enter with the new-tab modifier (Control, or Command on a Mac) and neither Shift nor Alt, or a middle click, gives a background tab (Control+Alt is the split view). So once the new document has loaded, NVDA hears its page load as on a tab entered the first time (the title and say all, "<title> document", or focus mode on a focused field), each tab keeping its own cursor, mode and native selection mode, and the action's result says that the page opened tab N of M and that it is now active. Control+Enter (Command+Enter on a Mac) in browse mode, one of NVDA's passThrough keys, reaches the page with its modifier and leaves the tab behind, the result saying so, as the context menu's "Open link in new tab" does. When the page closes the tab it opened (`window.close()`), the tab that opened it is active again, its focus spoken as after `tabClose`. VoiceOver shares the active tab and enters it as `tabSwitch` does: it hears what the action set off in the opener, then what Chrome on macOS posts as the new tab gains window focus (the focused element, or the page title and "web content"); the same goes for the tab it returns to after `window.close()`. A tab the page closes with no opener to return to (one opened in the background, then switched to) gives way to its neighbour, as `tabClose` does; a background tab remembers the tab that opened it. A tab a page opens as it loads by itself (`Navigate`, a page's script without an action) stays in the background. VoiceOver hears what Chrome on macOS posts when the tab's web contents gains window focus (`OnWindowFocused`, a focus event on the focused node every time): an element focused there is its focus change, spoken in full; with nothing focused, the root web area, which it speaks as on a page load, the page's title then "web content", its cursor starting over at the top. A document still loading, or that loaded while hidden, gets only VoiceOver's page load (see Page load), whatever NVDA's mode. Focus inside an iframe is heard too: each frame's document queues its own focus (its `<iframe>` element, the parent's active element then, isn't), and the frames' queues are read together in the order things happened. Its `context` includes the page's context of the `<iframe>`, then the frame (role `iframe`, named by its `title`) and its document (role `frameDocument`, named by its title): NVDA announces both as it enters them ("Pay frame", "Card document"), as presentable focus ancestors; VoiceOver has no word for either. Every iframe Chromium runs in the tab's process is reached, which in the browser Playwright drives is all of them, cross-origin ones included; one in another process would stay silent and empty.

Live regions are heard too, in order with the focus announcements: what the page announces without moving focus, such as search result counts, "Saved" toasts and form errors. A live region is an element with `aria-live="polite"` or `"assertive"`, or the role `status` or `log` (polite) or `alert` (assertive), an `<output>` without a `role` being a `status` (as Chromium maps it, `ax_node_object.cc`), inherited from the nearest ancestor that sets one; an explicit `aria-live` wins over the role, and `aria-live="off"`, `timer` and `marquee` are silent. The page applies no screen reader's rules. It records each batch of DOM changes that touches a region, as data: the changes, and a copy of the region as it was then (its elements, attributes, styles and text). Go applies each reader's rules to it. They follow the screen-reader rules (VoiceOver's; NVDA's differ as above):

- **What is spoken:** only changes `aria-relevant` covers (by default `additions text`: the added content and the changed text; `removals` only when listed) that change what is rendered. With `aria-atomic="true"` (the default for `alert` and `status`) such a change speaks the whole region; otherwise only the change itself. Changes in the same region from one task are spoken once, so a re-render isn't read word by word.
- **What is silent:** hidden content (`display:none`, `visibility:hidden`, `hidden`, `aria-hidden="true"`), blank text, replacing text with identical text (compared as rendered: runs of space, tab, line feed, carriage return and form feed, such as the line breaks between an indented region's elements, count as one space, and none at the ends; other spaces count exactly, so a repeat an app forces with an NBSP or a thin space is spoken), a region under `aria-busy="true"` (spoken once, whole, when it stops being busy), and a region inserted already filled, except an `alert`, which is spoken, as is one revealed or given the `alert` role. What the page shows while it first loads is silent too. One known limit: a removed node is already detached, so its CSS can't be read, and removing stylesheet-hidden text from a region whose `aria-relevant` lists `removals` is spoken (text hidden with `hidden` or `aria-hidden` stays silent). An extra announcement is the safer mistake than a missed one.
- **VoiceOver's memory of a region's text:** VoiceOver remembers, for each atomic region element (`role="status"`, `aria-atomic="true"`; not alerts), the last non-empty text it saw there, the text the region held when it was inserted (or revealed) already filled included, though it wasn't spoken then, and says nothing for a change that leaves the region's whole text that text. So a page that clears a status region and writes "Saved" again in a later task is heard once by VoiceOver and every time by NVDA, which keeps no such memory (an atomic region's text left as it was in one task is silent for both, as above). The comparison is exact: case, punctuation, a no-break or thin space all make other text (white space that layout collapses doesn't). Only other text in the same element replaces the memory: not time, clearing the region, other regions' messages, focus speech or VoiceOver's own. It is kept per document, by element, so the same text in another region is spoken, and a remounted region (a new element) starts with none. Measured with real VoiceOver (macOS 27.2.1) and Chrome on `role="status"` regions only (other `aria-atomic="true"` regions are assumed alike, low confidence), up to 60 s apart (`liveSaid` in `session/livenvda.go`); Chromium only posts `kAXLiveRegionChangedNotification` and VoiceOver reads the region itself. Not measured, so as before: alerts (an alert cleared and given the same text again is spoken again, with the alert sound, as Chromium posts other notifications for it), non-atomic regions (they repeat), regions already in the page when it loads (no memory until their text first changes), and whether the memory moves on with web announcements off or the region silenced (it does here, low confidence).
- **What is heard:** the text alone, as a screen reader says it, whatever the politeness, each announcement capped at 1024 characters. VoiceOver plays its alert earcon, `(sound: alert)`, VoiceOver's alone, just before what an assertive region (`role="alert"` or `aria-live="assertive"`, the politeness VoiceOver reads) says, whether the content is inserted already filled, revealed, given the role or updated. A polite region (`aria-live="polite"`, `role="status"`, or an alert made polite with `aria-live="polite"`) gets none. When both readers say the alert it stays one item for both, the sound before it in VoiceOver's feed; NVDA's feed doesn't change. No VoiceOver speech, no sound: not with web announcements off, a region silenced, a region outside the active modal dialog, or VoiceOver off. Patrick H. Lauke's [live region tests](https://patrickhlauke.github.io/aria/tests/live-regions/results.html) (VoiceOver on macOS 14.4.1 with Chrome 124 and with Safari 17.4.1) record `aria-live="assertive"` and `role="alert"` as "prefixed with earcon" with content injected; medium confidence that it plays, and Apple doesn't name the sound (low confidence on the name). Chatty regions aren't throttled: they are recorded in full, within the page queue's limit of 1000 entries (a batch of changes is one).
- **Chrome's form validation message (VoiceOver and NVDA):** when a form fails Chrome's interactive validation (a submit by Enter in a field, a submit button or `requestSubmit()`, or the page's `reportValidity()`, with a control required and empty, a `type=email` / `url` mismatch, `pattern`, `min` / `max` / `step`, `minlength` / `maxlength` or `setCustomValidity(text)`), VoiceOver says Chrome's validation message after the field's focus speech: the field focus moves to, then `(sound: alert)` and, for example, "Please fill out this field." (or "Please include an '@' in the email address. 'ann' is missing an '@'.", the page's `setCustomValidity` text, a pattern mismatch's message followed by the field's `title`). Blink adds a synthetic alert for the bubble under the document root, made anew each time it shows so that an alert event fires (`ax_object_cache_impl.cc`'s `GetOrCreateValidationMessageObject`, `RemoveValidationMessageObjectWithCleanLayout`), and VoiceOver reads it as it reads a new `role="alert"`: it cuts off what VoiceOver was saying and is listed by VO+N. The text is the control's `validationMessage` (Chrome's `IDS_FORM_VALIDATION_*` strings). The page notes the failure by a capture-phase listener for the `invalid` event on the document and reads the first invalid control whose event the page didn't cancel, once focus has moved to it. There is none when the control has an `aria-errormessage` that points at an element (Blink's `ValidationMessageObjectIfInvalid` leaves the object out), when the page cancels the `invalid` event (no bubble), for a form with `novalidate` or a submitter with `formnovalidate` (nothing is validated), for `checkValidity()` (no bubble), with "Enable Web Announcements" off, or with the page silenced by "Toggle announcements for web region" (the alert hangs off the document root, in no region). High confidence that the alert exists; medium confidence on VoiceOver's exact speech (no recording of VoiceOver reading Chrome's bubble was found). NVDA hears it too: Chromium on Windows fires `EVENT_SYSTEM_ALERT` for the new object (`browser_accessibility_manager_win.cc`, `AXEventGenerator::Event::ALERT`), and NVDA's IAccessible `event_alert` speaks it as an object on focus (`speakObject`, `Spri.NOW`), as it does an alert the page adds (Alerts, above). Blink's validation message object has the message as its name (its text alternative, from contents: the message, then the sub-message), no description and no children, so after the field's focus speech NVDA says the message, then "alert" (nvdalocale's role word), through NVDA's symbol processing ("Please include an at in the email address. ann' is missing an at ." at symbol level some). It cuts nothing off (an alert interrupts what NVDA is saying, which resumes), and comes after the switch to focus mode when Enter on a submit button in browse mode moves focus into the field. The same cases give NVDA nothing (`aria-errormessage`, a cancelled `invalid` event, `novalidate` / `formnovalidate`, `checkValidity()`); NVDA says nothing in sleep mode (its event handler runs no alert event asleep, unlike live regions) or the off speech mode, and VoiceOver's "Enable Web Announcements" and "Toggle announcements for web region" don't affect it.

Only the active tab is heard, its iframes included: live regions in background tabs are silent.

**ARIA set through `ElementInternals`:** a custom element can set its ARIA on its internals (`this.attachInternals()`, then `internals.role = 'status'`, `internals.ariaCurrent = 'page'`) instead of attributes. Chromium reads these as defaults whenever the content attribute is absent (`AXObject::AriaAttribute` falls back to `GetInternalsAttribute`), so they reach NVDA and VoiceOver like any other ARIA. The page side wraps `attachInternals` to keep each element's internals, and reads `role`, `aria-current`, `aria-sort`, `aria-live`, `aria-atomic`, `aria-relevant` and `aria-busy` that way, a content attribute still winning (`aria-current="false"` over internals' `page`). So an element whose internals make it `role = 'status'`, or `ariaLive = 'polite'`, is a live region to both readers' rules ("Saved" when its text changes; atomic as the role or `ariaAtomic` says), and is one VoiceOver's "Toggle announcements for web region" can silence. A focused element's (or its active descendant's) `ariaCurrent` is said ("Home", "link", "current page" from NVDA; "current page", "link", "Home" from VoiceOver), and so is a focus ancestor's as focus enters it and browse mode's ("link", "current page", "Home"), with a header's `ariaSort`. Internals made before the page side started (before announcing began on that page; it starts in every new document) can't be seen, and neither browse mode nor the focus reads them while the session isn't announcing. A change to these properties after the element is made sets no attribute, so no live region change follows from it (a region made busy, or given its role, by its internals later is read as it is at the next change).

**Shadow DOM (web components: Lit, Shoelace, Ionic, Salesforce LWC):** Chromium builds its accessibility tree from the flat tree, so to NVDA a component's shadow root is the page like any other, and it fires the same events for what changes there (live region changed, state change, description change, selection). A `MutationObserver` on the document sees nothing inside a shadow root, and `document.activeElement` is the host when focus is inside one, so the page side wraps `Element.prototype.attachShadow` (closed roots included) and finds the open roots already there and those the parser makes (declarative shadow DOM). Each root gets the same observers the document has for NVDA (state changes of the focus and its ancestors, the description's text, the selection in what the focus controls, live regions, range values), and its own `focusin` listener, as a focus move between two elements in one root fires none on the document. NVDA's focus is the element inside (`FocusedElement.NVDAFocus`, marked `ComponentFocus`), so NVDA says "More", "button", "collapsed" tabbing to a component's disclosure button, then "expanded" when it toggles `aria-expanded`, the new text of its `aria-describedby` target, a polite region's insertion ("Saved") and an item selected in the list it controls. VoiceOver hears the same tree: Chromium's focus is the inner element, not the host, and `BrowserAccessibilityManagerMac` posts `NSAccessibilityFocusedUIElementChangedNotification`, value changed, `kAXExpandedChangedNotification` and `kAXLiveRegionChangedNotification` for it as for the light DOM ([browser_accessibility_manager_mac.mm](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm)). So VoiceOver's focus is the inner element too (`preset.VoiceOverFocus`; the host is never said first), and its cursor follows it: "More", "collapsed", "button" tabbing to the disclosure button, "More", "expanded", "button" when it expands (the control read again), "Unmute" when the text of the focused button's `aria-labelledby` target changes (`aria-current` stays NVDA's alone), "Name", "edit text", "Your full name" when focus moves to a field inside the same root (the description as custom content), its hint after the pause, typing in a field inside a component echoed as in the light DOM ("a", "b"; an editable combo box's "c" after its popup, Enter's value after the reread), and the shadow root's live regions by VoiceOver's live region rules ("Saved"; a reveal by CSS, a popover or `<details>` too). A script's change that sets no attribute (`input.checked = true`, `ElementInternals`' ARIA) to the focused element inside a shadow root is heard by both, as in the light DOM: NVDA's "checked", then VoiceOver's "checked", "Agree", "checkbox"; a component's `this.internals.ariaExpanded = 'true'` NVDA's "expanded", then VoiceOver's "Filters", "expanded", "button" (live text given with it cuts VoiceOver's off). VoiceOver says nothing for a description change (DESCRIPTION_CHANGED is among the Mac manager's unused events) or the item selected in the list the focus controls (NVDA's `event_selection`). An editable combo box inside a component gets VoiceOver's selected-children behaviour (`preset.VoiceOverEditableComboBox` on the inner element). ARIA a component sets through `ElementInternals` (`this.internals.ariaExpanded = 'true'`) changes no attribute, so only the property hooks hear it (NVDA's focus, then VoiceOver's same-element change); no change is heard in a closed root made before the page side started (it starts in every new document), or a declarative closed one; nor a date, time or media input inside a component, where NVDA's focus stays on the component's host ("section"). Ids (`aria-controls`, `aria-describedby`, `aria-activedescendant`) resolve only within the element's own shadow root, as in Chromium. A live region outside a component is found from a change inside it, but its text is the light DOM's (the host's children, not its shadow content).

Each focus announcement comes from `preset.Announce(cur, prev, language)`, which behaves like a real screen reader, speaking only about what happened:

- **Focus moved** (or nothing was focused before): the context focus has just entered, then the element, then its active descendant if it has one. The context is the landmarks, groups, lists and dialogs not shared with the previous focus, each as its name and role. In VoiceOver's wording an entered list adds its count of list items after its role, as the VoiceOver cursor says a list group ("list", "3 items"; "1 item" for one; from `ContextItem.ListItems`, not in the JSON: the list items the cursor counts, its nested lists' apart), and says "list" alone when the count isn't known. A `<dl>` focus enters (Tab to a link in a `<dd>`, or to a focusable `<dt>`) is said the same way before what it holds, its count being its terms and definitions as the cursor counts them ("definition list", "4 items", "definition", "link", "Red"; see the VoiceOver cursor above for the count's low confidence): a `<dl>` has no ARIA role, so it isn't in the context (nor the JSON); the session hangs it on the context item inside it (`ContextItem.VoiceOverDescriptionList`, or `FocusedElement.VoiceOverDescriptionList` for a `<dt>` or `<dd>` focused itself), which only VoiceOver's focus speech reads. TetraLogical's [VoiceOver on macOS results](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html) record `<ul>` and `<ol>` as "list, X items", but not specifically as focus enters them, and Apple doesn't print it: medium-low confidence. NVDA's focus speech has no list item counts. An entered `role="menu"` or `role="menubar"` is the exception in VoiceOver's wording: it comes after the element, as its role and its name if any, with no count of menu items, and the element keeps its position: "Rename, menu item, 1 of 3, menu, Actions", as real VoiceOver with Chrome says opening a menu button's menu (recorded on macOS 26.7.3 with Chrome 158, and measured on macOS 27.2.1; a dialog's menu named like the dialog, "Export to CSV, menu item, 1 of 2, menu, Revenue by region", after the dialog). ARIA-AT's older [VoiceOver with Chrome navigation menu button report](https://aria-at.w3.org/report/1205/targets/187) has the same order with the menu's count and no position (Safari [says the menu first](https://aria-at.w3.org/report/163639/targets/364)). Two entered at once are said the innermost first. Medium confidence for a menu, low for a menu bar, which follows the same rule unrecorded (`voMenuAfterItem` in `preset/announce.go`). A focused `menu` or `menubar` with an `aria-activedescendant` (there and not ignored) isn't VoiceOver's focus: Chromium on macOS posts its focus change for the active descendant (`BrowserAccessibilityManagerMac::FireGeneratedEvent` keeps the element only for a tree and an editable combo box), so VoiceOver says the item, then the menu as a container entered, with its items' count when the item, a child of the menu, has an explicit `aria-setsize` (Chromium lists `AXARIASetSize` only then): "Summarize, menu item, 1 of 5, menu, Options, 5 items", and with no `aria-setsize` "Rename, menu item, 1 of 3, menu, Actions", as real VoiceOver with Chrome says (recorded on macOS 26.7.3 and 27.2.1; `voDescendantFocus`, `ContextItem.MenuItems` and `ActiveDescendant.AriaSetSize`, not in the JSON). A focused list box with an active descendant (not missing, ignored or outside it, and not a native `<select>`'s dropdown) gets the same focus change, so its option is said as a focused option is, with the list box a container entered that VoiceOver leaves unsaid: `<div role="listbox" aria-label="Fruit" aria-activedescendant="apple">` pointing at a selected "Apple" says "Apple, selected, 1 of 2", not "Fruit, list box, Apple, …", as tabbing onto an option in a list box says "1-3M selected (1 of 4)" (medium confidence: no recording of the list box with an active descendant itself). The list box of a popup Chrome draws still says "list box", "N items"; a grid, a tree, an editable combo box and a native `<select>`'s dropdown keep their own speech. VoiceOver with Chrome, recorded on macOS 27.2.1 with Chrome 158, also says these after the element (and after its active descendant), and these differently:
  - **Landmarks:** only the innermost landmark of the new focus (`banner`, `complementary`, `contentinfo`, `main`, `navigation`, `search`, and `form` or `region` only with a name: `preset.VoiceOverLandmark`), as its name and role, and only when it isn't the one the **VoiceOver cursor** was in: "Note, edit text, main" from the web area, "Date, button, Filters, region" from a link in a navigation, nothing from one control in `main` to another. Leaving a region or a dialog for a control directly in `main` says "main". The cursor follows focus, keeps the landmark it was in when focus is lost to the web area (so focusing a field in `main` again says no "main") and moves as VoiceOver reads (so reading into `main` and then pressing Tab says "Note, edit text"); when a VO key moves the cursor onto a focusable item, it compares with where the cursor came from. The session keeps the cursor's containers (`voCursor.context` in `session/voiceover.go`) and passes them to `preset.AnnounceEachSinceAtWith`; `preset.AnnounceWith` takes the cursor to have followed focus to the previous element. An unnamed `form` or `region` isn't a landmark and isn't said. The rule for `complementary`, `contentinfo`, `form`, `search` and landmarks nested more than one level deep is unrecorded (low confidence)
  - **Groups, tab lists and logs:** a `group` (a fieldset), `tablist` or `log` entered is said after the element, its name then its role ("Express, radio button, Delivery, group"), as recorded with VoiceOver on macOS 26.7.3 (`voGroupAfterItem`). Of the groups entered, only the innermost is said: a button in an `<svg role="group">` "Total Sales, series 1 of 1. …" inside a `role="group"` "Combo chart" says "…, button, Total Sales, series 1 of 1. …, group", not "Combo chart, group" (`voInnermostGroup`; recorded on macOS 26.7.3)
  - **Groups in a list box or menu:** a group whose parent is a `listbox` or `menu` (an option group, a menu's group of items) is said after the element, its name, "group", then its place among the parent's children, its options or menu items (a menu's separators too) and groups alike: "This year to date (YTD), YEAR, group, 2 of 3" for the first option of the second of a list box's three children, "Increase in 2022, menu item, EXPLAIN, group, 2 of 2". The option or menu item in such a group says no position of its own ("This year", not "This year, 2 of 3"), and the menu around the group isn't said; an option or menu item directly in a list box or menu that holds groups counts among its items and groups ("All time, selected, 1 of 3"). VoiceOver counts its parent's children itself, Chromium giving it no position without `aria-posinset` / `aria-setsize` (see VoiceOver's position below); the place is measured from the DOM (`ContextItem.VoiceOverPosInSet`, not in the JSON). As recorded with real VoiceOver and Chrome on macOS 26.7.3 and 27.2.1 (the menu on 26.7.3 only). Not measured: groups nested more than one deep in a list box or menu, separators in a grouped menu, the groups of a list box's active descendant (not said), a tree's groups (see A tree's items)
  - **Toolbars, headings and list boxes:** a `toolbar`, a `heading` (a button in a `role="heading"` says "Rename document Audit walkthrough document, button") or a `listbox` around a focused option ("1-3M, selected, 1 of 4" tabbing into a multi-select list box) entered isn't said, as recorded with real VoiceOver and Chrome on macOS 26.7.3 and 27.2.1 (`voUnsaidOnEntry`; a heading around a link or form field and a single-select list box weren't measured). The list box of a popup Chrome draws keeps its "list box, 3 items" (see VoiceOver hears the popups too, above; `voPopupList`)
  - **Dialogs:** a `dialog` or `alertdialog` entered is said before the element, with its count of items as the VoiceOver cursor counts a group's (`ContextItem.DialogItems`, not in the JSON): "Delete dashboard, dialog, with 2 items, Cancel, button". How VoiceOver counts them wasn't measured (low confidence)

  Every other container (lists, tables, figures, …) keeps its place before the element. NVDA is unchanged. The element is its name, value (an empty field's placeholder in its place, as Chromium gives it to VoiceOver, `AXPlaceholderValue`: "Birthday, MM/DD/YYYY, edit text"), states, role, position ("2 of 5") and description. A native `<select>`, a file input and a meter say their value before their name, as TetraLogical heard VoiceOver with Chrome do ("Medium, Size, menu pop-up, collapsed, button"; "No file chosen, Photo, file upload button", Chrome's own value text; "0.6, Disk, level indicator"). A link keyboard focus reaches (Tab, the page's `focus()`, NVDA's browse mode moving focus) says its states and "link" before its name in VoiceOver's wording, as recorded with real VoiceOver on macOS 26.7.3 with Chrome 158 and Safari 26.6.2: "link", "Edit Revenue"; "current page", "link", "Dashboards"; "visited", "link", "Home". The VoiceOver cursor reaching a link (VO+arrows, the find commands, the rotor, Quick Nav; focus following it there) says its name first, "Read more", "link" (`preset.VoiceOverOptions.Cursor`, `voRoleFirst` in `preset/announce.go`). A Custom order for links in "Additional options" wins over both. Chromium only exposes the link role, `AXVisited` and `AXARIACurrent`: the order is VoiceOver's. Other roles weren't heard role first and keep their name first; NVDA is unchanged.
- **Focus stayed on the same element:** only what changed: the new value (not an editable field's, as `preset.NVDAEditable` counts them: the session echoes its keys instead, see VoiceOver in an editable field, and VoiceOver the text a script puts in or takes out, below), the states it just gained (e.g. `invalid data`), or the new active item when arrowing through a listbox. NVDA also says a new `aria-current` on the focused element ("current page", from a keydown handler on an already-focused nav link or pagination button; nothing when it is removed): Chromium sends `ARIA_CURRENT_CHANGED` as `IA2_EVENT_OBJECT_ATTRIBUTE_CHANGED`, which ia2Web's `event_IA2AttributeChange` speaks for the focus. It also says the new name when the text of the focused element's (or its active descendant's) `aria-labelledby` target or `<label>` changes (a "Mute" / "Unmute" button labelled by a span, a field whose label gains "(required)"): Chromium sends `EVENT_OBJECT_NAMECHANGE` for any name not from contents, and `event_nameChange` speaks it for the focus; an attribute inside the target or label that changes its text (a `hidden` or class removed from a "(required)" span) counts too. A script's change that sets no attribute and dispatches no event is heard too, when it touches the element NVDA has as its focus (inside a shadow root too), its active descendant or an ancestor of either: a checkbox's or radio's `.checked` toggled by a keydown handler ("checked", "not checked"), `.indeterminate = true` ("half checked"), a `<select>`'s `.value` / `.selectedIndex` (also `select.options.selectedIndex`) or an option's `.selected` (the new option), a `form.reset()` restoring a control's state, a range's `.value` / `.valueAsNumber` / `stepUp()` / `stepDown()` (the new value), and ARIA set through `ElementInternals` on a custom element (`this.internals.ariaExpanded = 'true'`: "expanded"; `ariaChecked`, `ariaPressed`, `ariaSelected`, `ariaValueNow`, `ariaDisabled`, `ariaInvalid` and every other `aria*` property; not for an element whose internals were made before the session started announcing on that page, which is heard after a reload). Chromium raises its events from the accessibility tree whatever changed it (`BrowserAccessibilityManagerWin::FireGeneratedEvent`: `CHECKED_STATE_CHANGED`, `SELECTED_VALUE_CHANGED`, `RANGE_VALUE_CHANGED`, `SELECTED_CHANGED`, ...), and NVDA's `event_stateChange` / `event_valueChange` speak them for the focus; the page side wraps those setters (and `attachInternals`, to know an `ElementInternals`' element), queues the change, and only what changed is said. NVDA says nothing for a text field's value set by script (`EditableTextWithAutoSelectDetection.event_valueChange` says nothing). VoiceOver hears them too, after NVDA, in a shadow root as well: `BrowserAccessibilityManagerMac::FireGeneratedEvent` has no focus check, and posts `CHECKED_STATE_CHANGED`, `RANGE_VALUE_CHANGED` and `SELECTED_VALUE_CHANGED` as value changed notifications, `EXPANDED` / `COLLAPSED` as `kAXExpandedChangedNotification` (row expanded / collapsed on a row or tree item) and `INVALID_STATUS_CHANGED` as `kAXInvalidStatusChangedNotification`, so VoiceOver says what it says for the same change made by an attribute, by the rules below: "checked, Subscribe, checkbox", "on, Dark mode, switch", "selected, Bold, toggle button", "Details, expanded, button" (cut off by live text given with it), "row 1 expanded" for a tree item, a range's or `<select>`'s new value. For the focused text field's text changed with no key (a `.value` set on a text input or a textarea, `setRangeText`, `execCommand('insertText')`, a contenteditable editor changed by script, an inline autocompletion or an input mask a timer applies), VoiceOver echoes the text inserted or deleted, never the whole value: `BrowserAccessibilityManagerMac::OnAtomicUpdateFinished` diffs every changed editable's old and new value by their common start and end (`computeTextEdit`), and `VALUE_IN_TEXT_FIELD_CHANGED` posts the value changed notification on the field and the web area with that edit (`AXTextStateChangeTypeEdit`; `AXTextEditTypeTyping` for one inserted character, `AXTextEditTypeInsert` for more, `AXTextEditTypeDelete`), whatever caused it and with no focus check. VoiceOver says it as it says the same data for a key (see VoiceOver in an editable field): `el.value = 'Hello'` on an empty field says "Hello"; one character put in is echoed as typed (with the word it ends); `el.value = ''` on "abc" says "abc" as "When deleting text" has it ("deleting", "abc" at Speak, the delete tone at Play Tone, nothing at Do Nothing); text both taken out and put in says the text put in, as for a key typed over a selection. The text goes through VoiceOver's punctuation, numbers and pronunciation as the key echoes do; a password field plays the secure character sound for each character put in and says nothing for one taken out. Apple prints no words for it: medium-low confidence (the same data VoiceOver echoes for typing and paste); "deleting" is VoiceOver's own word (`voWords`). The page side wraps the text fields' `value` setters, `setRangeText` and `document.execCommand`, and watches the focused contenteditable's mutations, queuing the field (VoiceOver's alone: NVDA's feed is unchanged). A change made while a key the session sent is handled (an input mask in a keydown or input handler, an inline autocompletion typed into) is in that key's echo, and is not said again; text the session put in without a key (Fill, a paste from Chrome's context menu) stays as it was. It says nothing for `ariaSelected`, `ariaDisabled`, `ariaRequired` or `ariaHasPopup` set through `ElementInternals` (unused events on the Mac), or for a change to an ancestor of the focus (only the focused element's own change is diffed). A change to the item under the VoiceOver cursor that isn't focused is said as a change under the cursor (see Changes under the VoiceOver cursor). VoiceOver hears the new name too, in a shadow root as well (Chromium on macOS posts `NSAccessibilityTitleChangedNotification` for every source of a name), but not the `aria-current`, which stays NVDA's alone. VoiceOver hears a change only through the notification Chromium on macOS posts for it (`BrowserAccessibilityManagerMac::FireGeneratedEvent` in [`browser_accessibility_manager_mac.mm`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm)), so of the states it says only checked / unchecked / mixed, on / off, pressed ("selected" for a toggle button), expanded / collapsed and "invalid data" (value, expanded and invalid status changed notifications), with the new value and name. Two of them say the control again, as recorded with real VoiceOver (macOS 27.2.1) and Chrome. A checkbox's, switch's or toggle button's checked or pressed state changing (`CHECKED_STATE_CHANGED`, a value changed notification) says the new state word, then the name and role: "selected, Bold, toggle button", "on, Dark mode, switch", "ticked, Remember me, tick box" in British English; a toggle button released, which has no state word, "Bold, toggle button". A control set to Custom says its name and type in its order. Expanding or collapsing anything but a row, tree item or combo box (`EXPANDED` / `COLLAPSED`, `kAXExpandedChangedNotification`; also `aria-expanded="true"` given where there was none) reads it as on focus, without its context: "Filter details, expanded, button". Chromium posts the same value changed notification for a checkbox or menu item checkbox going to or from "mixed" (Blink reads "mixed" as false on a switch, radio or menu item radio), a radio button, and a menu item checkbox or radio (for every role but a list box option, whose change goes to its container as a selected children change, or nowhere when it has aria-selected), so these say the control again too, without their position: "mixed, Select all, checkbox", "selected, Express, radio button" ("unselected" for a radio unchecked while focused), "checked, Show grid, menu item". Medium-low confidence: inferred from Chromium's code, not recorded with real VoiceOver. A row or tree item says "row *N* expanded" / "row *N* collapsed" instead (see A tree's items), the bare word only when its row number is unknown. Not measured, and still the bare state word: a toggle button going to or from "mixed", a combo box. It says nothing for a new `aria-selected` ("selected" on a tab or option), visited, `aria-current`, `aria-haspopup`, required or disabled ("dimmed"): `ARIA_CURRENT_CHANGED` posts nothing, and `SELECTED_CHANGED`, `ENABLED_CHANGED`, `REQUIRED_STATE_CHANGED` and `HASPOPUP_CHANGED` are among its "Currently unused events on this platform". One exception: when the selection of the focused option or tree item (or the active descendant) toggles in a multi-selectable container, a list box or tree but not a grid or table, with neither the focus nor the active descendant moving, Chromium replaces its native object ("VoiceOver does not read anything if selection changes on the currently focused object, and the focus did not move"), and VoiceOver says the item again in full, as a new focus but without the context it already entered: "Pears, selected, 2 of 3", deselected "Pears, 2 of 3" (medium confidence on the wording). A single-select container's selection change says nothing; a grid's posts selected rows changed, which says nothing either, nor does a disabled item (it has no selection container). Only the focus's own toggle is modelled: Chromium also re-reads when a sibling's selection changes (range selection, Ctrl+A) while the focus stays selected, which the page doesn't report, so VoiceOver says nothing then. NVDA's change speech is unchanged.
  - **An editable combo box's active descendant** (VoiceOver; `preset.VoiceOverEditableComboBox`: a `combobox` on an `<input>` or `<textarea>`, Chromium's `kTextFieldWithComboBox`, such as `<input role="combobox">` (a `contenteditable` combo box is a `kComboBoxMenuButton`, which gets a focus change), not a native `<select>` or a popup Chrome draws): Chromium on macOS posts it as `NSAccessibilitySelectedChildrenChangedNotification` on the combo box, not a focus change ("we don't want to post a focus change because this will take the focus out of the combo box where the user might be typing", `BrowserAccessibilityManagerMac::FireGeneratedEvent`). So a new active descendant says its name and position only, no state word: "Canada", "1 of 4", not "Canada", "selected", "1 of 4". The active descendant going away as the combo box collapses (Enter on an option) reads the combo box again in full, its value first, without its context, before the state change and the key's echo: "Chile", "Country", "list box pop-up", "collapsed", "combo box", "collapsed", "Chile". Expanding (`kAXExpandedChangedNotification`) says "expanded", then the popup it controls (its first `aria-controls` target, which Chromium gives VoiceOver as `AXLinkedUIElements`): its role, name and, for a list box, its count of options, before the typed character's echo: "expanded", "list box", "Countries", "4 items", "c" (the popup from `FocusedElement.VoiceOverPopup`, not in the JSON). The wording of the sequence recorded (Tab, `c`, ArrowDown twice, Enter) is real VoiceOver's (macOS 26.7.3, Chrome 158); nothing recorded the active descendant going away while the combo box stays open (typing after ArrowDown) or Escape, which are said as the rest of the key says them, with no reread (low confidence). A list box, tree or grid with its own `aria-activedescendant` gets a focus change and keeps "selected"; NVDA's speech is unchanged.
- **A tree's items (VoiceOver):** Chromium on macOS gives a tree (`role="tree"`) as an outline (`AXOutline`) and its tree items as its rows, and VoiceOver reads them as rows, as measured with real VoiceOver (macOS 27.2.1) and Chrome on Folders > Sales (Q1, Q2), Marketing (Ads, Events), Finance. Expanding or collapsing a tree item (or a row of a treegrid, grid or table) says "row *N* expanded" / "row *N* collapsed" and nothing else: Chromium posts `NSAccessibilityRowExpandedNotification` / `NSAccessibilityRowCollapsedNotification` for a tree item or row, not the expanded changed notification (`FireGeneratedEvent`'s `EXPANDED` and `COLLAPSED` cases), and *N* is the row's `AXIndex` plus 1: its place among the tree's visible rows, depth first, a collapsed item's hidden children not counted (`treeItemRowIndex` in `browser_accessibility_cocoa.mm`; a row's is its `GetTableRowRowIndex`, its place among its nearest treegrid's, grid's or table's rows), so Marketing is "row 4" with Sales open. Focus on a top-level item says its name, states, "outline row" and its place among its siblings of the tree's visible rows ("Marketing, collapsed, outline row, 2 of 5" with Sales open; an item with `aria-posinset` or `aria-setsize` keeps Chromium's numbers); on a nested item, its name, states and "outline row", no position ("Q1, outline row"). Neither the tree nor its groups nor the parent item are said as focus moves within or into it (the context outside the tree still is), and focus moving from an item to one of its ancestor items says nothing, no hint either, unless the same key press collapsed or expanded that ancestor, which says "row *N* collapsed" / "row *N* expanded" (the same item focused from elsewhere is read). The VoiceOver cursor jumping to the parent row with VO+Command+Backslash reads it as any item it lands on ("Sales, expanded, outline row, 1 of 5"). The session gives the focused element its row number and the tree's count of visible tree items (`FocusedElement.VoiceOverRow` / `VoiceOverTreeRows`, not in the JSON, from Chromium's accessibility tree, `session/voutline.go`). Not measured, so as before or as above: deeper levels (any item inside another item is nested), a treegrid's focus speech, a tree using `aria-activedescendant` and selected items. NVDA's speech is unchanged.
- **Nothing changed, nothing focused, or the element is hidden from screen readers:** nothing. When neither screen reader said anything since the last turn, the agent is told so.
- **Focus lost** (the focused element removed from the DOM, hidden with `display:none`, `hidden` or `inert`, or blurred with `element.blur()`; a same-page link to a target that can't take focus too, Chrome clearing focus): Chromium makes the top document the focus (`BrowserAccessibilityManager::GetFocusFromThisOrDescendantFrame`: "if nothing is focused, then the top document has the focus"), and NVDA gets a focus event on it. In focus mode browseMode's `event_gainFocus` passes it on (`passThrough`), and the document speaks itself as focus: "<title> document" ("Checkout", "document"; the focused and read-only states left out, as for any focus speech), in NVDA's speech mode, then the document's text (below), cutting off the focus speech of the elements focus left in the same batch; NVDA stays in focus mode, with no sound. In browse mode it returns silently, the cursor staying where it was (`getObjectSpeech` reports no text for the root of a browse mode document that isn't passing keys through). Either way it forgets the control Alt+ArrowDown expanded (see Expanding a control). Asleep NVDA says nothing; a focus arriving straight after (queued before it is processed) wins, as NVDA's focus events coalesce. The page notices a removed element without a `focusout` (Chrome fires none): its MutationObserver sees `document.activeElement` fall back to the body. Only the top document's loss is spoken. VoiceOver, whatever NVDA's mode (asleep included), hears what Chrome on macOS posts for it: `NSAccessibilityFocusedUIElementChangedNotification` for the root web area (`BrowserAccessibilityManagerMac::FireFocusEvent`), which it speaks as any new focus, the page's title then "web content" (`preset.VoiceOverWebArea`, with German "HTML-Inhalte"): "Case 47 — Screen reader comparison lab web content", as real VoiceOver with Chrome said it on macOS 26.7.3 and 27.2.1, not Chrome's role description "HTML content", the word VoiceOver says for the web area everywhere. The cursor, when it was on the element that lost focus (not with cursor tracking off), follows focus to the web area, its next VO-Right going to the page's first item (not measured: low confidence); a cursor on another item stays there. The landmark it was in stays the one focus speech compares with (see Landmarks). A focus arriving straight after wins for VoiceOver too. A loss inside an iframe, an untitled page (the word alone) and whether a hint follows are not measured.
  - **Tab off the page's end** (Tab on the page's last element in tab order, Shift+Tab on its first: `tabLeavesPage`): Chromium hands focus to the browser's UI, not the web area. `ChromeWebContentsViewDelegateViews::TakeFocus` returns `ChromeWebContentsViewFocusHelper::TakeFocus`, which calls the window's `FocusManager::AdvanceFocus(reverse)`; the tab strip and the toolbar buttons take focus only with keyboard accessibility on, and macOS's full keyboard access is off by default, so either way the address bar gets focus, all of it selected (`OmniboxViewViews::SetFocus`); on Windows the toolbar buttons are reached only by Alt+Shift+T or F6, so Tab reaches the address bar there too. VoiceOver says the address bar as on Command+L (`tabOffVO`, `sayChromeFieldVO`): "Address and search bar", the page's address, "edit text", then the address and "selected", and not the web area's title and "web content". This is read from Chromium's source, not recorded: medium confidence. Only the speech is simulated: VoiceOver's cursor stays where it was (not moved into Chrome's window), and focus stays in the page, so typing, Enter, Command+L and Escape after it still act on the page. NVDA says the address bar too, as on Control+L (`tabOffNVDA`, `sayJSDialogControl`): "Address and search bar", "edit", "selected" and the address, in browse mode and focus mode alike, since focus left the browse mode document; not "<title> document" and the document's text (`focusLostNVDA`), nor silence. Asleep it says nothing, with speech mode off nothing is heard, and with one of NVDA's windows in front it hears nothing, as for Control+L and any focus change. NVDA's mode doesn't change, and the simulated address bar doesn't get focus (`st.omnibox` unset): the next Tab (Shift+Tab) goes back into the page, to its first (last) element, as Chrome's Tab from the address bar does. NVDA hears that as focus coming back from outside the document (`tabbedOff`, `announceFocusWith`, as `returnToDocument`): in browse mode the document ("<title> document") and the line at its cursor, then the control unless it is the one focus left from (`enteringFromOutside`, `_lastFocusObj`); in focus mode the root document (`event_focusEntered`), then the control.
  - **The document's text** (`session/doctext.go`), read after "<title> document" wherever NVDA speaks the page's document as focus in focus mode (focus lost, a page load with `EnableOnPageLoad` off, coming back to a tab in focus mode with the page's focus on the document, focus coming back to the document from NVDA's own dialogs and messages or an application left) and on NVDA+Tab with nothing focused in focus mode. NVDA's `speech.getObjectSpeech` reports an object's text content when its `_hasNavigableText` is true, which it is for a document (`NVDAObjects/__init__.py`), except for a browse mode root not passing keys through: with a selection that isn't collapsed it says "selected …" (`getPreselectedTextSpeech`), else the line there (by line, `OutputReason.CARET`), "blank" for a blank one. Chrome's non-editable document is `chromium.Document` without the Editor overlay (added only with `IA2_STATE_EDITABLE`), so its text is the root's own IAccessibleText (`IA2TextTextInfo`), which doesn't step into child objects: Chromium's hypertext for the root web area holds the text directly under it (`<body>` is ignored when it has a block child; a body of inline content alone is an unignored generic, one embedded object character, so nothing is heard) and one embedded object character (U+FFFC) for each other child, a paragraph, heading, landmark or button. English NVDA has no symbol for it (some locales do, such as zh_HK, which says it), so such a child is heard as nothing, not "blank": `<body>Hello <button>OK</button><p>…</p></body>` reads "Hello", a page starting with a heading or `<main>` adds nothing audible, an empty one "blank". Chromium's `get_caretOffset` gives 0 (S_FALSE, success to comtypes) without a visible caret or selection, so with a collapsed selection the line is the first: the root's text children and inline children up to its first child laid out as a block (or a line break), or that block child alone when it comes first. The line also ends where the root's text wraps on screen: Chromium maps NVDA's `IA2_TEXT_BOUNDARY_LINE` to `kLineStart` (`ax_platform_text_boundary.cc`), whose lines come from layout's inline text boxes, so a long text run in a narrow body reads only its first drawn line (the session measures it on the page). A selection is the root's: its own text in it, and the embedded character of each child it reaches into (selecting text inside a paragraph says "selected" alone). Known cost: finding the root's children builds the whole page buffer (`buildVbuf`) on each focus loss, page load, tab return and NVDA+Tab in focus mode (about 0.4 s at 1,000 links, 1.6 s at 4,000), where only the document title was read before; focus coming back from a dialog reuses its buffer. Fetching only the root's children is not done. The editable top document (`designMode`) reads its line at the caret as a rich text editor's instead, on focus lost too ("Design document editable Second line"). VoiceOver says the web area for it, as on any focus loss.
- **Title changed:** NVDA says nothing when a script changes `document.title` (a single-page app's route change, an unread count like "Inbox (3)"), with or without focus. Chromium's `AXEventGenerator` adds no `NAME_CHANGED` event for the tree's root (`ui/accessibility/ax_event_generator.cc`: `if (node != tree->root())`), only `DOCUMENT_TITLE_CHANGED`, which `BrowserAccessibilityManagerWin` ignores, so no `EVENT_OBJECT_NAMECHANGE` reaches NVDA and `NVDAObject.event_nameChange` never runs for it. This is why single-page apps announce route changes through a live region. VoiceOver's feed says nothing for it either.

For example, tabbing into a radio group (a checked "Ascending", 1 of 2, in the group "Sort by" in the form "Prefs" in the main landmark). With the default preset VoiceOver's feed goes on after these words with its hint, after a pause ("You are currently on a radio button, 1 of 2, inside of a group.", "To select this option, press Control-Option-Space."; see `VoiceOverHintsOff`), left out of the blocks below (after the down arrow the hint says "2 of 2"):

```
VoiceOver said, in order:
- Ascending
- selected
- radio button
- 1 of 2
- Sort by
- group
- Prefs
- form
NVDA said, in order:
- main landmark
- Prefs
- form landmark
- Sort by
- grouping
- Ascending
- radio button
- checked
- 1 of 2
```

and then pressing the down arrow, which checks "Descending", 2 of 2, in the same group:

```
VoiceOver said, in order:
- Descending
- selected
- radio button
- 2 of 2
NVDA said, in order:
- Descending
- radio button
- checked
- 2 of 2
```

VoiceOver's wording is modelled on VoiceOver ("edit text", "menu pop-up", "dimmed", "heading level 2"). Except where noted below, the role VoiceOver speaks is what Chromium gives it as `AXRoleDescription` (`accessibilityRoleDescription` in Chromium's `ui/accessibility/platform/ax_platform_node_cocoa.mm`): an `aria-roledescription`, lower case (Chromium lowercases it), first; for a colour well, image, time input, meter, tab list, tree and tree item, AppKit's `NSAccessibilityRoleDescription` ("color well", "time field", "outline", "outline row"; Apple doesn't publish these words: medium confidence; for a time input Chromium skips its own `IDS_AX_ROLE_INPUT_TIME`, "time picker", on purpose, commented `// Use platform's "time field"`); for a header "banner"; for the rest Chromium's localized role description (`GetLocalizedStringForRoleDescription` in `ui/accessibility/platform/browser_accessibility.cc`, its English strings in `ui/strings/ax_strings.grd`), so an `<input type="email">`, `tel` or `url` is "email", "telephone" or "url" (any other single-line text field "edit text"), a multi-line text field (a `<textarea>`, `role="textbox"` with `aria-multiline="true"`) a "text entry area" (Chromium gives it AppKit's `AXTextArea` role and no description of its own, so VoiceOver speaks AppKit's word, as recorded with real VoiceOver and Chrome on macOS 26.7.3 and 27.2.1: "Message", the text, "text entry area"; an `aria-roledescription` and a search field's "search text field" still win), a date input a "date picker" (`datetime-local`, `week` and `month` a "local date and time picker", "week picker" and "month picker"), a spin button, `role="spinbutton"` or `<input type="number">`, a "stepper" (`IDS_AX_ROLE_SPIN_BUTTON`'s macOS string; "spin button" elsewhere), `role="tooltip"` a "tooltip", a tree grid a "tree grid", `role="searchbox"` and `<input type="search">` a "search text field" (`IDS_AX_ROLE_SEARCH_BOX` is "search box" on Windows only), `role="separator"` and `<hr>` a "splitter", `<mark>` a "highlight", `<dl>` a "definition list", and each DPUB `doc-*` role its own word ("footnote", "table of contents", "chapter", "note reference", "back link", …). Focus speech, the VoiceOver cursor, its rotor and Item Chooser, and its hints use the same words; the input type comes from the DOM (`AXState.InputType`, not in the JSON; `AXState.DetailsElement` marks a `<details>` too, but VoiceOver says it as any group, so it changes no output). For date, time and number inputs, TetraLogical's VoiceOver rows ([VO-mac.html](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html), macOS 15.5, not split between Chrome 139 and Safari 18.5: the value then "date area" / "time area", "incremental edit text number field") aren't followed, nor their value-before-name order: "date area" and "time area" fit WebKit's `AXDateTimeArea`, which [w3c/aria PR #2901](https://github.com/w3c/aria/pull/2901) says is Safari's alone (Chrome gives `AXDateField`, as HTML-AAM does, and `AXTimeField`), and the number row fits no word Chrome hands VoiceOver for its `AXIncrementor`, so the rows are taken as Safari's. Medium confidence for "date picker", the `DateTime` words and "time field", medium-high for "stepper", from Chromium's source: no recording of VoiceOver with Chrome on these inputs was found. NVDA has its own words for these (see its Roles below). Where TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5 say otherwise, its words are followed (`voHeardWords` in `preset/announce.go`, each with its confidence): a `<blockquote>` says no word and is no group (Chromium's `IDS_AX_ROLE_BLOCKQUOTE` is "blockquote"), a named `<output>` or `role="status"` its value then "status" (none without a name), a titled `<abbr>` its title, "group", its text, a named `<video>` its name, "group" (none without a name), and a list box's `<optgroup>` labelled by `aria-label` or `aria-labelledby` its label, "dimmed" (see the VoiceOver cursor above). Chromium gives VoiceOver a link's visited state (`AXVisited`), `aria-current` (`AXARIACurrent`) and "toggle button" as the role of a button with `aria-pressed`, so VoiceOver says "visited" and "current page" / "current step" / "current location" / "current date" / "current time" ("current" for `true`) among the states, before the role ("Home, visited, current page, link" as the VoiceOver cursor says it; "visited, current page, link, Home" as keyboard focus reaches it, see Focus moved), and "Bold, selected, toggle button" for a pressed one ("mixed" for a half pressed one, nothing for one not pressed). A toggle button says no "collapsed" / "expanded" for its `aria-expanded` on focus or on the VoiceOver cursor ("Static period, toggle button", not "Static period, collapsed, toggle button"), as real VoiceOver with Chrome does (macOS 26.7.3 and 27.2.1): Chromium exposes it to macOS as a check box (`kToggleButton` → `NSAccessibilityCheckBoxRole`, `ax_platform_node_cocoa.mm`), read with its value word and role (`voUnsaidExpanded`); a plain button keeps "collapsed" / "expanded", and a toggle button whose `aria-expanded` changes while focused is still read with its new state word (not measured); a new `aria-current` on the focused element is not spoken: Chromium posts VoiceOver no notification for it (`ARIA_CURRENT_CHANGED`: "Ask Apple for a notification. There currently is none"). As TetraLogical heard VoiceOver with Chrome (macOS 15.5, Chrome 139): a button with `aria-haspopup` says its popup's type as a state before the role "button" ("Share, dialog pop-up, button"; "menu pop-up" for `menu` and `true`, "list box pop-up", "tree pop-up", "grid pop-up": medium confidence for all but `dialog`, kept in one table, `voPopupWords` in `preset/announce.go`), and so does a native `<select>`, after its value and name ("Medium, Size, menu pop-up, collapsed, button"); any other combo box, an editable ARIA one (`<input role="combobox">`) or a select-only one (`<div role="combobox" tabindex="0">`), says its name, its value or placeholder, its popup's type as a state (its `aria-haspopup`, else Blink's implicit `listbox`, worded as for a button: "list box pop-up"), expanded or collapsed, required and invalid data where Chrome lists them (see VoiceOver's "required" and "invalid data" below), and dimmed, then the role "combo box" ("City, list box pop-up, collapsed, combo box"): in Chromium's `+nativeRoleFromAXRole:` (`ax_platform_node_cocoa.mm`) only `kComboBoxSelect`, a native `<select>`, is `NSAccessibilityPopUpButtonRole` with the role description "pop up button", while `kTextFieldWithComboBox` and `kComboBoxMenuButton` are `NSAccessibilityComboBoxRole` with no role description of Chromium's (`browser_accessibility.cc`), so AppKit's "combo box"; TetraLogical heard an input with a datalist as "list box pop-up, combobox" (Chrome 139, macOS 15.5). A native `<select>` is told by the DOM (`AXState.SelectElement`, not in the JSON), as CDP gives both as a plain combobox; an `<input type="file">` is a "file upload button" after its value and name ("No file chosen, Photo, file upload button"); a password field is "secure edit text": Chromium gives it no role description (AppKit's would be "secure text field") and VoiceOver rewords it, as it does "text field" to "edit text" (medium-high confidence); a radio button says "selected" or "unselected" ("Red, unselected, radio button, 1 of 3"; an option, tree item or row says nothing when unselected). Also as TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5 ([VO-mac.html](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)): a progress bar is "Announced as accessible name (if present) + current percentage value + 'progress indicator'", so without `aria-valuetext` its value is said as round((value − min) / (max − min) × 100) followed by "percent" (`voPercentWord`; low confidence on the form), from the minimum and maximum Chromium gives VoiceOver with the number (`AXState.ValueMin` / `ValueMax`: 0 and 1 for a native `<progress>` without `max`, 0 and 100 for ARIA; 0 and 100 when one is missing): `<progress value="0.4">` is "40 percent, progress indicator", `<progress value="40" max="200">` "20 percent"; its `aria-valuetext` is said as it is, and an indeterminate bar with no value says none (medium confidence). A meter "Announces as current value + fallback content/accessible name + 'level indicator'" ("0.6, Disk, level indicator"; the fallback content is not modelled, since Chromium gives no name for it: a meter with only fallback content says "0.5, level indicator"), and "If the [meter] element is labelled using the `aria-labelledby` attribute, the value is not announced by VO in Chrome" ("Disk, level indicator"; medium confidence). A description list's term (a `<dl>`'s `<dt>`, with or without `role="term"`; an inline `role="term"` has no position) is "Element content suffixed with 'term' along with list item number", and "in Chrome, the current dt list item number out of the overall number of dt elements is also announced": "Apple, term, 1 of 3", the `<dt>`s of its `<dl>` counted (also through a `<div>` grouping them), not its `<dd>`s. A `<summary>` is "In Chrome, announced as element content + 'expanded/collapsed, summary'" ("More, collapsed, summary"; Safari's is "disclosure triangle, group"), and a `<details>` as "group" ("'group' on additional browsers" than Safari), as focus enters it and in the rotor, the Item Chooser and hints; this disagrees with Chromium's strings (`IDS_AX_ROLE_DISCLOSURE_TRIANGLE` "disclosure triangle", `IDS_AX_ROLE_DETAILS` "details"), medium confidence (`voSummaryWord` in `preset/announce.go`); VO+Backslash still opens or closes it as a disclosure triangle, and NVDA still says "button". A `menuitem` inside a `role="menu"` with `aria-haspopup` other than `false` is a "submenu", not a "menu item" ("Facts, collapsed, submenu"; a menu bar's item and a `menuitemcheckbox` or `menuitemradio` stay "menu item": the bug shows neither), in focus speech, the VoiceOver cursor, the rotor, the Item Chooser and hints ("You are currently on a submenu, …"), with no popup state: Chromium gives a menu item no subrole and no role description for its popup (`ax_platform_node_cocoa.mm`), and in [WebKit bug 216707](https://bugs.webkit.org/show_bug.cgi?id=216707) "Submenus now correctly announced as "submenu" by VO" (comment 10; macOS 14.1.1 with Chrome 119 and Safari 17.1); medium confidence (`voSubmenuWord` in `preset/announce.go`). A `menuitem` with `aria-haspopup="dialog"` is a "button" instead, directly in a menu or in a group in one; one in a menu bar or with no menu around it wasn't measured and stays "menu item" ("Schedule export, button, 4 of 7"; "Product rating, button, Drill down, group"): Chromium keeps its menu item role and gives the popup type as `AXPopupValue`, and real VoiceOver with Chrome says "button" (measured on macOS 26.7.3 and 27.2.1). `listbox`, `tree` and `grid` weren't measured and stay "submenu". An inline `<svg>` is an image to VoiceOver ("Logo, image"; an unlabelled one is "image"): Blink exposes an `<svg>` with no accessible children (only `<path>`s and a `<title>`, say) as an image, and TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5 say one as "title (if present) + "image"" ([VO-mac.html](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)). One with accessible children (a `<text>`, an `<a>`) keeps its own role, which CDP gives as the internal role `SvgRoot`; Chromium's macOS mapping gives it `NSAccessibilityImageRole` (`case ax::mojom::Role::kSvgRoot: return NSAccessibilityImageRole;` in `+nativeRoleFromAXRole:`, [`ax_platform_node_cocoa.mm`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/ax_platform_node_cocoa.mm)), but `accessibilityRoleDescription` leaves only `kImage` to AppKit's "image", so its role word is Chromium's localized one, `IDS_AX_ROLE_GRAPHIC`: "graphic" ("Map, graphic"; medium confidence, from the source: no recording covers an `SvgRoot`, as TetraLogical's page has only `<svg>`s Blink makes an image). So `SvgRoot` is "graphic" among Chromium's internal roles VoiceOver words (`voChromeRoleWords` in `preset/announce.go`), and VoiceOver counts it as an image, its AXRole, everywhere it does an `<img>` (`voIsImage` in `session/voiceover.go`): Navigate Images (an unlabelled one is skipped by default, "graphic" under "always"), the rotor's Images list, Quick Nav's G and i, VO+Command+G and VO+Shift+L; its hint is "You are currently on a graphic, …". One with links or controls in it is said as a graphic, they its items (low confidence: there is no recording of VoiceOver in such an `<svg>`); an `aria-hidden` one stays silent. The WAI-ARIA Graphics roles have Chromium's words, `IDS_AX_ROLE_GRAPHICS_DOCUMENT`, `_OBJECT` and `_SYMBOL` (`GetLocalizedStringForRoleDescription` in [`browser_accessibility.cc`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility.cc)): `role="graphics-document"` is a "graphics document" (an `AXGroup` with the `AXDocument` subrole) and `role="graphics-object"` a "graphics object" (an `AXGroup`), each a group to the VoiceOver cursor, said named or not, one item when nothing in it is (`<svg role="graphics-document" aria-label="Sales chart">` is "Sales chart", "graphics document", on the cursor and in the Item Chooser); `role="graphics-symbol"` is given `NSAccessibilityImageRole` (Chromium's `IsImage` counts it), so VoiceOver counts it as an image as it does an `SvgRoot` (Navigate Images, the rotor's Images list, Quick Nav's i, VO+Command+G), but says it "graphics symbol", not "image" ("Star", "graphics symbol"). Medium confidence, from the source: no recording of VoiceOver saying them was found. NVDA has them by Chromium's Windows roles (see its Roles below). A `<header>` or `<footer>` scoped to an `<article>`, `<aside>`, `<main>`, `<nav>` or `<section>` (no banner or contentinfo landmark), and `role="sectionheader"` / `role="sectionfooter"`, which CDP reports as `sectionheader` / `sectionfooter` (Chromium's `kSectionHeader` / `kSectionFooter`), is a "section header" / "section footer": Chromium's `+nativeRoleFromAXRole:` gives it `NSAccessibilityGroupRole` with the `AXSectionHeader` / `AXSectionFooter` subrole (`BuildSubroleMap`, `ax_platform_node_cocoa.mm`), and `accessibilityRoleDescription` returns `IDS_AX_ROLE_SECTIONHEADER` / `IDS_AX_ROLE_SECTIONFOOTER` (`ui/strings/ax_strings.grd`, no macOS variant). Each is a group to the VoiceOver cursor, said named or not: VO+ArrowRight stops on it ("section header", "You are currently on a section header, inside of an article.", "To enter this section header, press Control-Option-Shift-Down Arrow."), then goes into its items; VO+Shift+ArrowDown interacts with it and VO+Shift+ArrowRight steps over it; a hint inside it names it as the container; focus entering it says it before the item, as other groups ("article", "section footer", "link", "Share"). High confidence on the words Chromium hands VoiceOver; medium-low that VoiceOver speaks them as it does Chromium's other `AXGroup` role descriptions ("article", "graphics object"): no recording was found. A landmark `<header>` / `<footer>` stays "banner" / "content information". NVDA has them as a grouping (see its Roles below). An image Chrome's image annotator makes eligible or silently eligible (no usable alt text, at least 16x16, with a src; see **Unlabeled images** under the VoiceOver cursor above) is an "Unlabeled graphic", capitalised as Chrome gives it: `accessibilityRoleDescription` returns `GetLocalizedRoleDescriptionForUnlabeledImage()` (`IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION`) for both statuses, whatever the node's role (a link holding only such an image is one too, not a "link"), before it looks at an `aria-roledescription`, and doesn't lowercase it (medium-high confidence, [helium #3078](https://github.com/imputnet/helium/issues/3078)). NVDA hears "Unlabeled graphic" for the image alone, the link keeping "link", as Chrome on Windows gives it (see **Unlabeled images** above). Otherwise NVDA is unchanged: it says a submenu item as before, says a progress bar's and a meter's value as Chromium gives it, its progress beeps are as before, and its position is its own, and it doesn't use the `SvgRoot` role. `Preset.Language` picks US English (`preset.LanguageEnUS`, the default: "checkbox", "checked") or British English (`preset.LanguageEnGB`: "tick box", "ticked"), and `preset.Validate` refuses any other, its error listing them; another language is `Preset.VoiceOverLocale`, and NVDA's is `Preset.NVDALocale`, see VoiceOver's language below. VoiceOver's position (`posInSet` / `setSize` in the JSON) is Chromium's, as NVDA's is (see NVDA's order below), for an item with a non-empty `aria-posinset` or `aria-setsize` (Blink reads the value loosely and clamps a posinset below 1 to 1 and a setsize below 1 to -1, never dropping it): Chromium on macOS then lists `AXARIAPosInSet` / `AXARIASetSize`, which return its ordered set computation (`GetPosInSet` / `GetSetSize` in `ax_platform_node_cocoa.mm`), so `aria-posinset="6" aria-setsize="5"` is "6 of 6", and `aria-setsize="10"` alone on the third of options each wrapped in a `<div>` "3 of 10"; that VoiceOver reads both even when only one is listed is inferred (medium confidence). Chromium leaves them out for an item without these attributes ("Exposing computed values for plain HTML items (e.g. <li>) causes VoiceOver to use its ARIA code path instead of its native children-counting logic"), where VoiceOver counts the items itself; that count is taken from the DOM (radios with the same name in the same form, a `<dl>`'s `<dt>`s, or visible siblings with the same role: options, tabs, menu items, tree items, list items; a menu item whose parent is a `role="menu"` counts among the menu's visible menu items of every kind and its separators, as real VoiceOver with Chrome counts them (measured on macOS 26.7.3 and 27.2.1: a menu of 5 items and 2 separators says "Export, collapsed, submenu, 3 of 7" for the item after the first separator; an `<hr>` counts too, Blink giving it the same splitter role; separators in a menu bar or in a group in a menu weren't measured and aren't counted); a top-level tree item in a tree says its place among its siblings out of the tree's visible rows ("2 of 5"), a nested one no position, see A tree's items), since the accessibility tree CDP gives doesn't report it, so options each wrapped in a `<div>` are "1 of 1" to VoiceOver where NVDA says "3 of 5". A list box's or menu's groups are among the children it counts: an option or menu item directly in one holding groups counts among its items and groups, and one in such a group has no position, its group saying its place instead (see Groups in a list box or menu, under Focus moved). An element with a click, mousedown or mouseup listener of its own and no action by its role (a `<div tabindex="0" onclick>`, a heading or list item with one; never a link, button, form control or a disabled element; a `<label>`, a slider and a non-text-field element in editable content count, as Chromium gives them Press) is "clickable" to VoiceOver, after its text and role, before its position and description ("Open settings, clickable"), as focus lands on it (or on it as an active descendant), as the VoiceOver cursor does, with VO+Fn+F3 and VO+A; the rotor and Item Chooser leave it out. Chromium's macOS accessibility gives Press (`NSAccessibilityPressAction`) to every node whose `AXNodeData::IsClickable()` is true (`internalAccessibilityActionNames`, `HasImplicitAction`, [`ax_platform_node_cocoa.mm`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/ax_platform_node_cocoa.mm)); Blink gives the click action only to an element with a listener of its own, a descendant of one getting `kClickAncestor`, which isn't clickable, so a `<span>` inside a clickable `<div>` says nothing. James Craig (Apple) calls VoiceOver speaking "clickable" on elements with click handlers that lack the expected roles intentional ([Mozilla bug 1679991](https://bugzilla.mozilla.org/show_bug.cgi?id=1679991)), and users hear it with Chrome on macOS ([AppleVis](https://applevis.com/comment/184347), [AppleVis](https://www.applevis.com/comment/184382), [axs-chrome-discuss](https://groups.google.com/g/axs-chrome-discuss/c/vQydQDn6dRo)). Apple prints neither the word nor its place: low confidence on the place (`VoiceOverClickableWord` in `preset/announce.go`). The session reads the listeners with CDP's `DOMDebugger.getEventListeners` (`voClickable` in `session/voiceover.go`), Blink's rule (`AXNodeObject::IsClickable`, `AXObject::Action`, `ax_node_object.cc`, `ax_object.cc`), which unlike NVDA's buffer (`clickAction`) counts a `<label>`, a slider and a non-text-field element in editable content. NVDA is unchanged: its "clickable" stays its browse mode's (`ReportClickable`), and in the merged feed the word is VoiceOver's alone.

**VoiceOver's "required" and "invalid data".** VoiceOver can speak only the attributes Chrome lists for an element (`internalAccessibilityAttributeNames` in Chromium's [`ax_platform_node_cocoa.mm`](https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/platform/ax_platform_node_cocoa.mm)): `AXInvalid` only for `ui::IsControl` roles and `AXRequired` only for `ui::SupportsRequired` roles ([`ax_role_properties.cc`](https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/ax_role_properties.cc)). So VoiceOver says "invalid data" only for a control: a button (toggle, pop-up, file upload, color well, `<summary>`), a checkbox, a combo box (a `<select>`, a select-only or an editable one; not an ARIA 1.1 wrapper `<div role="combobox">` around an input, Chromium's `kComboBoxGrouping`, not a control even with `aria-disabled`), a date or time input, a list box, a menu item (plain, checkbox or radio), a radio button, a scroll bar, a search field, a slider, a spin button, a switch, a tab, a text field, a tree, a tree grid or a tree item. It says "required" only for a plain, toggle or file upload button, a checkbox, an editable combo box that is an `<input>` or `<textarea>` (`kTextFieldWithComboBox`; a `contenteditable` `role="combobox"` is a `kComboBoxMenuButton`: "invalid data", no "required", like a select-only one), an ARIA 1.1 wrapper combo box (`kComboBoxGrouping`, `AXState.ComboGrouping`, not in the JSON: a `role="combobox"` that isn't focusable or editable and isn't a `<select>`, `<button>` or button-type `<input>`, so `aria-disabled` makes no difference), a date or time input, a list box, a radio button, a radio group, a search field, a slider, a spin button, a switch, a text field, a tree, a tree grid, a grid cell or a column or row header. So a link, a group or `<fieldset>` and an option say neither word, a wrapper combo box says "required" and no "invalid data", a radio group, a grid cell and a header no "invalid data", and a `<select>`, a select-only combo box, a button with `aria-haspopup`, a color well and a `<summary>` no "required" (`voIsControl` and `voSupportsRequired` in `preset/announce.go`, applied by `stateWords`). The rule holds on focus, under the VoiceOver cursor, in Custom order's Status, in table cells and in VoiceOver braille (built from the spoken items), and for a state change: Chromium posts an invalid change for any role, but a link's or a radio group's says nothing. The new NSAccessibility API is no second path for either attribute (`supportsNewAccessibilityAPIMethod:` maps neither, `isAccessibilitySelectorAllowed:` names neither). An option of a `<select>` (Chromium's `kMenuListOption`, a control) isn't told apart from another option: on the Mac it sits in Chrome's native menu. Read from Chromium's source, not recorded: medium-low confidence, as Chrome's legacy `accessibilityAttributeValue:` still answers `AXInvalid` and `AXRequired` on any role when asked by name, so the rule holds only if VoiceOver asks for the attributes Chrome lists. NVDA's feed is unchanged: it says "required" and "invalid entry" for any role that has them (IA2 states).

**VoiceOver's language.** VoiceOver speaks English, US or British by `Preset.Language`, unless `Preset.VoiceOverLocale`
(or `session.SetVoiceOverLocale`, before `StartAnnouncing`) gives it another language, as the Mac's system language does.
NVDA's language, `Preset.NVDALocale`, is separate. A locale is loaded with `voiceoverlocale.Load` from Chromium's own files
for it: its accessibility strings (`ui/strings/translations/ax_strings_<locale>.xtb`) and image annotation strings
(`auto_image_annotation_strings_<locale>.xtb`). This library carries none of those translations. They are BSD-licensed, as
Chromium is, and
[aclio-go-browser-voiceover-locales](https://github.com/AgenticCLIOrchestra/aclio-go-browser-voiceover-locales) has all 81
of its locales, from one of its releases. A program that imports it must reproduce Chromium's copyright notice, conditions
and disclaimer:

```go
import (
	voiceoverlocales "github.com/agenticcliorchestra/aclio-go-browser-voiceover-locales"
	_ "github.com/agenticcliorchestra/aclio-go-browser-voiceover-locales/locales/de"

	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

l, _ := voiceoverlocales.Get("de")
loc, err := voiceoverlocale.Load(voiceoverlocale.Files{Code: l.Code, Strings: l.Strings, ImageStrings: l.ImageStrings})
p.VoiceOverLocale = loc
```

`Load` takes further files to fall back to, in order; a message none of them has stays English. In a locale:
- **Chrome's words:** of the three things Chromium's `accessibilityRoleDescription` (`ax_platform_node_cocoa.mm`) returns,
  two are Chromium's strings: `GetLocalizedStringForRoleDescription()` (`browser_accessibility.cc`, the `IDS_AX_ROLE_*`
  strings of `ui/strings/ax_strings.grd`) and `IDS_AX_ROLE_WEB_AREA` for the page itself. VoiceOver says them in the
  language, looked up by message id (`preset/voiceover_locale.go`): in German a checkbox is "Kästchen", an
  `<input type="email">` "E-Mail", a toggle button "Ein-/Aus-Button" (spoken through the punctuation level like all speech,
  whose symbol names are English: "Ein- slash Aus-Button"). Chromium's translations are kept as they are, oddities
  included. High confidence that these are the words Chrome hands VoiceOver.
- **The page and headings,** low confidence: the page is `IDS_AX_ROLE_WEB_AREA` ("HTML-Inhalte"), where English VoiceOver
  says its own "web content", and a heading with a level `IDS_AX_ROLE_HEADING_WITH_LEVEL` ("Überschrift 2"), where on the
  Mac Chromium hands VoiceOver the plain `IDS_AX_ROLE_HEADING` and VoiceOver adds the level in its own words. Apple
  publishes neither. A British English locale (`"en-GB"`) keeps VoiceOver's own English for both.
- **What stays English,** low confidence, as Apple publishes neither VoiceOver's words nor AppKit's role descriptions in
  other languages: the words `accessibilityRoleDescription` leaves to AppKit ("outline", "outline row", "tab group", "level
  indicator", "color well", "time field", "image") or Chromium gives no role description for ("edit text", "text entry
  area", "secure edit text", "combo box", "group", "list"); TetraLogical's recordings ("summary", "file upload button",
  "frame", "highlighted") and "submenu"; VoiceOver's own words (states such as "dimmed", "selected", "checked", popup states
  such as "menu pop-up", counts and positions, "checkmark" in a `<select>`'s menu, its reports, the session's `voWords`);
  and its hints, whole English sentences that keep their English role words ("You are currently on an email."). Those with
  a British form ("ticked") follow `Preset.Language`.
- **Its voice** is the locale's (see Voices above): English text is marked `(voice: English)`, the language's own isn't.
- **NVDA** is unchanged: its feed for a page is byte-identical whatever the locale (`TestE2EVoiceOverLocale`), but for
  Chrome's unlabeled-image prompt and Windows' role (see **Unlabeled images** above).

**VoiceOver's punctuation level** (VoiceOver Utility › Verbosity › Text › Punctuation; Apple's
[guide](https://support.apple.com/guide/voiceover/vod1f1248b5e/mac)). The page's text VoiceOver says goes through it, as
NVDA's goes through its symbol level: `Preset.VoiceOverPunctuation` (`session.SetVoiceOverPunctuation`), `some` by
default (Apple doesn't state the default; medium confidence). The names are in one table (`voSymbols` in
`session/voiceover_punctuation.go`); Apple prints only "plus sign" and "asterisk", so the rest are medium to low
confidence. Its sounds (`(sound: not found)` too) are left alone, and so is VoiceOver's own wording: hints, the VO+F7 date, page statistics, tracking and Quick Nav messages, "out of …", and the table size and coordinates, which keep their punctuation at All. NVDA's feed is unchanged: an item both readers say that the
level changes is split, VoiceOver's processed text its own and NVDA's as before. VO+Z repeats what was said, processed or own as it was and
VO+Shift+C copies the raw text. Apple's Customize is simulated as custom punctuation groups (see below).
- **`some`** ("Hear keyboard symbols and many math symbols, such as + (plus sign)"): keyboard and math symbols are
  spoken by name, set off by spaces: + "plus", - "minus" as a lone operator or before a number, = "equals", @ "at", # "number sign", $ "dollar
  sign", % "percent", & "ampersand", * "asterisk", / "slash", \ "backslash", < "less than", > "greater than", ^
  "caret", _ "underscore", | "vertical bar", ~ "tilde", ` "grave accent", ° "degree". So "Mail me at a+b@x.com" is
  "Mail me at a plus b at x.com". Sentence punctuation (. , ? ! ; : ' " ( ) and a word's hyphen) stays as written, for
  pauses.
- **`all`** ("Hear all special symbols and punctuation except for spaces"): the sentence punctuation is named too:
  "comma", "period" ("full stop" in British English), "question mark", "exclamation point" ("exclamation mark"),
  "colon", "semicolon", "apostrophe", "quote", "hyphen", "left paren", "right paren", and also brackets ("left bracket",
  "right bracket"), braces ("left brace", "right brace"), curly quotes ("left quote", "right quote", "left single
  quote"), "en dash", "em dash", "ellipsis" and € "euro sign", £ "pound sign", ¢ "cent sign", ¥ "yen sign", § "section
  sign", © "copyright sign", ® "registered sign"; these stay as written at Some and None. "She turned and stopped, then
  started walking again." is "She turned and stopped comma then started walking again period".
- **`none`** ("Hear text as you would normally read it, with pauses for commas and periods"): the keyboard and math
  symbols are dropped and the text and sentence punctuation kept: "a+b@x.com" is "a b x.com".
- **A custom group** ("Customize: Create a custom punctuation group to use as needed"): `Preset.VoiceOverPunctuationGroups`
  (`session.SetVoiceOverPunctuationGroups`), each a `preset.VoiceOverPunctuationGroup` with a `Name`, a `Base` (`all`,
  `some` or `none`; empty is `some`) and `Entries` of a one-character `Symbol`, an `Action` and, for Replace, its
  `Replacement`. `Preset.VoiceOverPunctuation` names the group in use, and the Verbosity rotor's Punctuation list (VO+V)
  offers the groups after None ("use the Verbosity rotor to switch between the standard punctuation levels and your
  custom groups"; their place in it is low confidence). "Your custom group will inherit and include the punctuation
  entries from All, Some, or None": every symbol without an entry is spoken as at the base. An entry's action is
  Apple's:
  - **`replace`**: the replacement is said in the symbol's place, set off by spaces as a name is (Apple's example: "*"
    replaced with "star", so "a*b" is "a star b").
  - **`remove`**: the symbol is dropped, as None drops one (a space where it joined two words): "Why?" is "Why".
  - **`ignore`**: the symbol is left unnamed, as written, as None leaves sentence punctuation ("Some punctuation you set
    to Ignore may still be read, depending on the language and voice. Changing the action to Remove can prevent this").
    How Ignore and Remove differ audibly can't be written down beyond "left as written" and "dropped" (low confidence).

  A group applies wherever the level does: the editing echo, VO+L / P / S, VO+Command+PageDown / PageUp, VO+A and the
  VoiceOver cursor's moves. A decimal point and a minus are read as part of their number, and an emoji sequence (a
  flag, a keycap) by its name, whatever the group says (low confidence). VoiceOver's own wording stays as written, and a
  single character named alone (VO+C, a character typed) keeps its name, as at every level. `preset.Validate` refuses
  an empty or duplicate group name (or a built-in level's), an unknown base or action, an empty symbol, a letter, digit or
  white space, one of more than one character (an emoji's variation selector aside) or one repeated in a group, a
  name with surrounding white space, and Replace without a replacement. The agent's prompt describes the group in
  use and names the rotor's groups. NVDA's symbol level and `symbols.dic` processing don't change.
- **At every level** an emoji is spoken by its CLDR name, from the `cldr.dic` NVDA's emoji names come from ("🎉" "party
  popper"; Apple's names follow CLDR, medium confidence). A symbol in the emoji ranges that `cldr.dic` leaves out takes
  `symbols.dic`'s name ("✔" "check", "→" "right arrow"), except ⌘ and ⌥, which are "command" and "option" (VoiceOver
  runs on a Mac; low confidence). Keycaps are "keycap #", "keycap *", "keycap 1". A full stop between digits is a decimal point and stays as
  written (low confidence). VO+C, VO+W's spelling and the editing echoes name a single character from the same table
  ("at", "plus", "left paren"), whatever the level.
- **Pronunciation substitutions** (VoiceOver Utility › Speech › Pronunciation; Apple's
  [guide](https://support.apple.com/guide/voiceover/cpvousppronun/mac)): `Preset.VoiceOverPronunciations`
  (`session.SetVoiceOverPronunciations`), each a `preset.VoiceOverPronunciation` with a `Text` ("Words, acronyms, or
  symbols for which you have specified a pronunciation"), its `Substitution` ("Pronunciations you specified") and
  `IgnoreCase` ("Ignore capitalization"). Its Application is always Google Chrome (or All Apps), so it has none. Each
  match of a `Text` in the page's text VoiceOver reads is said as its `Substitution`, before the punctuation level, so
  `&` substituted with "and" makes "Tom & Jerry" "Tom and Jerry" at any level. Apple doesn't say how text is matched; it
  is taken as whole words (medium confidence: VoiceOver's own dictionary and macOS's speech dictionaries work on
  words), case-sensitive unless `IgnoreCase`: "FAQ" matches in "(FAQ)" but not in "FAQs" or "faq". A symbol (a `Text`
  starting or ending with one) matches wherever it is, set off by spaces where a word adjoins it ("R&D" is "R and D").
  Where two entries start together the longer wins, and a substitution isn't matched again. The page's text is what
  VoiceOver reads of the page, as Detect Languages marks it (`preset.Announcement.VoiceOverText`, not in the JSON):
  the VoiceOver cursor's item's name and text (moving, VO+A, VO+B, the mouse, the trackpad), VO+L / VO+P / VO+S and
  VO+W's word, focus speech's name and value, live regions, and the text a field echoes (a finished word, the text
  passed, pasted or deleted, the line arrived on); VO+Z repeats it substituted. VoiceOver's own wording (role words,
  states, hints, counts, its reports, the VO+F7 date) is left alone, as the punctuation level leaves it, and so is a
  single character named alone (VO+C, VO+W's spelling, a typed character's echo): with "F" substituted, VO+C on
  "FAQ" still says "F". A word VoiceOver puts inside a text command's line ("link", a list's "bullet") isn't told apart
  from the text there (low confidence). Apple's pane has default entries ("Settings for how VoiceOver should
  pronounce certain emoticons, numbers, and abbreviations") but doesn't list them, so none is shipped. `preset.Validate`
  refuses an empty `Text` (white space alone too), one given twice (ignoring case when either entry does), and an
  empty `Substitution`. The agent's prompt names the substitutions when a preset sets them. NVDA's speech, symbols and
  speech dictionaries don't change.

**VoiceOver's rotor and Item Chooser** (Apple's "Use the VoiceOver rotor on Mac" and "Use the Item Chooser"). VoiceOver's
own keys are written with its `VO+` modifier (`VO+U`, `VO+Command+ArrowDown`, `VO+Shift+U`, `VO+I`); on a Mac VO is
Control-Option or Caps Lock, but here Caps Lock stays NVDA's (`CapsLock+` is `NVDA+`) unless `Preset.VoiceOverModifier` makes it VoiceOver's (see Caps Lock as VO above). A VO key is VoiceOver's alone: it
never reaches NVDA (no cut-off, command or state) or the page, and it works whatever NVDA's mode (VoiceOver is a
separate program). Everything below is spoken by VoiceOver alone.
- **The rotor menus** (VO+U): ArrowRight / ArrowLeft go to the next / previous list (round), saying "<Name> menu" and its
  selected item ("Headings menu", "Welcome heading level 1"), or "No items in", "<Name> menu" for a list with no item
  on the page; VO+U opens them the same way. The "<Name> menu" and "No items in" wording is from a recorded VoiceOver session (the selected item after the name is kept from before; the recording does not show it, low confidence)
  ([The Gymnasium](https://thegymnasium.com/take5/introduction-to-screen-readers-using-voiceover): "No items in,
  Articles menu.", "Links menu.", "No items in, Web Spots menu."; medium confidence: it is VoiceOver with Safari, but the
  rotor is VoiceOver's own). ArrowUp / ArrowDown move through the items, saying each. Typing narrows the list to the items whose
  name contains what was typed, ignoring case; in Headings a digit 1–6 narrows it to that heading level. Backspace
  (Delete) shows all items again. A filter selects the first item left, said when the selection moved. Return (Enter) or
  Space jumps to the item and closes the menus (a space in a `type` action is filter text once text has been typed, so multi-word filters work; Return still jumps); Escape or Fn+Tab closes them without moving. Every key goes to the
  menus, not the page, while they are open (a `type` action's characters too). They open on the list used last. VO+Shift+U
  speaks the selected item's internet address (its link's, from a link around it too; nothing on an item that isn't a link) and
  VO+Shift+H its help tag (as VO+Shift+H reads it for the cursor: a `title` the name didn't use, a fieldset's description; nothing when it has none: see Descriptions below), as Apple says of the rotor menus: "To hear an item's
  internet address, if applicable, press VO-Shift-U." and "To hear an item's help tag, if available, press VO-Shift-H."
  Neither moves the selection or closes the menus; the Item Chooser and VoiceOver's other menus still ignore them.
- **The lists** are those of VoiceOver Utility's Web Rotor tab, filled as Chromium's `AXUIElementsForSearchPredicate`
  search keys fill them, in document order: by default Headings, Links, Window Spots, Form Controls, Tables, Landmarks,
  Frames, Web Spots and Articles, each shown even when the page has none of its items (as in the recording above; a page
  without frames says "No items in", "Frames menu"). Apple's
  [Use the trackpad gestures rotor](https://support.apple.com/guide/voiceover/use-the-trackpad-gestures-rotor-vo28035/mac)
  says the web lists "vary based on the items you selected in the Web Rotor tab… By default, they include Links,
  Headings, Form Controls, Tables, Landmarks, and Frames" (high confidence that these are on by default). It gives no
  order and "include" isn't exhaustive: Headings stays first and Frames follows Landmarks. In
  [Mozilla bug 1662155](https://bugzilla.mozilla.org/show_bug.cgi?id=1662155) Marco Zehe writes that the Web Rotor
  items with bugs of their own (headings, links, form elements, tables, landmarks, articles) are on by default and the
  rest (images, the individual form controls, lists, static text, visited links, and frames, which Apple's page
  overrides) are not, so Articles is shown and Visited Links and Images aren't by default (medium confidence, as is
  what VoiceOver says in the menus).
  - **Web Spots** holds the web spots you created (VO+Command+Shift+}, below) for the tab and URL first, the sweet spot
    at the very top (Apple's [web spots](https://support.apple.com/en-asia/guide/voiceover/vo27959/9/mac): it "appears
    first in the list of web spots in the VoiceOver rotor") and the others in the page's order, then VoiceOver's
    automatic web spots, each item once. The page's headings and landmarks stand in for the automatic web spots (low
    confidence).
  - **Window Spots** holds exactly the items VO+] / VO+[ walk (below): the web spots you created and the automatic web
    spots, each once, in the page's order. Apple's [rotor page](https://support.apple.com/guide/voiceover/mchlp2719/mac)
    names it among the rotor's lists ("such as Window Spots, Headings, or Audio Graphs") but not where it sits: it is placed
    after Links, where Apple's webpage summary example has it ("52 links 8 window spots 1 form control"; low confidence).
  - Both are counted by the webpage summary and VO+Shift+I when the rotor has them ("… 8 window spots …").
  - **Headings, Links, Form Controls and Landmarks** hold what Chrome answers to VoiceOver's search keys
    (`PredicateForSearchKey` in Chromium's
    [`browser_accessibility_cocoa.mm`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_cocoa.mm),
    with the predicates of
    [`one_shot_accessibility_tree_search.cc`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/one_shot_accessibility_tree_search.cc)
    and the role sets of
    [`ax_role_properties.cc`](https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/ax_role_properties.cc);
    high confidence that Chrome's predicates are these):
    - **Headings** (`AccessibilityHeadingPredicate`, `ui::IsHeading`): headings and `doc-subtitle`s. A `doc-subtitle`
      has no level, so the heading levels (a digit in the menu, single-key 1–6) don't find it. A `<summary>` counts
      only behind a Chromium feature flag, so it isn't listed.
    - **Links** (`AccessibilityLinkPredicate`, `ui::IsLink`): links and the DPUB link roles `doc-backlink`,
      `doc-biblioref`, `doc-glossref` and `doc-noteref` ("1 note reference"). Visited Links and Non-Visited Links keep
      Chromium's own predicates, which test `kLink` alone.
    - **Form Controls**: VoiceOver has no form control search key of its own, so this is `AXControlSearchKey`,
      `AccessibilityControlPredicate` (medium confidence that VoiceOver's list uses it): a control (`ui::IsControl`:
      buttons, toggle and pop-up buttons, checkboxes, radio buttons, switches, text and search fields, combo boxes,
      `<select>`s, list boxes, sliders, spin buttons, scroll bars, menu items (plain, checkbox and radio), tabs, trees,
      tree grids and tree items, colour, date and time inputs, and a `<summary>`), or any focusable element that isn't a
      link, an iframe or the page itself: a `<div tabindex=0>` ("Card"), a focusable heading or cell. A
      scroller reached only by Tab isn't listed: Chrome flags it focusable only while a screen reader is running.
      Single-key Quick Nav's C and VO+Command+J find the same; VO+Command+H and VO+Command+L follow the Headings and
      Links lists too.
    - **Landmarks** (`AXLandmarkSearchKey`, `AccessibilityLandmarkPredicate`; medium confidence that VoiceOver's list
      uses it): banner, complementary, content information, main, navigation and search, and an article, a
      role="application" and a form, named or not ("Story text article", "Signup text form", "Editor application"); a
      `<section>` or role="region" only with a name, an unnamed one being Chromium's `kSectionWithoutName` (medium
      confidence on how Blink maps an unnamed form and region). Single-key Quick Nav's W finds the same. Reading
      through landmarks with the cursor (the "end of …" stops, hints and focus speech), the auto web spots, Web Spots and
      Window Spots keep Chromium's landmark subroles instead, where a form is one only with a name and an article and an
      application aren't.

    VO+Command+ArrowUp / ArrowDown, VO+ArrowUp / ArrowDown in DOM mode, arrow-key Quick Nav's Up / Down, the trackpad
    rotor, the webpage summary and VO+Shift+I use these lists too. NVDA's Elements List and quick navigation are
    separate and unchanged.
  `Preset.VoiceOverWebRotor` (`session.SetVoiceOverWebRotor`) is the
  [Web Rotor pane](https://support.apple.com/guide/voiceover/cpvouwebrotor/mac) ("specify which items to include, and
  in what order"): the lists shown, in its order, of `preset.VoiceOverRotorListsAll`: the default ones and Visited
  Links, Images, Buttons, Text Fields, Checkboxes, Radio Groups, Lists, Static Text (each run of text; Apple
  doesn't print the names: low to medium confidence) and Live Regions (the page's live regions, `aria-live` polite or
  assertive or role alert, status, log, marquee or timer, each by its name, else its text, and its role word; Apple: "Live
  Regions are one specific type of web announcement that you can access through the rotor in VoiceOver Utility".
  Whether it is in the default list isn't documented, so it is left out: low confidence), Non-Visited Links (the links
  not visited, beside Visited Links, as Chromium's `AXUnvisitedLinkSearchKey`), Auto Web Spots (VoiceOver's automatic
  web spots alone, the same headings-and-landmarks stand-in, without the web spots you created; Web Spots and Window
  Spots still hold them too, as whether VoiceOver drops them there is unknown) and Lines (each drawn line of the text
  Static Text lists, in reading order, a run wrapped onto two lines giving two items; while VoiceOver interacts with a
  text field the field's own Lines unit takes its place; low confidence on what each item says). The
  [macOS 12 VoiceOver guide](https://irma.math.unistra.fr/~coornaer/Mathematics-in-the-dark/voiceover12/safari.html)
  lists these three among the Web Rotor's 19 items, and [WebAIM](https://webaim.org/articles/voiceover/) names Auto Web
  Spots ("automatically generated list of structural and significant items on the page") and Non-Visited Links as
  rotor categories; Apple's pane page doesn't print them (medium confidence on the names). They are off by default, as
  Apple's default list ([vo28035](https://support.apple.com/guide/voiceover/vo28035/mac)) leaves them out; the summary
  words them "non-visited link(s)", "auto web spot(s)" and "line(s)". Every list included is shown, even with no item on the page; on an empty
  one, VO+Command+ArrowDown / ArrowUp and Quick Nav find nothing there as on any list with no next item. It changes the rotor menus, VO+Command+arrows,
  arrow-key Quick Nav, VO+ArrowUp / ArrowDown, the webpage summary and VO+Shift+I; not single-key Quick Nav, the find commands, VO+Command+N
  / F or the window spots. NVDA's Elements List is separate and unchanged. An item is its name, then its role in VoiceOver's
  wording (`preset.VoiceOverItem`: "Welcome heading level 1", "Home link", "Query edit text"; a native `<select>` "Size pop-up button", as is a button with `aria-haspopup`: Chromium's role description, with no popup state, which only focus speech has; an ARIA combo box "City combo box"). Inside an active
  `aria-modal` dialog only its items are listed, as Chromium on macOS prunes the rest; the active dialog is the one the
  VoiceOver cursor and live regions are confined to, by Blink's rules (see "Inside an active `aria-modal` dialog").
- **VoiceOver's cursor** is the VoiceOver cursor of "VoiceOver's keys and the VoiceOver cursor" above: the rotor
  moves from where it is (where VO keys, the rotor or keyboard focus last took it, else the top of the page). Jumping
  moves it to the item, and focus too when the item can take focus: the focus change is then announced as any is (by
  both readers); otherwise VoiceOver says the item. VO+ArrowRight and the other cursor keys go on from there.
- **VO+Command+ArrowRight / ArrowLeft** turn the rotor to the next / previous list, saying its name;
  **VO+Command+ArrowDown / ArrowUp** jump to the next / previous item of that kind from VoiceOver's cursor (none:
  silence; on Headings with the cursor on no heading, "Heading not found", as the find commands say it).
- **VO+Shift+U** speaks the internet address of the link VoiceOver's cursor is on (nothing elsewhere).
- **The Item Chooser** (VO+I) lists every item in the window, in order: each element read as one piece (a heading,
  then a link in it, a form control, …) as an item, and each run of text. It filters, moves and jumps as the rotor's
  lists do ("Item Chooser" is said as it opens).
- **Web commands** (Apple's [web commands](https://support.apple.com/en-in/guide/voiceover/vo27972/8)), all from
  VoiceOver's cursor, moving it as the rotor's jumps do (focus too, onto an item that can take it), "(sound: not found)" when
  there is none that way (the find commands' "Last link" and "Last heading" are above):
  - **VO+Command+N / VO+Command+Shift+N** move to the next / previous auto web spot: the page's headings and landmarks
    (the same low-confidence stand-in), not the web spots you created.
  - **VO+Command+F / VO+Command+Shift+F** move to the next / previous frame (an iframe, worded as the rotor's Frames
    list words it: its name, else its text, then "frame").
  - **VO+Command+Shift+}** sets a web spot on the item in VoiceOver's cursor, **VO+Command+Shift+{** removes it, and
    **VO+Command+] / VO+Command+[** move to the next / previous web spot. Web spots are kept per tab and URL (its
    fragment aside) for the session. Apple doesn't document what VoiceOver says as one is set or removed: "Web spot
    created" / "Web spot removed" (low confidence). Playwright's `BracketRight` / `BracketLeft` work too, and Shift with
    `]` / `[` is `}` / `{`.
  - **VO+Command+Shift+} pressed twice** (Apple's VO-Command-}-}, the second press right after the first, as VO+W+W is
    counted) makes that web spot the sweet spot of the tab and URL, in place of any other: it leads the rotor's Web
    Spots list, and VoiceOver's cursor starts on it when the page loads again (see the page load above). Apple doesn't
    document what VoiceOver says: "Sweet spot set" (low confidence). Removing the web spot
    (VO+Command+Shift+{) removes the sweet spot too.
  - **VO+Command+=** turns table item grouping on or off for the table the cursor is on or in, without moving the cursor (see the VoiceOver cursor above).
  - **VO+B** reads from the top of the web page to the cursor's item, as VO+A does onwards; the cursor stays.
  - **"Move to Next Section" / "Move to Previous Section"** (Navigation; `preset.VoiceOverMoveToNextSectionCommand`,
    `preset.VoiceOverMoveToPreviousSectionCommand`) have no key: Apple's
    [vo35709](https://support.apple.com/guide/voiceover/by-landmarks-vo35709/mac): "You can map the Move to Next
    Section and Move to Previous Section commands to VoiceOver keys or gestures to move between window spots and
    landmarks more easily". A User command set gives them a VO key, an Option key, a Quick Nav key or a modified
    gesture, and the Commands menu runs them. They move to the next / previous item of one set, in the page's order,
    each once: the window spots VO+] / VO+[ walk (the web spots you created and the auto web spots) and the rotor's
    Landmarks (Chromium's `AccessibilityLandmarkPredicate`, as single-key Quick Nav's W finds them); inside an
    active `aria-modal` dialog only its own. The cursor moves as VO+] moves it: from VoiceOver's cursor, focus
    following onto a focusable item, the item said as a rotor jump says it and scrolled into view, "(sound: not
    found)" with none that way. With a preset assigning "Move to Next Section" to `VO+Shift+Y`, on a page with a
    banner, a navigation, a main and a web spot after them, VO+Shift+Y from the top goes banner, navigation, main,
    the web spot, then plays the sound.
  - **"Fast forward during Read All" / "Rewind during Read All"** (Text; `preset.VoiceOverFastForwardReadAllCommand`,
    `preset.VoiceOverRewindReadAllCommand`) have no key either (Apple's
    [vo2706](https://support.apple.com/guide/voiceover/read-text-vo2706/mac): "You can assign commands to fast forward
    and rewind during Read All"; Apple prints neither their names nor any words for them, so the names are low
    confidence). Pressed in the same `Perform` after VO+A (or VO+B, or the page's auto-speak), while VoiceOver is still
    reading, they cut off what it was reading (marked `VoiceOverCutOff`, as any VO key) and read on from the item after
    the one being read (fast forward) or the one before it (rewind), to the end of the page as VO+A does. The step is
    one VoiceOver cursor item (low confidence: Apple doesn't say), and with no speech timing the item being read is
    the reading's first. Not reading, they do nothing and say nothing, and the result says so; from the Commands menu
    (whose own key cuts any reading off) they say nothing. Keyboard help (VO+K) says a user's key for them, and the
    Commands menu lists them under Navigation and Text. NVDA is unchanged: VO keys, Option-key commands, Quick Nav
    keys and gestures never reach it.
  - **VO+Command+PageDown / VO+Command+PageUp** read the next / previous sentence of the cursor's paragraph (split as
    VO+S splits it), then go on to the next / previous item outside that paragraph (its first sentence; going back,
    its last), the cursor moving there.
  - **VO+Shift+I** ("Read webpage statistics", [vo27972](https://support.apple.com/guide/voiceover/vo27972/mac)) says
    the webpage summary above, whether or not "Speak webpage summary" is on: "The Shop page has 3 headers 12 links 2
    form controls 4 landmarks 6 window spots 6 web spots", each list `Preset.VoiceOverWebRotor` has with items, in its
    order (medium confidence). With no lists in the rotor it says nothing. Apple's current page writes
    the key VO-Shift-Vertical Line, so `VO+Shift+|` does the same; `VO+|` without Shift jumps to a column's sort
    button (above).
- **Hot spots and window spots** (Apple's [navigation commands](https://support.apple.com/guide/voiceover/cpvokys04/mac)
  and [hot spots](https://support.apple.com/guide/voiceover/vo14092/mac)). Up to ten hot spots, one for each number
  key, are kept per tab and URL (its fragment aside) for the session, as web spots are (an activity with
  `HotSpots` has its own while it is in force; VoiceOver's Activities above), each on an item of
  VoiceOver's cursor (a run of text's on its element when the text is all that element holds, so the page replacing the text keeps it;
  in a mixed paragraph or loose in the body it stays on the text itself). With none,
  "(sound: not found)":
  - **VO+Shift+1 … 0** sets that hot spot on the item in VoiceOver's cursor ("Hot spot 1 set"), or removes it when
    the cursor is on its item ("Hot spot 1 removed"; Apple: jump to it, then VO-Shift with the same number).
  - **VO+1 … 0** jumps to the hot spot as the rotor's jumps do; **VO+Command+1 … 0** says its item without moving.
  - **VO+Command+Shift+1 … 0** toggles watching it for changes ("Watching hot spot 1" / "Stopped watching hot spot
    1"): while watched, a change to its item's text or value (a field's or range's value, else its text) is said by
    VoiceOver alone as the item's new text, wherever its cursor is, as the page watches the item under the cursor
    (it watches the item by its `backendDOMNodeId`). A change something else says already is said once: the
    focused element's (focus speech), a live region's (with VoiceOver's web announcements on), or one under the
    cursor that its "changes under VoiceOver cursor" announcements say.
  - **VO+Shift+X** opens the Hot Spot Chooser, the hot spots by number (1 to 9, then 0), which filters, moves and
    jumps as the Item Chooser does ("Hot Spot Chooser" is said as it opens).
  - **VO+} / VO+{** move to the next / previous hot spot in the page's order; **VO+] / VO+[** to the next / previous
    window spot of all, the web spots set and the auto web spots, the rotor's Window Spots items (VO+Command+] / [ keep
    to the web spots set).
  - Apple names the commands but prints none of the words: the confirmations, the toggle's words, the chooser's
    items and the watched change's wording are low confidence. `VO+Shift+!` and Playwright's `Digit1` work too.
- Quick Nav, VO-arrow cursor navigation and interacting with groups are simulated as the VoiceOver cursor's section
  above describes.

VoiceOver's tables follow what Chromium gives it on macOS (`ax_platform_node_mac.mm`, `ax_platform_node_cocoa.mm`): a table and a grid are AXTable ("table"), a cell and a grid cell AXCell, with each cell's row and column index ranges, its header cells and the table's row and column counts. VoiceOver Utility's "Speak column and row numbers" (Web > Navigation) is on, VoiceOver's default; with `Preset.VoiceOverRowColumnNumbersOff` (`session.SetVoiceOverRowColumnNumbers(b, false)`) a cell, focused or reached by the VoiceOver cursor, is said without its coordinates ("Oslo City"), while VO-Shift-T, an explicit command, still says them (medium confidence). Verbosity > Announcements' "Speak header when navigating across a table row" is on too; with `Preset.VoiceOverTableRowHeaderOff` (`session.SetVoiceOverTableRowHeader(b, false)`) a cell reached across its row leaves its column header out, while VO-C still says it. NVDA's table speech doesn't change:

- **Entering a table:** focus moving into a table, grid or tree grid (or onto one), or a VO find command (VO+Command+T, a Quick Nav letter) landing the VoiceOver cursor on one, says its name, its role word ("table" for a grid too) and its size, columns first, "2 columns, 3 rows" (`aria-rowcount` / `aria-colcount` when positive, else the rows and columns of its grid, as NVDA's). The size comes from `ContextItem.TableRows` / `TableColumns` and `FocusedElement.TableRows` / `TableColumns` (not in the JSON).
- **Table cells:** a focused cell (or the active descendant) of a table, not a grid's or tree grid's (see below), says its content, then its column's header text when the column changed and its row's when the row changed, since the cell VoiceOver spoke before in the same table (both in another table or after something else), then its coordinates, "row 2 of 3, column 2 of 2" (`aria-rowindex` / `aria-colindex` as the numbers, the table's counts as the totals). So tabbing into a table says "People table 3 columns, 3 rows 30 Age Ann row 2 of 3, column 2 of 3", moving on along the row "Oslo City row 2 of 3, column 3 of 3". The place is `FocusedElement.TableCell` / `ActiveDescendant.TableCell`, as NVDA's, with the table's counts in `BrowseTableCell.TableRows` / `TableColumns`. A focused row or column header keeps its role and says no coordinates. The VoiceOver cursor reaching a cell (of a table, a grid or a tree grid), a header cell or not, has its own wording: "row R of N" and the row's header when the row changed, the column's header when the column changed (not for a column header), its content, then "column C of M" when the column changed, and no role word (see the VoiceOver cursor's tables above; `cursorCellVoiceOver`).
- **A grid's focused row or cell:** a grid or tree grid keeping DOM focus, its active row or cell moved with `aria-activedescendant`, is read as VoiceOver reads a focused row or cell, not with the table cell wording above. Chromium's `BrowserAccessibilityManagerMac::FireGeneratedEvent` has no special case for a grid's `ACTIVE_DESCENDANT_CHANGED`, so VoiceOver gets a focus change (`NSAccessibilityFocusedUIElementChangedNotification`) to the new row or cell. A cell or grid cell of a grid or tree grid taking real focus itself (roving tabindex), and a grid's row doing so, are read the same way. A row says its name, its description and "row" ("Audit walkthrough schedule Press Enter to open details row"); a row with no name its content. A cell says its description, its text, its column number and its row's name ("Drillable, press Enter to drill Bose column 2, row Audio & Video Accessories Bose $201.4 K"; in a grid Chromium names a row by its cells' text, `AXObject::SupportsNameFromContents`), with no column header text (even for a sorted or described header), no "of" counts and no "selected". Chromium gives a cell named by its contents no title on macOS ("Cell and list item titles are empty if they came from content", `ax_platform_node_cocoa.mm`), so VoiceOver says its description first; a row named by `aria-labelledby` has one, so its name comes first. A description from `title` is VoiceOver's hint, as elsewhere. Then the table's name, its role word and its size, columns first ("Scheduled exports table 3 columns, 4 rows"), unless the focus before (or the active descendant) was a cell of the same grid: so it is said tabbing into the grid, on every row-to-row move and on row to cell, not on cell to cell or cell to row. Tabbing in says nothing else: no landmark ("main") and nothing of the grid before the row. Measured with real VoiceOver (macOS 26.7.3 and 27.2.1) and Chrome, the same for rows wrapped in an unnamed `div` and rows directly in their rowgroup (`preset/table_voiceover.go`: `gridFocusVoiceOver`). Not measured, so best guesses: a cell with its own row header, a cell named by `aria-label` with a description (its description first here too), a tree grid (its own role word, "tree grid"; a tree grid's row taking real focus keeps its speech as before), focus coming from a cell of another table (the new grid's context is said), and "Speak column and row numbers" off (the column number left out, the row's name kept). An active or focused row or column header, and the VoiceOver cursor reaching a grid's cell, keep the speech above (the cursor's own cell wording).
- **Sorted headers:** a row or column header with `aria-sort` (`AXState.Sort`; Chromium gives VoiceOver the direction, `NSAccessibilitySortDirectionAttribute`, on headers only) says it after its role, focused or as the active descendant, and after its column under the VoiceOver cursor ("Title column 1 of 3 sort up"): "Title column header sort up" for `ascending`, "sort down" for `descending`, nothing for `none` or any other value (`preset/table_voiceover.go`: `sortWordsVoiceOver`). A sorted header focus enters (the button inside it focused) says it too: "Title column header sort up Title button". [a11ysupport.io](https://a11ysupport.io/tests/tech__aria__aria-sort/aria__aria-sort_attribute/convey_value_ascending/vo_macos/safari) heard "Title, button, column 2 of 3, sort up" with Safari; "sort down" follows by symmetry (low-medium confidence). A sort that changes isn't spoken, as before. NVDA keeps its own "sorted ascending".
- **Confidence:** Apple doesn't publish the spoken strings. "M columns, N rows", columns first, is as recorded with real VoiceOver on macOS 26.7.3 with Chrome 158 and Safari 26.6.2 ("Revenue by quarter table 3 columns, 3 rows"); focus's "row R of N, column C of M" is medium confidence, from bug reports; the VoiceOver cursor's "row 2 of 3", the headers, the text and "column 1 of 3" are as recorded with real VoiceOver (macOS 27.2.1 and 26.7.3) and Chrome. They are kept in one place (`preset/table_voiceover.go`) to be corrected easily. The cursor's words are spoken reading a table with the VoiceOver cursor (VO-Shift-Down into it, or VO-Right walking into it, then VO-arrows by cell, a cell or header the cursor spoke counting as the cell before for focus too, and the table it is in not entered again), and by its table commands: VO-R / VO-C say the row / column header, VO-Shift-T the coordinates and VO-Shift-T-T the size, "3 columns, 3 rows" (`preset.VoiceOverRowHeader`, `VoiceOverColumnHeader`, `VoiceOverCellCoords`, `VoiceOverTableSize`; see the VoiceOver cursor above).

VoiceOver's descriptions and hints follow what Chromium gives VoiceOver on macOS (`ax_platform_node_cocoa.mm`) and VoiceOver Utility's Verbosity > Hints defaults:

- **Descriptions:** one from `aria-describedby` or `aria-description` goes to VoiceOver as custom content and is spoken with the element, as above. Any other (a `title` the name didn't use, or another native source) is the item's help tag (`AXHelp`), and so is a `<fieldset>`'s whatever its source: it isn't spoken with the element but as its hint. The tree CDP gives doesn't say the source, but it does list the element's `aria-describedby` targets (its `describedby` relation, from the attribute or from element reflection, `ariaDescribedByElements`): with any listed, a description is theirs, whether their text is typed in or computed (an `<img>`'s `alt`, a nested label), as Blink takes it. Otherwise the session tells the sources apart from the element's attributes (`AXState.DescriptionFrom`, `AXState.Fieldset`, not in the JSON). Targets set only on `ElementInternals` aren't in the relation (Chromium's DevTools protocol leaves them out), so such a description counts as another source.
- **Hints:** after a short pause on the item its cursor lands on, VoiceOver says where the item is, then speaks the instructions for using it, then its help tag, each an item of its own: `Save · button · You are currently on a button. · To click this button, press Control-Option-Space. · Saves the draft` for `<button title="Saves the draft">Save</button>` (`preset.VoiceOverHint`). Where it is comes first for every item the cursor lands on, one with no instructions too (a heading, an image, a landmark with another Grouping behavior than Standard: `You are currently on a content information.` for a `<footer>`): "You are currently on a <role>, inside of a <container>." ("an" before a vowel sound: "You are currently on an image.", as in [Kevin Yank](https://kevinyank.com/posts/test-screen-reader-accessibility-with-voiceover-on-mac/)'s Safari recording, "an image, inside of web content"), as recorded VoiceOver hints start ("You are currently on a toggle button.", VoiceOver 12.4 with Chrome 111, [w3c/aria-at#925](https://github.com/w3c/aria-at/issues/925); "You are currently on a content information, inside of web content.", [The Gymnasium](https://thegymnasium.com/take5/introduction-to-screen-readers-using-voiceover), Safari; "You are currently on web content. To enter the web area, press Control-Option-Shift-Down Arrow.", [egghead](https://egghead.io/lessons/screen-reader-navigate-a-webpage-with-voiceover-in-safari); medium confidence). The role is the item's as VoiceOver speaks it ("link", "heading level 2", "content information"; "group" for a group with none); an item VoiceOver speaks no role for (static text, a run of marked text such as a deletion or a highlight, a list item, a cell, an option) has no such sentence, as what VoiceOver says for it isn't recorded. The container is the nearest ancestor VoiceOver reads as a group (a list, a table, a navigation, a main, …; a row, which has no role word, is passed over for its table), else the web area, which VoiceOver calls "web content" with Chrome as with Safari (both recordings), not Chrome's role description "HTML content"; a frame's document is a web area too. A group container takes its article ("inside of a group", "inside of a table", as in [EPUBLib #412](https://github.com/vocaro/EPUBLib/pull/412) and [#508](https://github.com/vocaro/EPUBLib/pull/508); no Chrome recording has a group container, for or against it: medium-low confidence). An item whose container is the web area has no ", inside of …" clause: "You are currently on a link." The recordings of VoiceOver with Chrome 111 (macOS 12–13: w3c/aria-at#925, ARIA-AT's toggle button and menu item reports below) have none for such items ("You are currently on a toggle button.", "You are currently on a button. This item is dimmed."); only the Safari transcripts have "inside of web content" (medium-high confidence; one constant, `voiceOverInside` in `preset/hints.go`). A radio button's place follows its role: "You are currently on a radio button, 1 of 3, inside of a radio group." ([w3c/aria#1404](https://github.com/w3c/aria/issues/1404), [ARIA-AT](https://aria-at.w3.org/report/2346/targets/183); Safari, medium confidence for Chrome); no other role's is recorded, so none has it. Which ancestor VoiceOver names is low confidence, kept in one place (`voiceOverContainer` in `preset/hints.go`). The recordings' other form, "You are currently in a group." with no container, is a landmark's with Grouping behavior Standard (the default), the whole of its hint: VoiceOver reads a landmark through, so its cursor is in it already, with no instruction to enter it nor way out of the web area ("You are currently in a navigation.", VoiceOver on macOS 27.2.1 with Chrome, default settings; high confidence for a navigation, taken to hold for every landmark, however the cursor came to it; `voiceOverInLandmark` in `preset/hints.go`, `FocusedElement.VoiceOverLandmark`, set by the session, not in the JSON). The instructions are for a link ("To click this link, press Control-Option-Space."), a button (a file upload button too), a toggle button (`aria-pressed`, whatever its popup, as its role word has it: "To select or deselect this checkbox, press Control-Option-Space.", as VoiceOver 12.4 with Chrome 111 said it in [w3c/aria-at#925](https://github.com/w3c/aria-at/issues/925) and [ARIA-AT's toggle button report](https://aria-at.w3.org/report/2424/targets/162); high confidence), a checkbox ("To select or deselect this checkbox, press Control-Option-Space."), a switch (the checkbox's sentence, "this checkbox", the only one recorded: [Adrian Roselli](http://adrianroselli.com/2021/10/switch-role-support.html), [Ionic](https://github.com/ionic-team/ionic-framework/wiki/Accessibility); no source has "this switch"; Chromium gives VoiceOver a switch as an AXCheckBox with the subrole AXSwitch), a radio button ("To select this option, press Control-Option-Space.", VoiceOver's wording for AXRadioButton in the sources above; medium confidence for Chrome), a menu item, a menu item checkbox or radio, all said "menu item", and a submenu ("To choose this menu item, press Control-Option-Space.", [ARIA-AT's navigation menu button report](https://aria-at.w3.org/report/1205/targets/187), and Safari's [transcript](https://op.europa.eu/en/web/accessibility/transcript-screen-readers-macos); a submenu's has no source: low confidence), a text field (a search text field, a secure edit text and an editable combo box too: "To enter text in this field, type."), a button with a popup, a native `<select>`, which VoiceOver says as "menu pop-up, button", and a select-only ARIA combo box ("To display a list of options, press Control-Option-Space."; low confidence for both combo boxes), a slider ("To begin interacting with this slider, press Control-Option-Shift-Down Arrow.", which VO+Shift+ArrowDown then does: see "Interacting with a control"), a stepper, an ARIA spin button or a number input, both of which Chromium gives VoiceOver as `AXIncrementor`, so a number input has no text field hint ("To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."), a splitter, a separator with a value ("To begin interacting with this splitter, press Control-Option-Shift-Down Arrow."; Apple's "Use sliders, steppers and splitters" treats all three alike; the sentences follow the slider's, low confidence), a tab ("To select this tab, press Control-Option-Space."), a disclosure triangle (a `<summary>`, Chromium's `DisclosureTriangle`, whose role VoiceOver with Chrome speaks as "summary", not "button", while its instructions keep the words "disclosure triangle": "To expand or collapse this disclosure triangle, press Control-Option-Space.") and a group the VoiceOver cursor is on without interacting with it, an element with items of its own such as a list, a table or, with a Grouping behavior other than Standard, a landmark ("To enter this list, press Control-Option-Shift-Down Arrow.", with its role as VoiceOver speaks it, as [AppleVis](https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover) recorded it on macOS Sequoia 15.3 for a native table, "To enter this table, press Control, Option, Shift, Down Arrow.", and egghead for Safari's web area: medium-low confidence with Chrome; `FocusedElement.VoiceOverGroup`, set by the session, not in the JSON). A disabled item that would have instructions, a group excepted, has "This item is dimmed." in their place (VoiceOver 12.4 with Chrome 111 in w3c/aria-at#925: "You are currently on a button. This item is dimmed."; low confidence beyond buttons). No hint says how to leave the web area: Kevin Yank's Safari recording ends one with "To exit this web area, press Control-Option-Shift-Up Arrow.", but VoiceOver with Chrome doesn't (the Chrome 111 recordings above end with the instructions or "This item is dimmed.", and a landmark's on macOS 27.2.1 with "You are currently in a navigation."; medium-high confidence for an item directly in the page). Apple documents the keys (VO-Space selects or clicks a control, VO-Shift-Down Arrow interacts with a group) but doesn't publish the sentences: these are the ones commonly heard, low to medium confidence, kept in one table in `preset/hints.go`. An item with an HTML `accesskey` (Chromium gives it VoiceOver as `AXAccessKey`) has "Access key available: <key>" after its instructions and before its help tag, as an item of its own: `You are currently on a link. · To click this link, press Control-Option-Space. · Access key available: S` for `<a href=x accesskey=s>Home</a>` (Apple's [Use access keys](https://support.apple.com/guide/voiceover/vo27974/mac): "VoiceOver can announce when it detects access keys, saying, for example, 'Access key available: S' for a link"; the wording is Apple's, the place and the key upper-cased are low confidence; `preset.VoiceOverAccessKey`). The session reads the attribute, trimmed, from the DOM for the focused element, its active descendant and the item the VoiceOver cursor lands on (`AXState.AccessKey`, not in the JSON). It is spoken only in the hint, with the hint's rules below and `VO+Shift+N`, not with the element, in the rotor or in the Item Chooser; NVDA ignores it. An item with custom actions (its `aria-actions` targets, which Chrome on macOS gives VoiceOver as `NSAccessibilityCustomAction`s: see the Actions menu above) has "Actions available" after the access key and before its help tag, as an item of its own, one for all its actions: `You are currently on a tab, inside of a tab group. · To select this tab, press Control-Option-Space. · Actions available` for `<div role="tab" aria-actions="close1">` in a tab list, whose `<button id="close1" aria-label="Close">` the Actions menu lists (`preset.VoiceOverActionsAvailable`; Apple doesn't print the words: low confidence, VoiceOver's iOS and macOS wording; its place low confidence too). An item none of whose targets Chromium keeps has none. NVDA ignores it. The pause is the batch of actions: the hint is spoken when the batch ends with the element still focused, at a `wait` in it, or when the announcements are taken; anything VoiceOver says before then (focus moving on, a live region) and any key pressed in the batch drop it. So Tab, Tab past two links speaks the second's hint alone. The cursor landing on an item without moving focus (VO-Right onto a `<div role="button">` or a list, a rotor or Quick Nav jump to one) notes its hint the same way.
- **Keys:** `VO+Shift+N` reads the hint of the item in VoiceOver's cursor again, `VO+Shift+H` its help tag, whether the cursor followed focus or moved on its own (onto a heading, text or an unfocusable button) (VoiceOver's VO is Control-Option or Caps Lock; a `press` writes it `VO+`, apart from NVDA's `NVDA+` / `Insert+` / `CapsLock+`). They reach neither NVDA nor the page. VoiceOver's other keys (its rotor, Item Chooser, find commands, Quick Nav, help and command menus, keyboard help and VO lock) are described elsewhere in this README; another `VO+` key does nothing and says so, and any `VO+` key (or a key Quick Nav takes) drops a hint still waiting for VoiceOver's pause.
- **Settings:** `Preset.VoiceOverHintsOff` (`session.SetVoiceOverHints`) turns the hints off, as "Speak instructions for using the item in the VoiceOver cursor" off and "When an item has a help tag" set to Do Nothing; `VO+Shift+N` and `VO+Shift+H` still read them. `Preset.VoiceOverHelpTags` (`session.SetVoiceOverHelpTags`, [Hints](https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac): "When an item has a help tag", "Choose how you want to hear the descriptions (called help tags or tooltips) that are displayed when the pointer rests briefly over an item") sets the help tag alone: "speak help", the default (Apple doesn't state it: low confidence), speaks it in the hint as above; "do nothing" leaves it out (`Save · button · You are currently on a button. · To click this button, press Control-Option-Space.`); "speak notification" says "this item has a help tag" in its place (`preset.VoiceOverHelpTagNotification`; Apple doesn't print it, [AppleVis](https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover) has these words: medium confidence), as speech: the punctuation level leaves it as it is, "Mute sound effects" keeps it and VO+Z repeats it. `Preset.VoiceOverInstructionsOff` (`session.SetVoiceOverInstructions`) turns off "Speak instructions for using the item in the VoiceOver cursor" alone ("Have VoiceOver automatically read instructions, if available, for the item"): the hint after the pause is then the help tag alone as "When an item has a help tag" has it (`Save · button · Saves the draft` with "speak help", `Save · button · this item has a help tag` with "speak notification", `Save · button` with "do nothing"; `preset.VoiceOverInstructionlessHint`), without the location sentence, the instructions and the "Access key available" item (Apple doesn't say the location and the access key are instructions: low confidence); "Actions available" stays, as its own setting has it, before the help tag (low confidence). `VoiceOverHintsOff` still turns both off. `Preset.VoiceOverCustomActions` (`session.SetVoiceOverCustomActions`, [Hints](https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac): "When an item has custom actions", Do Nothing, Speak Actions or Play Sound) sets the "Actions available" item alone: "speak actions", taken as the default (Apple doesn't print it: low confidence), says it as above; "play sound" has `(sound: actions available)` in its place (`preset.VoiceOverActionsSound`; Apple names no sound: low confidence), which "Mute sound effects" silences; "do nothing" leaves it out. `VO+Shift+N` says it either way, and the Actions menu lists the actions whatever the setting. NVDA is unaffected. Either way `VO+Shift+N` reads the whole hint and `VO+Shift+H` the help tag. `Preset.VoiceOverPhoneticCharacters`, the pane's "Append phonetic pronunciation to single characters", is described with VoiceOver's typing echo above. `Preset.VoiceOverMoreContent` (`session.SetVoiceOverMoreContent`, [Hints](https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac): "When an item has more content: Choose how you want to hear that more content is available for the item in the VoiceOver cursor: Do Nothing, Speak Custom Content, or Play Sound"; macOS 13's [guide](https://support.apple.com/en-us/guide/voiceover/cpvouverbhint/10/mac/13.0) calls the middle choice "Speak Help") has no effect in this simulation: the only custom content Chrome sends is an item's aria-describedby / aria-description description (`accessibilityCustomContent` in `ax_platform_node_cocoa.mm`, labelled "description"), and Chromium marks it `AXCustomContentImportanceHigh` "so the description is spoken automatically rather than as 'More content available'", which is the notice Apple's setting is about. So the description is said with the item (`Save · button · Saves a draft`) under Speak Custom Content (taken as the default; Apple doesn't print it: low confidence), Play Sound and Do Nothing alike. The setting is kept (validated, set by activities, named in the agent's prompt) until a recording of real VoiceOver with Chrome shows otherwise. `VO+Command+Slash` reads the content under all three, and a help tag (a fieldset's description, or one from a title) is "When an item has a help tag"'s. NVDA, which reads descriptions by its own rules, is unaffected. The pane's "Speak hints after delay" isn't simulated.

NVDA has no hints: its feed reads every description as before.

NVDA's comes from `preset.AnnounceNVDA(cur, prev)`, the same rules in NVDA's wording and order, taken from NVDA's own source and from how Chrome exposes each role to it on Windows:

- **Order:** name, role, value, states, description (not one equal to the name: see Properties), keyboard shortcut (`aria-keyshortcuts`), a table cell's place (see below), `aria-current`, `aria-details`, position ("2 of 5"), level ("level 2"), the `aria-errormessage` target's text (only while the field is invalid), and the placeholder (only while the field is empty). The position is what Chromium gives NVDA (IAccessible2's `groupPosition`), for any role, and only when it makes sense ("6 of 5" is never said): Chromium's ordered set computation (`AXTree::GetPosInSet` / `GetSetSize`, ported in `session/orderedset.go`) over its accessibility tree, not a count of DOM siblings. It looks through wrappers (generic or ignored nodes, list items, rows, cells, labels, `<details>`, a group inside a list box or menu), so options each wrapped in a `<div>` are "3 of 5"; it counts menu items, check box menu items and radio menu items as one set inside a menu, menu bar or group; it gives a position to list items in a list, options in a list box, tabs, tree items, radios in a radio group, articles in a feed, terms in a description list, a tree grid's focusable rows, comments and summaries; it splits a flattened tree into sets by `aria-level` (a run of level 2 items ends where the level goes back up); it skips hidden items but in a collapsed combo box; a radio input with a name is counted among the radios with its name in its form. The session fetches only what the item's position depends on: its ancestors, which find its set, then the set's subtree and the DOM attributes in it, so a focus change costs the same on a long page as on a short one; only a named radio input, whose group is its whole form or tree scope, needs the whole page's tree and DOM. `aria-posinset` / `aria-setsize` combine with the count: the position is the larger of the count and `aria-posinset`, the size the largest of the count and the items' and the set's `aria-setsize`, except that an item with a level (a tree item) takes its own as they are. The focused element, its active descendant, NVDA+Tab and object navigation all read it (`FocusedElement.NVDAPosInSet` / `NVDASetSize`, not part of the JSON); with the mouse NVDA says none. An editable field has no value there: NVDA reads its text last instead (getObjectSpeech's text content), as "selected …" for selected text (a field Tab focuses has all its text selected: "Code edit invalid entry … selected 12"), else the line at its caret ("Notes edit multi line Second line"), and "blank" when it is empty, after its placeholder ("PIN edit protected required blank"). A rich text editor's line is read with its fields, as moving by line reads it ("Body edit multi line heading level 2 Notes"); with no caret in it yet, its first line. NVDA+Tab reads the field as it is then: its text at the caret now, a rich text editor's line with its fields too. The level is Chromium's hierarchical level: a heading's, a tree item's or treegrid row's, and a list item's, counted by the lists around it (1 at the top, 2 in a nested list). A tree or list item's level (a treegrid row's too, a tree view item to NVDA) is said first instead when it differs from the last level NVDA said first, kept across all its speech, its own Elements List included (NVDA's `oldTreeLevel`; `preset.NVDATreeLevelAfter`, with `FocusedElement.TrackTreeLevel` / `LastTreeLevel`; without them, `AnnounceNVDA` compares with the element before), so a button between two level 1 items doesn't make the second say "level 1" first, and focus moving into a nested list says "level 2 Apples 1 of 2", then "Pears 2 of 2 level 2", and back out "level 1 Veg 2 of 2". In browse mode, reading by line or quick navigation, NVDA treats list items as layout and says no level (`getPresentationCategory`), only "list with 2 items" as it enters each list.
- **Roles:** "section" for a focusable generic element (a `<div tabindex>`: Chrome gives it IA2_ROLE_SECTION, so NVDA says "Card section" where VoiceOver says no role; a focused plain `<div contenteditable>` is "section", "multi line", "editable", as NVDA keeps IA2_STATE_EDITABLE on a focusable object that isn't an edit field), and for what Chromium has its own role for, its Windows mapping ("grouping" for `<video>` / `<audio>`; "graphic" for a `<canvas>` without fallback content, Chromium's ROLE_SYSTEM_GRAPHIC with no IA2 role, on focus ("Chart", "graphic"), in browse mode a single-line graphic read as an image is ("graphic", "Chart"), found by G, a graphic of its own inside a link, and "canvas" for one with fallback content, any DOM child, white space too (Blink's `CanvasHasFallbackContent`, IA2_ROLE_CANVAS), layout in browse mode, its content read, IA2_ROLE_CANVAS on NVDA+F1, "label", "embedded object"; "date edit" for a date input, `datetime-local`, `month` and `week` too (IA2_ROLE_DATE_EDITOR), "grouping" for a time input (ROLE_SYSTEM_GROUPING) and "color chooser" for a colour input (IA2_ROLE_COLOR_CHOOSER), on focus and in browse mode, a colour input behaving as a button; read by line in browse mode, it isn't found by B or F, nor in the Elements List's Buttons or Form fields (gecko_ia2's button and formField searches don't take IA2_ROLE_COLOR_CHOOSER, and it isn't editable). NVDA follows Chrome's focus into a date or time input and into a media element's controls (`session/shadowfocus.go`, `FocusedElement.NVDAFocus`): Tab into a date input and Chrome focuses its Month spin button (Hours for a time input) inside the input's user agent shadow tree, the object Chromium fires its focus event for, so NVDA says the input as a focus ancestor entered (`_get_isPresentableFocusAncestor` doesn't leave out a date editor) and then the spin button, with Chrome's own name and value: "Born", "date edit", "Month Month", "spin button", "0". The name is Chrome's (this Chromium names each field twice), and so is the value: its valuetext, else its number (`GetTextForRangeValue`), as the live tree has them (an empty field has no valuetext, so its value is 0). NVDA switches to focus mode for it (SPINBUTTON is in `ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES`). Moving between the fields (Tab, ArrowLeft / ArrowRight, a digit completing one) is a focus change, said as the next spin button (a field a digit completed says its new value first); ArrowUp / ArrowDown and a typed digit are a value change, said as the new value. Typed digits aren't echoed (`speakTypedCharacters` "editControls" echoes only in edit fields, which a spin button isn't), and nothing is read as an edit field's caret. A `<video controls>` or `<audio controls>` focused itself is "grouping"; Tab on into its controls and NVDA says the focused control ("play", "button"; the time scrubber's name, "slider", its value and description), not the grouping again, then a control's new name as it changes ("pause" when Space plays). The session reads Chrome's accessibility focus (CDP's `focused` property inside the element) after each key it passes to the page and on the page's media events. In browse mode, by line, by F and in the Elements List, these inputs are as Chrome's buffer has them: the date editor is layout, its spin buttons single-line fields with their text ("Month Month", "spin button", "mm", "slash", "Day Day", …: the buffer has their text, not their value) and its picker a menu button, the one form field F finds there ("Show date picker Show date picker", "menu button", "sub Menu"); a named time input is a grouping around its own. VoiceOver says the input or media element as focus first reaches it, in its words ("Born", "date picker"; a named video's "Intro", "group"), then follows Chrome's focus inside it (`preset.VoiceOverFocus`; Chromium fires its Mac focus notification and value changes for that object, `browser_accessibility_manager_mac.mm`; medium confidence, from TetraLogical's VoiceOver with Chrome 139: a date input's fields moved between with Left / Right and adjusted with Up / Down, a named video's controls read one by one): a field it moves to is its name, its value, "stepper" ("Day Day", "0", "stepper"), a control its name and role ("play", "button"; the time scrubber's name, its value, "slider", its description), each with its hint; a new value or name is said alone ("1", "pause"), a digit completing a field says only the next field (the per-field wording is low confidence). VoiceOver's focus (its cursor, VO+Fn+F4, hints) is the field or control; the focused element given stays the input or player, and VoiceOver's buffer keeps the input as one field); "clock" for `role="timer"` (ROLE_SYSTEM_CLOCK), "comment" and "suggestion" for `role="comment"` and `role="suggestion"` (IA2_ROLE_COMMENT, IA2_ROLE_SUGGESTION), spoken as focus enters them and layout in browse mode; "busy indicator" for a progress bar with no value (a `<progress>` without `value`, `role="progressbar"` without `aria-valuenow` or `aria-valuetext`: Chromium's STATE_SYSTEM_MIXED, which `controlTypes.transformRoleStates` makes `Role.BUSY_INDICATOR`, its INDETERMINATE state unspoken), on focus ("Loading", "busy indicator"), on NVDA+Tab, by object navigation, by line and in say all in browse mode (single-line, a blank in its value's place) and on NVDA+B, BUSY_INDICATOR on NVDA+F1, its value changes still NVDA's progress bar updates (the ProgressBar overlay is keyed on ROLE_SYSTEM_PROGRESSBAR); with a value it stays "progress bar" and says it, and a `<meter>` is always one; "image map" for an `<img usemap>` with its `<map>` (Chromium's IA2_ROLE_IMAGE_MAP for an image with children, NVDA's `Role.IMAGEMAP`, IMAGEMAP and IA2_ROLE_IMAGE_MAP on NVDA+F1), spoken as focus enters one of its area links ("Floor plan", "image map", "Kitchen", "link"), layout in browse mode, where only its area links are read, and not found by G (gecko_ia2's graphic search takes ROLE_SYSTEM_GRAPHIC, and the buffer's role is the IA2 role); "text frame" for a focused `<dt>`, `<time>`, `<code>`, `<em>`, `<strong>`, `<sub>` or `<sup>` (or `role="code"`, `"emphasis"`, `"strong"`, `"subscript"`, `"superscript"`: Chromium's IA2_ROLE_TEXT_FRAME, which NVDA prefers to their MSAA role, ROLE_SYSTEM_TEXT or ROLE_SYSTEM_GROUPING), on focus ("Hello", "text frame"), on NVDA+Tab and in object review, layout as a focus ancestor and in browse mode (formatting words such as "superscript" are unchanged); a `<dd>` (`role="definition"`) and a row group (`<thead>`, `<tbody>`, `<tfoot>`, `role="rowgroup"`) are groupings (Chromium's ROLE_SYSTEM_GROUPING with no IA2 role), layout unnamed, so focus entering one says nothing ("definition" before a link in it was a gap; VoiceOver still says "definition"), "grouping" when named; "edit" for a text field, "check box", "radio button", "combo box" (a native `<select>` too), "toggle button" for a button with `aria-pressed`, "menu button" for one with a popup other than a dialog (Chromium's pop-up button; one with `aria-haspopup="dialog"` stays a "button" that says "opens dialog"), "tool bar", "tab control", "tree view", "graphic", and landmarks as "main landmark", "navigation landmark", "content info landmark", …. An ARIA treegrid is "table" (ia2Web's `Treegrid` overlay gives Chromium's ROLE_SYSTEM_OUTLINE with xml-roles treegrid `Role.TABLE`), its size said only on NVDA+Tab, and a row in it (directly or in a row group) is a tree view item (Chromium's ROLE_SYSTEM_OUTLINEITEM), so Tab onto an APG treegrid row says "Files", "table", "level 1", "src 4 KB", "expanded", "1 of 2", with no "row"; its level comes first as a tree item's does when it changed, and the row is no focus ancestor NVDA presents, so a cell in it says only its place. NVDA+F1 reports TABLE (class `ia2Web.Treegrid`) and TREEVIEWITEM. VoiceOver's "tree grid" and "outline row" are unchanged. The ARIA DPUB `doc-*` roles and captions have the roles Chromium gives them on Windows (`MSAARole` and `ComputeIA2Role` in `ax_platform_node_win.cc`), as `IAccessibleHandler` maps them (`nvdaRoles` in `preset/announce_nvda.go`, `chromiumRoles` in `session/devinfo.go` for NVDA+F1): `doc-noteref`, `doc-backlink`, `doc-biblioref` and `doc-glossref` are links (ROLE_SYSTEM_LINK), "1", "link" on focus, their states first in browse mode ("visited", "same page"); with an href (linked: `State::kLinked`) found by K, V and U, block-of-links' links and the Elements List's Links, without one still read as a link by line; `doc-biblioentry` and `doc-endnote` are list items (ROLE_SYSTEM_LISTITEM), found by I; `doc-footnote` is a "foot note" (IA2_ROLE_FOOTNOTE), a marker in browse mode (`getPresentationCategory`), not found by I (the buffer stores the IA2 role); `doc-pagebreak` is a separator (S), `doc-cover` a graphic (G), `doc-subtitle` a heading (IA2_ROLE_HEADING; H finds it, and as Chromium gives it no level it is "heading" alone, which 1–6 don't find); `doc-tip` and `doc-notice` are a "note" (IA2_ROLE_NOTE), `doc-pagefooter` and `doc-pageheader` a "footer" and "header" (IA2_ROLE_FOOTER / HEADER), all layout in browse mode; `doc-acknowledgments`, `doc-afterword`, `doc-appendix`, `doc-bibliography`, `doc-chapter`, `doc-conclusion`, `doc-credits`, `doc-endnotes`, `doc-epilogue`, `doc-errata`, `doc-foreword`, `doc-glossary`, `doc-index`, `doc-introduction`, `doc-pagelist`, `doc-part`, `doc-preface`, `doc-prologue` and `doc-toc` are IA2_ROLE_LANDMARK with no `landmark` attribute (their xml-roles aren't in `aria.landmarkRoles`: `gecko_ia2._normalizeControlField`), so NVDA says the role alone, "landmark": on focus and as focus enters one (with `ReportLandmarks`), in browse mode a container its name and "landmark" on entry, not left by line (`speakExitForLine`) but "out of landmark" by word or character, layout with `ReportLandmarks` off, found by D ("One", "landmark": IA2_ROLE_LANDMARK is gecko_ia2's first landmark alternative), and in the Elements List's Landmarks by its name alone (`aria.landmarkRoles.get(None)` adds no word); `doc-abstract`, `doc-colophon`, `doc-credit`, `doc-dedication`, `doc-epigraph`, `doc-example`, `doc-pullquote` and `doc-qna` are IA2_ROLE_SECTION, saying nothing. A `<figcaption>` and a table's `<caption>` are a "caption" (IA2_ROLE_CAPTION), in browse mode a container with `ReportFigures` ("caption" on entry, "out of caption" on exit), layout without it. The WAI-ARIA Graphics roles and scoped headers and footers have Chromium's MSAA roles (`MSAARole`, no IA2 role): `role="graphics-symbol"` is a graphic (ROLE_SYSTEM_GRAPHIC), "Star", "graphic" on focus, in browse mode a single-line graphic whose name is its content ("graphic", "Star"), found by G; `role="graphics-document"` a "document" (ROLE_SYSTEM_DOCUMENT); a `<header>` or `<footer>` scoped to an article, aside, main, nav or section (`sectionheader` / `sectionfooter`, Chromium's kSectionHeader / kSectionFooter) a grouping (ROLE_SYSTEM_GROUPING: `ComputeIA2Role` gives IA2_ROLE_SECTION only to a section (`kSection`, `kSectionWithoutName`)), layout unnamed (focus entering an unnamed footer still says only "article", "Share", "link"), and named "Card actions", "grouping" as focus enters it, a container in browse mode with `ReportGroupings`; `role="graphics-object"` (ROLE_SYSTEM_PANE) stays layout. VoiceOver keeps its own words for all of these, and its buffer reads them as before. A named list item, option, menu item or tree item has no role spoken (but its `aria-roledescription`, which NVDA always speaks, as it does a named cell's), and context it passes through says nothing for unnamed groupings, list items, rows, menus and menu bars (see Context).
- **States:** "checked" / "not checked" / "half checked" (anything that can be checked: checkboxes, radios, checkable menu items, and tree items and options with `aria-checked`), "pressed" / "not pressed" (and "not pressed half checked" for `aria-pressed="mixed"`: Chromium gives NVDA a half pressed toggle button as `STATE_SYSTEM_MIXED`, its "half checked", and NVDA says "half pressed" only through UI Automation; going from half pressed to not pressed says "not checked", to pressed "pressed not checked", as NVDA says a lost half checked state), "on" / "off" for a switch, "not selected" for an unselected option, tree item or row (and nothing for a selected one on focus), "selected" for a selected grid cell or column / row header on focus only when two or more items of its grid are selected (NVDA's getObjectPropertiesSpeech drops it for a selectable, focusable item when its selectionContainer, a cell's table, has exactly one selected, as Chromium counts them for NVDA: the grid's selected direct children, its rows, through `accSelection`, else its selected cells, IAccessibleTable2's `nSelectedCells`; `FocusedElement.NVDASelectedCells`, not in the JSON, read for the focus and its active descendant), so "Ann row 2 Name column 1" for the only selected cell of a single-selection grid; a query, say all and a selection change still say it, as VoiceOver always does, "selected" for a tab, "busy" for an element with `aria-busy="true"` (Chromium's busy state; not a document with content), "expanded" / "collapsed" (not on a menu item with a submenu, `aria-haspopup` `true` or `menu`, but on one that opens a dialog, list, grid or tree: "Settings… collapsed opens dialog", as `processAndLabelStates` drops them only for the generic `State.HASPOPUP`; a query says them on both), "subMenu" / "opens dialog" / "opens list" / "opens grid" / "opens tree" for a popup (on a combo box only the typed ones, as `processAndLabelStates` drops only the generic HASPOPUP there: a combo box that isn't a native `<select>` says "opens list", Chromium's implicit listbox, or its `aria-haspopup` "opens dialog" / "opens grid" / "opens tree"; a native `<select>` (menu), `aria-haspopup="true"` or `"menu"`, a combo box with `aria-autocomplete` (on focus; browse mode keeps the popup) and the combo boxes of NVDA's own dialogs say no popup), "required", "invalid entry", "read only", "has auto complete", "unavailable" for a disabled one, "visited" for a link to a page the tab has been to, "protected" for a password field, "multi line" for a multi-line field, "editable" for an editable combo box (Chromium's `IA2_STATE_EDITABLE`, which NVDA keeps on a focusable object other than an edit field) or editable document, and in browse mode "same page" for a link into the page it is on (with `ReportLinkType`), and with `ReportMultiSelect` on "multi-select" for a multi-selectable list box, tree or grid. They come in NVDA's state order ("Home link visited", "PIN edit protected required"). NVDA's "draggable", "dragging" and "drop target" (from IA2's `grabbed` / `dropeffect` attributes) and "has long description" (Gecko's `showlongdesc` action, and NVDA's activateLongDesc command with it; bound in `Gestures`, the command always says "No long description") never come up: Chromium gives NVDA neither (it leaves out the deprecated `aria-grabbed` / `aria-dropeffect`, and has no long description action).
- **Properties:** `aria-current` as "current page", "current step", "current location", "current date", "current time" or "current"; `aria-details` two ways, as NVDA builds them. Where NVDA speaks an object (focus, focus mode, NVDA+Tab, the mouse, an ancestor focus enters; with `ReportDetails`) from Chrome's `details-roles` (`ComputeDetailsRoles`): one entry per kind of target, sorted (`*` for any other target, comment, definition, doc-endnote, doc-footnote, popover for an element with a `popover` attribute; a group or region with a comment within 4 levels is a comment), each said: "has comment", "has foot note" (`doc-footnote`), "has details" for any other entry, so a plain div, a comment and a footnote are "has details has comment has foot note", a definition and a plain div "has details has details". In browse mode (reading, say all, quick navigation, NVDA+ArrowUp; always) from NVDA's page buffer (`fillVBufAriaDetails`): a target after the element in the page gives its own role, "has comment" for a comment, "has foot note" for a footnote, "has details" for any other (a group or region with a comment in it too); a target before it is "has details" alone, as the buffer then reads a `role` attribute it never sets, and one around or inside it gives its role and "has details" ("has comment has details" for a comment); each once, comment, foot note, details (medium-high confidence, read from NVDA's C++, not heard). So a `role="comment"` before its button is "has details" in browse mode and "has comment" on focus; the `aria-errormessage` target's text after "invalid entry"; the placeholder of an empty field ("Email edit name@example.com"), which a typed value silences. In browse mode the same, at NVDA's places in a field: a link's states before its role ("visited same page link Home"), current and details after the states, the placeholder in an empty field's value's place, the error message last; an empty `<textarea>` is read where it is ("Notes edit multi line"). A description exactly equal to the name (compared as they are, as Python's `==`) isn't spoken on focus, focus entering an ancestor, NVDA+Tab, NVDA+Numpad5, object navigation or NVDA+B's say all: NVDA's `getObjectPropertiesSpeech` drops it "to prevent duplicate speech due to description matching name" for every reason but a change, whatever its source (`aria-describedby`, `title`, or an `aria-description` read with `ReportAriaDescription`), and Chromium doesn't (Blink's `AXNodeObject::Description` takes `aria-describedby` and `aria-description` without comparing them with the name). So `<button aria-label="Close" aria-describedby="tip">` whose tooltip reads "Close" is "Close button" to NVDA; VoiceOver still says "Close" after "button". A description changing to the name's text is still spoken (see Changes), so is an `aria-description` equal to the name as the mouse enters the element (that speech leaves the name out, so the check never matches), and browse mode keeps it (`getControlFieldSpeech` has no such check: see browse mode).
- **Table cells:** a focused cell, grid cell, row header or column header (or the active descendant) says its row's header text and "row 2" ("through 4" for a cell spanning rows), then its column's header text and "column 3" ("through 5"), and "through row 4 column 5" for a cell spanning both, as NVDA's getPropertiesSpeech does with OutputReason.FOCUS: the row part only when the row changed and the column part only when the column did, since the last cell NVDA spoke in the same table, browse mode's included (its `_speechState`; `preset.NVDATableCellAfter`, with `FocusedElement.TrackTableCell` / `LastTableCell`; without them, `AnnounceNVDA` compares with the element before). So moving along a row says "30 Age column 2", down a column "41 Bob row 3". The place comes from `FocusedElement.TableCell` / `ActiveDescendant.TableCell` (not in the JSON), which the session fills from the same grid Chromium's table info makes as browse mode's, the header cells' accessible names as their text, and `aria-rowindex` / `aria-colindex` (on the cell, or the row's) as the numbers. `ReportTableHeaders`, `ReportTableCellCoords` and `ReportTables` apply as NVDA's `_objectSpeech_calculateAllowedProps` has them: with coordinates off, the row's number and header go unless row headers are reported, the column's unless column headers are; with tables off, both. A cell's role stays unspoken when it has a name, a value, a row or column number or a coordinates text ("row 2 column 3" for an empty one), but its `aria-roledescription`, if any, is spoken, before its place. NVDA's focus speech has no list item counts.
  - **`aria-colindextext` / `aria-rowindextext`:** a cell or header cell with either says it as its coordinates instead of its numbers, column text first: "B Monday", or with only one of them the other's number in the table's grid (not `aria-rowindex` / `aria-colindex`), "B 3" (NVDA's IAccessible `cellCoordsText`, from the IA2 attributes `coltext` / `rowtext` Chromium gives a cell or header cell). It comes where the numbers would, after the description and keyboard shortcut, and with it no "row 2", "column 3" or "through …" is said; the row's and column's header text still come as the row or column changed, and the last cell NVDA spoke is still updated. So tabbing into a grid whose cell has `aria-colindextext="B" aria-rowindextext="Monday"` under the column header "Hours" says "Week table 30 B Monday Hours". With no row text of its own a cell takes its parent's, as NVDA does, but Chrome keeps a row's `aria-rowindextext` on the row (Blink doesn't copy it onto the row's cells) and Chromium gives a row no `rowtext`, so a cell in a row with `aria-rowindextext="Monday"` and `aria-colindextext="B"` alone says "B 3". `ReportTableCellCoords` off says neither text nor numbers; `ReportTables` off leaves the text (NVDA's `_objectSpeech_calculateAllowedProps` doesn't remove `cellCoordsText` for it). Focus, focus entering a cell, say all over objects (NVDA+B), NVDA+Tab and NVDA+Numpad5 say it (a query adds only the text, the row and column being those NVDA spoke last); browse mode and its table navigation still say the numbers, as NVDA's Chrome buffer never takes these attributes (`BrowseTableCell.ColumnText` / `RowText`, which VoiceOver doesn't use).
- **Changes:** the new value, then the states gained, negative ones included (e.g. "not checked" after unticking), a new `aria-current` ("current step") and a new description (NVDA's `event_descriptionChange`, with or without `ReportObjectDescriptions`; Chromium fires a description change), one equal to the name too (OutputReason.CHANGE keeps it). A new name is spoken only when it doesn't come from the element's contents: Chromium fires no name change for one that does (only text inserted and removed), so a button whose text goes from "Play" to "Pause" is silent to NVDA, while a changed `aria-label` is spoken. A focus ancestor gaining states is spoken too, each ancestor on its own, before the element's change (NVDA's `event_stateChange` on a focus ancestor): "sorted ascending" when a button in a column header sorts it. A sort lost (`aria-sort` removed or set to "none"), on the focused header or on the header around the focused button, says "not sorted" (NVDA's `_processNegativeStates`, State.SORTED's "not %s"; Chromium gives NVDA a sort change on a table header as an IA2 attribute change); going from ascending to descending says only "sorted descending". VoiceOver says nothing of either. A change to `aria-invalid` or `aria-autocomplete` alone is silent, on the element and on its ancestors: Chromium fires no state change NVDA hears for them (`AXEventGenerator` gives an invalid state change only INVALID_STATUS_CHANGED, which `BrowserAccessibilityManagerWin` makes UI Automation events alone, and AUTO_COMPLETE_CHANGED is unused on Windows), so live validation setting `aria-invalid="true"` while the user is in the field says nothing to NVDA (VoiceOver still says "invalid data"). NVDA compares its change speech with the states it last spoke for the element (`_speakObjectPropertiesCache`), so the next state change it does hear of there (checked, pressed, selected, expanded, required, disabled, read only, busy, a popup, sort or `aria-current`) says the invalid state too: "required invalid entry" (`NVDAAncestorStates.Cached`, carried as the ancestors' records are). A lost invalid state is never said. Focus speech, NVDA+Tab and browse mode still say "invalid entry". An editable field's value change isn't spoken (NVDA's `EditableTextWithAutoSelectDetection`): the session speaks its typed characters and caret instead (see below). `preset.NVDAEditable` tells whether NVDA treats an element as such a field (editable, `AXState.Editable`, or an edit field, and not read only).
- **Context:** each ancestor focus enters is spoken as NVDA's `focusEntered` event speaks it (`getObjectSpeech` with OutputReason.FOCUSENTERED: as on focus, but without its value, its level and its keyboard shortcut, a list's but kept): its name and role, its states ("Size grouping required"), its description, `aria-current` and `aria-details` ("current step", "has details"), then its position with `ReportPositionInfo` (Chromium's IA2 `groupPosition`, which FOCUSENTERED keeps: an article of a feed, a comment, a tab; tabbing to a link in the third of ten articles of a feed says "Post article 3 of 10 Read link", a lone comment "comment 1 of 1"; `ContextItem.NVDAPosInSet` / `NVDASetSize`, not in the JSON; VoiceOver says no ancestor's position). NVDA presents only the ancestors its `isPresentableFocusAncestor` allows: not a list item, tree item, progress bar, edit field or row (Ia2Web), nor what its presentation type makes layout (a landmark or region with `ReportLandmarks` off; with no name and no description, a grouping, frame, property page, form or region, a table with `ReportTables` off, a cell with `ReportTables` or `ReportTableCellCoords` off; anything with an `aria-roledescription` is content). A table cell focus enters is spoken, its place too, as a focused cell's (see Table cells, the same last cell NVDA spoke): tabbing to a link in a data table says "Ann row 2 Name column 1 Ann link" (Chromium names a cell from its contents, and its role goes unsaid), the next cell in the row "Mail column 2", and VoiceOver neither. A menu bar, a menu (`role="menu"`, Chromium's ROLE_SYSTEM_MENUPOPUP) or a menu item says nothing as focus enters it: NVDA cancels its speech instead, so tabbing into a menu bar's item says no "menu bar", and what NVDA was still saying in the same batch of actions is cut off (`preset.NVDAFocusCancel`, see Cut-off speech). An entered ancestor's description follows its name, role and states. For a dialog NVDA reads the text of, that text is its description: a native `<dialog>` and `role="alertdialog"` keep NVDA's Dialog behaviour, `role="dialog"` doesn't (NVDA's Chrome support drops it: "#2390: Don't try to calculate text for ARIA dialogs"). The text is the dialog's static text, labels, links and read-only fields, looked for inside its sections, paragraphs and groups, but not its headings or controls ("Delete file? dialog This can't be undone. OK button"). A `role="alert"` (Chromium's ROLE_SYSTEM_ALERT) always has the Dialog behaviour too (IAccessible's `_staticMap`, ia2Web's `findExtraOverlayClasses`), so one with no description of its own says its message text after "alert": focus mode entering `<div role="alert"><p>Unsaved</p><button>Save</button></div>` says "alert Unsaved Save button" (`ContextItem.NVDADialogText`, not in the JSON; VoiceOver's speech, braille and entered-context check ignore it, so its text changing doesn't enter it again). The same text is the description of the object NVDA speaks itself when it is an alert, an alert dialog or a native `<dialog>` with none of its own (`FocusedElement.NVDADialogText`): the focus ("alert Timed out"), NVDA+Tab, object navigation (NVDA+Numpad5 and the moves) and NVDA+B's walk. Browse mode reads the focus from its buffer, whose fields have no Dialog description: no message text there, by line or on focus. Groups around an active descendant inside the focused element (`ActiveDescendant.Context`, e.g. a named group of options in a list box) are announced as NVDA enters them ("Vegetables grouping Leek"). Focus landing on an element with an `aria-activedescendant` it doesn't miss or ignore (for a combo box's popup option outside it, the combo box is left out of the ancestors entered) makes the active descendant NVDA's focus, as Chromium fires its focus event there (`BrowserAccessibilityManager::GetActiveDescendant`), and the element the innermost ancestor focus enters, by these rules: a focused list box says "Fruit list Apple", a grid "Files table …", and a focused menu or menu bar says nothing and cancels NVDA's speech, so a menu opening with its item active says "Drill down grouping Product rating opens dialog 1 of 2", and a dialog entered just before it is cut off. With a missing or ignored active descendant the element stays NVDA's focus, spoken whole.
- **Selection in a controlled widget:** an item that becomes selected (`aria-selected="true"`) inside what the focused element controls (any of its `aria-controls` targets, each a Chromium IA2 controller-for relation, all of which NVDA's `controllerFor` loops over), with no `aria-activedescendant`, is reported as focus, alone: "Rome 2 of 2" as a combo box's script selects an option in its list box (NVDA's `event_selection`, on Chromium's EVENT_OBJECT_SELECTION; not in a multi-selectable container with others selected, which gets SELECTIONADD). NVDA cancels its speech first. Focus stays where it is, and VoiceOver says nothing of it.
- **Arrowing between ARIA tabs:** in a roving tabindex tab list whose script moves focus and `aria-selected` together, NVDA says the newly selected tab once per arrow press ("Specs", "tab", "selected", "2 of 3"), as NVDA 2027.2 does (#21166): Chrome's EVENT_OBJECT_SELECTION on the focused tab only runs `event_stateChange` in NVDA's `event_selection`, which repeats no state already spoken with the focus, and a tab is never inside the panel it `aria-controls` (`Ia2Web.isDescendantOf` checks the object's own IA2 unique ID), so it isn't reported as focus a second time. The same in focus mode reached by Tab (a tab switches browse mode to focus mode on focus) or by NVDA+Space, and when one script focuses the tab and sets `aria-selected` (Chromium sends both events after the task); a script that sets `aria-selected` in a later task says "selected" alone, as NVDA's `event_stateChange` on the focus does. A selection inside a controlled widget (above), and "selected" or "not selected" on an option or grid cell, are unchanged. VoiceOver says the tab once too, with its hint.
- **Menu shown without focus (menuStart):** a `role="menu"` element that goes from ignored to shown in Chromium's tree takes NVDA's focus, though the page's focus stays where it was (`document.activeElement` is still, say, the button that showed it). Chromium fires its menu-popup-start event only on that change (`ui/accessibility/ax_event_generator.cc`, `OnIgnoredChanged`), not for a menu created ("Do not fire MENU_POPUP_START merely because a menu is created"), and Windows gets it as EVENT_SYSTEM_MENUPOPUPSTART, NVDA's menuStart; `IAccessibleHandler.processMenuStartWinEvent` gives the menu a focus event (`processFocusNVDAEvent(menu, force=True)`) after the focus events of its batch. NVDA speaks it as focus: the focus ancestors it enters, then its name and "menu" ("Actions", "menu"); browse mode switches to focus mode with its sound; NVDA+Tab and the navigator have the menu (NVDA+Tab without "focused": Chromium's focus isn't on it). A focus event to a menu or menu item in the same batch wins (its `validFocus` check against ROLE_SYSTEM_MENUPOPUP / ROLE_SYSTEM_MENUITEM): showing a menu and focusing its first item in one script says only the item ("Edit", "1 of 2"); focusing another button as the menu shows says the button, then the menu. Checked in Chrome with CDP (each node's `ignored` flag and its AX node id): `visibility:hidden`, `aria-hidden`, `display:none`, the `hidden` attribute and a class with `display:none`, on the menu or an ancestor, all keep the menu in the tree as the same ignored node, so revealing it by any of them counts (`inert` is taken as hiding too, not checked); inserting a menu, shown or hidden and shown at once, fires nothing. The page checks its menus once the task that changed them ended (after changes to the attributes that hide or show, `style` and `class` included, the DOM's children, focus and the pointer moving, for `:focus-within` and `:hover` rules), so a reveal from a stylesheet change alone (an inserted rule, a CSS transition with no `transitionend`) isn't seen. Hiding the menu (menu-popup-end, NVDA's menuEnd) with no focus event in its batch has NVDA look for the real focus 50 ms later (`processFakeFocusWinEvent` / `_fakeFocus`, without force): with NVDA's focus still on the menu, the focused element is spoken again as any focus change ("Actions", "button"; browse mode switching back as for any), and with NVDA's focus on it already, nothing (a duplicate focus event). While NVDA's focus is on the menu, changes to the page's focused element are not NVDA's focus's, so NVDA says nothing for them ("collapsed" as the menu closes is VoiceOver's alone; NVDA says the button, collapsed, as its focus comes back). Asleep, nothing happens; the speech modes apply as usual (off: nothing, beeps: a beep). VoiceOver: Chromium on macOS posts menu-popup-start as `kAXMenuOpenedNotification` on the menu, and menu-popup-end as `kAXMenuClosedNotification` on the root document, as WebKit does (`BrowserAccessibilityManagerMac::FireGeneratedEvent`, https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm). Apple documents nothing of VoiceOver's reaction; a developer report with Safari, whose WebKit posts the same notification (`AXObjectCache::handleMenuOpened`), says "VoiceOver reacts by moving into the menu" ("You are currently in a menu", https://github.com/ramanacr/star-ng/pull/277), and [Electron's fix](https://github.com/electron/electron/pull/50377) for menus created shown (Chromium issue 40794596) treats the notification as what screen readers rely on; nobody recorded it with Chrome. So, at medium-low confidence for the cursor move and low for the wording: when NVDA's rule above would give the menu its focus (no focus event of the batch to a menu or menu item), VoiceOver's cursor moves onto the menu and says it as the cursor says a menu ("Actions", "menu"), in VoiceOver's feed alone, then after the pause the menu's hint as for any item the cursor lands on ("You are currently on a menu.", "To enter this menu, press Control-Option-Shift-Down Arrow."), and VO+ArrowRight goes on to its first item. It cuts off what VoiceOver was still saying in the batch (see "VoiceOver's cut-off speech"). Keyboard focus and VoiceOver's focus stay the page's: changes to the focused element are still VoiceOver's to hear (as "expanded" above). It doesn't depend on NVDA: absent, asleep or behind one of its windows, VoiceOver still hears it. Shown with its item focused in the same script, VoiceOver says only the item, as NVDA does; a menu created, shown or hidden and shown at once, gives it nothing; a menu behind the active aria-modal dialog is pruned from what Chromium on macOS gives VoiceOver, so nothing either (NVDA still gets it). Hiding the menu (`kAXMenuClosedNotification`) says nothing to VoiceOver, its cursor keeping to its rules for content removed under it.

`Preset.Language` picks only VoiceOver's US or British English, and `Preset.VoiceOverLocale` gives VoiceOver another language (see VoiceOver's language above); NVDA speaks English unless `Preset.NVDALocale` (or `session.SetNVDALocale`) gives it another of its locales (see NVDA's language above). Visited links are the tab's own history: a page visited only in another tab isn't. Of these properties VoiceOver says only "visited" and `aria-current`, as states, an empty field's placeholder, after its name in its value's place ("Email, name@example.com, edit text": Chromium's `AXPlaceholderValue`; medium confidence on the place), which a typed value silences, unspoken as it goes, "blank" after the role word of a text field (a textbox, searchbox or editable combo box, but not a password field) with no value and no name, or a name from its placeholder alone, which Chromium on macOS exposes as the placeholder rather than the title ("edit text, blank": TetraLogical's test of an unlabelled single-line input with Chrome 139 on macOS 15.5; "Search dashboards, edit text, blank" for `<input placeholder="Search dashboards">`, recorded with VoiceOver and Chrome 158 and Safari 26.6.2 on macOS 26.7.3, while a labelled field, with or without a placeholder, says none; medium confidence for that input, low for the untested extension to search fields, editable combo boxes, textareas and contenteditable textboxes, for which TetraLogical gives no "blank"), a multi-line field's (a `<textarea>`'s or an `aria-multiline` textbox's) value before its role word "text entry area", as a single-line field's is before "edit text" ("Message, Hello, your scheduled export is ready., text entry area", as recorded with real VoiceOver and Chrome on macOS 26.7.3 and 27.2.1), a table cell's place, in its own words (see above, and VoiceOver's tables), and the keyboard shortcut (`aria-keyshortcuts`, Chromium's `AXKeyShortcutsValue`, the raw string) of the focused element, its active descendant and the item the VoiceOver cursor lands on, last, after the position and the description and before the hint, with its "+" said by VoiceOver's punctuation level: "Save, button, Control plus S" (WebKit bug 221997, verified fixed with Chrome 119 on macOS 14.1.1; low confidence on the words and the place). It isn't in the rotor's or the Item Chooser's items, nor said for an ancestor focus enters.

The raw fields the announcement is built from stay in `State.Focused` (see [session](#session)), for you and for custom presets: `DescribeFocused` renders them as JSON.

Each built-in is a function that returns a fresh copy, so changing yours never affects anyone else's:

```go
p := preset.Default()
p.Name = "no-scripts"
p.Actions = slices.DeleteFunc(p.Actions, func(t action.Type) bool {
    return t == action.TypeJavascript
})

blindWithFiles := preset.WithArtifacts(preset.Blind()) // + screenshot, createArtifact, readArtifact, listArtifacts
```

Or build one from scratch, reusing the built-in describers:

```go
p := preset.Preset{
    Name:      "nav-only",
    Actions:   []action.Type{action.TypeGoTo, action.TypeClick, action.TypeWait},
    Targeting: action.Targeting{Selector: true},
    Perceive:  preset.Perception{DOM: true, Tabs: true},
    Describe:  preset.Combine(preset.DescribeFiles, preset.DescribeTabs),
}
if err := preset.Validate(p); err != nil { … }
```

`preset.Validate` catches an unknown or duplicate action, an action that needs a target when `Targeting` allows none, a missing name or `Describe`, and an unsupported `Language`.

`preset.Check(p, a)` is the one call to make on each returned action. It returns an error explaining why `a` can't be performed under `p`: a type `p` doesn't offer, an invalid payload, or a target kind `p` doesn't allow. That error is meant to go back to the agent.

`preset.UsesArtifacts(p)` reports whether a run with `p` uses the artifacts directory.

## Options

```go
type Options struct {
    Browser      browser.Browser // browser.Chromium (default) or browser.Firefox (not with Blind)
    WorkingDir   *string         // nil: a new dir under the system temp dir
    ArtifactsDir *string         // nil: {WorkingDir}/artifacts
    UserDataDir  *string         // nil: anonymous session, no profile dir anywhere
    Headed       bool            // show the browser window; headless by default
    Viewport     *browser.Size   // nil: browser.DefaultViewport() (1280x720)
    Locale       string          // "": the browser's own (en-US); e.g. "cs-CZ"
    NoConsoleLog bool            // don't keep the console log in the debug dir
    NoNetworkLog bool            // don't keep the network log in the debug dir
    NetworkLogAll bool           // the network log records every request, not just failures
    NativeSelectMenus bool       // keep Chromium's own <select> dropdowns
}
```

- **`Browser`** is the browser to drive. The zero value means Chromium. (The type lives in the `engine` package and is re-exported from the root.)
- **`WorkingDir`** holds everything the run needs on disk (see the layout below). When it's nil, a new directory `aclio-go-browser-{UTC timestamp}-{random}` is created under the system temp dir. The timestamp is fixed-width, so listing these directories alphabetically lists them oldest first.
- **`ArtifactsDir`** is the only place the `screenshot`, `createArtifact`, `readArtifact` and `listArtifacts` actions can reach, and the agent only ever reaches it through them, never with a file tool. Artifacts are create-only: nothing edits, overwrites or deletes one. The directory is created on the first write.
- **`UserDataDir`** is a browser profile to run with, so logins and cookies carry over between runs. A profile belongs to one browser, so don't share a directory between Chromium and Firefox. When it's nil the run is anonymous: a fresh, non-persistent browser context with no profile directory at all, not even a temporary one.
- **`Viewport`** is the page size in CSS pixels, and also the size of the recorded video.
- **`Locale`** is the browser's locale, a BCP 47 language tag such as `en-GB` or `cs-CZ`: what `navigator.language` says, the `Accept-Language` header, and how pages format dates, times and numbers (`toLocaleTimeString`, `Intl`). Empty leaves the browser's own, en-US. A malformed tag is an error before anything starts.
- **`NoConsoleLog`** turns off the [console log](#console-log), which `Run` otherwise keeps whenever there is a debug dir.
- **`NoNetworkLog`** turns off the [network log](#network-log), kept the same way; **`NetworkLogAll`** makes it record every request instead of only failures.
- **`NativeSelectMenus`** keeps Chromium's own native `<select>` dropdowns. Chromium draws a native `<select>`'s
  dropdown outside the page, so the simulated readers, which follow the page, hear nothing of it, where real screen
  readers read it. On macOS it's worse: the dropdown is a native menu that opens on ArrowUp / ArrowDown, Space, F4,
  Alt+ArrowUp / ArrowDown and a click (not on Enter; Home / End and Page Up / Page Down do nothing there), and in an
  automated browser that menu isn't shown and gets no keys, so nothing is said and nothing changes. By default, on
  every platform, Chromium's native single-choice `<select>` instead behaves for the page exactly as Chromium's own
  does on Linux, and the readers hear its dropdown:
  - **Closed:** the arrow keys, Home / End and Page Up / Page Down change the value, firing `input` and `change`, and
    both readers say the new value. That is right for NVDA, as Chrome on Windows changes the value too, but not for
    VoiceOver: on a Mac ArrowUp, ArrowDown and Space open the macOS menu and leave the value as it is (VoiceOver would
    hear the menu's opening speech, as for Space below; for a Small / Medium / Large `<select>` on Medium: "menu, 3
    items, Medium, checkmark"), and it changes only when an option is chosen. The arrow keys don't open it here (one
    page can't do both), so VoiceOver's "Large" for that `<select>` driven by the arrow keys isn't what a Mac user
    hears, unless a preset's `VoiceOverMacSelectKeys` gives a closed `<select>` the macOS keys (see the screen
    reader section; `session.Opts.MacSelectKeys`). Space, Enter, F4, Alt+ArrowDown / ArrowUp and a click open the dropdown. NVDA says "expanded, Apples, 1 of
    6". VoiceOver reads it as the native macOS menu Chrome shows on a Mac: "menu, 6 items, Apples, checkmark" ("tick"
    in en-GB). The count is the menu's items: the options and the group labels, not the separators.
  - **Open:** the dropdown takes every key, so the page gets none. The arrow keys, Home / End, Page Up / Page Down and
    letters move the highlight, and each highlighted option is announced: NVDA "Dates, 4 of 6", VoiceOver "Dates",
    with "checkmark" only on the option that is the current value (the dropdown never highlights a disabled
    option, so "dimmed" does not come up), and no "selected" and no position. Enter, Escape, Tab, Shift+Tab and
    Alt+ArrowUp / ArrowDown choose the highlighted option and close the dropdown, with focus staying on the
    `<select>`. NVDA says "Dates, collapsed", or just "collapsed" when the value
    didn't change. VoiceOver says "Closing menu", then the `<select>` as on focus: "Dates, Fruit, menu pop-up,
    collapsed, button". Space does nothing. Moving focus away, or a click, closes it unchanged.
  - **What the readers see:** while the dropdown is open, the focused element is `expanded`, and the highlighted option
    is its active descendant (role `option`, selected, with its position).
  - **Confidence:** VoiceOver's menu wording is medium-low confidence: it comes from one recording of VoiceOver with
    Chrome 79 ([mui/material-ui#19563](https://github.com/mui/material-ui/issues/19563)) and
    [TetraLogical](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html). The words and their sources
    are in `voSelectMenuWords` (`preset/announce.go`).

  The page's side is checked step by step against a recording of Chromium's own `<select>` on Linux
  (`session/testdata/select_linux.golden`), and both readers' speech against `session/testdata/select.golden`, which is
  the same on every platform. List boxes (`multiple`, or `size` over 1), custom combo boxes and Firefox are left alone
  (`session.Opts.NativeSelectMenus`).

  So is a customizable `<select>` (Chrome 135 on: its computed `appearance` and its `::picker(select)`'s are
  `base-select`, e.g. with `select, ::picker(select) { appearance: base-select }`), with or without `MacSelectKeys`,
  checked at each key or click since stylesheets change. `appearance: base-select` on the select alone is not enough:
  Chromium then opens its native popup, so it is still emulated. Its picker is the in-page `::picker(select)`
  popover holding the real `<option>`s, on a Mac too, never a native menu, so Chromium's own keys and picker run
  (`select_type.cc`): the four arrow keys, Alt+ArrowUp / ArrowDown, F4, Space and a click open it, never changing
  the value while closed, and Enter opens it only where Chromium's theme pops menus on Return (on Linux and Windows;
  on a Mac it submits the form; the browser's own platform decides, `MacSelectKeys` or not). Opening moves focus to
  the selected option, so both readers hear the page's tree through their ordinary focus speech: VoiceOver "Colour,
  combo box, Green, selected, 2 of 3", then "Blue, 3 of 3" on ArrowDown; NVDA "Colour, combo box, expanded, Green,
  2 of 3". No "menu", "checkmark" or "Closing menu" is said, and the focused element is never reported `expanded`
  by the emulation. NVDA's speech for a classic `<select>` is unchanged.
- **Nothing is ever deleted.** Working directories, artifacts and recordings all stay after the run; cleaning them up is your call.

Set a path field to choose it, or leave it nil for the default. A pointer to `""` is an error, not a default. `browser.ResolveDirs(opts)` returns the absolute paths a run will use.

### Working directory layout

```
{WorkingDir}/
├── agent/          the agent's working directory: the only place it can read
│   └── turns/      each turn's {UTC timestamp}.png and .html, if the preset perceives them
├── video/          Playwright's recording of the run
├── debug/          the CLI's per-call debug dumps and the console and network logs (unless you set your own TempDir)
└── artifacts/      the artifacts, unless ArtifactsDir points elsewhere
```

### Console log

`Run` writes everything the browser logs to `{stamp}-{name}-console.jsonl` in the debug dir, named and stamped like the CLI's dumps so it sorts just before the first turn's. It is one JSON object per line, from the moment the browser opens until it closes:

```jsonl
{"time":"2026-11-20T22:02:22.337412Z","stamp":"20261120-230222.337","kind":"open","engine":"chromium"}
{"time":"…","stamp":"…","kind":"pageopen","tab":"t1","page":"about:blank"}
{"time":"…","stamp":"…","kind":"active","tab":"t1"}
{"time":"…","stamp":"…","kind":"navigation","tab":"t1","page":"http://localhost:9900/"}
{"time":"…","stamp":"…","kind":"turn","turn":1}
{"time":"…","stamp":"…","kind":"console","tab":"t1","page":"http://localhost:9900/","level":"error","text":"…","source":{"url":"…","line":1,"column":18233},"browserTime":1795212142337,"worker":false}
{"time":"…","stamp":"…","kind":"pageerror","tab":"t1","page":"…","name":"TypeError","message":"…","stack":"…","source":{"url":"…","line":3,"column":7}}
{"time":"…","stamp":"…","kind":"crash","tab":"t1","page":"…"}
{"time":"…","stamp":"…","kind":"pageclose","tab":"t2","page":"…"}
{"time":"…","stamp":"…","kind":"dropped","reason":"file size cap reached"}
{"time":"…","stamp":"…","kind":"closed","dropped":1234}
```

- **What's in it:** every console message at every level (with `worker` and `workerURL` for workers), every uncaught page error, every page crash, tabs opening and closing, main-frame navigations, the active tab changing, and one `turn` marker per snapshot, numbered like `Result.Turns`. It covers every tab, including inactive ones and tabs the page opens by itself. `tab` is a stable id (`t1`, `t2`, …), since tab indexes shift when tabs close. `stamp` lines a record up with the per-turn dumps; `time` is UTC.
- **It survives a hard stop.** Each record is written straight to the file as it arrives, with no buffering, so a killed process (SIGKILL, a CI timeout), a crashed browser or a failed run keeps everything received so far. Only a clean `Close` writes `closed`.
- **URLs are redacted:** the values of sensitive query and fragment parameters (`code`, `state`, `token`, `access_token`, `id_token`, `refresh_token`, `password`, `passwd`, `secret`, `client_secret`, `key`, `api_key`, `apikey`, `signature`, `sig`, `session`, and any name containing `token` or `secret`) become `REDACTED`, in every URL of both logs. That covers OAuth redirects such as `?code=…&state=…` and `#access_token=…`.
- **Caps:** each `text`, `name`, `message`, `stack` and URL (`page`, `source.url`, `workerURL`) is cut at 16 KiB and flagged `"truncated": true`. Past 50 MiB the file stops growing: one `dropped` record is written, and `closed` reports how many records were dropped. Set `session.Opts.ConsoleLogFieldCap` / `ConsoleLogMaxBytes` to change them.
- **No agent sees it**, whatever its preset: the debug dir is outside the agent's working directory, and nothing of it goes into `preset.State` or a prompt.
- **It never fails a run.** If the file can't be created or written, logging just stops.
- **It holds whatever the page logs**, tokens and personal data included, like the DOM dumps and prompts already in the debug dir. Mind that before uploading the debug dir anywhere.
- **Both engines,** with no CDP.
- **Your own browser:** with `Loop`, set `session.Opts.ConsoleLog` to an absolute path yourself; `Loop` writes the turn markers.
- **Very heavy logging:** console messages cross the Playwright driver's pipe one by one. A page logging tens of thousands of messages a second can outrun it and kill the driver connection.

### Network log

`Run` also writes the browser's failed network requests to `{stamp}-{name}-network.jsonl`, next to the console log and with the same guarantees: written as it happens, kept when the process is killed, never seen by an agent, never failing a run, both engines, no CDP. It shares the console log's record envelope, tab ids, tab records, `turn` markers, URL redaction and caps (`session.Opts.Network.FieldCap` / `MaxBytes`).

```jsonl
{"time":"…","stamp":"…","kind":"response","id":17,"tab":"t1","page":"http://localhost:9900/…","method":"POST","url":"http://localhost:9900/api/v1/…/execute","resourceType":"fetch","status":400,"statusText":"Bad Request","fromServiceWorker":false,"ttfbMs":142,"headers":{"content-type":"application/problem+json","x-request-id":"…"}}
{"time":"…","stamp":"…","kind":"responsebody","id":17,"contentType":"application/problem+json","body":"{\"title\":\"Bad Request\",\"detail\":\"…\",\"traceId\":\"…\"}"}
{"time":"…","stamp":"…","kind":"requestfailed","id":18,"tab":"t1","page":"…","method":"GET","url":"…/chunk-123.js","resourceType":"script","failure":"net::ERR_CONNECTION_REFUSED","aborted":false}
{"time":"…","stamp":"…","kind":"closed","dropped":0,"pending":0}
```

- **What's in it (the default, `failures`):** a `response` record for every response with status 400 or above, and a `requestfailed` record for every request that got no response (refused, DNS, CORS in Chromium, TLS, aborted), from every tab, popup, worker and service worker. `aborted` flags a cancelled request (`net::ERR_ABORTED` or the engine's equivalent). A request whose response was recorded and that then failed (e.g. midway through its body) gets its `requestfailed` with the response's `id`. A fetch cancelled because its page navigated away isn't reported by Playwright at all, so it isn't in the log. Neither is a cross-origin fetch Firefox blocks for CORS: Playwright reports it as the 200 response the server sent, and only the page sees it fail.
- **Error bodies:** for a text response (`text/*`, JSON, XML, including `+json` / `+xml` types such as `application/problem+json`), the first 8 KiB of the body follow in a `responsebody` record with the same `id` (`truncated` when cut, `error` when the body couldn't be had). Any other content type gives `bodyOmitted` on the `response` instead. The `response` record is written at once and the body is fetched in the background (`Body` is a round trip to the driver), so a killed run still has the status line. At most 64 bodies wait or are fetched at a time, each with a 5 s timeout (a fetch that timed out counts until it actually ends); past that a response gets `bodySkipped` rather than holding anything up. `Close` gives queued bodies 2 s to arrive, before the context goes, and `closed` reports how many were still `pending`.
- **`all` mode** (`NetworkLogAll`, or `session.NetworkLogAll`) adds a `response` record for every response and a `finished` record, with `durationMs`, for every request. Bodies are still fetched only for errors.
- **Headers:** only `content-type`, `content-length`, `location` and any header whose name contains `trace`, `request-id` or `correlation` (for finding the backend's logs), plus any you add in `session.Opts.Network.Headers`. `Authorization`, `Proxy-Authorization`, `Cookie`, `Set-Cookie`, `X-Api-Key` and `X-Auth-Token` are never recorded, even if you add them.
- **Request bodies** are never recorded, unless the URL matches one of `session.Opts.Network.RequestBodyURLs` (regular expressions); then it goes in `requestBody`, capped like response bodies. A login form can't end up in an artifact by accident.
- **Response bodies are kept as the server sent them** and may hold personal data. Mind that before uploading the debug dir anywhere.
- **Recording is passive:** nothing is intercepted or routed, so the page behaves exactly as it would without it.
- **Your own browser:** with `Loop`, set `session.Opts.NetworkLog` (and `Network`) yourself.

## browserinstall

A run needs the Playwright driver (Node.js plus playwright-core) and its browser on disk. Nothing downloads them behind your back: call `Ensure` once, before the first run.

```go
err := browserinstall.Ensure(browserinstall.Opts{}) // driver + Chromium

err := browserinstall.Ensure(browserinstall.Opts{
    Browsers: []engine.Browser{engine.Chromium, engine.Firefox},
})
```

- `Opts.Browsers` empty means Chromium only. WebKit is never installed. An unsupported browser fails before anything is downloaded.
- When everything is already installed, `Ensure` only runs a quick version check.
- Downloads go to Playwright's default cache locations. Set `PLAYWRIGHT_DRIVER_PATH` / `PLAYWRIGHT_BROWSERS_PATH` to move them; the browser layer reads the same variables.
- `Opts.Output` receives the progress output (nil means stderr; `io.Discard` silences it). `Opts.WithSystemDeps` also installs the browsers' OS packages, on Linux only, and usually needs root.
- It's safe to call from several goroutines; calls run one at a time.
- It never touches your process's global `log` output.

## Concurrency

There is no mutable package-level state, apart from the lock that makes `browserinstall.Ensure` calls run one at a time. Every `session.Open` (and so every `Run`) starts its own Playwright driver and browser, so separate runs share nothing and can go in separate goroutines. Runs that use the default `WorkingDir` each get their own directory, even if they start in the same nanosecond. Give each run its own `Agent.LogWriter` / `Agent.Stderr` if you want their output apart.

A single `*session.Browser` must be used by one goroutine at a time.

## Testing

`go test ./...` needs neither a browser nor an agent CLI. The tests that drive real Chromium and Firefox are opt-in:

```
ACLIO_BROWSER_E2E=1 go test ./session/...
```

`TestE2EModeMCPCodex` and `TestE2ETurnsCodex` run a real Codex agent, in MCP mode and in turn mode, so they also need `ACLIO_BROWSER_CODEX_E2E=1` and the `codex` CLI with a login (`ACLIO_BROWSER_CODEX_MODEL` picks its model): `ACLIO_BROWSER_E2E=1 ACLIO_BROWSER_CODEX_E2E=1 go test . -run 'TestE2EModeMCPCodex|TestE2ETurnsCodex'`. `TestE2EModeMCPOpencode` and `TestE2ETurnsOpencode` do the same with a real opencode agent: `ACLIO_BROWSER_OPENCODE_E2E=1` and the `opencode` CLI (`ACLIO_BROWSER_OPENCODE_MODEL` picks its model, as `provider/model`; without it, opencode's default).

They need `browserinstall.Ensure` to have installed both browsers. CI runs them on every pull request, after `go test ./...`,
installing Chromium and Firefox with `go run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps chromium firefox`.

Two end-to-end tests compare a native `<select>`'s behaviour with recordings in `session/testdata`.
`TestE2ENativeSelect` checks it against `select.golden` on any platform. `TestE2ENativeSelectLinux` runs on Linux only:
it turns the emulation off and checks Chromium's own `<select>` against `select_linux.golden`.
`TestSelectGoldensSamePage`, which needs no browser, checks that the two recordings give the page the same values,
focus and events at every step. To record them again, set `ACLIO_SELECT_RECORD` to a directory, such as
`$PWD/session/testdata`. Record `select_linux.golden` on Linux, for example in a `golang` container after
`go run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps chromium`.

## Requirements

- Go 1.26+
- [aclio-go](https://github.com/AgenticCLIOrchestra/aclio-go) and [playwright-go](https://github.com/mxschmitt/playwright-go) (pulled in by `go get`)
- The Playwright driver and Chromium and/or Firefox, via `browserinstall.Ensure`
- The `claude`, `codex` or `opencode` (v2) CLI for the agent (aclio-go's `claudeinstall` / `codexinstall` / `opencodeinstall` can install them)

## Versioning & releases

[SemVer](https://semver.org), tracked in the `VERSION` file, with a [Keep a Changelog](https://keepachangelog.com) `CHANGELOG.md`. Merges to master tag `v{VERSION}` and publish a GitHub release with that version's changelog entry; CI enforces the version bump and changelog format on every PR.

Pre-1.0: the API may still move between minor versions.

## License

MIT. `session/cldr/cldr.dic` is Unicode CLDR data (NVDA's English `cldr.dic`), under the Unicode License v3
([`session/cldr/LICENSE`](session/cldr/LICENSE)).
`wordseg/dict/` is ICU's word break dictionaries, under ICU's licence ([`wordseg/dict/LICENSE-ICU`](wordseg/dict/LICENSE-ICU)),
and cppjieba's dictionaries and model, under its MIT licence ([`wordseg/dict/LICENSE-cppjieba`](wordseg/dict/LICENSE-cppjieba));
see [its README](wordseg/dict/README.md).
`hyphenation/dict/` is the LibreOffice / Hyphen British and American English hyphenation patterns Pyphen 0.18.1 ships,
under their BSD-style licences ([`hyphenation/dict/README_hyph_en_GB.txt`](hyphenation/dict/README_hyph_en_GB.txt),
[`hyphenation/dict/README_hyph_en_US.txt`](hyphenation/dict/README_hyph_en_US.txt)); see [its README](hyphenation/dict/README.md).

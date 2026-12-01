# AGENTS.md — lagent

Sandboxed CLI agent runtime on a local LLM served over an
OpenAI-compatible API (LM Studio, mlx-serve, Ollama). A separate product line from
gem-agent built on the same design; gem-agent is the porting source
(ADR-0001), and the features it has that lagent does not reproduce are
listed in ADR-0002. A cli-series tool since ADR-0023 (promoted from
lab-series on the evidence of daily use): the operator-facing surface
— flags, config keys, `LAGENT_*` variables, record formats, hook
contracts — is under the series' stability contract, so a breaking
change goes through the org's breaking-change process.

- **Module:** `github.com/nlink-jp/lagent`
- **Series:** cli-series (local path `cli-series/lagent`; lab-series until ADR-0023)
- **Spec:** `docs/en/lagent-rfp.md` / `docs/ja/lagent-rfp.ja.md` (canonical)
- **Docs entry point:** `docs/en/INDEX.md` / `docs/ja/INDEX.ja.md`
- **User manual:** `docs/en/manual.md` / `docs/ja/manual.ja.md` — the one
  document written for operators. A change to anything an operator sees or
  does (a flag, key, default, limit, command, key binding, dialog, notice,
  file location) updates the chapter that explains it **and** the appendix
  table that lists it, in the same commit. About half of its sections are
  shared word for word with gem-agent's manual: fix a shared section in
  both.

## The sibling runtime

gem-agent (`nlink-jp/gem-agent`, cli-series) is the porting source
(ADR-0001), not an upstream this repository tracks, and ADR-0002 lists
the features there that this runtime deliberately does not reproduce.

**A defect or a design change in a mechanism both runtimes have is
fixed in both, in the same piece of work.** That is the default, not a
follow-up: finish the sibling before calling the work done. The file
almost always has the same name there.

The mechanisms that are shared today: `internal/sandbox` (the lanes,
the scratch / persistent-file / credential lists, the file-read
profile and its child), `internal/risk`, `internal/tools` (path
confinement through `os.Root`, the walks, the caged reads),
`internal/bounded`, `internal/inert` and the TUI ingress that calls it
(`internal/tui/inert.go`, `cmd/inertstreams.go` — ADR-0024, gem-agent
ADR-0093), `internal/hooks`, `internal/mcp`,
`internal/trustpin`, `internal/archtest`, the approval ladder in
`internal/agent` and `internal/approve`, and — added 2026-09-17, after a
verification pass found gem-agent ADR-0089/ADR-0020 arguing it while both
these lists denied it — the **scrollback accounting in `internal/tui`**:
`emit`, `wrapForScrollback`, `physicalRows` and the bottom-hold pad. `diff`
returns nothing on `wrapForScrollback` and `physicalRows`; `emit` differs
only in ADR-number prefixes, and the pad expression is byte-identical inside
a `View()` that is not (gem-agent's carries a settings-panel frame cap).
A first version of this sentence said "nothing on the first three", which
the next verification pass refuted with one `diff` — the remedy for a false
claim being a false claim is why the citation test in `internal/archtest`
now exists.

**Added the same day, by the inline-image work and named here because the
same pass caught this list going stale again:** `internal/termimg` entire
(only the ADR renumbering and the provenance line differ), the segment lane
in `internal/tui` — `Segment`, `emitSegments`, `drawImage`, `maxImageRows` —
and the intake's draw condition in `cmd/mcpresult.go` (`isImageBlock` and
the saved-AND-described gate). **Added 2026-09-29 by ADR-0025:**
`internal/diagram`'s scanner and picture path (gem-agent's minus its box
art), `renderReply`, `pictureSegments` and `bandRows` in `internal/tui`,
`termimg`'s `DiagramBox`, `Bands` and `CellAspect` (now `CellSize`, with
`Cell`, by ADR-0037 / gem-agent ADR-0103, which also replaced `BoxFor`'s
40-column, third-of-the-screen box and added `frameRows`), and
`cmd/diagramfont.go`.
**Added 2026-09-30 by ADR-0027:** `internal/diagram`'s art path (`render`,
`cellWidth`, `Segment.Art`, the same as gem-agent's after its ADR-0095)
and `inertArt`. **Added 2026-11-04 by ADR-0038:** `internal/tui/notify.go`
(only the OSC 9 body, the ADR numbers and the provenance line differ),
`cmd/notice.go`, and `SweepWriter.Inject`, which ADR-0026 had left out.
A defect in any of them is fixed in both
runtimes in the same piece of work; the probe's device-attributes question
and the drawn-implies-described predicate were both fixed that way.

An edit that shifts a cited line is repaired with
`scripts/remap-adr-citations.py`, not by hand. The ADRs cite code as
`file.go:NNN` and `TestADRFileCitationsResolve` fails when a cited line moves —
but only when it lands on a line without one of its paragraph's identifiers, so
fixing the one it names can leave others pointing at the wrong line and
passing. The script maps every citation into every file changed since a base
ref (default `HEAD`) by diffing the two texts; run it before committing a
change that adds or removes lines in a cited file.

`/show` takes a path, not a reference: `mention.Image`, never
`mention.Expand("@"+path)`. The `@` grammar finds references in running text
and ends one at the first space, so `/show Screenshot 2026-09-21 at
10.00.00.png` looked for "Screenshot". `UnquotePath` accepts what a terminal
delivers (quotes, backslash-escaped spaces from a dragged file).
`showslash_test.go` hands the slash handler a fake `show`, so it could only
ever prove the layer above the defect; `showpath_test.go` runs the real
`newShowPath`.

What `show_image` promises is what `termimg` decodes. `termimg.Formats` sits
beside the decoder imports, `tools.ShowImageFormats` repeats it (tools cannot
import the drawing package) and `TestShowImagePromisesWhatTheScreenDraws`
holds them equal. The description once carried `view_image`'s list — what the
MODEL can read — so WebP and GIF were accepted, read and then always refused
at the draw.

kitty gets PNG, whatever arrived. `f=100` is the protocol's PNG and it has no
JPEG format, while `Measure` admits JPEG. A JPEG sent as `f=100` drew nothing
on kitty (the operator, 2026-09-22; after the fix, lagent drew one there), `q=2`
hid the rejection, and `emitSegments` credited rows the terminal never used —
ADR-0020's failure. `kittyPNG` passes a PNG through and decodes anything else,
scales it down to what the box can show (`kittyPxPerCol` / `kittyPxPerRow`,
generous so the terminal still scales down) and re-encodes it as PNG; a picture
it cannot decode gets no payload. iTerm2's `File=` names no format and draws
JPEG itself, so that path sends the bytes as they are. Adding a decoder to
`measure.go` means a new format reaches `kittyPNG` — it converts anything
`image.Decode` can read. Keep this package in step with gem-agent's.

The PreToolUse payload carries `session_id` and `transcript_path` and keeps
them: they are part of the hook payload contract, and a hook that holds
per-session state needs them to tie a call to its session. Their first
consumer, agent-board, is archived; the contract is not.

An MCP time budget is stated once, by the work that owns it (`WithBudget` in
`internal/mcp/client.go`). The start (spawn and the module's `Open`) runs under
`mcp.startup_timeout_sec`, an ordinary call under `mcp.call_timeout_sec`; each
request takes the budget its context already states instead of layering
`c.timeout` on top.
Layered, a startup budget longer than the call budget was silently cut at the
call's, and every timeout — the handshake's included — was reported as
`c.timeout`, sending the operator to the wrong setting. Error text names
`budgetOf(ctx)`. Listing servers at start-up runs in parallel into an
index-addressed slice; attaching stays serial, in configured order, so the
tool list is deterministic.

The MCP protocol is nlink-jp/mcp's, the process is ours (ADR-0056,
organization ADR-030 §6). `internal/mcp` handles neither `initialize` nor
`server/discover`: it spawns, opens one module `Client` per start, kills on a
timeout, and reaps an ended start at once (the watcher — the module only
closes `Done`). The hand-written handshakes in `internal/mcp/*_test.go` are
stand-ins for misbehaving peers, exempt from ADR-030 §6 by name; they answer
`server/discover` with -32601, or the probe waits out its 5-second default and
eats the tests' start budget.

A terminal query leaves no reader behind. Read the reply on the calling
goroutine, every wait bounded by `select(2)` (`waitReadable` / `readReady` in
`internal/termimg`; `poll` does not work on macOS's `/dev/tty`), and read
until the LAST thing the query asked for has answered. The image probe first
read from a goroutine and returned on the verdict: `/dev/tty` is a blocking
descriptor on macOS, `Close` does not wake a read already in it, and the
stale reader took the terminal's next input — the OSC 11 reply
`theme = "auto"` was waiting for, or the operator's first key (measured on
Apple Terminal, ADR-0020 §7). It also hid that the parser never read the DA1
reply. Only a real terminal or a pseudo-terminal test sees this;
`askkitty_darwin_test.go` holds the property, and fails on the first
implementation.

Never query the terminal after Bubble Tea starts. Once raw mode owns stdin,
a terminal's reply to a query — an OSC background probe, a cursor report —
arrives in the input box as phantom keystrokes. That is why
`newGlamourRenderer` refuses `WithAutoStyle`, and why any capability probe
must run before `tea.NewProgram`. (A separate fact, which a first version of
this paragraph wrongly welded to it with a "so": Bubble Tea v1 does not
decode the kitty/CSI-u protocols, which is about disambiguating keyboard
input, not about query replies.) gem-agent's AGENTS.md has carried the rule
since it was learned; this copy was missing it until 2026-09-17.

**This is not a rule to port features.** A feature gem-agent gains does
not arrive here by default — ADR-0002 decides that, and this repository
does not track gem-agent's later changes. What the rule covers is the
mechanisms both already have.

**Why it is written down.** Measured, 2026-09-13: the credential-read
redesign landed in both runtimes, and two defects in it — a search walk
with no credential judgment where the sandbox child could not be
installed, and an environment rule that missed four spawn sites — were
identical in both, so every fix had to be made twice anyway. Worse, the
tool descriptions of `list_files` and `list_tree` here still promised
the model that credential files were being withheld from listings, a
release after that behaviour was withdrawn: the change went into one runtime
and not the other, and a model was told something false for a whole
release. A shared mechanism that is fixed in one place is not fixed.

If you deliberately change only one runtime, say so in the commit
message and in the ADR, with the reason. A divergence nobody wrote down
reads as an oversight to the next person, and gets "fixed" wrongly.

## Build / test

| Task | Command |
|------|---------|
| Build | `make build` → `dist/lagent` (never `go build` directly) |
| Test | `make test` (or `go test ./...`) |
| Lint | `make lint` (golangci-lint with the `gofmt` formatter, config in `.golangci.yml`) |
| Vet + lint + test + docs mirror + release gate + build | `make check` |
| Docs mirror only | `make docs-check` |
| Release gate's own test | `make gate-check` |
| Release binary | `make build-all` (darwin/arm64 only; signs the binary) |
| Vulnerability check | `make vuln` — govulncheck over the build; `make package` runs it first and stops on a finding. Not part of `make check`: it needs the network and its database changes under an unchanged tree |
| Release archive | `make package` → `dist/lagent-vX.Y.Z-darwin-arm64.zip`, notarized |
| Release gate | `make verify-release` — refuses a zip with no notarisation marker, one rebuilt after its marker, one that does not unpack, or one whose binary does not run or reports another tag's version |
| Homebrew formula | `make brew` after `make package` — generates `Formula/lagent.rb` from the built zip into the local `nlink-jp/homebrew-tap` checkout and pushes it (`make brew-print` renders only) |
| Task bench (ADR-0006) | `make bench-build` (→ `dist/bench-mcp`), then `go run ./bench run --bin dist/lagent --configs baseline` and `go run ./bench report <dir>` — minutes on the local server, never part of `make check` |

Version is injected via `-X main.version` from `git describe` — never edit the
`version` var default.

## Structure

```
config.example.toml  shipped config template (every section: [llm], [model], [sandbox], [agent],
                     [mcp], [tui], [approval]; pinned by a loader test)
lagent.example.project.toml  shipped <project>/.lagent.toml template
mcp.example.json     shipped MCP server template (pinned by a loader test)
main.go            entry point (package main, calls cmd.Execute(version))
cmd/               cobra root command, wiring, system prompt; runREPL (root.go) is the
                   prologue, the ten startup phases (startup.go) and the front-end choice
                   (frontends.go); the live session and its mutators (live.go), where
                   output goes (surface.go), the teardown stack (cleanups.go) and the
                   model seam (modelclient.go) — ADR-0054; `version`,
                   `sessions`, `trust`, `workdirs` subcommands; ask_user, MCP intake,
                   the MCP advertiser and mcp_load (cmd/mcpload.go, ADR-0004); skill
                   discovery, load_skill, /skill and /skills (cmd/skills.go, ADR-0011);
                   hook config → runner (cmd/hooks.go, ADR-0012); save_memory / delete_memory,
                   /memory, /remember, /forget (cmd/memory.go, ADR-0013);
                   added directories (ADR-0046): startup judgement (cmd/addeddirs.go),
                   the persistent-file watch (cmd/addedwatch.go), and the one
                   mid-session grant path behind /add-dir, /read-dir, /dirs and
                   request_directory (cmd/grant.go)
internal/config/   strict-decode TOML + env/flag precedence ([llm], [model], [sandbox],
                   [agent], [mcp], [tui], [approval]); the policy file
internal/llm/      Backend interface + the OpenAI-compatible client (stdlib net/http,
                   hand-written SSE, tool-call assembly, retry, per-provider context probe)
internal/agent/    tool-calling loop, approval dispatch, nonce wrapping, history,
                   the rule-tier auto-approve ladder, the round ladder, compaction
                   and the round budget (ADR-0033, ADR-0034); the per-call save
                   recorder → Message.Saved and the note drawn from it (saved.go,
                   ADR-0039)
internal/tools/    the ten built-in tools (list_files, list_tree, search_files, read_file,
                   file_info, view_image, show_image, write_file, edit_file, shell_exec), path
                   confinement, lane-aware exec injection, Register, the per-call
                   allotment (ADR-0034); tools.Saved / RecordSaved (saved.go) and
                   write_file's `from` source read (copysource.go, ADR-0039)
internal/inert/    the one predicate that makes outside text inert for a terminal
                   (ADR-0024, ported from gem-agent ADR-0093): control characters out,
                   nothing else; Styled holds a renderer's output to SGR (goldmark
                   decodes &#27; into ESC). Importers are pinned by import path to
                   internal/tui/inert.go (every message string by reflection at the
                   top of Update, every Options callback and shown text field, the
                   renderer factory) and cmd/inertstreams.go (plain REPL / -p
                   and every subcommand's streams via the root's
                   PersistentPreRun, terminal only)
internal/bounded/  the one place a read, listing or process output is capped —
                   every primitive returns the `more` fact
internal/archtest/ AST tests pinning confined opens, bounded reads and the
                   single decision point
internal/mcp/      .mcp.json parsing + stdio MCP client over nlink-jp/mcp (both eras; kill-and-respawn)
internal/mcpfilter/ the one predicate behind `[mcp] exclude`
internal/ignore/   ignore-aware enumeration: builtin dir list + full gitignore matcher
internal/risk/     rule tier of the auto-approve ladder (pure, no model); exact for
                   file-tool paths (persistent-file writes and credential reads
                   OperatorOnly, ADR-0015), a Block floor only for shell text — the
                   lane decides the rest; the shared lists come from internal/sandbox
internal/policy/   per-tool approval policy, pure resolver
internal/uitext/   ja/en UI string catalogs: completeness enforced by test —
                   new operator-facing strings go in BOTH catalogs or make check fails
internal/banner/   the lines printed before the operator has typed: a line earns a
                   place only if nothing else will say it; Sample() is the read-through
internal/statedir/ shared per-project state convention: root (LAGENT_STATE_DIR overrides it),
                   escape, .project marker
internal/pathid/   Same/Within/Rel: every path comparison, Unicode-normalised (NFC),
                   case not folded, no disk access (ADR-0035)
internal/workdir/  per-session work directory: layout under the state root, sweep
                   report, empty-dir removal; LAGENT_WORK_DIR is exported at startup
internal/mention/  @-reference parsing (files, directories, images), project-confined
                   resolution, completion
internal/instructions/ AGENTS.md / AGENT.md / CLAUDE.md / GEMINI.md discovery
                   (ancestor walk, stops at $HOME)
internal/memory/   facts recalled across sessions (ADR-0013): global + project scope under
                   the state root, budgeted, FactsLines for the runtime-facts message
internal/hooks/    operator hooks on Claude Code's measured contracts (ADR-0012/0014):
                   PreToolUse / SessionStart / UserPromptSubmit / SessionEnd payloads on stdin,
                   deny by JSON or exit 2, context via stdout, fail-open otherwise
internal/skills/   Claude Code SKILL.md discovery (global ~/.config/lagent/skills +
                   project .claude/skills), confined Body/File reads, the catalog lines
internal/trustpin/ content pins for the agent-facing files and the persistent-file
                   snapshot; cmd/pins.go applies them to the grant
internal/sandbox/  SBPL profile generation per lane (read/write/operator), the shared
                   scratch / persistent-file / credential lists, sandbox-exec wrapping
internal/approve/  MITL gate (y/n/N/a + session allowlist; N = deny with a typed reason)
internal/session/  JSONL transcript: logger + resume loader; usage records in the
                   gem-usage-lens shape; LAGENT_SESSION_ID is exported at startup
internal/repl/     paste-safe input reader (plain REPL, non-TTY fallback)
internal/tui/      Bubble Tea inline TUI: model, approval gate, settings panel;
                   a width shrink erases only the frame's re-wrapped rows through
                   SweepWriter, never the screen (ADR-0026) — the program must
                   be built with tea.WithOutput(sweep); View() ends every row at
                   its text and draws the frame narrow until width-changing reports stop
internal/diagram/  mermaid fences in a reply drawn as pictures where images draw
                   (ADR-0025): the fence scanner and the mermaid-render Picture;
                   box art via mermaid-render's RenderText elsewhere (ADR-0027)
internal/termimg/  inline images in a DECLARED box (ADR-0020): capability
                   detection before Bubble Tea owns stdin, iTerm2/kitty
                   payloads carrying the box, Fit clamping the width. The
                   row counter is told the box, never asked to measure —
                   an image payload is zero cells wide to every surface
                   the TUI has. What reaches the screen is authored: the
                   model's show_image, or the operator's /show (ADR-0022,
                   which withdrew the MCP intake as the source)
bench/             the task bench (ADR-0006): runner + report (package main), configs/<runtime>/*.toml,
                   tasks/<name>/{task.toml,testdata/}, mcpfixture/ (the stdio MCP fixture server: "geo", or "tickets" for the mcp-load suite);
                   _results/ is ignored by git (and by go's ./..., which is why the underscore)
scripts/           codesign-darwin.sh / notarize-darwin.sh (org templates, verbatim),
                   docs-mirror-check.sh, verify-release-selftest.sh (make check)
docs/en/, docs/ja/ INDEX + manual + reference/ + adr/ + the RFP (en: no suffix; ja: .ja.md)
```

Every package under internal/ that came from gem-agent says so in its
package doc comment, with the source commit (ADR-0001). `internal/llm`
is written new (its type shapes follow gem-agent's, as its doc comment
says); the others are ports minus the ADR-0002 features. A ported
comment keeps the source's design references, written `gem-agent
ADR-NNNN`; a bare `ADR-NNNN` is one of this repository's records, and
`internal/archtest` fails on a bare number no file under `docs/en/adr`
answers.

## Gotchas

- **The model writes none of the protected places, and a file write is
  judged where it lands** (ADR-0057). `cmd/protected.go` builds the places
  once at startup from the names as read (`sandbox.PlaceSpellings` walks
  each link and protects its entry): the configuration home, the state
  directory, the configuration file in effect and its `policy.toml`
  (with `.tmp` / `.lock`) and risk rules, every entry of the configuration
  home, the state directory and `skills/` (the siblings' too) that is a link, and gem-agent's and nagent's
  configuration and state. One list, three enforcers: the lanes
  (`protectedRules` before the persistent names, then `reallowInside` for
  the work directory and cache), `risk.Protect` on both of `decide`'s
  classifications (the resolved path and the written name) and on the
  landing judge's reading of the read-back path as it is (`writeJudge`, the
  one allowlisted caller of `risk.Classify` besides `decide`), and
  `RefuseRoot`. A lane rebuilt on a grant or `/clear` reads the places from
  the registry — pass `registry.Protected()`, never nil. `replaceFile`
  holds the deepest existing directory, reads its path back
  (`heldPath`/`landingPath`) and asks the `WriteJudge` the agent puts on the
  context before creating anything; make missing directories only after
  that, through `makeDirIn`. Every new file write path goes through
  `replaceFile`, or it skips the judge. A project inside a place is
  written by no write-lane command: `VerifyWriteLane` proves the lane in
  the work directory there, and startup says so once.
- **The session is assembled from parts; keep it so** (ADR-0054). A
  startup step goes into the phase it belongs to in `cmd/startup.go`,
  never back into `runREPL`; a phase that needs another's result takes
  it as an argument. State that `/clear` or a reload replaces lives on a
  holder in `cmd/live.go`, read through it, and what changes it after
  startup is a `liveSession` method. Output to the operator goes through
  `surface`, teardown through `cleanups.push` (or `pushFinal`, for what
  must come last). **Tool registration order is the order of the
  declarations the model receives** — `request_directory` registers in
  `buildConfinement` for that reason.
- **The characterization tests judge what a session does**
  (`cmd/characterize_test.go`, ADR-0054): the start run as a child
  process against a scripted model, compared byte for byte with
  `cmd/testdata/characterize/`; `cmd/tuidrive_test.go` drives the TUI
  under tmux. A refactor never runs `-update`. Tests that pin wiring by
  reading source read `cmdSources` or `wiringSource`
  (`cmd/sources_test.go`), whose file list is itself checked — a check of
  a file the code left passes on nothing.
- **`search_files` is judged by its own references**
  (`internal/tools/searchjudge_test.go`, ADR-0055): its output over
  generated trees equals `internal/tools/testdata/searchjudge/` byte for
  byte, at one worker and at eight. Everything that reaches the output
  is applied by the calling goroutine in walk order
  (`internal/tools/searchwalk.go`): a new count travels in the stream
  as an item, never kept by the walk or a worker. The references are
  lagent's own — its footers come in a different order from
  gem-agent's. `-update` only when the output is meant to change.
- **Hook notices raised inside a slash command are collected, never
  sent** (ADR-0054, Found 1): the slash handler runs in Bubble Tea's
  `Update`, where `Program.Send` never returns. Anything a slash command
  triggers that wants to tell the operator goes into the command's output.
  So does anything written to a terminal stream: under the TUI the next
  redraw covers it (Found 4). A reporter used both at `/clear` and at exit
  takes its writer per call rather than keeping the startup one. After
  the TUI ends, `runTUI` calls `surface.endTUI`: an ended program drops
  what it is sent, so the exit's hook notices go to the stream and
  everything else is dropped — a turn left running must not print after
  the exit summary (Found 5). Text an operator or a model reads never
  names a variable: `TestNoStringLiteralNamesAWiringLocal` refuses a
  literal naming a wiring local, which a rename once reached.

- **A path through a link outside the roots is rewritten once, in the
  tool-call loop** (`Agent.intoRoots` → `sandbox.IntoRoot`, ADR-0041,
  ported from gem-agent ADR-0108): the approval, verdict, hooks, run and
  audit share one string; do not resolve it again later, or the verdict
  and the run part. Only the tools in `pathArgTools` are touched. The
  lane probes return the files they could not remove apart from their
  errors; `buildExecFn` turns them into an operator note — never drop
  them with `_ = os.Remove` again.
- **`Message.Saved` is provenance, never parsed from text** (ADR-0039). The
  MCP intake returns what it saved beside the text, the adapter calls
  `tools.RecordSaved(ctx, …)`, and the executor's per-call `SaveRecorder`
  lands it in the tool message; the note is drawn from the field outside
  the nonce tag at send time, after ADR-0034's backstop cut. Do not move
  the note into the result text: a server can print the same line.
- **The in-process credential retry runs only for `tools.ChildTool`**
  (ADR-0039 §2). In lagent those are exactly the tools that can return
  `ErrCredentialRead`; `write_file`'s copy maps the kernel's refusal to its
  own error, and a credential `from` is Block in `risk.Classify`. A tool
  added later that reads through the child and should ask the operator has
  to be a ChildTool, or its refusal will not be retried.

- **mlx-serve answers any model name** with the model it has loaded (status
  200), so `provider = "mlxserve"` is the only place a mistyped `[llm].model`
  shows — `mlxServeWindow` errors on an id `/v1/models` does not list, and
  that must stay an error, not a zero window. It runs only when
  `[model].context_window` is 0 (`liveSession.resolveWindow` in `cmd/live.go`). Its `reasoning_effort` is
  unvalidated (`none` off, every other word on, `off` included), and it sends
  no `reasoning_tokens`, so output tokens include thinking (ADR-0031).
  Measure a server with `bench serve`, one server loaded at a time.

- **`shell_exec`'s saved output is written by the runtime, never by the
  command, and never for the operator lane or an unsandboxed shell**
  (ADR-0029). The runtime holds the pipe, so the read lane still writes
  nothing but its scratch; the operator lane — and every lane without the
  sandbox — may read credentials, and a copy in the work directory would be
  readable by `read_file` without approval. The file is `0600`. The lane
  hint reads `CommandText`, not the note after it. The capping writer is
  `bounded.HeadTail` — `internal/bounded` stays the one place output is
  capped.

- **A tool with no path argument is invisible to the rule layer.**
  `risk.credentialRead` judges a `path` (or `file_info`'s `paths`), so
  `search_files` — which takes a pattern and walks — is `Safe` and never
  gates. ADR-0016 §5 nevertheless promised the matcher as the boundary
  when the file-read cage cannot be installed, and for the walk it was
  not: the degraded walk read `.env` and printed the matching lines. The
  walk now consults `sandbox.CredentialPath` itself in `readForSearch`.
  Before writing "layer X covers this when layer Y is absent", check
  that X can see the call at all.

- **macOS-only by design** — isolation is built on sandbox-exec, as in
  gem-agent. Do not add linux/windows targets to the Makefile. A Linux
  version was measured for gem-agent and declined in both (ADR-0048,
  gem-agent ADR-0115): Landlock and namespaces protect a persistent file
  that exists, and neither refuses the creation of a new one by name, so a
  write-lane `shell_exec` could plant an `AGENTS.md` or `.mcp.json`. Do not
  put `internal/sandbox` behind an interface for a second mechanism either.
- **The credential block is a lane profile's last file-read rule** —
  Seatbelt is last-match-wins, so a `(allow file-read* …)` written after
  `writeCredentialBlock` re-opens every credential name inside that tree:
  the read lane's `~/Library` toolchain re-allow once followed it, and
  `~/Library/Caches/.env` was readable unasked. Any new read re-allow
  goes before `writeCredentialBlock`;
  `TestCredentialBlockIsTheLastReadRule` fails the build otherwise.
- **Added directories are one root set with many consumers** (ADR-0046).
  A new consumer of "the project and the work directory" must take
  `Registry.AddedDirs()` too; `rootForWrite` is the floor for file writes.
  The model learns the roots from `sessionFacts`, never the system prompt
  (ADR-0003), and a grant only marks the facts stale: `announceGrant` sends
  them where a turn starts, because `AnnounceSession` is a between-turns
  operation. A typed grant runs inside the TUI's update, so it must never
  reach `notice` (`prog.Send` would wait on its own event loop).
- **The session's roots are read under a reach denial** (ADR-0036,
  `ownRootsUnderReach`): a project or work directory strictly inside
  `~/Library` (cloud storage lives in `~/Library/CloudStorage`),
  `/Volumes` or `/Network` is re-allowed for reading in the read lane —
  without it the lane could not even `getcwd`. Never a root that is or
  contains a denied tree: a project at the home would re-open `~/Library`
  (last-match-wins), and so would one at or above a home under
  `/Volumes`. `spec.Home` is resolved (`ResolveWriteDir`) like the
  project, so the trees compare like with like.
- **gem-agent is a source, not an upstream.** Bring a package over with
  its commit recorded; do not add a feature because gem-agent has it.
  Anything in ADR-0002's list stays out — code, config keys, error text
  and docs alike. The earlier fork failed exactly by keeping those seams.
- **`--version` must always answer** and `version` must print the same
  line (pinned by `cmd/root_test.go`) — a Homebrew formula's `brew test`
  runs it.
- **A dropped image path attaches without an `@`** (ADR-0005), and a
  reference that could not attach is told to the model as a `missing`
  attachment rendered outside the nonce tag. Only images are taken
  bare; extend `mention.bareImageRefs`, never widen it to text files.
- **No string for a feature this runtime does not have.** The catalog,
  `/help`, tool descriptions, notes and error text name only what is
  here; a leftover from the porting source (`/readonly auto`,
  `/riskbook`) is a seam ADR-0001 forbids. Before a
  release, grep every string literal in cmd/ and internal/ for the
  ADR-0002 and Phase 2 feature names, and grep the `uitext.Messages`
  fields for ones no code reads — the completeness test only checks
  that both languages agree.
- **MCP tools are registered always, advertised on load** (ADR-0004).
  `mcpAdvertiser` owns which servers the model can see; `agent.Options.
  Advertise` filters the declarations and refuses a call to a hidden
  registered tool before any gate. The catalog rides the facts message,
  so `AnnounceSession` runs after the MCP connect (startup, `/clear`,
  `/mcp reload`), never before. Anything that changes the connected set
  calls `adv.setInventory` then `ag.RefreshTools()`. A server's sentence
  in the runtime-facts catalog and in the `mcp_load` list goes through
  `tools.OneLine` first (ADR-0004 §1, #3): the facts message is read as the
  runtime's own words, and a newline in a server's sentence let it write
  lines of its own there. The catalog sentence is also quoted with `%q` as
  `— the server says: "…"`, so a quote in it cannot close the quotation.
  Other server text (results, `RemoteError`) rides inside the nonce wrap
  as it is.
  The model's call details are folded the same way where they are
  recorded (`turnCalls`, the loop's detail): they ride the operator's
  round-limit question, and a multi-line command wrote lines there (#7).
  The operator's call reports fold at their own entrance:
  `surface.toolCall` and `autoApproved`, `denyGate`, and `decideAuto` for
  every auto reason (the approval prompt's reason line). Only the approval
  dialog shows a call as written.
- **A read-lane network failure is explained even when silent.** The
  read lane has no network; `curl -s` prints nothing and exits 6, so the
  text-keyed `sandbox.DeniedHint` never fired and the model retried the
  same lane three times before giving up (measured 2026-09-10).
  `internal/tools/netclient.go` keys the hint on a finite list of
  network clients (and git's remote subcommands) as well — extend the
  list, never turn it into a pattern over the command text.
- **The system prompt is byte-identical across sessions** (ADR-0003).
  Anything per-session — the isolation tag name, the work directory,
  the start date — goes through `Agent.AnnounceSession` as the
  runtime's opening message, never into `buildSystemPrompt`; the server
  renders every tool schema after the system text and re-processes all
  of it when one byte there changes (measured: 118 s against 2 s with
  243 MCP tools). `TestSystemPromptIsIdenticalAcrossSessions` pins it.
  A second `system` message does not help: it is folded into the same
  turn.
- **Prompt processing on a local model is the cost to design around**:
  measured about 580 tokens/s on the reference machine, so a cache miss
  on a 20k-token prefix is 30+ seconds of silence before the first token,
  while an identical prefix re-sent hits LM Studio's KV cache in about a
  second. Anything that rewrites history (compaction, ADR-0033) discards
  the cache, and the summariser's different system prompt and empty tool
  list evict the main prefix on a single-slot server.
- **Tool-call arguments arrive as one chunk** in streaming; there is no
  liveness signal while a large `write_file` argument is generated. Do
  not add a stall timeout on that path.
- **`finish_reason=length` is a partial result** — surface it, never
  drop the turn (a fork-era defect). The agent notifies and keeps the
  text; `emptyResponseError` names the reason when nothing arrived.
- **Skills come from lagent's own directory, in Claude Code's format**
  (ADR-0011). `~/.claude/skills` is never read — copy a skill into
  `~/.config/lagent/skills/`; a link fails in the lanes because the
  kernel resolves it into the denied `~/.claude`. Project skills load
  only from a trusted project and only while their pin matches. The
  catalog rides the facts message, never the system prompt. `load_skill`
  is the one tool whose results are sent unwrapped;
  `internal/archtest` pins `InstructionTools` to that one name, and a
  second exemption needs its own ADR.
- **`/clear` applies what it re-reads.** After re-checking the pins it
  calls `regrant` (cmd/skills.go) — instruction files and skills as the
  grant allows them now — then `ag.SetSystem(composeSystem())`, and the
  facts message announced later carries the new skill catalog. The
  port once dropped the `SetSystem` call with `rotateWorkDir`'s callback
  (ADR-0003 moved the work directory out of the prompt, and that
  callback was also what applied the re-read files), so `/clear` printed
  "not loaded" and kept the startup prompt. No behavioural test reaches
  that closure; `TestClearAppliesWhatItReread` pins the call site.
  Unchanged files must give the same bytes, or every `/clear` pays the
  cold prefix again.
- **A project skill is compared when the list is built, not when it is
  used** (ADR-0053 §2, superseding ADR-0049). The list is built at
  startup and at `/clear` (there is no `/skills reload` here), and that is where a changed
  skill is left out and named, as an instruction file is. A skill
  changed mid-session (a `git pull`) reaches the model until then: its
  author already writes the project's code, and the commands the text
  leads to still go through the lanes and the approval. A compare at
  use, its trust question, a disable state, `tools.NeedsOperator`, a
  dialog heading and walk bounds past the 2,000-file cap were built for
  it and taken out — do not build them again without the four answers
  of ADR-0053 §1. The digest is the v0.27.4 path walk
  (`trustpin.Compute`), with the file cap met only by a file about to be
  added (`TestTheFileCapCountsFilesOnly`): v0.27.4 met it at the next
  entry of any kind and cut a skill of exactly 2,000 files.
- **Opens are the standard library's** (ADR-0053 §4, superseding
  ADR-0050). A FIFO where the runtime opens a name makes it wait until
  the operator interrupts; git carries no FIFO, so it takes an approved
  command or a process outside the lanes. The file tools' own
  non-waiting open is a different matter and stays: a directory the
  walks open as a root goes through `openDirRoot` (`name/.`), because
  `os.Root.OpenRoot` sets neither `O_DIRECTORY` nor `O_NONBLOCK` and a
  FIFO put where a directory was listed held a walk past an interrupt
  (ADR-0055). `TestFileToolOpensDoNotWait`
  (`internal/tools/opens_test.go`) judges every open in tools and
  `internal/ignore`, and admits a new one only with its reason.
- **The lanes' anchors are the first answer their names gave**
  (ADR-0052 §2; `sandbox.ResolveKept`, `internal/sandbox/kept.go`) — the
  lanes are built again at `/clear` and at each grant, and a command in
  the write lane can replace its work directory, or a project with no
  protected name in it, by a link: resolved again, the name anchored
  the write lane on the link's target (measured). `buildLanes` and
  `ScratchDirs` resolve with `ResolveKept`, not `ResolveWriteDir`. That
  is the whole of it, on purpose: a first form compared the name at
  every rebuild, put every command before the operator when it
  differed and checked again before an MCP result was saved, and was
  cut before release. What it leaves open is listed in ADR-0052 as
  accepted; ADR-0052 §1 says what the sandbox is held against, and a
  finding is weighed by how it can start before anything is built.
- **The sandbox checks are not defended against a process that races
  them** (ADR-0053 §5, superseding ADR-0051). The probes are made under
  random names with `O_EXCL` (gem-agent ADR-0073 R1), the control is
  the same command outside the sandbox, and they are removed by path. A
  process that replaces a probe while a check runs needs a racing
  program (ADR-0052 §1): a probe directory held open, a control written
  through a kept descriptor, a time bound with process groups and an
  archtest for them were built for it and taken out. Do not build them
  again for a finding of that kind.
- **A pin is compared with the policy file as it is at that moment,
  never with the copy read at startup** (`recordedPolicy`, cmd/pins.go).
  The session's copy follows the file only when this process writes it,
  so `/clear`, `/mcp reload`, the note after a `!` command and the
  check before an approved write all answered "changed" for a file the
  operator had re-trusted with `lagent trust --accept` in another
  terminal — the very thing the notice tells them to run. It is the
  read side of what `MutatePolicyFile` closed for writes. The read does
  not replace the session's copy (other goroutines read it). A file
  that is gone or does not parse leaves the session's copy as the
  record; a file that was read is the record, pins or none — the policy
  file is out of every lane's reach, and the session does not keep pins
  against it (ADR-0053 §6; a fallback that did, and `adoptPolicy` that
  carried it through writes, were taken out). A write into a name the
  session left out is never re-pinned; `repinnable` answers false for
  it so the write says so, even when the record matches the file again.
  `TestNoPinIsComparedWithTheStartupCopy` keeps a new reader from
  going back to `policyFile.PinsFor`. gem-agent has the same fix.
- **Pre-tool hooks are a floor, and their contract is measured, not
  documented** (ADR-0012) — `internal/hooks` denies on Claude Code's real
  stdout-JSON and exit-2 forms and fails open on everything else, with
  a notice. The hook runs in `execCallInner` after the advertise check
  and before `decide`; `hookDenied` is provenance the wrap layer and
  the attach branches read, never inferred from the result text. Never
  add an "allow" bypass: hooks tighten, the ladder decides. No settings
  row, no runtime toggle. The other three events (ADR-0014) share the
  runner: session-start output and prompt-hook context ride the next
  turn as `hook` attachments through `AttachData` / `pendingAtts`,
  never the system prompt and never the typed input; `/clear` fires
  the old session's end hook before `ag.Restart` and the new one's
  start hook after the facts message.
- **A standing directive belongs in the facts message, not the
  instruction files** (ADR-0013, measured on the `pointer-*` bench
  tasks: 0/18 from `AGENTS.md` at any size, 5/6 from one facts line).
  Memory recall is `memory.FactsLines` appended to `sessionFacts` at
  every `AnnounceSession` (startup, `/clear`, `/mcp reload`); nothing
  about memory goes into `buildSystemPrompt`. `save_memory` /
  `delete_memory` are Review in `risk.Classify`, never Safe, and the
  operator's `/remember` bypasses no gate because the operator is the
  gate. A memory that is meant to drive behaviour is written as a
  pointer (a file, a command, a tool), the shape that measured.
- **Compaction is judged on the request about to be sent** (ADR-0033,
  `internal/agent/compact.go`, ported from gem-agent at `c06187c`).
  `maybeAutoCompact` runs before every request; the projection is the
  server's last prompt count plus the change in `estimateRequest`
  (system + tool definitions + history, bytes / 3) since that request —
  keep `noteMeasured` paired with the estimate of the request that was
  actually sent. The session-facts message is carried into the summary
  message, never summarised: a new per-session fact belongs in
  `AnnounceSession`'s message, which crosses the cut. A summary that names
  the session tag is refused (guard would withhold it forever). `mcp_load`
  replay on resume reads the records (`session.CallArgs`), not the
  restored history. The summariser is a side-call: its tokens go to
  `UsageStats.Compact*` and a `compact` usage record, never the gauge.
  A summary message that carries facts is a summary first (`isSummary`
  before `isFacts`); the first judgment waits once for the window
  (`awaitWindow`); a `compaction` record carries `before`, which the
  loader checks instead of refusing on any earlier unreadable line.
  Two failures switch automatic compaction off for the conversation only
  (`giveUpAutoCompact` marks `compactGaveUp`; `/clear` undoes just that),
  while an operator's panel switch-off is kept; turning it back on in the
  panel leaves `compactRearmed` for the agent goroutine, which owns the
  failure count (it is not under `mu`).
- **An empty argument string is `{}` except on a cut last call**
  (`internal/llm/openai.go`): when the response finished on `length`,
  the last call with no argument text gets `llm.ArgsNotBegun` instead, so
  the tool does not run on its defaults. `argsRoute` keys on that exact
  text and on `argsCutPrefix` to choose what the model is told; a new
  file-writing tool needs its own case there (a generic "split it" route
  can tell a model to overwrite).
- **A refusal the runtime makes itself before Run returns `floorRefused`**, never `floorRan` (a gate or pre-tool hook denial keeps `floorRan` and is kept out of `ran` by its own `denied`/`hookDenied` flag):
  `ran` feeds the remote-fault ledger and the attach branches, and a
  refusal reported as a run cleared a remote tool's failure streak. A new
  pre-Run refusal in `execCallInner` (like `ArgsError`, an unknown name,
  the ceiling) uses it.
- **One round is bounded by the window** (ADR-0034,
  `internal/agent/roundbudget.go`, `internal/tools/allot.go`). Before
  each tool call the runtime allots bytes from the round's budget
  (`tailBound`, re-judged per call, 2 bytes per token, floor `minAllot`)
  and hands it to the tool with `tools.WithAllot`; the file child gets
  it as `fileChildRequest.Allot`, never through the context. A tool
  applies it with `capFor` and names its route in the cut — a new
  built-in tool must be classified in
  `TestEveryToolIsClassifiedForTheAllotment`. A result past
  allotment + `allotSlack` is cut by `bounded` ("the rest was not
  kept"); load_skill and gate denials are never cut. `compactCut` takes
  the same `tailBound` as `maxTail`, so the retained tail is sized, not
  only counted; the §6 decline is judged on the cut `planCompaction`
  returns. `Options.WindowLookup` makes the first round wait for the
  window; without it nothing waits (tests).
- **A project is its directory, not its spelling** (ADR-0035). The
  project path comes from `cmd.currentProject` (`syscall.Getwd`, the
  on-disk spelling) — `os.Getwd` returns `$PWD`, and an NFC-typed `cd`
  into an NFD directory made a second project string; an archtest
  refuses `os.Getwd` in the module. Paths are compared through
  `internal/pathid` (NFC-normalised, case not folded, no stat), never
  `==` or a raw `HasPrefix(p, base+separator)` — a second archtest
  refuses the latter: recorded projects (transcripts, the state marker,
  `policy.toml` via `PolicyFile.ProjectKey` — setters resolve the key
  once, deletes included — and `trusted_projects`), and containment
  (`pathid.Within`, with `pathid.Rel` for the path inside).
- **A KeepWhole tool is never cut by the round budget's backstop**
  (ADR-0034 §2): the tools `cmd/` registers (ask_user, mcp_load, the
  memory tools, load_skill) return the operator's or the runtime's own
  words; a new one sets `KeepWhole` or applies the allotment
  (`TestCmdToolsAreKeptWhole`).
- **The model tier judges write-lane shell commands and nothing else**
  (ADR-0032). `modelTierJudges` in `internal/agent/riskreview.go` is the
  scope: `shell_exec`, `write` lane, sandbox confining, Review without
  `OperatorOnly`. Widening it to MCP was measured and refused (a vault
  write approved; stating the fact turned every MCP read into an
  escalation) — reopening takes held-out cases fixed before any wording.
  The prompt, the two rounds and the 0.8 bar are gem-agent's at
  `e858bb9`, minus the addenda for features this runtime does not have;
  a fix to the composition is made in both runtimes. The judge gets a
  fresh tag per call, as nlk/guard requires.
- **The OpenAI client reads are bounded by hand** — `io.LimitReader` on
  error bodies and the probe, a 16 MiB scanner buffer on the stream, and
  `maxResponseBytes` (64 MiB) on every byte of one response's stream,
  counted before the line is folded, since a line cap does not bound the
  sum (#5); the TUI's thought tail keeps its last 8 KiB — and
  `internal/archtest` allowlists them by name with the reason.
  A new read there needs the same.
- **`LAGENT_LLM_TRACE` is the one file where reasoning content lands.**
  The trace is the request body and the raw stream as sent — the
  instruction files, the nonce-wrapped tool results, the
  `reasoning_content` deltas ADR-0009 keeps out of the transcript — so
  `traceFiles` creates the directory `0700` and the files `0600` like
  the transcript (`TestTraceFilesArePrivate` pins it). Nothing deletes
  a trace; a bench or debugging note that sets it says so.
- **The bench is the evidence for Phase 2** (ADR-0006). A prompt,
  tool-description or config change that is meant to change the model's
  behaviour is measured as one more configuration on the same tasks
  before and after. Fixtures live in `testdata/` so their `.go` files
  are never built or linted; each run's project sits under the run's
  own `HOME`, so this repository's `AGENTS.md` never reaches a run. A
  task the model could answer without the files measures nothing.
- **The operator's environment is not filtered; the runtime's own
  namespace reaches no child** (ADR-0017). `sandbox.ChildEnv` removes
  `runtimeOwnEnv` and keeps `childExportEnv` (`LAGENT_SESSION_ID`,
  `LAGENT_WORK_DIR`, `LAGENT_PROJECT_DIR`, pinned to the export sites'
  constants), and it is applied at every spawn site: `laneEnv` for all
  three lanes, `internal/mcp`'s server spawn, `internal/hooks`. The two
  halves partition `LAGENT_`, and `internal/archtest`
  `TestRuntimeEnvNamespaceIsPartitioned` fails on a `LAGENT_` literal
  in neither half or a listed name the tree no longer uses — which is
  what closes R01: `LAGENT_API_KEY` is in the removed half because the
  runtime reads it for itself, not because anything recognises the word
  `key`. The withdrawn scrub guessed at the operator's names, covered
  one child of six, and passed `OPENAI_KEY` while catching
  `NPM_TOKEN`. Apply `ChildEnv` at any new spawn site; never re-add a
  rule over names the runtime does not own.
- **The kernel reads the file** (ADR-0016) — the covered reads
  (`read_file`, `view_image`, `show_image`, `file_info`, `search_files`) run in a
  child of this binary under `sandbox.FileReadProfile`, which denies
  `sandbox.CredentialFilters` at the kernel. `Registry.SetFileChild`
  injects it the way `SetLaneExec` injects the lanes, after
  `sandbox.VerifyFileReadLane` proves on this machine that the cage
  refuses `.env` and reads an ordinary file; unproven, the reads stay in
  process and the note says so. A refused open comes back as
  `tools.ErrCredentialRead`, which `Agent.credentialRetry` turns into
  the operator's question and, on a yes, re-runs under
  `tools.WithDirectRead` — the reason an approved credential read must
  NOT go to the child. So the Go matcher raises the prompt and the
  kernel is the boundary: a miss costs a spawn and a blunter prompt,
  never a leak. **Never add a matching rule to close a reported
  "hole"** — an entry in `internal/sandbox` is the mechanism working; a
  rule about how paths compare is the signal the boundary is in the
  wrong place. Hard links, copies and secrets in unlisted files are the
  written ceiling.
- **The walks judge no names** (ADR-0016 §3, withdrawing ADR-0015 §2) —
  `list_files` and `list_tree` list a credential-named entry like any
  other, and `search_files` names what the kernel would not let it read.
  `credentialTally` is gone; do not reintroduce name judging in a walk.
- **A credential path is the operator's question in every file tool**
  (ADR-0015). `read_file`, `file_info`, `view_image` and `show_image` on a path
  `sandbox.CredentialPath` names are Review with `OperatorOnly` —
  must-prompt: no session allowlist, `"never"` row or `--allow`
  answers it, `--auto` escalates it, `-p` denies it — judged on the
  real path `Agent.decide` resolves (`risk.PathJudged` names the tools
  it resolves for; a new path-judged tool goes on that list, never on a
  second one). `search_files`, `list_files` and `list_tree` never
  prompt: they skip a credential-named entry and report the count and
  names with the route. One list in `internal/sandbox`, read by the
  profile, the write tools' Block, the shell floor, the read tools'
  Review and the enumeration skip; a new credential location goes
  there and nowhere else. `@` attachments are the operator's and pass
  no gate.
- **Toolchain caches are the operator's table, not a list in code**
  (ADR-0008 §1). `[sandbox].scratch_caches` maps a variable to a
  directory name; `laneEnv` renders it with the read lane in the scratch
  and the approved lanes' copy beside the work directory (ADR-0042) because a build cache is trusted on read. The
  loader refuses loader variables and the ones the lane decides; a
  project file cannot set it. Do not add a toolchain in code — add the
  row to the example config.
- **A new config key means updating `config.example.toml`** — strict
  decode makes a stale template a startup error, so the loader tests parse
  the shipped template against the built-in defaults.
- **Docs are checked mechanically** — `make docs-check` fails on a missing
  en/ja mirror, an ADR absent from either INDEX, an INDEX link that does
  not resolve, a backticked identifier (tool name, flag, config key)
  present in one language only, an en/ja mermaid pair whose shape
  differs, or this file losing one of its sections.
- **The footer's `ctx`/`cache` gauge is a mirror.** It follows each
  round's `Usage` message and is reset on the `/clear` command word in
  `internal/tui/model.go` — the shared slash handler empties the
  conversation but cannot see the model (the same shape as the `/auto`
  marker). A new slash command that empties the conversation must reset
  it the same way; a third such case is the signal to make the handler
  declare its effect instead of matching command words.

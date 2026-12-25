# AGENTS.md

Canonical guidance for **harness-flow** — the single source of truth for every harness. Codex and other agents read this file natively; Claude Code loads it through `CLAUDE.md` (which is just `@AGENTS.md`). Map any generic mechanism (skill loading, task tracking, subagent dispatch, file edits) to your harness's native tool.

## What This Repo Is

`harness-flow` is a cross-harness plugin that ships a personal **skills library**.

The repo is simultaneously:

- A plugin (`.claude-plugin/plugin.json`)
- Its own marketplace (`.claude-plugin/marketplace.json` points `source: ./`)
- A Codex plugin and marketplace (`.codex-plugin/`, `.agents/plugins/`)
- An OMP-compatible marketplace plugin with native hooks

So the same checkout can be installed locally as a plugin for testing.

**Cross-harness (Claude Code + Codex + OMP).** `.codex-plugin/plugin.json` mirrors the Claude manifest (same name/version), `.agents/plugins/marketplace.json` is the Codex marketplace, and OMP installs through the Claude-compatible marketplace catalog. This `AGENTS.md` is the canonical guidance all three harnesses share — Codex and OMP read it directly, and `CLAUDE.md` is a one-line `@AGENTS.md` import. Claude Code and Codex read the same `hooks/hooks.json`; OMP instead discovers `hooks/pre/harness-flow.js`. Reuse the canonical matchers rather than duplicating guard patterns. Skill bodies remain harness-neutral except for explicit native dispatch templates.

## The Skill Chain (architectural backbone)

Skills under `skills/` are designed to be invoked **in order**. A new agent instance must understand this chain before touching skill content — editing one link affects the whole flow.

**Request-type routing.** `using-harness-flow` applies the first matching rule. Skill-only creation, editing, or verification goes directly to `writing-skills` outside the code-mutation chain, even with an approved spec, plan, or agreed brief. For other work, an approved plan or agreed brief goes to `implement`, while an approved spec goes to `writing-plans`. An unconfirmed bug, test failure, or unexpected behavior goes to `systematic-debugging` first, even when paired with an explicit implementation plan request. After the root cause is confirmed, an explicit plan request sends the confirmed bug-fix brief to `writing-plans`; otherwise, it goes to `implement`. An explicit code review, including a local check before opening a pull request, goes to the harness's built-in code review, and the main agent compares the change with the settled requirements itself because the built-in does not (a GitHub pull request named by number or URL goes to `review-pr`), an explicit spec goes to `brainstorming` in explicit-spec mode, and an explicit non-bug implementation plan goes to `writing-plans`. Other feature, refactor, script, or change-intent requests, along with read-only research, analysis, or reporting on an in-scope codebase, repository, or technical artifact, go to `brainstorming`. General-knowledge questions stay outside the chain. **Dual-mode principle:** every chain skill is also independently invocable — the chain is the default route, and a skill's preconditions are guards, not gates: invoked without its usual input, the skill recovers it (e.g. `writing-plans` asks the 1–2 settling questions first) rather than bouncing the user back through the chain.

**Spec is optional (Model B).** `brainstorming` recommends an exit and the user picks: **small/clear** → capture the agreed brief and hand it to `implement`; **large/ambiguous** → save a spec, write an approved plan, then hand it to `implement`. The selected artifact keeps its review gate. Both exits converge before any code changes.

1. `using-harness-flow` — bootstrap, injected at SessionStart by Claude Code/Codex and by OMP's native hook. Requires invoking the relevant skill before responding, including before clarifying questions. Routes by request type (above).
2. `brainstorming` — turns a change idea into an agreed approach through dialogue, then recommends an exit (Model B above). The small exit sends an agreed brief directly to `implement`; the large exit saves a spec at `docs/harness-flow/specs/YYYY-MM-DD-<topic>.md` and continues through `writing-plans`. For an explicit spec request, it follows the same rules to save only the spec and request review, then stops unless the user also requests follow-on work. In read-only mode, it investigates a codebase or technical question, reports evidence, and stops without forcing implementation.
3. `writing-plans` — produces an implementation plan in the current checkout at `docs/harness-flow/plans/YYYY-MM-DD-<feature>.md` from an approved spec, approved inline design, or confirmed bug-fix brief when the user explicitly requested a plan after root-cause confirmation. Tasks are bite-sized tracer bullets (`### Task N` with Delivers / Touches / Blocked by / acceptance checkboxes — no line numbers, no code blocks). The header's `Source` contains the spec path, agreed decisions, or a durable summary of confirmed bug evidence and its correction; it never points to a nonexistent spec path or the conversation itself. Every source requirement maps to a task's `Delivers` or an acceptance criterion, and source-wide rules are inherited as `Constraints`. Preserves the human-approval gate ("Iterate until the user approves; after the user approves, hand off to implement").
4. `implement` — executes an agreed brief, approved plan, or confirmed bug-fix brief directly in the current checkout. It works in small checkable units: a plan task is one unit, and without a plan it splits the change itself. For each unit it uses TDD, runs `deslop` on the uncommitted changes, and commits; after the last unit it runs the harness's built-in `simplify` and then its built-in `code-review` once each over everything the work committed, commits the cleanups and the confirmed fixes separately, then runs the relevant full verification once and checks every acceptance criterion. A harness without those built-ins does the same two passes itself and says so. It reports blockers with evidence. It does not own instruction revision or integration. Its `Next` section suggests `llm-md-revise` as a separate follow-up action.
5. `test-driven-development` — sub-skill each implementer follows (Red → Verify red → Green → Verify green → Refactor).
6. `llm-md-revise` — the suggested `Next` action after `implement`. It filters the session and optional branch diff for durable project knowledge, follows the repository's existing canonical instruction surface and thin imports, presents all surviving diffs together, and applies only the user's selected set. If no candidates survive, it reports that and stops. It never writes user-scope files or persists secrets and PII.

## Parallel Track: Bug Fixing

`systematic-debugging` is **not** part of the linear chain above — it's an
orthogonal entry point for bug/test-failure/unexpected-behavior tasks.

- Trigger: any technical issue (bug, test failure, performance, build failure)
- Iron Law: NO FIXES WITHOUT ROOT CAUSE INVESTIGATION FIRST
- Four phases: Root Cause → Pattern Analysis → Hypothesis → Confirmed Fix Handoff
- Joins the main chain at Phase 4: for an explicit implementation plan request,
  send the confirmed bug-fix brief to `writing-plans`;
  otherwise send it to `implement`. Implementation creates the failing test through TDD
- Diagnosis is non-mutating; all code and test changes belong to `implement`
- Supporting files: `root-cause-tracing.md`, `defense-in-depth.md`,
  `condition-based-waiting.md`

When the user describes a symptom (not a feature), enter via systematic-debugging
instead of brainstorming.

## Standalone Tool: `chief-of-staff` (Claude Code only)

`skills/chief-of-staff/` is outside the chain. `cos main` opens one Claude session that sorts the user's requests and hands each to another session. It needs herdr, `gh`, and Claude Code mods; Codex and OMP cannot run it.

- `SKILL.md` — which request takes which command. The main session gets its path from `cos` itself, so it follows this copy and not the installed plugin's.
- `process/` — the Go program `cos` (standard library only; cmd → adapter → port ← service → domain). It alone touches herdr, `gh`, git, and the record in `~/.local/state/cos`. A worktree that it made carries a `made-by-cos` file in its git folder; it leaves every other one alone. It has no command that pushes, comments, approves, or merges.
- `mod/` — the status board and the delivery of pull request news to open sessions. It reads `cos list --json` and `cos check`; `hooks/contract.fixture.ts` holds real output of both, written by the Go contract test. It also runs `cos clean`, which removes old worktrees, and shows why any of these failed.
- `.claude/rules/chief-of-staff/` — the rules of the Go program (layers, ports, errors, tests, style), and how to check a build and try the mod. Only Claude Code loads them by itself, so read `architecture.md` there before you change `process/` in another harness, then the file for what you touch.

Install by linking `process/bin/cos` into PATH. A copy cannot find its skill and mod.

**After every change to `skills/chief-of-staff/` that lands on `master`, build again without being asked:** `make -C skills/chief-of-staff/process build` in the main checkout. Git ignores the binary, so a merge or a pull alone leaves the old `cos` in use. `.claude/rules/chief-of-staff/install.md` says how to check it, and how to try the mod without stopping the user's open main session: read it before you start the mod by hand.

Checks, from `skills/chief-of-staff/process`:

- `make check` — build, vet, lint, unit and integration tests. Tests use stand-ins for herdr, `gh`, and Claude. Lint needs golangci-lint v2.15.0 at `bin/golangci-lint`.
- `claude plugin test ../mod` and `claude plugin validate ../mod`.
- After a change to the output of `list --json` or `check`: `go test ./internal/adapter/in/cli -run Contract -update`, then the mod tests.

## Hooks (Claude Code + Codex + OMP)

Claude Code and Codex share five CommonJS hooks (3 SessionStart + 2 PreToolUse guards) registered in `hooks/hooks.json` via `${CLAUDE_PLUGIN_ROOT}`. They require Node.js 18+ and have zero npm dependencies. OMP discovers one native ESM adapter. `HARNESS_FLOW_HOOKS_OFF=1` disables the command guards and OMP-native handlers, not the Claude Code/Codex SessionStart scripts. `HARNESS_FLOW_CAVEMAN_OFF=1` stops only the caveman injection, and `HARNESS_FLOW_ADHD_OFF=1` only the i-have-adhd injection, on every harness.

Hooks are the plugin's guard-distribution mechanism: `hooks/hooks.json` for Claude Code/Codex and `hooks/pre/harness-flow.js` for OMP. Plugins cannot ship Claude `permissions.allow/deny/ask` rules (plugin `settings.json` supports only `agent` and `subagentStatusLine` — code.claude.com/docs/en/plugins-reference). Do not propose moving plugin guards to permissions; user settings may add declarative denies as a complementary layer.

### `hooks/session-start-harness.js` — SessionStart

Reads `skills/using-harness-flow/SKILL.md` and emits `hookSpecificOutput.additionalContext` JSON to inject session context. Matcher: `startup|resume|clear|compact`.

Smoke test: `CLAUDE_PLUGIN_ROOT="$(pwd)" node hooks/session-start-harness.js`

### `hooks/session-start-caveman.js` — SessionStart

Reads `skills/caveman/SKILL.md` and emits it as `additionalContext` wrapped in `<EXTREMELY_IMPORTANT>` tags, mirroring `session-start-harness.js`. Pre-activates caveman mode (token-efficient terse responses) at every session boundary. User can disable mid-session with "stop caveman" / "normal mode", or for every session with `HARNESS_FLOW_CAVEMAN_OFF=1`, which emits an empty `additionalContext` (the OMP adapter parses this script's stdout, so it must stay valid JSON). Matcher: `startup|resume|clear|compact`.

Smoke test: `CLAUDE_PLUGIN_ROOT="$(pwd)" node hooks/session-start-caveman.js`

### `hooks/session-start-adhd.js` — SessionStart

Reads `skills/i-have-adhd/SKILL.md` and emits it as `additionalContext` wrapped in `<EXTREMELY_IMPORTANT>` tags, mirroring `session-start-caveman.js`. Pre-activates i-have-adhd mode (output shaped for a reader with ADHD) at every session boundary. User can disable mid-session with "stop adhd mode" / "normal mode", or for every session with `HARNESS_FLOW_ADHD_OFF=1`, which emits an empty `additionalContext` (the OMP adapter parses this script's stdout, so it must stay valid JSON). The skill body is kept verbatim from upstream; only its frontmatter is adapted. Matcher: `startup|resume|clear|compact`.

Smoke test: `CLAUDE_PLUGIN_ROOT="$(pwd)" node hooks/session-start-adhd.js`

### `hooks/pre-bash-commands.js` — PreToolUse(Bash)

Destructive-action and cloud-CLI guard. Conservative: high-confidence-malicious only.
On block, emits Claude Code's `hookSpecificOutput.permissionDecision: 'deny'`
JSON and exits 0 with `systemMessage` instructing the LLM to stop and ask
the user — do NOT retry with a workaround.

Patterns (see `PATTERNS` in the file):

- `--no-verify` (bypassing pre-commit hooks)
- `rm -rf /|~|$HOME|.`
- pipe-to-shell (`curl|wget|fetch … | sh|bash|...`)
- `gcloud` / `aws` CLI calls (user authorization required)
- `gh auth token` (prints GitHub token; matched anywhere in the string so `$(...)` substitution is caught)
- `security find-generic/internet-password` (macOS Keychain password read; same anywhere-match)

Smoke test: `CLAUDE_PLUGIN_ROOT="$(pwd)" node hooks/pre-bash-commands.js`

### `hooks/pre-secrets.js` — PreToolUse(Read|Edit|Write|MultiEdit|Bash|apply_patch)

Secret-file access guard. Single hook, single `PATTERNS` array (path-shape).
Dispatch by `tool_name`:

- `Read|Edit|Write|MultiEdit` → match `tool_input.file_path` directly against `PATTERNS` (ALLOWLIST first)
- `Bash` → split on whitespace and shell separators, then match tokens against `PATTERNS`

Posture: any reference to a secret-bearing path is blocked — read (`cat .env`), write (`echo X > .env`), move (`mv ~/.aws/credentials …`), edit (`vim ~/.ssh/id_rsa`), or stage (`git add .env`). No reader-verb whitelist: the file is treated as untouchable. Trade-off: descriptive uses like `echo "use .env file"` are also blocked; deemed acceptable because the deny message instructs the LLM to stop and ask.

ALLOWLIST skips `.env.example`/`.sample`/`.template`/`.schema`/`.defaults` for both Bash and file tools.

Same deny-JSON + exit-0 contract as `pre-bash-commands.js`. Families (see `PATTERNS` in the file):

- `.env` (any variant)
- SSH private keys (`id_rsa`, `id_ed25519`, `id_ecdsa`, `id_dsa`; `.pub` excluded)
- `~/.aws/credentials`
- `~/.config/gcloud/*credentials|tokens|adc|application_default*`
- GCP service-account JSON
- `*.pem` / `*.key` key material (block-all; no public-cert allowlist — filenames don't prove a cert is public)
- `~/.netrc`

Both hooks share `hooks/lib/guard.js` (`emitDeny` + `runGuard` parameterized by `kind`/`getValue`).

**Codex:** the matcher includes `apply_patch` (Codex's file-edit tool). Its `tool_input` is a patch body, not a `file_path`, so the dispatch routes it through `getPatch` (`lib/payload.js`) — which reads `input`/`command` or, on an unknown field name, joins all string values with real newlines (fail-safe, never fail-open) — then reuses `matchBashCommand`'s tokenizer so patch-header paths (`*** Update File: .env`) are caught.

Smoke test: `CLAUDE_PLUGIN_ROOT="$(pwd)" node hooks/pre-secrets.js`

### `hooks/pre/harness-flow.js` — OMP native adapter

The native OMP hook is an ESM default factory. It directly imports `matchDangerous` from `pre-bash-commands.js` and `matchFilePath` / `matchBashCommand` from `pre-secrets.js`, leaving those files unchanged. It checks supplied path fields and structured edit move destinations, and token-scans edit/patch text using `getPatch` from `lib/payload.js`. It does not parse edit syntax or path-list strings, strip selectors/queries, or decode URIs. These forms can evade detection, while secret references in patch content can cause false positives. Tool-call guards return `{ block: true, reason }` without echoing the command or target path.

Session bootstraps run the original SessionStart scripts in child processes and apply only to the main agent; sub-agents receive only their explicit task briefs. Resume injection waits until `before_agent_start` because OMP replaces live messages after `session_switch`. A resume or `/clear` remains pending until its bootstrap is persisted, so abandoned prompts can retry without reactivating the skills on later ordinary turns.

### Hook registration env var conventions

- Plugin install → `hooks/hooks.json` uses `${CLAUDE_PLUGIN_ROOT}`, auto-injected by Claude Code's plugin runtime.
- User settings (`~/.claude/settings.json`) → use `$HOME` (POSIX-standard).
- Project settings (`<project>/.claude/settings.json`) → use `$CLAUDE_PROJECT_DIR` (officially supported). Relative paths are not safe — hook CWD is unspecified.

### Hook code conventions

Claude Code/Codex hook files use CommonJS (`require`) and `'use strict'`; the native OMP hook under `hooks/pre/` uses ESM with a default factory (`hooks/pre/package.json` sets `type: module`). Use `node:*` built-ins only and keep messages in English (LLM-readable). An external linter may reformat JS files — don't fight it.

## Cross-Platform Tool Names

Skills use harness-specific tool names only where a concrete dispatch template needs them; core skill bodies stay harness-neutral so each runtime maps generic mechanisms to native tools. Keep substantial native mappings in adjacent reference files rather than duplicating whole skills.

**Exception — the entry skill.** `skills/using-harness-flow/SKILL.md` is injected at SessionStart on every harness, before anything else can be consulted, so naming one harness's tools there would misinstruct the others. It uses harness-neutral wording (e.g. "native skill loading"). `tests/manifest/codex-runtime-contracts.test.js` pins this — it asserts the entry skill does NOT contain `TodoWrite`.

**Built-in `simplify` and `code-review`.** `implement` names these two Claude Code built-ins and carries its own fallback for harnesses without them. The entry skill says "the harness's built-in code review" without naming a tool, sets the default scope, and has the main agent do the requirements check, which the built-in lacks. This plugin ships no local code-review skill; `review-pr` covers GitHub pull requests only.

## No design/ references inside skills

**Never cite `design/*` from inside a skill file (`SKILL.md`, `*-prompt.md`, or any skill-shipped doc).** Skills ship to users as runtime instructions, while `design/` is reserved for cross-harness comparison material. Keep runtime rules self-contained and keep implementation rationale in git history. (`grep -rn "design/" skills/` must stay empty.)

## Common Operations

- **Add a skill**: create `skills/<name>/SKILL.md` with frontmatter `name:` and `description:`. The `description` is the auto-invocation trigger — write it as a precise activation condition (when to use, not what it does), matching the tone of existing skills.
- **Edit a skill**: invoke `harness-flow:writing-skills` first — it applies to `SKILL.md` files and skill prompt templates (e.g. `*-prompt.md`). Do not break the chain order above; keep cross-references (e.g. `harness-flow:writing-plans`) stable.
- **Edit the setup skill**: read the ADRs in `docs/setup/adr/` first. They record why each reference rule is kept or cut, the 100-line and 100-column limit per reference file, and how a change is verified with `tests/skills/setup-go-profile.eval.md`.
- **Reinstall plugin locally for testing**: use the target harness's plugin/marketplace commands; the marketplace `source: "./"` lets the repo install itself. OMP uses `omp plugin marketplace add <repo>` then `omp plugin install harness-flow@harness-flow`.
- **Test the chief-of-staff tool**: see its section above; the Node command below does not cover it.
- **Run tests**: `find tests -name '*.test.js' -exec node --test {} +` (Node 18+ built-in runner; hook, manifest/runtime-contract, command, and review-state tests). A bare `node --test` at the root also runs the test files under `.worktrees/` and `design/experiments/`.
- **Add a hook**: register Claude Code/Codex hooks in `hooks/hooks.json`; place native OMP pre/post factories under `hooks/pre/` or `hooks/post/`. Gate on `HARNESS_FLOW_HOOKS_OFF=1`, reuse shared matchers, and add unit plus harness-native smoke coverage.
- **Add a dangerous pattern**: destructive/CLI actions go in `hooks/pre-bash-commands.js` (`PATTERNS`), secret-file access goes in `hooks/pre-secrets.js` (single `PATTERNS` array). OMP imports the same matchers. Add match + non-match cases in the matching `tests/hooks/*.test.js`.

## Output Paths

Skills produce artifacts lazily inside the current checkout:

- `docs/harness-flow/specs/YYYY-MM-DD-<topic>.md` (brainstorming large-exit output)
- `docs/harness-flow/plans/YYYY-MM-DD-<feature>.md` (writing-plans output)

**In this repo `docs/harness-flow/` is gitignored** — specs/plans are per-feature working artifacts and are not committed. Do not `git add -f` a spec or plan. Keep implementation decisions in git history; reserve `design/` for cross-harness comparative analysis.

## Licensing

Several skills are derived/adapted from prior MIT-licensed work (superpowers, mattpocock/skills, caveman, i-have-adhd, Cursor's cursor-team-kit and thermos, pstack); the repo also studies other harnesses for the comparison. All upstream copyright notices are consolidated in `design/reference/THIRD-PARTY-LICENSES.md` (there are no per-skill `NOTICE` files).

## See Also

- `design/2026-05-05-comparison.md` — 7-harness comparative analysis (Archon / ECC / GSD / gstack / OMC / superpowers / matt-pocock-skills). Explains why this plugin sits in "Layer C: in-harness skills" and the tradeoffs that implies.
- `design/reference/*.md` — per-harness deep dives + `THIRD-PARTY-LICENSES.md`.

# harness-flow

## Overview

> A cross-harness plugin that provides the same workflow in Claude Code, Codex, and OMP. Feature work flows through design → planning → TDD, with a final simplify and code-review pass, and durable-memory capture offered as an explicit next action. Bug fixes flow through root-cause investigation → regression test → minimal correction.

### Problems it solves

- Coding starts before the spec is agreed on, piling up code that's hard to redirect
- Implementation workflows accumulate repository-management ceremony unrelated to the code change
- Code review and cleanup get skipped or vary from person to person

### How it solves them

- Agrees the approach through dialogue before coding — a spec (then a plan) only when the work is large enough, with no forced spec gate
- Keeps `implement` focused on settled scope: TDD, a `deslop` pass, and a Conventional Commit per small checkable unit, then one `simplify` and one `code-review` over the whole change, full verification, and acceptance criteria at the end
- Suggests `llm-md-revise` as a separate next action after implementation

### Who it's for

- Users who want the agent in Claude Code, Codex, or OMP to not skip required steps
- Users who want TDD, verification, and a commit without coupling implementation to finalization

### Foundation

After comparing several Claude Code harnesses ([`design/2026-05-05-comparison.md`](design/2026-05-05-comparison.md)), this project adopted the simplicity-first [superpowers](https://github.com/obra/superpowers) as its foundation. On top of that foundation, it adds a small `implement` executor and an independent fresh-context pull request review.

- [Archon](design/reference/archon.md)
- [everything-claude-code](design/reference/everything-claude-code.md)
- [get-shit-done](design/reference/get-shit-done.md)
- [gstack](design/reference/gstack.md)
- [oh-my-claudecode](design/reference/oh-my-claudecode.md)
- [superpowers](design/reference/superpowers.md)
- [matt-pocock-skills](design/reference/matt-pocock-skills.md)

---

## Skill chain — the order work flows in

Routing applies the first matching rule. An approved plan or agreed small-change brief goes to `implement`, while an approved spec goes to `writing-plans`. Skill-only creation, editing, or verification takes priority over generic read-only analysis and goes directly to `writing-skills`. A bug, test failure, or unexpected behavior without a confirmed root cause goes to `systematic-debugging` first, even when the user requests an implementation plan; it proceeds to `writing-plans` or `implement` only after the root cause is confirmed. An explicit code review takes priority over generic read-only analysis and goes directly to the harness's built-in code review; a GitHub pull request named by number or URL goes to `review-pr` instead. This also covers a local check before opening a pull request, uncommitted changes included; the agent compares the change with the matching plan or spec itself, because the built-in review does not. Explicit specs go to `brainstorming`, non-bug implementation plans go to `writing-plans`, and other code work or codebase investigations go to `brainstorming`. General-knowledge questions stay outside the chain. Every chain skill is also independently invocable — preconditions are guards, not gates: invoked without its usual input, the skill recovers it (e.g. `writing-plans` asks the 1–2 settling questions first).

```mermaid
flowchart LR
    subgraph DESIGN [design]
        direction LR
        BS(["brainstorming"])
        SPEC[["spec artifact"]]
        WP(["writing-plans"])
        BS -- "large /<br/>ambiguous" --> SPEC --> WP
    end

    subgraph BUILD [build]
        direction LR
        IMPL(["implement"])
        TDD(["test-driven-development"])
        DESLOP(["deslop"])
        FINAL(["built-in simplify,<br/>then code-review"])
        IMPL --> TDD --> DESLOP -- "commit per unit" --> IMPL
        IMPL -- "after the last unit" --> FINAL
    end

    subgraph NEXT [suggested next action]
        direction LR
        LMR(["llm-md-revise"])
    end

    REQ(["user request"]) --> UHF(["using-harness-flow"])
    UHF -- "feature / refactor" --> BS
    UHF -- "codebase research /<br/>technical report" --> BS
    UHF -- "bug / test failure" --> SD(["systematic-debugging"])

    BS -- "read-only evidence report" --> REPORT(["report & stop"])
    BS -- "small / clear<br/>agreed brief" --> IMPL
    WP --> IMPL
    SD -- "confirmed + explicit<br/>plan request" --> WP
    SD -- "confirmed + no<br/>plan request" --> IMPL

    FINAL -. "Next" .-> LMR

    classDef entry fill:#eceff1,stroke:#607d8b,color:#263238
    classDef design fill:#e3f2fd,stroke:#64b5f6,color:#0d47a1
    classDef build fill:#e8f5e9,stroke:#81c784,color:#1b5e20
    classDef ship fill:#fff3e0,stroke:#ffb74d,color:#e65100
    classDef debug fill:#ffebee,stroke:#e57373,color:#b71c1c

    class REQ,UHF entry
    class BS,SPEC,WP design
    class TDD,IMPL,DESLOP,FINAL build
    class LMR ship
    class SD debug

    style DESIGN fill:none,stroke:#64b5f6,stroke-dasharray:4 4
    style BUILD fill:none,stroke:#81c784,stroke-dasharray:4 4
    style NEXT fill:none,stroke:#ffb74d,stroke-dasharray:4 4
```

1. **using-harness-flow** — injected at session start. Forces the agent to first ask "which skill applies here?"

2. **brainstorming** — agrees the approach through dialogue, then recommends an exit: small/clear → send an agreed brief directly to `implement`; large/ambiguous → save a spec, then write an approved plan before `implement`. For an explicit spec request, it stops after requesting spec review unless the user also requests follow-on work. Both code-changing exits converge on the same controller. Large-exit output: `docs/harness-flow/specs/YYYY-MM-DD-<topic>.md`.

3. **writing-plans** — decomposes an approved spec, an approved inline design, or a confirmed bug-fix brief with an explicit plan request into bite-sized, tracer-bullet TDD tasks (`### Task N` with Delivers / Touches / Blocked by / acceptance), preserving the human-approval gate. The plan header's `Source` contains the actual spec path, agreed decisions, or a durable summary of confirmed bug evidence and its correction; every source requirement maps to a task's `Delivers` or an acceptance criterion. Output: `docs/harness-flow/plans/YYYY-MM-DD-<feature>.md`.

4. **implement** — accepts an agreed brief, approved plan, or confirmed bug-fix brief as one settled input. It works in small checkable units: a plan task is one unit, and without a plan it splits the change itself. For each unit it implements the smallest in-scope change with TDD, runs `deslop`, and commits. After the last unit it runs the two final passes below, then the relevant full verification once, and checks every acceptance criterion.
   - 4-1. **test-driven-development** — sub-skill each implementer follows. Forces the order Red → confirm fail → Green → confirm pass → Refactor.
   - 4-2. **deslop** — removes AI-generated slop from the unit's uncommitted changes before each commit.
   - 4-3. **simplify** — the harness's built-in skill, run once over everything the work committed; its cleanups get their own commit.
   - 4-4. **code-review** — the harness's built-in skill, run once over the same range; confirmed defects are fixed and committed, and the other findings go into the report. A harness without these two built-ins does the same passes itself.
   - **Next: llm-md-revise** — proposes durable project-instruction updates for user approval.

> **Mechanical work is not a routing exception.** Keep `brainstorming` proportional
> — a behavior-preserving move or rename normally needs only a short agreed brief —
> then continue through `implement`. Use verification-only instead of Red→Green
> only after explicit user approval under TDD's ask-first exception.

### Output locations

Skills create artifacts inside the current checkout on demand:

```
docs/harness-flow/specs/YYYY-MM-DD-<topic>.md   # brainstorming large-exit output
docs/harness-flow/plans/YYYY-MM-DD-<feature>.md   # writing-plans output
```

## Architecture setup — explicit and opt-in

Invoke **`harness-flow:setup`** when a project needs a detailed architecture and
coding handbook. It is a standalone adoption workflow, not a new mandatory step
in the skill chain. See the [setup skill](skills/setup/SKILL.md), whose file list names every shared
reference file.

The setup entry is a workflow and retrieval guide: adoption owns delivery and
refresh rules, its file list selects the reference files, and the technical chapters
own the detailed contracts and examples. Read those chapters when directed;
the shorter entry does not replace the substantive handbook.
Technical chapters consolidate repeated rules by owner, and testing guidance
links to the runnable example's named checks instead of copying their fixtures.
Unique implementation and failure-path examples remain in their owning chapters.

The default Go profile is layer-first Clean/Hexagonal architecture with core
input/output ports and adapter-local mapping. Examples use Chi, Ent, PostgreSQL,
and Zerolog. Dependency versions are not architectural requirements. The handbook
addresses context propagation, multi-repository transactions, and safe public
errors alongside the chosen structure.

Adapters are partitioned by actual protocol, engine, vendor or format, including
single implementations. Persistence then separates read-only `provider`, write
`repository`, reusable `db` mechanics and DAO code; each concrete adapter's type
and constructor stay with its methods in its own file.
Application areas are packages with named owners in files: `usecase/catalog.go`
declares `CatalogUseCase`, `orchestration/analysis.go` declares `AnalysisOrchestrator`,
and reused I/O lives in named services such as `shared.AccountingService`.
Shared services receive dependencies once at construction, not on each operation.
Peer service calls remain forbidden; pure business rules remain in domain.

The Go coding rules ([types](skills/setup/references/go/types.md),
[naming and signatures](skills/setup/references/go/naming-and-signatures.md) and
[lint and format](skills/setup/references/go/lint-and-format.md))
define entity pointers and named plural pointer collections, value semantics for
small values, Command/Query inputs at five total boundary parameters including
context, explicit provider/repository/transaction dependency roles, Google-based Go naming and
blank lines between functions. Go setup plans pinned project-local
`golangci-lint` configuration and local/CI checks, without gofumpt or another
quality runner. Tool installation and config/CI changes require the approved
scope; handbook-only requests do not install anything. Built-in lint does not
automatically enforce every architectural, type or spacing rule.
Atomic operations use `WithinTransaction(ctx, func(txCtx context.Context) error)`
and call existing injected repositories/providers with `txCtx`. Persistence binds
those calls to one transaction without mutating shared adapters or passing a
repository bundle. Correct commit/rollback and context lifetime handling remain
required; independent atomic statements need no wrapper.

The handbook includes one complete example per pattern, domain/aggregate modeling,
transactions, the HTTP and error contracts, structured logging, naming and lint,
and behavioral verification. Each topic distinguishes baseline rules from
conditional mechanisms and unresolved project decisions. It does not prescribe
brokers, caches, microservices, or full DDD to every CRUD application.

The baseline is code that reads naturally from top to bottom, like a book.
Services tell the use-case story; domain values and collections own composed
rules, summaries, and matching; application inputs/results own normalization and
page shaping; DTOs and handwritten persistence mappers own representation work.
See [behavior ownership](skills/setup/references/go/behavior-ownership.md) for
the worked review example and direct checks. Shorter methods alone are not the
goal, and moving business policy into DTOs/DAOs is not a correction.

The default HTTP contract uses `transaction_id`, string `response_code`, `message`
and always-present `result`. The same execution ID connects responses and flat,
single-line JSON logs; the logger captures the real callsite automatically, while
callers supply safe additional fields. See the [wire contract](skills/setup/references/go/http-contract.md)
and [identity/logging rules](skills/setup/references/go/logging.md).
Refreshing this skill does not migrate an existing application's published API.

Setup inspects the target stack and existing conventions, then asks the user how
the guidance should be stored and loaded: **Claude Code native rules** under
`.claude/rules/`, or **a shared handbook with selected reader wiring**. The shared
mode asks which tools to connect: Claude Code, Codex, OMP, or several of them.
It does not infer those choices from the active session or silently pick
`docs/guidelines`. That path is a proposal only after shared-handbook mode is
selected and no accepted location exists.

Explicitly chosen modes and readers are reused rather than asked again.
Unresolved choices pause writing, not discovery. Existing handbook locations
are preserved unless the user approves a migration.

Guidance and examples are adapted semantically to the project. Native mode uses
common and path-scoped rules; shared mode keeps one handbook with thin approved
reader pointers. Existing authority, human edits, and accepted exceptions are
preserved. Meaningful architecture conflicts, missing business/provider
guarantees, and changes affecting a shared instruction entrypoint require
decisions, not invented defaults. Each selected reader's loading is verified
separately; writing a link alone is not activation.

The existing workflow skills remain unchanged. Setup proposes handbook-reading
requirements through the project's own canonical instruction surface, subject to
its approval policy. Without adoption, existing project standards still apply;
installing this library does not impose the Go layout. Markdown instructions are
not a mechanical import gate: projects needing hard enforcement must adopt an
appropriate checker/CI rule.

The [runnable Go example](skills/setup/examples/go/README.md) exercises a real
HTTP-to-SQL transaction with rollback/cancellation/concurrent-uniqueness cases.
It deliberately uses standard-library HTTP and SQLite as a self-contained
alternative; it does **not** validate Ent/PostgreSQL, production authorization,
broker delivery, or every recipe in the reference.

---

## Parallel track — bug fixing

**systematic-debugging** — separate entry point for bugs, test failures, or unexpected behavior. Diagnosis stays non-mutating and confirms root cause before Phase 4 sends a bug-fix brief to `writing-plans` when the user explicitly requested a plan, otherwise to `implement`. Implementation owns TDD and verification; an invalidated root-cause hypothesis returns with evidence before another fix is attempted.

---

## Hooks

Provides five Claude Code/Codex Node.js hooks (Node 18+) and an OMP-native ESM adapter for the same session bootstraps and pre-tool guards, all with no npm dependencies. Claude Code and Codex use `hooks/hooks.json`; OMP discovers its native adapter directly.

- **`session-start-harness.js`** — injects `using-harness-flow` on new session, resume, clear, and compaction.
- **`session-start-caveman.js`** — pre-activates `caveman` mode (token-efficient terse responses) on every session boundary. Disable mid-session with "stop caveman" / "normal mode", or for every session with `HARNESS_FLOW_CAVEMAN_OFF=1`.
- **`session-start-adhd.js`** — pre-activates `i-have-adhd` mode (output shaped for a reader with ADHD: next action first, numbered steps, restated state) on every session boundary. Disable mid-session with "stop adhd mode" / "normal mode", or for every session with `HARNESS_FLOW_ADHD_OFF=1`.
- **`pre-bash-commands.js`** — PreToolUse(Bash) destructive-action and cloud-CLI guard. Blocks: `--no-verify`, `rm -rf` of `/`/`~`/`$HOME`/`.`, pipe-to-shell (`curl|wget|fetch ... | sh|bash|...`), and `gcloud`/`aws` CLI calls (user authorization required).
- **`pre-secrets.js`** — blocks access to secret paths from Read/Edit/Write/MultiEdit/Bash and Codex `apply_patch`.
- **`hooks/pre/harness-flow.js`** — OMP native adapter that imports the existing guard matchers and runs the unchanged SessionStart scripts in child processes. Session bootstraps apply only to the main agent; pre-tool guards also protect subagent calls.

Claude Code/Codex blocking hooks emit `permissionDecision: "deny"` JSON to stdout and exit 0. OMP's native hook returns `{ block: true, reason }`. Each runtime therefore receives its native deny result and does not run the protected tool call.

The existing Claude Code/Codex hooks stay unchanged. OMP directly imports `matchDangerous` from `pre-bash-commands.js`, `matchFilePath` / `matchBashCommand` from `pre-secrets.js`, and `getPatch` from `lib/payload.js`. The adapter only connects native tool events to these helpers and translates blocking results; it has no separate secret matcher or input-syntax parser.

The original guard limitations remain unchanged: string-based matching does not expand Bash quoting or ANSI-C escapes, normalize Windows separators, or resolve wildcard expressions to secret paths. References using those forms, including ANSI-C NUL escapes, can evade detection.

On OMP, `session_start` and `session_switch` (`new`) inject the same `using-harness-flow`, `caveman`, and `i-have-adhd` skill content as the command hooks. A `resume` defers injection until `before_agent_start`, after OMP restores the session's message snapshot. `session_compact` restores all three after compaction. OMP `/clear` emits no lifecycle event, so the adapter detects its persisted `reset_boundary` and restores all three before the next agent turn. Resume and `/clear` injections remain pending until persisted, allowing abandoned prompts to retry. Ordinary prompts do not reactivate caveman or i-have-adhd after "stop caveman" / "stop adhd mode" / "normal mode"; a new session boundary does.

OMP uses the same secret rules and allowlist as the command hooks. Explicit references such as `.env` and `**/.env` are checked, while ordinary discovery such as `**/*.js`, `**/*.json`, and `src/**/*` is allowed.

The adapter checks the path fields supplied by OMP's `tool_call` event, including `path` / `paths` and structured edit move destinations. Edit and patch payloads use the command guard's existing token scan, so a secret reference in patch content can also block an otherwise safe edit. The adapter does not parse edit headers, split path-list strings, strip read selectors or queries, decode URIs, or resolve archive members. Encoded targets such as `local://%2Eenv`, selected paths such as `.aws/credentials:1-20`, delimited path lists, and quoted edit destinations can therefore evade detection. This intentionally favors a minimal port of the original guards over OMP-specific coverage; it is not a sandbox or a filter over every file returned by a broad search.

`HARNESS_FLOW_HOOKS_OFF=1` disables the command guards and all OMP-native handlers, including workflow bootstrapping. The Claude Code/Codex SessionStart scripts do not honor this variable.

`HARNESS_FLOW_CAVEMAN_OFF=1` stops only the caveman injection, on Claude Code, Codex, and OMP. The `using-harness-flow` bootstrap and the command guards stay active, and `/caveman` still works on request.

`HARNESS_FLOW_ADHD_OFF=1` stops only the `i-have-adhd` injection, on Claude Code, Codex, and OMP. The other bootstraps and the command guards stay active, and `/i-have-adhd` still works on request.

---

## Installation

Install separately for each harness you use.

### Codex

```bash
codex plugin marketplace add wonjinsin/harness-flow
```

After installing, review and trust the command hooks under `/hooks`. Enabling the plugin alone does not auto-trust the command hooks, and you must review them again whenever the hook contents change.

### OMP

```bash
omp plugin marketplace add wonjinsin/harness-flow
omp plugin install harness-flow@harness-flow
```

OMP discovers the skills and `hooks/pre/harness-flow.js`. Session bootstraps apply only to the main agent; review sub-agents receive their explicit task briefs. OMP does not load Claude/Codex `hooks/hooks.json`; its native adapter supplies session bootstraps and guards without modifying the five command hooks.

Marketplace installation fetches the repository's default branch. To test a branch before merging it, run `omp --plugin-dir "$PWD"` from that branch's checkout instead; this loads its native hooks without changing the installed plugin.

### Claude Code A) Git marketplace (recommended)

This repo exposes itself as a single-plugin marketplace via `.claude-plugin/marketplace.json`.

```
/plugin marketplace add wonjinsin/harness-flow
/plugin install harness-flow@harness-flow
```

Once installed, `hooks/hooks.json` is loaded automatically — all five hook scripts activate.

### B) Copy-paste mode — drop the repo into `.claude/`

Place the repo directly under `.claude/` instead of going through the plugin system.

In copy-paste mode, `$CLAUDE_PLUGIN_ROOT` is unset, so the bundled `hooks/hooks.json` is ignored. You have to register hooks in `settings.json` yourself. The session-start scripts derive the plugin root from their own location, so you don't need to set the environment variable.

**(B-1) Global — clone into `~/.claude/harness-flow/` (recommended)**

```bash
git clone https://github.com/wonjinsin/harness-flow.git ~/.claude/harness-flow
```

**(B-2) Project-local — `<project>/.claude/harness-flow/`**

```bash
git clone https://github.com/wonjinsin/harness-flow.git <project>/.claude/harness-flow
```

#### Required: register the hook in `settings.json`

Global (`~/.claude/settings.json`):

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup|resume|clear|compact",
        "hooks": [
          { "type": "command", "command": "$HOME/.claude/harness-flow/hooks/session-start-harness.js" },
          { "type": "command", "command": "$HOME/.claude/harness-flow/hooks/session-start-caveman.js" },
          { "type": "command", "command": "$HOME/.claude/harness-flow/hooks/session-start-adhd.js" }
        ]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          { "type": "command", "command": "$HOME/.claude/harness-flow/hooks/pre-bash-commands.js" }
        ]
      },
      {
        "matcher": "Read|Edit|Write|MultiEdit|Bash|apply_patch",
        "hooks": [
          { "type": "command", "command": "$HOME/.claude/harness-flow/hooks/pre-secrets.js" }
        ]
      }
    ]
  }
}
```

Project-local (`<project>/.claude/settings.json`) — use `$CLAUDE_PROJECT_DIR`, the project-root variable Claude Code injects into hook commands:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup|resume|clear|compact",
        "hooks": [
          { "type": "command", "command": "$CLAUDE_PROJECT_DIR/.claude/harness-flow/hooks/session-start-harness.js" },
          { "type": "command", "command": "$CLAUDE_PROJECT_DIR/.claude/harness-flow/hooks/session-start-caveman.js" },
          { "type": "command", "command": "$CLAUDE_PROJECT_DIR/.claude/harness-flow/hooks/session-start-adhd.js" }
        ]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          { "type": "command", "command": "$CLAUDE_PROJECT_DIR/.claude/harness-flow/hooks/pre-bash-commands.js" }
        ]
      },
      {
        "matcher": "Read|Edit|Write|MultiEdit|Bash|apply_patch",
        "hooks": [
          { "type": "command", "command": "$CLAUDE_PROJECT_DIR/.claude/harness-flow/hooks/pre-secrets.js" }
        ]
      }
    ]
  }
}
```

---

## Included commands

- **create-worktree** — creates `<branch-name>` in `.worktrees/`, using optional `--base <base-branch-name>` or the repository default

---

## Included skills

**Development process**

- **brainstorming** — Socratic design refinement, spec document generation
- **writing-plans** — task-level implementation plan generation
- **implement** — settled-work executor: inline TDD, deslop, and a Conventional Commit per small checkable unit, then the harness's built-in `simplify` and `code-review` over the whole change, full verification, and acceptance checking
- **deslop** — removes AI-generated slop (needless comments, abnormal defensive code, `any` casts, deep nesting) without changing behavior; run by `implement` before each commit or on request
- **pr-creator** — standalone GitHub pull request creation
- **setup** — explicit adoption or refresh of a detailed project-owned architecture handbook from the shared Go blueprint, with stack-specific examples, conditional production rules, and protected local exceptions

**Quality assurance**

- **test-driven-development** — enforces the Red-Green-Refactor cycle (includes testing-anti-patterns reference)
- **review-pr** — reviews a GitHub pull request named by number or URL with two fresh reviewers in parallel (spec: requirements, bugs, security, and tests; structure and project rules), merges their findings into one 🟢🟠🔴 comment with five rows (structure, spec, tests, work beyond the code such as docs and change records, attention), and posts it on the PR only on request

**Debugging**

- **systematic-debugging** — root-cause-first bug investigation (4 phases, supporting techniques: root-cause-tracing, defense-in-depth, condition-based-waiting)

**Working with several sessions (Claude Code only)**

- **chief-of-staff** — hands work to other Claude sessions with the `cos` program in this folder, which opens them in [herdr](https://herdr.dev) panes. `cos main` opens the session that sorts requests, with a status board beside it that shows whose turn each session is and brings pull request news to it. Needs herdr, `gh`, git, and Go to build: `make -C skills/chief-of-staff/process build`, then link `skills/chief-of-staff/process/bin/cos` into your PATH (a copy does not work)

**Meta**

- **using-harness-flow** — entry point for the skill system, injected at session start
- **writing-skills** — create, edit, and verify skills through evidence-based evaluations; revise owning rules in place, merge overlap and remove superseded sections instead of appending overrides. Skill-only work goes here directly, even with an approved spec, plan, or brief.
- **llm-md-revise** — filters session learnings into a user-approved batch for the repository's canonical project instructions
- **learn-from-pr** — reads the last week of pull request reviews with `gh`, turns comments that came up in two or more pull requests into at most five user-approved changes to the project instructions, and keeps lessons that are not a rule yet in `docs/pr-lessons/lessons.md`
- **caveman** — ultra-compressed "caveman" response mode for token efficiency (pre-activated via `session-start-caveman.js`)
- **i-have-adhd** — output shaped for a reader with ADHD: next action first, numbered steps, restated state, no tangents (pre-activated via `session-start-adhd.js`)

---

## Credits & Third-Party Licenses

Several skills in this repository are derived from MIT-licensed prior work. The original
copyright notices and the full license text are consolidated in
[`design/reference/THIRD-PARTY-LICENSES.md`](design/reference/THIRD-PARTY-LICENSES.md) (per-skill `NOTICE` files have been merged into this file).

- [obra/superpowers](https://github.com/obra/superpowers) (MIT, © 2025 Jesse Vincent) — base for `brainstorming`, `implement`, `systematic-debugging`, `test-driven-development`, `using-harness-flow`, `writing-plans`.
- [mattpocock/skills](https://github.com/mattpocock/skills) (MIT, © 2026 Matt Pocock) — `brainstorming` incorporates ideas from `grill-me`, and `writing-plans` from `to-tickets`.
- [JuliusBrussee/caveman](https://github.com/JuliusBrussee/caveman) (MIT, © 2026 Julius Brussee) — base for `caveman`.
- [ayghri/i-have-adhd](https://github.com/ayghri/i-have-adhd) (MIT, © 2026 Ayoub Ghriss) — `i-have-adhd` keeps the original body; only the frontmatter is adapted.
- [cursor/plugins](https://github.com/cursor/plugins) `cursor-team-kit` (MIT, © 2026 Cursor) — `deslop` keeps the original body; only the frontmatter is adapted.
- [cursor/plugins](https://github.com/cursor/plugins) `pstack` (MIT, © 2026 Lauren Tan) — `implement` uses its rule for ordering work as small checkable units, and `review-pr` takes its checklists and its rules for judging findings from the rubric and the lead judgment text of `interrogate`, shortened.
- [cursor/plugins](https://github.com/cursor/plugins) `thermos` (MIT, © 2026 Cursor) — the two reviewers of `review-pr` are based on `thermo-nuclear-review` and `thermo-nuclear-code-quality-review`, shortened.
- [jha0313/skills_repo](https://github.com/jha0313/skills_repo) `pr-review-lite` (MIT, © 2026 PR Review Lite contributors) — `review-pr` adapts its signal-style comment layout.

The `llm-md-revise` skill is original to this repository and is not derived from any upstream work.

---

## See Also

- `design/2026-05-05-comparison.md` — 7-harness comparative analysis (Archon / ECC / GSD / gstack / OMC / superpowers / matt-pocock-skills). Explains why this plugin sits at "Layer C: in-harness skills" and the tradeoffs that implies.
- `design/reference/*.md` — per-harness deep dives + `THIRD-PARTY-LICENSES.md`

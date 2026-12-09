# Wire readers, refresh and verify

## Reader wiring

Keep one canonical instruction surface and its existing thin imports; never create independently
authoritative `CLAUDE.md` and `AGENTS.md` copies. Follow the project's instruction-update and
approval policy, including `harness-flow:llm-md-revise` where established. Claude Code native
rules load directly and need no pointer. Shared mode wires each selected reader:

- Claude Code: the accepted `CLAUDE.md`, or a thin `.claude/rules/architecture.md` bridge; keep
  imports and scope narrower bridges with real `paths`.
- Codex: the accepted `AGENTS.md` chain, verified for the actual working directory.
- OMP: the canonical instructions it actually receives, commonly `AGENTS.md`; do not invent
  config paths or change global settings.
- Any other reader: verify its actual instruction mechanism before wiring it.

Reuse shared entrypoints. Disclose effects on unselected readers and get the applicable approval;
selecting readers is not access control. Leave unselected tool-specific files untouched. Each
pointer names the real handbook entrypoint and requires:

> Before planning, implementing or reviewing, read the project handbook entrypoint and
> task-selected files. Follow the adopted path map and conditional rules; carry them into plans,
> acceptance checks and independent review briefs. Surface conflicts instead of silently inventing
> another architecture.

Verify each selected reader through instruction diagnostics or actual read traces for planning,
direct implementation and review. For scoped bridges, check matching and nonmatching paths,
common rules before path triggers, and that the handbook itself is read, not only its link.
Supplied-text evaluation is not native loading evidence. An unavailable runtime stays
unverified, not active; finish the rest of the authoring. Markdown cannot block an invalid
import; hard boundaries need existing or approved architecture checks or CI.

## Refresh

Read the current index, files, examples and exceptions first. Compare shared changes with the
available history and tell local decisions and human edits apart. Propose narrow merged changes
that keep examples and exceptions unless the user picks replacements. Ask about real API,
architecture or policy conflicts, not unchanged prose. Verify changed examples and record only
changes actually adopted.

Without a previous snapshot, treat all current content as locally maintained; "generated" is not
permission to overwrite. Do not build a three-way merge, template engine or schema versioning. A
refresh alone authorizes no application refactor, framework replacement, regeneration, broad
formatting or deletion of user files.

## Validation

Exercise a representative slice and its negative path with the target's actual commands, and
check mappings, imports and links. Run a small real target-framework example for unfamiliar
semantics. With authorized Go tooling, validate the config with the selected binary: fixtures
accept four total parameters, reject five and accept the Command correction; confirm that local
and CI versions and configs agree. Warning counts are not behavior proof. Inspect typing, role
names, peer-call direction and function spacing where lint is silent.

Match each claim to its evidence. Domain tests do not prove database constraints; service mocks
do not prove rollback, isolation or driver cancellation; SQLite does not prove Ent or PostgreSQL;
a build does not prove authorization, isolation, recovery, shutdown or public HTTP behavior.

## Report

Resolve facts reachable through tools or files first. Name unavailable runtimes and the exact
guarantees they block, finish the independent files, and never mark unexecuted claims or full
activation verified. Report the entrypoint, adopted profile and deviations, checks actually run,
remaining decisions and reading-contract status. Planned tooling, an installed binary, executed
checks and active readers are distinct states. Setup ends here; application implementation,
review and project-memory revision are separate workflows.

## Related files

- [discover.md](discover.md): delivery mode and reader choice.
- [write.md](write.md): output locations and handbook shape.
- [lint-and-format.md](../go/lint-and-format.md): the golangci-lint settings these checks validate.
- [testing.md](../go/testing.md): test rules and commands.

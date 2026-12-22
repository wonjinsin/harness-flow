'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const ROOT = path.join(__dirname, '..', '..');
const read = (relativePath) => fs.readFileSync(path.join(ROOT, relativePath), 'utf8');

test('plugin exposes each skill name exactly once', () => {
  const names = [];
  const visit = (dir) => {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) visit(full);
      if (entry.isFile() && entry.name === 'SKILL.md') {
        const match = fs.readFileSync(full, 'utf8').match(/^name:\s*(.+)$/m);
        if (match) names.push({ name: match[1].trim(), full });
      }
    }
  };
  visit(path.join(ROOT, 'skills'));
  const duplicates = names.filter((item, index) =>
    names.findIndex((candidate) => candidate.name === item.name) !== index
  );
  assert.deepEqual(duplicates, []);
});

test('Codex SDD profile templates are removed', () => {
  const legacyProfileDir = ['codex', 'agents'].join('-');
  const profileDir = path.join(ROOT, 'skills/using-harness-flow/references', legacyProfileDir);
  assert.equal(fs.existsSync(profileDir), false);
});

test('entry skill uses harness-neutral wording, not Claude-specific tools', () => {
  const entry = read('skills/using-harness-flow/SKILL.md');
  assert.match(entry, /harness-neutral/i);
  assert.match(entry, /task tracking/i);
  assert.doesNotMatch(entry, /TodoWrite/);
});

test('caveman starts in lite mode', () => {
  const caveman = read('skills/caveman/SKILL.md');
  assert.match(
    caveman,
    /Supports intensity levels: lite \(default\), full, ultra/,
  );
  assert.match(caveman, /Default: \*\*lite\*\*/);
  assert.doesNotMatch(caveman, /full \(default\)/);
});

test('SessionStart covers Codex resume and Windows hook commands', () => {
  const hooks = read('hooks/hooks.json');
  assert.match(hooks, /startup\|resume\|clear\|compact/);
  assert.match(hooks, /commandWindows/);
});

test('every registered SessionStart hook is a directly executable script', () => {
  const { SessionStart } = JSON.parse(read('hooks/hooks.json')).hooks;
  const scripts = SessionStart.flatMap((group) => group.hooks)
    .map((hook) => hook.command.match(/hooks\/([\w-]+\.js)/)[1]);
  assert.deepEqual(scripts, [
    'session-start-harness.js',
    'session-start-caveman.js',
    'session-start-adhd.js',
  ]);
  for (const script of scripts) {
    assert.match(read(`hooks/${script}`), /^#!\/usr\/bin\/env node\n/, script);
    if (process.platform !== 'win32') {
      assert.ok(fs.statSync(path.join(ROOT, 'hooks', script)).mode & 0o111, `${script} is executable`);
    }
  }
});

test('planning hands approved work to implement without leaking review internals', () => {
  const plans = read('skills/writing-plans/SKILL.md');
  assert.doesNotMatch(plans, /review at each group boundary/i);
  assert.match(plans, /There is no\s+group-boundary reviewer/i);
  assert.match(plans, /After the user approves[\s\S]*settled plan[\s\S]*`implement`/i);
  assert.doesNotMatch(plans, /whole-branch|incremental review|reviewer-turn/i);
});

test('TDD deletion rule preserves pre-existing user code', () => {
  const tdd = read('skills/test-driven-development/SKILL.md');
  assert.match(tdd, /pre-existing user code/i);
  assert.match(tdd, /current TDD cycle/i);
});

test('TDD requires self-explanatory code with bounded comment exceptions', () => {
  const tdd = read('skills/test-driven-development/SKILL.md');
  const commentsPattern = /^## Comments\s+([\s\S]*?)(?=^## |(?![\s\S]))/m;
  const comments = (tdd.match(commentsPattern)?.[1] ?? '').replace(/\s+/g, ' ');
  const finalSection = '## Comments\n\nFinal section content.';
  const finalComments = finalSection.match(commentsPattern)?.[1] ?? '';
  const words = comments.trim().split(/\s+/).filter(Boolean).length;

  assert.equal(finalComments.trim(), 'Final section content.');
  assert.ok(
    words <= 120,
    `comment guidance is ${words} words; expected at most 120`,
  );
  assert.match(comments, /self-explanatory code/i);
  assert.match(comments, /names[\s\S]*types[\s\S]*structure[\s\S]*tests/i);
  assert.match(comments, /do not add[\s\S]*restate[\s\S]*narrate[\s\S]*work history/i);
  assert.match(
    comments,
    /verified rationale[\s\S]*invariant[\s\S]*constraint[\s\S]*trade-off[\s\S]*code cannot express/i,
  );
  assert.match(comments, /explain why, not what/i);
  assert.match(comments, /licenses[\s\S]*directives[\s\S]*API\s+documentation/i);
  assert.match(comments, /before finishing[\s\S]*changed scope/i);
  assert.match(
    comments,
    /ordinary prose-only[\s\S]*behavior[\s\S]*types[\s\S]*directives[\s\S]*generated documentation[\s\S]*licenses/i,
  );
  assert.match(comments, /ordinary prose-only[\s\S]*existing relevant checks/i);
  assert.match(comments, /no new failing behavior test/i);
  assert.match(comments, /exception excludes runtime instructions and executable examples/i);
});

test('implementation delegates comment work without duplicating TDD policy', () => {
  const implement = read('skills/implement/SKILL.md');
  assert.equal(fs.existsSync(path.join(ROOT, 'skills/test-driven-development/comment-policy.md')), false);
  assert.match(implement, /load `harness-flow:test-driven-development`/i);
  assert.doesNotMatch(
    implement,
    /comment.policy|audit comments|exception evidence|explanatory.comment/i,
  );
});

test('legacy worktree skill is removed from the runtime workflow', () => {
  const worktreePath = path.join(ROOT, 'skills/using-git-worktrees/SKILL.md');
  const plans = read('skills/writing-plans/SKILL.md');
  const agents = read('AGENTS.md');
  const readme = read('README.md');

  assert.equal(fs.existsSync(worktreePath), false);
  for (const activeSurface of [plans, agents, readme]) {
    assert.doesNotMatch(activeSurface, /using-git-worktrees/i);
  }
});

test('implementation tests each task and runs full verification last', () => {
  const plans = read('skills/writing-plans/SKILL.md');
  const implement = read('skills/implement/SKILL.md');

  assert.match(plans, /current checkout/i);
  assert.doesNotMatch(plans, /isolated workspace/i);
  assert.match(implement, /Red[^\n]*Green[^\n]*Refactor/i);
  assert.match(implement, /focused tests[\s\S]*formatting[\s\S]*typechecking[\s\S]*full test suite/i);
  assert.match(implement, /every acceptance criterion/i);
  assert.match(implement, /verification commands and results/i);
  assert.match(implement, /when blocked[\s\S]*do not list[\s\S]*Next/i);
  assert.doesNotMatch(
    implement,
    /commit SHA|BASE_SHA|TO_SHA|APPROVED_SHA|branch|worktree|finalization/i,
  );
});

test('implementation deslops and commits each checkable unit separately', () => {
  const implement = read('skills/implement/SKILL.md');
  const deslop = read('skills/deslop/SKILL.md');
  const licenses = read('design/reference/THIRD-PARTY-LICENSES.md');

  assert.match(
    implement.replace(/\s+/g, ' '),
    /Order work as small units that each end in a state you can check, and do not advance until the current one is green\./,
  );
  assert.match(implement, /ordered task is one unit[\s\S]*without ordered tasks[\s\S]*split the change/i);
  assert.match(
    implement,
    /`harness-flow:test-driven-development`[\s\S]*before every commit[\s\S]*load `harness-flow:deslop` again[\s\S]*uncommitted changes[\s\S]*Conventional Commit for the unit[\s\S]*after the last unit[\s\S]*full test suite once/i,
  );
  assert.match(deslop, /^description: Use when /m);
  assert.match(deslop, /Check the diff against main and remove AI-generated slop/);
  assert.match(licenses, /cursor-team-kit[^\n]*Copyright \(c\) 2026 Cursor/);
});

test('callers normalize settled work before handing it to implement', () => {
  const brainstorming = read('skills/brainstorming/SKILL.md');
  const debugging = read('skills/systematic-debugging/SKILL.md');
  const plans = read('skills/writing-plans/SKILL.md');
  const implement = read('skills/implement/SKILL.md');

  assert.match(brainstorming, /small[\s\S]*agreed brief[\s\S]*harness-flow:implement/i);
  assert.match(debugging, /confirmed fix[\s\S]*harness-flow:implement/i);
  assert.match(plans, /user approves[\s\S]*hand the settled plan to `implement`/i);
  assert.match(implement, /settled implementation input/i);
  assert.match(
    implement,
    /desired change[\s\S]*scope[\s\S]*acceptance criteria[\s\S]*optional ordered tasks/i,
  );
  assert.doesNotMatch(
    implement,
    /agreed small-change brief|approved implementation plan|confirmed bug-fix brief/i,
  );
});

test('spec and plan artifacts have concrete, non-overlapping routes', () => {
  const entry = read('skills/using-harness-flow/SKILL.md');
  const brainstorming = read('skills/brainstorming/SKILL.md');
  const plans = read('skills/writing-plans/SKILL.md');
  const implement = read('skills/implement/SKILL.md');
  const agents = read('AGENTS.md');
  const readme = read('README.md');

  assert.match(entry, /explicit spec request[\s\S]*brainstorming/i);
  assert.match(entry, /explicit implementation plan request[\s\S]*writing-plans/i);
  assert.match(entry, /approved spec[\s\S]*writing-plans/i);
  assert.match(entry, /approved plan[\s\S]*implement/i);
  assert.match(brainstorming, /approved spec[\s\S]*writing-plans[\s\S]*approved plan[\s\S]*implement/i);
  assert.match(brainstorming, /explicit spec request[\s\S]*save the spec[\s\S]*stop/i);
  assert.doesNotMatch(brainstorming, /Spec \(only for the large exit\)/i);
  assert.doesNotMatch(implement, /approved (?:implementation )?plan or spec/i);
  assert.match(implement, /settled implementation input/i);
  assert.match(implement, /desired change[\s\S]*scope and constraints[\s\S]*acceptance criteria/i);
  assert.match(plans, /Source:.*spec path.*Inline approved design/i);
  assert.match(plans, /durable summary[\s\S]*session boundary/i);
  assert.doesNotMatch(plans, /Agreed design in current conversation/i);
  assert.match(plans, /Constraints:.*or "none"/i);
  assert.match(plans, /every source requirement[\s\S]*maps to[\s\S]*task/i);
  assert.match(plans, /never invent[\s\S]*spec path/i);
  assert.doesNotMatch(plans, /^Spec:/m);
  for (const overview of [agents, readme]) {
    assert.doesNotMatch(overview, /approved plan\/spec/i);
  }
});

test('implementation simplifies, then reviews the whole change, before full verification', () => {
  const implement = read('skills/implement/SKILL.md');
  const lastUnit = implement.indexOf('After the last unit');
  const simplify = implement.indexOf('built-in `simplify`', lastUnit);
  const review = implement.indexOf('built-in `code-review`', lastUnit);
  const verification = implement.indexOf('full test suite once', lastUnit);
  const next = implement.indexOf('## Next');

  assert.notEqual(lastUnit, -1, 'final steps must exist');
  assert.ok(lastUnit < simplify, 'simplify must run after the last unit');
  assert.ok(simplify < review, 'review must follow simplify');
  assert.ok(review < verification, 'full verification must cover both passes');
  assert.match(implement, /since the commit before the first unit/i);
  assert.match(implement, /harness has no such built-in skill[\s\S]*yourself[\s\S]*report/i);
  assert.ok(implement.indexOf('harness-flow:llm-md-revise') > next, 'memory revision stays under Next');
  assert.match(implement, /separate next action/i);
  assert.doesNotMatch(implement, /always invoke|bounded review|correction review|review loop/i);
  assert.equal(fs.existsSync(path.join(ROOT, 'skills/implement/finish-reviewed-change.md')), false);
  assert.equal(fs.existsSync(path.join(ROOT, 'skills/implement/task-isolation.md')), false);
});

test('PR creation states compact outcome contracts instead of shell recipes', () => {
  const prCreator = read('skills/pr-creator/SKILL.md');

  assert.ok(prCreator.split(/\r?\n/).length <= 50);
  assert.doesNotMatch(prCreator, /git status --short|git branch --show-current/);
  assert.doesNotMatch(prCreator, /git rev-parse|git merge-base|git ls-remote/);
  assert.doesNotMatch(prCreator, /## Quick Reference|## Common Mistakes/);
  assert.match(prCreator, /uncommitted changes[\s\S]*stop[\s\S]*ask the user/i);
  assert.match(prCreator, /named branch[\s\S]*base branch/i);
  assert.match(prCreator, /actual diff[\s\S]*source of truth/i);
  assert.match(prCreator, /repository(?:'s)? PR template/i);
  assert.match(prCreator, /complete change set[\s\S]*PR[\s\S]*display/i);
  assert.match(prCreator, /multiple[\s\S]*templates[\s\S]*ask/i);
  assert.match(prCreator, /preserve[\s\S]*headings[\s\S]*order/i);
  assert.match(prCreator, /only[\s\S]*verification[\s\S]*run[\s\S]*observed/i);
  assert.match(prCreator, /normal,?\s*non-forced push/i);
  assert.match(prCreator, /publish[\s\S]*exact[\s\S]*publication snapshot/i);
  assert.match(
    prCreator,
    /remote branch (?:head|tip)[\s\S]*publication snapshot[\s\S]*before PR creation/i,
  );
  assert.match(prCreator, /working tree or\s*`HEAD` changes[\s\S]*stop/i);
  assert.match(prCreator, /PR[\s\S]*head[\s\S]*base[\s\S]*URL/i);
});

test('legacy finishing skill is removed from the runtime workflow', () => {
  const prCreator = read('skills/pr-creator/SKILL.md');
  const finishingPath = path.join(ROOT, 'skills/finishing-a-development-branch/SKILL.md');

  assert.equal(fs.existsSync(finishingPath), false);
  assert.doesNotMatch(prCreator, /finishing-a-development-branch/);
});

test('project memory follows the existing canonical instruction surface safely', () => {
  const memory = read('skills/llm-md-revise/SKILL.md');

  assert.match(memory, /existing canonical instruction surface/i);
  assert.match(memory, /if none exists[\s\S]*active harness[\s\S]*uncertain[\s\S]*ask/i);
  assert.match(memory, /thin import[\s\S]*real source file/i);
  assert.match(memory, /active harness\s+reliably loads/i);
  assert.match(memory, /never persist a secret|Secret \/ PII/i);
  assert.doesNotMatch(memory, /\.codex|\.claude\/projects|\.jsonl/);
});

test('mechanical changes stay on canonical routing', () => {
  const readme = read('README.md');
  const entry = read('skills/using-harness-flow/SKILL.md');
  const tdd = read('skills/test-driven-development/SKILL.md');

  assert.doesNotMatch(readme, /agent may skip `brainstorming` and TDD/i);
  assert.match(readme, /mechanical work is not a routing exception/i);
  assert.match(readme, /explicit user approval/i);
  assert.match(entry, /skip a skill's workflow only when the user explicitly tells you to/i);
  assert.match(tdd, /behavior-preserving[\s\S]*(?:move|rename)[\s\S]*ask first/i);
});

test('bug requests cannot auto-route through brainstorming', () => {
  const entry = read('skills/using-harness-flow/SKILL.md');
  const brainstorming = read('skills/brainstorming/SKILL.md');
  const description = brainstorming.match(/^description:\s*(.+)$/m)?.[1] ?? '';

  assert.doesNotMatch(description, /\bfix\b/i);
  assert.match(description, /bugs?[\s\S]*systematic-debugging/i);
  assert.match(entry, /Bug \/ test failure \/ unexpected behavior[\s\S]*systematic-debugging/i);
});

test('invalidated bug fixes return evidence to systematic debugging', () => {
  const implement = read('skills/implement/SKILL.md');

  assert.match(implement, /invalidated root-cause hypothesis[\s\S]*systematic-debugging/i);
  assert.doesNotMatch(implement, /revert|reset|rebase|amend/i);
});


test('project-memory candidates keep compact evidence and approval rules', () => {
  const memory = read('skills/llm-md-revise/SKILL.md');

  assert.doesNotMatch(memory, /claude-md-improver/i);
  assert.match(memory, /current session[\s\S]*branch diff/i);
  assert.match(memory, /code-derivable[\s\S]*one-off[\s\S]*duplicate/i);
  assert.match(memory, /ID \| durable reason \| target \| exact diff/i);
  assert.match(memory, /apply only[\s\S]*selected/i);
  assert.doesNotMatch(memory, /systematic-debugging`? Phase 4 verified/i);
});

test('project memory bounds root growth without implicit cleanup', () => {
  const memory = read('skills/llm-md-revise/SKILL.md');

  assert.match(memory, /resulting line count/i);
  assert.match(memory, /200 lines or fewer[\s\S]*root/i);
  assert.match(memory, /above 200 lines[\s\S]*new additions/i);
  assert.match(memory, /smallest coherent\s+existing block[\s\S]*separate approval/i);
  assert.match(memory, /reliable loading[\s\S]*priority/i);
  assert.match(memory, /never reorganize unrelated existing instructions/i);
});

test('all local skill descriptions use the trigger-only entry form', () => {
  const skillDirs = fs.readdirSync(path.join(ROOT, 'skills'), { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => entry.name)
    .filter((dir) => fs.existsSync(path.join(ROOT, 'skills', dir, 'SKILL.md')));
  for (const dir of skillDirs) {
    const skill = read(`skills/${dir}/SKILL.md`);
    assert.match(skill, /^description:\s*"?Use when\b/im, dir);
  }
});

test('caveman frontmatter contains triggers only', () => {
  const caveman = read('skills/caveman/SKILL.md');
  const frontmatter = caveman.match(/^---\n([\s\S]*?)\n---/)?.[1] ?? '';

  assert.match(frontmatter, /description:[\s\S]*Use when/i);
  assert.doesNotMatch(frontmatter, /Ultra-compressed|Cuts token usage|Supports intensity/i);
});

test('condition waiting accepts valid falsy generic values', () => {
  const waiting = read('skills/systematic-debugging/condition-based-waiting.md');

  assert.match(waiting, /result !== undefined/);
  assert.doesNotMatch(waiting, /if\s*\(result\)\s*return result/);
  assert.match(waiting, /0[\s\S]*empty string[\s\S]*false/i);
  assert.match(waiting, /waitFor\(\(\) => getResult\(\), 'result available'\)/);
  assert.match(waiting, /'DONE event'[\s\S]*'ready state'[\s\S]*'path exists'/);
});

test('post-review memory suggestion and canonical docs stay aligned', () => {
  const memory = read('skills/llm-md-revise/SKILL.md');
  const description = memory.match(/^description:\s*(.+)$/m)?.[1] ?? '';
  const agents = read('AGENTS.md');
  const readme = read('README.md');
  const claude = read('CLAUDE.md');
  const placementPath = path.join(ROOT, 'skills/llm-md-revise/references/placement-decision.md');
  const examplesPath = path.join(ROOT, 'skills/llm-md-revise/references/examples.md');

  assert.match(description, /^Use when the user chooses project-memory revision after a code review;/);
  assert.doesNotMatch(description, /^Use when a code review is complete;/);
  assert.match(memory, /after a completed code review[\s\S]*branch diff/i);
  assert.match(memory, /if no candidates remain[\s\S]*report[\s\S]*stop/i);
  assert.match(agents, /Next[^\n]*suggests `llm-md-revise`/i);
  assert.match(readme, /FINAL -. "Next" .-> LMR/);
  assert.doesNotMatch(memory, /before[^\n]*review range|approved edits enter the branch before review/i);
  assert.equal(claude.trim(), '@AGENTS.md');
  assert.ok(memory.split(/\r?\n/).length <= 80, 'llm-md-revise must stay at or below 80 lines');
  assert.equal(fs.existsSync(placementPath), false);
  assert.equal(fs.existsSync(examplesPath), false);
});

test('caveman lite keeps articles while stronger modes may drop them', () => {
  const caveman = read('skills/caveman/SKILL.md');

  assert.doesNotMatch(caveman, /Drop: articles/);
  assert.match(caveman, /lite[^\n]*Keep articles/i);
  assert.match(caveman, /full[^\n]*Drop articles/i);
  assert.match(caveman, /ultra[^\n]*Drop articles/i);
});

test('routing gives unconfirmed bugs priority over explicit plan requests', () => {
  const entry = read('skills/using-harness-flow/SKILL.md');
  const debugging = read('skills/systematic-debugging/SKILL.md');
  const plans = read('skills/writing-plans/SKILL.md');
  const agents = read('AGENTS.md');

  assert.match(entry, /first matching route/i);
  assert.match(
    entry,
    /unconfirmed bug[\s\S]*including an explicit implementation plan request[\s\S]*systematic-debugging/i,
  );
  assert.match(
    debugging,
    /explicitly requested an implementation plan[\s\S]*writing-plans/i,
  );
  assert.match(plans, /confirmed bug-fix brief/i);
  assert.match(
    agents,
    /Phase 4[\s\S]{0,260}explicit implementation plan[\s\S]{0,120}writing-plans[\s\S]{0,120}otherwise[\s\S]{0,80}implement/i,
  );
});


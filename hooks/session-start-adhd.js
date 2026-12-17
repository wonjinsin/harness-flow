#!/usr/bin/env node
'use strict';

// =============================================================================
// session-start-adhd.js — ADHD output mode bootloader
// =============================================================================
//
// WHEN: Fires on SessionStart events with matcher `startup|resume|clear|compact`.
//       This means: every fresh or resumed session, after `/clear`, and after context compaction.
//       Anytime the LLM context is "reset", this runs.
//
// WHAT: Reads skills/i-have-adhd/SKILL.md and emits it as `additionalContext`
//       wrapped in <EXTREMELY_IMPORTANT> tags. A compatible plugin runtime injects
//       this string into the LLM's context for the new session.
//
// WHY:  Output shaped for a reader with ADHD (next action first, numbered steps,
//       restated state) is desired as the default for every session. Injecting the
//       skill body at SessionStart guarantees the rules are present before any
//       response is generated. User can still disable mid-session ("stop adhd mode"
//       / "normal mode") per the skill's own persistence rules.
//
// FAIL-OPEN: If SKILL.md cannot be read, we still emit a fallback string and exit 0.
//            A SessionStart hook must NEVER block session creation.
//
// OFF SWITCH: HARNESS_FLOW_ADHD_OFF=1 injects an empty context instead. The JSON
//             is still emitted because the OMP adapter parses this script's stdout.
// =============================================================================

const fs = require('node:fs');
const path = require('node:path');

// CLAUDE_PLUGIN_ROOT is auto-injected by Claude Code's plugin runtime when this
// hook is registered via hooks/hooks.json. The __dirname fallback covers direct
// invocation (smoke tests, manual runs).
const pluginRoot = process.env.CLAUDE_PLUGIN_ROOT || path.resolve(__dirname, '..');
const skillFile = path.join(pluginRoot, 'skills', 'i-have-adhd', 'SKILL.md');

let skillContent;
try {
  skillContent = fs.readFileSync(skillFile, 'utf-8');
} catch (err) {
  // Fallback keeps the session alive even if the skill file is missing/unreadable.
  skillContent = 'Error reading i-have-adhd skill';
}

// The <EXTREMELY_IMPORTANT> wrapper signals to the LLM that this is a hard
// behavioral rule, not optional guidance. The skill body itself contains the
// output rules and the cases that override them.
const sessionContext =
  '<EXTREMELY_IMPORTANT>\n' +
  'You have ADHD mode pre-activated.\n\n' +
  "**Below is the full content of the 'i-have-adhd' skill — apply it to every response from this session start until explicitly disabled by the user (\"stop adhd mode\" / \"normal mode\"):**\n\n" +
  skillContent +
  '\n</EXTREMELY_IMPORTANT>';

// JSON.stringify handles all escaping (newlines, quotes, etc.) automatically.
const output = {
  hookSpecificOutput: {
    hookEventName: 'SessionStart',
    additionalContext: process.env.HARNESS_FLOW_ADHD_OFF === '1' ? '' : sessionContext,
  },
};

process.stdout.write(JSON.stringify(output, null, 2) + '\n');
process.exit(0);

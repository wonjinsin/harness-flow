'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { openWorkspace } = require('../../../../../skills/review-pr/scripts/adapter/out/filesystem/workspace');

function tempDir(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'review-pr-test-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

describe('workspace', () => {
  it('writes context files and is gone after remove', (t) => {
    const tmp = tempDir(t);
    const workspace = openWorkspace(tmp);
    workspace.write('diff.patch', 'diff text');
    assert.equal(fs.readFileSync(path.join(workspace.contextDir, 'diff.patch'), 'utf8'), 'diff text');
    assert.equal(workspace.baseDir, path.join(workspace.contextDir, 'base'));
    assert.equal(path.dirname(workspace.repoDir), path.dirname(workspace.contextDir));
    workspace.remove();
    assert.deepEqual(fs.readdirSync(tmp), []);
  });

  it('counts only regular files inside the tree, never paths that climb out', (t) => {
    const workspace = openWorkspace(tempDir(t));
    fs.mkdirSync(path.join(workspace.repoDir, 'src'), { recursive: true });
    fs.writeFileSync(path.join(workspace.repoDir, 'src', 'a.js'), '');
    fs.symlinkSync('a.js', path.join(workspace.repoDir, 'src', 'link.js'));
    fs.mkdirSync(workspace.baseDir);
    fs.writeFileSync(path.join(workspace.baseDir, 'REVIEW.md'), '');
    assert.equal(workspace.hasFile('src/a.js'), true);
    for (const file of ['src', 'src/link.js', 'src/../src/a.js', '../repo/src/a.js', '/etc/hosts', 'missing.js']) {
      assert.equal(workspace.hasFile(file), false, file);
    }
    assert.equal(workspace.hasDoc('REVIEW.md'), true);
    assert.equal(workspace.hasDoc('src/a.js'), false);
  });
});

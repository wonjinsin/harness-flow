'use strict';
// A throwaway directory for one review: the exported tree, the context files, and the base docs.
const fs = require('node:fs');
const path = require('node:path');

function isFileIn(dir, file) {
  if (file !== path.posix.normalize(file) || file.startsWith('../') || path.posix.isAbsolute(file)) return false;
  try {
    return fs.lstatSync(path.join(dir, file)).isFile();
  } catch {
    return false;
  }
}

function openWorkspace(tmpDir) {
  const root = fs.realpathSync(fs.mkdtempSync(path.join(tmpDir, 'review-pr-')));
  const repoDir = path.join(root, 'repo');
  const contextDir = path.join(root, 'context');
  const baseDir = path.join(contextDir, 'base');
  fs.mkdirSync(contextDir);
  return {
    repoDir,
    contextDir,
    baseDir,
    write: (name, text) => fs.writeFileSync(path.join(contextDir, name), text),
    hasFile: (file) => isFileIn(repoDir, file),
    hasDoc: (file) => isFileIn(baseDir, file),
    remove: () => fs.rmSync(root, { recursive: true, force: true }),
  };
}

module.exports = { openWorkspace };

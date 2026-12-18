'use strict';
// The caller's git checkout: fetches pull request commits, reads history, and exports trees as
// plain files for the reviewer.
const fs = require('node:fs');
const path = require('node:path');
const { fail } = require('../../../pkg/app-error');
const { runCommand, runChecked } = require('../command');

function findRepositoryRoot() {
  return runChecked('git', ['rev-parse', '--show-toplevel']).trim();
}

function remoteFor(listing, owner, repo) {
  const wanted = `${owner}/${repo}`.toLowerCase();
  for (const line of listing.split('\n')) {
    const [name, url = ''] = line.split(/\s+/);
    const slug = /github\.com[:/]([^/\s]+\/[^/\s]+?)(?:\.git)?\/?$/i.exec(url);
    if (slug && slug[1].toLowerCase() === wanted) return name;
  }
  return 'origin';
}

function removeSymlinks(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const target = path.join(dir, entry.name);
    if (entry.isSymbolicLink()) fs.unlinkSync(target);
    else if (entry.isDirectory()) removeSymlinks(target);
  }
}

function listFiles(dir, prefix = '') {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const file = prefix ? `${prefix}/${entry.name}` : entry.name;
    if (entry.isDirectory()) return listFiles(path.join(dir, entry.name), file);
    return entry.isFile() ? [file] : [];
  });
}

function createGitRepository({ root }) {
  const git = (args) => runChecked('git', args, { cwd: root });

  // Files only, no .git: the reviewer cannot reach the caller's checkout or follow links out.
  function snapshot(commit, dir, pathspecs = []) {
    const archive = `${dir}.tar`;
    git(['archive', '--format=tar', `--output=${archive}`, commit, ...(pathspecs.length ? ['--', ...pathspecs] : [])]);
    fs.mkdirSync(dir);
    runChecked('tar', ['-xf', archive, '-C', dir]);
    fs.unlinkSync(archive);
    removeSymlinks(dir);
  }

  return {
    fetchPullRequest(pr) {
      const remote = remoteFor(git(['remote', '-v']), pr.owner, pr.repo);
      git(['fetch', '--quiet', '--no-tags', remote, `refs/heads/${pr.baseRef}`]);
      const base = git(['rev-parse', '--verify', 'FETCH_HEAD^{commit}']).trim();
      git(['fetch', '--quiet', '--no-tags', remote, `refs/pull/${pr.number}/head`]);
      if (runCommand('git', ['cat-file', '-e', `${pr.head}^{commit}`], { cwd: root }).status !== 0) {
        throw fail('not_found', 'pr_head_missing',
          `PR head ${pr.head.slice(0, 7)} is not in remote "${remote}"; run from a checkout of ${pr.owner}/${pr.repo}`);
      }
      return { base };
    },

    resolveCommit(sha) {
      const result = runCommand('git', ['rev-parse', '--verify', '--quiet', `${sha}^{commit}`], { cwd: root });
      return result.status === 0 ? result.stdout.trim() : null;
    },

    isAncestor(ancestor, descendant) {
      const result = runCommand('git', ['merge-base', '--is-ancestor', ancestor, descendant], { cwd: root });
      if (result.status > 1) throw fail('internal', 'command_failed', `git merge-base failed: ${result.stderr.trim()}`);
      return result.status === 0;
    },

    mergeBase(base, head) {
      return git(['merge-base', base, head]).trim();
    },

    diff(range) {
      // quotePath off: the reviewer must see a non-ASCII path as it is in the checkout, so a finding there gets its link.
      return git(['-c', 'core.quotePath=false', 'diff', '--no-color', '--no-ext-diff', '--no-textconv', range.from, range.to]);
    },

    log(range) {
      return git(['log', '--no-color', '--reverse', '--format=commit %H%n%n%B', `${range.from}..${range.to}`]);
    },

    changedFiles(range) {
      return git(['diff', '--numstat', '-z', '--no-renames', range.from, range.to])
        .split('\0').filter(Boolean).map((record) => {
          const [added, deleted, ...rest] = record.split('\t');
          return { path: rest.join('\t'), added: Number(added) || 0, deleted: Number(deleted) || 0, binary: added === '-' };
        });
    },

    exportCommit(commit, dir) {
      snapshot(commit, dir);
    },

    // Rules come from the base branch tip, so the pull request cannot rewrite them.
    // git archive fails on a pathspec that matches nothing, hence the check first.
    exportDocs(commit, dir) {
      const names = git(['ls-tree', '-r', '-z', '--name-only', commit]).split('\0');
      if (names.some((name) => name.endsWith('.md'))) snapshot(commit, dir, ['*.md']);
      else fs.mkdirSync(dir);
      return listFiles(dir);
    },
  };
}

module.exports = { findRepositoryRoot, remoteFor, createGitRepository };

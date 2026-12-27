'use strict';

// The same subject and message limits apply locally and on GitHub.
const { readFileSync } = require('node:fs');
const { execFileSync } = require('node:child_process');
const git = (...args) => execFileSync('git', args, { encoding: 'utf8' });

function check(input) {
  const lines = input.replace(/\r/g, '').split('\n').filter(line => !line.startsWith('#'));
  const header = lines.shift();
  const pattern = /^(build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test)\([a-z0-9][a-z0-9./-]*\)!?: (\S.*)$/;
  const subject = pattern.exec(header)?.[2]?.replace(/ \[skip release\]$/, '');
  if (!subject || subject.length > 50 || header.length > 120 || /[.\s]$/.test(subject))
    throw new Error('Use type(scope): action with a lowercase scope and a subject of at most 50 characters.');
  if (lines[0]?.trim() || lines.some(line => line.length > 72 && !(line.length <= 100 && /^Co-authored-by: .+ <[^<>\s@]+@[^<>\s]+>$/i.test(line))))
    throw new Error('Separate the body with a blank line and wrap lines at 72 characters.');
}

function main() {
  const [mode, file] = process.argv.slice(2);
  if (mode === '--edit') return check(readFileSync(file, 'utf8'));
  if (mode === '--head') return check(git('show', '-s', '--format=%B', 'HEAD'));
  if (mode !== '--pr') throw new Error('Expected --edit, --head or --pr.');
  const { pull_request: pr } = JSON.parse(readFileSync(process.env.GITHUB_EVENT_PATH, 'utf8'));
  if (pr.user.type === 'Bot') return;
  check(pr.title);
  const base = pr.base.sha, head = pr.head.sha;
  if (![base, head].every(id => /^[0-9a-f]{40}$/.test(id)) || git('rev-parse', 'HEAD').trim() !== head)
    throw new Error('The checked out revision differs from this pull request.');
  for (const id of git('rev-list', '--no-merges', base + '..' + head).trim().split('\n').filter(Boolean))
    check(git('show', '-s', '--format=%B', id));
}

try { main(); } catch (err) { console.error(err.message); process.exitCode = 1; }

'use strict';

const { createHash } = require('node:crypto');
const { execFileSync } = require('node:child_process');
const { isAbsolute } = require('node:path');
const { git } = require('./git.cjs');

// Only explicit, public topic and version literals cross this boundary.
// A note is display material. It cannot act on a checkout or become a lesson.
function lookup(brain, version) {
  const snapshot = git(brain, 'rev-parse', '--verify', 'refs/heads/main^{commit}');
  function call(command, ...args) {
    return JSON.parse(
      execFileSync(
        process.execPath,
        ['scripts/brain.mjs', command, '--snapshot', snapshot, ...args, '--versions', version],
        {
          cwd: brain,
          encoding: 'utf8',
          timeout: 30000,
          maxBuffer: 1024 * 1024,
          env: { PATH: process.env.PATH, GIT_TERMINAL_PROMPT: '0', GIT_ALLOW_PROTOCOL: 'file' },
          stdio: ['ignore', 'pipe', 'pipe'],
        },
      ),
    );
  }
  const page = call('search', '--query', version.split('@')[0], '--kind', 'note', '--limit', '3');
  if (page.version !== 1 || page.snapshot !== snapshot) return;
  for (const match of page.results) {
    const file = match.path;
    if (
      typeof file !== 'string' ||
      !/^knowledge\/[\w./-]+\.md$/.test(file) ||
      file.split('/').includes('..')
    )
      continue;
    const note = call('read', '--path', file, '--current-status');
    const status = note.currentStatus;
    const target = status?.target;
    if (
      note.version !== 1 ||
      note.snapshot !== snapshot ||
      note.path !== file ||
      note.eligible === false ||
      status?.mainRevision !== snapshot ||
      status.outcome !== 'unchanged' ||
      target?.path !== file ||
      target.versionFit?.status !== 'matched' ||
      target.freshness?.status !== 'current' ||
      !target.applicability ||
      typeof note.text !== 'string'
    )
      continue;
    const digest = createHash('sha256').update(note.text).digest('hex');
    if (
      digest === match.contentSha256 &&
      digest === note.contentSha256 &&
      digest === target.contentSha256
    ) {
      if (git(brain, 'rev-parse', 'refs/heads/main') !== snapshot) return;
      return {
        version: 1,
        snapshot,
        path: file,
        contentSha256: digest,
        requested: version,
        applicability: target.applicability,
        versionFit: target.versionFit.status,
        freshness: target.freshness.status,
        status: status.outcome,
        text: note.text,
      };
    }
  }
}

if (require.main === module) {
  const [brain, version, ...extra] = process.argv.slice(2);
  if (
    !brain ||
    !isAbsolute(brain) ||
    extra.length ||
    !/^(go|react|typescript|tailwindcss)@\d{1,3}(?:\.\d{1,3}){0,2}$/.test(version)
  ) {
    console.error('Usage: node scripts/knowledge/standards.cjs ABSOLUTE_BRAIN_ROOT PACKAGE@VERSION');
    process.exitCode = 2;
  } else {
    let note;
    try {
      note = lookup(brain, version);
    } catch {
      /* No fallback to mutable or withdrawn guidance. */
    }
    if (note) console.log(JSON.stringify(note));
    else {
      console.error('No verified current standard available. Local Lore commands remain available.');
      process.exitCode = 1;
    }
  }
}

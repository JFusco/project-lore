'use strict';

const { execFileSync } = require('node:child_process');

// Work only with operator-selected local repositories. Do not inherit a
// calling hook's index or a personal URL rewrite, credential helper or filter.
function git(cwd, ...args) {
  return execFileSync(
    'git',
    ['--no-optional-locks', '-c', 'core.hooksPath=/dev/null', '-c', 'core.fsmonitor=false', ...args],
    {
      cwd,
      encoding: 'utf8',
      maxBuffer: 16 * 1024 * 1024,
      timeout: 60000,
      stdio: ['ignore', 'pipe', 'pipe'],
      env: {
        PATH: process.env.PATH,
        LC_ALL: 'C',
        GIT_ALLOW_PROTOCOL: 'file',
        GIT_CONFIG_GLOBAL: '/dev/null',
        GIT_CONFIG_NOSYSTEM: '1',
        GIT_TERMINAL_PROMPT: '0',
        GIT_NO_REPLACE_OBJECTS: '1',
      },
    },
  ).replace(/\n$/, '');
}

module.exports = { git };

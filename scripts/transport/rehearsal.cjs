'use strict';

// Private pipe to the disposable Go fixture. No operator registry, command
// line advice, checkout selector, model account or general hook endpoint.
const fs = require('node:fs');
const path = require('node:path');
const { createInterface } = require('node:readline');
const { probe } = require('./probe.cjs');
const { rehearsalReceipt } = require('./evidence.cjs');

async function main(arm) {
  const checkout = process.cwd();
  if (
    !['delivered', 'withheld', 'unrelated', 'missing'].includes(arm) ||
    !/^TestPriceRehearsal\d+$/.test(path.basename(path.dirname(checkout))) ||
    fs.readdirSync(checkout).sort().join() !== '.git,profile.txt,state.txt'
  ) throw Error();
  const lines = createInterface({ input: process.stdin });
  const it = lines[Symbol.asyncIterator]();
  async function exchange(message) {
    console.log(JSON.stringify(message));
    const { value, done } = await it.next();
    if (done || value.length > 512) throw Error();
    return JSON.parse(value);
  }
  const controller = new AbortController();
  process.once('SIGTERM', () => controller.abort());
  process.once('SIGINT', () => controller.abort());
  const mode = { delivered: 'first', withheld: 'withheld', unrelated: 'withheld', missing: 'missing' }[arm];
  const trial = {
    checkout,
    format: arm !== 'unrelated',
    prompt: arm === 'unrelated' ? 'Count the headings.' : 'Format 905 cents as a price in state.txt.',
    lookup: (prompt) => exchange({ prompt }),
    async result(price) {
      if (!/^[0-9]\.[0-9]{2}$/.test(price) || !(await exchange({ price })).saved) throw Error();
    },
  };
  try {
    const receipt = rehearsalReceipt(await probe('codex', mode, controller.signal, trial));
    if (!receipt) throw Error();
    console.log(JSON.stringify(receipt));
  } finally {
    lines.close();
  }
}

main(process.argv[2]).catch(() => {
  process.exitCode = 1;
  process.stdin.destroy();
});

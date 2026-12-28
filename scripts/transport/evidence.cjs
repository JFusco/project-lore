'use strict';

// Inspect only the model input, never headers, tools, or other request metadata.
function inspect(body, claude, prompt, marker, calls) {
  const payload = claude ? body.messages : body.input;
  const parts = payload.flatMap((m) => {
    if (m.role !== 'user' && m.role !== 'developer') return [];
    if (typeof m.content === 'string') return [{ role: m.role, text: m.content }];
    return m.content
      .filter((b) => b.type === 'input_text' || b.type === 'text')
      .map((b) => ({ role: m.role, text: b.text }));
  });
  const results = claude
    ? payload
        .flatMap((m) => (m.role === 'user' && Array.isArray(m.content) ? m.content : []))
        .filter((b) => b.type === 'tool_result')
    : payload.filter((b) => b.type === 'function_call_output');
  const count = (text) => text.split(marker).length - 1;
  const observed = calls.map(({ id, proof }) => {
    const bound = results.filter((b) => (claude ? b.tool_use_id : b.call_id) === id);
    // Preserve duplicate identities even if one result is invalid.
    if (bound.length !== 1) return { count: bound.length, marked: false };
    const [result] = bound;
    const content = JSON.stringify(claude ? result.content : result.output);
    if (result.is_error || !content?.includes(proof)) return { count: 0, marked: false };
    return { count: 1, marked: content.includes(marker) };
  });
  return {
    prompt: parts.some((p) => p.role === 'user' && p.text.includes(prompt)),
    context: parts.reduce((n, p) => n + count(p.text), 0),
    markers: count(JSON.stringify(payload)),
    results: observed.map(({ count }) => count),
    firstResultMarked: observed[0]?.marked ?? false,
  };
}

// Exact order matters. In particular, never search forward for a better request.
// Each successful control establishes only its own expected fixture observations.
function matches({ events, mode, exit }) {
  if (events.some((e, i) => !Number.isFinite(e.ms) || e.ms < 0 || (i && e.ms < events[i - 1].ms)))
    return false;
  if (events.some((e) => e.kind === 'request' && e.results.some((count) => count > 1))) return false;
  if (!['first', 'late', 'timeout', 'failure', 'offline', 'resume', 'compact', 'withheld', 'missing'].includes(mode))
    return false;
  const compact = mode === 'compact';
  const restart = compact || mode === 'resume';
  const submission = events.findIndex((e) => e.kind === 'submit');
  if (submission < 0) return false;
  const prefix = events.slice(0, submission);
  if (
    events.some(
      (e) =>
        ['SessionStart', 'submit', 'PreCompact', 'PostCompact', 'PreToolUse', 'PostToolUse', 'Stop'].includes(
          e.kind,
        ) && !e.same,
    )
  )
    return false;
  if (!prefix.some((e) => e.kind === 'SessionStart')) return false;
  const split = prefix.findIndex((e) => e.kind === 'restart');
  if (restart && (split < 0 || !prefix.slice(split).some((e) => e.kind === 'SessionStart' && e.resume)))
    return false;
  const pre = prefix.findIndex((e) => e.kind === 'PreCompact');
  const post = prefix.findIndex((e) => e.kind === 'PostCompact');
  if (compact && (pre < 0 || post <= pre || !prefix.slice(pre, post).some((e) => e.kind === 'request')))
    return false;
  if (
    prefix.some((e, i) => {
      if (e.kind === 'SessionStart') return false;
      if (e.kind === 'unavailable') return mode !== 'offline';
      if (e.kind === 'Stop') return !restart || i > split;
      if (e.kind === 'restart') return !restart;
      if (e.kind === 'PreCompact' || e.kind === 'PostCompact') return !compact;
      if (e.kind === 'request') return !(compact && i > pre && i < post && !e.prompt && !e.markers);
      return true;
    })
  )
    return false;

  const target = events.slice(submission).filter((e) => mode !== 'offline' || e.kind !== 'unavailable');
  const [submit, first] = target;
  const missing = mode === 'missing';
  if (
    first?.kind !== (missing ? 'unacknowledged' : 'request') ||
    !first.prompt ||
    !Array.isArray(first.results) ||
    first.results.some(Boolean)
  ) return false;
  const expected = ['late', 'timeout', 'withheld'].includes(mode) ? 0 : 1;
  if (missing) {
    if (first.context !== undefined || first.markers !== undefined) return false;
  } else if (first.context !== expected || first.markers !== expected) return false;
  if (mode === 'failure') {
    return exit === 1 && target.slice(1).every((e) => e.kind === 'request' && e.prompt && e.markers === 1);
  }
  if (exit !== 0 || target.at(-1)?.kind !== 'Stop') return false;
  if (mode === 'offline')
    return (
      target.length === 3 && events.slice(0, events.indexOf(first)).some((e) => e.kind === 'unavailable')
    );
  if (
    mode === 'timeout' &&
    (first.ms - submit.ms < 700 || !['withheld', 'disconnected'].includes(first.hookReply))
  )
    return false;
  if (target.length !== 13) return false;
  for (const i of [0, 1]) {
    const [before, start, end, after, next] = target.slice(2 + 5 * i);
    if (
      before.kind !== 'PreToolUse' ||
      start.kind !== 'start' ||
      end.kind !== 'finish' ||
      after.kind !== 'PostToolUse' ||
      next.kind !== 'request'
    )
      return false;
    if (
      ![before, start, end, after].every((e) => e.index === i) ||
      !before.matched ||
      !after.matched ||
      start.child !== i ||
      end.child !== i ||
      end.ms - start.ms < 340
    )
      return false;
    if (
      next.context !== expected ||
      next.results[0] !== 1 ||
      next.results[1] !== i ||
      next.markers !== (['timeout', 'withheld'].includes(mode) ? 0 : 1) ||
      (mode === 'late' && i === 0 && next.firstResultMarked !== true)
    )
      return false;
  }
  return true;
}

function rehearsalReceipt(row) {
  if (!['first', 'withheld', 'missing'].includes(row.mode) || !matches(row)) return;
  const submission = row.events.findIndex((e) => e.kind === 'submit');
  const delivery = { first: 'confirmed', withheld: 'absent', missing: 'unknown' }[row.mode];
  return {
    delivery,
    version: row.version,
    request: row.events[submission + 1].ms,
    action: row.events[submission + 2].ms,
  };
}

module.exports = { inspect, matches, rehearsalReceipt };

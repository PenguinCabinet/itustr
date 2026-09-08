import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import ts from 'typescript';
const source = readFileSync(new URL('../src/slotDates.ts', import.meta.url), 'utf8');
const output = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext } }).outputText;
const { slotDates } = await import(`data:text/javascript;base64,${Buffer.from(output).toString('base64')}`);

test('all-day dates use an exclusive end across months and leap years', () => {
  assert.equal(slotDates('2028-02-29', '', '', '', true).endDate, '2028-03-01');
  assert.throws(() => slotDates('2026-02-30', '', '', '', true));
});
test('overnight timed candidates preserve both dates and reject reversed intervals', () => {
  const slot = slotDates('2026-09-23', '23:00', '2026-09-24', '01:00', false);
  assert.equal(slot.kind, 31923);
  assert.equal(slot.end - slot.start, 7200);
  assert.throws(() => slotDates('2026-09-23', '23:00', '2026-09-23', '01:00', false));
  assert.throws(() => slotDates('2026-02-30', '19:00', '2026-03-01', '21:00', false));
});

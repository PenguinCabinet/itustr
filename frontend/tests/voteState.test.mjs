import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import ts from 'typescript';

const source = readFileSync(new URL('../src/voteState.ts', import.meta.url), 'utf8');
const output = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext } }).outputText;
const { mergeVote } = await import(`data:text/javascript;base64,${Buffer.from(output).toString('base64')}`);
const schedule = { pollId: 'poll', hostPubkey: 'host', targetPubkeys: ['guest'] };
const current = { pollId: 'poll', hostPubkey: 'host', pubkey: 'guest', createdAt: 200, eventId: 'b', answers: { slot: 'yes' } };

test('out-of-order delivery and duplicates never roll back an answer', () => {
  const votes = [current];
  assert.equal(mergeVote(schedule, votes, { ...current, createdAt: 100, answers: { slot: 'no' } }), votes);
  assert.equal(mergeVote(schedule, votes, { ...current }), votes);
  assert.equal(mergeVote(schedule, votes, { ...current, eventId: 'c' }), votes);
  assert.equal(mergeVote(schedule, votes, { ...current, eventId: 'a' })[0].eventId, 'a');
  assert.equal(mergeVote(schedule, votes, { ...current, createdAt: 201 })[0].createdAt, 201);
});

test('other schedules and uninvited identities cannot alter the table', () => {
  const votes = [current];
  for (const change of [{ pollId: 'other' }, { hostPubkey: 'impostor' }, { pubkey: 'impostor' }]) {
    assert.equal(mergeVote(schedule, votes, { ...current, ...change, createdAt: 300 }), votes);
  }
});

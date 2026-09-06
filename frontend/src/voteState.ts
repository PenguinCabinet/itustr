import type { models } from '../wailsjs/go/models';

// Same ordering as NIP-01/backend; arrival order must never roll back a vote.
export function mergeVote(schedule: models.Schedule, votes: models.ParticipantVote[], vote: models.ParticipantVote): models.ParticipantVote[] {
  if (vote.pollId !== schedule.pollId || vote.hostPubkey !== schedule.hostPubkey) return votes;
  if (schedule.targetPubkeys?.length && vote.pubkey !== schedule.hostPubkey && !schedule.targetPubkeys.includes(vote.pubkey)) return votes;
  const i = votes.findIndex((v) => v.pubkey === vote.pubkey);
  if (i < 0) return votes.length < 2000 ? [...votes, vote] : votes;
  const old = votes[i];
  if (vote.createdAt < old.createdAt || (vote.createdAt === old.createdAt && vote.eventId >= old.eventId)) return votes;
  const next = [...votes]; next[i] = vote; return next;
}

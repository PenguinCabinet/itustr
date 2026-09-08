import type { models } from '../wailsjs/go/models';

// Same ordering as NIP-01/backend; arrival order must never roll back a vote.
export function mergeVote(schedule: models.Schedule, votes: models.ParticipantVote[], vote: models.ParticipantVote): models.ParticipantVote[] {
  if (vote.pollId !== schedule.pollId || vote.hostPubkey !== schedule.hostPubkey) return votes;
  if (schedule.targetPubkeys?.length && vote.pubkey !== schedule.hostPubkey && !schedule.targetPubkeys.includes(vote.pubkey)) return votes;
  if (schedule.protocol === 'nip52') {
    const versions = Object.entries(vote.answerVersions || {});
    if (!versions.length || versions.some(([id, version]) => !schedule.slots.some(slot => slot.id === id && slot.eventId === version.referenceEventId))) return votes;
  }
  const i = votes.findIndex((v) => v.pubkey === vote.pubkey);
  if (i < 0) return votes.length < 2000 ? [...votes, vote] : votes;
  const old = votes[i];
  if (vote.answerVersions && Object.keys(vote.answerVersions).length) {
    const merged = { ...old, answers: { ...old.answers }, answerVersions: { ...old.answerVersions } } as models.ParticipantVote;
    let changed = false;
    for (const [id, version] of Object.entries(vote.answerVersions)) {
      const previous = merged.answerVersions[id];
      if (!previous || version.createdAt > previous.createdAt || (version.createdAt === previous.createdAt && version.eventId < previous.eventId)) {
        merged.answers[id] = vote.answers[id]; merged.answerVersions[id] = version; changed = true;
      }
    }
    if (!changed) return votes;
    if (vote.createdAt > old.createdAt || (vote.createdAt === old.createdAt && vote.eventId < old.eventId)) {
      merged.createdAt = vote.createdAt; merged.updatedAt = vote.updatedAt; merged.eventId = vote.eventId;
      merged.participantName = vote.participantName; merged.comment = vote.comment;
    }
    const next = [...votes]; next[i] = merged; return next;
  }
  if (vote.createdAt < old.createdAt || (vote.createdAt === old.createdAt && vote.eventId >= old.eventId)) return votes;
  const next = [...votes]; next[i] = vote; return next;
}

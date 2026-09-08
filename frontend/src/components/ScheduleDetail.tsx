import React, { useState, useEffect, useMemo } from 'react';
import {
  Calendar,
  Clock,
  MapPin,
  Users,
  Share2,
  RefreshCw,
  Crown,
  Check,
  Circle,
  Triangle,
  X,
  Send,
  MessageSquare,
  Sparkles,
  ArrowLeft,
  Copy,
} from 'lucide-react';
import confetti from 'canvas-confetti';
import { models } from '../../wailsjs/go/models';
import {
  GetSchedule,
  SubmitVote,
  SubscribeSchedule,
  UnsubscribeSchedule,
} from '../../wailsjs/go/main/App';
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime';
import { useToast } from '../context/ToastContext';
import { ShareModal } from './ShareModal';
import { mergeVote } from '../voteState';

interface ScheduleDetailProps {
  identifier: string;
  account: models.AccountInfo | null;
  relays: models.RelayInfo[];
  onBack: () => void;
}

export const ScheduleDetail: React.FC<ScheduleDetailProps> = ({
  identifier,
  account,
  relays,
  onBack,
}) => {
  const { showToast } = useToast();

  const [data, setData] = useState<models.ScheduleWithVotes | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [showShareModal, setShowShareModal] = useState(false);

  // Voting form state
  const [participantName, setParticipantName] = useState(account?.name || '');
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [comment, setComment] = useState('');
  const [submittingVote, setSubmittingVote] = useState(false);

  // Load schedule data
  const loadScheduleData = async (isManualRefresh = false) => {
    if (isManualRefresh) {
      setRefreshing(true);
    } else {
      setLoading(true);
    }

    try {
      const res = await GetSchedule(identifier);
      setData(res);

      // Pre-fill user's previous answer if available
      if (account?.pubkey && res.votes) {
        const myVote = res.votes.find((v) => v.pubkey === account.pubkey);
        if (myVote) {
          setAnswers({ ...myVote.answers });
          setComment(myVote.comment || '');
          if (myVote.participantName) {
            setParticipantName(myVote.participantName);
          }
        }
      }
    } catch (err: any) {
      console.error('Failed to load schedule:', err);
      showToast(`日程の取得に失敗しました: ${err?.message || err}`, 'error');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    loadScheduleData();
  }, [identifier]);

  // Subscribe to real-time votes
  useEffect(() => {
    if (!data?.schedule) return;

    const pollId = data.schedule.pollId;
    const hostPubkey = data.schedule.hostPubkey;
    const eventId = data.schedule.eventId;

    SubscribeSchedule(pollId, hostPubkey, eventId).catch((err) => showToast(`ライブ接続失敗: ${err}`, 'error'));

    const handleVoteEvent = (vote: models.ParticipantVote) => {


      setData((prev) => {
        if (!prev) return prev;
        const updatedVotes = mergeVote(prev.schedule, prev.votes, vote);
        if (updatedVotes === prev.votes) return prev;

        // Recalculate summaries
        const summaries = prev.schedule.slots.map((slot) => {
          let yesCount = 0;
          let maybeCount = 0;
          let noCount = 0;
          let score = 0;
          const voterNames: string[] = [];

          for (const v of updatedVotes) {
            const ans = v.answers?.[slot.id];
            if (ans === 'yes') {
              yesCount++;
              score += 2;
              voterNames.push(v.participantName);
            } else if (ans === 'maybe') {
              maybeCount++;
              score += 1;
              voterNames.push(`${v.participantName}(△)`);
            } else if (ans === 'no') {
              noCount++;
            }
          }

          return new models.SlotSummary({
            slotId: slot.id,
            yesCount,
            maybeCount,
            noCount,
            score,
            voterNames,
          });
        });

        let maxScore = -1;
        summaries.forEach((s) => {
          if (s.score > maxScore) maxScore = s.score;
        });

        const bestSlots =
          maxScore > 0
            ? summaries.filter((s) => s.score === maxScore).map((s) => s.slotId)
            : [];

        return new models.ScheduleWithVotes({
          syncWarning: prev.syncWarning,
          schedule: prev.schedule,
          votes: updatedVotes,
          summaries,
          bestSlots,
        });
      });
    };

    EventsOn('nostr:vote', handleVoteEvent);

    return () => {
      UnsubscribeSchedule(`${data.schedule.kind || 31923}:${hostPubkey}:${pollId}`);
      EventsOff('nostr:vote');
    };
  }, [data?.schedule?.eventId, data?.schedule?.slots.map(slot => slot.eventId).join(','), account?.pubkey]);

  // Batch Answer Shortcuts
  const setAllAnswers = (val: 'yes' | 'maybe' | 'no') => {
    if (!data?.schedule.slots) return;
    const newAnswers: Record<string, string> = {};
    data.schedule.slots.forEach((s) => {
      newAnswers[s.id] = val;
    });
    setAnswers(newAnswers);
  };

  const handleVoteChange = (slotId: string, value: 'yes' | 'maybe' | 'no') => {
    setAnswers((prev) => ({
      ...prev,
      [slotId]: value,
    }));
  };

  const handleVoteSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!data?.schedule) return;

    if (!participantName.trim()) {
      showToast('回答者のお名前を入力してください', 'error');
      return;
    }

    setSubmittingVote(true);
    try {
      const activeRelayUrls = data.schedule.relays;

      const req = new models.SubmitVoteRequest({
        pollId: data.schedule.pollId,
        hostPubkey: data.schedule.hostPubkey,
        pollEventId: data.schedule.eventId,
        participantName: participantName.trim(),
        answers: answers,
        comment: comment.trim(),
        relays: activeRelayUrls,
      });

      const res = await SubmitVote(req);

      // Trigger Confetti!
      try {
        confetti({
          particleCount: 80,
          spread: 60,
          origin: { y: 0.7 },
        });
      } catch (_) {}

      showToast(`${res.publishedRelays?.length || 0}/${activeRelayUrls.length}件のリレーが回答を受理しました`, 'success');

      // Update local state
      setData((prev) => {
        if (!prev) return prev;
        const updatedVotes = mergeVote(prev.schedule, prev.votes, res);
        if (updatedVotes === prev.votes) return prev;

        const summaries = prev.schedule.slots.map((slot) => {
          let yesCount = 0;
          let maybeCount = 0;
          let noCount = 0;
          let score = 0;
          const voterNames: string[] = [];

          for (const v of updatedVotes) {
            const ans = v.answers?.[slot.id];
            if (ans === 'yes') {
              yesCount++;
              score += 2;
              voterNames.push(v.participantName);
            } else if (ans === 'maybe') {
              maybeCount++;
              score += 1;
              voterNames.push(`${v.participantName}(△)`);
            } else if (ans === 'no') {
              noCount++;
            }
          }

          return new models.SlotSummary({
            slotId: slot.id,
            yesCount,
            maybeCount,
            noCount,
            score,
            voterNames,
          });
        });

        let maxScore = -1;
        summaries.forEach((s) => {
          if (s.score > maxScore) maxScore = s.score;
        });

        const bestSlots =
          maxScore > 0
            ? summaries.filter((s) => s.score === maxScore).map((s) => s.slotId)
            : [];

        return new models.ScheduleWithVotes({
          syncWarning: prev.syncWarning,
          schedule: prev.schedule,
          votes: updatedVotes,
          summaries,
          bestSlots,
        });
      });
    } catch (err: any) {
      console.error(err);
      showToast(`投票に失敗しました: ${err?.message || err}`, 'error');
    } finally {
      setSubmittingVote(false);
    }
  };

  // Best slot labels for hero card
  const bestSlotLabels = useMemo(() => {
    if (!data?.bestSlots || !data.schedule?.slots) return [];
    return data.bestSlots
      .map((id) => data.schedule.slots.find((s) => s.id === id)?.label)
      .filter(Boolean) as string[];
  }, [data]);

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '80px 20px' }}>
        <RefreshCw
          size={36}
          color="var(--primary)"
          style={{ animation: 'spin 1.5s linear infinite', marginBottom: 16 }}
        />
        <h3 style={{ fontSize: 18, color: 'var(--text-secondary)' }}>
          Nostrリレーから日程データを取得中...
        </h3>
        <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
          リレープールへクエリを送信しています
        </p>
      </div>
    );
  }

  if (!data || !data.schedule) {
    return (
      <div className="card" style={{ maxWidth: 600, margin: '40px auto', textAlign: 'center' }}>
        <h3 style={{ fontSize: 18, marginBottom: 12, color: 'var(--color-no)' }}>
          日程が見つかりませんでした
        </h3>
        <p style={{ fontSize: 14, color: 'var(--text-secondary)', marginBottom: 20 }}>
          指定されたID（{identifier}）の日程イベントがリレー上に存在しないか、接続に問題があります。
        </p>
        <div style={{ display: 'flex', justifyContent: 'center', gap: 12 }}>
          <button className="btn btn-outline" onClick={onBack}>
            <ArrowLeft size={16} /> 戻る
          </button>
          <button className="btn btn-primary" onClick={() => loadScheduleData(true)}>
            <RefreshCw size={16} /> 再試行
          </button>
        </div>
      </div>
    );
  }

  const { schedule, votes, summaries, bestSlots } = data;
  const isHost = account?.pubkey === schedule.hostPubkey;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      {/* Top Action & Navigation Bar */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: 12,
        }}
      >
        <button className="btn btn-outline btn-sm" onClick={onBack}>
          <ArrowLeft size={16} />
          <span>一覧に戻る</span>
        </button>

        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div className="live-indicator" style={{ marginRight: 8 }}>
            <span className="live-dot" />
            <span>LIVE 同期中</span>
          </div>

          <button
            className="btn btn-secondary btn-sm"
            onClick={() => loadScheduleData(true)}
            disabled={refreshing}
          >
            <RefreshCw
              size={14}
              style={{ animation: refreshing ? 'spin 1s linear infinite' : 'none' }}
            />
            <span>更新</span>
          </button>

          <button
            className="btn btn-primary btn-sm"
            onClick={() => setShowShareModal(true)}
          >
            <Share2 size={14} />
            <span>共有・IDコピー</span>
          </button>
        </div>
      </div>

      {/* Schedule Header Card */}
      <div className="card">
        <div
          style={{
            display: 'flex',
            alignItems: 'flex-start',
            justifyContent: 'space-between',
            flexWrap: 'wrap',
            gap: 16,
            marginBottom: 16,
          }}
        >
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 6 }}>
              <span className="badge badge-purple">
                {isHost ? '主催者 (Host)' : '参加者'}
              </span>
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                公開日時: {new Date(schedule.createdAt * 1000).toLocaleString('ja-JP')}
              </span>
            </div>
            <h1 style={{ fontSize: 24, margin: '0 0 8px 0', color: '#fff' }}>
              {schedule.title}
            </h1>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 13, color: 'var(--text-secondary)' }}>
              <span>主催: <strong>{schedule.hostName || 'Host'}</strong></span>
              <span className="mono" style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                ({schedule.hostNpub ? `${schedule.hostNpub.slice(0, 8)}...${schedule.hostNpub.slice(-4)}` : ''})
              </span>
            </div>
          </div>
        </div>

        {/* Details & Location */}
        {(schedule.description || schedule.location) && (
          <div
            style={{
              backgroundColor: 'var(--bg-input)',
              border: '1px solid var(--border-color)',
              borderRadius: 'var(--radius-md)',
              padding: 16,
              display: 'flex',
              flexDirection: 'column',
              gap: 10,
            }}
          >
            {schedule.location && (
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 13, color: '#6ee7b7' }}>
                <MapPin size={16} />
                <strong>場所・URL:</strong>
                <span>{schedule.location}</span>
              </div>
            )}
            {schedule.description && (
              <div style={{ fontSize: 14, color: 'var(--text-primary)', whiteSpace: 'pre-wrap', lineHeight: 1.6 }}>
                {schedule.description}
              </div>
            )}
          </div>
        )}

        {/* Stats Row */}
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
            gap: 12,
            marginTop: 20,
          }}
        >
          <div
            style={{
              backgroundColor: 'var(--bg-card-subtle)',
              border: '1px solid var(--border-color)',
              borderRadius: 'var(--radius-md)',
              padding: '12px 16px',
            }}
          >
            <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>回答者数</div>
            <div style={{ fontSize: 22, fontWeight: 800, color: 'var(--primary)', marginTop: 4 }}>
              {votes.length} 名
            </div>
          </div>

          <div
            style={{
              backgroundColor: 'var(--bg-card-subtle)',
              border: '1px solid var(--border-color)',
              borderRadius: 'var(--radius-md)',
              padding: '12px 16px',
            }}
          >
            <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>候補日時数</div>
            <div style={{ fontSize: 22, fontWeight: 800, color: 'var(--text-primary)', marginTop: 4 }}>
              {schedule.slots.length} 候補
            </div>
          </div>

          <div
            style={{
              backgroundColor: bestSlotLabels.length > 0 ? 'rgba(251, 191, 36, 0.08)' : 'var(--bg-card-subtle)',
              border: `1px solid ${bestSlotLabels.length > 0 ? 'rgba(251, 191, 36, 0.3)' : 'var(--border-color)'}`,
              borderRadius: 'var(--radius-md)',
              padding: '12px 16px',
            }}
          >
            <div style={{ fontSize: 12, color: 'var(--color-gold)', display: 'flex', alignItems: 'center', gap: 5 }}>
              <Crown size={14} /> 最多希望候補日時
            </div>
            <div
              style={{
                fontSize: 14,
                fontWeight: 700,
                color: bestSlotLabels.length > 0 ? '#fef08a' : 'var(--text-muted)',
                marginTop: 4,
              }}
            >
              {bestSlotLabels.length > 0 ? bestSlotLabels.join(' / ') : '回答集計待ち'}
            </div>
          </div>
        </div>
      </div>

      {data.syncWarning && <div role="status" className="card" style={{ color: '#fbbf24' }}>{data.syncWarning}</div>}
      {/* The Matrix Table (調整表) */}
      <div className="card">
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            marginBottom: 16,
            flexWrap: 'wrap',
            gap: 8,
          }}
        >
          <h2 style={{ fontSize: 18, display: 'flex', alignItems: 'center', gap: 8, margin: 0 }}>
            <Calendar size={20} color="var(--primary)" />
            日程調整表 (回答状況)
          </h2>
          <div style={{ fontSize: 12, color: 'var(--text-secondary)' }}>
            〇 = 2点 / △ = 1点 / × = 0点
          </div>
        </div>

        <div className="matrix-container">
          <table className="matrix-table">
            <thead>
              <tr>
                <th style={{ width: 160, textAlign: 'left', position: 'sticky', left: 0, zIndex: 2, background: '#0e1526' }}>
                  参加者 ({votes.length}名)
                </th>
                {schedule.slots.map((slot) => {
                  const isBest = bestSlots.includes(slot.id);
                  return (
                    <th
                      key={slot.id}
                      className={`slot-header ${isBest ? 'best-slot-header' : ''}`}
                    >
                      {isBest && (
                        <div style={{ color: 'var(--color-gold)', fontSize: 11, display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 4, marginBottom: 4 }}>
                          <Crown size={12} /> 最多希望
                        </div>
                      )}
                      <div>{slot.label}</div>
                      {slot.description && (
                        <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>
                          {slot.description}
                        </div>
                      )}
                    </th>
                  );
                })}
                <th style={{ minWidth: 160, textAlign: 'left' }}>コメント</th>
              </tr>
            </thead>
            <tbody>
              {/* Participant Rows */}
              {votes.length === 0 ? (
                <tr>
                  <td
                    colSpan={schedule.slots.length + 2}
                    style={{ padding: '40px 20px', color: 'var(--text-muted)', textAlign: 'center' }}
                  >
                    まだ回答がありません。下のフォームから最初の回答を送信しましょう！
                  </td>
                </tr>
              ) : (
                votes.map((vote) => {
                  const isMyRow = account?.pubkey === vote.pubkey;
                  return (
                    <tr key={vote.pubkey} className={isMyRow ? 'my-vote-row' : ''}>
                      <td
                        style={{
                          textAlign: 'left',
                          position: 'sticky',
                          left: 0,
                          backgroundColor: isMyRow ? '#151d33' : '#131b2e',
                          zIndex: 1,
                        }}
                      >
                        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                          <div
                            style={{
                              width: 26,
                              height: 26,
                              borderRadius: '50%',
                              backgroundColor: isMyRow ? 'var(--primary)' : '#27354f',
                              display: 'flex',
                              alignItems: 'center',
                              justifyContent: 'center',
                              fontSize: 11,
                              fontWeight: 700,
                              color: '#fff',
                            }}
                          >
                            {(vote.participantName || 'N').charAt(0).toUpperCase()}
                          </div>
                          <div>
                            <div style={{ fontSize: 13, fontWeight: 700 }}>
                              {vote.participantName}
                              {isMyRow && <span className="badge badge-purple" style={{ marginLeft: 6, fontSize: 10, padding: '1px 5px' }}>自分</span>}
                            </div>
                            <div className="mono" style={{ fontSize: 10, color: 'var(--text-muted)' }}>
                              <span style={{ overflowWrap: 'anywhere', display: 'block', maxWidth: 220 }}>{vote.npub}</span>
                              <button type="button" className="btn btn-sm" onClick={() => navigator.clipboard.writeText(vote.npub)}>公開鍵をコピー</button>
                              {schedule.targetPubkeys?.includes(vote.pubkey) && <span>招待鍵と一致</span>}
                            </div>
                          </div>
                        </div>
                      </td>

                      {/* Slot Answers */}
                      {schedule.slots.map((slot) => {
                        const ans = vote.answers?.[slot.id];
                        return (
                          <td key={slot.id}>
                            {ans === 'yes' && (
                              <span className="badge badge-yes" title="参加可能">
                                <Circle size={12} strokeWidth={3} /> 〇
                              </span>
                            )}
                            {ans === 'maybe' && (
                              <span className="badge badge-maybe" title="条件付き・未定">
                                <Triangle size={12} strokeWidth={3} /> △
                              </span>
                            )}
                            {ans === 'no' && (
                              <span className="badge badge-no" title="参加不可">
                                <X size={12} strokeWidth={3} /> ×
                              </span>
                            )}
                            {!ans && <span style={{ color: 'var(--text-muted)' }}>-</span>}
                          </td>
                        );
                      })}

                      {/* Comment */}
                      <td style={{ textAlign: 'left', fontSize: 13, color: 'var(--text-secondary)' }}>
                        {data.schedule.protocol === 'nip52' ? Object.entries(vote.answerVersions || {}).filter(([, v]) => v.comment).map(([id, v]) => <div key={id}><small>{schedule.slots.find((slot) => slot.id === id)?.label}</small><br />{v.comment}</div>) : vote.comment || '-'}
                      </td>
                    </tr>
                  );
                })
              )}

              {/* Total Aggregation Row */}
              {summaries && summaries.length > 0 && (
                <tr className="total-row">
                  <td style={{ textAlign: 'left', position: 'sticky', left: 0, backgroundColor: '#0b1120', zIndex: 1 }}>
                    集計結果
                  </td>
                  {schedule.slots.map((slot) => {
                    const summary = summaries.find((s) => s.slotId === slot.id);
                    const isBest = bestSlots.includes(slot.id);
                    return (
                      <td key={slot.id} style={{ backgroundColor: isBest ? 'rgba(251, 191, 36, 0.08)' : undefined }}>
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4, alignItems: 'center' }}>
                          {isBest && (
                            <span className="badge badge-best" style={{ fontSize: 10, padding: '1px 6px' }}>
                              ★ 最多
                            </span>
                          )}
                          <div style={{ display: 'flex', gap: 8, fontSize: 12 }}>
                            <span style={{ color: '#34d399', fontWeight: 700 }}>
                              〇 {summary?.yesCount || 0}
                            </span>
                            <span style={{ color: '#fbbf24', fontWeight: 700 }}>
                              △ {summary?.maybeCount || 0}
                            </span>
                            <span style={{ color: '#f87171', fontWeight: 700 }}>
                              × {summary?.noCount || 0}
                            </span>
                          </div>
                          <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                            スコア: <strong>{summary?.score || 0}点</strong>
                          </div>
                        </div>
                      </td>
                    );
                  })}
                  <td style={{ textAlign: 'left', color: 'var(--text-muted)', fontSize: 12 }}>
                    {votes.length}件の回答
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      <div className="card" style={{ overflowWrap: 'anywhere' }}>
        <p>{schedule.protocol === 'nip52' ? 'NIP-52 カレンダー / RSVP' : schedule.encrypted ? '暗号化招待制（itustr独自拡張）' : '旧形式の日程（既存の回答に対応）'}</p>
        <strong>{schedule.encrypted ? '招待制：本文と回答を暗号化' : '公開：本文と回答は誰でも閲覧可能'}</strong>
        <p>主催者の公開鍵：{schedule.hostNpub}</p>
        <button type="button" className="btn btn-secondary" onClick={() => navigator.clipboard.writeText(schedule.hostNpub)}>主催者の公開鍵をコピー</button>
        <p>署名は鍵の所有を証明します。表示名は自己申告です。知っている本人の公開鍵と照合してください。</p>
        {!schedule.encrypted && schedule.targetPubkeys?.length > 0 && <p>旧形式の日程です。招待者の回答だけを集計しますが、本文と回答は暗号化されません。機密情報には新しい招待制日程を作成してください。</p>}
      </div>
      {/* Response / Voting Form */}
      <div className="card" style={{ border: '1px solid rgba(139, 92, 246, 0.4)' }}>
        <h2 style={{ fontSize: 18, display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
          <Sparkles size={20} color="var(--primary)" />
          {votes.some((v) => v.pubkey === account?.pubkey) ? '回答内容を更新する' : '日程の可否を回答する'}
        </h2>

        <form onSubmit={handleVoteSubmit}>
          {/* Participant Nickname */}
          <div className="form-group" style={{ maxWidth: 360 }}>
            <label className="form-label">
              お名前 / ニックネーム <span className="required">*</span>
            </label>
            <input
              type="text"
              required
              placeholder="例: アリス"
              value={participantName}
              onChange={(e) => setParticipantName(e.target.value)}
              className="input-field"
            />
          </div>

          {/* Quick Batch Actions */}
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              marginBottom: 12,
              flexWrap: 'wrap',
              gap: 8,
            }}
          >
            <label className="form-label" style={{ margin: 0 }}>
              各候補日時の可否を選択:
            </label>
            <div style={{ display: 'flex', gap: 6 }}>
              <button
                type="button"
                className="btn btn-sm btn-secondary"
                onClick={() => setAllAnswers('yes')}
              >
                すべて 〇 にする
              </button>
              <button
                type="button"
                className="btn btn-sm btn-secondary"
                onClick={() => setAllAnswers('maybe')}
              >
                すべて △ にする
              </button>
              <button
                type="button"
                className="btn btn-sm btn-secondary"
                onClick={() => setAllAnswers('no')}
              >
                すべて × にする
              </button>
            </div>
          </div>

          {/* Slot Answer Radio Buttons */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginBottom: 20 }}>
            {schedule.slots.map((slot) => {
              const selectedAns = answers[slot.id];
              return (
                <div
                  key={slot.id}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    flexWrap: 'wrap',
                    gap: 12,
                    padding: '12px 16px',
                    backgroundColor: 'var(--bg-card-subtle)',
                    border: '1px solid var(--border-color)',
                    borderRadius: 'var(--radius-md)',
                  }}
                >
                  <div>
                    <div style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-primary)' }}>
                      {slot.label}
                    </div>
                    {slot.description && (
                      <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                        {slot.description}
                      </div>
                    )}
                  </div>

                  {/* 〇, △, × Choice Buttons */}
                  <div style={{ display: 'flex', gap: 8 }}>
                    <button
                      type="button"
                      onClick={() => handleVoteChange(slot.id, 'yes')}
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 6,
                        padding: '8px 16px',
                        borderRadius: 'var(--radius-md)',
                        fontSize: 13,
                        fontWeight: 700,
                        cursor: 'pointer',
                        transition: 'all 0.2s ease',
                        border: `1px solid ${
                          selectedAns === 'yes' ? 'var(--color-yes)' : 'var(--border-color)'
                        }`,
                        backgroundColor:
                          selectedAns === 'yes' ? 'var(--color-yes-bg)' : 'var(--bg-input)',
                        color: selectedAns === 'yes' ? '#34d399' : 'var(--text-secondary)',
                      }}
                    >
                      <Circle size={14} strokeWidth={selectedAns === 'yes' ? 3 : 2} />
                      <span>〇 参加可</span>
                    </button>

                    <button
                      type="button"
                      onClick={() => handleVoteChange(slot.id, 'maybe')}
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 6,
                        padding: '8px 16px',
                        borderRadius: 'var(--radius-md)',
                        fontSize: 13,
                        fontWeight: 700,
                        cursor: 'pointer',
                        transition: 'all 0.2s ease',
                        border: `1px solid ${
                          selectedAns === 'maybe' ? 'var(--color-maybe)' : 'var(--border-color)'
                        }`,
                        backgroundColor:
                          selectedAns === 'maybe' ? 'var(--color-maybe-bg)' : 'var(--bg-input)',
                        color: selectedAns === 'maybe' ? '#fbbf24' : 'var(--text-secondary)',
                      }}
                    >
                      <Triangle size={14} strokeWidth={selectedAns === 'maybe' ? 3 : 2} />
                      <span>△ 未定/条件付</span>
                    </button>

                    <button
                      type="button"
                      onClick={() => handleVoteChange(slot.id, 'no')}
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 6,
                        padding: '8px 16px',
                        borderRadius: 'var(--radius-md)',
                        fontSize: 13,
                        fontWeight: 700,
                        cursor: 'pointer',
                        transition: 'all 0.2s ease',
                        border: `1px solid ${
                          selectedAns === 'no' ? 'var(--color-no)' : 'var(--border-color)'
                        }`,
                        backgroundColor:
                          selectedAns === 'no' ? 'var(--color-no-bg)' : 'var(--bg-input)',
                        color: selectedAns === 'no' ? '#f87171' : 'var(--text-secondary)',
                      }}
                    >
                      <X size={14} strokeWidth={selectedAns === 'no' ? 3 : 2} />
                      <span>× 参加不可</span>
                    </button>
                  </div>
                </div>
              );
            })}
          </div>

          {/* Comment */}
          <div className="form-group">
            <label className="form-label">
              <MessageSquare size={15} /> コメント・希望時間帯 (任意)
            </label>
            <input
              type="text"
              placeholder="例: 19:30からなら参加可能です / オンライン参加希望"
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              className="input-field"
            />
          </div>

          {/* Submit Vote Button */}
          <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 16 }}>
            <button
              type="submit"
              disabled={submittingVote || (!!schedule.targetPubkeys?.length && schedule.hostPubkey !== account?.pubkey && !schedule.targetPubkeys.includes(account?.pubkey || ""))}
              className="btn btn-primary btn-lg"
              style={{ minWidth: 240 }}
            >
              {submittingVote ? (
                <span>署名 & ブロードキャスト中...</span>
              ) : (
                <>
                  <Send size={18} />
                  <span>回答を送信 (Nostrでブロードキャスト)</span>
                </>
              )}
            </button>
          </div>
        </form>
      </div>

      {/* Share Modal */}
      {showShareModal && (
        <ShareModal
          schedule={schedule}
          onClose={() => setShowShareModal(false)}
        />
      )}
    </div>
  );
};

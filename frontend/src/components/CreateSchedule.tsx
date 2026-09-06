import React, { useState } from 'react';
import {
  Calendar,
  Plus,
  Trash2,
  Clock,
  MapPin,
  FileText,
  Users,
  Radio,
  Send,
  Sparkles,
  ArrowUp,
  ArrowDown,
  Info,
} from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import { CreateSchedule } from '../../wailsjs/go/main/App';
import { useToast } from '../context/ToastContext';

interface CreateScheduleProps {
  relays: models.RelayInfo[];
  account: models.AccountInfo | null;
  onCreated: (schedule: models.Schedule) => void;
}

export const CreateScheduleView: React.FC<CreateScheduleProps> = ({
  relays,
  account,
  onCreated,
}) => {
  const { showToast } = useToast();

  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [location, setLocation] = useState('');
  const [slots, setSlots] = useState<models.CandidateSlot[]>([
    { id: 'opt_1', label: getFormattedDateOffset(1, '19:00〜21:00'), description: '' },
    { id: 'opt_2', label: getFormattedDateOffset(2, '19:00〜21:00'), description: '' },
    { id: 'opt_3', label: getFormattedDateOffset(3, '20:00〜22:00'), description: '' },
  ]);

  // Slot manual input helper
  const [customDate, setCustomDate] = useState(getISODateOffset(1));
  const [startTime, setStartTime] = useState('19:00');
  const [endTime, setEndTime] = useState('21:00');
  const [isAllDay, setIsAllDay] = useState(false);
  const [customSlotNote, setCustomSlotNote] = useState('');

  // Target Pubkeys
  const [isTargeted, setIsTargeted] = useState(false);
  const [targetPubkeysText, setTargetPubkeysText] = useState('');

  // Selected relays
  const [selectedRelays, setSelectedRelays] = useState<string[]>(
    relays.filter((r) => r.enabled).map((r) => r.url)
  );

  const [loading, setLoading] = useState(false);

  // Quick preset adder
  const addPresetSlot = (daysOffset: number, timeStr: string) => {
    const label = getFormattedDateOffset(daysOffset, timeStr);
    const id = `opt_${Date.now()}_${Math.floor(Math.random() * 1000)}`;
    setSlots((prev) => [...prev, { id, label, description: '' }]);
    showToast(`候補日「${label}」を追加しました`, 'info');
  };

  const handleAddCustomSlot = () => {
    if (!customDate) {
      showToast('日付を選択してください', 'error');
      return;
    }
    const [year, month, day] = customDate.split('-');
    const dateObj = new Date(parseInt(year), parseInt(month) - 1, parseInt(day));
    const dayOfWeek = ['日', '月', '火', '水', '木', '金', '土'][dateObj.getDay()];
    const dateFormatted = `${parseInt(month)}/${parseInt(day)} (${dayOfWeek})`;

    const timeFormatted = isAllDay ? '終日' : `${startTime}〜${endTime}`;
    const label = `${dateFormatted} ${timeFormatted}`;
    const id = `opt_${Date.now()}_${Math.floor(Math.random() * 1000)}`;

    setSlots((prev) => [...prev, { id, label, description: customSlotNote }]);
    setCustomSlotNote('');
    showToast('候補日時を追加しました', 'success');
  };

  const removeSlot = (id: string) => {
    if (slots.length <= 1) {
      showToast('候補日時は最低1つ必要です', 'error');
      return;
    }
    setSlots((prev) => prev.filter((s) => s.id !== id));
  };

  const updateSlotLabel = (id: string, newLabel: string) => {
    setSlots((prev) =>
      prev.map((s) => (s.id === id ? { ...s, label: newLabel } : s))
    );
  };

  const moveSlot = (index: number, direction: 'up' | 'down') => {
    const targetIdx = direction === 'up' ? index - 1 : index + 1;
    if (targetIdx < 0 || targetIdx >= slots.length) return;
    const newSlots = [...slots];
    const temp = newSlots[index];
    newSlots[index] = newSlots[targetIdx];
    newSlots[targetIdx] = temp;
    setSlots(newSlots);
  };

  const toggleRelay = (url: string) => {
    setSelectedRelays((prev) =>
      prev.includes(url) ? prev.filter((u) => u !== url) : [...prev, url]
    );
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!title.trim()) {
      showToast('イベントタイトルを入力してください', 'error');
      return;
    }

    if (slots.length === 0) {
      showToast('候補日時を少なくとも1つ登録してください', 'error');
      return;
    }

    if (selectedRelays.length === 0) {
      showToast('ブロードキャスト先のリレーを1つ以上選択してください', 'error');
      return;
    }

    const targetList = isTargeted
      ? targetPubkeysText
          .split('\n')
          .map((s) => s.trim())
          .filter((s) => s.length > 0)
      : [];

    if (isTargeted && targetList.length === 0) {
      showToast('暗号化する招待先の公開鍵を入力してください', 'error'); return;
    }
    setLoading(true);
    try {
      const req = new models.CreateScheduleRequest({
        title: title.trim(),
        description: description.trim(),
        location: location.trim(),
        slots: slots.map(
          (s, idx) =>
            new models.CandidateSlot({
              id: s.id || `opt_${idx + 1}`,
              label: s.label,
              description: s.description || '',
            })
        ),
        targetPubkeys: targetList,
        relays: selectedRelays,
      });

      const res = await CreateSchedule(req);
      showToast(`${res.relays.length}件のリレーが受理しました（選択: ${selectedRelays.length}件）`, 'success');
      onCreated(res);
    } catch (err: any) {
      console.error(err);
      showToast(`作成に失敗しました: ${err?.message || err}`, 'error');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ maxWidth: 840, margin: '0 auto' }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ fontSize: 24, display: 'flex', alignItems: 'center', gap: 10 }}>
          <Sparkles color="var(--primary)" />
          新規日程調整を作成
        </h1>
        <p style={{ color: 'var(--text-secondary)', fontSize: 14, marginTop: 4 }}>
          ホストとして候補日時を指定し、Nostrプロトコル経由で参加者へブロードキャストします。
        </p>
      </div>

      <form onSubmit={handleSubmit}>
        {/* Basic Info */}
        <div className="card" style={{ marginBottom: 24 }}>
          <h3 style={{ fontSize: 16, marginBottom: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
            <FileText size={18} color="var(--primary)" />
            基本情報
          </h3>

          <div className="form-group">
            <label className="form-label">
              イベント・ミーティング名 <span className="required">*</span>
            </label>
            <input
              type="text"
              required
              placeholder="例: 第3回 Nostr開発者オフ会 / プロジェクト進捗定例"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              className="input-field"
              style={{ fontSize: 15 }}
            />
          </div>

          <div className="form-group">
            <label className="form-label">
              <MapPin size={15} /> 開催場所 / 配信URL (任意)
            </label>
            <input
              type="text"
              placeholder="例: Zoom URL / Discord #meeting / 渋谷駅周辺カフェ"
              value={location}
              onChange={(e) => setLocation(e.target.value)}
              className="input-field"
            />
          </div>

          <div className="form-group" style={{ marginBottom: 0 }}>
            <label className="form-label">
              説明・アジェンダ・備考 (任意)
            </label>
            <textarea
              rows={3}
              placeholder="例: 来期のロードマップについての打ち合わせです。都合の良い日程に〇、△、×をつけてください。"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="textarea-field"
            />
          </div>
        </div>

        {/* Candidate Slots Builder */}
        <div className="card" style={{ marginBottom: 24 }}>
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
            <h3 style={{ fontSize: 16, display: 'flex', alignItems: 'center', gap: 8, margin: 0 }}>
              <Calendar size={18} color="var(--primary)" />
              候補日時の設定 <span className="badge badge-purple">{slots.length}件</span>
            </h3>

            {/* Quick Presets */}
            <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
              <button
                type="button"
                className="btn btn-sm btn-secondary"
                onClick={() => addPresetSlot(1, '19:00〜21:00')}
              >
                + 明日夜
              </button>
              <button
                type="button"
                className="btn btn-sm btn-secondary"
                onClick={() => addPresetSlot(2, '19:00〜21:00')}
              >
                + 明後日夜
              </button>
              <button
                type="button"
                className="btn btn-sm btn-secondary"
                onClick={() => addPresetSlot(7, '14:00〜17:00')}
              >
                + 来週土日
              </button>
            </div>
          </div>

          {/* Slot Input Toolbar */}
          <div
            style={{
              backgroundColor: 'var(--bg-input)',
              border: '1px solid var(--border-color)',
              borderRadius: 'var(--radius-md)',
              padding: 16,
              marginBottom: 20,
            }}
          >
            <div style={{ fontSize: 13, fontWeight: 700, marginBottom: 10, color: 'var(--text-secondary)' }}>
              日時を追加:
            </div>
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))',
                gap: 10,
                alignItems: 'end',
              }}
            >
              <div>
                <label style={{ fontSize: 11, color: 'var(--text-muted)', display: 'block', marginBottom: 4 }}>
                  日付
                </label>
                <input
                  type="date"
                  value={customDate}
                  onChange={(e) => setCustomDate(e.target.value)}
                  className="input-field"
                  style={{ padding: '8px 10px' }}
                />
              </div>

              {!isAllDay ? (
                <>
                  <div>
                    <label style={{ fontSize: 11, color: 'var(--text-muted)', display: 'block', marginBottom: 4 }}>
                      開始時刻
                    </label>
                    <input
                      type="time"
                      value={startTime}
                      onChange={(e) => setStartTime(e.target.value)}
                      className="input-field"
                      style={{ padding: '8px 10px' }}
                    />
                  </div>
                  <div>
                    <label style={{ fontSize: 11, color: 'var(--text-muted)', display: 'block', marginBottom: 4 }}>
                      終了時刻
                    </label>
                    <input
                      type="time"
                      value={endTime}
                      onChange={(e) => setEndTime(e.target.value)}
                      className="input-field"
                      style={{ padding: '8px 10px' }}
                    />
                  </div>
                </>
              ) : (
                <div style={{ display: 'flex', alignItems: 'center', height: '100%', paddingBottom: 10 }}>
                  <span className="badge badge-purple">終日 (All Day)</span>
                </div>
              )}

              <div style={{ display: 'flex', alignItems: 'center', gap: 6, height: 38 }}>
                <label style={{ fontSize: 12, display: 'flex', alignItems: 'center', gap: 6, cursor: 'pointer' }}>
                  <input
                    type="checkbox"
                    checked={isAllDay}
                    onChange={(e) => setIsAllDay(e.target.checked)}
                  />
                  終日
                </label>
              </div>

              <button
                type="button"
                className="btn btn-primary"
                onClick={handleAddCustomSlot}
                style={{ height: 38 }}
              >
                <Plus size={16} />
                <span>スロット追加</span>
              </button>
            </div>
          </div>

          {/* Current Slots List */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {slots.map((slot, index) => (
              <div
                key={slot.id}
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 8,
                  padding: '10px 14px',
                  backgroundColor: 'var(--bg-card-subtle)',
                  border: '1px solid var(--border-color)',
                  borderRadius: 'var(--radius-md)',
                }}
              >
                <span
                  style={{
                    width: 24,
                    height: 24,
                    borderRadius: '50%',
                    backgroundColor: 'var(--bg-input)',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontSize: 12,
                    fontWeight: 700,
                    color: 'var(--text-muted)',
                  }}
                >
                  {index + 1}
                </span>

                <input
                  type="text"
                  value={slot.label}
                  onChange={(e) => updateSlotLabel(slot.id, e.target.value)}
                  className="input-field"
                  style={{ flex: 1, padding: '6px 12px', fontSize: 14 }}
                />

                <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                  <button
                    type="button"
                    disabled={index === 0}
                    onClick={() => moveSlot(index, 'up')}
                    className="btn btn-icon btn-outline btn-sm"
                    title="上へ移動"
                  >
                    <ArrowUp size={14} />
                  </button>
                  <button
                    type="button"
                    disabled={index === slots.length - 1}
                    onClick={() => moveSlot(index, 'down')}
                    className="btn btn-icon btn-outline btn-sm"
                    title="下へ移動"
                  >
                    <ArrowDown size={14} />
                  </button>
                  <button
                    type="button"
                    onClick={() => removeSlot(slot.id)}
                    className="btn btn-icon btn-danger btn-sm"
                    title="削除"
                  >
                    <Trash2 size={14} />
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Target Users (Invitees) */}
        <div className="card" style={{ marginBottom: 24 }}>
          <h3 style={{ fontSize: 16, marginBottom: 12, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Users size={18} color="var(--primary)" />
            公開範囲・対象ユーザー
          </h3>

          <div style={{ display: 'flex', gap: 16, marginBottom: 14 }}>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer', fontSize: 14 }}>
              <input
                type="radio"
                name="targeted"
                checked={!isTargeted}
                onChange={() => setIsTargeted(false)}
              />
              全体に公開 (本文・回答を誰でも閲覧可能)
            </label>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer', fontSize: 14 }}>
              <input
                type="radio"
                name="targeted"
                checked={isTargeted}
                onChange={() => setIsTargeted(true)}
              />
              招待制・本文と回答を暗号化 (主催者と招待者のみ)
            </label>
          </div>

          {isTargeted && (
            <div className="form-group" style={{ marginBottom: 0 }}>
              <label className="form-label">
                本人に確認した npub または hex公開鍵 (1行に1つ・32人まで)。公開鍵・投稿時刻はリレーに見えます。
              </label>
              <textarea
                rows={3}
                placeholder={`npub1qqqq...\nnpub1xxxx...`}
                value={targetPubkeysText}
                onChange={(e) => setTargetPubkeysText(e.target.value)}
                className="textarea-field mono"
                style={{ fontSize: 12 }}
              />
            </div>
          )}
        </div>

        {/* Relays Selection */}
        <div className="card" style={{ marginBottom: 24 }}>
          <h3 style={{ fontSize: 16, marginBottom: 12, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Radio size={18} color="var(--primary)" />
            送信先リレー
          </h3>
          <p style={{ fontSize: 12, color: 'var(--text-secondary)', marginBottom: 12 }}>
            日程イベント (Kind 31923) をブロードキャストするリレーを選択してください。
          </p>

          <div
            style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(240px, 1fr))',
              gap: 8,
            }}
          >
            {relays.map((relay) => {
              const isChecked = selectedRelays.includes(relay.url);
              return (
                <label
                  key={relay.url}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 8,
                    padding: '8px 12px',
                    backgroundColor: isChecked ? 'rgba(139, 92, 246, 0.1)' : 'var(--bg-input)',
                    border: `1px solid ${isChecked ? 'var(--primary)' : 'var(--border-color)'}`,
                    borderRadius: 'var(--radius-md)',
                    cursor: 'pointer',
                    fontSize: 13,
                  }}
                >
                  <input
                    type="checkbox"
                    checked={isChecked}
                    onChange={() => toggleRelay(relay.url)}
                  />
                  <span className="mono" style={{ fontSize: 12, wordBreak: 'break-all' }}>
                    {relay.url}
                  </span>
                </label>
              );
            })}
          </div>
        </div>

        {/* Submit */}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 12 }}>
          <button
            type="submit"
            disabled={loading}
            className="btn btn-primary btn-lg"
            style={{ minWidth: 260 }}
          >
            {loading ? (
              <span>署名・ブロードキャスト中...</span>
            ) : (
              <>
                <Send size={18} />
                <span>Nostrにブロードキャストして公開</span>
              </>
            )}
          </button>
        </div>
      </form>
    </div>
  );
};

// Helpers for dates
function getISODateOffset(daysOffset: number): string {
  const d = new Date();
  d.setDate(d.getDate() + daysOffset);
  const year = d.getFullYear();
  const month = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function getFormattedDateOffset(daysOffset: number, timeSlot: string): string {
  const d = new Date();
  d.setDate(d.getDate() + daysOffset);
  const month = d.getMonth() + 1;
  const day = d.getDate();
  const dayOfWeek = ['日', '月', '火', '水', '木', '金', '土'][d.getDay()];
  return `${month}/${day} (${dayOfWeek}) ${timeSlot}`;
}

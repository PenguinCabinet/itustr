import React, { useState } from 'react';
import { X, Copy, Check, Share2, Sparkles, Send } from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import { useToast } from '../context/ToastContext';

interface ShareModalProps {
  schedule: models.Schedule;
  onClose: () => void;
}

export const ShareModal: React.FC<ShareModalProps> = ({ schedule, onClose }) => {
  const { showToast } = useToast();
  const [copiedType, setCopiedType] = useState<string | null>(null);

  const copyToClipboard = (text: string, typeName: string) => {
    navigator.clipboard.writeText(text);
    setCopiedType(typeName);
    showToast(`${typeName}をコピーしました`, 'success');
    setTimeout(() => setCopiedType(null), 2000);
  };

  const formattedShareText = `【日程調整】${schedule.title}
${schedule.description ? schedule.description + '\n' : ''}${schedule.location ? '📍 場所: ' + schedule.location + '\n' : ''}
📅 候補日時:
${schedule.slots.map((s, idx) => `  ${idx + 1}. ${s.label}`).join('\n')}

✨ 回答方法:
itustr アプリで以下のIDまたはneventを読み込んで回答してください！
ID: ${schedule.pollId}
nostr:${schedule.nevent}`;

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-content" onClick={(e) => e.stopPropagation()}>
        {/* Header */}
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            marginBottom: 20,
            borderBottom: '1px solid var(--border-color)',
            paddingBottom: 12,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <div
              style={{
                width: 32,
                height: 32,
                borderRadius: 'var(--radius-md)',
                backgroundColor: 'var(--primary-light)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                color: '#c4b5fd',
              }}
            >
              <Share2 size={18} />
            </div>
            <div>
              <h3 style={{ fontSize: 16, margin: 0 }}>日程の共有</h3>
              <p style={{ fontSize: 12, color: 'var(--text-muted)', margin: 0 }}>
                参加者にIDやURLを共有して回答を集めましょう
              </p>
            </div>
          </div>
          <button
            onClick={onClose}
            style={{
              background: 'transparent',
              border: 'none',
              color: 'var(--text-secondary)',
              cursor: 'pointer',
              padding: 4,
            }}
          >
            <X size={20} />
          </button>
        </div>

        {/* Schedule Title summary */}
        <div
          style={{
            backgroundColor: 'var(--bg-input)',
            borderRadius: 'var(--radius-md)',
            padding: '12px 16px',
            marginBottom: 20,
            border: '1px solid var(--border-color)',
          }}
        >
          <div style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-primary)' }}>
            {schedule.title}
          </div>
          <div style={{ fontSize: 12, color: 'var(--text-secondary)', marginTop: 4 }}>
            候補日: {schedule.slots.length}件 | リレー: {schedule.relays?.length || 0}箇所に公開済
          </div>
        </div>

        {/* Poll ID */}
        <div className="form-group">
          <label className="form-label">Poll ID (アプリ内共有用)</label>
          <div style={{ display: 'flex', gap: 8 }}>
            <input
              type="text"
              readOnly
              value={schedule.pollId}
              className="input-field mono"
              style={{ fontSize: 13 }}
            />
            <button
              className="btn btn-secondary"
              onClick={() => copyToClipboard(schedule.pollId, 'Poll ID')}
            >
              {copiedType === 'Poll ID' ? <Check size={16} color="#10b981" /> : <Copy size={16} />}
              <span>コピー</span>
            </button>
          </div>
        </div>

        {/* nevent */}
        {schedule.nevent && (
          <div className="form-group">
            <label className="form-label">Nostr Event ID (nevent1...)</label>
            <div style={{ display: 'flex', gap: 8 }}>
              <input
                type="text"
                readOnly
                value={`nostr:${schedule.nevent}`}
                className="input-field mono"
                style={{ fontSize: 12 }}
              />
              <button
                className="btn btn-secondary"
                onClick={() => copyToClipboard(`nostr:${schedule.nevent}`, 'nevent')}
              >
                {copiedType === 'nevent' ? <Check size={16} color="#10b981" /> : <Copy size={16} />}
                <span>コピー</span>
              </button>
            </div>
          </div>
        )}

        {/* Formatted Text */}
        <div className="form-group">
          <label className="form-label">SNS / チャット共有用テキスト (Discord, LINE, Nostr等)</label>
          <textarea
            readOnly
            rows={7}
            value={formattedShareText}
            className="textarea-field"
            style={{ fontSize: 12, lineHeight: 1.6 }}
          />
          <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 8 }}>
            <button
              className="btn btn-primary"
              onClick={() => copyToClipboard(formattedShareText, '共有テキスト')}
            >
              {copiedType === '共有テキスト' ? (
                <Check size={16} color="#ffffff" />
              ) : (
                <Copy size={16} />
              )}
              <span>定型文をすべてコピー</span>
            </button>
          </div>
        </div>

        <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 24 }}>
          <button className="btn btn-outline" onClick={onClose}>
            閉じる
          </button>
        </div>
      </div>
    </div>
  );
};

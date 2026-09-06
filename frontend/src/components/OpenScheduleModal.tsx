import React, { useState } from 'react';
import { X, Search, Sparkles, Clipboard, ArrowRight, AlertCircle } from 'lucide-react';
import { ParseNostrIdentifier } from '../../wailsjs/go/main/App';
import { useToast } from '../context/ToastContext';

interface OpenScheduleModalProps {
  onOpen: (identifier: string) => void;
  onClose: () => void;
}

export const OpenScheduleModal: React.FC<OpenScheduleModalProps> = ({
  onOpen,
  onClose,
}) => {
  const { showToast } = useToast();
  const [inputVal, setInputVal] = useState('');
  const [parsing, setParsing] = useState(false);
  const [parsedInfo, setParsedInfo] = useState<any>(null);

  const handlePaste = async () => {
    try {
      const text = await navigator.clipboard.readText();
      setInputVal(text.trim());
      validateAndPreview(text.trim());
    } catch (_) {
      showToast('クリップボードの読み取りに失敗しました', 'error');
    }
  };

  const validateAndPreview = async (val: string) => {
    if (!val) {
      setParsedInfo(null);
      return;
    }
    setParsing(true);
    try {
      const info = await ParseNostrIdentifier(val);
      setParsedInfo(info);
    } catch (_) {
      setParsedInfo(null);
    } finally {
      setParsing(false);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!inputVal.trim()) {
      showToast('IDまたはneventを入力してください', 'error');
      return;
    }
    onOpen(inputVal.trim());
    onClose();
  };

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
              <Search size={18} />
            </div>
            <div>
              <h3 style={{ fontSize: 16, margin: 0 }}>IDから日程を開く</h3>
              <p style={{ fontSize: 12, color: 'var(--text-muted)', margin: 0 }}>
                信頼できる主催者から受け取った naddr / nevent / イベントIDを入力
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

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                marginBottom: 6,
              }}
            >
              <label className="form-label" style={{ margin: 0 }}>
                Nostr 日程ID / nevent / naddr
              </label>
              <button
                type="button"
                className="btn btn-sm btn-outline"
                onClick={handlePaste}
                style={{ padding: '2px 8px', fontSize: 11 }}
              >
                <Clipboard size={12} />
                <span>貼り付け</span>
              </button>
            </div>

            <textarea
              rows={3}
              required
              placeholder="例: itustr_1755350000_a1b2c3d4 または nostr:nevent1qqs..."
              value={inputVal}
              onChange={(e) => {
                setInputVal(e.target.value);
                validateAndPreview(e.target.value.trim());
              }}
              className="textarea-field mono"
              style={{ fontSize: 13 }}
            />
          </div>

          {/* Parsed info preview */}
          {parsedInfo && (
            <div
              style={{
                backgroundColor: 'var(--bg-input)',
                border: '1px solid var(--border-color)',
                borderRadius: 'var(--radius-md)',
                padding: '10px 14px',
                marginBottom: 20,
                fontSize: 12,
              }}
            >
              <div style={{ color: 'var(--text-secondary)', fontWeight: 700, marginBottom: 4 }}>
                認識されたフォーマット:
              </div>
              <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                <span className="badge badge-purple">{parsedInfo.type}</span>
                {parsedInfo.hex && (
                  <span className="mono" style={{ color: 'var(--text-muted)' }}>
                    {parsedInfo.hex.slice(0, 16)}...
                  </span>
                )}
              </div>
            </div>
          )}

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 24 }}>
            <button type="button" className="btn btn-outline" onClick={onClose}>
              キャンセル
            </button>
            <button type="submit" className="btn btn-primary">
              <Search size={16} />
              <span>日程を取得して開く</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

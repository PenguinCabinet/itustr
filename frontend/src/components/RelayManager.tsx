import React, { useState } from 'react';
import { Radio, Plus, Trash2, RefreshCw, CheckCircle2, AlertCircle, Zap, Shield } from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import { AddRelay, RemoveRelay, ToggleRelay, TestRelays } from '../../wailsjs/go/main/App';
import { useToast } from '../context/ToastContext';

interface RelayManagerProps {
  relays: models.RelayInfo[];
  onRelaysUpdated: (relays: models.RelayInfo[]) => void;
}

export const RelayManager: React.FC<RelayManagerProps> = ({
  relays,
  onRelaysUpdated,
}) => {
  const { showToast } = useToast();
  const [newRelayUrl, setNewRelayUrl] = useState('');
  const [testing, setTesting] = useState(false);

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const url = newRelayUrl.trim();
    if (!url.startsWith('ws://') && !url.startsWith('wss://')) {
      showToast('リレーURLは ws:// または wss:// で始まる必要があります', 'error');
      return;
    }

    try {
      const updated = await AddRelay(url);
      onRelaysUpdated(updated);
      setNewRelayUrl('');
      showToast('リレーを追加しました', 'success');
    } catch (err: any) {
      showToast(`追加に失敗しました: ${err?.message || err}`, 'error');
    }
  };

  const handleRemove = async (url: string) => {
    if (relays.length <= 1) {
      showToast('最低1つのリレーが必要です', 'error');
      return;
    }
    try {
      const updated = await RemoveRelay(url);
      onRelaysUpdated(updated);
      showToast('リレーを削除しました', 'info');
    } catch (err: any) {
      showToast(`削除に失敗しました: ${err?.message || err}`, 'error');
    }
  };

  const handleToggle = async (url: string, enabled: boolean) => {
    try {
      const updated = await ToggleRelay(url, enabled);
      onRelaysUpdated(updated);
    } catch (err: any) {
      showToast(`切り替えに失敗しました: ${err?.message || err}`, 'error');
    }
  };

  const handleTestAll = async () => {
    setTesting(true);
    try {
      const tested = await TestRelays();
      onRelaysUpdated(tested);
      showToast('リレー接続テストが完了しました', 'success');
    } catch (err: any) {
      showToast(`テストに失敗しました: ${err?.message || err}`, 'error');
    } finally {
      setTesting(false);
    }
  };

  return (
    <div style={{ maxWidth: 840, margin: '0 auto' }}>
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: 16,
          marginBottom: 24,
        }}
      >
        <div>
          <h1 style={{ fontSize: 24, display: 'flex', alignItems: 'center', gap: 10 }}>
            <Radio color="var(--primary)" />
            Nostr リレー管理
          </h1>
          <p style={{ color: 'var(--text-secondary)', fontSize: 14, marginTop: 4 }}>
            日程イベントや投票の送受信を行うWebSocketリレーサーバーを設定します。
          </p>
        </div>

        <button
          className="btn btn-secondary"
          onClick={handleTestAll}
          disabled={testing}
        >
          <RefreshCw
            size={16}
            style={{ animation: testing ? 'spin 1s linear infinite' : 'none' }}
          />
          <span>接続テストを実行</span>
        </button>
      </div>

      {/* Add Relay Card */}
      <div className="card" style={{ marginBottom: 24 }}>
        <h3 style={{ fontSize: 16, marginBottom: 12, display: 'flex', alignItems: 'center', gap: 8 }}>
          <Plus size={18} color="var(--primary)" />
          新しいリレーを追加
        </h3>

        <form onSubmit={handleAdd} style={{ display: 'flex', gap: 10 }}>
          <input
            type="text"
            required
            placeholder="wss://relay.example.com"
            value={newRelayUrl}
            onChange={(e) => setNewRelayUrl(e.target.value)}
            className="input-field mono"
            style={{ flex: 1, fontSize: 13 }}
          />
          <button type="submit" className="btn btn-primary" style={{ minWidth: 120 }}>
            <Plus size={16} />
            <span>追加</span>
          </button>
        </form>
      </div>

      {/* Relays List */}
      <div className="card">
        <h3 style={{ fontSize: 16, marginBottom: 16 }}>
          登録済みリレー一覧 ({relays.length})
        </h3>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          {relays.map((relay) => {
            const isConnected = relay.status === 'connected';
            const isError = relay.status === 'error';

            return (
              <div
                key={relay.url}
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
                <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                  <input
                    type="checkbox"
                    checked={relay.enabled}
                    onChange={(e) => handleToggle(relay.url, e.target.checked)}
                    style={{ width: 16, height: 16, cursor: 'pointer' }}
                    title={relay.enabled ? '有効' : '無効'}
                  />

                  <div>
                    <div className="mono" style={{ fontSize: 14, fontWeight: 600, color: '#fff' }}>
                      {relay.url}
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginTop: 4 }}>
                      {isConnected && (
                        <span className="badge badge-yes" style={{ fontSize: 11 }}>
                          <CheckCircle2 size={12} /> 接続成功
                        </span>
                      )}
                      {isError && (
                        <span className="badge badge-no" style={{ fontSize: 11 }}>
                          <AlertCircle size={12} /> 接続エラー
                        </span>
                      )}
                      {!isConnected && !isError && (
                        <span className="badge badge-purple" style={{ fontSize: 11 }}>
                          未テスト
                        </span>
                      )}

                      {relay.latencyMs > 0 && (
                        <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                          応答: {relay.latencyMs}ms
                        </span>
                      )}
                    </div>
                  </div>
                </div>

                <button
                  className="btn btn-icon btn-danger btn-sm"
                  onClick={() => handleRemove(relay.url)}
                  title="リレーを削除"
                >
                  <Trash2 size={14} />
                </button>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
};

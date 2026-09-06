import React, { useState, useEffect } from 'react';
import {
  KeyRound,
  Shield,
  Copy,
  Check,
  Eye,
  EyeOff,
  RefreshCw,
  Download,
  Upload,
  User,
  Image,
  Send,
  AlertTriangle,
} from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import {
  ExportPrivateKey,
  GenerateNewAccount,
  ImportPrivateKey,
  UpdateProfile,
} from '../../wailsjs/go/main/App';
import { useToast } from '../context/ToastContext';

interface AccountManagerProps {
  account: models.AccountInfo | null;
  onAccountUpdated: (account: models.AccountInfo) => void;
}

export const AccountManager: React.FC<AccountManagerProps> = ({
  account,
  onAccountUpdated,
}) => {
  const { showToast } = useToast();

  const [showNsec, setShowNsec] = useState(false);
  const [exportedNsec, setExportedNsec] = useState('');
  useEffect(() => { setExportedNsec(''); setShowNsec(false); }, [account?.pubkey]);
  useEffect(() => {
    if (!showNsec) return;
    const timer = setTimeout(() => { setExportedNsec(''); setShowNsec(false); }, 30000);
    return () => clearTimeout(timer);
  }, [showNsec]);
  const toggleSecret = async () => {
    if (showNsec) { setExportedNsec(''); setShowNsec(false); return; }
    try { setExportedNsec(await ExportPrivateKey()); setShowNsec(true); }
    catch (err) { showToast(`秘密鍵の取得に失敗しました: ${err}`, 'error'); }
  };
  const [copiedField, setCopiedField] = useState<string | null>(null);

  // Profile Edit
  const [name, setName] = useState(account?.name || '');
  const [about, setAbout] = useState(account?.about || '');
  const [picture, setPicture] = useState(account?.picture || '');
  const [savingProfile, setSavingProfile] = useState(false);

  // Import Key Form
  const [importKeyInput, setImportKeyInput] = useState('');
  const [importing, setImporting] = useState(false);

  const copyToClipboard = (text: string, fieldName: string) => {
    navigator.clipboard.writeText(text);
    setCopiedField(fieldName);
    showToast(`${fieldName}をコピーしました`, 'success');
    setTimeout(() => setCopiedField(null), 2000);
  };

  const handleGenerateNew = async () => {
    if (
      !window.confirm(
        '新しい鍵ペアを生成しますか？現在の秘密鍵をバックアップしていない場合、元のアカウントには戻せなくなります。'
      )
    ) {
      return;
    }

    try {
      const newAcc = await GenerateNewAccount();
      onAccountUpdated(newAcc);
      setName(newAcc.name || '');
      setAbout(newAcc.about || '');
      setPicture(newAcc.picture || '');
      showToast('新しいNostr鍵ペアを生成しました', 'success');
    } catch (err: any) {
      showToast(`生成に失敗しました: ${err?.message || err}`, 'error');
    }
  };

  const handleImportKey = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!importKeyInput.trim()) return;

    setImporting(true);
    try {
      const imported = await ImportPrivateKey(importKeyInput.trim());
      onAccountUpdated(imported);
      setName(imported.name || '');
      setAbout(imported.about || '');
      setPicture(imported.picture || '');
      setImportKeyInput('');
      showToast('秘密鍵を正常にインポートしました', 'success');
    } catch (err: any) {
      showToast(`インポートに失敗しました: ${err?.message || err}`, 'error');
    } finally {
      setImporting(false);
    }
  };

  const handleSaveProfile = async (publishToNostr: boolean) => {
    setSavingProfile(true);
    try {
      const updated = await UpdateProfile(name, about, picture, publishToNostr);
      onAccountUpdated(updated);
      showToast(
        publishToNostr
          ? 'プロフィールを保存しNostr(Kind 0)に公開しました！'
          : 'ローカルプロフィールを保存しました',
        'success'
      );
    } catch (err: any) {
      showToast(`プロフィールの更新に失敗しました: ${err?.message || err}`, 'error');
    } finally {
      setSavingProfile(false);
    }
  };

  if (!account) return null;

  return (
    <div style={{ maxWidth: 840, margin: '0 auto' }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ fontSize: 24, display: 'flex', alignItems: 'center', gap: 10 }}>
          <KeyRound color="var(--primary)" />
          アカウント・Nostr鍵設定
        </h1>
        <p style={{ color: 'var(--text-secondary)', fontSize: 14, marginTop: 4 }}>
          あなたの分散型Nostrアイデンティティと公開鍵・秘密鍵の管理を行います。
        </p>
      </div>

      {/* Profile Section */}
      <div className="card" style={{ marginBottom: 24 }}>
        <h3 style={{ fontSize: 16, marginBottom: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
          <User size={18} color="var(--primary)" />
          プロフィール設定
        </h3>

        <div style={{ display: 'flex', gap: 20, flexWrap: 'wrap', alignItems: 'flex-start' }}>
          {/* Avatar Preview */}
          <div
            style={{
              width: 80,
              height: 80,
              borderRadius: '50%',
              backgroundColor: 'var(--primary-light)',
              border: '2px solid var(--primary)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              overflow: 'hidden',
              fontSize: 28,
              fontWeight: 800,
              color: 'var(--primary)',
              flexShrink: 0,
            }}
          >
            {picture ? (
              <img
                src={picture}
                alt="avatar"
                style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                onError={(e) => {
                  (e.target as HTMLElement).style.display = 'none';
                }}
              />
            ) : (
              (name || 'N').charAt(0).toUpperCase()
            )}
          </div>

          <div style={{ flex: 1, minWidth: 260 }}>
            <div className="form-group">
              <label className="form-label">表示名 (Name / Nickname)</label>
              <input
                type="text"
                placeholder="例: アリス"
                value={name}
                onChange={(e) => setName(e.target.value)}
                className="input-field"
              />
            </div>

            <div className="form-group">
              <label className="form-label">アバター画像URL (Avatar Picture URL)</label>
              <input
                type="text"
                placeholder="https://example.com/avatar.png"
                value={picture}
                onChange={(e) => setPicture(e.target.value)}
                className="input-field mono"
                style={{ fontSize: 13 }}
              />
            </div>

            <div className="form-group">
              <label className="form-label">自己紹介 (About / Bio)</label>
              <textarea
                rows={2}
                placeholder="例: NostrやWeb開発に興味があります"
                value={about}
                onChange={(e) => setAbout(e.target.value)}
                className="textarea-field"
              />
            </div>

            <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end', marginTop: 12 }}>
              <button
                type="button"
                className="btn btn-outline"
                onClick={() => handleSaveProfile(false)}
                disabled={savingProfile}
              >
                ローカルに保存
              </button>
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => handleSaveProfile(true)}
                disabled={savingProfile}
              >
                <Send size={15} />
                <span>Nostr(Kind 0)に公開</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Keys Info Card */}
      <div className="card" style={{ marginBottom: 24 }}>
        <h3 style={{ fontSize: 16, marginBottom: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
          <Shield size={18} color="var(--primary)" />
          Nostr 鍵情報
        </h3>

        {/* Public Key npub */}
        <div className="form-group">
          <label className="form-label">公開鍵 (npub / Bech32)</label>
          <div style={{ display: 'flex', gap: 8 }}>
            <input
              type="text"
              readOnly
              value={account.npub}
              className="input-field mono"
              style={{ fontSize: 13 }}
            />
            <button
              className="btn btn-secondary"
              onClick={() => copyToClipboard(account.npub, 'npub')}
            >
              {copiedField === 'npub' ? <Check size={16} color="#10b981" /> : <Copy size={16} />}
              <span>コピー</span>
            </button>
          </div>
        </div>

        {/* Public Key Hex */}
        <div className="form-group">
          <label className="form-label">公開鍵 (Hex Format)</label>
          <div style={{ display: 'flex', gap: 8 }}>
            <input
              type="text"
              readOnly
              value={account.pubkey}
              className="input-field mono"
              style={{ fontSize: 12 }}
            />
            <button
              className="btn btn-secondary"
              onClick={() => copyToClipboard(account.pubkey, 'Hex公開鍵')}
            >
              {copiedField === 'Hex公開鍵' ? <Check size={16} color="#10b981" /> : <Copy size={16} />}
              <span>コピー</span>
            </button>
          </div>
        </div>

        {/* Private Key nsec */}
        <div className="form-group">
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
            <label className="form-label" style={{ margin: 0 }}>
              秘密鍵 (nsec / Bech32)
            </label>
            <button
              type="button"
              className="btn btn-sm btn-outline"
              onClick={toggleSecret}
              style={{ padding: '2px 8px', fontSize: 11 }}
            >
              {showNsec ? <EyeOff size={12} /> : <Eye size={12} />}
              <span>{showNsec ? '非表示' : '表示する'}</span>
            </button>
          </div>

          <div style={{ display: 'flex', gap: 8 }}>
            <input
              type={showNsec ? 'text' : 'password'}
              readOnly
              value={showNsec ? exportedNsec : '••••••••••••••••'}
              className="input-field mono"
              style={{ fontSize: 13 }}
            />
            <button
              className="btn btn-secondary"
              disabled={!showNsec}
              onClick={() => copyToClipboard(exportedNsec, 'nsec')}
            >
              {copiedField === 'nsec' ? <Check size={16} color="#10b981" /> : <Copy size={16} />}
              <span>コピー</span>
            </button>
          </div>

          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 6,
              fontSize: 12,
              color: '#fbbf24',
              marginTop: 6,
            }}
          >
            <AlertTriangle size={14} />
            <span>秘密鍵はウォレットや他のアプリと共有しないで安全に保管してください。</span>
          </div>
        </div>

        {/* Key Generation */}
        <div style={{ borderTop: '1px solid var(--border-color)', paddingTop: 16, marginTop: 16 }}>
          <button className="btn btn-danger btn-sm" onClick={handleGenerateNew}>
            <RefreshCw size={14} />
            <span>新しい鍵ペアを生成 (再生成)</span>
          </button>
        </div>
      </div>

      {/* Import Key Card */}
      <div className="card">
        <h3 style={{ fontSize: 16, marginBottom: 12, display: 'flex', alignItems: 'center', gap: 8 }}>
          <Upload size={18} color="var(--primary)" />
          既存の秘密鍵をインポート
        </h3>
        <p style={{ fontSize: 13, color: 'var(--text-secondary)', marginBottom: 16 }}>
          Damus、Amethyst、Nosky 等で利用中の nsec1... または 64文字の Hex 秘密鍵をインポートできます。
        </p>

        <form onSubmit={handleImportKey} style={{ display: 'flex', gap: 10 }}>
          <input
            type="password"
            required
            placeholder="nsec1... または 64文字のHex秘密鍵"
            value={importKeyInput}
            onChange={(e) => setImportKeyInput(e.target.value)}
            className="input-field mono"
            style={{ flex: 1, fontSize: 13 }}
          />
          <button type="submit" disabled={importing} className="btn btn-primary" style={{ minWidth: 140 }}>
            <Upload size={16} />
            <span>インポート</span>
          </button>
        </form>
      </div>
    </div>
  );
};

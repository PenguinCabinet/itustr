import React from 'react';
import { Calendar, PlusCircle, Radio, KeyRound, Search, Copy, Check, ShieldCheck } from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import { useToast } from '../context/ToastContext';

interface NavbarProps {
  currentTab: string;
  onSelectTab: (tab: string) => void;
  account: models.AccountInfo | null;
  relays: models.RelayInfo[];
  onOpenScheduleModal: () => void;
}

export const Navbar: React.FC<NavbarProps> = ({
  currentTab,
  onSelectTab,
  account,
  relays,
  onOpenScheduleModal,
}) => {
  const { showToast } = useToast();
  const [copied, setCopied] = React.useState(false);

  const activeRelayCount = relays.filter((r) => r.enabled).length;

  const handleCopyNpub = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (account?.npub) {
      navigator.clipboard.writeText(account.npub);
      setCopied(true);
      showToast('npubをクリップボードにコピーしました', 'success');
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <header
      style={{
        borderBottom: '1px solid var(--border-color)',
        backgroundColor: 'rgba(11, 15, 25, 0.95)',
        backdropFilter: 'blur(12px)',
        position: 'sticky',
        top: 0,
        zIndex: 100,
      }}
    >
      <div
        style={{
          maxWidth: '1280px',
          margin: '0 auto',
          padding: '12px 20px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: 16,
        }}
      >
        {/* Brand */}
        <div
          onClick={() => onSelectTab('schedules')}
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 12,
            cursor: 'pointer',
          }}
        >
          <div
            style={{
              width: 38,
              height: 38,
              borderRadius: 'var(--radius-md)',
              background: 'linear-gradient(135deg, #8b5cf6 0%, #6d28d9 100%)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              boxShadow: '0 4px 12px var(--primary-glow)',
            }}
          >
            <Calendar size={20} color="#ffffff" />
          </div>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
              <span style={{ fontSize: 18, fontWeight: 800, letterSpacing: '-0.02em', color: '#fff' }}>
                itustr
              </span>
              <span style={{ fontSize: 13, color: 'var(--primary)', fontWeight: 700 }}>
                いつする？
              </span>
              <span
                style={{
                  fontSize: 10,
                  backgroundColor: 'var(--primary-light)',
                  color: '#c4b5fd',
                  padding: '1px 6px',
                  borderRadius: 'var(--radius-full)',
                  fontWeight: 700,
                  border: '1px solid rgba(139, 92, 246, 0.3)',
                }}
              >
                Nostr
              </span>
            </div>
            <p style={{ fontSize: 11, color: 'var(--text-muted)', margin: 0 }}>
              分散型日程調整プロトコル
            </p>
          </div>
        </div>

        {/* Navigation Tabs */}
        <nav style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
          <button
            className={`btn btn-sm ${currentTab === 'schedules' ? 'btn-primary' : 'btn-outline'}`}
            onClick={() => onSelectTab('schedules')}
          >
            <Calendar size={15} />
            <span>日程一覧</span>
          </button>
          <button
            className={`btn btn-sm ${currentTab === 'create' ? 'btn-primary' : 'btn-outline'}`}
            onClick={() => onSelectTab('create')}
          >
            <PlusCircle size={15} />
            <span>新規作成</span>
          </button>
          <button
            className="btn btn-sm btn-outline"
            onClick={onOpenScheduleModal}
            title="Nostr ID / nevent / naddr から日程を開く"
          >
            <Search size={15} />
            <span>IDで開く</span>
          </button>
          <button
            className={`btn btn-sm ${currentTab === 'relays' ? 'btn-primary' : 'btn-outline'}`}
            onClick={() => onSelectTab('relays')}
          >
            <Radio size={15} />
            <span>リレー</span>
            <span
              style={{
                fontSize: 10,
                backgroundColor: 'rgba(16, 185, 129, 0.15)',
                color: '#6ee7b7',
                padding: '1px 5px',
                borderRadius: 10,
                border: '1px solid rgba(16, 185, 129, 0.3)',
              }}
            >
              {activeRelayCount}
            </span>
          </button>
          <button
            className={`btn btn-sm ${currentTab === 'account' ? 'btn-primary' : 'btn-outline'}`}
            onClick={() => onSelectTab('account')}
          >
            <KeyRound size={15} />
            <span>アカウント</span>
          </button>
        </nav>

        {/* User Profile Chip */}
        {account && (
          <div
            onClick={() => onSelectTab('account')}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 10,
              padding: '6px 12px',
              backgroundColor: 'var(--bg-card)',
              border: '1px solid var(--border-color)',
              borderRadius: 'var(--radius-full)',
              cursor: 'pointer',
              transition: 'all 0.2s ease',
            }}
            title="アカウント設定を開く"
          >
            <div
              style={{
                width: 28,
                height: 28,
                borderRadius: '50%',
                backgroundColor: 'var(--primary)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                overflow: 'hidden',
                fontSize: 12,
                fontWeight: 700,
                color: '#fff',
              }}
            >
              {account.picture ? (
                <img
                  src={account.picture}
                  alt={account.name}
                  style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                  onError={(e) => {
                    (e.target as HTMLElement).style.display = 'none';
                  }}
                />
              ) : (
                (account.name || 'N').charAt(0).toUpperCase()
              )}
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', textAlign: 'left' }}>
              <span style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-primary)' }}>
                {account.name || 'Nostr User'}
              </span>
              <span
                className="mono"
                style={{ fontSize: 10, color: 'var(--text-muted)' }}
              >
                {account.npub ? `${account.npub.slice(0, 8)}...${account.npub.slice(-4)}` : ''}
              </span>
            </div>

            <button
              onClick={handleCopyNpub}
              style={{
                background: 'transparent',
                border: 'none',
                color: 'var(--text-muted)',
                cursor: 'pointer',
                padding: 4,
                display: 'flex',
                borderRadius: 4,
              }}
              title="npubをコピー"
            >
              {copied ? <Check size={14} color="#10b981" /> : <Copy size={14} />}
            </button>
          </div>
        )}
      </div>
    </header>
  );
};

import React, { useState, useEffect } from 'react';
import {
  Calendar,
  Users,
  PlusCircle,
  Search,
  Share2,
  Trash2,
  ExternalLink,
  Crown,
  Clock,
  Sparkles,
} from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import {
  GetMySchedules,
  GetParticipatedSchedules,
  DeleteScheduleHistory,
} from '../../wailsjs/go/main/App';
import { useToast } from '../context/ToastContext';

interface ScheduleListProps {
  onSelectSchedule: (identifier: string) => void;
  onCreateNew: () => void;
  onOpenModal: () => void;
}

export const ScheduleList: React.FC<ScheduleListProps> = ({
  onSelectSchedule,
  onCreateNew,
  onOpenModal,
}) => {
  const { showToast } = useToast();

  const [activeTab, setActiveTab] = useState<'mine' | 'participated'>('mine');
  const [mySchedules, setMySchedules] = useState<models.ScheduleSummary[]>([]);
  const [participatedSchedules, setParticipatedSchedules] = useState<
    models.ScheduleSummary[]
  >([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [loading, setLoading] = useState(true);

  const loadSchedules = async () => {
    setLoading(true);
    try {
      const [mine, participated] = await Promise.all([
        GetMySchedules(),
        GetParticipatedSchedules(),
      ]);
      setMySchedules(mine || []);
      setParticipatedSchedules(participated || []);
    } catch (err: any) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadSchedules();
  }, []);

  const handleDelete = async (pollId: string, e: React.MouseEvent) => {
    e.stopPropagation();
    if (!window.confirm('この日程をローカル履歴から削除しますか？')) return;

    try {
      await DeleteScheduleHistory(pollId);
      showToast('履歴から削除しました', 'info');
      loadSchedules();
    } catch (err: any) {
      showToast(`削除に失敗しました: ${err?.message || err}`, 'error');
    }
  };

  const currentList = activeTab === 'mine' ? mySchedules : participatedSchedules;

  const filteredList = currentList.filter(
    (s) =>
      s.title?.toLowerCase().includes(searchQuery.toLowerCase()) ||
      s.pollId?.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    <div>
      {/* Top Header */}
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
            <Calendar color="var(--primary)" />
            日程調整一覧
          </h1>
          <p style={{ color: 'var(--text-secondary)', fontSize: 14, marginTop: 4 }}>
            Nostrプロトコル上で管理されている日程調整イベント一覧
          </p>
        </div>

        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn btn-outline" onClick={onOpenModal}>
            <Search size={16} />
            <span>IDで開く</span>
          </button>
          <button className="btn btn-primary" onClick={onCreateNew}>
            <PlusCircle size={16} />
            <span>新規日程作成</span>
          </button>
        </div>
      </div>

      {/* Tabs & Search */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: 12,
          marginBottom: 20,
        }}
      >
        {/* Tab Switcher */}
        <div
          style={{
            display: 'flex',
            backgroundColor: 'var(--bg-input)',
            padding: 4,
            borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-color)',
          }}
        >
          <button
            onClick={() => setActiveTab('mine')}
            style={{
              padding: '6px 16px',
              borderRadius: 'var(--radius-sm)',
              fontSize: 13,
              fontWeight: 700,
              cursor: 'pointer',
              border: 'none',
              backgroundColor:
                activeTab === 'mine' ? 'var(--primary)' : 'transparent',
              color: activeTab === 'mine' ? '#fff' : 'var(--text-secondary)',
              transition: 'all 0.2s ease',
            }}
          >
            主催した日程 ({mySchedules.length})
          </button>
          <button
            onClick={() => setActiveTab('participated')}
            style={{
              padding: '6px 16px',
              borderRadius: 'var(--radius-sm)',
              fontSize: 13,
              fontWeight: 700,
              cursor: 'pointer',
              border: 'none',
              backgroundColor:
                activeTab === 'participated' ? 'var(--primary)' : 'transparent',
              color:
                activeTab === 'participated' ? '#fff' : 'var(--text-secondary)',
              transition: 'all 0.2s ease',
            }}
          >
            参加・回答した日程 ({participatedSchedules.length})
          </button>
        </div>

        {/* Search Input */}
        <div style={{ position: 'relative', width: 280 }}>
          <Search
            size={16}
            color="var(--text-muted)"
            style={{ position: 'absolute', left: 12, top: 12 }}
          />
          <input
            type="text"
            placeholder="タイトルやIDで検索..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="input-field"
            style={{ paddingLeft: 36, fontSize: 13 }}
          />
        </div>
      </div>

      {/* List content */}
      {loading ? (
        <div style={{ textAlign: 'center', padding: '60px 20px', color: 'var(--text-muted)' }}>
          読み込み中...
        </div>
      ) : filteredList.length === 0 ? (
        <div
          className="card"
          style={{
            textAlign: 'center',
            padding: '60px 20px',
            borderStyle: 'dashed',
          }}
        >
          <Calendar size={48} color="var(--text-muted)" style={{ marginBottom: 16 }} />
          <h3 style={{ fontSize: 18, marginBottom: 8 }}>
            {activeTab === 'mine'
              ? '主催した日程はまだありません'
              : '参加した日程はまだありません'}
          </h3>
          <p style={{ color: 'var(--text-secondary)', fontSize: 14, marginBottom: 20 }}>
            {activeTab === 'mine'
              ? '候補日時を設定してNostrにブロードキャストしましょう。'
              : '共有されたIDを入力して日程を開き、回答を送信しましょう。'}
          </p>
          <div style={{ display: 'flex', justifyContent: 'center', gap: 10 }}>
            <button className="btn btn-primary" onClick={onCreateNew}>
              <PlusCircle size={16} /> 新規日程を作成する
            </button>
            <button className="btn btn-outline" onClick={onOpenModal}>
              <Search size={16} /> IDから日程を開く
            </button>
          </div>
        </div>
      ) : (
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fill, minmax(360px, 1fr))',
            gap: 16,
          }}
        >
          {filteredList.map((item) => (
            <div
              key={item.eventId}
              className="card"
              onClick={() => onSelectSchedule(item.naddr || item.eventId)}
              style={{
                cursor: 'pointer',
                display: 'flex',
                flexDirection: 'column',
                justifyContent: 'space-between',
              }}
            >
              <div>
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    marginBottom: 10,
                  }}
                >
                  <span className="badge badge-purple">
                    {item.isHost ? '主催' : '参加'}
                  </span>
                  <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                    {item.createdAt
                      ? new Date(item.createdAt * 1000).toLocaleDateString('ja-JP')
                      : ''}
                  </span>
                </div>

                <h3
                  style={{
                    fontSize: 17,
                    marginBottom: 12,
                    color: '#fff',
                    lineHeight: 1.4,
                  }}
                >
                  {item.title}
                </h3>

                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 16,
                    fontSize: 13,
                    color: 'var(--text-secondary)',
                    marginBottom: 16,
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                    <Users size={15} color="var(--primary)" />
                    <span>{item.voteCount || 0} 名回答</span>
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                    <Clock size={15} color="var(--text-muted)" />
                    <span>{item.slotCount || 0} 候補枠</span>
                  </div>
                </div>
              </div>

              <div
                style={{
                  borderTop: '1px solid var(--border-color)',
                  paddingTop: 12,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                }}
              >
                <span className="mono" style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                  ID: {item.pollId?.slice(0, 16)}...
                </span>

                <div style={{ display: 'flex', gap: 6 }}>
                  <button
                    className="btn btn-icon btn-outline btn-sm"
                    onClick={(e) => handleDelete(item.eventId, e)}
                    title="履歴から削除"
                  >
                    <Trash2 size={14} color="#fca5a5" />
                  </button>
                  <button className="btn btn-primary btn-sm">
                    <span>開く</span>
                    <ExternalLink size={13} />
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

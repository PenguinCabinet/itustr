import React, { useState, useEffect } from 'react';
import { models } from '../wailsjs/go/models';
import { GetAccount, GetRelays } from '../wailsjs/go/main/App';
import { ToastProvider } from './context/ToastContext';
import { Navbar } from './components/Navbar';
import { ScheduleList } from './components/ScheduleList';
import { CreateScheduleView } from './components/CreateSchedule';
import { ScheduleDetail } from './components/ScheduleDetail';
import { RelayManager } from './components/RelayManager';
import { AccountManager } from './components/AccountManager';
import { OpenScheduleModal } from './components/OpenScheduleModal';
import { ShareModal } from './components/ShareModal';

export const AppContent: React.FC = () => {
  const [currentTab, setCurrentTab] = useState<string>('schedules');
  const [selectedScheduleId, setSelectedScheduleId] = useState<string | null>(null);

  const [account, setAccount] = useState<models.AccountInfo | null>(null);
  const [relays, setRelays] = useState<models.RelayInfo[]>([]);
  const [startupError, setStartupError] = useState('');

  const [showOpenModal, setShowOpenModal] = useState(false);
  const [newlyCreatedSchedule, setNewlyCreatedSchedule] =
    useState<models.Schedule | null>(null);

  // Initial load
  useEffect(() => {
    const init = async () => {
      try {
        const [acc, rels] = await Promise.all([GetAccount(), GetRelays()]);
        setAccount(acc);
        setRelays(rels || []);
      } catch (err) {
        console.error('Error loading initial data:', err);
        setStartupError(String(err));
      }
    };
    init();
  }, []);

  const handleSelectSchedule = (identifier: string) => {
    setSelectedScheduleId(identifier);
    setCurrentTab('detail');
  };

  const handleScheduleCreated = (schedule: models.Schedule) => {
    setNewlyCreatedSchedule(schedule);
    setSelectedScheduleId(schedule.naddr || schedule.nevent);
    setCurrentTab('detail');
  };

  const handleBackToList = () => {
    setSelectedScheduleId(null);
    setCurrentTab('schedules');
  };

  if (startupError) return <main className="card" role="alert" style={{ margin: 32 }}>
    <h1>設定を安全に開けませんでした</h1>
    <p>{startupError}</p>
    <p>設定ファイルのバックアップとOSの鍵保管庫を確認してから、アプリを再起動してください。既存の鍵を新しい鍵で上書きする操作は行っていません。</p>
  </main>;

  return (
    <div className="app-container">
      <Navbar
        currentTab={currentTab}
        onSelectTab={(tab) => {
          setSelectedScheduleId(null);
          setCurrentTab(tab);
        }}
        account={account}
        relays={relays}
        onOpenScheduleModal={() => setShowOpenModal(true)}
      />

      <main className="main-content">
        {currentTab === 'schedules' && (
          <ScheduleList
            onSelectSchedule={handleSelectSchedule}
            onCreateNew={() => setCurrentTab('create')}
            onOpenModal={() => setShowOpenModal(true)}
          />
        )}

        {currentTab === 'create' && (
          <CreateScheduleView
            relays={relays}
            account={account}
            onCreated={handleScheduleCreated}
          />
        )}

        {currentTab === 'detail' && selectedScheduleId && (
          <ScheduleDetail
            key={`${selectedScheduleId}:${account?.pubkey}`}
            identifier={selectedScheduleId}
            account={account}
            relays={relays}
            onBack={handleBackToList}
          />
        )}

        {currentTab === 'relays' && (
          <RelayManager
            relays={relays}
            onRelaysUpdated={(newRelays) => setRelays(newRelays)}
          />
        )}

        {currentTab === 'account' && (
          <AccountManager
            account={account}
            onAccountUpdated={(newAcc) => setAccount(newAcc)}
          />
        )}
      </main>

      {/* Open by ID Modal */}
      {showOpenModal && (
        <OpenScheduleModal
          onOpen={(id) => {
            handleSelectSchedule(id);
          }}
          onClose={() => setShowOpenModal(false)}
        />
      )}

      {/* Newly Created Schedule Share Modal */}
      {newlyCreatedSchedule && (
        <ShareModal
          schedule={newlyCreatedSchedule}
          onClose={() => setNewlyCreatedSchedule(null)}
        />
      )}
    </div>
  );
};

export default function App() {
  return (
    <ToastProvider>
      <AppContent />
    </ToastProvider>
  );
}

# itustr (いつスター) - Nostr分散型日程調整アプリ

**itustr（いつスター）** は、Nostrプロトコルを活用したサーバーレス・分散型の日程調整GUIデスクトップアプリケーション（Wails + Go + React + TypeScript）です。

---

## 🌟 主な機能

1. **ホストによる日程候補のブロードキャスト (Kind 31923)**:
   - イベント名、説明、場所/配信URL、複数の候補日時スロットを設定。
   - 全体公開（パブリック）または特定ユーザー指定（`p` タグ招待）に対応。
   - 複数リレーへの同時ブロードキャスト。
   - `nevent1...`、`naddr1...`、Poll IDのワンクリック共有と定型文コピー。

2. **参加者による 〇・△・× の回答とリアルタイム集計 (Kind 31925)**:
   - 調整さん（Chouseisan）ライクな直感的なマトリクスマルチ調整表。
   - 〇（参加可 = 2pt）、△（未定・条件付 = 1pt）、×（参加不可 = 0pt）による回答。
   - 最多希望候補日時（最高スコア）の自動ハイライト（★ 最多希望バッジ）。
   - コメント入力機能（「19:30からなら参加可能」等）。
   - 回答時のコンフェッティ（紙吹雪）演出。

3. **リアルタイム・ライブ同期**:
   - Nostrリレーを常時購読し、他の参加者の回答や更新をリアルタイムに自動反映。
   - ユーザーが回答を再編集した場合も自動で上書き更新。

4. **Nostr鍵管理 & プロフィール**:
   - ワンクリックで新規鍵ペア（nsec / npub）を生成。
   - 既存の秘密鍵（`nsec1...` または 64桁Hex）のインポート。
   - プロフィール情報（名前、自己紹介、アバター画像）の編集および Nostr (Kind 0) への公開。

5. **リレー管理 & 接続テスト**:
   - 任意のリレー（`wss://...`）の追加・削除・有効化切替。
   - リアルタイムでの応答レイテンシ（Ping）測定と接続テスト。

---

## 🛠 技術スタック

- **Backend / Desktop GUI**: [Wails v2](https://wails.io/) + [Go](https://golang.org/)
- **Nostr Library**: `github.com/nbd-wtf/go-nostr` (NIP-01, NIP-19, NIP-52)
- **Frontend**: React 19 + TypeScript + Vite
- **Icons**: `lucide-react`
- **Effects**: `canvas-confetti`

---

## 🚀 起動・ビルド方法

### 開発モード (Live Development)

- **Linux (Fedora / Ubuntu 24.04+ / Arch 等、WebKitGTK 4.1 環境)**:
  ```bash
  wails dev -tags webkit2_41
  ```
- **Windows (WebView2 環境)**:
  ```bash
  wails dev
  ```
- **ブラウザ開発プレビュー**:
  開発サーバーが起動後、ブラウザで `http://localhost:34115` または `http://localhost:5173` にアクセスして開発できます。

### バイナリのビルド

- **Linux用バイナリのビルド (Wails / WebKitGTK 4.1)**:
  ```bash
  wails build -tags webkit2_41
  ```
  *(生成先: `build/bin/itustr`)*

- **Windows用実行ファイル (.exe) のビルド**:
  ```bash
  GOOS=windows GOARCH=amd64 go build -o itustr.exe .
  ```

---

## 📡 Nostrプロトコル仕様

| 種類 | Event Kind | 役割 | 主なタグ |
|---|---|---|---|
| **日程調整募集** | `Kind 31923` | ホストによる候補日時の提示 | `d`: pollId, `option`: slotId + label, `title`, `description`, `location`, `p`: 招待公開鍵 |
| **日程回答 (RSVP)** | `Kind 31925` | 参加者による 〇 / △ / × 回答 | `d`: `itustr_vote_<pollId>`, `a`: `31923:<hostPubkey>:<pollId>`, `p`: hostPubkey, `e`: pollEventId |
| **ユーザー情報** | `Kind 0` | プロフィール（名前、アバター等） | - |

---

## 📄 ライセンス
MIT License

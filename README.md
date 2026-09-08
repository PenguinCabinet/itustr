# itustr (いつスター) - Nostr分散型日程調整アプリ

**itustr（いつスター）** は、Nostrプロトコルを活用したサーバーレス・分散型の日程調整GUIデスクトップアプリケーション（Wails + Go + React + TypeScript）です。

セキュリティ強化版では、招待制の日程・回答を暗号化し、署名・公開鍵・回答先を検証します。共有には `naddr` / `nevent` を使用してください。Poll ID単独では主催者を特定できないため開けません。旧平文の日程は自動で非公開にはなりません。保存方式、移行手順、保護範囲と制約は [SECURITY.md](SECURITY.md) を参照してください。

---

## 🌟 主な機能

1. **ホストによる日程候補のブロードキャスト (NIP-52)**:
   - イベント名、説明、場所/配信URL、複数の候補日時スロットを設定。
   - 全体公開、または招待者・主催者向けに本文と回答を暗号化する招待制に対応。
   - 公開日程はカレンダー（31924）と候補ごとの日時イベント（31922/31923）として複数リレーに送信。
   - `nevent1...`、主催者公開鍵を含む `naddr1...` のワンクリック共有と定型文コピー。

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
- **Nostr Library**: `github.com/nbd-wtf/go-nostr` (NIP-01, NIP-19, NIP-44, NIP-52)。公開日程はNIP-52、暗号化招待制は独自拡張です。
- **Frontend**: React 19 + TypeScript + Vite
- **Icons**: `lucide-react`
- **Effects**: `canvas-confetti`

---

## 🚀 起動・ビルド方法

### 開発モード (Live Development)

Wails CLIとGoモジュールは **v2.14.0** に揃えてください。

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.14.0
wails version
```

`wails version` が `v2.14.0` であることを確認してから起動します。古いCLIの `wails dev` はgo.modのWailsをCLIと同じ版に書き換えるため、WebView2依存との型不一致を起こします。その場合はCLI更新後に `go get github.com/wailsapp/wails/v2@v2.14.0` と `go mod tidy` を実行してください。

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
| **公開候補一覧** | `31924` | カレンダー | `d`, `title`, 候補の座標を参照する複数の `a` |
| **公開日時候補** | `31923` | 時刻のある候補 | `d`, `title`, `start`/`end` (Unix秒), `start_tzid`, `D` (UTC日) |
| **公開終日候補** | `31922` | 日付単位の候補 | `d`, `title`, `start`/`end` (YYYY-MM-DD、終了日を含まない) |
| **公開回答 (RSVP)** | `31925` | 候補ごとの参加可否 | `d`, `a`: 候補座標, `e`: 候補の版, `p`: 候補作成者, `status`: accepted / tentative / declined |
| **暗号化招待制（独自拡張）** | `31923` / `31925` | 従来の日程・回答 | NIP-44封筒内に独自JSON |
| **ユーザー情報** | `Kind 0` | プロフィール（名前、アバター等） | - |

招待制日程の公開タグは `d` と `t` のみです。機密情報は宛先別のNIP-44暗号文に格納します。公開鍵・投稿時刻・イベント参照関係などのメタデータは公開されます。

公開イベントの本文は説明、RSVPの本文はコメントです。[NIP-52](https://github.com/nostr-protocol/nips/blob/master/52.md)のカレンダーを候補一覧として扱い、候補ごとのRSVPを調整表に統合します。この「複数候補からの日程調整」という解釈はitustrの仕様です。他クライアントでは各候補が個別の予定として表示される場合があり、暗号化招待制は標準NIP-52クライアントでは読めません。旧形式の日程は引き続き読み込めますが、自動で再公開・変換はしません。

---

## 📄 ライセンス
MIT License

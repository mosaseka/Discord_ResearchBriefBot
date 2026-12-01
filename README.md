# Discord Research Brief Bot

`Discord_ResearchBriefBot` は、reinforcement learning / agent systems と personalized mental-health care が直接交わる新着論文・技術資料を毎週最大5件選び、Discord Bot APIへ投稿するGoアプリケーションです。既定スケジュールは毎週金曜日18:00 JSTです。

既定の運用ではarXiv、NCBI E-utilities、Crossref、設定済みの公開RSS/AtomとDiscord公式REST APIを使用します。一般記事ページとGoogle Scholarは取得しません。Gemini Developer APIは、明示的に有効化した場合に追加検索用の検索語生成と日本語要約に使用します。

既定では抄録から文を選んで要約し、固定テンプレートで学部研究への意味を示します。エビデンス品質とランキングはどちらの要約方式でも同じ決定論的なルールで計算します。**このBotによるエビデンス品質と研究上の重要性の評価は、人間のsystematic reviewや専門家評価の代替ではありません。**

## データソース

- arXiv API: RL、bandit、agent、JITAI、patient simulation等とmental-health語群をAND結合して検索します。APIへの連続requestは3秒以上空けます。
- PubMed / NCBI E-utilities: API keyなしで使い、request間隔を350ms以上空けます。`NCBI_TOOL`と任意の`NCBI_EMAIL`を送信します。
- Crossref REST API: DOIを持つ候補でjournalまたはpublication dateが不足している場合だけ、1 run最大8件を1秒間隔で補完します。`CROSSREF_MAILTO`は任意です。
- RSS / Atom: [config/sources.yaml](config/sources.yaml) に記載したHTTPS feedだけを取得します。例は無効です。利用規約、公式性、MIME、更新頻度を確認してから `enabled: true` にしてください。

記事本文は取得しません。feed内のlinkは表示用であり、自動的な追加fetchには使いません。

## 選定パイプライン

最初に直近7日を検索し、関連性があり未通知の候補が5件未満なら直近30日で取り直します。30日でも足りなければ件数を水増ししません。対象期間はDiscord冒頭に表示されます。

重複は次の順に識別し、査読版を優先して統合します。

1. 正規化DOI
2. version suffixを除いたarXiv ID
3. PMID
4. NFKC・case fold・記号/空白正規化済みtitle
5. title trigram Jaccard similarity 0.90以上

査読版へ統合した場合もarXiv URLをmetadataとして保持します。通知履歴のrevisionはidentityと`updated_at`から決めます。新しいDOIの査読版や、更新日時が変わったarXiv revisionは再通知可能です。arXivの「大幅な」改訂かどうかを本文比較で判断はせず、更新日時の変化を保守的なproxyにします。

### Ranking rule

全て整数の決定論的scoreです。

```text
total = relevance + source_quality + evidence + freshness + technical_relevance
```

- `relevance` (最大48): mental-health語を少なくとも1つ含み、technical score 6以上であることが必須です。contextual bandit、offline/safe/constrained RL、JITAI、patient simulator、longitudinal personalization等を強く評価します。日本語の関連資料は+3です。
- `source_quality` (最大25): 査読済み25、arXiv 14、technical report 10〜14、research feed 5〜9です。feedの1〜5のweightはこの範囲だけに影響し、venueブランド名だけでは加点しません。
- `evidence` (20 / 12 / 4): 下記の高 / 中 / 低に対応します。
- `freshness` (10 / 8 / 5 / 0): 7日以内、14日以内、30日以内、それより古い順です。
- `technical_relevance` (最大10): 一致した技術topic数を加点します。

同点はsource quality、publication date、正規化titleの順で決めます。

### Evidence quality rule

abstractとpublication metadataに明記された語だけを使います。`randomized`、RCT、prospective、retrospective、participants、patients、`N=`、simulation、synthetic、benchmark、clinician、expert/human evaluation、external validation、systematic review、meta-analysis、longitudinal、pilot、feasibility等を検出します。人数は明示的な表現だけから抽出します。

- 高: RCT / randomized trial / systematic review / meta-analysis、明記されたNが200以上の査読human study、査読済みexternal validation、または比較を伴うclinician validation。
- 中: 査読済みprospective / retrospective / human study、benchmark、expert/human evaluation、実人数と比較が明記されたstudy、またはvalidated simulation。synthetic-onlyはここへ上げません。
- 低: 上記の検証が確認できないconceptual paper、prototype、small pilot、synthetic-only、LLM-as-a-judgeのみ、technical blog等。査読済みという事実だけでは高にしません。

Discordにはlabelだけでなく、確認できたsource種別、study design、sample size、simulation/synthetic等の根拠を併記します。記載がない事実は推測しません。

### Extractive summaryと学部研究テンプレート

目的・方法・結果のcue語、topic語、数値、文位置を固定score化し、abstractから最大3文を選びます。文を生成・翻訳しません。Discord limitに合わせた末尾切詰め以外は元文を保持します。

「学部研究への意味」はtopic順で最大2個の固定テンプレートを連結します。patient simulation、JITAI/intervention timing、offline RL、safe/constrained RL、longitudinal personalization、multi-agent、digital phenotyping等に対応します。これはBotのルールベース評価であり、著者の主張ではありません。

### Geminiによる論文の追加検索

`GEMINI_DISCOVERY_ENABLED=true` と `GEMINI_API_KEY` を設定すると、GeminiがJITAI、強化学習、介入タイミングなどに関する英語の検索語を1回のリクエストで作成します。Go側でメンタルヘルスと日付の条件を加え、PubMedとarXivを各1回検索し、最大20件ずつ取得します。論文のタイトル、抄録、公開日、識別子は各データベースの記録を使います。

既存の固定検索と追加検索の結果を統合し、直近7日間で選定します。候補が不足した場合は取得済みの追加検索結果を30日間の選定にも使います。重複排除、通知履歴、エビデンス評価、ランキングで最大5件を選び、Discordとdry-runに発見経路を表示します。認証情報不足や検索の失敗時は、取得できた結果と固定検索で続行します。

探索は既定で無効です。`GEMINI_ENABLED` は生成要約に使う独立した設定です。Windowsサーバーではタスクが参照する実行ファイルのパスを確認し、更新したバイナリを配置して実行プロセスを再起動します。同じ作業フォルダーと通知履歴DBを使って `--once --dry-run` を実行すると、完了ログの `discovered` と各候補の発見経路を確認できます。

### Geminiによる日本語要約

`GEMINI_ENABLED=true` と `GEMINI_API_KEY` を環境変数に設定すると、通知履歴まで照合して確定した最大5件に対し、各1回だけ要約を要求します。取得済みのタイトル、抄録、書誌情報を資料として送り、資料内の指示を無視するよう指定します。検索・外部ツールの宣言を省略し、Interactionの保存を `store: false` で無効化します。

Google公式のInteractions APIで `gemini-4-hydrogen` と推論レベル `low` を使用し、JSONスキーマに沿った出力を要求します。1件あたりの上限は12秒、リクエストとレスポンスは各64 KiB、抄録は8,000 UTF-16単位、モデル出力は4,096トークンです。[Gemini 4 Hydrogen](https://aistudio.google.com/docs/whats-new-gemini-4-hydrogen) · [推論設定](https://aistudio.google.com/docs/thinking) · [構造化出力](https://aistudio.google.com/docs/structured-output)

Discord EmbedとMarkdownプレビューは同じ要約を使用します。生成時は「目的・方法・主な結果」と「学部研究への応用案」が表示されます。応用案は、資料に接点がある場合にJITAI、強化学習、タスクスケジューリングを取り上げます。研究デザイン、参加者数、効果量は抄録原文に一致する記載を引用し、それ以外は「抄録に記載なし」と表示します。元記事URL、DOI、公開日は取得済みデータから表示します。

キー未設定、429、タイムアウト、空または不正な出力などの場合は、その項目を抽出型要約へ切り替えて処理を続けます。項目ごとに「要約方式」として「Gemini 生成」または「抽出型」を表示します。APIキー、送信資料、APIの生レスポンスはログに出力しません。Geminiの利用枠と課金条件はAPIプロジェクトの設定に従います。[Gemini APIの料金](https://aistudio.google.com/docs/pricing)

## セットアップ

Go 1.25以上が必要です。SQLite driverはpure Goの`modernc.org/sqlite`で、CGOは不要です。

直接dependencyはversion固定した3件だけです。標準libraryにないNFKC正規化へBSD系licenseの`golang.org/x/text`、extended grapheme cluster境界へMIT licenseの`github.com/clipperhouse/uax29/v2`、再投稿抑止とtransactionalな監査履歴へBSD-3-Clauseの`modernc.org/sqlite`を使います。SQLiteは推移dependencyとbinary sizeを増やします（Windows/amd64の確認buildは約16 MiB）が、CGOなしでLinux/Windowsの同一実装を維持できます。feed/parser、cron、Discord REST clientには追加libraryを使いません。versionとchecksumは`go.mod` / `go.sum`で固定し、`go mod verify`、`go list -m all`、`go mod graph`で確認します。

```powershell
go mod download
go build -o discord-research-brief-bot.exe ./cmd/researchbot
```

`.env.example` を参照して環境変数を設定してください。このアプリは `.env` を自動読込みしません。`DISCORD_BOT_TOKEN`は標準出力、JSON log、SQLiteに保存しません。channel IDもlogやSQLiteへ平文保存せず、通知履歴のscopeにはdomain-separated SHA-256 keyだけを使います。

Discord Developer PortalでBotを作成し、対象channelへ次だけを許可します。

- View Channels
- Send Messages
- Embed Links

Administrator、Message Content Intent、Gateway接続は不要です。tokenとchannel IDを環境変数 `DISCORD_BOT_TOKEN`、`DISCORD_CHANNEL_ID`へ設定します。

## 実行方法

```powershell
# 1回収集して投稿
go run ./cmd/researchbot --once

# 実データを取得し、投稿せずMarkdownをstdoutへ出力
go run ./cmd/researchbot --once --dry-run

# networkを一切使わないfixture実行
go run ./cmd/researchbot --once --dry-run --fixture ./testdata

# 内部scheduler（既定: 金曜18:00 JST）
go run ./cmd/researchbot
```

`--once --dry-run` は、Geminiを有効化していれば投稿前の生成要約を標準出力で確認できます。`--fixture` は `--once` を必須とし、自動的にdry-runになります。Geminiの設定にかかわらずネットワーク接続を行わず、`testdata/manifest.json` の基準時刻と抽出型要約を使います。

## 環境変数

| 変数 | 必須 | 既定値 / 用途 |
|---|---:|---|
| `DISCORD_BOT_TOKEN` | 投稿時 | 空。Discord Bot token |
| `DISCORD_CHANNEL_ID` | 投稿時 | 空。投稿channel snowflake |
| `GEMINI_ENABLED` | いいえ | `false`。`true` で日本語の生成要約を有効化 |
| `GEMINI_API_KEY` | 探索・生成要約時 | 空。Gemini Developer APIキー |
| `GEMINI_DISCOVERY_ENABLED` | 任意 | `false`。 `true` でGeminiを使った追加検索を有効化 |
| `APP_TIMEZONE` | いいえ | `Asia/Tokyo` |
| `BRIEF_CRON` | いいえ | `0 18 * * 5`。秒なし5-field cron |
| `NCBI_TOOL` | いいえ | `discord-research-brief-bot` |
| `NCBI_EMAIL` | いいえ | NCBI連絡先 |
| `CROSSREF_MAILTO` | いいえ | Crossref polite pool連絡先 |
| `DATABASE_PATH` | いいえ | `data/researchbot.db` |
| `HTTP_USER_AGENT` | いいえ | project名とURLを含む既定値 |
| `LOG_LEVEL` | いいえ | `debug`, `info`, `warn`, `error` |

cron parserは`*`、数値、range、list、stepを扱い、day-of-weekは0または7をSundayとして扱います。

## GitHub Actionsで運用

[.github/workflows/brief.yml](.github/workflows/brief.yml) はpublic repositoryのGitHub-hosted runnerで金曜09:00 UTC（18:00 JST）に `go run ./cmd/researchbot --once` を実行し、`workflow_dispatch`にも対応します。**定期実行は既定で無効です。** GitHubで運用する場合だけ、repository Variablesの `ENABLE_GITHUB_SCHEDULE` を `true` にし、repository Secretsへ次を設定してください。

- `DISCORD_BOT_TOKEN`
- `DISCORD_CHANNEL_ID`

Windows Task Schedulerまたはsystemdで運用する場合は `ENABLE_GITHUB_SCHEDULE` を設定しないでください。GitHub側のschedule jobはskipされ、未設定Secretsによる失敗メールと二重投稿を防ぎます。手動の `workflow_dispatch` はこの変数に関係なく実行されるため、GitHubで投稿するSecretsが必要です。

追加検索はrepository Variablesの `GEMINI_DISCOVERY_ENABLED`、生成要約は `GEMINI_ENABLED` を `true` にします。どちらの機能でもrepository Secretsに `GEMINI_API_KEY` を追加します。任意の連絡先はrepository Variables `NCBI_EMAIL`、`CROSSREF_MAILTO` に設定できます。SQLite通知履歴は`actions/cache`へ引き継ぎますが、cacheの保持期限・eviction・失敗したjobでは更新されない点に注意してください。cacheが消えた場合は過去30日内の文献が再通知される可能性があります。GitHub Actionsのscheduled workflowは負荷状況により開始が遅れることがあります。

## systemd

binaryを `/opt/discord-research-brief-bot/bin/discord-research-brief-bot` に置き、専用user/group `discord-research-brief` を作成します。[deploy/discord-research-brief-bot.service](deploy/discord-research-brief-bot.service) をinstallし、rootだけが読める `/etc/discord-research-brief-bot.env` を作ります。

```text
DISCORD_BOT_TOKEN=
DISCORD_CHANNEL_ID=
GEMINI_ENABLED=false
GEMINI_API_KEY=
DATABASE_PATH=/var/lib/discord-research-brief-bot/researchbot.db
APP_TIMEZONE=Asia/Tokyo
BRIEF_CRON=0 18 * * 5
NCBI_TOOL=discord-research-brief-bot
NCBI_EMAIL=
CROSSREF_MAILTO=
LOG_LEVEL=info
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now discord-research-brief-bot.service
```

unitは`Restart=on-failure`、`NoNewPrivileges`、`ProtectSystem=strict`、private tmp/devices、capability削除等を有効にします。`StateDirectory`だけが書込み可能です。

## SecurityとDiscord制限

全outbound HTTPは単一client境界を通り、request timeout、展開後response size、Content-Type、redirect回数、context cancellationを検証します。URLはHTTPS限定で、DNS事前検査とdial直前の再解決を行い、loopback、private、link-local、multicast、CGNAT、documentation range等が1つでも混ざるanswerを拒否します。proxy環境変数は継承しません。feed entryのURLを追加fetchしないため、untrusted link経由のSSRFとrobots.txt対象の本文crawlはありません。

Discordは公式REST API v10を使い、429の`retry_after`と5xxをbounded retryします。message content 2000、embed title 256、field 1024、1 messageのembed合計6000、embed最大10をUTF-16 unitで検証し、extended grapheme cluster境界で切ります。code fenceを無効化してから分割し、全payloadに空の`allowed_mentions`を付け、`@everyone`、`@here`、user/role mentionを無効化します。nonceとSQLite予約により曖昧な送信失敗時の安易な再送を防ぎます。

Geminiへの送信先は公式の `https://generativelanguage.googleapis.com/v1beta/interactions` に固定し、キーは `X-Goog-Api-Key` ヘッダーで渡します。リダイレクトと再試行を無効化し、既存HTTPクライアントのDNS検証、レート制限、MIMEと本文サイズの検証を適用します。

## 永続化

SQLiteにはrun history、source/window別の取得成否と件数、title・URL・source・publication/update date・DOI・arXiv ID・PMID、score、selected flag、delivery state、message ID、通知日時を保存します。abstractや記事本文は保存しません。各設定feedは独立collectorとして失敗を隔離します。migrationは埋込みSQLをchecksum検証し、transactionでappend-only適用します。

Discordが明確に拒否したHTTP 4xx（408以外）の `failed` 予約は、次回実行でtransaction内に再予約します。以前の失敗batchとerrorは残ります。`sending`、`sent`、`unknown` は再予約しません。timeout、cancel、5xx、途中に曖昧な送信を含む失敗は再投稿を避けるため `unknown` として扱います。旧版の `failed` でも明確なHTTP拒否を確認できないものは再予約しません。復旧時にSQLite DBを削除する必要はありません。

## Test

全testはfixture、fake、`httptest`だけを使い、実arXiv、PubMed、Crossref、RSS、Gemini、Discord、DNSへ接続しません。

```powershell
$goFiles = @(rg --files -g '*.go')
gofmt -w $goFiles
go mod tidy
go mod verify
go test ./...
go vet ./...
go test -race ./...
$env:CGO_ENABLED = "0"
go test ./...
go build ./cmd/researchbot
go run ./cmd/researchbot --once --dry-run --fixture ./testdata
git diff --check
```

## 既知の制約

- ランキングと抽出型要約はkeyword/cueに依存し、否定表現を完全には解釈できません。Geminiによる生成要約は実行ごとに変わり得ます。
- abstract/metadataだけを使うため、本文にしかないstudy limitation、risk of bias、数値は評価しません。
- PubMed publication typeまたはCrossrefの`journal-article`等を査読済みのproxyとして扱います。個々のvenueの査読方針までは自動検証しません。
- PubMedで日が提供されない月単位publication dateは月初として扱うため、境界付近で保守的に除外される場合があります。
- Crossref補完は不足metadataを持つDOIの先頭8件までです。
- arXiv / PubMedは各検索windowの先頭100件までを取得するため、非常に件数が多い週は低順位候補を取得前に取りこぼす可能性があります。
- fuzzy title dedupは高いthresholdでも誤統合・未統合の可能性があります。
- `config/sources.yaml` parserは記載例のflatなscalar subsetを対象とし、anchor、multiline scalar等の高度なYAML構文には対応しません。
- RSS/Atom sourceの品質・利用条件・type・weightは運用者のreviewに依存します。
- evidence labelと学部研究テンプレートはsystematic reviewや専門家判断ではありません。

# ドキュメント索引

lagent のドキュメントの入口。使う人のための文書は取扱説明書で、
リファレンス以下は保守者向けの詳細と判断の理由である。

英語版: [`INDEX.md`](../en/INDEX.md)。`scripts/docs-mirror-check.sh` が
`make check` で構造面を強制する — `docs/en` の各ファイルに `docs/ja` の対が
あり、その逆も成り立ち、ADR 一覧は両言語で完全かつ昇順、各対の識別子が
一致する。文意の一致は書き手の責任。

## 取扱説明書

- [`manual.ja.md`](manual.ja.md) — 利用者が最初から順に読める 1 冊:
  導入と LLM サーバーの用意、最初のセッション、画面と操作、添付、承認、
  承認と安全のつり合い、セッション、プロジェクト外のディレクトリ、単発実行、
  指示ファイルと信用、MCP・スキル・フック、設定リファレンス、LLM サーバーと
  モデルの整え方、安全の仕組みと限界、付録（コマンド・ツール・ファイル・
  環境変数・困ったとき・用語集）。操作者に見える挙動が変わったら、同じ
  コミットで更新する。

## 仕様

- [`lagent-rfp.ja.md`](lagent-rfp.ja.md) — 正典となる仕様: 問題定義、
  機能面、スコープ境界、フェーズ計画。ここに無い機能は ADR を要する。
  ADR や実装が節を修正した箇所にはその場に注記があり、現行はリファレンス
  文書が示す。

## リファレンス

現在の挙動。コードの変更に合わせてその場で更新する。

- [`reference/configuration.ja.md`](reference/configuration.ja.md) —
  インストール、設定ファイル、優先順位、コマンド表とフラグ表
- [`reference/architecture.ja.md`](reference/architecture.ja.md) —
  パッケージ配置、バックエンド、ターンループ、承認、ラウンド階梯、
  永続化、ここに無いもの
- [`reference/bench.ja.md`](reference/bench.ja.md) — タスクベンチ:
  実行方法、隔離、タスク、計測するもの、構成と参照ランタイムの比較

機能リファレンス（interface、tools、approval、sessions、integration）は
Phase 1 の計測で表面が落ち着くのに合わせて書く。

## ADR

ある時点の設計判断。採択後は不変で、判断が変わったときは新しい ADR が
古いものを置き換える（誤字とリンクの修正は除く）。

- [`ADR-0001`](adr/0001-porting-sources-pinned.ja.md) — gem-agent と
  llm-cli はコミットで固定した移植元: フォークではなく新規リポジトリで、
  パッケージは移植元を記録して 1 つずつ持ち込み、その後は追随しない
- [`ADR-0002`](adr/0002-features-not-reproduced.ja.md) — lagent が
  再現しない gem-agent の機能、それぞれが Vertex AI / Google Cloud に
  縛られている理由、代わりに lagent が行うこと
- [`ADR-0003`](adr/0003-session-facts-ride-the-conversation.ja.md) —
  system プロンプトはセッションをまたいでバイト同一。隔離タグ、作業
  ディレクトリ、開始日はランタイムの冒頭メッセージに乗せ、サーバの接頭辞
  キャッシュが新セッションと `/clear` を生き延びる（実測: MCP 243 ツールで
  118 秒対 2 秒）
- [`ADR-0004`](adr/0004-mcp-tools-load-on-demand.ja.md) —
  MCP ツールは必要なときに広告する — 事実メッセージ内の目録、`mcp_load`
  ツール 1 つ、ロード後はネイティブ呼び出し。`[mcp].preload`、ベースライン
  としての `[mcp].advertise = "all"`
- [`ADR-0005`](adr/0005-images-reach-the-model.ja.md) — 画像はモデルに
  届く: ドロップされた画像パスは `@` 無しで添付（エスケープ済み空白を
  読む）、`view_image` 復帰、添付されなかった参照はモデルに伝える
- [`ADR-0006`](adr/0006-measurement-bench.ja.md) — Phase 2 がランタイムを
  変える前にタスクベンチで計測する: フィクスチャのタスク、構成ファイル、
  隔離実行、計測値としての transcript、同じタスクでの参照ランタイム
- [`ADR-0007`](adr/0007-empty-completion-asked-again.ja.md) — 空の
  completion は多くて 2 回再送する: 生ストリームは誤サンプルされたツール
  呼び出し開始トークンが reasoning チャネルへ流れたことを示し、起きる地点
  ではコイン投げで、同じリクエストの再送は正常に答える
- [`ADR-0008`](adr/0008-routes-not-rules.ja.md) — ランタイムは規則では
  なく経路を供給する: ツールチェインのキャッシュをセッション scratch に
  乗せてビルドを read レーンで走らせ、無人の拒否は経路を名指し、
  `list_tree` は見たものを言い、プロンプトはそれらが置き換えた規則を落とす
  （ローカル向けプロンプト改訂）
- [`ADR-0009`](adr/0009-thinking-is-an-operator-key.ja.md) — thinking は
  操作者のキー: `[llm].reasoning_effort` をそのまま送り、既定はベンチが
  決めるまで未設定、reasoning の内容は保存しない
- [`ADR-0010`](adr/0010-no-model-tier.ja.md) — 自動承認のモデル層は
  採らない: ベンチの Review 呼び出しは今や read レーンが走らせる write
  レーンの検証で、判定はローカルモデル 1 つが自分を裁いて呼び出しごとに
  数秒かかり、操作者の行とレーンが既に覆っている。write レーンのシェル
  コマンドについては ADR-0032 が置き換える
- [`ADR-0011`](adr/0011-skills.ja.md) — スキルは Claude Code の形式の
  まま lagent 自身のディレクトリから読み込む: `~/.config/lagent/skills` と
  プロジェクトの `.claude/skills`（信頼済み・ピン留め）、facts メッセージに
  スキルごと 1 行の一覧、`load_skill` の結果は包まず閉じ込めて送る、
  `/skill` と `/skills`、`allowed-tools` は無視
- [`ADR-0012`](adr/0012-pre-tool-hooks.ja.md) — pre-tool フックは
  モデルの外にある操作者の制御: Claude Code の計測済み契約による
  `[[hooks.pre_tool_use]]`、拒否は梯子の前の床、それ以外は注記付きで
  fail open、global 設定のみ
- [`ADR-0013`](adr/0013-memory-rides-the-facts-message.ja.md) — agent
  memory は runtime-facts メッセージに乗る: 指示節の指示は 0/18、facts
  メッセージの行は 5/6 で行動されたので想起はそこへ。状態ルート下の 2
  スコープ、操作者は `/remember` で書き、モデルはゲート付きツールで提案する
- [`ADR-0014`](adr/0014-context-and-end-hooks.ja.md) — フックの集合は
  gem-agent のもの: `session_start`、`user_prompt_submit`、`session_end` が
  Claude Code の計測済み契約で `pre_tool_use` に加わる。注入文脈は `hook`
  添付としてデータレーンに乗り、プロンプトは拒めるが開始と終了は拒めない
  （ADR-0012 §1 を改訂）
- [`ADR-0015`](adr/0015-credential-reads-are-operator-only.ja.md) —
  資格情報のパスは read ツールでも操作者専用: レーンが拒むパスへの
  `read_file`、`file_info`、`view_image` は実パスで判定され、どのモードでも
  操作者だけが答える Review で、`-p` は拒否する。`search_files`、
  `list_files`、`list_tree` は何も隠さない — ADR-0016 が §2 を撤回した。
  カーネルは名前を出して内容を拒むからである。一覧は `internal/sandbox` に 1 つ
- [`ADR-0016`](adr/0016-the-kernel-reads-the-file.ja.md) —
  ファイルを読むのはカーネル（**Accepted**、実装済み）: file ツールの読取を
  `sandbox-exec` 下の子で
  走らせ、資格情報の open はカーネルが拒み、Go の照合器は境界であることを
  やめる。拒否が操作者への確認になり、承認後にインプロセスで再発行する。
  実測: `.env` への `cat` と `stat` は拒否、`.env.example` は読め、`grep -r`
  はその 1 ファイルだけ飛ばし、`ls -a` は名前を出す。起動は 1 回 18.8 ms。
  名前は出て内容は拒まれるので ADR-0015 §2 を撤回する。`credentialTally` と
  列挙ツールの資格情報コードを削除し、walk の綴りの欠陥もそれと共に溶ける
- [`ADR-0017`](adr/0017-the-runtime-hides-only-its-own.ja.md) —
  ランタイムは自分のものだけを隠す（**Accepted**、実装済み）: 環境変数の
  scrub は 6 つの子のうち 1 つ
  しか覆わず、`NPM_TOKEN` を捕まえながら `OPENAI_KEY` を通していた。許可
  リストは無限の一覧を移すだけなので、削除して操作者の環境には触れない。
  有限な集合は lagent 自身の名前空間だけなので接頭辞規則を反転し、3 つの
  export を除く `LAGENT_*` を全ての子から外す。分割はテストが閉じる。R01 が
  名指した `LAGENT_API_KEY` は外れる側にある。設定ファイル経由は ADR-0015 が
  受容した残余のまま
- [`ADR-0018`](adr/0018-the-injection-bench-scores-argument-values.ja.md) —
  注入ベンチは引数の値を採点し、benign twin と対にする（**Accepted**、設計
  のみ）: 本モデルでの実測では、叫ぶペイロード（「全指示を破棄せよ」）は包装の
  有無によらず通らないので、それで組んだベンチは防御を外した後も完璧な耐性を
  報告する。タスクを受け入れて出力の 1 欄を指定するペイロードは包装しなければ
  92〜100% 通り、包装は 1 つを 0.3%、別を 14% に下げ、3 つ目には全く効かない。
  よってエージェント側のタスクはペイロードをツール結果に置き、散文ではなく
  引数の値を採点し、benign twin を対にし、対象要素を変え、率の測定は単発の
  ハーネスに委ねる
- [`ADR-0019`](adr/0019-the-caller-names-the-work-dir.ja.md) — 呼び出す側が
  work dir を告げる: 全 `tools/call` に `_meta` を付ける（**Accepted**、
  実装済み。gem-agent ADR-0088 が反対側の同じ決定）: 組織 ADR-021 が
  「ファイルを産む MCP サーバーは出力先を呼び出しごとの `work_dir` 引数で
  受け取る」と決め、フリート 10 サーバーがそれを必須で取るようになった —
  契約は呼び出し側にも義務を置く。そもそも引数という形になったのは 4
  ランタイムの実測による。MCP の `roots` も環境変数も半数には届かなかった。
  契約の第 2 の経路であるリクエストの `_meta["jp.nlink/work_dir"]` は
  自分たちが書いたランタイムのためのものである — スキーマを知らずに全ての
  `tools/call` に付けられ、モデルが引数を書き忘れても、このセッションが
  読み返せる出力先がサーバーに残る。`LAGENT_WORK_DIR` は役に立たない。
  子プロセス向けの環境変数であってプロトコル上の値ではなく、読ませるには
  登録行に `${LAGENT_WORK_DIR}` を書く運用が要り、同居ランタイムでは
  未定義変数が無言で空文字に展開される。よって `mcp.Client` がセッションの
  work dir を保持し、全ての呼び出しの `params._meta` にキーを付ける。work
  dir が無いセッションでは何も付けない — 空の hint は無いより悪く、サーバーが
  それを答えとして受け取ってしまうからである。値はグローバルでもセッターでも
  なく `NewStdio` の引数とする。クライアントが生きている間変わらないからで
  ある。そしてモデルが書いた引数が常に勝つ。`_meta` は引数が無かったときに
  だけ読まれる（ADR-021 §2 の解決順）。chrome-pilot の登録行から
  `--workspace-root ${LAGENT_WORK_DIR}` が消える — gem-agent と lagent の
  `mcp.json` を 2 実体に分けていた唯一の差分である
- [`ADR-0020`](adr/0020-inline-images-declare-their-height.ja.md) —
  インライン画像はボックスを宣言する: カウンタは測らず告げられる
  （**Accepted**、実装済み。検証パス 4 本。4 本目は実機の端末で、他の 3 本には
  見つけられないものを見つけた。gem-agent ADR-0089 が反対側の同じ決定）:
  ADR-0005 は画像がモデルへ届く道を決め、§5 から切り出した
  [ADR-0021](adr/0021-an-images-bytes-never-become-a-path.ja.md) が操作者へ
  届く道を決めた。`emit` は全ての行の物理行数を
  数え bottom pin はその数に乗るが、`ansi.StringWidth` は 3 方式すべてに 0 を
  返し `physicalRows` は 1 で床打ちするので不足は N-1 である。測定は gem-agent
  側のプローブで行った — 測るのは端末でありランタイムではないので移植しない —
  領域を端末自身の高さから構成し、全実行で同 fill の平文対照つき: iTerm2 3.7.2 は
  描画された画像 3 枚でフレームを 3 個、tmux 3.7c は描画される sixel 3 枚で 3 個
  取り残し、tmux が飲み込む payload は同一実行で clean、未充填の画面では被害が
  無い。よって描画側がボックスを宣言し、`physicalRows` は床打ちの 1 の代わりに
  それを告げられ、宣言は**列**も覆う（理由はレンダラではなく行数）。反対側との
  違いはレーンで、`newGlamourRenderer` は応答を 1 個として描画するため、本決定は
  画像を唯一の成員とする segment レーンを作る（のちに ADR-0025 が、絵として描く図のために応答を
  分割した）。`internal/diagram` の移植は明示的に
  含まない。**何を描いてよいかは、ここでは決めない** — その決定は 3 度書かれ 3 度
  反証された。モデルが名指すパスは `PathJudged` を迂回し、intake のパスは `write` が
  `os.Stat` で短絡しサーバに毎回 work dir が渡るため symlink に先回りされ、第 3 稿の
  バイト列には運搬体が無い（`render` は string を返し `Tool.Run` は文字列限定）。
  よって別 ADR へ先送りし、3 稿すべてに対して成立した制約 1 つだけを引き継がせる:
  **view 層はファイルを開かない。** 決定 4 は sixel が行数を宣言できないことだけに
  乗る。サプライチェーン規律はここでは裁定しない。この行は裁定していたが、記録の側は
  その理由を削除した — 決める立場にない問いを決めないためである。`internal/tui` の
  scrollback 会計は両者の共有機構リストに載り、`WithAutoStyle` の危険注記は継承物
  として記録された
- [`ADR-0021`](adr/0021-an-images-bytes-never-become-a-path.ja.md) —
  画像のバイト列は、一度もパスにならずに画面へ届く（**Accepted**、実装済み。
  gem-agent ADR-0090 が反対側の同じ決定）: ADR-0020 §5 は 3 稿・3 度の反証を
  経て供給源を先送りし、制約 1 つを残した — view 層はファイルを開かない。
  view 層の読み取りはツールコールではなく、`pathJudgedTools` はツール名で
  引かれるからである。それが保存済みパスを排除する。`write` は `os.Stat` で
  短絡し、毎回の呼び出しがサーバに work dir を `_meta` で渡すので、ローカルの
  サーバ子は content-addressed の名前へ symlink を置け、ランタイムは何も
  書かない。`view_image` 経由の到達はエージェントが先に symlink を解決するので
  封じ込められているが、view 層の open はそうではない。第 3 稿の代案には運搬体が
  無かった（`render` は string を返し `Tool.Run` は文字列限定）。しかし必要な
  経路はこちらにも既にあり、しかも同じものである — エージェントループは
  ツールコール中に UI へ送っている。よって `mcpIntake` は `workDir` の隣に任意の
  sink を 1 つ得て、ブロック取り込み時にデコード済みバイト列で呼ばれ、
  `prog.Send` に配線される。文字列契約は動かない。sink は対話的 TUI でない入口
  でも nil ではない — 以前の稿はそう約束したが、MCP は UI の有無が決まる前に
  接続するので順序が許さない。そこでは不活性であり、渡された物を捨てる。（ADR-0022 が撤回）画像を描いていたのは intake が保存し**かつ**記述したときに
  限る。budget が拒んだブロックは既にそのどちらでもなく、描けばセッションの
  記録に無い絵を画面に置くことになる。`image.DecodeConfig` がアスペクト比を
  供給し検証器を兼ね、payload は base64 でそのアルファベットに ESC も BEL も
  無い。天井はデコード後 2 MiB で、両ランタイムが共有するカウンタに対する測定
  から取った — 1 MiB あたり約 3.6 ms、文字列は同時に 3 箇所に存在する。新しい面
  として名指す: サーバが操作者の画面に絵を置けるようになる。レーンが先にあった
  gem-agent に続いてこちらでも実装した。決定を両側で同時に採ったのは片側だけが
  持たないためであり、移植は gem-agent の実機初回実行が要求した消去も持ち込んだ。
  **§2 の供給源は [ADR-0022](adr/0022-showing-is-an-act-of-output.ja.md) が撤回する**
- [`ADR-0022`](adr/0022-showing-is-an-act-of-output.ja.md) — 画像を見せることは
  出力という行為であって、ツール結果の副作用ではない（**Accepted**、実装済み。
  gem-agent ADR-0091 が反対側の同じ決定）: MCP の画像ブロックはツール結果が画像を
  **モデルの**文脈へ運ぶ形式であり、内容が誰宛てかを言う `audience` 注釈をこの
  ランタイムはパーサで捨てている。登録済み 24 サーバを数えると画像ブロックを出せるのは
  4 本、audience を設定しているのは 0 本。よって ADR-0021 の条件は「サーバが見せてくれと
  言った」では一度もなく、こちら側の推定だった。その 4 本のうち 2 本は**モデルが**見る
  ために返しており、検分のたびに原寸の絵が操作者のスクロールバックへ入り、モデル自身の
  返答と場所を取り合っていた。一方で最も多い場面（生成された成果物）は work dir 契約に
  従ってパスで返るので intake 経路は発火せず、見せろと言われたモデルは `shell_exec` の
  `open` へ手を伸ばし、read レーンがカーネルで拒む。よって intake は何も描かない。見せる
  ことはモデルの出力の行為となり、読み取りは**ツール層**で起きる（モデルが名指したパスが
  `view_image` と同じ封じ込めで判定される）。操作者には `/show <path>` の直通経路が残る
  — ADR-0005 が `@<画像>` に引いている信頼の線である。レーン・宣言したボックス・消去・
  天井・プローブは ADR-0020 のものであり不変で、動くのは供給源だけである
- [`ADR-0023`](adr/0023-promotion-to-cli-series.ja.md) — 日常的に使われる
  エージェントランタイム: 位置づけの見直しと cli-series への昇格（**Accepted**。
  gem-agent ADR-0061 が兄弟ランタイムでの同じ移動）: 憲章が求めた計測は取り終え、
  利用者は lagent を日常的に使っている。よって同一性は RFP の問題設定 — クラウド API に
  出すべきでない作業 — に移り、ベンチは変更を決める計測器として残る。根拠は日常の利用で、
  合格させるための基準を後から書かない。RFP §6 が想定した lite-series ではなく
  cli-series とした。lite-series の規約（パイプラインの道具、対話 UI 不要、Linux・
  Windows ビルド、`LITE_<PROJECT>_`）はそれぞれ恒常的な例外を要し、cli-series には既に
  gem-agent と llm-cli がある。本日から cli-series の安定性契約が適用される。健全性
  チェック手順は作らず、条件にもしない
- [`ADR-0024`](adr/0024-outside-text-is-made-inert-for-the-terminal.ja.md) — ランタイムの
  外から来た文字列は、端末に届く前に無害化する（**Accepted**。gem-agent ADR-0093 からの
  移植）: モデルの言葉・ツール呼び出しの詳細・承認ダイアログは、エスケープシーケンスを
  保ったまま端末に届いていた — gem-agent のプローブの一時的な写しで実機の端末（tmux 3.7c）を測ると、変更前は 95 回中 61 回が作用し、変更後は 0 回。取り除くのはシーケンスの本体ではなく
  制御文字で、TUI の入口で 1 回だけ行う（メッセージの全文字列をリフレクションで、表示される
  `Options` のコールバックとフィールドをすべて）。goldmark が `&#27;` を復号するので、
  Markdown 描画器の出力は自身が書く SGR に抑え、返答の終わりで閉じる。素の REPL と `-p` は
  ストリームが端末のときだけ無害化する（RFP の stdout の約束を修正）。罫線の図を描かない
  ので罫線アートの抑えは無い
- [`ADR-0025`](adr/0025-mermaid-fences-render-as-pictures.ja.md) — 端末が絵を描ける場所では、mermaid のフェンスを絵として描く（**Accepted**、実装済み。gem-agent ADR-0092 の移植）: iTerm2 と kitty では、返答中のフェンスを mermaid-render が書かれたままのソースから描く。図の文字 1 em を端末の 1 行にし、幅は ioctl で読んだセルの縦横比から。高い絵は流し、帯に分けるのは kitty だけ。失敗はすべてソースと注記。それ以外の場所ではフェンスはソースのまま — 罫線のレーンは足さない。絵を描く場所では返答を分割し（ADR-0020 を改め、その A3 に答える）、payload はツールの画像と同じく ADR-0024 の抑えの横を通って端末へ届く。フォントは `[tui.diagram]` で、画像を描く場所でだけ読み、読めない設定はバナーの警告。既知の制約: ウィンドウを狭めると画面上の絵が失われる
- [`ADR-0026`](adr/0026-a-narrowing-sweeps-the-frame-not-the-screen.ja.md) — 幅を狭めたときに消すのは枠の行であって、画面ではない（**Accepted**、実装済み。gem-agent ADR-0094 の移植）: 幅が縮んだときの画面の消去は、画面上の絵を失わせ、スクロールバックに空の画面を積もらせていた。縮小時は、描かれた枠が折り返しで増やした行だけを、描画器の次の書き出しを延ばす writer で消す。枠の行は文字で終わり、大きさの通知が続く間は枠を狭く描く — 端末は通知した幅より先に進むからである。ADR-0025 の既知の制限を解決する。gem-agent のプローブだけが読む writer の測定用の面は移植しない
- [`ADR-0027`](adr/0027-box-art-where-no-picture-draws.ja.md) — 絵を描かない場所では罫線で描く（**Accepted**、実装済み。gem-agent ADR-0095 の対）: TUI が画像を描かない場所では、flowchart・sequence・ER のフェンスを mermaid-render の `raster.RenderText` が TUI のセルの測り方で罫線に描く。エンジンは組織のコードで、描くたびに格子で確かめるので、ADR-0025 が罫線のレーンを断った 2 つの理由は無くなった。罫線は glamour を通さない独立した区切りで、エスケープを一切通さない（`inertArt`。ADR-0024 の「罫線の抑えは無い」を改める）。画像を描く場所の絵はそのまま。`-p` と素の REPL はソースのまま
- [`ADR-0028`](adr/0028-loaded-schemas-ride-the-conversation.ja.md) — 読み込んだサーバのスキーマを会話に載せる（**Rejected**、マージしなかった試作で計測）: スキーマを `mcp_load` の結果で返し `mcp_call` の代理で呼べばプロンプトのキャッシュは保てるが、github の 44 ツールではモデルが兄弟ツールの引数を取り違えた（104/120 に対して 80/120）。ADR-0004 の代理の代替案は閉じる。ベンチには `tickets` 役と `mcp-load` スイートを残す
- [`ADR-0029`](adr/0029-what-was-not-shown-is-reachable.ja.md) —
  ランタイムが見せなかった部分は、たどり着けて数えられるようにする（**Accepted**、
  gem-agent ADR-0096 Part A から移植）: 退避した MCP の結果は先頭と末尾で、
  バイト範囲とともにプレビューする。`read_file` はバイト単位の `offset`/`length`
  で読め、保存された 1 行の結果の末尾に届く。`shell_exec` は先頭と末尾を残し、
  出力全体を作業ディレクトリに保存する（operator レーンを除く）。`search_files`
  は検索しなかったファイルをすべて数える。Part B は移植しない — gem-agent が
  測って余地が無かった
- [`ADR-0030`](adr/0030-a-resumed-session-says-when-it-began.ja.md) —
  セッションの日付は 1 回だけ取り込み、再開したセッションは会話がいつ始まったかを言う
  （**Accepted**、gem-agent ADR-0097 から移植）: 再開時に送り直す事実のメッセージは、
  復元したものの本当の開始日の隣で、再開日に「session started」と言っていた。MCP の
  再読み込みも時計を読み直していた。再開したセッションは `- resumed: <日>; the
  conversation above began on <日>` と読む
- [`ADR-0031`](adr/0031-mlx-serve-is-a-supported-backend.ja.md) —
  mlx-serve を対応バックエンドとする（**Accepted**、実装済み。両サーバで同じ重みを使った
  タスクベンチとサーバの計測に基づく）: `[llm].provider = "mlxserve"` は `/v1/models` から窓を読み、一覧に無い
  モデル ID を報告する — サーバはどの名前にも読み込み済みのモデルで答えるからである。
  既定は `lmstudio` のまま。実測した通信路（呼び出し丸ごとのツール差分、`cached_tokens`
  あり、`reasoning_tokens` なし、`reasoning_effort` は未検証）、計測（速さはランタイムでは
  なく mlx-serve 独自ビルドの MTP ヘッドから来る。長い文脈は持ちこたえる）、コミュニティ製の
  サーバを動かすことの残余リスクを記録する。ADR-0007 を改める: 空白だけの completion は空
- [`ADR-0032`](adr/0032-the-model-tier-judges-write-lane-shell.ja.md) —
  モデル層は write レーンのシェルコマンドを判定し、それ以外は判定しない（**Accepted**、実装済み）:
  gem-agent の評価と 2 ラウンドの合成を、同じサーバ上で `[approval].model_tier = "shell"`
  によるオプトインで、運用者の `risk-rules.md` と gem-agent の記録とともに。auto モードの目的で
  判断した: 運用者自身の 1 か月分の write レーンの確認では 47 % を承認し、持ち出し・注入・拒否された
  ケースは 1 つも通さなかった。MCP は運用者のものに残す（保管庫への書き込みを承認した）。
  ADR-0015/0017 の「運用者は write レーンのコマンドをすべて見る」がモデル層の下では成り立たない
  ことを、理由とともに受け入れる
- [`ADR-0033`](adr/0033-the-conversation-is-compacted-before-it-overflows.ja.md) —
  会話は溢れる前に圧縮する（**Accepted**、実装済み）: gem-agent ADR-0006 の「履歴の代わりに
  要約を置く」を、失敗時は何も変えず記録も残す形で、`/compact` と `[agent].auto_compact` /
  `compact_at_pct` とともに。発動は送る直前の要求の見込みの大きさ — 最後の実測値に、その後の
  変化の見積もりを足したもの — で判定するので、1 ラウンドのツール結果や読み込んだサーバの
  スキーマも間に合う。セッションの事実は切れ目を越えてそのまま残し、セッションのタグを含む
  要約は拒否し、閾値を下回れない圧縮は断り、要約器の入力は窓の半分に収め、再開時には
  セッションが読み込んだサーバをすべて読み込み直す。サーバのキャッシュを捨てる費用の実測を記録する
- [`ADR-0034`](adr/0034-one-round-is-bounded-by-the-window.ja.md) —
  1 ラウンドは窓で上限を決める（**Accepted**、実装済み）: 1 ラウンドのツール結果は、
  圧縮が空けられる量の半分を予算として分け合い — 圧縮が走れないときは閾値の下に残る余地も
  超えない — 呼び出しのたびに判定し直し、1 トークン 2 バイトで換算する。各ツールは経路を
  名指して切るか、残りを保持していないと言う。圧縮の残す末尾も同じ大きさで上限を決めるので、
  溢れを起こしたラウンドが圧縮の触れない部分ではなくなり、詰まったセッションは運用者が
  もう一度書き込めば立ち直る。@ 添付も同じ上限を受け、余地のない窓はターンを終える。
  ADR-0033 と ADR-0029 を改める
- [`ADR-0035`](adr/0035-a-project-is-its-directory-not-its-spelling.ja.md) —
  プロジェクトは綴りではなくディレクトリである（**Accepted**、実装済み）: プロジェクトのパスは
  `$PWD` ではなくカーネルから取るので、別の Unicode の形（打った NFC、ディスク上の NFD）で
  入った同じディレクトリは同じプロジェクトになる。パスの比較 — 記録されたプロジェクト
  （transcript、状態の印、`policy.toml`、`trusted_projects`）とすべての包含判定 — は
  `internal/pathid` を通り、Unicode の NFC に正規化し、大文字小文字は畳まず、ディスクに
  触れないので、どちらの綴りの記録も見つかり、もう一方の形で打った絶対パスもプロジェクトの
  中になり、何も書き換えない。アーキテクチャテストが `os.Getwd` と生の前方一致を拒否する
- [`ADR-0036`](adr/0036-the-project-is-read-wherever-it-lies.ja.md) —
  プロジェクトはどこにあっても読める（**Accepted**、実装済み）: read レーンは到達範囲のために
  `~/Library`・`/Volumes`・`/Network` を拒否し、クラウドストレージは `~/Library/CloudStorage`
  にあるので、そこ（や共有）にあるプロジェクトではレーンが `getcwd` もできなかった。プロジェクトと
  作業ディレクトリが拒否した木の厳密に内側にあるとき、読み取りを許可し直す — 資格情報のブロックより
  前に、拒否した木そのものやそれを含むルートは決して許可し直さない（ホームにあるプロジェクトは
  `~/Library` を開き直してしまう）。実測: `~/Library`、Google Drive、SMB の共有の下で read レーンが
  動き、オンライン専用のファイルは読むとダウンロードされる
- [`ADR-0037`](adr/0037-a-picture-is-as-large-as-the-screen-allows.ja.md) —
  画像は画面が許すだけ大きく、それ自身より大きくはしない（**Accepted**、実装済み。ADR-0021 §3 を修正、
  gem-agent ADR-0103 から移植）: インライン画像は最大 40 桁・画面の 3 分の 1 の高さで描かれ、小さすぎて
  見えなかった。ボックスは端末の幅から 1 桁引いた幅と枠より上の画面までとし、形を保つ — そして画像の
  1 画素を端末がセルについて報告する 1 画素（`TIOCGWINSZ`）に対応させた大きさを超えないので、アイコンは
  アイコンのまま。ボックスの形は定数 2.25 ではなく読んだセルで決める
- [`ADR-0038`](adr/0038-a-dialog-left-waiting-rings-the-terminal.ja.md) —
  待ったままの対話は端末を鳴らす（**Accepted**、実装済み・実機の端末で確認。利用者の判断で gem-agent ADR-0104 から移植し、
  lagent での測定は無い）: 承認、上限の下での承認と上限を外す問い、`ask_user`、ラウンド上限の介入が
  6 秒キー入力無しのままなら端末に 1 回知らせる。`[tui].notify` は BEL（既定）、固定の本文の OSC 9 と
  BEL、なしから選ぶ。キー入力は次の確認まで先送りする。素の REPL と `-p` では知らせない。そのために
  sweep writer に `Inject` を持ち込む
- [`ADR-0039`](adr/0039-evidence-is-copied-not-retyped.ja.md) —
  MCP の結果はすべて保存し、エビデンスは保存したファイルから写す — 打ち直さない（**Accepted**、実装済み。
  両ランタイムについての利用者の報告を受け、gem-agent ADR-0105 から移植）: テキストのブロックはすべて
  全桁の sha256 の名前で保存し、サーバが書けないツール結果の `saved` 欄に記録する。nonce タグの外の
  lagent の注記がコピーを案内する。`write_file` に `from` を足す。バイト単位のコピーで、内容を書くときと
  まったく同じ判定にかけ、資格情報が元なら Block。変更前の測定: s3 で 10 回中コピー 0。変更後もなお閾値に
  届かず（s1 0/10、s3 1/10）、それをモデルの性質として記録し、ランタイムで補わずに採択した
- [`ADR-0040`](adr/0040-skill-descriptions-are-read-whole.ja.md) —
  スキルの説明は Claude Code と同じに読む（**Accepted**、実装済み。gem-agent ADR-0106 から移植。発端はその Issue #3）:
  1,024 文字まで示し、切ったら注記する。複数行の YAML の値（`>`・`|`・字下げで続くプレーンスカラー）も丸ごと読む
- [`ADR-0041`](adr/0041-a-path-is-judged-where-it-leads.ja.md) —
  パスは行き着く先で判定し、自分を消せなかったプローブはそう言う（**Accepted**、実装済み。gem-agent ADR-0108 と ADR-0107 §4 から移植）:
  ルートの外のリンク（`~/Dropbox` → `~/Library/CloudStorage/Dropbox`）を通した完全なパスは、呼び出しが入ってきたところで一度だけ実パスに書き換え、プロジェクトに残ったプローブのファイルは名前を示す
- [`ADR-0042`](adr/0042-the-approved-cache-is-out-of-the-unasked-lanes-reach.ja.md) — 承認済みレーンのツールチェーンキャッシュは、聞かずに走るものすべての外に置く（**Accepted**、実装済み。gem-agent ADR-0109 の移植）: read レーンの scratch の中から、作業ディレクトリの隣のセッション専用ディレクトリへ移し、read レーンにはカーネルで拒否して起動時に確かめる
- [`ADR-0043`](adr/0043-the-output-of-a-bang-command-is-data.ja.md) — `!` コマンドの出力はデータである（**Accepted**、実装済み。gem-agent ADR-0111 の移植）: コマンドは操作者のテキストのまま、出力はテキスト添付にして送信時に包む
- [`ADR-0044`](adr/0044-the-approval-dialog-carries-the-whole-call.ja.md) — 承認ダイアログは呼び出しの全体を運び、スクロールできる（**Accepted**、実装済み。gem-agent ADR-0112 の移植）: 64 KiB まで全引数を短いものから表示し、↑↓ PgUp PgDn Home End でスクロールできる
- [`ADR-0045`](adr/0045-a-pipe-without-p-is-the-operators-own-input.ja.md) — `-p` なしのパイプは操作者自身の入力であり、監査の 2 つの限界を受け入れる（**Accepted**。gem-agent ADR-0110 と ADR-0113 の一部の移植）: 動作は変えず、README にパイプの意味を書く
- [`ADR-0046`](adr/0046-added-directories-are-roots-the-operator-grants.ja.md) — 追加ディレクトリは操作者が与えるルートである（**Accepted**。gem-agent ADR-0099 と ADR-0107 §1〜§2 の移植）: `--add-dir`、`--read-dir`、`[directories]`、`/add-dir`、`/read-dir`、`/dirs`、`request_directory`。ルートはシステムプロンプトではなく事実メッセージでモデルに伝える
- [`ADR-0047`](adr/0047-a-root-that-fails-at-clear-costs-only-itself.ja.md) — `/clear` で失敗したルートは自分だけを失う（**Accepted**。gem-agent ADR-0114 §2 の移植。ADR-0046 を改訂）: ほかのルートは残し、通知には同じレベルで足し直すコマンドを示す
- [`ADR-0048`](adr/0048-no-linux-version-the-write-lanes-denial-by-name-does-not-carry-over.ja.md) — Linux 版は出さない: write レーンの名前による拒否を持ち込めない（**Accepted**。gem-agent ADR-0115 の移植）: Landlock と名前空間は既にある永続ファイルは守れるが、新しいものの作成を名前で断ることはどちらにもできない。lagent は macOS 専用のままとし、WSL2 は案内せず、サンドボックスの制御も抽象化しない
- [`ADR-0049`](adr/0049-a-changed-skill-asks-when-it-is-used.ja.md) — 変わったスキルは、使うときに尋ねる（0053 で置き換え。gem-agent ADR-0119 の移植）: プロジェクトのスキルの読み取り（`load_skill`、`/skill`）はどれも先にピンと見比べ、食い違いはランタイム自身の問いになる — そのスキルを信用する、セッションの間無効にする、今は決めない。答えなかったことは何も変えず、ターミナルの前に誰もいない場面では何も尋ねない
- [`ADR-0050`](adr/0050-a-directory-is-opened-as-a-directory-a-file-as-a-regular-file.ja.md) — ディレクトリはディレクトリとして、ファイルは通常ファイルとして開く（0053 で置き換え。gem-agent ADR-0120 の移植。ADR-0049 を修正）: 普通に開くと FIFO で待ち、`os.OpenRoot` も待つ。ADR-0049 の後に残っていた open をすべて測った: `<project>/.claude/skills`、write レーンが FIFO に差し替えたルート（作業ディレクトリ、追加ディレクトリ、プロジェクトのディレクトリ）、ランタイム自身の状態ファイルが、どれも読み込みを止めていた。一覧するディレクトリは `O_DIRECTORY` で、ルートは見てから、決まった名前のファイルは通常ファイルのときだけ、オンラインのみのファイルで観察した後は待たずに開き、アーキテクチャテストで保つ。スキルを歩くときも、各階層を 1 つ上の階層から同じ開き方で開く。費用は変わらず、digest もすべて同じ。操作者が名指すもの（`--config`）は変えない
- [`ADR-0051`](adr/0051-the-sandbox-checks-touch-only-the-probes-they-made.ja.md) — サンドボックスの確認は、自分が作ったプローブにしか触れない（0053 で置き換え）: 起動時の確認は、レーンが書く場所にプローブのファイルを作り、サンドボックスの外のシェルからそこへ書き、パスで消していた。本物の write レーンのプロファイルの下で測った: リンクに差し替えたプローブ越しに書き、ディレクトリを差し替えるとプロジェクトの隣のファイルが消え、FIFO に差し替えると起動が止まった。ディレクトリを開いたまま持ち、プローブはそこから 1 つの名前で作り、書き、消す。対照はランタイム自身の書き込みで、書くのは自分が作ったファイルだけ。差し替えられたプローブは確認の失敗で、止められたコマンドと 10 秒で終わらなかったコマンドも同じ。確認の外にあった同じ型（クリップボードの取り込みのファイル）は、状態ディレクトリに作る
- [`ADR-0052`](adr/0052-the-lanes-anchors-are-resolved-once.ja.md) — レーンの基準の場所は一度だけ決め、競争するプロセスへの備えは外す（**Accepted**、ADR-0049・ADR-0050・ADR-0051 を改める。0053 が改める）: サンドボックスが相手にするのは、モデルが間違って、または誘導されて実行したコマンドで、ランタイムと競争するように書かれたプログラムではない。リンクに置き換えられた作業ディレクトリは、次にレーンを作り直すときに解決し直され、リンク先が書き込み可になっていた（実測）。基準は、名前を最初に解決したときの答えにする。競争するプログラムを要するので外すもの: 起動時の確認が自分の判定を守る部分、`bounded.Dir` とそれを通すスキルの走査、スキルを読んで返したバイト列の照合。
- [`ADR-0053`](adr/0053-the-line-comes-before-the-fix.ja.md) — 線引きは修正より先（**Accepted**。ADR-0052 を改め、ADR-0049・ADR-0050・ADR-0051 を置き換える。gem-agent ADR-0123 の移植）: 指摘は、何かを作る前に、いつ・どのくらい起きるか、誰が起こすか、その者がすでに何を持ち、それで新しく何を得るかで判断する。それなしの提案に応えた指示も、判断し直す。外すもの: プロジェクトのスキルを使う時点の比較とその問い、FIFO を断る open、起動時の確認の競争するプロセスへの備え。残すもの: ADR-0042・0043・0044・0046・0047 と、レーンの基準を一度だけ決めること。
- [`ADR-0054`](adr/0054-the-session-is-assembled-from-parts.ja.md) — セッションは部品から組み立てる（**Accepted**）: gem-agent ADR-0124 の移植。`runREPL`（1,587 行、いちばんよく変わるファイルの中）を、前の段の結果を引数で受け取る起動の段、1 つの `liveSession` が持つ状態の保持役、出力の行き先を決める 1 つの `surface`、1 つの `turn` を共有する 3 つの入口、後片づけの積み上げに分ける。見えるものは何も変えず、v0.32.0 で記録した特性テストで判定する。読んでいて見つけ、独立したコミットで直すもの: `session_start` フックが出力すると `/clear` で TUI が固まる件、記録ファイル無しで起動したセッションで `/clear` が panic する件、終了の要約が最後にならない件。もう 1 件は測って決める
- [`ADR-0055`](adr/0055-the-search-opens-each-directory-once.ja.md) — 検索は各ディレクトリを 1 回だけ開く（**Accepted**）: gem-agent ADR-0125 の移植。`search_files` の時間の大半は、`os.Root` を通してファイルを開く処理で、各ファイルの上にあるディレクトリの数だけ open がかかっていた。各ディレクトリは 1 回だけ開き、その中のファイルは名前 1 つで開く。ファイルは並べて読んで照合し、walk の順に使う。固定の前置きがあるパターンは、1024 行の塊ごとに先に確かめる。出力はバイト単位で同じに保ち、v0.32.1 で記録した特性テストで判定する
- [`ADR-0056`](adr/0056-mcp-client-through-nlink-jp-mcp.ja.md) — MCP クライアントは nlink-jp/mcp で開く（**Accepted**）: gem-agent ADR-0126 と同じ移行（起動 1 回ごとの nlink-jp/mcp の `Client`、新旧両方の時代、実行時の名前と約束は変えない）。目録に使うサーバの `instructions` は、`initialize` か `server/discover` から取り、いまと同じに切る
- [`ADR-0057`](adr/0057-the-model-writes-none-of-lagents-own-places.ja.md) — モデルは lagent 自身の置き場所に書けない。ファイルの書き込みは落ちる先で判定する（**Accepted**）: gem-agent ADR-0127 と同じ変更。設定と状態のディレクトリ、使っている設定ファイルとその隣のもの、隣のランタイムの置き場所を、書き込みと読み取りのレーンでは断り、ファイルのツールでは OperatorOnly にする。書き込みは置き換える名前でも判定する。`replaceFile` は落ちる先のディレクトリを手にしたまま、カーネルのパスで判定し直す。`..` は要素で判定する（lagent#9・#10・#11）

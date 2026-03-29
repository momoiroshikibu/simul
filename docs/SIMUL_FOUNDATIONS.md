# SIMUL Foundations

## 0. この文書の位置づけ

この文書は `simul` の中核思想を定義する **憲法レベルの文書** です。
`simul` の各モジュール、レビュー、ガバナンス、self-hosting の判断は、原則としてこの文書に整合していなければなりません。

`simul` は単なるエージェント実行ライブラリではありません。
`simul` は **Simultaneous Engineering をソフトウェア開発に持ち込むための制御系** です。

---

## 1. `simul` は何を目指すのか

`simul` の目的は、複数の専門観点を同時に設計へ参加させ、
その競合・批判・証拠・統治を経由して、
安全に次の実行可能状態へ進めることです。

一言で言えば、`simul` は次を目指します。

- 単一の“賢いエージェント”に賭けない
- 複数の案を出し、競合を可視化する
- 批判を first-class artifact として扱う
- 仕様や受け入れ条件を実行可能な証拠へ落とす
- 高リスク判断だけ人間へ上げる
- その全体を自分自身にも適用する

`simul` の本質は「生成」ではなく、**設計・批判・統治・裁定** にあります。

---

## 2. `simul` が否定するもの

`simul` は次のような開発観を否定します。

### 2.1 単発生成主義
1 回の LLM 呼び出しで良い答えが出ることを前提にするやり方。

### 2.2 agent-first 主義
まず agent を大量に動かし、後から評価や統治を足すやり方。

### 2.3 会話ログ依存主義
重要判断がチャットの流れに埋もれ、artifact として残らないやり方。

### 2.4 first-success wins
最初に通った案を採択してしまうやり方。

### 2.5 human everywhere
人が常に細部へ介入しないと進まないやり方。

`simul` は、
**競合を観測し、批判を構造化し、証拠を要求し、必要時だけ人間へ上げる**
方向を取ります。

---

## 3. 中核概念

### 3.1 Proposal
何かをどう変えるか、という案。
proposal は free-form text ではなく、topic・claims・changes を持つ typed artifact であるべきです。

### 3.2 Critique
proposal に対する批判。
critique は感想ではなく、finding と severity を持つ typed artifact であるべきです。

### 3.3 Conflict
proposal と proposal、proposal と critique、governance と proposal の間にある競合。
conflict は「問題がある」という抽象メッセージではなく、
**どの topic / dimension で、どんな competing positions があるか** を表さなければなりません。

### 3.4 Acceptance Evidence
仕様や期待を実行可能な validator / test に落とした証拠。

### 3.5 Governance
何を自動で許可し、何を人間へ上げるか、という組織憲法。

### 3.6 Reconciliation
conflict のあとに、
- merge
- select
- needs_human
- replan
のどれへ進むか決める裁定器。

### 3.7 Self-hosting
`simul` 自身の変更も `simul` で扱うこと。
これは dogfooding ではなく、`simul` の正しさを証明する最重要実験です。

---

## 4. 根本原則

### 原則1: 生成より先に統治
まず agent を動かすのではなく、
- どんな案が出るのか
- どう批判するのか
- どう conflict 化するのか
- 何を acceptance とするのか
- どんな条件で human escalation するのか
を先に決める。

### 原則2: 批判は optional ではない
Critique は review の飾りではない。
proposal は、原則として critique を通ってはじめて次へ進める。

### 原則3: conflict は失敗ではなく資産
複数案の競合は bad smell ではなく、重要な設計事実である。
conflict は消すのではなく、artifact として保存しなければならない。

### 原則4: acceptance は markdown で終わらない
受け入れ条件は、validator / test / rule に落とされるまでは未完成。

### 原則5: 人は細部ではなく境界に入る
人間は implementation detail の作者ではなく、
- 価値衝突の裁定者
- 憲法の制定者
- 例外の承認者
- 失敗後の制度設計者
であるべき。

### 原則6: deterministic core
コアの意味論、状態遷移、gate、governance、acceptance 集約は決定的でなければならない。
LLM は境界に押し出す。

### 原則7: self-hosting first
`simul` が自分自身の変更を扱えないなら、他のプロジェクトに適用しても弱い。

---

## 5. `simul` が体現すべき開発ループ

理想のループは次です。

```text
change request
→ proposer(s)
→ critique(s)
→ conflict extraction
→ reconciliation
→ acceptance
→ governance
→ gate
→ human only if needed
```

重要なのは、これは直列の承認フローではなく、
**複数案・複数視点・複数証拠を束ねる制御ループ** だということです。

---

## 6. 人間が介在すべき場所

人間は常に入るべきではありません。
人間が入るべきなのは、次のような場合です。

- 公開 API を壊す
- 非可逆変更である
- 高リスク変更である
- 価値衝突で自動裁定すべきでない
- governance が escalation を要求する
- acceptance evidence が不足している
- 前例のない novelty が高い変更である

逆に、人間が毎回入る必要がないのは次です。

- 調査案の初稿
- テストケースの初稿
- 批判の初稿
- conflict の抽出
- acceptance の自動実行

---

## 7. Reconciliation の原則

reconciliation は winner selection ではありません。
reconciliation の責務は、**競合のあとに何を次状態として選ぶかを決めること** です。

少なくとも次の4結果を持つべきです。

- `merged`
- `selected`
- `needs_human`
- `replan`

### 7.1 merge
案同士が両立する場合。

### 7.2 select
明確な rule / evidence / governance によって片方が勝つ場合。

### 7.3 needs_human
価値衝突であり、人間が優先順位を決めるべき場合。

### 7.4 replan
どの案も前に進められず、proposal generation へ戻すべき場合。

reconciliation は conflict の後段にある **裁定器** であり、`simul` の中心機能です。

---

## 8. 品質の定義

`simul` における品質は、単にテストが通ることではありません。
少なくとも次を満たす必要があります。

### 8.1 Architectural Quality
- framework を内側へ漏らさない
- deterministic core を維持する
- replaceable edges を保つ

### 8.2 Process Quality
- proposal / critique / conflict / evidence が artifact 化される
- acceptance が executable である
- governance が gate に接続されている

### 8.3 Decision Quality
- first-success wins を避ける
- critical conflict を消さない
- human escalation が explainable である

### 8.4 Self-hosting Quality
- `simul` 自身の変更が `simul` で扱える
- self-hosting loop が proposal から gate まで閉じている

---

## 9. 禁止事項

`simul` の変更では、少なくとも次を禁止します。

- critique を任意にする
- conflict を summary text だけに潰す
- acceptance を markdown だけで済ませる
- governance を gate と切り離す
- high-risk change を自動承認する
- LLM の生出力を typed artifact を介さず core に流す
- self-hosting を bypass して重要変更を入れる

---

## 10. レイヤー原則

`simul` の実装では次の原則を守る。

- `model` は中核意味論
- `conflict` / `governance` / `gate` / `acceptance` / `workflow` / `selfhost` は deterministic application core
- `agent` は proposal / critique を生成するが、意味論を握らない
- `adapter` は外部モデル・HTTP・ツール実行を閉じ込める
- `prompt` は edge concern であり、core へ侵食させない

---

## 11. `simul` の成熟段階

### Stage 0
人間主導で憲法と境界を決める。

### Stage 1
proposal / critique / conflict / acceptance を artifact 化する。

### Stage 2
governance と gate をつなぐ。

### Stage 3
self-hosting で `simul` 自身の変更を扱う。

### Stage 4
reconciliation により複数案を前進可能な状態へ落とす。

### Stage 5
高度な proposer / critic / reconciliation を差し替え可能にしつつ、core の決定性を維持する。

---

## 12. 成果物との関係

`simul` はアプリケーションを直接作ることを第一目的にしません。
`simul` の品質が上がることで、結果として成果物の品質が上がるべきです。

したがって優先順位は次です。

1. `simul` の思想を明文化する
2. `simul` の制御ループを強化する
3. `simul` を self-hosting で鍛える
4. その結果として成果物を生成する

これは単なる実装戦略ではなく、`simul` の哲学そのものです。

---

## 13. この文書の使い方

今後 `simul` に対して新しい変更を入れるときは、最低でも次を確認すること。

- この変更はどの原則を強化するか、または弱めるか
- proposal / critique / conflict / evidence / governance のどこに影響するか
- human escalation 条件は変わるか
- self-hosting loop は強くなるか、 bypass が増えるか

この文書に反する変更は、原則として `simul` の退化とみなします。

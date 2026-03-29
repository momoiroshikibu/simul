# Reconciliation Rules

## 0. 目的

この文書は、conflict のあとに `simul` がどのように裁定を行うべきかを定めます。
reconciliation は conflict を観測したあとに、次の実行可能状態を決めるための段です。

---

## 1. 入力

reconciliation は最低でも次を入力に取るべきです。

- proposals
- critiques
- conflicts
- acceptance evidence
- governance escalation cases

---

## 2. 出力

reconciliation は最低でも次の4状態を返すべきです。

- `merged`
- `selected`
- `needs_human`
- `replan`

---

## 3. 優先順位

reconciliation の裁定順は原則として次です。

### 3.1 merge 可能性
本当に排他的かを最初に疑う。

### 3.2 rule / evidence による auto-select
明確な優劣があるなら自動選択する。

### 3.3 value conflict の検出
優劣ではなく価値衝突なら人間へ上げる。

### 3.4 replan
どれも前に進めないなら proposal generation に戻す。

---

## 4. 自動選択の原則

次のような場合は auto-select の候補になります。

- critical finding のない案を優先
- governance escalation の少ない案を優先
- public API を壊さない案を優先
- reversible な案を優先
- acceptance evidence がより強い案を優先

ただし、これらは価値衝突ではなく **組織が先に決めた rule** で裁ける場合に限る。

---

## 5. 人間へ上げるべき conflict

次のような conflict は needs_human へ上げるべきです。

- 単純性 vs 拡張性
- 速度 vs 安全性
- UX vs 監査性
- コスト vs 品質
- novelty が高く、前例 rule が弱い

---

## 6. replanning すべき条件

- どの案も critical finding を持つ
- acceptance がどの案でも通らない
- merge 不能で auto-select も不可能
- human を上げても十分な判断材料がない

この場合は人間裁定ではなく、proposal generation に戻す。

---

## 7. 実装上の注意

- reconciliation は「最初に通った案」を選んではいけない
- conflict の存在自体を失ってはいけない
- 選ばれなかった proposal と dropped reason は残すべき
- human escalation reason は explainable でなければならない

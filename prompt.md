# ポイント取消機能の追加
## 役割
あなたはこのディレクトリに存在するポイント管理APIを担当するバックエンドエンジニアです.

## 概要
現状、ポイントは追加 or 使用の2種類の操作しかできないが、今回ユーザーの過去のポイント使用を取り消す機能を追加したい。

## 依頼内容
### PointHistoryの変更
- @model/model.go の PointHistory構造体に`canceledHistoryId`というプロパティを追加してください
  - `type: add` or `type: use`の場合はこのプロパティには`nil`が入ります
  - 後述する`type: cancel`の場合にのみ、自身以外の`historyId`が入ります

### ポイント使用取消APIの追加
- APIのエンドポイントは「ポイント追加」「ポイント使用」と同列で`/cancel`としてください
- リクエストボディで`historyId`と`reason`が渡されます
- 当該ユーザーの履歴に`type: cancel`の新規履歴を挿入してください
  - この時、`canceledHistoryId`にはリクエストで渡された`historyId`を格納してください

次の場合は処理を中断し、400エラーを返却してください
- historyIdに対応する履歴がない
- historyIdに対応する履歴が`type: add`である

ただし、以下の場合はステータスコード: 208を返してください
- historyIdに対応する履歴が`type: cancel`の場合はステータスコード208
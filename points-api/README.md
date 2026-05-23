# points-api

ECサイト向けの簡易ポイント管理APIサーバ。インメモリ実装。

## 起動方法

```bash
go run main.go
```

デフォルトでポート `8080` で起動します。

## ディレクトリ構成

```
points-api/
├── main.go          # エントリポイント・ルーティング
├── model/
│   └── model.go     # データ構造定義
├── store/
│   └── store.go     # インメモリストア
├── handler/
│   └── handler.go   # HTTPハンドラ
└── README.md
```

## API仕様

### ポイント付与

```
POST /users/{userId}/points/add
```

**リクエスト**
```json
{
  "amount": 100,
  "reason": "購入ポイント"
}
```

**レスポンス** `200 OK`
```json
{
  "historyId": "550e8400-e29b-41d4-a716-446655440000",
  "userId": "user123",
  "type": "add",
  "amount": 100,
  "reason": "購入ポイント",
  "createdAt": "2024-01-01T00:00:00Z"
}
```

---

### ポイント使用

```
POST /users/{userId}/points/use
```

**リクエスト**
```json
{
  "amount": 50,
  "reason": "クーポン利用"
}
```

**レスポンス** `200 OK`
```json
{
  "historyId": "550e8400-e29b-41d4-a716-446655440001",
  "userId": "user123",
  "type": "use",
  "amount": 50,
  "reason": "クーポン利用",
  "createdAt": "2024-01-01T00:01:00Z"
}
```

残高不足の場合は `422 Unprocessable Entity`。

---

### 残高取得

```
GET /users/{userId}/points/balance
```

**レスポンス** `200 OK`
```json
{
  "userId": "user123",
  "balance": 50
}
```

---

### 履歴取得

```
GET /users/{userId}/points/history
```

**レスポンス** `200 OK`
```json
[
  {
    "historyId": "550e8400-e29b-41d4-a716-446655440000",
    "userId": "user123",
    "type": "add",
    "amount": 100,
    "reason": "購入ポイント",
    "createdAt": "2024-01-01T00:00:00Z"
  }
]
```

## 動作確認例（curl）

```bash
# ポイント付与
curl -s -X POST http://localhost:8080/users/user123/points/add \
  -H "Content-Type: application/json" \
  -d '{"amount": 100, "reason": "購入ポイント"}' | jq

# 残高確認
curl -s http://localhost:8080/users/user123/points/balance | jq

# ポイント使用
curl -s -X POST http://localhost:8080/users/user123/points/use \
  -H "Content-Type: application/json" \
  -d '{"amount": 30, "reason": "クーポン利用"}' | jq

# 履歴確認
curl -s http://localhost:8080/users/user123/points/history | jq
```

## エラーレスポンス形式

```json
{
  "error": "insufficient balance"
}
```

| ステータス | 説明 |
|---|---|
| `400 Bad Request` | リクエストボディ不正 / amount が 1 未満 |
| `422 Unprocessable Entity` | 残高不足 |
| `500 Internal Server Error` | サーバ内部エラー |

## 備考

- データはインメモリのため、サーバ再起動でリセットされます
- Go 1.22 以上が必要です（標準ライブラリのルーティング機能を使用）
- 外部ライブラリへの依存はありません

# go-practice: Joke API クリーンアーキテクチャ実践

外部 API（[JokeAPI](https://v2.jokeapi.dev/)）を叩いてジョークを取得する HTTP サーバーを、Go のクリーンアーキテクチャで実装したプロジェクトです。

## 概要

- **言語**: Go 1.25
- **外部依存**: なし（標準ライブラリのみ）
- **外部 API**: https://v2.jokeapi.dev/joke/Any
- **エンドポイント**: `GET /joke`（ポート 8080）

ブラウザや curl で `http://localhost:8080/joke` にアクセスすると、ランダムなジョークが JSON で返ってきます。

---

## ディレクトリ構成

```
go-practice/
├── main.go                              # エントリーポイント（DI とサーバー起動）
├── go.mod                               # Go モジュール定義
├── domain/
│   ├── model/
│   │   └── joke.go                      # ドメインモデル（Joke 構造体）
│   └── repository/
│       └── joke_repository.go           # リポジトリインターフェース
├── usecase/
│   └── joke_usecase.go                  # ユースケース（ビジネスロジック）
├── infrastructure/
│   └── jokeapi/
│       └── joke_client.go              # 外部 API クライアント（リポジトリ実装）
└── handler/
    └── joke_handler.go                  # HTTP ハンドラー
```

---

## アーキテクチャ詳細

### クリーンアーキテクチャとは

クリーンアーキテクチャは、ソフトウェアを「関心ごと」で層に分け、**依存の方向を内側（ビジネスルール）に向ける**設計手法です。

```
┌─────────────────────────────────────────────┐
│  handler（外側）                              │
│  ┌─────────────────────────────────────────┐ │
│  │  usecase                                │ │
│  │  ┌─────────────────────────────────────┐│ │
│  │  │  domain（内側・最も安定）             ││ │
│  │  │  - model/joke.go                    ││ │
│  │  │  - repository/joke_repository.go    ││ │
│  │  └─────────────────────────────────────┘│ │
│  └─────────────────────────────────────────┘ │
│  infrastructure（外側）                       │
└─────────────────────────────────────────────┘
```

**依存の方向**: handler → usecase → domain ← infrastructure

infrastructure は domain のインターフェースを**実装する**側なので、domain には依存するが usecase には依存しません。

---

### 各レイヤーの役割

#### 1. Domain 層（`domain/`）— ビジネスの核

**最も内側**にあり、他のどの層にも依存しません。

##### `domain/model/joke.go` — ドメインモデル

```go
type Joke struct {
    Category string
    Type     string
    Setup    string
    Delivery string
}
```

- アプリケーション全体で使われる**データの型定義**
- 外部 API のレスポンス形式や HTTP の知識は一切持たない
- 「ジョークとは何か」というビジネス上の概念を表現する

##### `domain/repository/joke_repository.go` — リポジトリインターフェース

```go
type JokeRepository interface {
    Fetch() (*model.Joke, error)
}
```

- **「ジョークを取得する」という操作の契約（インターフェース）**を定義
- 実際にどこからデータを取るか（API? DB? ファイル?）は知らない
- usecase 層はこのインターフェースだけに依存する → **依存性逆転の原則 (DIP)**

**なぜインターフェースが重要か？**

```
❌ usecase → infrastructure（具象に直接依存）
   → infrastructure が変わるたびに usecase も壊れる

✅ usecase → interface ← infrastructure（インターフェースを挟む）
   → infrastructure を差し替えても usecase は変わらない
```

---

#### 2. Use Case 層（`usecase/`）— アプリケーションロジック

```go
type JokeUsecase struct {
    repo repository.JokeRepository  // インターフェースに依存
}

func NewJokeUsecase(repo repository.JokeRepository) *JokeUsecase {
    return &JokeUsecase{repo: repo}
}

func (u *JokeUsecase) GetJoke() (*model.Joke, error) {
    return u.repo.Fetch()
}
```

- **「ジョークを取得する」というユースケースを実現する層**
- domain 層のインターフェース（`JokeRepository`）だけに依存する
- 今回はシンプルに `Fetch()` を呼ぶだけだが、実際のプロジェクトでは以下のようなロジックが入る:
  - バリデーション
  - 複数リポジトリの組み合わせ
  - ビジネスルールの適用
  - トランザクション管理

**コンストラクタパターン（`NewXxx`）とは？**

Go にはクラスやコンストラクタ構文がないため、`NewXxx` という関数で構造体を初期化するのが慣習です。

```go
// コンストラクタ：外から依存を注入してインスタンスを作る
func NewJokeUsecase(repo repository.JokeRepository) *JokeUsecase {
    return &JokeUsecase{repo: repo}
}
```

- `&JokeUsecase{...}` でポインタを返す → メモリ効率が良い
- 依存（`repo`）は外から渡す → **依存性注入（DI）**

---

#### 3. Infrastructure 層（`infrastructure/`）— 外部との接続

```go
type JokeClient struct{}

func (c *JokeClient) Fetch() (*model.Joke, error) {
    resp, err := http.Get("https://v2.jokeapi.dev/joke/Any")
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var apiResp JsonAPIResponse
    err = json.NewDecoder(resp.Body).Decode(&apiResp)
    if err != nil {
        return nil, err
    }

    return &model.Joke{
        Category: apiResp.Category,
        Type:     apiResp.Type,
        Setup:    apiResp.Setup,
        Delivery: apiResp.Delivery,
    }, nil
}
```

- **domain 層で定義した `JokeRepository` インターフェースを実装する層**
- 外部 API への HTTP リクエストという「汚い仕事」を担当
- `JsonAPIResponse` は API レスポンスの JSON を Go に変換するための内部構造体

**Go のインターフェース実装（暗黙的実装）**

```go
// JokeRepository インターフェース
type JokeRepository interface {
    Fetch() (*model.Joke, error)
}

// JokeClient は Fetch() メソッドを持つ → 自動的に JokeRepository を満たす
func (c *JokeClient) Fetch() (*model.Joke, error) { ... }
```

Java や TypeScript と違い、Go では `implements` キーワードが不要です。
メソッドのシグネチャが一致すれば自動的にインターフェースを満たします（**ダックタイピング**）。

**`defer resp.Body.Close()` とは？**

- `defer` は「この関数が終わる直前に実行する」という予約
- HTTP レスポンスの Body は使い終わったら必ず閉じる必要がある
- `defer` を使うことで、途中で return しても確実にリソースが解放される

---

#### 4. Handler 層（`handler/`）— HTTP インターフ��ース

```go
type JokeHandler struct {
    usecase *usecase.JokeUsecase
}

func NewJokeHandler(usecase *usecase.JokeUsecase) *JokeHandler {
    return &JokeHandler{usecase: usecase}
}

func (h *JokeHandler) GetJoke(w http.ResponseWriter, r *http.Request) {
    joke, err := h.usecase.GetJoke()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(joke)
}
```

- **HTTP リクエストを受け取り、usecase を呼び、HTTP レスポンスを返す層**
- `http.ResponseWriter` と `*http.Request` は Go 標準の HTTP ハンドラの引数
- エラー時は 500 を返し、正常時は JSON でジョークを返す

---

#### 5. main.go — エントリーポイント（DI コンテナ）

```go
func main() {
    client  := &jokeapi.JokeClient{}           // infrastructure
    usecase := usecase.NewJokeUsecase(client)   // usecase（client を注入）
    handler := handler.NewJokeHandler(usecase)  // handler（usecase を注入）

    http.HandleFunc("/joke", handler.GetJoke)
    http.ListenAndServe(":8080", nil)
}
```

- **全ての層をつなぎ合わせる場所**
- 依存性注入（DI）を手動で行っている
- 依存の組み立て順: infrastructure → usecase → handler

---

## リクエストの流れ

```
クライアント (curl/ブラウザ)
    │
    │  GET /joke
    ▼
┌──────────────────┐
│  handler          │  HTTP リクエストを受け取る
│  GetJoke()        │
└──────┬───────────┘
       │ usecase.GetJoke() を呼ぶ
       ▼
┌──────────────────┐
│  usecase          │  ビジネスロジックを実行
│  GetJoke()        │
└──────┬───────────┘
       │ repo.Fetch() を呼ぶ（インターフェース経由）
       ▼
┌──────────────────┐
│  infrastructure   │  外部 API に HTTP GET
│  Fetch()          │
└──────┬───────────┘
       │ https://v2.jokeapi.dev/joke/Any
       ▼
┌──────────────────┐
│  JokeAPI          │  ジョーク JSON を返す
└──────┬───────────┘
       │
       ▼ （逆順に結果が返る）
┌──────────────────┐
│  handler          │  JSON レスポンスとしてクライアントに返す
└──────────────────┘
```

---

## 起動方法

```bash
cd go-practice
go run main.go
```

サーバーが起動したら、別のターミナルで:

```bash
curl http://localhost:8080/joke
```

レスポンス例:

```json
{
  "Category": "Programming",
  "Type": "twopart",
  "Setup": "Why do programmers prefer dark mode?",
  "Delivery": "Because light attracts bugs."
}
```

---

## 重要な Go の概念まとめ

### 構造体（struct）

```go
type Joke struct {
    Category string
    Type     string
}
```

Go にはクラスがなく、構造体でデータをまとめます。

### メソッド（レシーバ関数）

```go
func (u *JokeUsecase) GetJoke() (*model.Joke, error) { ... }
```

- `(u *JokeUsecase)` の部分が**レシーバ**
- 「この関数は `JokeUsecase` のメソッドである」ことを示す
- `*` はポインタレシーバ → 元の構造体を直接操作できる

### インターフェース（暗黙的実装）

```go
type JokeRepository interface {
    Fetch() (*model.Joke, error)
}
```

- メソッドの集合を定義する型
- `implements` なしで、メソッドが一致すれば自動的に満たされる
- テスト時にモック（偽物）に差し替えやすい

### エラーハンドリング

```go
resp, err := http.Get(url)
if err != nil {
    return nil, err
}
```

- Go には try-catch がなく、戻り値でエラーを返す
- `(値, error)` の多値返却が基本パターン
- エラーは呼び出し元に伝播させるのが Go の流儀

### defer

```go
defer resp.Body.Close()
```

- 関数の終了時に実行される処理を予約
- リソースのクリーンアップに使う
- 複数の `defer` は LIFO（後入れ先出し）で実行される

### ポインタ

```go
func NewJokeUsecase(repo repository.JokeRepository) *JokeUsecase {
    return &JokeUsecase{repo: repo}
}
```

- `&` はアドレスを取得（ポインタを作る）
- `*` はポインタ型を表す
- 構造体をポインタで渡すと、コピーではなく参照渡しになる → メモリ効率が良い

---

## クリーンアーキテクチャのメリット（この実装から学べること）

| メリット | このプロジェクトでの具体例 |
|---------|-------------------------|
| **テスト容易性** | `JokeRepository` インターフェースのモックを作れば、API を叩かずに usecase をテストできる |
| **差し替え容易性** | API を別のサービスに変えたい場合、`JokeClient` を差し替えるだけで他の層は変更不要 |
| **関心の分離** | HTTP のことは handler が、API 通信は infrastructure が担当し、usecase は純粋なロジックだけに集中 |
| **依存方向の統一** | 全ての依存が内側（domain）に向かっているため、変更の影響範囲が限定される |

---

## 発展課題

- [ ] `context.Context` を全層に伝播させる（タイムアウトやキャンセル対応）
- [ ] HTTP ステータスコードのチェックを追加する
- [ ] handler 層でもインターフェースを使って usecase に依存する
- [ ] ドメインモデルに JSON タグを追加してレスポンスキー名を制御する
- [ ] テストコードを書く（モックを使った usecase のユニットテスト）
- [ ] ロギングの追加（`log` パッケージ or `slog`）
- [ ] エラーの型を定義してドメイン固有のエラーハンドリングを行う

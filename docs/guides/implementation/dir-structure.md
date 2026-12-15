# CA全体のディレクトリ構造

```tree
cmd/: Mainの起動のみ。
├── server/main.go: サーバ。
├── migrator/main.go: マイグレーション。（これを実行する一時サービスにbackendサービスを依存させたり。）
└── cli/main.go: コマンドラインツール。
internal/
├── config/config.go: 設定値の取得。
├── composition: CAのMain、組み立てと実行。
│   ├── server/
│   │   ├── server.go: コンポジションルートであり、成果物としてのAppとその生成、起動、終了処理を提供。
│   │   ├── platform.go: DIの前提となる共通インフラ作成。
│   │   ├── modules.go: 各BCのDIを行なう。（共通基盤の受け取り、BCごとの公開を呼び出してモジュールを組みたて、まとめる。）
│   │   ├── routes.go: ミドルウェアとBCに依存しないルーティング、各BCのルーティングの登録。
│   │   └── closers.go: 破棄処理の登録と逆順での実行。
│   ├── migrator/
│   │   └── migrations.go: 各BCのMigrations()を集めて実行エンジンに渡す。
│   └── cli/
├── platform/: Frameworks&Driversのうち、compositionから呼び出される実装や、各BCのAdapterで利用する技術的詳細の共通・管理するもの。
│   ├── health/handler.go,checker.go: ヘルスチェック。
│   ├── database/
│   │   ├── connect.go: 接続。
│   │   ├── tx.go: トランザクション。
│   │   └── migrate.go: マイグレーション実行。
│   ├── httpresp/: すべてのHTTPレスポンスで使われるもの。
│   │   ├── envelope.go: 成功時に成果物を包む枠。
│   │   ├── problem.go: RFC 9457を用いた、失敗時の枠。（フレームワークのそれを利用する場合は共通URIのみ、など。）
│   │   └── handler.go: デフォルトのエラーハンドラをカスタム（ログ出力など）する場合。
│   └── eventbus/eventbus.go, outbox/outbox.go: ドメインイベントの配送処理。
├── kernel/: Shared Kernel、複数のBCが利用する技術的な汎用部品。（原則、依存なし（標準ライブラリにのみ）だが、副作用がなく安定したものであれば使っても良い。）
│   └── event/event.go: 全BCの全イベントに求めるInterface。
└── modules/: 各BCをモジュラモノリスとして配置。
    └── <bcname>/
        ├── module.go: BCごとのDIの公開口。
        ├── register.go: BCごとのツールとしての公開・登録の提供。
        ├── migration.go: Migrations()でこのBCのマイグレーションを渡す。
        ├── events/events.go: BCを跨ぐドメインイベントを変換した統合イベント。（別BCのACLで使う。）
        └── internal/
            ├── domain/ : [ドメインモデル（ドメイン層）内のディレクトリ構造](../tactical/domain-dir-structure.md)
            ├── usecases/
            │   ├── tx.go: トランザクションのインターフェース。
            │   └── <usecasename>/
            │       ├── <usecasename>.go: Input/Output Port、Gateway Interfaceなどのの契約。
            │       └── interactor.go: Interactor.Execute(ctx, input, output)
            └── adapter/
                ├── delivery/
                │   ├── rest/
                │   │   ├── routes.go: BC内でrest（http api）として公開するコントローラの登録。
                │   │   ├── errors.go: 共通のエラー。
                │   │   ├── json.go: フレームワークなしだったり、追加したいJSONヘルパー
                │   │   ├── controller_<resourcename>.go: リソースごとのコントローラとリクエストDTO。
                │   │   └── presenter_<usecasename>.go: ユースケースごとのプレゼンターとレスポンスDTO。
                │   └── cli/: 同様に他の提供方法も置ける。（）
                └── gateway/: 外部
                    ├── persistence/: 永続化
                    │   ├── repository/: リポジトリ
                    │   │   ├── <aggregatename>_model.go: テーブルモデルとMapper
                    │   │   └── <aggregatename>.go: リポジトリ実装
                    │   ├── migrations/: persistenceで定義しているテーブルモデルのマイグレーション。
                    │   │   ├── migrations.go
                    │   │   └── <yyyymmddHHmm>_*.go: 変更
                    │   └── ....go: Readerなど、そのほかGatewayのDB
                    ├── payment/: 外部の支払い。
                    ├── notification/: 通知系。
                    └── storage/: 外部のファイル保存。
```

CA全体のディレクトリ構成としては、Screaming Architectureおよびpackage by componentな形を採用、ルート近くでBCを叫ばせ、BC（component）ごとにCAな構造を持たせる。

TODO: ここに資料貼り付ける（あとで）
TODO: 以下はあとで手順に記述する。

!: GatewayにはRepositoryが含まれる。
!: Repositoryの定義は略。
!: Gatewayのpersistanceには、Repository以外にもDB関連処理があり、そのうちの一つがReader
!: Repository->集約のライフサイクルで保存・取得・再構築をする, Reader->表示・参照のための読み取り（ビュー・DTOなどの用途に合わせた形）でありQuery

# ドメインモデル（ドメイン層）内のディレクトリ構造

```tree
domain/
├── aggregates/
│   └── <aggregatename>/
│       ├── <aggregatename>.go: アグリゲートエンティティの定義、ドメインイベントの取り出し（PullEvents）。
│       ├── <voname>.go: VOの構造体・ファクトリ・ドメインルール・ドメインエラー
│       ├── <entityname>.go: Entityの構造体・ファクトリ・ドメインルール・ドメインエラー
│       ├── events.go: イベントごとの構造体、共通処理Interfaceの実装、追加の実装。
│       ├── repository.go: 集約のリポジトリとそのエラー。
│       └── errors.go: アグリゲート全体に関わる、または共有するエラー。
├── services/services.go: アグリゲート全体に関わるドメインサービス。（増えたらファイル分割する。）
└── shared/: 共通のリソースを配置。（複数のAggregateで使い回すものが出たらここに置く。。）
```

参照専用の複雑な一覧・検索・集計などのクエリ（Readerなど）は、domainのRepositoryではなく、Use CasesのGateway Interfaceに。

TODO: センチネルとカスタムの違い（「種類が分かれば違反が語れるならセンチネル、違反を語るのに種類だけでなく中身の値が必要ならカスタム」）や命名（ErrX, XError）や使い方（error.Is, errorsAs）などは手順のほうに書く。

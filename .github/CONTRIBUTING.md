# CONTRIBUTING

開発を行う、参加するための手順やルール。

## 開発環境構築

### 構成

Dev Containersを用いてDockerコンテナ上に開発環境を隔離する。
コンテナは、

- コーディングを中心に実際の作業を行うコンテナ
- Go EchoをAirを使ったホットリロードするコンテナ
  <!-- - 永続化を担当するDB（ぽすぐれ？） -->

がある。

構成図も示す。

```mermaid
flowchart LR
    subgraph host["ホスト"]
        subgraph repo["リポジトリ（myproject/）"]
          repoAll[リポジトリ全体<br>`./`]
          srvDir1[サービスのコードや設定<br>`./backend`]
          srvDir2[サービスのコードや設定<br>`./database`]
        end
    end

    subgraph dockerComposePJ["Docker Composeプロジェクト"]
        subgraph namedVolumes[名前付きボリューム]
          namedVolume1[(名前付きボリューム<br>（backend用）)]
          namedVolume2[(名前付きボリューム<br>（database用）)]
        end

        subgraph containers[Containers]
            devcontainer[devcontainer srv]
            srvCon1[開発用ホットリロードサーバのコンテナ、<br>例えばバックエンド]
            srvCon2[開発用ホットリロードサーバのコンテナ、<br>例えばDB]
        end

        network((dev-netネットワーク))
    end

    %% コードのバインドマウント
    repoAll -.->|"バインドマウント<br>（./:/workspaces）"| devcontainer
    srvDir1 -.->|"バインドマウント<br>（./backend:/app）"| srvCon1
    srvDir2 -.->|"バインドマウント<br>（./database/...:/etc/postgresq/...:ro"| srvCon2

    %% ネットワーク
    devcontainer --- network
    srvCon1 --- network
    srvCon2 --- network

    %% 名前付きボリューム
    namedVolume1 --- devcontainer
    namedVolume1 --- srvCon1
    namedVolume2 --- devcontainer
    namedVolume2 --- srvCon2

    %% 位置調整
    repoAll ~~~ namedVolume1
    devcontainer ~~~ srvCon1
    srvCon1 ~~~ srvCon2
```

### 前提

必要なツールは、

- git
- Dev Containers:
  - CLIでも良いが、拡張機能としてサポートしているエディタ・IDEが楽。
  - 以降VSCodeでの[Dev Containers拡張](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)を前提とする。
  - また、VSCode拡張経由でCLI版Dev Containersを導入する場合は、コマンドパレットで`Dev Containers: Install devcontainer CLI`する。
- Dockerコンテナが扱える仮想化プラットフォーム: DockerやOrbStackなど。
- Prettier: 各種ドキュメント系の整形。（Dev Contaienrs上なら意識しなくて良い、ホストならNode.jsが必要かつ`npm ci`を叩く。）
- （推奨）[Taskfile](https://taskfile.dev/docs/installation): タスクランナー、なくても`Taskfile.yml`上の定義を見れば作業できる。
- （推奨）[SSH Agent](../docs/ssh-agent.md): コンテナ内でホストの秘密鍵を使ってgit操作するためのもの、あると操作感がホストの時と同じになる。
- （推奨）[go-jsonnet](../docs/リポジトリに対する個人設定の扱い.md#マージ): リポジトリ用の設定（コミット管理）と個人用の設定を適用して起動設定を作るためのマージ作業に使うコマンド、リポ設定のみで開発またはDev Containersを使わないなら不要。

### セットアップ手順

コマンドはシェルを想定。
Windowsの場合はgit-bashを使うか適宜読み替える。

#### リポジトリ調整

> [!IMPORTANT]
> WindowsでAirのホットリロードを使うには、以下のどちらかを行う必要がある。
> 理由はWindows上のディレクトリのバインドマウントではファイル変更が検知されないから。
>
> - リポジトリをWSL2のファイルシステム上（`~/`配下など）に配置する。
> - `.env`の`AIR_POLL`を`true`にする。
>
> 後者はポーリングのためCPU負荷が上がるため、できれば前者が良い。

```bash
# 取得
git clone git@github.com:re-kousei-s/ddd-sample-ca-go-echo.git
cd ddd-sample-ca-go-echo

# 環境変数設定
cp .env.example .env
# コピー後、値を`.env.example`の各値の説明に従って調整
```

<!-- TODO: マイグレーションなどはDBのコードができてから -->

#### DevContainerの起動

コマンドパレット（`>Dev COntainers: Reopen in Container`）またはCLIで起動。

プロジェクトの設定（`.vscode/settings.json`, `.devcontainer/fullstack/devcontainer.json`）に、開発者個人としての設定を追加したい場合は、[ここ](../docs/リポジトリに対する個人設定の扱い.md)を参照。

#### 動作確認

```bash
# devcontainer内
curl http://backend:<BACKEND_PORT>/health/live

# ホスト
curl http://localhost:<BACKEND_PORT>/health/live
```

さらに、ブラウザで`localhost:<BACKEND_PORT>health/live`にアクセス。

### よく使うコマンド

[`Taskfile.yml`](../Taskfile.yml)に記載。

### DevContainerに関して

compose.yamlを用いたDevContainerでツールを揃えることを想定しているが、ローカルで開発しても構わない。

[リポジトリに対する個人設定の扱い](../docs/リポジトリに対する個人設定の扱い.md)

## コミット規約

[Conventional Commits](https://www.conventionalcommits.org/ja/v1.0.0/)を想定。

簡易説明。

- コミットの書き方: `type: comment`

- よくつかうtype
  - feat: 機能追加
  - fix: バグ修正
  - build: ビルド設定変更
  - docs: ドキュメント変更
  - chore: その他
- CCには含まれていないが使いがちなtype
  - wip: 作業途中

## ブランチ戦略

Issue駆動を想定。

簡易説明。

1. Issueを作成する。
2. ブランチを切る。
3. Issueに紐づくPRを出す。
4. 作業をして適宜「commit・push・PR上で議論」する。
5. 作業が一旦完了したら、PRを清書する。
6. レビューを行う。
7. 問題なければmerge（コンフリクト対処はここ）する、問題あれば4に戻る。

# SSH Agent

開発コンテナ内部でgit操作を行うために、ホストのSSH Agentの起動と鍵の登録を行う。

## 環境構築

以下をホスト側で実行。

### Linux

```bash
# ssh-agentの起動
eval $(ssh-agent)
# 鍵の登録。デフォでない場合は指定する。
ssh-add
```

### MacOS

```bash
# ssh-agentの起動
eval $(ssh-agent)
# 鍵の登録。デフォでない場合は指定する。
ssh-add
```

```config:~/.ssh/config
Host *
  AddKeysToAgent yes
  UseKeychain yes
```

### Windows

管理者権限で開く。

```powershell
# 自動起動に設定。
Get-Service ssh-agent | Set-Service -StartupType Automatic
# サービスの起動。
Start-Service ssh-agent
# 確認。
Get-Service ssh-agent

# 鍵の登録
ssh-add
```

## 疎通

コンテナ側で確認を行う。

```bash
ssh-add -l
ssh -T git@github.com
```

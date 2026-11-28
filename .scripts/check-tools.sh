#!/bin/sh

# このリポジトリで必要・推奨されるツールの検証スクリプト。
# また、ドキュメントとしての役割も兼ねる。
#
# 開発前に走らせること。
# 単体実行: `sh ./.scripts/check-tools.sh`
# task経由: `task setup:check` or `task setup`

HAS_ERROR=0
HAS_WARN=0

check_required() {
  cmd=$1
  url=$2

  if ! command -v "${cmd}" > /dev/null 2>&1; then
    echo "[FAIL] [REQUIRED]: ${cmd} - ${url}"
    HAS_ERROR=1
  else
    echo "[ OK ] [REQUIRED]: ${cmd}"
  fi
}

check_required_subcmd() {
  run=$1
  display_cmd=$2
  url=$3

  if ! eval "${run}" > /dev/null 2>&1; then
    echo "[FAIL] [REQUIRED]: ${display_cmd} - ${url}"
    HAS_ERROR=1
  else
    echo "[ OK ] [REQUIRED]: ${display_cmd}"
  fi
}

check_required_daemon() {
  run=$1
  display_cmd=$2
  url=$3

  if ! eval "${run}" > /dev/null 2>&1; then
    echo "[FAIL] [REQUIRED]: ${display_cmd} - ${url}"
    HAS_ERROR=1
  else
    echo "[ OK ] [REQUIRED]: ${display_cmd}"
  fi
}

check_recommended() {
  cmd=$1
  url=$2

  if ! command -v "${cmd}" > /dev/null 2>&1; then
    echo "[ -- ] [RECOMMENDED]: ${cmd} - ${url}"
    HAS_WARN=1
  else
    echo "[ OK ] [RECOMMENDED]: ${cmd}"
  fi
}

echo ""
echo "Checking tools..."
echo "--------------------------------"

# host

check_required "git" "https://github.com/git-guides/install-git"
check_required "docker" "https://docs.docker.com/engine/install/"
check_required_subcmd "docker compose version" "docker compose" "https://docs.docker.com/compose/install/"
check_required_daemon "docker info" "docker daemon" "https://docs.docker.jp/v1.9/engine/articles/configuring.html"

# host or devcontainer srv

check_recommended "gh" "https://github.com/cli/cli?ref_product=cli&ref_type=engagement&ref_style=text#installation"
check_recommended "task" "https://taskfile.dev/docs/installation"
check_recommended "code" "https://code.visualstudio.com/docs/setup/mac#_launch-vs-code-from-the-command-line"

echo "--------------------------------"

if [ $HAS_ERROR -ne 0 ]; then
  echo "Required tools are missing. Install them and retry."
  exit 1
fi

echo "All required tools are available."
echo ""

if [ $HAS_WARN -ne 0 ]; then
  echo "Some recommended tools are missing. See above."
fi

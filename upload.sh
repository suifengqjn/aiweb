#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"

server="root@43.142.153.139"
port=22
remote_dir="/root/server/aiweb"

if [[ ! -x aiweb || ! -s front/dist/index.html ]]; then
  echo '缺少 aiweb 或 front/dist/index.html，请先运行 ./build.sh' >&2
  exit 1
fi

echo '[1/2] 上传前端页面'
ssh -p "$port" "$server" "mkdir -p '$remote_dir/front'"
scp -P "$port" -r front/dist "$server:$remote_dir/front/"

echo '[2/2] 上传 Go 服务'
scp -P "$port" aiweb "$server:$remote_dir/new_aiweb"

echo '上传完成，服务端可执行 ./restart.sh 切换到新版程序。'

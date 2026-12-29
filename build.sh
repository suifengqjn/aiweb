#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"

for tool in node npm go; do
  if ! command -v "$tool" >/dev/null; then
    echo "构建失败，请先安装 $tool" >&2
    exit 1
  fi
done

stage=$(mktemp -d "$PWD/.build.XXXXXX")
cleanup() {
  if [[ -d "$stage/previous" && ! -e front/dist ]]; then
    mv "$stage/previous" front/dist
  fi
  rm -rf "$stage"
}
trap cleanup EXIT

echo '[1/2] 构建 Vue 前端'
(
  cd front
  npm ci --include=dev --prefer-offline --no-audit --no-fund
  npm run build -- --outDir "$stage/dist" --emptyOutDir
)
test -s "$stage/dist/index.html"

export GOOS="${GOOS:-linux}" GOARCH="${GOARCH:-amd64}" CGO_ENABLED="${CGO_ENABLED:-0}"
echo "[2/2] 编译 Go 服务 ($GOOS/$GOARCH)"
go build -trimpath -o "$stage/aiweb" .

# Replace the previous build only after both steps succeed.
if [[ -d front/dist ]]; then
  mv front/dist "$stage/previous"
fi
mv "$stage/dist" front/dist
mv -f "$stage/aiweb" aiweb

echo '构建完成，请一起部署 aiweb 和 front/dist/'

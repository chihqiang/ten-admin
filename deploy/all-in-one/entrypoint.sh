#!/bin/sh
set -eu

# 首次启动生成请求解密密钥；生产环境应挂载固定密钥覆盖。
KEY_DIR=/app/data/security
KEY_FILE="$KEY_DIR/dev.pem"
if [ ! -f "$KEY_FILE" ]; then
  mkdir -p "$KEY_DIR"
  openssl genrsa -out "$KEY_FILE" 2048
fi

exec supervisord -c /etc/supervisord.conf

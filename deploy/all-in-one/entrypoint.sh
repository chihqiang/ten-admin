#!/bin/sh
set -eu

# 私钥禁止其他用户读取。
umask 077

# 首次启动生成请求解密密钥；生产环境应挂载固定密钥覆盖。
KEY_DIR=/app/data/security
KEY_FILE="$KEY_DIR/docker.pem"
if [ ! -f "$KEY_FILE" ]; then
  mkdir -p "$KEY_DIR"
  openssl genrsa -out "$KEY_FILE" 2048
  chmod 600 "$KEY_FILE"
fi

exec supervisord -c /etc/supervisord.conf

#!/bin/bash

# 提交修改脚本
# 使用方式: ./commit.sh "修改描述"

COMMIT_MSG="${1:-fix: 修复 Go 版本兼容性问题}

- 将 go.mod 从 Go 1.24 降级到 Go 1.22
- 更新 Dockerfile 使用 golang:1.22-alpine
- 更新 CI 配置使用 Go 1.22
- 移除未使用的 strconv 导入"

echo "提交信息:"
echo "$COMMIT_MSG"
echo ""

git add -A
git commit -m "$COMMIT_MSG"
git push origin main

echo "提交完成！"

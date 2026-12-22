#!/usr/bin/env bash
# 检查 PR 提交范围内的作者、提交者与提交信息，拒绝 Claude/Anthropic 归属的提交。
set -euo pipefail

base_sha="${BASE_SHA:-}"
head_sha="${HEAD_SHA:-}"

if [[ -z "$base_sha" || -z "$head_sha" ]]; then
  echo "::error::BASE_SHA 与 HEAD_SHA 为必填环境变量。"
  exit 2
fi

if ! git cat-file -e "${base_sha}^{commit}" 2>/dev/null; then
  echo "::error::找不到基线提交：${base_sha}"
  exit 2
fi

if ! git cat-file -e "${head_sha}^{commit}" 2>/dev/null; then
  echo "::error::找不到 PR 头提交：${head_sha}"
  exit 2
fi

pattern='(claude|anthropic)'
failed=0

while IFS= read -r sha; do
  [[ -z "$sha" ]] && continue

  fields=(
    "作者姓名:%an"
    "作者邮箱:%ae"
    "提交者姓名:%cn"
    "提交者邮箱:%ce"
  )

  for entry in "${fields[@]}"; do
    label="${entry%%:*}"
    format="${entry#*:}"
    value="$(git show -s --format="$format" "$sha")"
    if printf '%s\n' "$value" | grep -Eiq "$pattern"; then
      echo "::error::commit ${sha} 的${label}包含 Claude/Anthropic 标识。"
      failed=1
    fi
  done

  message="$(git show -s --format='%B' "$sha")"
  if printf '%s\n' "$message" | grep -Eiq "$pattern"; then
    echo "::error::commit ${sha} 的提交信息包含 Claude/Anthropic 标识。"
    failed=1
  fi
done < <(git rev-list "${base_sha}..${head_sha}")

if (( failed != 0 )); then
  echo "::error::本项目不欢迎 Claude/Anthropic 提交的代码，建议使用 dsh、CodeBuddy 等国产 AI Agent 重新提交 PR。"
  exit 1
fi

echo "PR 提交检查通过：未发现 Claude/Anthropic 标识。"

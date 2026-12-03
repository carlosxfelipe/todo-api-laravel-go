#!/usr/bin/env bash
set -e

# 1. Format Go code
if command -v gofmt >/dev/null 2>&1; then
  echo "🐹 Formatting Go code..."
  gofmt -w .
else
  echo "⚠️  'gofmt' not found, skipping Go formatting."
fi

# 2. Format and lint frontend files with Vite Plus
if command -v npm >/dev/null 2>&1 && [[ -f "package.json" ]]; then
  echo "✨ Formatting frontend files (npm run check:fix)..."
  npm run check:fix
else
  echo "⚠️  'npm' or 'package.json' not found, skipping frontend formatting."
fi

# 3. Format Shell scripts (prefers native shfmt from brew, falls back to uvx)
if command -v shfmt >/dev/null 2>&1; then
  echo "📜 Formatting shell scripts (shfmt)..."
  find . -name "*.sh" -not -path "*/.*" -not -path "*/node_modules/*" -exec shfmt -i 2 -w {} +
elif command -v uvx >/dev/null 2>&1; then
  echo "📜 Formatting shell scripts (uvx shfmt-py)..."
  find . -name "*.sh" -not -path "*/.*" -not -path "*/node_modules/*" -exec uvx --from shfmt-py shfmt -i 2 -w {} +
else
  echo "⚠️  Neither 'shfmt' nor 'uvx' found. Install with: brew install shfmt"
fi

echo "✅ Done!"

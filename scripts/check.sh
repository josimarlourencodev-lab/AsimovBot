#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

export PYTHONDONTWRITEBYTECODE=1

echo "==> sintaxe"
python -m compileall -q asimovbot tests

echo "==> testes"
python -m unittest discover -s tests -v

echo "Pronto. Rode: python -m asimovbot.gateway"

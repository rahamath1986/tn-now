#!/usr/bin/env bash
set -euo pipefail

# Install Flutter SDK into Render's build cache if not already present
FLUTTER_DIR="${HOME}/flutter"
if ! command -v flutter >/dev/null 2>&1; then
  if [ ! -d "${FLUTTER_DIR}" ]; then
    echo "Installing Flutter stable SDK..."
    git clone https://github.com/flutter/flutter.git --depth 1 -b stable "${FLUTTER_DIR}"
  fi
  export PATH="${FLUTTER_DIR}/bin:${PATH}"
fi

flutter --version
flutter config --enable-web --no-analytics

# Normalize API base URL (Render fromService host omits scheme)
API_URL="${TN24_API_BASE_URL:-https://www.tn24.in}"
if [[ "${API_URL}" != http://* && "${API_URL}" != https://* ]]; then
  API_URL="https://${API_URL}"
fi
API_URL="${API_URL%/}"

echo "Building TN24 Flutter Web App against API: ${API_URL}"
flutter pub get
flutter build web --release --dart-define=TN24_API_BASE_URL="${API_URL}"

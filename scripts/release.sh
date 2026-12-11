#!/usr/bin/env bash
set -euo pipefail

MODE="${1:-release}" # release | publish
RAW_VER="${2:-}"
LOCAL_ONLY="${LOCAL:-0}"

VER="${RAW_VER#v}"
if [ -z "$VER" ]; then
  echo "Usage: make release v=0.1.3  (or make publish [v=0.1.2])"
  exit 1
fi

TAG="v${VER}"
ARCH="$(uname -m | sed 's/x86_64/amd64/')"
DIST_DIR="build/darwin-${ARCH}"
DMG_PATH="${DIST_DIR}/lark-${VER}-${ARCH}.dmg"
CONFIG_FILE="mygo.config.ts"
NOTES_FILE=""
trap 'rm -f "${NOTES_FILE:-}"' EXIT

generate_notes() {
  local target_tag="$1"
  local notes_file="$2"
  local prev_tag
  prev_tag="$(git tag --sort=-v:refname | grep -v "^${target_tag}$" | head -n 1 || true)"

  local range
  if [ -n "$prev_tag" ]; then
    range="${prev_tag}..${target_tag}"
  else
    range="${target_tag}"
  fi

  local commits
  commits="$(git log "$range" --no-merges --pretty=format:"- %s (%h)" | grep -vE "^- chore: release v" || true)"
  if [ -z "$commits" ]; then
    commits="- Maintenance release"
  fi

  {
    echo "## 更新内容"
    echo ""
    echo "$commits"
    if [ -n "$prev_tag" ]; then
      echo ""
      echo "**变更范围**: \`${prev_tag}...${target_tag}\`"
    fi
  } > "$notes_file"
}

publish_github() {
  local tag="$1"
  local dmg="$2"

  if ! command -v gh >/dev/null 2>&1; then
    echo "Error: gh CLI not found. Install via: brew install gh"
    exit 1
  fi

  if [ ! -f "$dmg" ]; then
    echo "DMG not found at $dmg, building..."
    make build
  fi

  NOTES_FILE="$(mktemp)"
  local notes_file="$NOTES_FILE"
  generate_notes "$tag" "$notes_file"

  echo "Pushing branch and tag ${tag} to origin..."
  git push
  git push origin "$tag"

  echo "Release notes:"
  cat "$notes_file"
  echo ""

  if gh release view "$tag" >/dev/null 2>&1; then
    echo "Updating existing GitHub release ${tag}..."
    gh release edit "$tag" --title "Lark ${tag}" --notes-file "$notes_file"
    gh release upload "$tag" "$dmg" --clobber
  else
    echo "Creating GitHub release ${tag}..."
    gh release create "$tag" "$dmg" --title "Lark ${tag}" --notes-file "$notes_file"
  fi
}

case "$MODE" in
  release)
    if git rev-parse "$TAG" >/dev/null 2>&1; then
      echo "Error: git tag ${TAG} already exists (use 'make publish v=${VER}' to publish it to GitHub)"
      exit 1
    fi

    make version v="$VER"
    make check
    make build

    git add "$CONFIG_FILE"
    if ! git diff --cached --quiet; then
      git commit -m "chore: release ${TAG}"
    fi
    git tag -a "$TAG" -m "Release ${TAG}"
    echo "Tagged ${TAG}: ${DMG_PATH}"

    if [ "$LOCAL_ONLY" != "1" ]; then
      publish_github "$TAG" "$DMG_PATH"
    fi
    ;;

  publish)
    if ! git rev-parse "$TAG" >/dev/null 2>&1; then
      echo "Error: git tag ${TAG} does not exist"
      exit 1
    fi
    publish_github "$TAG" "$DMG_PATH"
    ;;

  *)
    echo "Unknown mode: $MODE"
    exit 1
    ;;
esac

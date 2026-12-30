#!/usr/bin/env bash
# Perform a true 3-way ORT merge against SagerNet/sing-box using git merge-tree
# WITHOUT importing any upstream commits into this repository's history.
# Usage: scripts/merge-upstream.sh <target_tag> [--apply-conflicts]
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
  echo "Usage: $0 <target_tag> [--apply-conflicts]" >&2
  exit 1
fi

TARGET_TAG="$1"
APPLY_CONFLICTS="false"
if [[ "${2:-}" == "--apply-conflicts" ]]; then
  APPLY_CONFLICTS="true"
elif [[ -n "${2:-}" ]]; then
  echo "Unknown option: $2" >&2
  exit 1
fi

STATE_FILE=".github/upstream-state.json"
if [[ ! -f "${STATE_FILE}" ]]; then
  echo "ERROR: ${STATE_FILE} not found (run from repository root)" >&2
  exit 1
fi

BASE_TAG="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["sing_box_base"])' "${STATE_FILE}")"
if [[ -z "${BASE_TAG}" ]]; then
  echo "ERROR: sing_box_base is empty in ${STATE_FILE}" >&2
  exit 1
fi

echo "[merge-upstream] base=${BASE_TAG} target=${TARGET_TAG}"

# Fetch ONLY the two tag trees directly by URL into private refs (never adding an 'upstream'
# remote that would hijack gh CLI default target, and never touching refs/tags/* or HEAD ancestry)
git fetch --no-tags --depth=1 https://github.com/SagerNet/sing-box.git \
  "refs/tags/${BASE_TAG}:refs/upstream-tags/${BASE_TAG}" \
  "refs/tags/${TARGET_TAG}:refs/upstream-tags/${TARGET_TAG}"

strip_workflows_tree() {
  local ref="$1"
  local tmp_idx="/tmp/git-idx-strip.$$.$RANDOM"
  local tree
  rm -f "${tmp_idx}"
  GIT_INDEX_FILE="${tmp_idx}" git read-tree "${ref}^{tree}"
  GIT_INDEX_FILE="${tmp_idx}" git rm -r -f --cached --ignore-unmatch .github/workflows >/dev/null 2>&1 || true
  tree="$(GIT_INDEX_FILE="${tmp_idx}" git write-tree)"
  rm -f "${tmp_idx}"
  printf '%s\n' "${tree}"
}

BASE_TREE="$(strip_workflows_tree "refs/upstream-tags/${BASE_TAG}")"
TARGET_TREE="$(strip_workflows_tree "refs/upstream-tags/${TARGET_TAG}")"
OUR_TREE="$(git rev-parse 'HEAD^{tree}')"

CONFLICTS_OUT="/tmp/merge_upstream_conflicts.txt"
rm -f "${CONFLICTS_OUT}"

set +e
MT_OUT="$(git merge-tree --write-tree --name-only --no-messages \
  --merge-base="${BASE_TREE}" "${OUR_TREE}" "${TARGET_TREE}" 2>&1)"
MT_RC=$?
set -e

if [[ "${MT_RC}" -eq 0 ]]; then
  MERGED_TREE="$(printf '%s\n' "${MT_OUT}" | head -n 1)"
  git read-tree --reset -u "${MERGED_TREE}"

  # Guard: ensure upstream never modifies our .github/workflows/*
  WF_DIFF="$(git diff --cached --name-only -- .github/workflows/ || true)"
  if [[ -n "${WF_DIFF}" ]]; then
    echo "ERROR: unexpected .github/workflows changes staged: ${WF_DIFF}" >&2
    exit 1
  fi

  python3 - "${STATE_FILE}" "${TARGET_TAG}" << 'PY'
import json, sys
path, target = sys.argv[1], sys.argv[2]
data = json.load(open(path))
data["sing_box_base"] = target
with open(path, "w") as f:
    json.dump(data, f, indent=2)
    f.write("\n")
PY
  git add "${STATE_FILE}"
  echo "[merge-upstream] Clean 3-way merge applied (${BASE_TAG} -> ${TARGET_TAG})."
  exit 0
elif [[ "${MT_RC}" -eq 1 ]]; then
  CONFLICT_TREE="$(printf '%s\n' "${MT_OUT}" | head -n 1)"
  printf '%s\n' "${MT_OUT}" | tail -n +2 | sed '/^$/d' > "${CONFLICTS_OUT}"
  echo "[merge-upstream] Merge conflicts detected:" >&2
  cat "${CONFLICTS_OUT}" >&2
  if [[ "${APPLY_CONFLICTS}" == "true" ]]; then
    git read-tree --reset -u "${CONFLICT_TREE}"
    # merge-tree emits Git-quoted paths, accepted by --pathspec-from-file.
    git --literal-pathspecs reset -q HEAD --pathspec-from-file="${CONFLICTS_OUT}"
    echo "[merge-upstream] Conflicts left unstaged. Resolve them, stage the fixes and run git diff --cached --check before committing." >&2
  fi
  exit 2
else
  echo "ERROR: git merge-tree failed (rc=${MT_RC}): ${MT_OUT}" >&2
  exit 1
fi

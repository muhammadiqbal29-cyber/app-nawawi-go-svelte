#!/usr/bin/env bash

# Menyimpan hanya N file terbaru pada direktori target dan menghapus sisanya.
# Mencetak jumlah file yang dihapus ke stdout (0 jika belum melebihi batas).
rotate_keep_latest() {
  local target_dir="$1"
  local pattern="$2"
  local keep_count="${3:-20}"

  if [[ ! -d "$target_dir" ]]; then
    echo 0
    return 0
  fi

  local files=()
  mapfile -t files < <(
    find "$target_dir" -maxdepth 1 -type f -name "$pattern" -printf '%T@ %p\n' 2>/dev/null \
      | sort -rn \
      | cut -d' ' -f2-
  )

  local total="${#files[@]}"
  if [[ "$total" -gt "$keep_count" ]]; then
    local old_file
    for old_file in "${files[@]:$keep_count}"; do
      rm -f "$old_file"
    done
    echo "$((total - keep_count))"
  else
    echo 0
  fi
}

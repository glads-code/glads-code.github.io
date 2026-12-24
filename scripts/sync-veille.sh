#!/usr/bin/env bash
# Copie les résumés quotidiens du dépôt privé glads-code/veille-techno
# vers content/fr/veille/resumes/ (pages publiées sous /veille/, en noindex).
# Les revues des projets et la liste des décisions en attente restent dans le
# dépôt privé : elles décrivent l'organisation interne et la sécurité des projets.
# Les passages entre les lignes <!-- prive --> et <!-- /prive --> restent aussi
# dans le dépôt privé.
# Usage : scripts/sync-veille.sh <chemin du clone veille-techno>
set -euo pipefail
src=${1:?chemin du dépôt veille-techno}
dst="$(cd "$(dirname "$0")/.." && pwd)/content/fr/veille"

convert() { # $1 source, $2 destination, $3 date ISO
  local title
  title=$(grep -m1 '^# ' "$1" | sed 's/^# //; s/"/\\"/g')
  mkdir -p "$(dirname "$2")"
  {
    printf -- '---\ntitle: "%s"\ndate: %s\nsitemap:\n  disable: true\n---\n\n' "$title" "$3"
    # le titre est affiché par le layout : on retire le premier H1
    awk '!done && /^# /{done=1; next}
         /^<!-- *prive *-->[[:space:]]*$/{skip=1; next}
         /^<!-- *\/prive *-->[[:space:]]*$/{skip=0; next}
         !skip{print}' "$1"
  } > "$2"
}

for f in "$src"/resumes/[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9].md; do
  [ -e "$f" ] || continue
  n=$(basename "$f" .md)
  convert "$f" "$dst/resumes/$n.md" "$n"
done

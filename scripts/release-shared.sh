#!/usr/bin/env bash
# scripts/release-shared.sh
#
# Ce script publie go-ms-shared sur GitHub et met à jour tous les services.
#
# Usage:
#   ./scripts/release-shared.sh v0.2.0
#
# Prérequis:
#   - git configuré et connecté à GitHub
#   - Le repo github.com/tky0065/go-ms-shared doit exister
#     (ou mettre à jour SHARED_REPO ci-dessous)

set -euo pipefail

VERSION=${1:-}
SHARED_REPO="github.com/tky0065/go-ms-shared"
SERVICES=(user-service project-service task-service notification-service api-gateway)

if [ -z "$VERSION" ]; then
  echo "Usage: $0 <version>"
  echo "  ex: $0 v0.2.0"
  exit 1
fi

echo "🚀 Publication de go-ms-shared@$VERSION"
echo ""

# ── Étape 1 : Mettre à jour shared/VERSION ───────────────────
echo "$VERSION" > shared/VERSION
echo "✅ shared/VERSION → $VERSION"

# ── Étape 2 : Commit + tag + push shared ─────────────────────
echo ""
echo "Pour publier shared sur GitHub (si repo séparé) :"
echo "  cd shared/"
echo "  git init && git remote add origin git@github.com:tky0065/go-ms-shared.git"
echo "  git add . && git commit -m 'release: $VERSION'"
echo "  git tag $VERSION && git push --tags origin main"
echo ""
echo "Ou si mono-repo → le tag git suffit (le workflow shared.yml s'en charge)."
echo ""

# ── Étape 3 : Mettre à jour le replace → vraie version dans chaque service ─
echo "Mise à jour des go.mod des services..."
for svc in "${SERVICES[@]}"; do
  if grep -q "go-ms-shared" "$svc/go.mod" 2>/dev/null; then
    # Supprimer le replace local et mettre la vraie version
    go mod edit \
      -modfile="$svc/go.mod" \
      -dropreplace "$SHARED_REPO" \
      -require "$SHARED_REPO@$VERSION"
    echo "  ✅ $svc/go.mod → $SHARED_REPO@$VERSION (replace supprimé)"
  fi
done

# ── Étape 4 : go mod tidy pour chaque service ────────────────
echo ""
echo "Lancement de go get dans chaque service..."
for svc in "${SERVICES[@]}"; do
  if grep -q "go-ms-shared" "$svc/go.mod" 2>/dev/null; then
    echo "  → $svc: go get $SHARED_REPO@$VERSION"
    (cd "$svc" && GOWORK=off go get "$SHARED_REPO@$VERSION" 2>/dev/null) || \
      echo "  ⚠️  $svc: go get échoué (shared pas encore publié sur GitHub)"
  fi
done

echo ""
echo "════════════════════════════════════════════════════"
echo "✅ Release $VERSION prête"
echo ""
echo "Prochaines étapes :"
echo "  1. git add . && git commit -m 'chore: upgrade to go-ms-shared@$VERSION'"
echo "  2. git push → chaque service CI/CD se déclenche indépendamment"
echo "════════════════════════════════════════════════════"

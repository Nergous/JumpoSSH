#!/usr/bin/env bash
# Builds in dist/: jumpossh_<version>_<arch>.deb (Debian/Ubuntu), jumpossh-<version>-<arch>.rpm (Fedora/openSUSE,
# when rpmbuild is installed), arch/PKGBUILD (Arch, x86_64 only) and jumpossh-<version>-linux-<arch>.tar.gz.
# Run on Linux from anywhere: installer/linux/build.sh [version]
# Needs: go, node + npm, gcc, pkg-config, libgtk-3-dev, libwebkit2gtk-4.1-dev, dpkg-deb (fakeroot optional).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# The version comes from the VERSION file (override with the first argument for a test build).
VERSION="${1:-$(tr -d "[:space:]" < "$ROOT/VERSION")}"
cd "$ROOT"
ARCH="$(dpkg --print-architecture 2>/dev/null || echo amd64)"
OUT="$ROOT/dist"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
mkdir -p "$OUT"
export GOFLAGS="-buildvcs=false"

echo "== frontend (the Go package embeds frontend/dist, so it is built first)"
( cd frontend
  [ -d node_modules ] || npm ci
  npm test
  npm run build )

echo "== tests"
go test -tags production,gtk3 ./...

echo "== binary"
LDFLAGS="-s -w -X jumpossh/internal/app.version=$VERSION"
# installer/update-public.key (see tools/signmanifest) makes the build accept only signed update manifests.
if [ -f installer/update-public.key ]; then
  LDFLAGS="$LDFLAGS -X jumpossh/internal/app.updatePublicKey=$(tr -d '[:space:]' < installer/update-public.key)"
  echo "update manifests must be signed (installer/update-public.key)"
elif [ "${ALLOW_UNSIGNED:-}" = 1 ]; then
  echo "TEST BUILD: no installer/update-public.key, this build accepts unsigned update manifests" >&2
else
  echo "installer/update-public.key is missing: a release must only trust signed update manifests" >&2
  echo "(make one with: go run ./tools/signmanifest keygen -out installer; ALLOW_UNSIGNED=1 for a test build)" >&2
  exit 1
fi
go build -trimpath -tags production,gtk3 -ldflags "$LDFLAGS" -o "$STAGE/jumpossh" ./cmd/jumpossh

echo "== tar.gz"
PKG="jumpossh-$VERSION-linux-$ARCH"
mkdir -p "$STAGE/$PKG"
cp "$STAGE/jumpossh" "$STAGE/$PKG/"
cp "$STAGE/jumpossh" "$OUT/jumpossh"   # bare binary: the self-update asset (installer/make-manifest.ps1)
cp installer/linux/jumpossh.desktop "$STAGE/$PKG/"
cp build/appicon.png "$STAGE/$PKG/jumpossh.png"
cp README.md LICENSE "$STAGE/$PKG/"
tar -C "$STAGE" -czf "$OUT/$PKG.tar.gz" "$PKG"

echo "== deb"
D="$STAGE/deb"
install -Dm755 "$STAGE/jumpossh" "$D/usr/bin/jumpossh"
install -Dm644 installer/linux/jumpossh.desktop "$D/usr/share/applications/jumpossh.desktop"
install -Dm644 build/appicon.png "$D/usr/share/icons/hicolor/256x256/apps/jumpossh.png"
install -Dm644 LICENSE "$D/usr/share/doc/jumpossh/copyright"
mkdir -p "$D/DEBIAN"
SIZE="$(du -sk "$D/usr" | cut -f1)"
cat > "$D/DEBIAN/control" <<EOF
Package: jumpossh
Version: $VERSION
Section: net
Priority: optional
Architecture: $ARCH
Installed-Size: $SIZE
Depends: libgtk-3-0, libwebkit2gtk-4.1-0
Recommends: gnome-keyring | kwalletmanager
Maintainer: nergous <nergous6@yandex.ru>
Description: SSH launcher with jump hosts and an embedded terminal
 Pick a server from a list and get a terminal tab, connecting through a chain of
 jump hosts. Passwords are kept in the system keyring (Secret Service).
EOF
cat > "$D/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database -q /usr/share/applications || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -q -t /usr/share/icons/hicolor || true
exit 0
EOF
chmod 755 "$D/DEBIAN/postinst"
if command -v fakeroot >/dev/null 2>&1; then
  fakeroot dpkg-deb --build "$D" "$OUT/jumpossh_${VERSION}_${ARCH}.deb"
else
  dpkg-deb --root-owner-group --build "$D" "$OUT/jumpossh_${VERSION}_${ARCH}.deb"
fi
if command -v rpmbuild >/dev/null 2>&1 && [ "$ARCH" = amd64 ]; then
  echo "== rpm"
  RT="$STAGE/rpm"; mkdir -p "$RT"
  rpmbuild -bb --quiet --define "_topdir $RT" --define "ver $VERSION" --define "srcdir $STAGE/$PKG" \
    installer/linux/jumpossh.spec
  cp "$RT"/RPMS/*/jumpossh-"$VERSION"-*.rpm "$OUT/"
fi

if [ "$ARCH" = amd64 ]; then
  echo "== arch"
  mkdir -p "$OUT/arch"
  cp "$OUT/$PKG.tar.gz" "$OUT/arch/"
  sed -e "s/@VERSION@/$VERSION/" -e "s/@SHA256@/$(sha256sum "$OUT/$PKG.tar.gz" | cut -d' ' -f1)/" \
    installer/linux/PKGBUILD.in > "$OUT/arch/PKGBUILD"
fi
ls -lR "$OUT" | grep -E 'jumpossh|PKGBUILD'
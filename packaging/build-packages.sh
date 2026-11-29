#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"
PKG_DIR="${ROOT_DIR}/packaging"
VERSION="${VERSION:-$(git describe --tags --abbrev=0 | sed 's/^v//')}"

mkdir -p "${DIST_DIR}"

echo "==> Building UI and binary with embedded desktop UI..."
cd "${ROOT_DIR}"
make build

BIN="${ROOT_DIR}/bin/carryover"
if [ ! -f "${BIN}" ]; then
    echo "Binary ${BIN} not found!"
    exit 1
fi

echo "==> Building Debian (.deb) package..."
DEB_STAGING="${PKG_DIR}/deb"
mkdir -p "${DEB_STAGING}/usr/bin"
mkdir -p "${DEB_STAGING}/usr/share/applications"
mkdir -p "${DEB_STAGING}/usr/share/icons/hicolor/scalable/apps"

cp "${BIN}" "${DEB_STAGING}/usr/bin/carryover"
cp "${PKG_DIR}/carryover-gui" "${DEB_STAGING}/usr/bin/carryover-gui"
chmod 755 "${DEB_STAGING}/usr/bin/carryover" "${DEB_STAGING}/usr/bin/carryover-gui"
cp "${PKG_DIR}/carryover.desktop" "${DEB_STAGING}/usr/share/applications/"
cp "${PKG_DIR}/carryover.svg" "${DEB_STAGING}/usr/share/icons/hicolor/scalable/apps/"
mkdir -p "${DEB_STAGING}/usr/share/carryover/assets"
cp -r "${ROOT_DIR}/assets/"* "${DEB_STAGING}/usr/share/carryover/assets/"

dpkg-deb -Zxz --build --root-owner-group "${DEB_STAGING}" "${DIST_DIR}/carryover_${VERSION}_amd64.deb"
echo "Created: ${DIST_DIR}/carryover_${VERSION}_amd64.deb"

echo "==> Packaging AppImage root structure..."
APPIMAGE_DIR="${DIST_DIR}/AppDir"
rm -rf "${APPIMAGE_DIR}"
mkdir -p "${APPIMAGE_DIR}/usr/bin"
mkdir -p "${APPIMAGE_DIR}/usr/share/applications"
mkdir -p "${APPIMAGE_DIR}/usr/share/icons/hicolor/scalable/apps"

cp "${BIN}" "${APPIMAGE_DIR}/usr/bin/carryover"
cp "${PKG_DIR}/carryover-gui" "${APPIMAGE_DIR}/usr/bin/carryover-gui"
chmod 755 "${APPIMAGE_DIR}/usr/bin/carryover" "${APPIMAGE_DIR}/usr/bin/carryover-gui"
cp "${PKG_DIR}/carryover.desktop" "${APPIMAGE_DIR}/"
cp "${PKG_DIR}/carryover.desktop" "${APPIMAGE_DIR}/usr/share/applications/"
cp "${PKG_DIR}/carryover.svg" "${APPIMAGE_DIR}/"
cp "${PKG_DIR}/carryover.svg" "${APPIMAGE_DIR}/usr/share/icons/hicolor/scalable/apps/"
mkdir -p "${APPIMAGE_DIR}/usr/share/carryover/assets"
cp -r "${ROOT_DIR}/assets/"* "${APPIMAGE_DIR}/usr/share/carryover/assets/"
cp "${PKG_DIR}/appimage/AppRun" "${APPIMAGE_DIR}/AppRun"
chmod 755 "${APPIMAGE_DIR}/AppRun"

tar -czf "${DIST_DIR}/carryover_${VERSION}_AppDir.tar.gz" -C "${DIST_DIR}" AppDir
echo "Created: ${DIST_DIR}/carryover_${VERSION}_AppDir.tar.gz"

echo "==> Packaging artifacts ready in ${DIST_DIR}"

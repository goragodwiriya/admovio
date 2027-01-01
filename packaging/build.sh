#!/usr/bin/env bash
# สร้างไฟล์สำหรับแจกใน dist/: build.sh linux | windows | site
set -euo pipefail
cd "$(dirname "$0")/.."
V=$(sed -n 's/^var version = "\(.*\)"/\1/p' main.go)
mkdir -p dist
case "${1:-}" in
linux)
  go build -trimpath -tags desktop,production,webkit2_41,nodynamic -ldflags "-s -w" -o dist/admovio .
  T=$(mktemp -d); trap 'rm -rf -- "$T"' EXIT; chmod 755 "$T"
  install -Dm755 dist/admovio "$T/usr/bin/admovio"
  install -Dm644 packaging/admovio.desktop "$T/usr/share/applications/admovio.desktop"
  install -Dm644 build/icon.svg "$T/usr/share/icons/hicolor/scalable/apps/admovio.svg"
  install -Dm644 ui/icon.png "$T/usr/share/icons/hicolor/256x256/apps/admovio.png"
  install -Dm644 THIRD_PARTY.md "$T/usr/share/doc/admovio/THIRD_PARTY.md"
  { echo "Source: https://github.com/goragodwiriya/admovio"; echo "Fonts and libraries inside: THIRD_PARTY.md in this folder"; echo; cat LICENSE; } > "$T/usr/share/doc/admovio/copyright"
  chmod 644 "$T/usr/share/doc/admovio/copyright"
  mkdir -p "$T/DEBIAN"
  cat > "$T/DEBIAN/control" <<C
Package: admovio
Version: $V
Architecture: amd64
Maintainer: goragodwiriya <goragodwiriya@users.noreply.github.com>
Homepage: https://goragodwiriya.github.io/admovio/
Section: video
Priority: optional
Installed-Size: $(du -sk "$T/usr" | cut -f1)
Replaces: chakdee
Conflicts: chakdee
Depends: libc6 (>= 2.34), libgtk-3-0 | libgtk-3-0t64, libwebkit2gtk-4.1-0, ffmpeg, xdg-utils
Description: Make app promo videos without editing skills
 Turn a short description and screenshots into an MP4 video,
 rendered on this computer. Thai and English interface.
C
  dpkg-deb --root-owner-group --build "$T" "dist/admovio_${V}_amd64.deb" ;;
windows)
  # ไม่ใช้ CGO จึงสร้างจาก Linux ได้ wails ใส่ไอคอนและข้อมูลรุ่นให้
  sed -i "s/\"productVersion\": \"[^\"]*\"/\"productVersion\": \"$V\"/" wails.json
  "${WAILS:-wails}" build -clean -platform windows/amd64 -tags nodynamic -skipbindings -s -trimpath -o Admovio.exe
  cp build/bin/Admovio.exe "dist/Admovio-$V-windows-x64.exe" ;;
site)
  # หน้าเว็บใช้โค้ดวาดชุดเดียวกับโปรแกรม จึงคัดลอกมาตอนสร้าง ไม่เก็บสำเนาไว้ใน docs/
  mkdir -p dist/site/site/app
  cp -R docs/. dist/site/
  cp ui/lang.js ui/scene.js ui/themes.js dist/site/site/app/ ;;
*) echo "ใช้: $0 linux|windows|site" >&2; exit 2 ;;
esac
ls -l dist

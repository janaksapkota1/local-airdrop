# HomeDrop

AirDrop-style file transfer between your own devices (Linux, Windows, Android) on the
same Wi-Fi. Encrypted (TLS 1.3, pinned device keys), resumable, and fast.

```
core/     Go engine: discovery, transfer protocol, control API, CLI (homedropd)
app/      Flutter app for Linux, Windows and Android
scripts/  build-core.sh, homedropd.service (systemd autostart)
```

## Build
```bash
export PATH=$HOME/dev/flutter/bin:$PATH JAVA_HOME=/usr/lib/jvm/java-21-openjdk-amd64
scripts/build-core.sh                         # Go: Linux + Windows binaries, Android .aar
cd app
flutter build linux --release                 # → build/linux/x64/release/bundle/homedrop
flutter build apk --release --split-per-abi   # → build/app/outputs/flutter-apk/
```

**Windows:** Flutter only builds Windows apps on Windows. Either run the
**Windows build** workflow on GitHub (Actions tab, or push a `v*` tag) and
download the `homedrop-windows` zip, or on a Windows PC with Go, Flutter and
Visual Studio (“Desktop development with C++”) installed, run from Git Bash:
```bash
scripts/build-core.sh windows                 # → core/bin/homedropd.exe (also works from Linux)
cd app && flutter build windows --release     # → build/windows/x64/runner/Release/
```

## Install
**Linux:** run `app/build/linux/x64/release/bundle/homedrop`. The background
receiver keeps running after you close the window. To start it at login, see
`scripts/homedropd.service`. If you use ufw: `sudo ufw allow 53530`.

**Windows:** unzip the `Release` folder anywhere and run `homedrop.exe`. Keep
`homedropd.exe` next to it: it is the background receiver and keeps running after
you close the window. The first time, Windows Firewall asks about `homedropd`.
Allow it on **private** networks, and make sure your Wi-Fi is set to Private in
Windows settings, or other devices won't find this PC.

**Android:** copy `app-arm64-v8a-release.apk` (almost every phone made after
2017) to the phone and open it, or with USB debugging on:
`~/Android/Sdk/platform-tools/adb install app/build/app/outputs/flutter-apk/app-arm64-v8a-release.apk`.
Allow notifications when asked, so incoming files can be accepted while the app
is closed.

## Use
Open HomeDrop on both devices, tap the other device, and pick files, a folder
(Linux, Windows), the clipboard, or text. The first time, both screens show a 4-digit code.
Check that the codes match and accept. On Android you can also use **Share → HomeDrop**
from any app. Received files go to `~/Downloads/HomeDrop` (Linux), `Downloads\HomeDrop`
(Windows), or
`Download/HomeDrop` (Android).

**Clipboard sync** (Settings, off by default): text you copy is shared with
your paired devices that are online. On Windows it works with nothing to install,
even with the window closed. On Linux, install `xclip` (or
`wl-clipboard`) and it works even with the window closed. On Android, text from
other devices goes straight onto the phone's clipboard. Android only lets the
app in front read the clipboard, so what you copy on the phone is sent when you
open HomeDrop.

If devices don't see each other (guest Wi-Fi, firewall, or an office where wired
PCs and Wi-Fi are on separate VLANs), use the network icon to connect by IP
address. You only need to do this once, on one of the two devices: the address is
remembered and checked every few seconds, so both devices then list each other as
online while they can reach each other. Saved addresses can be removed in Settings.
This needs TCP and UDP port 53530 to be allowed between the two networks.

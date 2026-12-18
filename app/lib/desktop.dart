import 'dart:io';

/// Desktop helpers for things each OS does its own way.

/// Whether "Open folder" is offered for received files.
bool get canOpenFolder => Platform.isLinux || Platform.isWindows;

/// Shows [dir] in the system file manager.
Future<void> openFolder(String dir) async {
  try {
    if (Platform.isWindows) {
      // explorer.exe exits with 1 even when it opened the folder: ignore it.
      await Process.run('explorer.exe', [dir]);
    } else if (Platform.isLinux) {
      await Process.run('xdg-open', [dir]);
    }
  } catch (_) {}
}

/// A system notification, for when the window is not in front. Linux only
/// for now: on Windows the in-app message still appears.
void notifyDesktop(String title, String body) {
  if (!Platform.isLinux) return;
  Process.run('notify-send', ['-a', 'HomeDrop', '-i', 'network-transmit-receive', title, body])
      .catchError((_) => ProcessResult(0, 1, '', ''));
}

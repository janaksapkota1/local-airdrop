import 'package:flutter_test/flutter_test.dart';
import 'package:homedrop/api/launcher.dart';

void main() {
  group('configDirFor matches Go os.UserConfigDir', () {
    test('Windows uses APPDATA', () {
      expect(CoreLauncher.configDirFor(true, {'APPDATA': r'C:\Users\me\AppData\Roaming'}),
          r'C:\Users\me\AppData\Roaming\homedrop');
    });

    test('Windows falls back to the profile when APPDATA is missing', () {
      expect(CoreLauncher.configDirFor(true, {'USERPROFILE': r'C:\Users\me'}),
          r'C:\Users\me\AppData\Roaming\homedrop');
    });

    test('Linux uses XDG_CONFIG_HOME when set', () {
      expect(CoreLauncher.configDirFor(false, {'XDG_CONFIG_HOME': '/x/cfg', 'HOME': '/home/me'}), '/x/cfg/homedrop');
    });

    test('Linux falls back to ~/.config, also for an empty XDG_CONFIG_HOME', () {
      expect(CoreLauncher.configDirFor(false, {'HOME': '/home/me'}), '/home/me/.config/homedrop');
      expect(CoreLauncher.configDirFor(false, {'XDG_CONFIG_HOME': '', 'HOME': '/home/me'}), '/home/me/.config/homedrop');
    });

    test('Linux ignores APPDATA', () {
      expect(CoreLauncher.configDirFor(false, {'APPDATA': 'C:/x', 'HOME': '/home/me'}), '/home/me/.config/homedrop');
    });
  });

  test('daemonFileName has .exe only on Windows', () {
    expect(CoreLauncher.daemonFileName(true), 'homedropd.exe');
    expect(CoreLauncher.daemonFileName(false), 'homedropd');
  });
}

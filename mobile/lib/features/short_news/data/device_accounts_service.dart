import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

class DeviceAccountsResult {
  /// Email chosen directly via Android's native system account picker, if any.
  final String? pickedEmail;

  /// Email accounts directly readable from the device (empty on Web/iOS/sandboxed OS).
  final List<String> deviceEmails;

  /// Whether this platform natively supports enumerating/picking device accounts.
  final bool supportedOnPlatform;

  const DeviceAccountsResult({
    this.pickedEmail,
    this.deviceEmails = const [],
    this.supportedOnPlatform = false,
  });
}

/// Bridges Flutter to the native Android AccountManager picker so tapping Guest
/// displays real email accounts configured on the user's device.
/// On Web/iOS/desktop (where OS privacy sandboxes block account enumeration),
/// falls back cleanly without errors.
class DeviceAccountsService {
  static const MethodChannel _channel = MethodChannel('in.tn24.app/device_accounts');

  @visibleForTesting
  static Future<DeviceAccountsResult> Function()? testOverride;

  static Future<bool> get isAndroidNative async =>
      !kIsWeb && defaultTargetPlatform == TargetPlatform.android;

  /// Returns all readable email accounts configured on the device.
  static Future<List<String>> getDeviceEmails() async {
    if (testOverride != null) {
      return (await testOverride!()).deviceEmails;
    }
    if (!await isAndroidNative) return const [];
    try {
      final result = await _channel.invokeListMethod<String>('getDeviceEmails');
      return result
              ?.map((e) => e.trim())
              .where((e) => e.contains('@'))
              .toSet()
              .toList() ??
          const [];
    } catch (_) {
      return const [];
    }
  }

  /// Launches Android's native system "Choose an account" picker listing all
  /// email accounts configured on the device. Returns null if cancelled or unsupported.
  static Future<DeviceAccountsResult> pickOrListDeviceAccounts() async {
    if (testOverride != null) {
      return testOverride!();
    }
    if (!await isAndroidNative) {
      return const DeviceAccountsResult(supportedOnPlatform: false);
    }

    // First try native Android AccountManager picker (no Contacts permission required)
    try {
      final picked = await _channel.invokeMethod<String>('pickDeviceAccount');
      if (picked != null && picked.trim().isNotEmpty) {
        return DeviceAccountsResult(
          pickedEmail: picked.trim(),
          deviceEmails: [picked.trim()],
          supportedOnPlatform: true,
        );
      }
    } catch (_) {
      // Fall through to getDeviceEmails below
    }

    final emails = await getDeviceEmails();
    return DeviceAccountsResult(
      deviceEmails: emails,
      supportedOnPlatform: true,
    );
  }
}

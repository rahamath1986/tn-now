import 'dart:convert';
import 'dart:ui' as ui;
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';

import 'download_helper_stub.dart'
    if (dart.library.io) 'download_helper_io.dart'
    if (dart.library.js_interop) 'download_helper_web.dart';

class DownloadResult {
  final bool success;
  final String? location;
  final int byteLength;

  const DownloadResult({
    required this.success,
    this.location,
    this.byteLength = 0,
  });
}

class ShortNewsActionsService {
  @visibleForTesting
  static Future<String?> Function({
    required Uint8List bytes,
    required String filename,
    required String mimeType,
  })? saveHandlerOverride;

  /// Captures the rendered widget wrapped in a [RepaintBoundary] as PNG bytes.
  static Future<Uint8List?> captureBoundaryPng(
    GlobalKey boundaryKey, {
    double pixelRatio = 2.0,
  }) async {
    try {
      final ctx = boundaryKey.currentContext;
      if (ctx == null) return null;
      final renderObj = ctx.findRenderObject();
      if (renderObj is! RenderRepaintBoundary) return null;
      return await (() async {
        final ui.Image image = await renderObj.toImage(pixelRatio: pixelRatio);
        try {
          final byteData = await image.toByteData(format: ui.ImageByteFormat.png);
          return byteData?.buffer.asUint8List();
        } finally {
          image.dispose();
        }
      })()
          .timeout(const Duration(milliseconds: 1200));
    } catch (_) {
      return null;
    }
  }

  /// Saves PNG bytes (or a UTF-8 fallback offline package if rasterization
  /// isn't available, e.g., headless tests) directly to the device's local
  /// Downloads directory on native/desktop or triggers a real browser download
  /// on Flutter Web.
  static Future<DownloadResult> saveMediaLocally({
    GlobalKey? boundaryKey,
    required String baseFilename,
    required Map<String, dynamic> metadata,
  }) async {
    try {
      Uint8List? pngBytes;
      if (boundaryKey != null) {
        pngBytes = await captureBoundaryPng(boundaryKey);
      }

      final saver = saveHandlerOverride ?? saveBytesLocallyImpl;

      if (pngBytes != null && pngBytes.isNotEmpty) {
        final location = await saver(
          bytes: pngBytes,
          filename: '$baseFilename.png',
          mimeType: 'image/png',
        );
        return DownloadResult(
          success: location != null,
          location: location,
          byteLength: pngBytes.length,
        );
      }

      // Fallback offline media bundle (JSON metadata + caption + link)
      final jsonBytes = Uint8List.fromList(
        utf8.encode(const JsonEncoder.withIndent('  ').convert(metadata)),
      );
      final location = await saver(
        bytes: jsonBytes,
        filename: '$baseFilename.json',
        mimeType: 'application/json',
      );
      return DownloadResult(
        success: location != null,
        location: location,
        byteLength: jsonBytes.length,
      );
    } catch (_) {
      return const DownloadResult(success: false);
    }
  }

  /// Copies text to the OS/browser clipboard.
  static Future<bool> copyToClipboard(String text) async {
    try {
      await Clipboard.setData(ClipboardData(text: text));
      return true;
    } catch (_) {
      return false;
    }
  }

  static Future<bool> launchExternalUrl(Uri uri) async {
    try {
      return await launchUrl(uri, mode: LaunchMode.externalApplication);
    } catch (_) {
      return false;
    }
  }

  static Future<bool> shareToWhatsApp(String message) {
    final uri = Uri.https('wa.me', '/', {'text': message});
    return launchExternalUrl(uri);
  }

  static Future<bool> shareToTelegram({
    required String url,
    required String text,
  }) {
    final uri = Uri.https('t.me', '/share/url', {'url': url, 'text': text});
    return launchExternalUrl(uri);
  }

  static Future<bool> shareToX({
    required String url,
    required String text,
  }) {
    final uri = Uri.https('twitter.com', '/intent/tweet', {'text': '$text\n$url'});
    return launchExternalUrl(uri);
  }

  static Future<bool> shareByEmail({
    required String subject,
    required String body,
  }) {
    final uri = Uri(
      scheme: 'mailto',
      queryParameters: {'subject': subject, 'body': body},
    );
    return launchExternalUrl(uri);
  }
}

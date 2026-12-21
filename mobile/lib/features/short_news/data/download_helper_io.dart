import 'dart:io';
import 'dart:typed_data';

Future<String?> saveBytesLocallyImpl({
  required Uint8List bytes,
  required String filename,
  required String mimeType,
}) async {
  final safeName = filename.replaceAll(RegExp(r'[^a-zA-Z0-9._-]'), '_');
  Directory targetDir;

  final home = Platform.environment['HOME'];
  if ((Platform.isMacOS || Platform.isLinux) && home != null && home.isNotEmpty) {
    final downloads = Directory('$home/Downloads');
    if (await downloads.exists()) {
      targetDir = downloads;
    } else {
      targetDir = Directory('${Directory.systemTemp.path}/tn24_downloads');
    }
  } else {
    targetDir = Directory('${Directory.systemTemp.path}/tn24_downloads');
  }

  if (!await targetDir.exists()) {
    await targetDir.create(recursive: true);
  }

  final file = File('${targetDir.path}/$safeName');
  await file.writeAsBytes(bytes, flush: true);
  return file.path;
}

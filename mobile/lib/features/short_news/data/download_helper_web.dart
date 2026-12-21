import 'dart:js_interop';
import 'dart:js_interop_unsafe';
import 'dart:typed_data';

@JS('Blob')
extension type _JSBlob._(JSObject _) implements JSObject {
  external factory _JSBlob(JSArray<JSAny?> parts, JSObject options);
}

@JS('URL')
extension type _JSURL._(JSObject _) implements JSObject {
  external static String createObjectURL(_JSBlob blob);
  external static void revokeObjectURL(String url);
}

@JS('document')
external JSObject get _jsDocument;

Future<String?> saveBytesLocallyImpl({
  required Uint8List bytes,
  required String filename,
  required String mimeType,
}) async {
  final safeName = filename.replaceAll(RegExp(r'[^a-zA-Z0-9._-]'), '_');
  final options = JSObject()..setProperty('type'.toJS, mimeType.toJS);
  final parts = <JSAny?>[bytes.toJS].toJS;
  final blob = _JSBlob(parts, options);
  final url = _JSURL.createObjectURL(blob);

  final anchor = _jsDocument.callMethod<JSObject>('createElement'.toJS, 'a'.toJS);
  anchor.setProperty('href'.toJS, url.toJS);
  anchor.setProperty('download'.toJS, safeName.toJS);
  final body = _jsDocument.getProperty<JSObject?>('body'.toJS);
  body?.callMethod<JSAny?>('appendChild'.toJS, anchor);
  anchor.callMethod<JSAny?>('click'.toJS);
  body?.callMethod<JSAny?>('removeChild'.toJS, anchor);
  _JSURL.revokeObjectURL(url);
  return 'Downloads/$safeName';
}

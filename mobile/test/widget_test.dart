import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:mobile/main.dart';

void main() {
  testWidgets('TNNowApp splash screen smoke test', (WidgetTester tester) async {
    // Build our app under ProviderScope and trigger a frame.
    await tester.pumpWidget(
      const ProviderScope(
        child: TNNowApp(),
      ),
    );

    // Verify that the clean white splash screen shows 'tn24news' branding
    expect(find.text('tn24news'), findsOneWidget);
    expect(find.text('#TamilNaduReadsTN24'), findsOneWidget);

    // Fast-forward time for the 2-second routing timer and settle
    await tester.pump(const Duration(seconds: 2));
    await tester.pumpAndSettle();
  });
}

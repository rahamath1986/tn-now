import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mobile/features/short_news/data/device_accounts_service.dart';
import 'package:mobile/features/short_news/data/short_news_actions_service.dart';
import 'package:mobile/features/short_news/data/short_news_api_client.dart';
import 'package:mobile/features/short_news/data/short_news_demo_data.dart';
import 'package:mobile/features/short_news/presentation/short_news_comments_screen.dart';
import 'package:mobile/features/short_news/presentation/short_news_feed_screen.dart';
import 'package:mobile/features/short_news/presentation/short_news_language_screen.dart';
import 'package:mobile/features/short_news/presentation/short_news_location_screen.dart';
import 'package:mobile/features/short_news/presentation/short_news_menu_screen.dart';
import 'package:mobile/features/short_news/presentation/short_news_provider.dart';
import 'package:mobile/features/short_news/presentation/short_news_search_screen.dart';
import 'package:mobile/features/short_news/presentation/short_news_settings_screen.dart';
import 'package:mobile/features/short_news/presentation/short_news_videos_screen.dart';
import 'package:mobile/features/short_news/presentation/widgets/location_permission_dialog.dart';
import 'package:mobile/features/short_news/presentation/widgets/vertical_flip_page_view.dart';

void main() {
  testWidgets('ShortNewsFeedScreen renders welcome card, WhatsApp share, 3D flip, and options sheet',
      (WidgetTester tester) async {
    await tester.pumpWidget(
      const ProviderScope(
        child: MaterialApp(home: ShortNewsFeedScreen()),
      ),
    );

    // Starts in full-screen immersive mode; tap content to reveal header & footer
    expect(find.text('தமிழ் மக்களுக்கு வணக்கம் 🙏'), findsOneWidget);
    expect(find.text('Change'), findsOneWidget);
    expect(find.text('SHARE'), findsOneWidget);

    await tester.tap(find.byKey(const Key('feed_content_tap_area')));
    await tester.pumpAndSettle();

    // Top tabs & bottom nav bar revealed on tap
    expect(find.text('செய்தி'), findsOneWidget);
    expect(find.text('வைரல்'), findsOneWidget);
    expect(find.text('விழுப்புரம்'), findsOneWidget);
    expect(find.text('Menu'), findsOneWidget);
    expect(find.text('Jobs'), findsOneWidget);
    expect(find.text('Post'), findsOneWidget);
    expect(find.text('Unread'), findsOneWidget);
    expect(find.text('Reload'), findsOneWidget);

    // 3D vertical flip to second card (rice price)
    await tester.drag(find.byType(VerticalFlipPageView), const Offset(0, -320));
    await tester.pumpAndSettle();
    expect(find.text('மீண்டும் அரிசி விலை குறைந்தது'), findsOneWidget);
    expect(find.textContaining('2 of '), findsOneWidget);

    // Bottom sheet: Report Story / Download Image / Bookmark
    await tester.tap(find.byKey(const Key('story_more_button')));
    await tester.pumpAndSettle();
    expect(find.text('Report Story'), findsOneWidget);
    expect(find.text('Download Image'), findsOneWidget);
    expect(find.text('Bookmark'), findsOneWidget);

    // Toggle Bookmark
    await tester.tap(find.text('Bookmark'));
    await tester.pumpAndSettle();
    expect(find.text('Saved to offline bookmarks'), findsOneWidget);
  });

  testWidgets('ShortNewsLanguageScreen renders all 8 language cards',
      (WidgetTester tester) async {
    await tester.pumpWidget(
      const ProviderScope(
        child: MaterialApp(home: ShortNewsLanguageScreen()),
      ),
    );

    expect(find.text('Choose your preferred language'), findsOneWidget);
    expect(find.text('Telugu'), findsOneWidget);
    expect(find.text('Tamil'), findsOneWidget);
    expect(find.text('Kannada'), findsOneWidget);
    expect(find.text('Hindi'), findsOneWidget);
    expect(find.text('Marathi'), findsOneWidget);
    expect(find.text('Malayalam'), findsOneWidget);
    expect(find.text('Gujarati'), findsOneWidget);
    expect(find.text('Bangla'), findsOneWidget);
  });

  testWidgets('Location permission dialog displays Precise and Approximate options',
      (WidgetTester tester) async {
    LocationPermissionChoice? picked;
    await tester.pumpWidget(
      MaterialApp(
        home: Builder(
          builder: (context) => Scaffold(
            body: ElevatedButton(
              onPressed: () async {
                picked = await showLocationPermissionDialog(context, appName: 'TN24');
              },
              child: const Text('Prompt'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('Prompt'));
    await tester.pumpAndSettle();

    expect(find.text('Precise'), findsOneWidget);
    expect(find.text('Approximate'), findsOneWidget);
    expect(find.text('While using the app'), findsOneWidget);
    expect(find.text('Only this time'), findsOneWidget);
    expect(find.text("Don't allow"), findsOneWidget);

    await tester.tap(find.text('Approximate'));
    await tester.pump();
    await tester.tap(find.text('While using the app'));
    await tester.pumpAndSettle();

    expect(picked, LocationPermissionChoice.whileUsingApproximate);
  });

  testWidgets('ShortNewsCommentsScreen displays demo comments and toggles input script',
      (WidgetTester tester) async {
    final riceArticle = ShortNewsDemoData.articles.firstWhere(
      (a) => a.id == 'art-rice-price',
    );
    await tester.pumpWidget(
      ProviderScope(
        child: MaterialApp(
          home: ShortNewsCommentsScreen(article: riceArticle),
        ),
      ),
    );

    expect(find.text('அறிவிப்புகள்'), findsOneWidget);
    expect(find.text('dheeranmoorthym'), findsOneWidget);
    expect(find.text('marimuttan10'), findsOneWidget);
    expect(find.text('GIF'), findsOneWidget);
    expect(find.text('அ'), findsOneWidget);
    expect(find.text('Aa'), findsOneWidget);

    await tester.tap(find.text('Aa'));
    await tester.pump();
    expect(find.text('Write a comment...'), findsOneWidget);
  });

  testWidgets('ShortNewsMenuScreen renders profile, selectors, categories, and action rows',
      (WidgetTester tester) async {
    await tester.pumpWidget(
      const ProviderScope(
        child: MaterialApp(home: ShortNewsMenuScreen()),
      ),
    );

    expect(find.text('Guest'), findsOneWidget);
    expect(find.text('மொழித் தேர்வு'), findsOneWidget);
    expect(find.text('உங்கள் இருப்பிடம்'), findsOneWidget);
    expect(find.text('Categories'), findsOneWidget);
    expect(find.text('REFER NOW'), findsOneWidget);
    expect(find.text('வீடியோ'), findsOneWidget);

    // Tap Guest row -> Agree Terms & conditions bottom sheet
    await tester.tap(find.text('Guest'));
    await tester.pumpAndSettle();
    expect(find.text('Agree Terms & conditions'), findsOneWidget);
    expect(find.text('Terms & Conditions'), findsOneWidget);
    expect(find.text('Privacy Policy.'), findsOneWidget);
    expect(find.text('Accept'), findsOneWidget);

    // Verify device accounts integration via testOverride
    DeviceAccountsService.testOverride = () async => const DeviceAccountsResult(
          deviceEmails: ['reader@tn24.in', 'configured.device@example.com'],
          supportedOnPlatform: true,
        );
    addTearDown(() => DeviceAccountsService.testOverride = null);

    // Tap Accept -> Choose an account dialog showing device emails
    await tester.tap(find.text('Accept'));
    await tester.pumpAndSettle();
    expect(find.text('Choose an account'), findsOneWidget);
    expect(find.text('reader@tn24.in'), findsOneWidget);
    expect(find.text('configured.device@example.com'), findsOneWidget);
    expect(find.text('Add account'), findsOneWidget);

    // Select demo account & confirm OK
    await tester.tap(find.text('reader@tn24.in'));
    await tester.pump();
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();
    expect(find.text('reader@tn24.in'), findsOneWidget);
  });

  testWidgets('ShortNewsLocationScreen displays chip and GPS button',
      (WidgetTester tester) async {
    await tester.pumpWidget(
      const ProviderScope(
        child: MaterialApp(home: ShortNewsLocationScreen()),
      ),
    );

    expect(find.text('உங்கள் இருப்பிடத்தை தேர்ந்தெடுக்கவும்'), findsOneWidget);
    expect(find.text('Villupuram'), findsOneWidget);
    expect(find.text('லொகேஷனை அனுமதி'), findsOneWidget);

    // Expand suggestions list and confirm ListTile renders cleanly without Material assertion
    await tester.tap(find.byType(TextField));
    await tester.pumpAndSettle();
    expect(find.textContaining('சென்னை (Chennai)'), findsWidgets);

    // Typing PIN prefix "62" shows matching city, locality, and PIN badge
    await tester.enterText(find.byType(TextField), '62');
    await tester.pumpAndSettle();
    expect(find.text('625001'), findsOneWidget);
    expect(find.textContaining('Simmakkal'), findsOneWidget);
    expect(find.text('620001'), findsOneWidget);
  });

  testWidgets('ShortNewsSearchScreen renders time filter chips and filters stories',
      (WidgetTester tester) async {
    await tester.pumpWidget(
      const ProviderScope(
        child: MaterialApp(home: ShortNewsSearchScreen()),
      ),
    );

    expect(find.text('Select Stories Before'), findsOneWidget);
    expect(find.text('1 hour'), findsOneWidget);
    expect(find.text('24 hours'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'ISRO');
    await tester.pump();
    expect(find.textContaining('Matching Stories'), findsOneWidget);

    await tester.enterText(find.byType(TextField), '');
    await tester.pump();

    final listScrollable = find.descendant(
      of: find.byType(ListView),
      matching: find.byType(Scrollable),
    );
    await tester.scrollUntilVisible(
      find.text('வைல்ட் லைஃப்'),
      200,
      scrollable: listScrollable,
    );
    expect(find.text('வைல்ட் லைஃப்'), findsOneWidget);

    await tester.scrollUntilVisible(
      find.text('இஸ்ரோ'),
      200,
      scrollable: listScrollable,
    );
    expect(find.text('இஸ்ரோ'), findsOneWidget);
  });

  testWidgets('ShortNewsVideosScreen & ShortNewsVideoPlayerScreen render demo videos',
      (WidgetTester tester) async {
    await tester.pumpWidget(
      const ProviderScope(
        child: MaterialApp(home: ShortNewsVideosScreen()),
      ),
    );

    expect(find.text('வீடியோ'), findsOneWidget);
    expect(find.text('யாகத்தில் எரியும் மூலிகைகளின் ரகசியம்!'), findsOneWidget);

    await tester.tap(find.text('யாகத்தில் எரியும் மூலிகைகளின் ரகசியம்!'));
    await tester.pumpAndSettle();

    expect(find.text('Download'), findsOneWidget);
    expect(find.text('SHARE'), findsOneWidget);
    expect(find.text('Unmute'), findsOneWidget);
    expect(find.text('flip up'), findsNothing);
    expect(find.text('251'), findsOneWidget);
    expect(find.text('1:06'), findsOneWidget);

    // Mock clipboard channel so Copy Link verifies real clipboard payload in tests
    String? copiedText;
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(SystemChannels.platform, (call) async {
      if (call.method == 'Clipboard.setData') {
        final args = call.arguments as Map<dynamic, dynamic>;
        copiedText = args['text'] as String?;
      }
      return null;
    });
    addTearDown(() {
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, null);
    });

    // Real Share Sheet opens on Share tap
    await tester.tap(find.byKey(const Key('video_share_btn')));
    await tester.pumpAndSettle();
    expect(find.text('WhatsApp'), findsOneWidget);
    expect(find.text('Telegram'), findsOneWidget);
    expect(find.text('Copy Link'), findsOneWidget);
    expect(find.text('Copy Text'), findsOneWidget);
    expect(find.text('Save Card Locally'), findsOneWidget);

    await tester.tap(find.byKey(const Key('share_copy_link_btn')));
    await tester.pumpAndSettle();
    expect(find.text('Copied!'), findsOneWidget);
    expect(copiedText, contains('tn24.in/video/vid-herbal'));

    // Close Share Sheet
    Navigator.of(tester.element(find.text('WhatsApp'))).pop();
    await tester.pumpAndSettle();

    // Intercept save call in widget test to verify payload without FakeAsync disk deadlock
    String? savedFilename;
    int savedBytes = 0;
    ShortNewsActionsService.saveHandlerOverride = ({
      required bytes,
      required filename,
      required mimeType,
    }) async {
      savedFilename = filename;
      savedBytes = bytes.length;
      return '/tmp/tn24_test/$filename';
    };
    addTearDown(() => ShortNewsActionsService.saveHandlerOverride = null);

    // Real Video Download saves locally and marks video as Saved
    await tester.tap(find.byKey(const Key('video_download_btn')));
    await tester.pump();
    await tester.pump(const Duration(seconds: 2));
    await tester.pumpAndSettle();

    expect(savedFilename, startsWith('tn24_video_vid-herbal'));
    expect(savedBytes, greaterThan(0));
    expect(find.text('Saved Locally'), findsOneWidget);
    expect(find.text('Remove'), findsOneWidget);

    // Return to Video Player page and confirm rail button updated to Saved
    await tester.tap(find.byIcon(Icons.arrow_back));
    await tester.pumpAndSettle();
    expect(find.text('Saved'), findsOneWidget);
  });

  testWidgets('ShortNewsNotifier spotlight overlay appears when triggered',
      (WidgetTester tester) async {
    final container = ProviderContainer();
    addTearDown(container.dispose);
    container.read(shortNewsProvider.notifier).setReporterSpotlight(true);

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: ShortNewsFeedScreen()),
      ),
    );

    expect(find.text('TN24-ன் செய்தியாளராக மாறுங்கள்'), findsOneWidget);
  });

  testWidgets('Selecting preferred language updates app UI and news content',
      (WidgetTester tester) async {
    final container = ProviderContainer();
    addTearDown(container.dispose);

    // Switch to Telugu via notifier (simulating selecting Telugu card)
    container.read(shortNewsProvider.notifier).setPreferredLanguage(
          code: 'te',
          englishName: 'Telugu',
          nativeName: 'తెలుగు',
        );

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: ShortNewsFeedScreen()),
      ),
    );

    // Tap content to reveal header chrome
    await tester.tap(find.byKey(const Key('feed_content_tap_area')));
    await tester.pumpAndSettle();

    expect(find.text('వార్తలు'), findsOneWidget);
    expect(find.text('వైరల్'), findsOneWidget);
    expect(find.text('విల్లుపురం'), findsOneWidget);
    expect(find.text('తెలుగు పాఠకులకు నమస్కారం 🙏'), findsOneWidget);
    expect(find.text('మార్చండి'), findsOneWidget);

    // Switch to Hindi and verify UI + welcome + news card update immediately
    container.read(shortNewsProvider.notifier).setPreferredLanguage(
          code: 'hi',
          englishName: 'Hindi',
          nativeName: 'हिंदी',
        );
    await tester.pump();

    expect(find.text('समाचार'), findsOneWidget);
    expect(find.text('वायरल'), findsOneWidget);
    expect(find.text('विल्लुपुरम'), findsOneWidget);
    expect(find.text('पाठकों का हार्दिक स्वागत है 🙏'), findsOneWidget);
    expect(find.text('बदलें'), findsOneWidget);

    // Flip to second card and verify localized Hindi news article
    await tester.drag(find.byType(VerticalFlipPageView), const Offset(0, -320));
    await tester.pumpAndSettle();
    expect(find.text('फिर घटे चावल के दाम'), findsOneWidget);
  });

  testWidgets('Setting location updates local news preference and feed stories',
      (WidgetTester tester) async {
    final container = ProviderContainer();
    addTearDown(container.dispose);

    final madurai = ShortNewsDemoData.locations.firstWhere(
      (l) => l.pincode == '625001',
    );
    container.read(shortNewsProvider.notifier).setLocation(madurai);

    final state = container.read(shortNewsProvider);
    expect(state.prioritizeLocalNews, isTrue);
    expect(state.selectedTab, ShortFeedTab.local);
    expect(
      state.activeFeedArticles.first.title,
      contains('மதுரை'),
    );

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: ShortNewsFeedScreen()),
      ),
    );

    // Local story for selected PIN/locality renders immediately at page 1
    expect(find.textContaining('Simmakkal'), findsWidgets);
    expect(find.textContaining('625001'), findsOneWidget);

    // Tapping content reveals highlighted blue location tab matching Madurai
    await tester.tap(find.byKey(const Key('feed_content_tap_area')));
    await tester.pumpAndSettle();
    expect(find.text('மதுரை'), findsOneWidget);
  });

  test('ShortNewsActionsService writes real offline file locally', () async {
    final res = await ShortNewsActionsService.saveMediaLocally(
      baseFilename: 'tn24_unit_test_video',
      metadata: {
        'id': 'unit-1',
        'title': 'TN24 Test Video',
        'url': 'https://www.tn24.in/video/unit-1',
      },
    );
    expect(res.success, isTrue);
    expect(res.location, isNotNull);
    final file = File(res.location!);
    expect(await file.exists(), isTrue);
    expect(await file.readAsString(), contains('TN24 Test Video'));
    await file.delete();
  });

  testWidgets('ShortNewsSettingsScreen implements all toggles, parental control, cache, and pages',
      (WidgetTester tester) async {
    final container = ProviderContainer();
    addTearDown(container.dispose);

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: ShortNewsSettingsScreen()),
      ),
    );

    expect(find.text('செட்டிங்ஸ்'), findsOneWidget);
    expect(find.text('App Version 1.0.0'), findsOneWidget);
    expect(find.textContaining('Missing notifications?'), findsOneWidget);
    expect(find.text('Parental control'), findsOneWidget);

    // Toggle Night Mode -> state turns true and UI flips to dark theme
    await tester.tap(find.descendant(
      of: find.byKey(const Key('toggle_night_mode')),
      matching: find.byType(Switch),
    ));
    await tester.pumpAndSettle();
    expect(container.read(shortNewsProvider).nightModeEnabled, isTrue);

    // Toggle Autoplay
    await tester.tap(find.descendant(
      of: find.byKey(const Key('toggle_autoplay')),
      matching: find.byType(Switch),
    ));
    await tester.pumpAndSettle();
    expect(container.read(shortNewsProvider).autoplayEnabled, isTrue);

    // Toggle Parental Control -> abusive comments blocked
    await tester.tap(find.byKey(const Key('toggle_parental_control')));
    await tester.pumpAndSettle();
    expect(container.read(shortNewsProvider).parentalControlEnabled, isTrue);
    expect(
      container.read(shortNewsProvider.notifier).addComment('art-rice-price', 'this is spam abuse'),
      isFalse,
    );

    // Bookmark Sync
    await tester.tap(find.byKey(const Key('settings_bookmark_sync_btn')));
    await tester.pump(const Duration(milliseconds: 300));
    await tester.pumpAndSettle();
    expect(container.read(shortNewsProvider).lastBookmarkSyncLabel, contains('Synced'));

    // Clear Cache confirmation
    await tester.tap(find.byKey(const Key('settings_clear_cache_btn')));
    await tester.pumpAndSettle();
    expect(find.text('Clear Cache Memory?'), findsOneWidget);
    await tester.tap(find.widgetWithText(ElevatedButton, 'Clear Cache'));
    await tester.pumpAndSettle();
    expect(container.read(shortNewsProvider).formattedCacheSize, '0 KB');

    // Scroll down to verify all Contact Us & Legal rows
    final scrollable = find.byType(Scrollable).first;
    await tester.scrollUntilVisible(find.text('தனியுரிமை கொள்கை'), 200, scrollable: scrollable);
    expect(find.text('எங்களை பற்றி'), findsOneWidget);
    expect(find.text('தொடர்புகொள்ள'), findsOneWidget);
    expect(find.text('கருத்து'), findsOneWidget);
    expect(find.text('விதிமுறைகள் & நிபந்தனைகள்'), findsOneWidget);
    expect(find.text('தனியுரிமை கொள்கை'), findsOneWidget);

    // Open Feedback page and verify real submission
    await tester.tap(find.text('கருத்து'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), 'Great fast Tamil news app!');
    await tester.tap(find.byKey(const Key('submit_feedback_btn')));
    await tester.pumpAndSettle();
    expect(find.text('Thank you! Your feedback has been recorded.'), findsOneWidget);
    expect(find.text('Great fast Tamil news app!'), findsOneWidget);
  });

  testWidgets('In-feed sponsored ad renders right after configured 2 post swipes',
      (WidgetTester tester) async {
    final container = ProviderContainer();
    addTearDown(container.dispose);

    final entries = container.read(shortNewsProvider).activeFeedEntries;
    expect(entries[0].isAd, isFalse);
    expect(entries[1].isAd, isFalse);
    expect(entries[2].isAd, isTrue);
    expect(entries[2].ad?.insertAfterPosition, 2);

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: ShortNewsFeedScreen()),
      ),
    );

    // Swipe past Post #1 -> Post #2
    await tester.drag(find.byType(VerticalFlipPageView), const Offset(0, -340));
    await tester.pumpAndSettle();
    expect(find.text('மீண்டும் அரிசி விலை குறைந்தது'), findsOneWidget);

    // Swipe past Post #2 -> In-Feed Sponsored Ad appears!
    await tester.drag(find.byType(VerticalFlipPageView), const Offset(0, -340));
    await tester.pumpAndSettle();
    expect(find.text('SPONSORED AD'), findsOneWidget);
    expect(find.text('Advertise Now'), findsOneWidget);
    expect(find.text('1080×1350'), findsOneWidget);
  });

  test('ShortNewsNotifier syncs live articles and ads from backend with offline fallback',
      () async {
    final liveClient = _FakeShortNewsApiClient(failRequests: false);
    final notifier = ShortNewsNotifier(
      apiClient: liveClient,
      enableRemoteSync: true,
    );

    await notifier.syncFromBackend();
    expect(notifier.state.isUsingLiveBackend, isTrue);
    expect(notifier.state.articles.first.id, 'live-1');
    expect(notifier.state.articles.first.title, 'Chennai Metro Phase 2 Live Update');
    expect(notifier.state.inFeedAds.first.id, 'live-ad-1');
    expect(notifier.state.inFeedAds.first.imageUrl, contains('neon.tech/ad-uploads'));

    await notifier.loadCommentsFromBackend('live-1');
    expect(notifier.state.commentsFor('live-1').first.text, 'Great live coverage!');

    // Offline client preserves demo data cleanly without throwing
    final offlineClient = _FakeShortNewsApiClient(failRequests: true);
    final offlineNotifier = ShortNewsNotifier(
      apiClient: offlineClient,
      enableRemoteSync: true,
    );
    await offlineNotifier.syncFromBackend();
    expect(offlineNotifier.state.isUsingLiveBackend, isFalse);
    expect(offlineNotifier.state.articles.length, ShortNewsDemoData.articles.length);
  });
}

class _FakeShortNewsApiClient extends ShortNewsApiClient {
  final bool failRequests;

  _FakeShortNewsApiClient({required this.failRequests})
      : super(baseUrl: 'https://example.invalid');

  @override
  Future<List<Map<String, dynamic>>> fetchFeed({
    String lang = 'ta',
    String tab = 'news',
    String category = '',
    String district = '',
    String pincode = '',
    String query = '',
    String userId = '',
    int hours = 0,
    int limit = 30,
    int offset = 0,
  }) async {
    if (failRequests) throw Exception('offline');
    return [
      {
        'id': 'live-1',
        'title': 'Chennai Metro Phase 2 Live Update',
        'summary': 'Trial runs begin across key corridors in Chennai.',
        'category': 'Metro',
        'district': 'Chennai',
        'likes': 42,
        'dislikes': 1,
        'commentCount': 3,
        'isViral': true,
      },
    ];
  }

  @override
  Future<List<Map<String, dynamic>>> fetchInFeedAds({String district = ''}) async {
    if (failRequests) throw Exception('offline');
    return [
      {
        'id': 'live-ad-1',
        'title': 'TN24 Festive Sale',
        'advertiser': 'TN24 Partner',
        'imageUrl': 'https://storage.neon.tech/ad-uploads/ads/live_banner.png',
        'imageWidth': 1080,
        'imageHeight': 1350,
        'insertAfterPosition': 2,
        'isActive': true,
      },
    ];
  }

  @override
  Future<List<Map<String, dynamic>>> fetchVideos({
    String userId = '',
    int limit = 20,
    int offset = 0,
  }) async {
    if (failRequests) throw Exception('offline');
    return const [];
  }

  @override
  Future<List<Map<String, dynamic>>> fetchComments({
    required String contentId,
    String userId = '',
    bool parentalControl = false,
  }) async {
    if (failRequests) throw Exception('offline');
    return [
      {
        'id': 'live-cmt-1',
        'authorName': 'karthik',
        'location': 'Chennai (D)',
        'body': 'Great live coverage!',
        'likes': 5,
      },
    ];
  }
}

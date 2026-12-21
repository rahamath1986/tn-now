import 'dart:async';
import 'dart:math';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/short_news_api_client.dart';
import '../data/short_news_demo_data.dart';
import '../domain/short_news_models.dart';

enum ShortFeedTab { news, viral, local }

class FeedbackEntry {
  final int rating;
  final String topic;
  final String message;
  final DateTime submittedAt;

  const FeedbackEntry({
    required this.rating,
    required this.topic,
    required this.message,
    required this.submittedAt,
  });
}

class ShortNewsState {
  final List<ShortNewsArticle> articles;
  final Map<String, List<ShortNewsComment>> commentsByArticle;
  final List<ShortNewsVideo> videos;
  final List<ShortNewsInFeedAd> inFeedAds;
  final ShortFeedTab selectedTab;
  final String selectedCategoryId;
  final ShortNewsLocation selectedLocation;
  final String language; // 'ta' | 'en'
  final String preferredLanguageCode; // 'ta' | 'te' | 'kn' | 'hi' | 'mr' | 'ml' | 'gu' | 'bn'
  final String preferredLanguageEnglish;
  final String preferredLanguageNative;
  final bool shouldPromptLocation;
  final bool locationPermissionGranted;
  final bool locationPrecise;
  final bool prioritizeLocalNews;
  final bool termsAccepted;
  final String? userEmail;
  final bool notificationsEnabled;
  final bool autoplayEnabled;
  final bool nightModeEnabled;
  final bool parentalControlEnabled;
  final bool showReporterSpotlight;
  final bool isMuted;
  final String searchQuery;
  final int maxHoursAgo;
  final int currentPageIndex;
  final Map<String, String> downloadedVideoPaths;
  final Map<String, String> downloadedArticlePaths;
  final Set<String> flaggedCommentIds;
  final Map<String, String> reportReasons;
  final String? lastBookmarkSyncLabel;
  final int cacheBytes;
  final List<FeedbackEntry> feedbackEntries;
  final bool isSyncing;
  final bool isUsingLiveBackend;

  const ShortNewsState({
    required this.articles,
    required this.commentsByArticle,
    required this.videos,
    this.inFeedAds = const [],
    this.selectedTab = ShortFeedTab.news,
    this.selectedCategoryId = 'for_you',
    required this.selectedLocation,
    this.language = 'ta',
    this.preferredLanguageCode = 'ta',
    this.preferredLanguageEnglish = 'Tamil',
    this.preferredLanguageNative = 'தமிழ்',
    this.shouldPromptLocation = false,
    this.locationPermissionGranted = false,
    this.locationPrecise = true,
    this.prioritizeLocalNews = false,
    this.termsAccepted = false,
    this.userEmail,
    this.notificationsEnabled = true,
    this.autoplayEnabled = false,
    this.nightModeEnabled = false,
    this.parentalControlEnabled = false,
    this.showReporterSpotlight = false,
    this.isMuted = true,
    this.searchQuery = '',
    this.maxHoursAgo = 24,
    this.currentPageIndex = 0,
    this.downloadedVideoPaths = const {},
    this.downloadedArticlePaths = const {},
    this.flaggedCommentIds = const {},
    this.reportReasons = const {},
    this.lastBookmarkSyncLabel,
    this.cacheBytes = 2480 * 1024, // ~2.4 MB simulated demo asset cache
    this.feedbackEntries = const [],
    this.isSyncing = false,
    this.isUsingLiveBackend = false,
  });

  int get unreadCount => articles.where((a) => a.isUnread).length;

  List<ShortNewsArticle> get bookmarkedArticles =>
      articles.where((a) => a.isBookmarked).toList();

  List<ShortNewsArticle> get activeFeedArticles {
    List<ShortNewsArticle> list = List<ShortNewsArticle>.from(articles);

    bool matchesSelectedLocation(ShortNewsArticle a) {
      final locDistrict = selectedLocation.district.toLowerCase();
      final locName = selectedLocation.name.toLowerCase();
      return a.location.toLowerCase() == locDistrict ||
          a.location.toLowerCase() == locName ||
          a.id.startsWith('local-auto-');
    }

    if (selectedTab == ShortFeedTab.viral) {
      list = list.where((a) => a.isViral).toList();
    } else if (selectedTab == ShortFeedTab.local) {
      final localExact = list.where(matchesSelectedLocation).toList();
      if (localExact.isNotEmpty) {
        list = localExact;
      } else {
        final anyLocal = list.where((a) => a.isLocal).toList();
        if (anyLocal.isNotEmpty) list = anyLocal;
      }
    } else if (prioritizeLocalNews) {
      // Float local stories for the preferred city/district to the top of News
      final localTop = list.where(matchesSelectedLocation).toList();
      final others = list.where((a) => !matchesSelectedLocation(a)).toList();
      list = [...localTop, ...others];
    }

    if (selectedCategoryId != 'for_you' && selectedCategoryId != 'news') {
      final catMatches = list.where((a) => a.categoryId == selectedCategoryId).toList();
      if (catMatches.isNotEmpty) {
        list = catMatches;
      }
    }

    return list.isNotEmpty ? list : articles;
  }

  /// Interleaves active in-feed ads right after their configured swipe positions
  /// (e.g., `insertAfterPosition == 2` displays the ad right after Post #2).
  List<ShortNewsFeedEntry> get activeFeedEntries {
    final arts = activeFeedArticles;
    final matchingAds = inFeedAds.where((ad) {
      if (!ad.isActive) return false;
      if (ad.districtFilter.trim().isEmpty) return true;
      final filter = ad.districtFilter.toLowerCase();
      return selectedLocation.district.toLowerCase().contains(filter) ||
          selectedLocation.name.toLowerCase().contains(filter);
    }).toList();

    if (matchingAds.isEmpty) {
      return arts.map(ShortNewsFeedEntry.article).toList();
    }

    final entries = <ShortNewsFeedEntry>[];
    for (var i = 0; i < arts.length; i++) {
      entries.add(ShortNewsFeedEntry.article(arts[i]));
      final postNumber = i + 1;
      for (final ad in matchingAds) {
        final atExact = postNumber == ad.insertAfterPosition;
        final atRepeat = ad.repeatEvery > 0 &&
            postNumber > ad.insertAfterPosition &&
            (postNumber - ad.insertAfterPosition) % ad.repeatEvery == 0;
        if (atExact || atRepeat) {
          entries.add(ShortNewsFeedEntry.ad(ad));
        }
      }
    }
    return entries;
  }

  List<ShortNewsArticle> get searchResults {
    final q = searchQuery.trim().toLowerCase();
    return articles.where((a) {
      final withinTime = a.publishedHoursAgo <= maxHoursAgo;
      if (!withinTime) return false;
      if (q.isEmpty) return true;
      return a.title.toLowerCase().contains(q) ||
          a.titleEn.toLowerCase().contains(q) ||
          a.displayTitle(language).toLowerCase().contains(q) ||
          a.summary.toLowerCase().contains(q) ||
          a.summaryEn.toLowerCase().contains(q) ||
          a.displaySummary(language).toLowerCase().contains(q) ||
          a.categoryTa.toLowerCase().contains(q) ||
          a.categoryEn.toLowerCase().contains(q) ||
          a.displayCategory(language).toLowerCase().contains(q) ||
          a.location.toLowerCase().contains(q);
    }).toList();
  }

  static const List<String> _blockedTerms = [
    'abuse',
    'idiot',
    'stupid',
    'hate',
    'scam',
    'spam',
    'முட்டாள்',
    'திருட்டு',
    'கேவலம்',
  ];

  static bool isAbusiveComment(String text) {
    final lower = text.toLowerCase();
    return _blockedTerms.any(lower.contains);
  }

  List<ShortNewsComment> commentsFor(String articleId) {
    final list = commentsByArticle[articleId] ?? const [];
    if (!parentalControlEnabled) return list;
    return list
        .where((c) => !flaggedCommentIds.contains(c.id) && !isAbusiveComment(c.text))
        .toList();
  }

  int hiddenCommentsCount(String articleId) {
    if (!parentalControlEnabled) return 0;
    final total = (commentsByArticle[articleId] ?? const []).length;
    return total - commentsFor(articleId).length;
  }

  String get formattedCacheSize {
    if (cacheBytes <= 0) return '0 KB';
    if (cacheBytes < 1024 * 1024) {
      return '${(cacheBytes / 1024).round()} KB';
    }
    return '${(cacheBytes / (1024 * 1024)).toStringAsFixed(1)} MB';
  }

  ShortNewsState copyWith({
    List<ShortNewsArticle>? articles,
    Map<String, List<ShortNewsComment>>? commentsByArticle,
    List<ShortNewsVideo>? videos,
    List<ShortNewsInFeedAd>? inFeedAds,
    ShortFeedTab? selectedTab,
    String? selectedCategoryId,
    ShortNewsLocation? selectedLocation,
    String? language,
    String? preferredLanguageCode,
    String? preferredLanguageEnglish,
    String? preferredLanguageNative,
    bool? shouldPromptLocation,
    bool? locationPermissionGranted,
    bool? locationPrecise,
    bool? prioritizeLocalNews,
    bool? termsAccepted,
    String? userEmail,
    bool clearUserEmail = false,
    bool? notificationsEnabled,
    bool? autoplayEnabled,
    bool? nightModeEnabled,
    bool? parentalControlEnabled,
    bool? showReporterSpotlight,
    bool? isMuted,
    String? searchQuery,
    int? maxHoursAgo,
    int? currentPageIndex,
    Map<String, String>? downloadedVideoPaths,
    Map<String, String>? downloadedArticlePaths,
    Set<String>? flaggedCommentIds,
    Map<String, String>? reportReasons,
    String? lastBookmarkSyncLabel,
    int? cacheBytes,
    List<FeedbackEntry>? feedbackEntries,
    bool? isSyncing,
    bool? isUsingLiveBackend,
  }) {
    return ShortNewsState(
      articles: articles ?? this.articles,
      commentsByArticle: commentsByArticle ?? this.commentsByArticle,
      videos: videos ?? this.videos,
      inFeedAds: inFeedAds ?? this.inFeedAds,
      selectedTab: selectedTab ?? this.selectedTab,
      selectedCategoryId: selectedCategoryId ?? this.selectedCategoryId,
      selectedLocation: selectedLocation ?? this.selectedLocation,
      language: language ?? this.language,
      preferredLanguageCode:
          preferredLanguageCode ?? this.preferredLanguageCode,
      preferredLanguageEnglish:
          preferredLanguageEnglish ?? this.preferredLanguageEnglish,
      preferredLanguageNative:
          preferredLanguageNative ?? this.preferredLanguageNative,
      shouldPromptLocation: shouldPromptLocation ?? this.shouldPromptLocation,
      locationPermissionGranted:
          locationPermissionGranted ?? this.locationPermissionGranted,
      locationPrecise: locationPrecise ?? this.locationPrecise,
      prioritizeLocalNews: prioritizeLocalNews ?? this.prioritizeLocalNews,
      termsAccepted: termsAccepted ?? this.termsAccepted,
      userEmail: clearUserEmail ? null : (userEmail ?? this.userEmail),
      notificationsEnabled: notificationsEnabled ?? this.notificationsEnabled,
      autoplayEnabled: autoplayEnabled ?? this.autoplayEnabled,
      nightModeEnabled: nightModeEnabled ?? this.nightModeEnabled,
      parentalControlEnabled: parentalControlEnabled ?? this.parentalControlEnabled,
      showReporterSpotlight: showReporterSpotlight ?? this.showReporterSpotlight,
      isMuted: isMuted ?? this.isMuted,
      searchQuery: searchQuery ?? this.searchQuery,
      maxHoursAgo: maxHoursAgo ?? this.maxHoursAgo,
      currentPageIndex: currentPageIndex ?? this.currentPageIndex,
      downloadedVideoPaths: downloadedVideoPaths ?? this.downloadedVideoPaths,
      downloadedArticlePaths: downloadedArticlePaths ?? this.downloadedArticlePaths,
      flaggedCommentIds: flaggedCommentIds ?? this.flaggedCommentIds,
      reportReasons: reportReasons ?? this.reportReasons,
      lastBookmarkSyncLabel: lastBookmarkSyncLabel ?? this.lastBookmarkSyncLabel,
      cacheBytes: cacheBytes ?? this.cacheBytes,
      feedbackEntries: feedbackEntries ?? this.feedbackEntries,
      isSyncing: isSyncing ?? this.isSyncing,
      isUsingLiveBackend: isUsingLiveBackend ?? this.isUsingLiveBackend,
    );
  }
}

const String kDefaultTn24ApiBaseUrl = String.fromEnvironment(
  'TN24_API_BASE_URL',
  defaultValue: 'https://www.tn24.in',
);

class ShortNewsNotifier extends StateNotifier<ShortNewsState> {
  final ShortNewsApiClient _apiClient;
  final bool _enableRemoteSync;

  ShortNewsNotifier({
    ShortNewsApiClient? apiClient,
    bool enableRemoteSync = true,
  })  : _apiClient = apiClient ?? ShortNewsApiClient(baseUrl: kDefaultTn24ApiBaseUrl),
        _enableRemoteSync = enableRemoteSync,
        super(
          ShortNewsState(
            articles: ShortNewsDemoData.articles,
            commentsByArticle: Map<String, List<ShortNewsComment>>.from(
              ShortNewsDemoData.initialComments,
            ),
            videos: ShortNewsDemoData.videos,
            inFeedAds: ShortNewsDemoData.inFeedAds,
            selectedLocation: ShortNewsDemoData.locations.first, // Villupuram
          ),
        );

  String get _currentUserId =>
      (state.userEmail != null && state.userEmail!.trim().isNotEmpty)
          ? state.userEmail!.trim()
          : 'guest_tn24';

  void _runRemote(Future<Object?> Function() task) {
    if (!_enableRemoteSync) return;
    unawaited(() async {
      try {
        await task();
      } catch (_) {
        // Offline / unreachable: optimistic local state remains intact
      }
    }());
  }

  /// Syncs live feed articles, in-feed ads, and videos from the Go backend.
  /// Keeps demo data seamlessly as offline fallback whenever the API is unreachable or empty.
  Future<void> syncFromBackend({bool force = false}) async {
    if (!_enableRemoteSync) return;
    if (state.isSyncing && !force) return;

    state = state.copyWith(isSyncing: true);
    var liveSuccess = false;
    var nextArticles = state.articles;
    var nextAds = state.inFeedAds;
    var nextVideos = state.videos;

    try {
      final rawFeed = await _apiClient.fetchFeed(
        lang: state.language,
        tab: state.selectedTab.name,
        category: state.selectedCategoryId,
        district: state.selectedLocation.district,
        userId: _currentUserId,
      );
      final parsed = rawFeed
          .map(ShortNewsArticle.fromApiJson)
          .where((a) => a.id.isNotEmpty && a.title.isNotEmpty)
          .toList();
      if (parsed.isNotEmpty) {
        nextArticles = parsed;
        liveSuccess = true;
      }
    } catch (_) {
      // Offline / unreachable: preserve existing demo/cached feed
    }

    try {
      final rawAds = await _apiClient.fetchInFeedAds(
        district: state.selectedLocation.district,
      );
      final parsedAds = rawAds
          .map(ShortNewsInFeedAd.fromApiJson)
          .where((a) => a.id.isNotEmpty && a.isActive)
          .toList();
      if (parsedAds.isNotEmpty) {
        nextAds = parsedAds;
        liveSuccess = true;
      }
    } catch (_) {
      // Offline / unreachable: preserve existing demo/cached ads
    }

    try {
      final rawVideos = await _apiClient.fetchVideos(userId: _currentUserId);
      final parsedVideos = rawVideos
          .map(ShortNewsVideo.fromApiJson)
          .where((v) => v.id.isNotEmpty && v.title.isNotEmpty)
          .toList();
      if (parsedVideos.isNotEmpty) {
        nextVideos = parsedVideos;
        liveSuccess = true;
      }
    } catch (_) {
      // Offline / unreachable: preserve existing demo/cached videos
    }

    if (!mounted) return;
    state = state.copyWith(
      articles: nextArticles,
      inFeedAds: nextAds,
      videos: nextVideos,
      isSyncing: false,
      isUsingLiveBackend: liveSuccess || state.isUsingLiveBackend,
    );
  }

  /// Fetches live comments for a specific article, falling back to local comments when offline.
  Future<void> loadCommentsFromBackend(String articleId) async {
    if (!_enableRemoteSync) return;
    try {
      final raw = await _apiClient.fetchComments(
        contentId: articleId,
        userId: _currentUserId,
        parentalControl: state.parentalControlEnabled,
      );
      if (raw.isEmpty || !mounted) return;
      final parsed = <ShortNewsComment>[];
      for (var i = 0; i < raw.length; i++) {
        final item = ShortNewsComment.fromApiJson(raw[i], i + 1);
        if (item.text.isNotEmpty) parsed.add(item);
      }
      if (parsed.isEmpty || !mounted) return;
      final updatedMap =
          Map<String, List<ShortNewsComment>>.from(state.commentsByArticle)
            ..[articleId] = parsed;
      state = state.copyWith(
        commentsByArticle: updatedMap,
        isUsingLiveBackend: true,
      );
    } catch (_) {
      // Offline fallback: keep local/demo comments
    }
  }

  void setInFeedAds(List<ShortNewsInFeedAd> ads) {
    state = state.copyWith(inFeedAds: ads);
  }

  void trackAdEvent(String adId, {required bool isClick}) {
    final updated = state.inFeedAds.map((ad) {
      if (ad.id != adId) return ad;
      return ShortNewsInFeedAd(
        id: ad.id,
        title: ad.title,
        advertiser: ad.advertiser,
        imageUrl: ad.imageUrl,
        imageWidth: ad.imageWidth,
        imageHeight: ad.imageHeight,
        aspectPreset: ad.aspectPreset,
        insertAfterPosition: ad.insertAfterPosition,
        repeatEvery: ad.repeatEvery,
        targetUrl: ad.targetUrl,
        ctaLabel: ad.ctaLabel,
        districtFilter: ad.districtFilter,
        isActive: ad.isActive,
        impressions: isClick ? ad.impressions : ad.impressions + 1,
        clicks: isClick ? ad.clicks + 1 : ad.clicks,
      );
    }).toList();
    state = state.copyWith(inFeedAds: updated);
    _runRemote(() => _apiClient.trackInFeedAd(
          adId: adId,
          event: isClick ? 'click' : 'impression',
        ));
  }

  void selectTab(ShortFeedTab tab) {
    state = state.copyWith(selectedTab: tab, currentPageIndex: 0);
  }

  void selectCategory(String categoryId) {
    state = state.copyWith(
      selectedCategoryId: categoryId,
      selectedTab: ShortFeedTab.news,
      currentPageIndex: 0,
    );
  }

  List<ShortNewsArticle> _withLocalStoriesFor(
    List<ShortNewsArticle> base,
    ShortNewsLocation loc,
  ) {
    final cleaned = base.where((a) => !a.id.startsWith('local-auto-')).toList();
    final areaEn = loc.locality.isNotEmpty ? loc.locality : loc.name;
    final pinSuffix = loc.pincode.isNotEmpty ? ' (${loc.pincode})' : '';
    final slug = '${loc.name}-${loc.pincode}'.toLowerCase().replaceAll(' ', '-');

    final localCards = [
      ShortNewsArticle(
        id: 'local-auto-civic-$slug',
        title: '${loc.tamilName} $areaEn பகுதியில் சாலை மற்றும் குடிநீர் மேம்பாட்டுப் பணிகள் தீவிரம்',
        titleEn: 'Civic & Water Upgrade Drive Underway in ${loc.name} – $areaEn$pinSuffix',
        summary:
            '${loc.tamilName} மாவட்டம் $areaEn$pinSuffix சுற்றுவட்டாரப் பகுதிகளில் புதிய LED தெருவிளக்குகள், வடிகால் சீரமைப்பு மற்றும் குடிநீர் குழாய் மேம்பாட்டுப் பணிகள் தொடங்கப்பட்டுள்ளன. இந்தப் பணிகள் அடுத்த 2 வாரங்களில் நிறைவடையும் என உள்ளூர் அதிகாரிகள் தெரிவித்துள்ளனர்.',
        summaryEn:
            'Local authorities have launched LED street lighting, drainage desilting, and drinking water pipeline upgrades across $areaEn$pinSuffix in ${loc.district} district. Officials expect key stretches to finish within two weeks.',
        categoryId: 'news',
        categoryTa: 'செய்திகள்',
        categoryEn: 'News',
        location: loc.name,
        publishedAgo: '10m ago',
        publishedHoursAgo: 1,
        likes: 64,
        dislikes: 1,
        commentCount: 3,
        isViral: false,
        isLocal: true,
        isUnread: true,
        visualTheme: NewsVisualTheme.metroRail,
      ),
      ShortNewsArticle(
        id: 'local-auto-weather-$slug',
        title: '${loc.tamilName} மாவட்ட வானிலை & சந்தை நிலவரம்: இன்று மாலை மழைக்கு வாய்ப்பு',
        titleEn: '${loc.name} Weather & Market Update: Light Evening Showers Expected',
        summary:
            '${loc.tamilName}$pinSuffix பகுதிகளில் இன்று மாலை லேசான முதல் மிதமான மழை பெய்ய வாய்ப்புள்ளது. உள்ளூர் காய்கறி சந்தைகளில் தக்காளி மற்றும் வெங்காயம் வரத்து சீராக உள்ளதால் விலைகள் நிலையாக உள்ளன.',
        summaryEn:
            'Scattered light to moderate showers are likely this evening across ${loc.name}$pinSuffix. Arrivals at local vegetable markets remain steady with stable prices for essentials.',
        categoryId: 'news',
        categoryTa: 'செய்திகள்',
        categoryEn: 'News',
        location: loc.district,
        publishedAgo: '28m ago',
        publishedHoursAgo: 1,
        likes: 41,
        dislikes: 0,
        commentCount: 1,
        isViral: false,
        isLocal: true,
        isUnread: true,
        visualTheme: NewsVisualTheme.monsoonRain,
      ),
    ];

    return [...localCards, ...cleaned];
  }

  void setLocation(ShortNewsLocation location, {bool openLocalTab = true}) {
    final updatedArticles = _withLocalStoriesFor(state.articles, location);
    state = state.copyWith(
      articles: updatedArticles,
      selectedLocation: location,
      prioritizeLocalNews: true,
      selectedCategoryId: 'for_you',
      selectedTab: openLocalTab ? ShortFeedTab.local : state.selectedTab,
      currentPageIndex: 0,
    );
  }

  void setLocalNewsPreference(bool enabled) {
    final updatedArticles = enabled
        ? _withLocalStoriesFor(state.articles, state.selectedLocation)
        : state.articles;
    state = state.copyWith(
      articles: updatedArticles,
      prioritizeLocalNews: enabled,
      currentPageIndex: 0,
    );
  }

  void setLanguage(String language) {
    state = state.copyWith(language: language);
  }

  void setPreferredLanguage({
    required String code,
    required String englishName,
    required String nativeName,
  }) {
    state = state.copyWith(
      language: code,
      preferredLanguageCode: code,
      preferredLanguageEnglish: englishName,
      preferredLanguageNative: nativeName,
    );
  }

  void setShouldPromptLocation(bool value) {
    state = state.copyWith(shouldPromptLocation: value);
  }

  void applyLocationPermission({
    required bool granted,
    bool precise = true,
  }) {
    state = state.copyWith(
      shouldPromptLocation: false,
      locationPermissionGranted: granted,
      locationPrecise: precise,
    );
  }

  void toggleLanguage() {
    final nextTa = state.language != 'ta';
    state = state.copyWith(
      language: nextTa ? 'ta' : 'en',
      preferredLanguageCode: nextTa ? 'ta' : 'en',
      preferredLanguageEnglish: nextTa ? 'Tamil' : 'English',
      preferredLanguageNative: nextTa ? 'தமிழ்' : 'English',
    );
  }

  void acceptTerms() {
    state = state.copyWith(termsAccepted: true);
  }

  void signInDemo(String email) {
    state = state.copyWith(userEmail: email.trim());
  }

  void signOutDemo() {
    state = state.copyWith(clearUserEmail: true);
  }

  void setNotifications(bool enabled) {
    state = state.copyWith(notificationsEnabled: enabled);
  }

  void setAutoplay(bool enabled) {
    state = state.copyWith(autoplayEnabled: enabled);
  }

  void setNightMode(bool enabled) {
    state = state.copyWith(nightModeEnabled: enabled);
  }

  void setParentalControl(bool enabled) {
    state = state.copyWith(parentalControlEnabled: enabled);
  }

  int syncBookmarks() {
    final now = DateTime.now();
    final hh = now.hour.toString().padLeft(2, '0');
    final mm = now.minute.toString().padLeft(2, '0');
    final validCount = state.bookmarkedArticles.length;
    state = state.copyWith(lastBookmarkSyncLabel: 'Synced $hh:$mm ($validCount)');
    return validCount;
  }

  int clearCache() {
    final freed = state.cacheBytes;
    state = state.copyWith(
      cacheBytes: 0,
      searchQuery: '',
      downloadedVideoPaths: const {},
      downloadedArticlePaths: const {},
    );
    return freed;
  }

  void submitFeedback({
    required int rating,
    required String topic,
    required String message,
  }) {
    final entry = FeedbackEntry(
      rating: rating,
      topic: topic,
      message: message.trim(),
      submittedAt: DateTime.now(),
    );
    state = state.copyWith(
      feedbackEntries: [entry, ...state.feedbackEntries],
    );
    _runRemote(() => _apiClient.submitFeedback(
          userId: _currentUserId,
          rating: rating,
          topic: topic,
          message: message.trim(),
          language: state.language,
        ));
  }

  void setReporterSpotlight(bool visible) {
    state = state.copyWith(showReporterSpotlight: visible);
  }

  void toggleMute() {
    state = state.copyWith(isMuted: !state.isMuted);
  }

  void setSearchQuery(String query) {
    state = state.copyWith(searchQuery: query);
  }

  void setMaxHoursAgo(int hours) {
    state = state.copyWith(maxHoursAgo: hours);
  }

  void setCurrentPage(int index, String articleId) {
    final updatedArticles = state.articles.map((a) {
      if (a.id == articleId && a.isUnread) {
        return a.copyWith(isUnread: false);
      }
      return a;
    }).toList();
    state = state.copyWith(
      currentPageIndex: index,
      articles: updatedArticles,
    );
  }

  void markArticleRead(String articleId) {
    final updated = state.articles.map((a) {
      if (a.id == articleId && a.isUnread) {
        return a.copyWith(isUnread: false);
      }
      return a;
    }).toList();
    state = state.copyWith(articles: updated);
  }

  void toggleBookmark(String articleId) {
    var nowBookmarked = false;
    final updated = state.articles.map((a) {
      if (a.id == articleId) {
        nowBookmarked = !a.isBookmarked;
        return a.copyWith(isBookmarked: nowBookmarked);
      }
      return a;
    }).toList();
    state = state.copyWith(articles: updated);
    _runRemote(() => _apiClient.setBookmark(
          contentId: articleId,
          userId: _currentUserId,
          remove: !nowBookmarked,
        ));
  }

  void reportArticle(String articleId, {String reason = 'Inaccurate'}) {
    final updated = state.articles.map((a) {
      if (a.id == articleId) {
        return a.copyWith(isReported: true);
      }
      return a;
    }).toList();
    final updatedReasons = Map<String, String>.from(state.reportReasons)
      ..[articleId] = reason;
    state = state.copyWith(articles: updated, reportReasons: updatedReasons);
    _runRemote(() => _apiClient.reportContent(
          contentId: articleId,
          reporterId: _currentUserId,
          reason: reason,
        ));
  }

  void markVideoDownloaded(String videoId, String filePath) {
    final updated = Map<String, String>.from(state.downloadedVideoPaths)
      ..[videoId] = filePath;
    state = state.copyWith(downloadedVideoPaths: updated);
  }

  void removeDownloadedVideo(String videoId) {
    final updated = Map<String, String>.from(state.downloadedVideoPaths)
      ..remove(videoId);
    state = state.copyWith(downloadedVideoPaths: updated);
  }

  void markArticleDownloaded(String articleId, String filePath) {
    final updated = Map<String, String>.from(state.downloadedArticlePaths)
      ..[articleId] = filePath;
    state = state.copyWith(downloadedArticlePaths: updated);
  }

  void flagComment(String commentId) {
    final updated = Set<String>.from(state.flaggedCommentIds)..add(commentId);
    state = state.copyWith(flaggedCommentIds: updated);
    _runRemote(() => _apiClient.flagComment(
          commentId: commentId,
          reporterId: _currentUserId,
        ));
  }

  void toggleLike(String articleId) {
    var nowLiked = false;
    final updated = state.articles.map((a) {
      if (a.id != articleId) return a;
      nowLiked = !a.isLiked;
      return a.copyWith(
        isLiked: nowLiked,
        likes: nowLiked ? a.likes + 1 : max(0, a.likes - 1),
        isDisliked: nowLiked ? false : a.isDisliked,
        dislikes: (nowLiked && a.isDisliked) ? max(0, a.dislikes - 1) : a.dislikes,
      );
    }).toList();
    state = state.copyWith(articles: updated);
    _runRemote(() => _apiClient.setLike(
          contentId: articleId,
          userId: _currentUserId,
          remove: !nowLiked,
        ));
  }

  void toggleDislike(String articleId) {
    var nowDisliked = false;
    final updated = state.articles.map((a) {
      if (a.id != articleId) return a;
      nowDisliked = !a.isDisliked;
      return a.copyWith(
        isDisliked: nowDisliked,
        dislikes: nowDisliked ? a.dislikes + 1 : max(0, a.dislikes - 1),
        isLiked: nowDisliked ? false : a.isLiked,
        likes: (nowDisliked && a.isLiked) ? max(0, a.likes - 1) : a.likes,
      );
    }).toList();
    state = state.copyWith(articles: updated);
    _runRemote(() => _apiClient.setDislike(
          contentId: articleId,
          userId: _currentUserId,
          remove: !nowDisliked,
        ));
  }

  bool addComment(String articleId, String text, {String? replyTo}) {
    final clean = text.trim();
    if (clean.isEmpty) return false;
    if (state.parentalControlEnabled && ShortNewsState.isAbusiveComment(clean)) {
      return false;
    }

    final existing = List<ShortNewsComment>.from(
      state.commentsByArticle[articleId] ?? const [],
    );
    final colors = const [
      Color(0xFF26A69A),
      Color(0xFF29B6F6),
      Color(0xFFE6C547),
      Color(0xFFEC407A),
      Color(0xFFAB47BC),
    ];
    final nextIdx = existing.length + 1;
    final authorName = state.userEmail != null
        ? state.userEmail!.split('@').first
        : 'tn24_reader';

    existing.insert(
      0,
      ShortNewsComment(
        id: 'cmt-${DateTime.now().microsecondsSinceEpoch}',
        indexNumber: nextIdx,
        author: authorName,
        location: state.selectedLocation.displayLabel,
        text: clean,
        timeAgo: 'Just now',
        likes: 0,
        avatarColor: colors[nextIdx % colors.length],
        replyTo: replyTo,
      ),
    );

    final updatedMap = Map<String, List<ShortNewsComment>>.from(state.commentsByArticle)
      ..[articleId] = existing;
    final updatedArticles = state.articles.map((a) {
      if (a.id == articleId) {
        return a.copyWith(commentCount: existing.length);
      }
      return a;
    }).toList();

    state = state.copyWith(
      commentsByArticle: updatedMap,
      articles: updatedArticles,
    );
    _runRemote(() => _apiClient.postComment(
          contentId: articleId,
          userId: _currentUserId,
          body: clean,
          authorName: authorName,
          location: state.selectedLocation.displayLabel,
          replyTo: replyTo ?? '',
          parentalControl: state.parentalControlEnabled,
        ));
    return true;
  }

  void toggleCommentLike(String articleId, String commentId) {
    var nowLiked = false;
    final updatedList = state.commentsFor(articleId).map((c) {
      if (c.id != commentId) return c;
      nowLiked = !c.isLiked;
      return c.copyWith(
        isLiked: nowLiked,
        likes: nowLiked ? c.likes + 1 : max(0, c.likes - 1),
      );
    }).toList();
    final updatedMap = Map<String, List<ShortNewsComment>>.from(state.commentsByArticle)
      ..[articleId] = updatedList;
    state = state.copyWith(commentsByArticle: updatedMap);
    _runRemote(() => _apiClient.toggleCommentLike(
          commentId: commentId,
          userId: _currentUserId,
          remove: !nowLiked,
        ));
  }

  void toggleVideoLike(String videoId) {
    var nowLiked = false;
    final updated = state.videos.map((v) {
      if (v.id != videoId) return v;
      nowLiked = !v.isLiked;
      return v.copyWith(
        isLiked: nowLiked,
        likes: nowLiked ? v.likes + 1 : max(0, v.likes - 1),
        isDisliked: nowLiked ? false : v.isDisliked,
        dislikes: (nowLiked && v.isDisliked) ? max(0, v.dislikes - 1) : v.dislikes,
      );
    }).toList();
    state = state.copyWith(videos: updated);
    _runRemote(() => _apiClient.setLike(
          contentId: videoId,
          userId: _currentUserId,
          remove: !nowLiked,
        ));
  }

  void toggleVideoDislike(String videoId) {
    var nowDisliked = false;
    final updated = state.videos.map((v) {
      if (v.id != videoId) return v;
      nowDisliked = !v.isDisliked;
      return v.copyWith(
        isDisliked: nowDisliked,
        dislikes: nowDisliked ? v.dislikes + 1 : max(0, v.dislikes - 1),
        isLiked: nowDisliked ? false : v.isLiked,
        likes: (nowDisliked && v.isLiked) ? max(0, v.likes - 1) : v.likes,
      );
    }).toList();
    state = state.copyWith(videos: updated);
    _runRemote(() => _apiClient.setDislike(
          contentId: videoId,
          userId: _currentUserId,
          remove: !nowDisliked,
        ));
  }

  void submitDemoPost({
    required String title,
    required String summary,
    required String categoryId,
  }) {
    final cat = ShortNewsDemoData.categories.firstWhere(
      (c) => c.id == categoryId,
      orElse: () => ShortNewsDemoData.categories[1],
    );
    final newArticle = ShortNewsArticle(
      id: 'user-${DateTime.now().millisecondsSinceEpoch}',
      title: title.trim(),
      titleEn: title.trim(),
      summary: summary.trim(),
      summaryEn: summary.trim(),
      categoryId: cat.id,
      categoryTa: cat.labelTa,
      categoryEn: cat.labelEn,
      location: state.selectedLocation.name,
      publishedAgo: 'Just now',
      publishedHoursAgo: 0,
      likes: 1,
      dislikes: 0,
      commentCount: 0,
      isLocal: true,
      isUnread: true,
      visualTheme: NewsVisualTheme.monsoonRain,
      tagLabel: 'TN24',
    );
    state = state.copyWith(
      articles: [newArticle, ...state.articles],
      selectedTab: ShortFeedTab.news,
      selectedCategoryId: 'for_you',
      currentPageIndex: 0,
      showReporterSpotlight: false,
    );
    _runRemote(() => _apiClient.submitReporterArticle(
          title: title.trim(),
          summary: summary.trim(),
          category: cat.labelEn,
          district: state.selectedLocation.district,
          language: state.language,
          authorUserId: _currentUserId,
        ));
  }

  void refreshFeed() {
    state = state.copyWith(
      articles: state.isUsingLiveBackend ? state.articles : ShortNewsDemoData.articles,
      selectedCategoryId: 'for_you',
      currentPageIndex: 0,
    );
    unawaited(syncFromBackend(force: true));
  }
}

bool _isWidgetTestBinding() {
  try {
    return WidgetsBinding.instance.runtimeType.toString().contains('Test');
  } catch (_) {
    return false;
  }
}

final shortNewsApiClientProvider = Provider<ShortNewsApiClient>((ref) {
  return ShortNewsApiClient(baseUrl: kDefaultTn24ApiBaseUrl);
});

final shortNewsProvider =
    StateNotifierProvider<ShortNewsNotifier, ShortNewsState>((ref) {
  return ShortNewsNotifier(
    apiClient: ref.watch(shortNewsApiClientProvider),
    enableRemoteSync: !_isWidgetTestBinding(),
  );
});

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/short_news_actions_service.dart';
import '../data/short_news_demo_data.dart';
import '../data/short_news_strings.dart';
import '../domain/short_news_models.dart';
import 'short_news_provider.dart';
import 'short_news_comments_screen.dart';
import 'short_news_language_screen.dart';
import 'short_news_menu_screen.dart';
import 'short_news_location_screen.dart';
import 'widgets/location_permission_dialog.dart';
import 'widgets/share_bottom_sheet.dart';
import 'widgets/short_news_visuals.dart';
import 'widgets/vertical_flip_page_view.dart';

/// Displays full-page Story Options screen: Report Story / Download Image / Bookmark.
Future<void> showStoryOptionsSheet({
  required BuildContext context,
  required WidgetRef ref,
  required ShortNewsArticle article,
  GlobalKey? captureKey,
}) {
  return Navigator.of(context).push<void>(
    MaterialPageRoute(
      builder: (_) => _StoryOptionsPage(
        article: article,
        captureKey: captureKey,
      ),
    ),
  );
}

class _StoryOptionsPage extends ConsumerWidget {
  final ShortNewsArticle article;
  final GlobalKey? captureKey;

  const _StoryOptionsPage({
    required this.article,
    this.captureKey,
  });

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final liveArticle = state.articles.firstWhere(
      (a) => a.id == article.id,
      orElse: () => article,
    );
    final savedPath = state.downloadedArticlePaths[liveArticle.id];
    final reportReason = state.reportReasons[liveArticle.id];

    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0.6,
        surfaceTintColor: Colors.white,
        leading: IconButton(
          icon: const Icon(Icons.arrow_back, color: Color(0xFF1A1A1A)),
          onPressed: () => Navigator.of(context).pop(),
        ),
        title: const Text(
          'Story Options',
          style: TextStyle(
            fontSize: 18.5,
            fontWeight: FontWeight.w800,
            color: Color(0xFF111111),
          ),
        ),
      ),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(20, 18, 20, 24),
          children: [
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: const Color(0xFFF5F7FA),
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: const Color(0xFFE3E8EF)),
              ),
              child: Text(
                liveArticle.displayTitle(state.language),
                style: const TextStyle(
                  fontSize: 15.5,
                  fontWeight: FontWeight.w700,
                  color: Color(0xFF1A1A1A),
                  height: 1.35,
                ),
              ),
            ),
            const SizedBox(height: 18),
            _OptionRow(
              icon: liveArticle.isReported
                  ? Icons.flag_rounded
                  : Icons.warning_amber_rounded,
              iconColor: liveArticle.isReported
                  ? const Color(0xFFE53935)
                  : const Color(0xFF212121),
              title: liveArticle.isReported ? 'Reported' : s.reportStory,
              subtitle: liveArticle.isReported
                  ? 'Reason: ${reportReason ?? "Submitted"}'
                  : 'Help us improve better',
              onTap: () async {
                final reason = await showDialog<String>(
                  context: context,
                  builder: (dCtx) => SimpleDialog(
                    backgroundColor: Colors.white,
                    title: const Text(
                      'Report Story',
                      style: TextStyle(
                        color: Color(0xFF111111),
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                    children: [
                      for (final r in const [
                        'Inaccurate information',
                        'Misleading headline',
                        'Duplicate story',
                        'Offensive content',
                      ])
                        SimpleDialogOption(
                          onPressed: () => Navigator.of(dCtx).pop(r),
                          child: Text(
                            r,
                            style: const TextStyle(
                              color: Color(0xFF212121),
                              fontSize: 15,
                            ),
                          ),
                        ),
                    ],
                  ),
                );
                if (reason != null) {
                  ref
                      .read(shortNewsProvider.notifier)
                      .reportArticle(liveArticle.id, reason: reason);
                }
              },
            ),
            const Divider(height: 16, color: Color(0xFFF0F0F0)),
            _OptionRow(
              icon: savedPath != null
                  ? Icons.download_done_rounded
                  : Icons.download_outlined,
              iconColor: savedPath != null
                  ? const Color(0xFF2E7D32)
                  : const Color(0xFF212121),
              title: savedPath != null ? 'Saved Locally' : s.downloadImage,
              subtitle: savedPath ?? 'Save PNG card to Local Directory',
              onTap: () async {
                final res = await ShortNewsActionsService.saveMediaLocally(
                  boundaryKey: captureKey,
                  baseFilename: 'tn24_${liveArticle.id}',
                  metadata: {
                    'id': liveArticle.id,
                    'title': liveArticle.displayTitle(state.language),
                    'summary': liveArticle.displaySummary(state.language),
                    'location': liveArticle.location,
                    'url': 'https://www.tn24.in/news/${liveArticle.id}',
                  },
                );
                if (res.success && res.location != null) {
                  ref
                      .read(shortNewsProvider.notifier)
                      .markArticleDownloaded(liveArticle.id, res.location!);
                }
              },
            ),
            const Divider(height: 16, color: Color(0xFFF0F0F0)),
            _OptionRow(
              icon: liveArticle.isBookmarked
                  ? Icons.bookmark_rounded
                  : Icons.bookmark_border_rounded,
              iconColor: liveArticle.isBookmarked
                  ? const Color(0xFF1E88E5)
                  : const Color(0xFF212121),
              title: liveArticle.isBookmarked ? s.bookmarked : s.bookmark,
              subtitle: liveArticle.isBookmarked
                  ? 'Saved for offline reading'
                  : 'Save to read offline',
              onTap: () {
                ref.read(shortNewsProvider.notifier).toggleBookmark(liveArticle.id);
                final message = liveArticle.isBookmarked
                    ? s.removedBookmarkMsg
                    : s.savedOfflineMsg;
                Navigator.of(context).pop();
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(content: Text(message)),
                );
              },
            ),
          ],
        ),
      ),
    );
  }
}

class _OptionRow extends StatelessWidget {
  final IconData icon;
  final Color iconColor;
  final String title;
  final String subtitle;
  final VoidCallback onTap;

  const _OptionRow({
    required this.icon,
    this.iconColor = const Color(0xFF212121),
    required this.title,
    required this.subtitle,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(12),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 10, horizontal: 6),
        child: Row(
          children: [
            SizedBox(
              width: 44,
              child: Icon(icon, size: 28, color: iconColor),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: const TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w700,
                      color: Color(0xFF111111),
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    subtitle,
                    style: const TextStyle(
                      fontSize: 13.5,
                      color: Color(0xFF9E9E9E),
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class ShortNewsFeedScreen extends ConsumerStatefulWidget {
  const ShortNewsFeedScreen({super.key});

  @override
  ConsumerState<ShortNewsFeedScreen> createState() => _ShortNewsFeedScreenState();
}

class _ShortNewsFeedScreenState extends ConsumerState<ShortNewsFeedScreen> {
  final VerticalFlipController _pageController = VerticalFlipController();
  final GlobalKey _feedCaptureKey = GlobalKey();
  bool _locationDialogOpen = false;
  bool _showChrome = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      ref.read(shortNewsProvider.notifier).syncFromBackend();
      _maybeShowLocationPrompt();
    });
  }

  Future<void> _maybeShowLocationPrompt() async {
    if (!mounted || _locationDialogOpen) return;
    final state = ref.read(shortNewsProvider);
    if (!state.shouldPromptLocation) return;

    _locationDialogOpen = true;
    final choice = await showLocationPermissionDialog(context, appName: 'TN24');
    _locationDialogOpen = false;
    if (!mounted) return;

    final notifier = ref.read(shortNewsProvider.notifier);
    if (choice == null || choice == LocationPermissionChoice.deny) {
      notifier.applyLocationPermission(granted: false);
    } else {
      final isPrecise = choice == LocationPermissionChoice.whileUsingPrecise ||
          choice == LocationPermissionChoice.onlyThisTimePrecise;
      notifier.applyLocationPermission(granted: true, precise: isPrecise);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            'Local alerts enabled (${isPrecise ? 'Precise' : 'Approximate'}): ${state.selectedLocation.tamilName}',
          ),
        ),
      );
    }
  }

  void _jumpToTop() {
    if (_pageController.hasClients) {
      _pageController.animateToPage(
        0,
        duration: const Duration(milliseconds: 280),
      );
    }
  }

  void _openPostComposer(BuildContext context) {
    final s = ShortNewsStrings.of(ref.read(shortNewsProvider).language);
    final lang = ref.read(shortNewsProvider).language;
    final titleCtrl = TextEditingController();
    final bodyCtrl = TextEditingController();
    String selectedCat = 'news';

    Navigator.of(context).push<void>(
      MaterialPageRoute(
        builder: (ctx) => StatefulBuilder(
          builder: (context, setPageState) {
            return Scaffold(
              backgroundColor: Colors.white,
              appBar: AppBar(
                backgroundColor: Colors.white,
                elevation: 0.6,
                surfaceTintColor: Colors.white,
                leading: IconButton(
                  icon: const Icon(Icons.arrow_back, color: Color(0xFF1A1A1A)),
                  onPressed: () => Navigator.of(ctx).pop(),
                ),
                title: Text(
                  s.postComposerTitle,
                  style: const TextStyle(
                    fontSize: 17,
                    fontWeight: FontWeight.w800,
                    color: Color(0xFF111111),
                  ),
                ),
              ),
              body: SafeArea(
                child: SingleChildScrollView(
                  padding: const EdgeInsets.all(20),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      TextField(
                        controller: titleCtrl,
                        style: const TextStyle(color: Colors.black87, fontSize: 16),
                        decoration: InputDecoration(
                          hintText: s.headlineHint,
                          hintStyle: const TextStyle(color: Colors.black45),
                          filled: true,
                          fillColor: const Color(0xFFF5F7FA),
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(10),
                            borderSide: const BorderSide(color: Color(0xFFDDE3EA)),
                          ),
                        ),
                      ),
                      const SizedBox(height: 14),
                      TextField(
                        controller: bodyCtrl,
                        maxLines: 6,
                        style: const TextStyle(color: Colors.black87, fontSize: 15),
                        decoration: InputDecoration(
                          hintText: s.summaryHint,
                          hintStyle: const TextStyle(color: Colors.black45),
                          filled: true,
                          fillColor: const Color(0xFFF5F7FA),
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(10),
                            borderSide: const BorderSide(color: Color(0xFFDDE3EA)),
                          ),
                        ),
                      ),
                      const SizedBox(height: 16),
                      Wrap(
                        spacing: 8,
                        runSpacing: 8,
                        children: ShortNewsDemoData.categories
                            .where((c) => c.id != 'for_you')
                            .take(6)
                            .map((cat) {
                          final active = selectedCat == cat.id;
                          return ChoiceChip(
                            label: Text(cat.displayLabel(lang)),
                            selected: active,
                            backgroundColor: const Color(0xFFF3F5F8),
                            selectedColor: const Color(0xFF1E88E5),
                            checkmarkColor: Colors.white,
                            side: BorderSide(
                              color: active
                                  ? const Color(0xFF1E88E5)
                                  : const Color(0xFFD5DCE4),
                            ),
                            labelStyle: TextStyle(
                              color: active ? Colors.white : const Color(0xFF212121),
                              fontSize: 13,
                              fontWeight: active ? FontWeight.w700 : FontWeight.w600,
                            ),
                            onSelected: (_) => setPageState(() => selectedCat = cat.id),
                          );
                        }).toList(),
                      ),
                      const SizedBox(height: 24),
                      ElevatedButton.icon(
                        onPressed: () {
                          if (titleCtrl.text.trim().isEmpty ||
                              bodyCtrl.text.trim().isEmpty) {
                            return;
                          }
                          ref.read(shortNewsProvider.notifier).submitDemoPost(
                                title: titleCtrl.text,
                                summary: bodyCtrl.text,
                                categoryId: selectedCat,
                              );
                          Navigator.of(ctx).pop();
                          _jumpToTop();
                          ScaffoldMessenger.of(this.context).showSnackBar(
                            SnackBar(content: Text(s.postAddedMsg)),
                          );
                        },
                        icon: const Icon(Icons.send_rounded, size: 18),
                        label: Text(s.submitPost),
                        style: ElevatedButton.styleFrom(
                          backgroundColor: const Color(0xFF1E88E5),
                          foregroundColor: Colors.white,
                          padding: const EdgeInsets.symmetric(vertical: 14),
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(10),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            );
          },
        ),
      ),
    );
  }

  void _openJobsSheet(BuildContext context) {
    final s = ShortNewsStrings.of(ref.read(shortNewsProvider).language);
    Navigator.of(context).push<void>(
      MaterialPageRoute(
        builder: (ctx) => Scaffold(
          backgroundColor: Colors.white,
          appBar: AppBar(
            backgroundColor: Colors.white,
            elevation: 0.6,
            surfaceTintColor: Colors.white,
            leading: IconButton(
              icon: const Icon(Icons.arrow_back, color: Color(0xFF1A1A1A)),
              onPressed: () => Navigator.of(ctx).pop(),
            ),
            title: Row(
              children: [
                const Icon(Icons.work_outline_rounded, color: Color(0xFF1E88E5)),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    s.jobsTitle,
                    style: const TextStyle(
                      fontSize: 17.5,
                      fontWeight: FontWeight.w800,
                      color: Color(0xFF111111),
                    ),
                  ),
                ),
              ],
            ),
          ),
          body: SafeArea(
            child: ListView.separated(
              padding: const EdgeInsets.all(16),
              itemCount: ShortNewsDemoData.jobs.length,
              separatorBuilder: (_, __) => const SizedBox(height: 12),
              itemBuilder: (context, index) {
                final job = ShortNewsDemoData.jobs[index];
                return Container(
                  padding: const EdgeInsets.all(16),
                  decoration: BoxDecoration(
                    color: const Color(0xFFF7F9FC),
                    borderRadius: BorderRadius.circular(12),
                    border: Border.all(color: const Color(0xFFE3E8EF)),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Container(
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                        decoration: BoxDecoration(
                          color: const Color(0xFF1E88E5).withValues(alpha: 0.12),
                          borderRadius: BorderRadius.circular(6),
                        ),
                        child: Text(
                          job.badge,
                          style: const TextStyle(
                            color: Color(0xFF1565C0),
                            fontSize: 10.5,
                            fontWeight: FontWeight.w800,
                          ),
                        ),
                      ),
                      const SizedBox(height: 8),
                      Text(
                        job.title,
                        style: const TextStyle(
                          fontSize: 16,
                          fontWeight: FontWeight.w700,
                          color: Color(0xFF111111),
                        ),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        '${job.organization} • ${job.location}',
                        style: const TextStyle(fontSize: 13, color: Color(0xFF616161)),
                      ),
                      const SizedBox(height: 8),
                      Row(
                        mainAxisAlignment: MainAxisAlignment.spaceBetween,
                        children: [
                          Text(
                            job.salary,
                            style: const TextStyle(
                              fontSize: 13.5,
                              fontWeight: FontWeight.w700,
                              color: Color(0xFF2E7D32),
                            ),
                          ),
                          Text(
                            job.deadline,
                            style: const TextStyle(fontSize: 12, color: Color(0xFF757575)),
                          ),
                        ],
                      ),
                    ],
                  ),
                );
              },
            ),
          ),
        ),
      ),
    );
  }

  void _jumpToNextUnread(List<ShortNewsArticle> articles) {
    final nextIdx = articles.indexWhere((a) => a.isUnread);
    if (nextIdx >= 0 && _pageController.hasClients) {
      _pageController.animateToPage(
        nextIdx,
        duration: const Duration(milliseconds: 300),
      );
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Jumping to unread story ${nextIdx + 1}')),
      );
    } else {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('All demo stories have been read!')),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    ref.listen<ShortNewsState>(shortNewsProvider, (prev, next) {
      if (prev == null) return;
      final locChanged = prev.selectedLocation.name != next.selectedLocation.name ||
          prev.selectedLocation.pincode != next.selectedLocation.pincode;
      final prefChanged = prev.prioritizeLocalNews != next.prioritizeLocalNews;
      if ((locChanged || prefChanged) && _pageController.hasClients) {
        _pageController.jumpToPage(0);
      }
    });

    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final articles = state.activeFeedArticles;
    final entries = state.activeFeedEntries;
    final notifier = ref.read(shortNewsProvider.notifier);

    return Scaffold(
      backgroundColor: Colors.white,
      body: Stack(
        children: [
          // ── Full-Screen Edge-to-Edge 3D Vertical Flip Story Feed ──
          Positioned.fill(
            child: GestureDetector(
              key: const Key('feed_content_tap_area'),
              behavior: HitTestBehavior.translucent,
              onTap: () {
                setState(() => _showChrome = !_showChrome);
              },
              child: RepaintBoundary(
                key: _feedCaptureKey,
                child: VerticalFlipPageView(
                  controller: _pageController,
                  itemCount: entries.length,
                  onPageChanged: (idx) {
                    if (idx >= 0 && idx < entries.length) {
                      final entry = entries[idx];
                      if (entry.isAd && entry.ad != null) {
                        notifier.trackAdEvent(entry.ad!.id, isClick: false);
                      } else if (entry.article != null) {
                        notifier.setCurrentPage(idx, entry.article!.id);
                      }
                    }
                    if (_showChrome) {
                      setState(() => _showChrome = false);
                    }
                  },
                  itemBuilder: (context, index) {
                    final entry = entries[index];
                    if (entry.isAd && entry.ad != null) {
                      return _InFeedAdCard(
                        ad: entry.ad!,
                        isDark: state.nightModeEnabled,
                        onCtaTap: () async {
                          notifier.trackAdEvent(entry.ad!.id, isClick: true);
                          final target = entry.ad!.targetUrl.trim();
                          if (target.isNotEmpty) {
                            await ShortNewsActionsService.launchExternalUrl(
                              Uri.parse(target),
                            );
                          }
                        },
                      );
                    }
                    final article = entry.article!;
                    final articleIndex = articles.indexWhere((a) => a.id == article.id);
                    return _ShortNewsStoryCard(
                      article: article,
                      language: state.language,
                      isDark: state.nightModeEnabled,
                      preferredLanguageEnglish: state.preferredLanguageEnglish,
                      preferredLanguageNative: state.preferredLanguageNative,
                      pageNumber: articleIndex >= 0 ? articleIndex + 1 : index + 1,
                      totalPages: articles.length,
                      onChangeLanguage: () {
                        Navigator.of(context).push(
                          MaterialPageRoute(
                            builder: (_) => const ShortNewsLanguageScreen(),
                          ),
                        );
                      },
                      onLike: () => notifier.toggleLike(article.id),
                      onDislike: () => notifier.toggleDislike(article.id),
                      onComment: () {
                        Navigator.of(context).push(
                          MaterialPageRoute(
                            builder: (_) => ShortNewsCommentsScreen(article: article),
                          ),
                        );
                      },
                      onShare: () {
                        showTn24ShareSheet(
                          context: context,
                          title: article.displayTitle(state.language),
                          summary: article.displaySummary(state.language),
                          url: 'https://www.tn24.in/news/${article.id}',
                          badgeLabel:
                              '${article.displayCategory(state.language)} • ${article.location}',
                          captureKey: _feedCaptureKey,
                          downloadBaseName: 'tn24_${article.id}',
                          downloadMetadata: {
                            'id': article.id,
                            'title': article.displayTitle(state.language),
                            'summary': article.displaySummary(state.language),
                            'location': article.location,
                            'url': 'https://www.tn24.in/news/${article.id}',
                          },
                        );
                      },
                      onMore: () => showStoryOptionsSheet(
                        context: context,
                        ref: ref,
                        article: article,
                        captureKey: _feedCaptureKey,
                      ),
                    );
                  },
                ),
              ),
            ),
          ),

          // ── Overlay Top Navigation Tabs (shown on tap) ──
          AnimatedPositioned(
            duration: const Duration(milliseconds: 220),
            curve: Curves.easeOutCubic,
            top: _showChrome ? 0 : -(52 + MediaQuery.of(context).padding.top + 8),
            left: 0,
            right: 0,
            child: IgnorePointer(
              ignoring: !_showChrome,
              child: AnimatedOpacity(
                duration: const Duration(milliseconds: 180),
                opacity: _showChrome ? 1.0 : 0.0,
                child: Material(
                  color: state.nightModeEnabled ? const Color(0xFF1A1D24) : Colors.white,
                  elevation: 3,
                  child: SafeArea(
                    bottom: false,
                    child: _FeedTopTabs(
                      strings: s,
                      isDark: state.nightModeEnabled,
                      selectedTab: state.selectedTab,
                      locationLabel: s.locationLabel(
                        state.selectedLocation.name,
                        state.selectedLocation.tamilName,
                      ),
                      onSelectNews: () {
                        notifier.selectTab(ShortFeedTab.news);
                        _jumpToTop();
                      },
                      onSelectViral: () {
                        notifier.selectTab(ShortFeedTab.viral);
                        _jumpToTop();
                      },
                      onSelectLocation: () {
                        if (state.selectedTab == ShortFeedTab.local) {
                          Navigator.of(context).push(
                            MaterialPageRoute(builder: (_) => const ShortNewsLocationScreen()),
                          );
                        } else {
                          notifier.selectTab(ShortFeedTab.local);
                          _jumpToTop();
                        }
                      },
                      onEditLocation: () {
                        Navigator.of(context).push(
                          MaterialPageRoute(builder: (_) => const ShortNewsLocationScreen()),
                        );
                      },
                    ),
                  ),
                ),
              ),
            ),
          ),

          // ── Overlay Bottom Navigation Bar (shown on tap) ──
          AnimatedPositioned(
            duration: const Duration(milliseconds: 220),
            curve: Curves.easeOutCubic,
            bottom: _showChrome ? 0 : -(58 + MediaQuery.of(context).padding.bottom + 8),
            left: 0,
            right: 0,
            child: IgnorePointer(
              ignoring: !_showChrome,
              child: AnimatedOpacity(
                duration: const Duration(milliseconds: 180),
                opacity: _showChrome ? 1.0 : 0.0,
                child: Material(
                  color: state.nightModeEnabled ? const Color(0xFF1A1D24) : Colors.white,
                  elevation: 6,
                  child: SafeArea(
                    top: false,
                    child: _FeedBottomBar(
                      strings: s,
                      isDark: state.nightModeEnabled,
                      unreadCount: state.unreadCount,
                      onMenu: () {
                        Navigator.of(context).push(
                          MaterialPageRoute(builder: (_) => const ShortNewsMenuScreen()),
                        );
                      },
                      onJobs: () => _openJobsSheet(context),
                      onPost: () => _openPostComposer(context),
                      onUnread: () => _jumpToNextUnread(articles),
                      onReload: () {
                        notifier.refreshFeed();
                        _jumpToTop();
                        ScaffoldMessenger.of(context).showSnackBar(
                          SnackBar(content: Text(s.feedRefreshed)),
                        );
                      },
                    ),
                  ),
                ),
              ),
            ),
          ),

          // ── Screenshot 2 Golden Circular Reporter Spotlight Coachmark ──
          if (state.showReporterSpotlight)
            _ReporterSpotlightOverlay(
              strings: s,
              onDismiss: () => notifier.setReporterSpotlight(false),
              onPostTap: () {
                notifier.setReporterSpotlight(false);
                _openPostComposer(context);
              },
            ),
        ],
      ),
    );
  }
}

class _FeedTopTabs extends StatelessWidget {
  final ShortNewsStrings strings;
  final bool isDark;
  final ShortFeedTab selectedTab;
  final String locationLabel;
  final VoidCallback onSelectNews;
  final VoidCallback onSelectViral;
  final VoidCallback onSelectLocation;
  final VoidCallback onEditLocation;

  const _FeedTopTabs({
    required this.strings,
    this.isDark = false,
    required this.selectedTab,
    required this.locationLabel,
    required this.onSelectNews,
    required this.onSelectViral,
    required this.onSelectLocation,
    required this.onEditLocation,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 52,
      decoration: BoxDecoration(
        color: isDark ? const Color(0xFF1A1D24) : Colors.white,
        border: Border(
          bottom: BorderSide(
            color: isDark ? const Color(0xFF2E333E) : const Color(0xFFEAEAEA),
          ),
        ),
      ),
      child: Row(
        children: [
          Expanded(
            flex: 3,
            child: InkWell(
              onTap: onSelectNews,
              child: Container(
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  border: Border(
                    bottom: BorderSide(
                      color: selectedTab == ShortFeedTab.news
                          ? const Color(0xFF1E88E5)
                          : Colors.transparent,
                      width: 3,
                    ),
                  ),
                ),
                child: Text(
                  strings.newsTab,
                  style: TextStyle(
                    fontSize: 19,
                    fontWeight: FontWeight.w800,
                    color: selectedTab == ShortFeedTab.news
                        ? (isDark ? Colors.white : const Color(0xFF111111))
                        : const Color(0xFF9E9E9E),
                  ),
                ),
              ),
            ),
          ),
          Expanded(
            flex: 3,
            child: InkWell(
              onTap: onSelectViral,
              child: Container(
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  border: Border(
                    bottom: BorderSide(
                      color: selectedTab == ShortFeedTab.viral
                          ? const Color(0xFF1E88E5)
                          : Colors.transparent,
                      width: 3,
                    ),
                  ),
                ),
                child: Text(
                  strings.viralTab,
                  style: TextStyle(
                    fontSize: 19,
                    fontWeight: FontWeight.w800,
                    color: selectedTab == ShortFeedTab.viral
                        ? (isDark ? Colors.white : const Color(0xFF111111))
                        : const Color(0xFF9E9E9E),
                  ),
                ),
              ),
            ),
          ),
          Expanded(
            flex: 4,
            child: InkWell(
              key: const Key('feed_location_tab'),
              onTap: onSelectLocation,
              onLongPress: onEditLocation,
              child: Container(
                height: double.infinity,
                decoration: BoxDecoration(
                  color: selectedTab == ShortFeedTab.local
                      ? const Color(0xFF1565C0)
                      : const Color(0xFF2196F3),
                  border: Border(
                    bottom: BorderSide(
                      color: selectedTab == ShortFeedTab.local
                          ? Colors.white
                          : Colors.transparent,
                      width: 3,
                    ),
                  ),
                ),
                padding: const EdgeInsets.symmetric(horizontal: 10),
                alignment: Alignment.center,
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Flexible(
                      child: Text(
                        locationLabel,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 17,
                          fontWeight: FontWeight.w700,
                          color: Colors.white,
                        ),
                      ),
                    ),
                    const SizedBox(width: 4),
                    const Icon(Icons.location_on, color: Colors.white, size: 18),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Full-screen sponsored post card placeholder marker removed — defined at file bottom.

class _ShortNewsStoryCard extends StatelessWidget {
  final ShortNewsArticle article;
  final String language;
  final bool isDark;
  final String preferredLanguageEnglish;
  final String preferredLanguageNative;
  final int pageNumber;
  final int totalPages;
  final VoidCallback onChangeLanguage;
  final VoidCallback onLike;
  final VoidCallback onDislike;
  final VoidCallback onComment;
  final VoidCallback onShare;
  final VoidCallback onMore;

  const _ShortNewsStoryCard({
    required this.article,
    required this.language,
    this.isDark = false,
    required this.preferredLanguageEnglish,
    required this.preferredLanguageNative,
    required this.pageNumber,
    required this.totalPages,
    required this.onChangeLanguage,
    required this.onLike,
    required this.onDislike,
    required this.onComment,
    required this.onShare,
    required this.onMore,
  });

  @override
  Widget build(BuildContext context) {
    final s = ShortNewsStrings.of(language);
    final isWelcome = article.id == 'art-welcome';

    return Container(
      color: isDark ? const Color(0xFF121418) : Colors.white,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Top hero artwork (~40% of card)
          Expanded(
            flex: 40,
            child: ShortNewsArtwork(
              theme: article.visualTheme,
              location: article.location,
            ),
          ),

          // News text body (~60% of card)
          Expanded(
            flex: 60,
            child: Padding(
              padding: EdgeInsets.fromLTRB(
                16,
                14,
                16,
                4 + MediaQuery.of(context).padding.bottom,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    article.displayTitle(language),
                    style: TextStyle(
                      fontSize: 20,
                      fontWeight: FontWeight.w800,
                      color: isDark ? Colors.white : const Color(0xFF1A1A1A),
                      height: 1.32,
                    ),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                  const SizedBox(height: 10),
                  Expanded(
                    child: Text(
                      article.displaySummary(language),
                      style: TextStyle(
                        fontSize: 15.5,
                        fontWeight: FontWeight.w400,
                        color: isDark ? const Color(0xFFD0D5DD) : const Color(0xFF333333),
                        height: 1.56,
                      ),
                      overflow: TextOverflow.fade,
                    ),
                  ),

                  // Inline peach Language pill on the Welcome card (Screenshot 3)
                  if (isWelcome) ...[
                    const SizedBox(height: 8),
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
                      decoration: BoxDecoration(
                        color: const Color(0xFFFDF0E9),
                        borderRadius: BorderRadius.circular(18),
                      ),
                      child: Row(
                        children: [
                          const Icon(Icons.public_rounded, size: 18, color: Color(0xFF5D6470)),
                          Container(
                            width: 1,
                            height: 16,
                            margin: const EdgeInsets.symmetric(horizontal: 10),
                            color: const Color(0xFFCCB8AE),
                          ),
                          Expanded(
                            child: Text.rich(
                              TextSpan(
                                children: [
                                  TextSpan(
                                    text: '${s.languageLabel} ',
                                    style: const TextStyle(fontSize: 13, color: Color(0xFF5F6368)),
                                  ),
                                  TextSpan(
                                    text: '$preferredLanguageEnglish ( $preferredLanguageNative )',
                                    style: const TextStyle(
                                      fontSize: 13.5,
                                      fontWeight: FontWeight.w700,
                                      color: Color(0xFF202124),
                                    ),
                                  ),
                                ],
                              ),
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                          InkWell(
                            key: const Key('welcome_change_language'),
                            onTap: onChangeLanguage,
                            child: Padding(
                              padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 2),
                              child: Text(
                                s.change,
                                style: const TextStyle(
                                  fontSize: 13.5,
                                  fontWeight: FontWeight.w800,
                                  color: Color(0xFFE66A2C),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],

                  const SizedBox(height: 8),
                  // Timestamp + Page Counter row (Screenshots 3 & 4)
                  Row(
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    children: [
                      Row(
                        children: [
                          const Icon(Icons.access_time, size: 14, color: Color(0xFF757575)),
                          const SizedBox(width: 4),
                          Text(
                            article.publishedAgo,
                            style: const TextStyle(fontSize: 12.5, color: Color(0xFF757575)),
                          ),
                          if (article.isBookmarked) ...[
                            const SizedBox(width: 8),
                            const Icon(Icons.bookmark, size: 14, color: Color(0xFF1E88E5)),
                          ],
                        ],
                      ),
                      if (!isWelcome)
                        Text(
                          '$pageNumber ${s.ofWord} $totalPages ${s.pagesWord}',
                          style: const TextStyle(
                            fontSize: 12.5,
                            fontWeight: FontWeight.w500,
                            color: Color(0xFF616161),
                          ),
                        ),
                    ],
                  ),
                  const SizedBox(height: 4),

                  // Bottom Engagement Bar with centered WhatsApp SHARE button (Screenshots 3 & 4)
                  SizedBox(
                    height: 62,
                    child: Stack(
                      clipBehavior: Clip.none,
                      alignment: Alignment.center,
                      children: [
                        Positioned(
                          top: 8,
                          left: 0,
                          right: 0,
                          child: const Divider(height: 1, color: Color(0xFFEEEEEE)),
                        ),
                        Padding(
                          padding: const EdgeInsets.only(top: 10),
                          child: Row(
                            children: [
                              _MiniActionButton(
                                icon: article.isLiked
                                    ? Icons.thumb_up_alt_rounded
                                    : Icons.thumb_up_alt_outlined,
                                label: isWelcome && !article.isLiked ? '' : '${article.likes}',
                                color: article.isLiked
                                    ? const Color(0xFF1E88E5)
                                    : const Color(0xFF8A8A8A),
                                onTap: onLike,
                              ),
                              const SizedBox(width: 12),
                              _MiniActionButton(
                                icon: article.isDisliked
                                    ? Icons.thumb_down_alt_rounded
                                    : Icons.thumb_down_alt_outlined,
                                label: isWelcome && !article.isDisliked ? '' : '${article.dislikes}',
                                color: article.isDisliked
                                    ? const Color(0xFFE53935)
                                    : const Color(0xFF8A8A8A),
                                onTap: onDislike,
                              ),
                              const Spacer(),
                              if (!isWelcome) ...[
                                _MiniActionButton(
                                  icon: Icons.chat_bubble_outline_rounded,
                                  label: '${article.commentCount}',
                                  color: const Color(0xFF616161),
                                  onTap: onComment,
                                ),
                                const SizedBox(width: 8),
                              ],
                              InkWell(
                                key: const Key('story_more_button'),
                                onTap: onMore,
                                borderRadius: BorderRadius.circular(18),
                                child: const Padding(
                                  padding: EdgeInsets.all(4),
                                  child: Icon(Icons.more_vert, size: 20, color: Color(0xFF8A8A8A)),
                                ),
                              ),
                              const SizedBox(width: 4),
                              InkWell(
                                onTap: onShare,
                                borderRadius: BorderRadius.circular(18),
                                child: const Padding(
                                  padding: EdgeInsets.all(4),
                                  child: Icon(
                                    Icons.reply_rounded,
                                    size: 23,
                                    color: Color(0xFF2196F3),
                                    textDirection: TextDirection.rtl,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                        // Centered circular green WhatsApp SHARE button
                        Positioned(
                          top: -10,
                          child: InkWell(
                            key: const Key('whatsapp_share_button'),
                            onTap: onShare,
                            borderRadius: BorderRadius.circular(28),
                            child: Column(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Container(
                                  width: 44,
                                  height: 44,
                                  decoration: BoxDecoration(
                                    color: Colors.white,
                                    shape: BoxShape.circle,
                                    boxShadow: [
                                      BoxShadow(
                                        color: Colors.black.withValues(alpha: 0.12),
                                        blurRadius: 6,
                                        offset: const Offset(0, 2),
                                      ),
                                    ],
                                  ),
                                  padding: const EdgeInsets.all(3.5),
                                  child: Container(
                                    decoration: const BoxDecoration(
                                      color: Color(0xFF25D366),
                                      shape: BoxShape.circle,
                                    ),
                                    child: const Icon(
                                      Icons.call_rounded,
                                      color: Colors.white,
                                      size: 20,
                                    ),
                                  ),
                                ),
                                const SizedBox(height: 2),
                                const Text(
                                  'SHARE',
                                  style: TextStyle(
                                    fontSize: 9.5,
                                    fontWeight: FontWeight.w700,
                                    color: Color(0xFF757575),
                                    letterSpacing: 0.4,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Full-screen sponsored post card inserted into the vertical swipe feed
/// at the CMS-configured position (e.g., after 2 post swipes) and dimensions.
class _InFeedAdCard extends StatelessWidget {
  final ShortNewsInFeedAd ad;
  final bool isDark;
  final VoidCallback onCtaTap;

  const _InFeedAdCard({
    required this.ad,
    required this.isDark,
    required this.onCtaTap,
  });

  @override
  Widget build(BuildContext context) {
    final bg = isDark ? const Color(0xFF0E1117) : const Color(0xFFF8FAFC);
    final textColor = isDark ? Colors.white : const Color(0xFF111827);
    final subColor = isDark ? Colors.white70 : const Color(0xFF475569);

    return Container(
      key: Key('infeed_ad_${ad.id}'),
      color: bg,
      padding: EdgeInsets.fromLTRB(
        16,
        MediaQuery.of(context).padding.top + 18,
        16,
        MediaQuery.of(context).padding.bottom + 18,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                decoration: BoxDecoration(
                  color: const Color(0xFFF59E0B),
                  borderRadius: BorderRadius.circular(6),
                ),
                child: const Text(
                  'SPONSORED AD',
                  style: TextStyle(
                    color: Colors.black,
                    fontSize: 11,
                    fontWeight: FontWeight.w800,
                    letterSpacing: 0.6,
                  ),
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  ad.advertiser,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: subColor,
                    fontSize: 13.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              Text(
                '${ad.imageWidth}×${ad.imageHeight}',
                style: TextStyle(color: subColor, fontSize: 11),
              ),
            ],
          ),
          const SizedBox(height: 16),
          Expanded(
            child: Center(
              child: AspectRatio(
                aspectRatio: ad.aspectRatio,
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(16),
                  child: ad.imageUrl.trim().isNotEmpty
                      ? Image.network(
                          ad.imageUrl,
                          fit: BoxFit.cover,
                          errorBuilder: (_, __, ___) => _AdPlaceholderGraphic(ad: ad),
                        )
                      : _AdPlaceholderGraphic(ad: ad),
                ),
              ),
            ),
          ),
          const SizedBox(height: 18),
          Text(
            ad.title,
            style: TextStyle(
              fontSize: 20,
              fontWeight: FontWeight.w800,
              color: textColor,
              height: 1.32,
            ),
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
          ),
          const SizedBox(height: 14),
          ElevatedButton.icon(
            onPressed: onCtaTap,
            icon: const Icon(Icons.open_in_new_rounded, size: 18),
            label: Text(
              ad.ctaLabel,
              style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
            ),
            style: ElevatedButton.styleFrom(
              backgroundColor: const Color(0xFF1E88E5),
              foregroundColor: Colors.white,
              padding: const EdgeInsets.symmetric(vertical: 14),
              shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
            ),
          ),
        ],
      ),
    );
  }
}

class _AdPlaceholderGraphic extends StatelessWidget {
  final ShortNewsInFeedAd ad;

  const _AdPlaceholderGraphic({required this.ad});

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: const BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [Color(0xFF02071A), Color(0xFF0F2B5B), Color(0xFF1E88E5)],
        ),
      ),
      padding: const EdgeInsets.all(24),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          ClipOval(
            child: Image.asset(
              'assets/images/tn24_logo.png',
              width: 84,
              height: 84,
              fit: BoxFit.cover,
              errorBuilder: (_, __, ___) => const Icon(
                Icons.campaign_rounded,
                size: 64,
                color: Color(0xFFF5A623),
              ),
            ),
          ),
          const SizedBox(height: 18),
          Text(
            ad.advertiser,
            textAlign: TextAlign.center,
            style: const TextStyle(
              color: Color(0xFFFFD54F),
              fontSize: 15,
              fontWeight: FontWeight.w700,
              letterSpacing: 0.4,
            ),
          ),
          const SizedBox(height: 8),
          Text(
            '${ad.imageWidth} × ${ad.imageHeight} px • Shown after ${ad.insertAfterPosition} posts',
            textAlign: TextAlign.center,
            style: const TextStyle(color: Colors.white70, fontSize: 12.5),
          ),
        ],
      ),
    );
  }
}

class _MiniActionButton extends StatelessWidget {
  final IconData icon;
  final String label;
  final Color color;
  final VoidCallback onTap;

  const _MiniActionButton({
    required this.icon,
    required this.label,
    required this.color,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(16),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 3),
        child: Row(
          children: [
            Icon(icon, size: 18, color: color),
            const SizedBox(width: 4),
            Text(
              label,
              style: TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600, color: color),
            ),
          ],
        ),
      ),
    );
  }
}

class _FeedBottomBar extends StatelessWidget {
  final ShortNewsStrings strings;
  final bool isDark;
  final int unreadCount;
  final VoidCallback onMenu;
  final VoidCallback onJobs;
  final VoidCallback onPost;
  final VoidCallback onUnread;
  final VoidCallback onReload;

  const _FeedBottomBar({
    required this.strings,
    this.isDark = false,
    required this.unreadCount,
    required this.onMenu,
    required this.onJobs,
    required this.onPost,
    required this.onUnread,
    required this.onReload,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 58,
      decoration: BoxDecoration(
        color: isDark ? const Color(0xFF1A1D24) : Colors.white,
        border: Border(
          top: BorderSide(
            color: isDark ? const Color(0xFF2E333E) : const Color(0xFFE0E0E0),
          ),
        ),
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceAround,
        children: [
          _BottomBarItem(
            icon: Icons.menu_rounded,
            label: strings.menu,
            showRedDot: true,
            onTap: onMenu,
          ),
          _BottomBarItem(
            icon: Icons.work_outline_rounded,
            label: strings.jobs,
            onTap: onJobs,
          ),
          _BottomBarItem(
            icon: Icons.add_box_outlined,
            label: strings.post,
            onTap: onPost,
          ),
          _BottomBarItem(
            icon: Icons.visibility_off_outlined,
            label: strings.unread,
            badgeCount: unreadCount,
            onTap: onUnread,
          ),
          _BottomBarItem(
            icon: Icons.refresh_rounded,
            label: strings.reload,
            onTap: onReload,
          ),
        ],
      ),
    );
  }
}

class _BottomBarItem extends StatelessWidget {
  final IconData icon;
  final String label;
  final int? badgeCount;
  final bool showRedDot;
  final VoidCallback onTap;

  const _BottomBarItem({
    required this.icon,
    required this.label,
    this.badgeCount,
    this.showRedDot = false,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(10),
      child: SizedBox(
        width: 64,
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Stack(
              clipBehavior: Clip.none,
              children: [
                Icon(icon, size: 23, color: const Color(0xFF424242)),
                if (showRedDot)
                  Positioned(
                    right: -12,
                    top: -4,
                    child: Container(
                      width: 10,
                      height: 10,
                      decoration: const BoxDecoration(
                        color: Color(0xFFF4A3A3),
                        shape: BoxShape.circle,
                      ),
                    ),
                  ),
                if (badgeCount != null && badgeCount! > 0)
                  Positioned(
                    right: -10,
                    top: -6,
                    child: Container(
                      padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1.5),
                      decoration: BoxDecoration(
                        color: const Color(0xFF1976D2),
                        borderRadius: BorderRadius.circular(10),
                      ),
                      child: Text(
                        '$badgeCount',
                        style: const TextStyle(
                          color: Colors.white,
                          fontSize: 9.5,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 2),
            Text(
              label,
              style: const TextStyle(
                fontSize: 11.5,
                color: Color(0xFF555555),
                fontWeight: FontWeight.w500,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Screenshot 2: Golden-amber circular spotlight coachmark around the center "+ Post" button.
class _ReporterSpotlightOverlay extends StatelessWidget {
  final ShortNewsStrings strings;
  final VoidCallback onDismiss;
  final VoidCallback onPostTap;

  const _ReporterSpotlightOverlay({
    required this.strings,
    required this.onDismiss,
    required this.onPostTap,
  });

  @override
  Widget build(BuildContext context) {
    final size = MediaQuery.of(context).size;
    final diameter = size.width * 1.48;

    return Positioned.fill(
      child: GestureDetector(
        onTap: onDismiss,
        child: Container(
          color: Colors.white.withValues(alpha: 0.25),
          child: Stack(
            children: [
              Positioned(
                bottom: -diameter * 0.42,
                left: (size.width - diameter) / 2,
                child: Container(
                  width: diameter,
                  height: diameter,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: const Color(0xFFF5A623).withValues(alpha: 0.90),
                  ),
                ),
              ),
              Positioned(
                bottom: 118,
                left: 34,
                right: 34,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      strings.spotlightTitle,
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 20,
                        fontWeight: FontWeight.w800,
                        height: 1.35,
                      ),
                    ),
                    const SizedBox(height: 12),
                    Text(
                      strings.spotlightBody,
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 15,
                        height: 1.5,
                        fontWeight: FontWeight.w500,
                      ),
                    ),
                  ],
                ),
              ),
              Positioned(
                bottom: 18,
                left: (size.width - 78) / 2,
                child: GestureDetector(
                  onTap: onPostTap,
                  child: Container(
                    width: 78,
                    height: 78,
                    decoration: BoxDecoration(
                      color: Colors.white,
                      shape: BoxShape.circle,
                      boxShadow: [
                        BoxShadow(
                          color: Colors.black.withValues(alpha: 0.16),
                          blurRadius: 14,
                          offset: const Offset(0, 4),
                        ),
                      ],
                    ),
                    child: const Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Icon(Icons.add_box_outlined, size: 24, color: Color(0xFF424242)),
                        SizedBox(height: 2),
                        Text(
                          'Post',
                          style: TextStyle(
                            fontSize: 12,
                            color: Color(0xFF424242),
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

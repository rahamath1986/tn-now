import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../data/short_news_actions_service.dart';
import '../data/short_news_strings.dart';
import 'short_news_comments_screen.dart';
import 'short_news_provider.dart';

/// Full-page Settings screen matching the uploaded Settings screenshot:
/// - App Version label
/// - Soft yellow "Missing notifications? Click here" troubleshooting banner
/// - 4-column icon toggle strip (Notifications, Autoplay, Night Mode, Local News)
/// - Parental control card (real abusive/flagged comment blocking)
/// - 2-column action pills: Bookmark + sync refresh, and Clear Cache
/// - Contact Us section with 5 real full-page screens:
///   About Us, Contact Us, Feedback form, Terms & Conditions, Privacy Policy
class ShortNewsSettingsScreen extends ConsumerStatefulWidget {
  const ShortNewsSettingsScreen({super.key});

  @override
  ConsumerState<ShortNewsSettingsScreen> createState() =>
      _ShortNewsSettingsScreenState();
}

class _ShortNewsSettingsScreenState
    extends ConsumerState<ShortNewsSettingsScreen> {
  bool _syncingBookmarks = false;

  Future<void> _handleBookmarkSync() async {
    if (_syncingBookmarks) return;
    setState(() => _syncingBookmarks = true);
    await Future<void>.delayed(const Duration(milliseconds: 220));
    if (!mounted) return;
    ref.read(shortNewsProvider.notifier).syncBookmarks();
    setState(() => _syncingBookmarks = false);
  }

  Future<void> _handleClearCache(ShortNewsState state) async {
    final isDark = state.nightModeEnabled;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dCtx) => AlertDialog(
        backgroundColor: isDark ? const Color(0xFF1F222A) : Colors.white,
        title: Text(
          'Clear Cache Memory?',
          style: TextStyle(
            color: isDark ? Colors.white : const Color(0xFF111111),
            fontWeight: FontWeight.w800,
          ),
        ),
        content: Text(
          'This will free ${state.formattedCacheSize} of cached news cards and temporary downloads. Bookmarks stay safe.',
          style: TextStyle(
            color: isDark ? Colors.white70 : const Color(0xFF424242),
            height: 1.45,
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dCtx).pop(false),
            child: const Text('Cancel'),
          ),
          ElevatedButton(
            onPressed: () => Navigator.of(dCtx).pop(true),
            style: ElevatedButton.styleFrom(
              backgroundColor: const Color(0xFF1E88E5),
              foregroundColor: Colors.white,
            ),
            child: const Text('Clear Cache'),
          ),
        ],
      ),
    );
    if (confirmed == true && mounted) {
      ref.read(shortNewsProvider.notifier).clearCache();
    }
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(shortNewsProvider);
    final notifier = ref.read(shortNewsProvider.notifier);
    final isTa = state.language == 'ta';
    final isDark = state.nightModeEnabled;

    final bgColor = isDark ? const Color(0xFF121418) : Colors.white;
    final cardColor = isDark ? const Color(0xFF1C1F26) : Colors.white;
    final borderColor = isDark ? const Color(0xFF2E333E) : const Color(0xFFE6E9EE);
    final titleColor = isDark ? Colors.white : const Color(0xFF111111);
    final subColor = isDark ? const Color(0xFFB0B7C3) : const Color(0xFF616161);
    final sectionTitleColor = isDark ? Colors.white : const Color(0xFF0A0A0A);

    final settingsTitle = isTa ? 'செட்டிங்ஸ்' : ShortNewsStrings.of(state.language).settings;
    final notifLabel = isTa ? 'அறிவிப்புகள்' : ShortNewsStrings.of(state.language).notifications;
    final autoplayLabel = isTa ? 'ஆட்டோபிளே' : 'Autoplay';
    final nightLabel = isTa ? 'நைட் மோட்' : 'Night Mode';
    final localLabel = isTa ? 'உள்ளூர் செய்தி' : 'Local News';
    final bookmarkLabel = isTa ? 'புக்மார்க்' : 'Bookmarks';
    final cacheLabel = isTa ? 'கேசே மெமரி' : 'Clear Cache';
    final contactHeader = isTa ? 'காண்டாக்ட் அஸ்' : 'Contact Us';

    return Scaffold(
      backgroundColor: bgColor,
      appBar: AppBar(
        backgroundColor: bgColor,
        elevation: 0,
        surfaceTintColor: bgColor,
        leading: IconButton(
          icon: Icon(Icons.arrow_back, color: titleColor),
          onPressed: () => Navigator.of(context).pop(),
        ),
      ),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(20, 4, 20, 32),
          children: [
            // Title + App Version
            Row(
              crossAxisAlignment: CrossAxisAlignment.baseline,
              textBaseline: TextBaseline.alphabetic,
              children: [
                Expanded(
                  child: Text(
                    settingsTitle,
                    style: TextStyle(
                      fontSize: 28,
                      fontWeight: FontWeight.w800,
                      color: titleColor,
                    ),
                  ),
                ),
                Text(
                  'App Version 1.0.0',
                  style: TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w500,
                    color: titleColor,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 18),

            // Soft Yellow Notification Troubleshooting Banner
            InkWell(
              key: const Key('settings_missing_notifications'),
              onTap: () {
                Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => const _NotificationHelpPage(),
                  ),
                );
              },
              borderRadius: BorderRadius.circular(10),
              child: Container(
                padding: const EdgeInsets.all(14),
                decoration: BoxDecoration(
                  color: isDark ? const Color(0xFF332D1B) : const Color(0xFFFCF8CE),
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(
                    color: isDark ? const Color(0xFF5D5029) : const Color(0xFFF0E6A8),
                  ),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Padding(
                      padding: const EdgeInsets.only(top: 2),
                      child: Icon(
                        Icons.notifications_none_rounded,
                        size: 20,
                        color: isDark ? const Color(0xFFFFD54F) : const Color(0xFF333333),
                      ),
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text.rich(
                            TextSpan(
                              style: TextStyle(
                                fontSize: 14,
                                fontWeight: FontWeight.w700,
                                color: isDark ? Colors.white : const Color(0xFF1A1A1A),
                              ),
                              children: const [
                                TextSpan(text: 'Missing notifications? '),
                                TextSpan(
                                  text: 'Click here',
                                  style: TextStyle(
                                    color: Color(0xFF1E88E5),
                                    decoration: TextDecoration.underline,
                                  ),
                                ),
                              ],
                            ),
                          ),
                          const SizedBox(height: 5),
                          Text(
                            'If you think you are missing any notification please go through these steps so that you can get all the notifications instantly from our app. Know More',
                            style: TextStyle(
                              fontSize: 12.5,
                              height: 1.4,
                              color: isDark ? Colors.white70 : const Color(0xFF333333),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),

            const SizedBox(height: 24),

            // 4-Column Quick Toggle Strip
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _QuickToggleTile(
                  key: const Key('toggle_notifications'),
                  icon: Icons.notifications_active_outlined,
                  iconColor: const Color(0xFFEC407A),
                  label: notifLabel,
                  value: state.notificationsEnabled,
                  isDark: isDark,
                  onChanged: (v) => notifier.setNotifications(v),
                ),
                _QuickToggleTile(
                  key: const Key('toggle_autoplay'),
                  icon: Icons.play_circle_outline_rounded,
                  iconColor: const Color(0xFF9E9E9E),
                  label: autoplayLabel,
                  value: state.autoplayEnabled,
                  isDark: isDark,
                  onChanged: (v) => notifier.setAutoplay(v),
                ),
                _QuickToggleTile(
                  key: const Key('toggle_night_mode'),
                  icon: Icons.dark_mode_outlined,
                  iconColor: const Color(0xFF8D99AE),
                  label: nightLabel,
                  value: state.nightModeEnabled,
                  isDark: isDark,
                  onChanged: (v) => notifier.setNightMode(v),
                ),
                _QuickToggleTile(
                  key: const Key('toggle_local_news'),
                  icon: Icons.location_on_outlined,
                  iconColor: const Color(0xFF1E88E5),
                  label: localLabel,
                  value: state.prioritizeLocalNews,
                  isDark: isDark,
                  onChanged: (v) => notifier.setLocalNewsPreference(v),
                ),
              ],
            ),

            const SizedBox(height: 20),

            // Parental Control Card
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 14),
              decoration: BoxDecoration(
                color: cardColor,
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: borderColor),
              ),
              child: Row(
                children: [
                  Container(
                    width: 44,
                    height: 44,
                    decoration: BoxDecoration(
                      color: const Color(0xFF64B5F6).withValues(alpha: 0.14),
                      shape: BoxShape.circle,
                    ),
                    child: const Icon(
                      Icons.child_care_rounded,
                      color: Color(0xFF1E88E5),
                      size: 26,
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Parental control',
                          style: TextStyle(
                            fontSize: 15.5,
                            fontWeight: FontWeight.w700,
                            color: titleColor,
                          ),
                        ),
                        const SizedBox(height: 3),
                        Text(
                          'Enabling these parental controls will completely block abusive comments from your view.',
                          style: TextStyle(
                            fontSize: 12.2,
                            color: subColor,
                            height: 1.35,
                          ),
                        ),
                      ],
                    ),
                  ),
                  Switch(
                    key: const Key('toggle_parental_control'),
                    value: state.parentalControlEnabled,
                    activeThumbColor: const Color(0xFF1E88E5),
                    onChanged: (v) => notifier.setParentalControl(v),
                  ),
                ],
              ),
            ),

            const SizedBox(height: 16),

            // 2-Column Action Pills: Bookmark + Sync, Clear Cache
            Row(
              children: [
                Expanded(
                  child: Material(
                    color: cardColor,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(10),
                      side: BorderSide(color: borderColor),
                    ),
                    clipBehavior: Clip.antiAlias,
                    child: InkWell(
                      key: const Key('settings_bookmarks_btn'),
                      onTap: () {
                        Navigator.of(context).push(
                          MaterialPageRoute(builder: (_) => const _BookmarksPage()),
                        );
                      },
                      child: Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                        child: Row(
                          children: [
                            const Icon(
                              Icons.bookmark_border_rounded,
                              color: Color(0xFFF5A623),
                              size: 22,
                            ),
                            const SizedBox(width: 8),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    bookmarkLabel,
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                    style: TextStyle(
                                      fontSize: 14.5,
                                      fontWeight: FontWeight.w700,
                                      color: titleColor,
                                    ),
                                  ),
                                  if (state.lastBookmarkSyncLabel != null)
                                    Text(
                                      state.lastBookmarkSyncLabel!,
                                      maxLines: 1,
                                      overflow: TextOverflow.ellipsis,
                                      style: TextStyle(fontSize: 10.5, color: subColor),
                                    ),
                                ],
                              ),
                            ),
                            InkWell(
                              key: const Key('settings_bookmark_sync_btn'),
                              onTap: _handleBookmarkSync,
                              borderRadius: BorderRadius.circular(16),
                              child: Padding(
                                padding: const EdgeInsets.all(4),
                                child: _syncingBookmarks
                                    ? const SizedBox(
                                        width: 18,
                                        height: 18,
                                        child: CircularProgressIndicator(strokeWidth: 2),
                                      )
                                    : Icon(Icons.sync_rounded, color: titleColor, size: 22),
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Material(
                    color: cardColor,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(10),
                      side: BorderSide(color: borderColor),
                    ),
                    clipBehavior: Clip.antiAlias,
                    child: InkWell(
                      key: const Key('settings_clear_cache_btn'),
                      onTap: () => _handleClearCache(state),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                        child: Row(
                          children: [
                            const Icon(
                              Icons.cleaning_services_outlined,
                              color: Color(0xFFEF5350),
                              size: 21,
                            ),
                            const SizedBox(width: 8),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    cacheLabel,
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                    style: TextStyle(
                                      fontSize: 14.5,
                                      fontWeight: FontWeight.w700,
                                      color: titleColor,
                                    ),
                                  ),
                                  Text(
                                    state.formattedCacheSize,
                                    style: TextStyle(fontSize: 11, color: subColor),
                                  ),
                                ],
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
              ],
            ),

            const SizedBox(height: 28),
            Text(
              contactHeader,
              style: TextStyle(
                fontSize: 19,
                fontWeight: FontWeight.w800,
                color: sectionTitleColor,
              ),
            ),
            const SizedBox(height: 10),

            _SettingsNavRow(
              icon: Icons.info_outline_rounded,
              label: isTa ? 'எங்களை பற்றி' : 'About Us',
              isDark: isDark,
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => const _AboutUsPage()),
              ),
            ),
            _SettingsNavRow(
              icon: Icons.phone_in_talk_outlined,
              label: isTa ? 'தொடர்புகொள்ள' : 'Contact Us',
              isDark: isDark,
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => const _ContactUsPage()),
              ),
            ),
            _SettingsNavRow(
              icon: Icons.star_border_rounded,
              label: isTa ? 'கருத்து' : 'Feedback',
              isDark: isDark,
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => const _FeedbackPage()),
              ),
            ),
            _SettingsNavRow(
              icon: Icons.shield_outlined,
              label: isTa ? 'விதிமுறைகள் & நிபந்தனைகள்' : 'Terms & Conditions',
              isDark: isDark,
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) => const _LegalDocumentPage(
                    title: 'Terms & Conditions',
                    sections: _termsSections,
                  ),
                ),
              ),
            ),
            _SettingsNavRow(
              icon: Icons.description_outlined,
              label: isTa ? 'தனியுரிமை கொள்கை' : 'Privacy Policy',
              isDark: isDark,
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) => const _LegalDocumentPage(
                    title: 'Privacy Policy',
                    sections: _privacySections,
                  ),
                ),
              ),
            ),
            _SettingsNavRow(
              icon: Icons.campaign_outlined,
              label: ShortNewsStrings.of(state.language).reporterSpotlight,
              isDark: isDark,
              onTap: () {
                notifier.setReporterSpotlight(true);
                Navigator.of(context).popUntil((r) => r.isFirst);
              },
            ),
            if (state.userEmail != null)
              _SettingsNavRow(
                icon: Icons.logout,
                label: ShortNewsStrings.of(state.language).signOut,
                isDark: isDark,
                iconColor: Colors.redAccent,
                textColor: Colors.redAccent,
                onTap: () {
                  notifier.signOutDemo();
                  Navigator.of(context).pop();
                },
              ),
          ],
        ),
      ),
    );
  }
}

class _QuickToggleTile extends StatelessWidget {
  final IconData icon;
  final Color iconColor;
  final String label;
  final bool value;
  final bool isDark;
  final ValueChanged<bool> onChanged;

  const _QuickToggleTile({
    super.key,
    required this.icon,
    required this.iconColor,
    required this.label,
    required this.value,
    required this.isDark,
    required this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    return Expanded(
      child: Column(
        children: [
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: value
                  ? iconColor.withValues(alpha: 0.14)
                  : (isDark ? const Color(0xFF232731) : const Color(0xFFF3F4F6)),
            ),
            child: Icon(
              icon,
              size: 23,
              color: value ? iconColor : const Color(0xFF9E9E9E),
            ),
          ),
          const SizedBox(height: 8),
          Text(
            label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            textAlign: TextAlign.center,
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: isDark ? Colors.white : const Color(0xFF212121),
            ),
          ),
          const SizedBox(height: 4),
          Transform.scale(
            scale: 0.85,
            child: Switch(
              value: value,
              activeThumbColor: const Color(0xFF1E88E5),
              onChanged: onChanged,
            ),
          ),
        ],
      ),
    );
  }
}

class _SettingsNavRow extends StatelessWidget {
  final IconData icon;
  final String label;
  final bool isDark;
  final Color? iconColor;
  final Color? textColor;
  final VoidCallback onTap;

  const _SettingsNavRow({
    required this.icon,
    required this.label,
    required this.isDark,
    this.iconColor,
    this.textColor,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(10),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 15, horizontal: 2),
        child: Row(
          children: [
            Icon(
              icon,
              size: 23,
              color: iconColor ?? (isDark ? Colors.white70 : const Color(0xFF757575)),
            ),
            const SizedBox(width: 18),
            Expanded(
              child: Text(
                label,
                style: TextStyle(
                  fontSize: 16.5,
                  fontWeight: FontWeight.w500,
                  color: textColor ?? (isDark ? Colors.white : const Color(0xFF424242)),
                ),
              ),
            ),
            Icon(
              Icons.chevron_right_rounded,
              color: isDark ? Colors.white54 : const Color(0xFF9E9E9E),
            ),
          ],
        ),
      ),
    );
  }
}

// ── Full-Page Sub-Screens for Every Settings Control ──

class _NotificationHelpPage extends ConsumerWidget {
  const _NotificationHelpPage();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(shortNewsProvider);
    final isDark = state.nightModeEnabled;

    return Scaffold(
      backgroundColor: isDark ? const Color(0xFF121418) : Colors.white,
      appBar: AppBar(
        backgroundColor: isDark ? const Color(0xFF121418) : Colors.white,
        elevation: 0.6,
        title: Text(
          'Notification Troubleshooting',
          style: TextStyle(
            fontWeight: FontWeight.w800,
            color: isDark ? Colors.white : const Color(0xFF111111),
          ),
        ),
        iconTheme: IconThemeData(color: isDark ? Colors.white : const Color(0xFF111111)),
      ),
      body: ListView(
        padding: const EdgeInsets.all(20),
        children: [
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(
              'Instant Breaking News Alerts',
              style: TextStyle(
                fontWeight: FontWeight.w700,
                color: isDark ? Colors.white : const Color(0xFF111111),
              ),
            ),
            subtitle: const Text('Keep enabled for local & district alerts'),
            value: state.notificationsEnabled,
            activeThumbColor: const Color(0xFF1E88E5),
            onChanged: (v) => ref.read(shortNewsProvider.notifier).setNotifications(v),
          ),
          const Divider(height: 24),
          const _CheckStep(
            step: '1',
            title: 'Allow Battery Unrestricted Mode',
            desc: 'Settings → Apps → TN24 → Battery → Unrestricted so alerts arrive on time.',
          ),
          const _CheckStep(
            step: '2',
            title: 'Enable Auto-Start Permission',
            desc: 'On MIUI / Vivo / Oppo / iQOO devices, enable Auto-start for TN24.',
          ),
          const _CheckStep(
            step: '3',
            title: 'Verify Channel Sound & Banner',
            desc: 'Allow Breaking News and Local Alerts channels to display banners.',
          ),
        ],
      ),
    );
  }
}

class _CheckStep extends StatelessWidget {
  final String step;
  final String title;
  final String desc;

  const _CheckStep({required this.step, required this.title, required this.desc});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          CircleAvatar(
            radius: 14,
            backgroundColor: const Color(0xFF1E88E5),
            child: Text(
              step,
              style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w700, fontSize: 13),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700)),
                const SizedBox(height: 4),
                Text(desc, style: const TextStyle(fontSize: 13.5, color: Color(0xFF757575), height: 1.4)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _BookmarksPage extends ConsumerWidget {
  const _BookmarksPage();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final bookmarks = state.bookmarkedArticles;

    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0.6,
        title: Text(
          '${s.savedStories} (${bookmarks.length})',
          style: const TextStyle(color: Color(0xFF111111), fontWeight: FontWeight.w800),
        ),
        iconTheme: const IconThemeData(color: Color(0xFF111111)),
      ),
      body: bookmarks.isEmpty
          ? Center(
              child: Padding(
                padding: const EdgeInsets.all(24),
                child: Text(
                  s.noBookmarks,
                  textAlign: TextAlign.center,
                  style: const TextStyle(color: Color(0xFF757575), fontSize: 15),
                ),
              ),
            )
          : ListView.separated(
              padding: const EdgeInsets.all(16),
              itemCount: bookmarks.length,
              separatorBuilder: (_, __) => const Divider(height: 1),
              itemBuilder: (_, index) {
                final b = bookmarks[index];
                return ListTile(
                  leading: const Icon(Icons.bookmark, color: Color(0xFF1E88E5)),
                  title: Text(
                    b.displayTitle(state.language),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(fontWeight: FontWeight.w700, color: Color(0xFF111111)),
                  ),
                  subtitle: Text('${b.location} • ${b.publishedAgo}'),
                  trailing: IconButton(
                    icon: const Icon(Icons.delete_outline, color: Color(0xFFE53935)),
                    onPressed: () =>
                        ref.read(shortNewsProvider.notifier).toggleBookmark(b.id),
                  ),
                  onTap: () => Navigator.of(context).push(
                    MaterialPageRoute(
                      builder: (_) => ShortNewsCommentsScreen(article: b),
                    ),
                  ),
                );
              },
            ),
    );
  }
}

class _AboutUsPage extends StatelessWidget {
  const _AboutUsPage();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0.6,
        title: const Text(
          'About Us',
          style: TextStyle(color: Color(0xFF111111), fontWeight: FontWeight.w800),
        ),
        iconTheme: const IconThemeData(color: Color(0xFF111111)),
      ),
      body: ListView(
        padding: const EdgeInsets.all(20),
        children: [
          Row(
            children: [
              ClipOval(
                child: Image.asset(
                  'assets/images/tn24_logo.png',
                  width: 58,
                  height: 58,
                  fit: BoxFit.cover,
                  errorBuilder: (_, __, ___) => const CircleAvatar(
                    radius: 29,
                    backgroundColor: Color(0xFF02071A),
                    child: Text('TN24', style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800)),
                  ),
                ),
              ),
              const SizedBox(width: 14),
              const Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'tn24news®',
                    style: TextStyle(
                      fontSize: 26,
                      fontWeight: FontWeight.w800,
                      color: Color(0xFF1A1A1A),
                    ),
                  ),
                  Text(
                    '#TamilNaduReadsTN24 • Version 1.0.0',
                    style: TextStyle(fontSize: 13, color: Color(0xFF757575)),
                  ),
                ],
              ),
            ],
          ),
          const SizedBox(height: 18),
          const Text(
            'TN24 is a fast, hyper-local short news platform delivering verified updates from all 38 districts of Tamil Nadu—across village, constituency, taluk, and district levels—in crisp 60-word cards.',
            style: TextStyle(fontSize: 15.5, color: Color(0xFF333333), height: 1.6),
          ),
          const SizedBox(height: 24),
          ElevatedButton.icon(
            onPressed: () => ShortNewsActionsService.launchExternalUrl(
              Uri.parse('https://www.tn24.in'),
            ),
            icon: const Icon(Icons.public_rounded),
            label: const Text('Visit www.tn24.in'),
            style: ElevatedButton.styleFrom(
              backgroundColor: const Color(0xFF1E88E5),
              foregroundColor: Colors.white,
              padding: const EdgeInsets.symmetric(vertical: 14),
            ),
          ),
        ],
      ),
    );
  }
}

class _ContactUsPage extends StatefulWidget {
  const _ContactUsPage();

  @override
  State<_ContactUsPage> createState() => _ContactUsPageState();
}

class _ContactUsPageState extends State<_ContactUsPage> {
  bool _copied = false;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0.6,
        title: const Text(
          'Contact Us',
          style: TextStyle(color: Color(0xFF111111), fontWeight: FontWeight.w800),
        ),
        iconTheme: const IconThemeData(color: Color(0xFF111111)),
      ),
      body: ListView(
        padding: const EdgeInsets.all(20),
        children: [
          ListTile(
            leading: const Icon(Icons.email_outlined, color: Color(0xFF1E88E5)),
            title: const Text('Editorial Desk', style: TextStyle(fontWeight: FontWeight.w700)),
            subtitle: const Text('tn24now@gmail.com'),
            trailing: TextButton(
              onPressed: () async {
                final ok = await ShortNewsActionsService.copyToClipboard('tn24now@gmail.com');
                if (mounted) setState(() => _copied = ok);
              },
              child: Text(_copied ? 'Copied!' : 'Copy'),
            ),
            onTap: () => ShortNewsActionsService.shareByEmail(
              subject: 'TN24 News Inquiry',
              body: '',
            ),
          ),
          const Divider(),
          ListTile(
            leading: const Icon(Icons.public_rounded, color: Color(0xFF2E7D32)),
            title: const Text('Website', style: TextStyle(fontWeight: FontWeight.w700)),
            subtitle: const Text('https://www.tn24.in'),
            onTap: () => ShortNewsActionsService.launchExternalUrl(
              Uri.parse('https://www.tn24.in'),
            ),
          ),
          const Divider(),
          ListTile(
            leading: const Icon(Icons.gavel_outlined, color: Color(0xFFF5A623)),
            title: const Text('Grievance Redressal', style: TextStyle(fontWeight: FontWeight.w700)),
            subtitle: const Text('File a formal editorial or accuracy complaint'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push('/grievance'),
          ),
        ],
      ),
    );
  }
}

class _FeedbackPage extends ConsumerStatefulWidget {
  const _FeedbackPage();

  @override
  ConsumerState<_FeedbackPage> createState() => _FeedbackPageState();
}

class _FeedbackPageState extends ConsumerState<_FeedbackPage> {
  final TextEditingController _msgCtrl = TextEditingController();
  int _rating = 5;
  String _topic = 'Content';
  bool _submitted = false;

  static const _topics = ['Content', 'Speed', 'Design', 'Bug', 'Feature'];

  @override
  void dispose() {
    _msgCtrl.dispose();
    super.dispose();
  }

  void _submit() {
    if (_msgCtrl.text.trim().isEmpty) return;
    ref.read(shortNewsProvider.notifier).submitFeedback(
          rating: _rating,
          topic: _topic,
          message: _msgCtrl.text,
        );
    _msgCtrl.clear();
    setState(() => _submitted = true);
  }

  @override
  Widget build(BuildContext context) {
    final entries = ref.watch(shortNewsProvider).feedbackEntries;

    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0.6,
        title: const Text(
          'Feedback',
          style: TextStyle(color: Color(0xFF111111), fontWeight: FontWeight.w800),
        ),
        iconTheme: const IconThemeData(color: Color(0xFF111111)),
      ),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.all(20),
          children: [
            const Text(
              'Rate your TN24 experience',
              style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700, color: Color(0xFF1A1A1A)),
            ),
            const SizedBox(height: 10),
            Row(
              children: List.generate(5, (i) {
                final star = i + 1;
                return IconButton(
                  icon: Icon(
                    star <= _rating ? Icons.star_rounded : Icons.star_border_rounded,
                    size: 34,
                    color: const Color(0xFFFFB300),
                  ),
                  onPressed: () => setState(() => _rating = star),
                );
              }),
            ),
            const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: _topics.map((t) {
                final selected = _topic == t;
                return ChoiceChip(
                  label: Text(t),
                  selected: selected,
                  backgroundColor: const Color(0xFFF3F5F8),
                  selectedColor: const Color(0xFF1E88E5),
                  checkmarkColor: Colors.white,
                  side: BorderSide(
                    color: selected
                        ? const Color(0xFF1E88E5)
                        : const Color(0xFFD5DCE4),
                  ),
                  labelStyle: TextStyle(
                    color: selected ? Colors.white : const Color(0xFF212121),
                    fontWeight: selected ? FontWeight.w700 : FontWeight.w600,
                  ),
                  onSelected: (_) => setState(() => _topic = t),
                );
              }).toList(),
            ),
            const SizedBox(height: 16),
            TextField(
              controller: _msgCtrl,
              maxLines: 5,
              style: const TextStyle(color: Color(0xFF1A1A1A)),
              decoration: InputDecoration(
                hintText: 'Share your suggestion or report an issue...',
                filled: true,
                fillColor: const Color(0xFFF5F7FA),
                border: OutlineInputBorder(borderRadius: BorderRadius.circular(10)),
              ),
            ),
            const SizedBox(height: 16),
            ElevatedButton(
              key: const Key('submit_feedback_btn'),
              onPressed: _submit,
              style: ElevatedButton.styleFrom(
                backgroundColor: const Color(0xFF1E88E5),
                foregroundColor: Colors.white,
                padding: const EdgeInsets.symmetric(vertical: 14),
              ),
              child: const Text(
                'Submit Feedback',
                style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
              ),
            ),
            if (_submitted) ...[
              const SizedBox(height: 14),
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: const Color(0xFFE8F5E9),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: const Text(
                  'Thank you! Your feedback has been recorded.',
                  style: TextStyle(color: Color(0xFF1B5E20), fontWeight: FontWeight.w700),
                ),
              ),
            ],
            if (entries.isNotEmpty) ...[
              const SizedBox(height: 24),
              const Text(
                'Recent Feedback',
                style: TextStyle(fontSize: 15, fontWeight: FontWeight.w800, color: Color(0xFF111111)),
              ),
              const SizedBox(height: 8),
              ...entries.map(
                (e) => ListTile(
                  contentPadding: EdgeInsets.zero,
                  leading: CircleAvatar(
                    backgroundColor: const Color(0xFF1E88E5).withValues(alpha: 0.14),
                    child: Text(
                      '${e.rating}★',
                      style: const TextStyle(color: Color(0xFF1565C0), fontSize: 12, fontWeight: FontWeight.w700),
                    ),
                  ),
                  title: Text(e.topic, style: const TextStyle(fontWeight: FontWeight.w700)),
                  subtitle: Text(e.message),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _LegalDocumentPage extends StatelessWidget {
  final String title;
  final List<List<String>> sections;

  const _LegalDocumentPage({required this.title, required this.sections});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0.6,
        title: Text(
          title,
          style: const TextStyle(color: Color(0xFF111111), fontWeight: FontWeight.w800),
        ),
        iconTheme: const IconThemeData(color: Color(0xFF111111)),
      ),
      body: ListView.builder(
        padding: const EdgeInsets.all(20),
        itemCount: sections.length,
        itemBuilder: (_, index) {
          final pair = sections[index];
          return Padding(
            padding: const EdgeInsets.only(bottom: 18),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  pair[0],
                  style: const TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w800,
                    color: Color(0xFF111111),
                  ),
                ),
                const SizedBox(height: 6),
                Text(
                  pair[1],
                  style: const TextStyle(
                    fontSize: 14.5,
                    color: Color(0xFF424242),
                    height: 1.55,
                  ),
                ),
              ],
            ),
          );
        },
      ),
    );
  }
}

const List<List<String>> _termsSections = [
  [
    '1. Acceptable Use',
    'Readers agree to use TN24 Short News lawfully and refrain from submitting misleading, defamatory, or abusive reports or comments.',
  ],
  [
    '2. Community Reporting',
    'User-submitted news items undergo verification before appearing in public district feeds.',
  ],
  [
    '3. Moderation & Parental Controls',
    'Abusive or flagged comments may be hidden automatically when Parental Control is enabled or removed by moderators.',
  ],
];

const List<List<String>> _privacySections = [
  [
    '1. Location Preferences',
    'Selected district, locality, and PIN preferences are used solely to prioritize relevant local news.',
  ],
  [
    '2. Offline Storage & Cache',
    'Bookmarks and saved news cards remain under your control and can be removed anytime via Clear Cache.',
  ],
  [
    '3. Account & Demo Data',
    'In this demo build, settings, feedback, and sample accounts are stored in memory and never transmitted to third parties.',
  ],
];

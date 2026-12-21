import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/device_accounts_service.dart';
import '../data/short_news_demo_data.dart';
import '../data/short_news_strings.dart';
import 'short_news_provider.dart';
import 'short_news_language_screen.dart';
import 'short_news_location_screen.dart';
import 'short_news_search_screen.dart';
import 'short_news_settings_screen.dart';
import 'short_news_videos_screen.dart';
import 'widgets/share_bottom_sheet.dart';
import 'widgets/terms_and_account_dialogs.dart';

/// Screenshot 5: Menu / Profile, Language, Location, Categories & Quick Actions Hub.
class ShortNewsMenuScreen extends ConsumerWidget {
  const ShortNewsMenuScreen({super.key});

  Future<void> _showDemoSignInDialog(BuildContext context, WidgetRef ref) async {
    final notifier = ref.read(shortNewsProvider.notifier);
    final currentState = ref.read(shortNewsProvider);

    if (!currentState.termsAccepted) {
      final accepted = await showTermsAndConditionsSheet(context);
      if (!accepted || !context.mounted) return;
      notifier.acceptTerms();
    }

    // On Android, this opens the native system AccountManager picker showing
    // ALL email accounts configured on the device.
    final deviceResult = await DeviceAccountsService.pickOrListDeviceAccounts();
    if (!context.mounted) return;

    if (deviceResult.pickedEmail != null && deviceResult.pickedEmail!.isNotEmpty) {
      notifier.signInDemo(deviceResult.pickedEmail!);
      return;
    }

    final email = await showChooseAccountDialog(
      context,
      demoAccounts: deviceResult.deviceEmails.isNotEmpty
          ? deviceResult.deviceEmails
          : const ['reader@tn24.in', 'arun.kumar@example.com', 'tamil.news@tn24.in'],
      currentEmail: ref.read(shortNewsProvider).userEmail,
      helperNote: deviceResult.supportedOnPlatform
          ? (deviceResult.deviceEmails.isEmpty
              ? 'No email accounts were returned by this device. Tap Add account to enter yours.'
              : null)
          : 'Web/iOS restricts reading device emails directly. Select a demo account or tap Add account.',
    );
    if (email != null && email.trim().isNotEmpty) {
      notifier.signInDemo(email);
    }
  }

  void _showSettingsSheet(BuildContext context, WidgetRef ref) {
    Navigator.of(context).push<void>(
      MaterialPageRoute(
        builder: (_) => const ShortNewsSettingsScreen(),
      ),
    );
  }

  void _showBookmarksSheet(BuildContext context, WidgetRef ref) {
    final state = ref.read(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final bookmarks = state.bookmarkedArticles;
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
            title: Text(
              '${s.savedStories} (${bookmarks.length})',
              style: const TextStyle(
                fontSize: 18,
                fontWeight: FontWeight.w800,
                color: Color(0xFF111111),
              ),
            ),
          ),
          body: SafeArea(
            child: bookmarks.isEmpty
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
                        contentPadding: const EdgeInsets.symmetric(vertical: 6),
                        leading: const Icon(Icons.bookmark, color: Color(0xFF1E88E5)),
                        title: Text(
                          b.displayTitle(state.language),
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(
                            fontWeight: FontWeight.w600,
                            color: Color(0xFF111111),
                          ),
                        ),
                        subtitle: Text(b.publishedAgo),
                      );
                    },
                  ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final notifier = ref.read(shortNewsProvider.notifier);
    final isDark = state.nightModeEnabled;

    return Scaffold(
      backgroundColor: isDark ? const Color(0xFF121418) : Colors.white,
      appBar: AppBar(
        backgroundColor: isDark ? const Color(0xFF121418) : Colors.white,
        elevation: 0.6,
        surfaceTintColor: isDark ? const Color(0xFF121418) : Colors.white,
        automaticallyImplyLeading: false,
        title: Row(
          children: [
            IconButton(
              icon: const Icon(Icons.settings_outlined, color: Color(0xFF757575), size: 25),
              onPressed: () => _showSettingsSheet(context, ref),
            ),
            IconButton(
              icon: const Icon(Icons.search_rounded, color: Color(0xFF757575), size: 26),
              onPressed: () {
                Navigator.of(context).push(
                  MaterialPageRoute(builder: (_) => const ShortNewsSearchScreen()),
                );
              },
            ),
            const Spacer(),
            InkWell(
              onTap: () => Navigator.of(context).pop(),
              borderRadius: BorderRadius.circular(18),
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 6),
                child: Row(
                  children: [
                    Text(
                      s.newsTab,
                      style: const TextStyle(
                        color: Color(0xFF1E88E5),
                        fontSize: 18,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                    const SizedBox(width: 2),
                    const Icon(Icons.chevron_right_rounded, color: Color(0xFF1E88E5), size: 24),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
      body: ListView(
        children: [
          // Guest / Profile header row
          InkWell(
            onTap: () => _showDemoSignInDialog(context, ref),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(18, 18, 18, 16),
              child: Row(
                children: [
                  Container(
                    width: 48,
                    height: 48,
                    decoration: const BoxDecoration(
                      color: Color(0xFF8E8E8E),
                      shape: BoxShape.circle,
                    ),
                    child: const Icon(Icons.person_outline, color: Colors.white, size: 30),
                  ),
                  const SizedBox(width: 14),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          state.userEmail != null
                              ? state.userEmail!.split('@').first
                              : s.guest,
                          style: const TextStyle(
                            fontSize: 20,
                            fontWeight: FontWeight.w800,
                            color: Color(0xFF111111),
                          ),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          state.userEmail ?? s.selectEmailHint,
                          style: const TextStyle(
                            fontSize: 13.5,
                            color: Color(0xFF1E88E5),
                            fontWeight: FontWeight.w500,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
          const Divider(height: 1, color: Color(0xFFF0F0F0)),

          // Language selector row
          _MenuSelectorRow(
            icon: Icons.public_rounded,
            iconColor: const Color(0xFF5C6BC0),
            label: s.languageSelection,
            valuePrimary: state.preferredLanguageNative,
            valueSecondary: state.preferredLanguageEnglish,
            onTap: () {
              Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) => const ShortNewsLanguageScreen(),
                ),
              );
            },
          ),
          const Divider(height: 1, color: Color(0xFFF0F0F0)),

          // Location selector row
          _MenuSelectorRow(
            icon: Icons.location_on_outlined,
            iconColor: const Color(0xFFF9A825),
            label: s.yourLocation,
            valuePrimary:
                '${s.locationLabel(state.selectedLocation.name, state.selectedLocation.tamilName)} (${s.change})',
            valueSecondary: '',
            onTap: () {
              Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => const ShortNewsLocationScreen()),
              );
            },
          ),
          const Divider(height: 1, color: Color(0xFFF0F0F0)),

          // Categories horizontal strip
          Padding(
            padding: const EdgeInsets.fromLTRB(18, 22, 18, 12),
            child: Text(
              s.categories,
              style: const TextStyle(
                fontSize: 19,
                fontWeight: FontWeight.w800,
                color: Color(0xFF111111),
              ),
            ),
          ),
          SizedBox(
            height: 112,
            child: ListView.builder(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 12),
              itemCount: ShortNewsDemoData.categories.length,
              itemBuilder: (context, index) {
                final cat = ShortNewsDemoData.categories[index];
                final active = state.selectedCategoryId == cat.id;
                return InkWell(
                  onTap: () {
                    notifier.selectCategory(cat.id);
                    Navigator.of(context).pop();
                  },
                  borderRadius: BorderRadius.circular(14),
                  child: SizedBox(
                    width: 86,
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Container(
                          width: 56,
                          height: 56,
                          decoration: BoxDecoration(
                            shape: BoxShape.circle,
                            color: active
                                ? const Color(0xFF2196F3)
                                : cat.color.withValues(alpha: 0.12),
                          ),
                          child: Icon(
                            cat.icon,
                            size: 27,
                            color: active ? Colors.white : cat.color,
                          ),
                        ),
                        const SizedBox(height: 8),
                        Text(
                          cat.displayLabel(state.language),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          textAlign: TextAlign.center,
                          style: TextStyle(
                            fontSize: 12.5,
                            fontWeight: FontWeight.w700,
                            color: active
                                ? const Color(0xFF1E88E5)
                                : const Color(0xFF555555),
                          ),
                        ),
                      ],
                    ),
                  ),
                );
              },
            ),
          ),

          const SizedBox(height: 8),
          // Action rows (Screenshot 5)
          _MenuActionRow(
            icon: Icons.campaign_outlined,
            iconColor: const Color(0xFF1E88E5),
            label: s.referLabel,
            trailingWidget: Container(
              padding: const EdgeInsets.only(bottom: 2),
              decoration: const BoxDecoration(
                border: Border(
                  bottom: BorderSide(color: Color(0xFF757575), width: 1.2),
                ),
              ),
              child: Text(
                s.referNow,
                style: const TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w800,
                  color: Color(0xFF212121),
                  letterSpacing: 0.5,
                ),
              ),
            ),
            onTap: () {
              showTn24ShareSheet(
                context: context,
                title: 'Join me on TN24 Short News!',
                summary:
                    'Use invite code TN24NEWS to read fast hyper-local Tamil Nadu news in 60 words.',
                url: 'https://www.tn24.in/?ref=TN24NEWS',
                badgeLabel: 'INVITE CODE: TN24NEWS',
              );
            },
          ),
          _MenuActionRow(
            icon: Icons.menu_book_outlined,
            iconColor: const Color(0xFFF5A623),
            label: s.digitalMagazine,
            onTap: () {
              _showBookmarksSheet(context, ref);
            },
          ),
          _MenuActionRow(
            icon: Icons.videocam_outlined,
            iconColor: const Color(0xFFE53935),
            label: s.video,
            onTap: () {
              Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => const ShortNewsVideosScreen()),
              );
            },
          ),
          _MenuActionRow(
            icon: Icons.whatshot_outlined,
            iconColor: const Color(0xFF8D6E63),
            label: s.viralTab,
            onTap: () {
              notifier.selectTab(ShortFeedTab.viral);
              Navigator.of(context).pop();
            },
          ),
          _MenuActionRow(
            icon: Icons.mark_email_read_outlined,
            iconColor: const Color(0xFF43A047),
            label: s.contactUs,
            onTap: () {
              showDialog<void>(
                context: context,
                builder: (ctx) => AlertDialog(
                  backgroundColor: Colors.white,
                  title: const Text(
                    'TN24 News Desk',
                    style: TextStyle(color: Color(0xFF111111), fontWeight: FontWeight.w800),
                  ),
                  content: const Text(
                    'Email: tn24now@gmail.com\nWeb: www.tn24.in\nTamil Nadu, India',
                    style: TextStyle(color: Color(0xFF424242), height: 1.6),
                  ),
                  actions: [
                    TextButton(
                      onPressed: () => Navigator.of(ctx).pop(),
                      child: const Text('OK'),
                    ),
                  ],
                ),
              );
            },
          ),
          _MenuActionRow(
            icon: Icons.auto_awesome_outlined,
            iconColor: const Color(0xFFF5A623),
            label: s.becomeReporter,
            onTap: () {
              notifier.setReporterSpotlight(true);
              Navigator.of(context).pop();
            },
          ),
        ],
      ),
    );
  }
}

class _MenuSelectorRow extends StatelessWidget {
  final IconData icon;
  final Color iconColor;
  final String label;
  final String valuePrimary;
  final String valueSecondary;
  final VoidCallback onTap;

  const _MenuSelectorRow({
    required this.icon,
    required this.iconColor,
    required this.label,
    required this.valuePrimary,
    required this.valueSecondary,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 16),
        child: Row(
          children: [
            Icon(icon, color: iconColor, size: 26),
            const SizedBox(width: 18),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    label,
                    style: const TextStyle(fontSize: 13.5, color: Color(0xFF9E9E9E)),
                  ),
                  const SizedBox(height: 4),
                  Row(
                    children: [
                      Text(
                        valuePrimary,
                        style: const TextStyle(
                          fontSize: 16,
                          fontWeight: FontWeight.w700,
                          color: Color(0xFF1E88E5),
                        ),
                      ),
                      if (valueSecondary.isNotEmpty) ...[
                        const SizedBox(width: 6),
                        Text(
                          valueSecondary,
                          style: const TextStyle(
                            fontSize: 14.5,
                            color: Color(0xFF9E9E9E),
                          ),
                        ),
                      ],
                    ],
                  ),
                ],
              ),
            ),
            Container(
              width: 30,
              height: 30,
              decoration: const BoxDecoration(
                color: Color(0xFF1A1A1A),
                shape: BoxShape.circle,
              ),
              child: const Icon(Icons.arrow_forward_rounded, color: Colors.white, size: 17),
            ),
          ],
        ),
      ),
    );
  }
}

class _MenuActionRow extends StatelessWidget {
  final IconData icon;
  final Color iconColor;
  final String label;
  final Widget? trailingWidget;
  final VoidCallback onTap;

  const _MenuActionRow({
    required this.icon,
    required this.iconColor,
    required this.label,
    this.trailingWidget,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 15),
        child: Row(
          children: [
            Icon(icon, color: iconColor, size: 24),
            const SizedBox(width: 18),
            Expanded(
              child: Text(
                label,
                style: const TextStyle(
                  fontSize: 16.5,
                  fontWeight: FontWeight.w500,
                  color: Color(0xFF616161),
                ),
              ),
            ),
            trailingWidget ??
                const Icon(Icons.chevron_right_rounded, color: Color(0xFF757575), size: 22),
          ],
        ),
      ),
    );
  }
}

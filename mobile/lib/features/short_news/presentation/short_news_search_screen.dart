import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/short_news_strings.dart';
import 'short_news_provider.dart';
import 'short_news_comments_screen.dart';
import 'short_news_videos_screen.dart';
import 'widgets/short_news_visuals.dart';

/// Screenshot 7: Blue header search box, time-window pill chips (1h–24h),
/// and quick category list (Video, Digital Magazine, Viral, Trending, Wildlife, Sports, ISRO).
class ShortNewsSearchScreen extends ConsumerStatefulWidget {
  const ShortNewsSearchScreen({super.key});

  @override
  ConsumerState<ShortNewsSearchScreen> createState() =>
      _ShortNewsSearchScreenState();
}

class _ShortNewsSearchScreenState extends ConsumerState<ShortNewsSearchScreen> {
  static const List<int> _hourOptions = [1, 2, 4, 8, 12, 16, 20, 24];
  final TextEditingController _searchCtrl = TextEditingController();

  @override
  void initState() {
    super.initState();
    _searchCtrl.text = ref.read(shortNewsProvider).searchQuery;
  }

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final notifier = ref.read(shortNewsProvider.notifier);
    final results = state.searchResults;
    final showResults = state.searchQuery.trim().isNotEmpty || state.maxHoursAgo < 24;

    final browseCategories = [
      _SearchCatRow(Icons.videocam_outlined, s.video, () {
        Navigator.of(context).push(
          MaterialPageRoute(builder: (_) => const ShortNewsVideosScreen()),
        );
      }),
      _SearchCatRow(Icons.article_outlined, s.digitalMagazine, () {
        notifier.selectCategory('news');
        Navigator.of(context).popUntil((r) => r.isFirst);
      }),
      _SearchCatRow(Icons.public_rounded, s.viralTab, () {
        notifier.selectTab(ShortFeedTab.viral);
        Navigator.of(context).popUntil((r) => r.isFirst);
      }),
      _SearchCatRow(Icons.bolt_rounded, s.trending, () {
        notifier.selectTab(ShortFeedTab.viral);
        Navigator.of(context).popUntil((r) => r.isFirst);
      }),
      _SearchCatRow(Icons.pets_outlined, s.categoryLabel('wildlife', fallback: 'Wildlife'), () {
        notifier.selectCategory('wildlife');
        Navigator.of(context).popUntil((r) => r.isFirst);
      }),
      _SearchCatRow(Icons.emoji_events_outlined, s.categoryLabel('sports', fallback: 'Sports'), () {
        notifier.selectCategory('sports');
        Navigator.of(context).popUntil((r) => r.isFirst);
      }),
      _SearchCatRow(Icons.rocket_launch_outlined, s.categoryLabel('isro', fallback: 'ISRO'), () {
        notifier.selectCategory('isro');
        Navigator.of(context).popUntil((r) => r.isFirst);
      }),
    ];

    return Scaffold(
      backgroundColor: Colors.white,
      body: Column(
        children: [
          // ── Screenshot 7 Blue Search Header ──
          Container(
            color: const Color(0xFF2196F3),
            padding: EdgeInsets.fromLTRB(
              8,
              MediaQuery.of(context).padding.top + 8,
              16,
              14,
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    IconButton(
                      icon: const Icon(Icons.arrow_back, color: Colors.white),
                      onPressed: () {
                        notifier.setSearchQuery('');
                        notifier.setMaxHoursAgo(24);
                        Navigator.of(context).pop();
                      },
                    ),
                    Text(
                      s.back,
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 19,
                        fontWeight: FontWeight.w500,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 6),
                Padding(
                  padding: const EdgeInsets.only(left: 10),
                  child: Container(
                    decoration: BoxDecoration(
                      color: Colors.white,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: TextField(
                      controller: _searchCtrl,
                      style: const TextStyle(color: Color(0xFF1A1A1A), fontSize: 16),
                      onChanged: (v) => notifier.setSearchQuery(v),
                      decoration: InputDecoration(
                        hintText: s.searchHint,
                        hintStyle: const TextStyle(color: Color(0xFF9E9E9E), fontSize: 16),
                        filled: false,
                        border: InputBorder.none,
                        enabledBorder: InputBorder.none,
                        focusedBorder: InputBorder.none,
                        contentPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 14),
                        suffixIcon: _searchCtrl.text.isNotEmpty
                            ? IconButton(
                                icon: const Icon(Icons.close, color: Color(0xFF757575)),
                                onPressed: () {
                                  _searchCtrl.clear();
                                  notifier.setSearchQuery('');
                                },
                              )
                            : const Icon(Icons.search_rounded, color: Color(0xFFBDBDBD), size: 26),
                      ),
                    ),
                  ),
                ),
                const SizedBox(height: 10),
                Padding(
                  padding: const EdgeInsets.only(left: 12),
                  child: Text(
                    s.searchExample,
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 12.5,
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                ),
              ],
            ),
          ),

          Expanded(
            child: ListView(
              padding: const EdgeInsets.fromLTRB(18, 20, 18, 24),
              children: [
                // Time Window Filter Header
                Row(
                  children: [
                    const Icon(Icons.timelapse_rounded, size: 30, color: Color(0xFFFFB300)),
                    const SizedBox(width: 12),
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          s.selectStoriesBefore,
                          style: const TextStyle(fontSize: 12.5, color: Color(0xFF757575)),
                        ),
                        Text(
                          s.betweenLast24h,
                          style: const TextStyle(
                            fontSize: 15,
                            fontWeight: FontWeight.w800,
                            color: Color(0xFF424242),
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
                const SizedBox(height: 16),

                // Pill Chips (1 hour .. 24 hours)
                Wrap(
                  spacing: 10,
                  runSpacing: 10,
                  children: _hourOptions.map((h) {
                    final selected = state.maxHoursAgo == h;
                    final label = h == 1
                        ? '1 hour'
                        : (h == 16 ? '16 hour' : '$h hours');
                    return InkWell(
                      onTap: () => notifier.setMaxHoursAgo(h),
                      borderRadius: BorderRadius.circular(24),
                      child: Container(
                        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 10),
                        decoration: BoxDecoration(
                          color: selected ? const Color(0xFF2196F3) : Colors.white,
                          borderRadius: BorderRadius.circular(24),
                          border: Border.all(
                            color: selected
                                ? const Color(0xFF2196F3)
                                : const Color(0xFFECECEC),
                          ),
                          boxShadow: [
                            BoxShadow(
                              color: Colors.black.withValues(alpha: 0.04),
                              blurRadius: 4,
                              offset: const Offset(0, 1),
                            ),
                          ],
                        ),
                        child: Text(
                          label,
                          style: TextStyle(
                            fontSize: 13.5,
                            fontWeight: FontWeight.w700,
                            color: selected ? Colors.white : const Color(0xFF424242),
                          ),
                        ),
                      ),
                    );
                  }).toList(),
                ),

                // Live Filtered Search Results
                if (showResults) ...[
                  const SizedBox(height: 22),
                  Text(
                    '${s.matchingStories} (${results.length})',
                    style: const TextStyle(
                      fontSize: 15.5,
                      fontWeight: FontWeight.w800,
                      color: Color(0xFF111111),
                    ),
                  ),
                  const SizedBox(height: 10),
                  if (results.isEmpty)
                    Padding(
                      padding: const EdgeInsets.symmetric(vertical: 16),
                      child: Text(
                        s.noMatchingStories,
                        style: const TextStyle(color: Color(0xFF757575)),
                      ),
                    )
                  else
                    ...results.map(
                      (art) => Padding(
                        padding: const EdgeInsets.only(bottom: 10),
                        child: InkWell(
                          onTap: () {
                            Navigator.of(context).push(
                              MaterialPageRoute(
                                builder: (_) => ShortNewsCommentsScreen(article: art),
                              ),
                            );
                          },
                          borderRadius: BorderRadius.circular(10),
                          child: Container(
                            padding: const EdgeInsets.all(10),
                            decoration: BoxDecoration(
                              color: const Color(0xFFF8FAFC),
                              borderRadius: BorderRadius.circular(10),
                              border: Border.all(color: const Color(0xFFE5EAF0)),
                            ),
                            child: Row(
                              children: [
                                SizedBox(
                                  width: 68,
                                  height: 68,
                                  child: ClipRRect(
                                    borderRadius: BorderRadius.circular(8),
                                    child: ShortNewsArtwork(
                                      theme: art.visualTheme,
                                      compact: true,
                                      showBrandBadge: false,
                                    ),
                                  ),
                                ),
                                const SizedBox(width: 12),
                                Expanded(
                                  child: Column(
                                    crossAxisAlignment: CrossAxisAlignment.start,
                                    children: [
                                      Text(
                                        art.displayTitle(state.language),
                                        maxLines: 2,
                                        overflow: TextOverflow.ellipsis,
                                        style: const TextStyle(
                                          fontSize: 14,
                                          fontWeight: FontWeight.w700,
                                          color: Color(0xFF1A1A1A),
                                        ),
                                      ),
                                      const SizedBox(height: 4),
                                      Text(
                                        '${art.displayCategory(state.language)} • ${art.location} • ${art.publishedAgo}',
                                        style: const TextStyle(
                                          fontSize: 11.5,
                                          color: Color(0xFF757575),
                                        ),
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

                const SizedBox(height: 28),
                Text(
                  s.categories,
                  style: const TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w600,
                    color: Color(0xFF616161),
                  ),
                ),
                const SizedBox(height: 10),

                ...browseCategories.map((row) {
                  return InkWell(
                    onTap: row.onTap,
                    child: Container(
                      padding: const EdgeInsets.symmetric(vertical: 15),
                      decoration: const BoxDecoration(
                        border: Border(bottom: BorderSide(color: Color(0xFFF3F3F3))),
                      ),
                      child: Row(
                        children: [
                          Icon(row.icon, size: 22, color: const Color(0xFF9E9E9E)),
                          const SizedBox(width: 18),
                          Expanded(
                            child: Text(
                              row.label,
                              style: const TextStyle(
                                fontSize: 17,
                                fontWeight: FontWeight.w500,
                                color: Color(0xFF424242),
                              ),
                            ),
                          ),
                          const Icon(Icons.chevron_right_rounded, color: Color(0xFF757575)),
                        ],
                      ),
                    ),
                  );
                }),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _SearchCatRow {
  final IconData icon;
  final String label;
  final VoidCallback onTap;

  const _SearchCatRow(this.icon, this.label, this.onTap);
}

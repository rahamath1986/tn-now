import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/short_news_actions_service.dart';
import '../data/short_news_strings.dart';
import '../domain/short_news_models.dart';
import 'short_news_provider.dart';
import 'short_news_comments_screen.dart';
import 'widgets/share_bottom_sheet.dart';
import 'widgets/short_news_visuals.dart';

/// Screenshot 8: Video List Screen ("வீடியோ") with square thumbnails,
/// golden yellow category tags, localized titles, dates, and Saved offline badges.
class ShortNewsVideosScreen extends ConsumerWidget {
  const ShortNewsVideosScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final videos = state.videos;

    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: const Color(0xFF5D665D),
        elevation: 0,
        leading: IconButton(
          icon: const Icon(Icons.arrow_back, color: Colors.white),
          onPressed: () => Navigator.of(context).pop(),
        ),
        titleSpacing: 6,
        title: Text(
          s.video,
          style: const TextStyle(
            color: Colors.white,
            fontSize: 20,
            fontWeight: FontWeight.w600,
          ),
        ),
        actions: [
          if (state.downloadedVideoPaths.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(right: 12),
              child: Center(
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                  decoration: BoxDecoration(
                    color: const Color(0xFF2E7D32),
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      const Icon(Icons.download_done_rounded, size: 14, color: Colors.white),
                      const SizedBox(width: 4),
                      Text(
                        '${state.downloadedVideoPaths.length}',
                        style: const TextStyle(
                          color: Colors.white,
                          fontSize: 12,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
        ],
      ),
      body: ListView.separated(
        padding: const EdgeInsets.symmetric(vertical: 12),
        itemCount: videos.length,
        separatorBuilder: (_, __) => const Divider(
          height: 18,
          indent: 14,
          endIndent: 14,
          color: Color(0xFFF0F0F0),
        ),
        itemBuilder: (context, index) {
          final video = videos[index];
          final isSaved = state.downloadedVideoPaths.containsKey(video.id);

          return InkWell(
            onTap: () {
              Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) => ShortNewsVideoPlayerScreen(initialIndex: index),
                ),
              );
            },
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(
                    width: 112,
                    height: 112,
                    child: ClipRRect(
                      borderRadius: BorderRadius.circular(10),
                      child: Stack(
                        fit: StackFit.expand,
                        children: [
                          ShortNewsArtwork(
                            theme: video.visualTheme,
                            compact: true,
                            showBrandBadge: false,
                          ),
                          Positioned(
                            right: 6,
                            bottom: 6,
                            child: Container(
                              padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                              decoration: BoxDecoration(
                                color: Colors.black.withValues(alpha: 0.65),
                                borderRadius: BorderRadius.circular(4),
                              ),
                              child: Text(
                                video.formattedDuration,
                                style: const TextStyle(
                                  color: Colors.white,
                                  fontSize: 10.5,
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(width: 14),
                  Expanded(
                    child: SizedBox(
                      height: 112,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Row(
                            children: [
                              Container(
                                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
                                decoration: BoxDecoration(
                                  color: const Color(0xFFFFD54F),
                                  borderRadius: BorderRadius.circular(6),
                                ),
                                child: Text(
                                  s.videoTag,
                                  style: const TextStyle(
                                    color: Colors.white,
                                    fontSize: 12,
                                    fontWeight: FontWeight.w700,
                                  ),
                                ),
                              ),
                              if (isSaved) ...[
                                const SizedBox(width: 8),
                                Container(
                                  padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                                  decoration: BoxDecoration(
                                    color: const Color(0xFFE8F5E9),
                                    borderRadius: BorderRadius.circular(6),
                                  ),
                                  child: const Row(
                                    mainAxisSize: MainAxisSize.min,
                                    children: [
                                      Icon(Icons.check_circle, size: 12, color: Color(0xFF2E7D32)),
                                      SizedBox(width: 3),
                                      Text(
                                        'Saved',
                                        style: TextStyle(
                                          color: Color(0xFF2E7D32),
                                          fontSize: 10.5,
                                          fontWeight: FontWeight.w700,
                                        ),
                                      ),
                                    ],
                                  ),
                                ),
                              ],
                            ],
                          ),
                          const SizedBox(height: 10),
                          Text(
                            video.displayTitle(state.language),
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontSize: 16.5,
                              fontWeight: FontWeight.w600,
                              color: Color(0xFF424242),
                              height: 1.32,
                            ),
                          ),
                          const Spacer(),
                          Text(
                            video.dateLabel,
                            style: const TextStyle(
                              fontSize: 13.5,
                              color: Color(0xFF757575),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

/// Screenshot 9: Full-Screen Vertical Swipeable Short Video Player
/// with real local download capture, full Share Sheet, play/pause timer,
/// scrub slider, likes/dislikes/comments, and video options menu.
class ShortNewsVideoPlayerScreen extends ConsumerStatefulWidget {
  final int initialIndex;

  const ShortNewsVideoPlayerScreen({super.key, this.initialIndex = 0});

  @override
  ConsumerState<ShortNewsVideoPlayerScreen> createState() =>
      _ShortNewsVideoPlayerScreenState();
}

class _ShortNewsVideoPlayerScreenState
    extends ConsumerState<ShortNewsVideoPlayerScreen> {
  late final PageController _pageController;
  final Map<String, GlobalKey> _videoBoundaryKeys = {};
  final Set<String> _downloadingVideoIds = {};
  int _activeIndex = 0;
  bool _isPlaying = false;
  double _positionSeconds = 0;
  Timer? _tickTimer;

  GlobalKey _keyForVideo(String videoId) =>
      _videoBoundaryKeys.putIfAbsent(videoId, () => GlobalKey());

  @override
  void initState() {
    super.initState();
    _activeIndex = widget.initialIndex;
    _pageController = PageController(initialPage: widget.initialIndex);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      final state = ref.read(shortNewsProvider);
      if (state.autoplayEnabled && state.videos.isNotEmpty) {
        _togglePlayPause(state.videos[_activeIndex].durationSeconds);
      }
    });
  }

  @override
  void dispose() {
    _tickTimer?.cancel();
    _pageController.dispose();
    super.dispose();
  }

  void _togglePlayPause(int durationSeconds) {
    setState(() {
      _isPlaying = !_isPlaying;
    });
    _tickTimer?.cancel();
    if (_isPlaying) {
      _tickTimer = Timer.periodic(const Duration(seconds: 1), (_) {
        if (!mounted) return;
        setState(() {
          if (_positionSeconds + 1 < durationSeconds) {
            _positionSeconds += 1;
          } else {
            _positionSeconds = 0;
            _isPlaying = false;
            _tickTimer?.cancel();
          }
        });
      });
    }
  }

  String _formatSecs(double secs) {
    final total = secs.round();
    final mins = total ~/ 60;
    final rem = total % 60;
    return '${mins.toString().padLeft(2, '0')} : ${rem.toString().padLeft(2, '0')}';
  }

  Future<void> _downloadVideoLocally(ShortNewsVideo video, String language) async {
    if (_downloadingVideoIds.contains(video.id)) return;
    setState(() => _downloadingVideoIds.add(video.id));

    final result = await ShortNewsActionsService.saveMediaLocally(
      boundaryKey: _keyForVideo(video.id),
      baseFilename: 'tn24_video_${video.id}',
      metadata: {
        'id': video.id,
        'title': video.displayTitle(language),
        'caption': video.displayCaption(language),
        'duration': video.formattedDuration,
        'date': video.dateLabel,
        'url': 'https://www.tn24.in/video/${video.id}',
      },
    );

    if (!mounted) return;
    setState(() => _downloadingVideoIds.remove(video.id));

    if (result.success && result.location != null) {
      ref.read(shortNewsProvider.notifier).markVideoDownloaded(video.id, result.location!);
      _showSavedVideoSheet(video, language, result.location!);
    }
  }

  void _showSavedVideoSheet(ShortNewsVideo video, String language, String savedPath) {
    Navigator.of(context).push<void>(
      MaterialPageRoute(
        builder: (pageCtx) => Scaffold(
          backgroundColor: Colors.white,
          appBar: AppBar(
            backgroundColor: Colors.white,
            elevation: 0.6,
            surfaceTintColor: Colors.white,
            leading: IconButton(
              icon: const Icon(Icons.arrow_back, color: Color(0xFF1A1A1A)),
              onPressed: () => Navigator.of(pageCtx).pop(),
            ),
            title: const Row(
              children: [
                Icon(Icons.download_done_rounded, color: Color(0xFF2E7D32), size: 24),
                SizedBox(width: 8),
                Text(
                  'Saved Locally',
                  style: TextStyle(
                    fontSize: 18,
                    fontWeight: FontWeight.w800,
                    color: Color(0xFF111111),
                  ),
                ),
              ],
            ),
          ),
          body: SafeArea(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text(
                    video.displayTitle(language),
                    style: const TextStyle(
                      fontSize: 17,
                      fontWeight: FontWeight.w800,
                      color: Color(0xFF1A1A1A),
                      height: 1.35,
                    ),
                  ),
                  const SizedBox(height: 12),
                  Container(
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                      color: const Color(0xFFF3F6F9),
                      borderRadius: BorderRadius.circular(10),
                      border: Border.all(color: const Color(0xFFDDE3EA)),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const Text(
                          'Local File Path',
                          style: TextStyle(
                            fontSize: 12,
                            fontWeight: FontWeight.w700,
                            color: Color(0xFF616161),
                          ),
                        ),
                        const SizedBox(height: 4),
                        Text(
                          savedPath,
                          style: const TextStyle(fontSize: 13.5, color: Color(0xFF212121)),
                        ),
                      ],
                    ),
                  ),
                  const Spacer(),
                  Row(
                    children: [
                      Expanded(
                        child: OutlinedButton.icon(
                          onPressed: () {
                            ref.read(shortNewsProvider.notifier).removeDownloadedVideo(video.id);
                            Navigator.of(pageCtx).pop();
                          },
                          icon: const Icon(Icons.delete_outline, color: Color(0xFFE53935)),
                          label: const Text(
                            'Remove',
                            style: TextStyle(color: Color(0xFFE53935), fontWeight: FontWeight.w700),
                          ),
                          style: OutlinedButton.styleFrom(
                            padding: const EdgeInsets.symmetric(vertical: 14),
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: ElevatedButton.icon(
                          onPressed: () {
                            Navigator.of(pageCtx).pop();
                            _openVideoShareSheet(video, language);
                          },
                          icon: const Icon(Icons.share_rounded, size: 18),
                          label: const Text('Share'),
                          style: ElevatedButton.styleFrom(
                            backgroundColor: const Color(0xFF1E88E5),
                            foregroundColor: Colors.white,
                            padding: const EdgeInsets.symmetric(vertical: 14),
                          ),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  void _openVideoShareSheet(ShortNewsVideo video, String language) {
    showTn24ShareSheet(
      context: context,
      title: video.displayTitle(language),
      summary: video.displayCaption(language),
      url: 'https://www.tn24.in/video/${video.id}',
      badgeLabel: 'TN24 VIDEO • ${video.formattedDuration}',
      captureKey: _keyForVideo(video.id),
      downloadBaseName: 'tn24_video_${video.id}',
      downloadMetadata: {
        'id': video.id,
        'title': video.displayTitle(language),
        'caption': video.displayCaption(language),
        'duration': video.formattedDuration,
        'url': 'https://www.tn24.in/video/${video.id}',
      },
    );
  }

  void _openVideoMoreSheet(ShortNewsVideo video, String language) {
    final savedPath = ref.read(shortNewsProvider).downloadedVideoPaths[video.id];
    Navigator.of(context).push<void>(
      MaterialPageRoute(
        builder: (pageCtx) => Scaffold(
          backgroundColor: Colors.white,
          appBar: AppBar(
            backgroundColor: Colors.white,
            elevation: 0.6,
            surfaceTintColor: Colors.white,
            leading: IconButton(
              icon: const Icon(Icons.arrow_back, color: Color(0xFF1A1A1A)),
              onPressed: () => Navigator.of(pageCtx).pop(),
            ),
            title: const Text(
              'Video Options',
              style: TextStyle(
                fontSize: 18,
                fontWeight: FontWeight.w800,
                color: Color(0xFF111111),
              ),
            ),
          ),
          body: SafeArea(
            child: ListView(
              padding: const EdgeInsets.all(16),
              children: [
                ListTile(
                  leading: Icon(
                    savedPath != null ? Icons.download_done_rounded : Icons.download_rounded,
                    color: savedPath != null ? const Color(0xFF2E7D32) : const Color(0xFF1A1A1A),
                  ),
                  title: Text(
                    savedPath != null ? 'Saved Offline (View)' : 'Download Video Locally',
                    style: const TextStyle(fontWeight: FontWeight.w700, color: Color(0xFF111111)),
                  ),
                  subtitle: savedPath != null ? Text(savedPath) : null,
                  onTap: () {
                    Navigator.of(pageCtx).pop();
                    if (savedPath != null) {
                      _showSavedVideoSheet(video, language, savedPath);
                    } else {
                      _downloadVideoLocally(video, language);
                    }
                  },
                ),
                const Divider(height: 1),
                ListTile(
                  leading: const Icon(Icons.share_rounded, color: Color(0xFF1E88E5)),
                  title: const Text(
                    'Share Video',
                    style: TextStyle(fontWeight: FontWeight.w700, color: Color(0xFF111111)),
                  ),
                  onTap: () {
                    Navigator.of(pageCtx).pop();
                    _openVideoShareSheet(video, language);
                  },
                ),
                const Divider(height: 1),
                ListTile(
                  leading: const Icon(Icons.link_rounded, color: Color(0xFF424242)),
                  title: const Text(
                    'Copy Video Link',
                    style: TextStyle(fontWeight: FontWeight.w700, color: Color(0xFF111111)),
                  ),
                  onTap: () async {
                    await ShortNewsActionsService.copyToClipboard(
                      'https://www.tn24.in/video/${video.id}',
                    );
                    if (pageCtx.mounted) Navigator.of(pageCtx).pop();
                  },
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(shortNewsProvider);
    final notifier = ref.read(shortNewsProvider.notifier);
    final videos = state.videos;

    return Scaffold(
      backgroundColor: Colors.black,
      body: Column(
        children: [
          Expanded(
            child: PageView.builder(
              controller: _pageController,
              scrollDirection: Axis.vertical,
              itemCount: videos.length,
              onPageChanged: (idx) {
                _tickTimer?.cancel();
                setState(() {
                  _activeIndex = idx;
                  _positionSeconds = 0;
                  _isPlaying = false;
                });
                if (state.autoplayEnabled) {
                  _togglePlayPause(videos[idx].durationSeconds);
                }
              },
              itemBuilder: (context, index) {
                final video = videos[index];
                final isActive = index == _activeIndex;
                final pos = isActive ? _positionSeconds : 0.0;
                final savedPath = state.downloadedVideoPaths[video.id];
                final isDownloading = _downloadingVideoIds.contains(video.id);

                return RepaintBoundary(
                  key: _keyForVideo(video.id),
                  child: _VerticalVideoStage(
                    video: video,
                    language: state.language,
                    isPlaying: isActive && _isPlaying,
                    isMuted: state.isMuted,
                    isDownloading: isDownloading,
                    isDownloaded: savedPath != null,
                    positionSeconds: pos,
                    formattedPosition: _formatSecs(pos),
                    onTogglePlay: () => _togglePlayPause(video.durationSeconds),
                    onSeek: (val) => setState(() => _positionSeconds = val),
                    onToggleMute: () => notifier.toggleMute(),
                    onLike: () => notifier.toggleVideoLike(video.id),
                    onDislike: () => notifier.toggleVideoDislike(video.id),
                    onComment: () {
                      final fallbackArt = state.articles.first;
                      Navigator.of(context).push(
                        MaterialPageRoute(
                          builder: (_) => ShortNewsCommentsScreen(article: fallbackArt),
                        ),
                      );
                    },
                    onShare: () => _openVideoShareSheet(video, state.language),
                    onDownload: () {
                      if (savedPath != null) {
                        _showSavedVideoSheet(video, state.language, savedPath);
                      } else {
                        _downloadVideoLocally(video, state.language);
                      }
                    },
                    onMore: () => _openVideoMoreSheet(video, state.language),
                  ),
                );
              },
            ),
          ),

          // Black bottom navigation bar with back arrow
          SafeArea(
            top: false,
            child: Container(
              height: 46,
              color: Colors.black,
              padding: const EdgeInsets.symmetric(horizontal: 10),
              child: Row(
                children: [
                  IconButton(
                    icon: const Icon(Icons.arrow_back, color: Colors.white),
                    onPressed: () => Navigator.of(context).pop(),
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

class _VerticalVideoStage extends StatelessWidget {
  final ShortNewsVideo video;
  final String language;
  final bool isPlaying;
  final bool isMuted;
  final bool isDownloading;
  final bool isDownloaded;
  final double positionSeconds;
  final String formattedPosition;
  final VoidCallback onTogglePlay;
  final ValueChanged<double> onSeek;
  final VoidCallback onToggleMute;
  final VoidCallback onLike;
  final VoidCallback onDislike;
  final VoidCallback onComment;
  final VoidCallback onShare;
  final VoidCallback onDownload;
  final VoidCallback onMore;

  const _VerticalVideoStage({
    required this.video,
    required this.language,
    required this.isPlaying,
    required this.isMuted,
    required this.isDownloading,
    required this.isDownloaded,
    required this.positionSeconds,
    required this.formattedPosition,
    required this.onTogglePlay,
    required this.onSeek,
    required this.onToggleMute,
    required this.onLike,
    required this.onDislike,
    required this.onComment,
    required this.onShare,
    required this.onDownload,
    required this.onMore,
  });

  @override
  Widget build(BuildContext context) {
    final s = ShortNewsStrings.of(language);
    return GestureDetector(
      onTap: onTogglePlay,
      child: Stack(
        fit: StackFit.expand,
        children: [
          // Full-screen stylized video canvas
          ShortNewsArtwork(
            theme: video.visualTheme,
            fullBleedDark: true,
            showBrandBadge: true,
          ),

          // Center white outlined Play/Pause button (Screenshot 9)
          Center(
            child: Container(
              width: 82,
              height: 82,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: Colors.black.withValues(alpha: 0.25),
                border: Border.all(color: Colors.white, width: 3.5),
              ),
              child: Icon(
                isPlaying ? Icons.pause_rounded : Icons.play_arrow_rounded,
                color: Colors.white,
                size: 48,
              ),
            ),
          ),

          // Right vertical action rail: ... / Download / Share / Unmute
          Positioned(
            right: 12,
            bottom: 132,
            child: Column(
              children: [
                IconButton(
                  key: const Key('video_more_btn'),
                  onPressed: onMore,
                  icon: const Icon(Icons.more_horiz_rounded, color: Colors.white, size: 30),
                ),
                const SizedBox(height: 10),
                _RailAction(
                  key: const Key('video_download_btn'),
                  icon: isDownloaded ? Icons.download_done_rounded : Icons.download_rounded,
                  iconColor: isDownloaded ? const Color(0xFF66BB6A) : Colors.white,
                  label: isDownloading ? 'Saving...' : (isDownloaded ? 'Saved' : s.download),
                  isLoading: isDownloading,
                  onTap: onDownload,
                ),
                const SizedBox(height: 18),
                _RailAction(
                  key: const Key('video_share_btn'),
                  icon: Icons.reply_rounded,
                  label: s.share,
                  flipIcon: true,
                  onTap: onShare,
                ),
                const SizedBox(height: 18),
                _RailAction(
                  icon: isMuted ? Icons.volume_off_rounded : Icons.volume_up_rounded,
                  label: isMuted ? s.unmute : s.mute,
                  onTap: onToggleMute,
                ),
              ],
            ),
          ),

          // Bottom title, red progress slider & engagement counters
          Positioned(
            left: 16,
            right: 16,
            bottom: 14,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.only(right: 68),
                  child: Text(
                    video.displayTitle(language),
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 20,
                      fontWeight: FontWeight.w700,
                      height: 1.35,
                      shadows: [
                        Shadow(color: Colors.black87, blurRadius: 8),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Text(
                      formattedPosition,
                      style: const TextStyle(color: Colors.white70, fontSize: 13),
                    ),
                    Expanded(
                      child: SliderTheme(
                        data: SliderTheme.of(context).copyWith(
                          trackHeight: 3,
                          activeTrackColor: const Color(0xFFE53935),
                          inactiveTrackColor: Colors.white54,
                          thumbColor: const Color(0xFFE53935),
                          thumbShape: const RoundSliderThumbShape(enabledThumbRadius: 6.5),
                          overlayShape: const RoundSliderOverlayShape(overlayRadius: 12),
                        ),
                        child: Slider(
                          value: positionSeconds.clamp(0, video.durationSeconds.toDouble()),
                          min: 0,
                          max: video.durationSeconds.toDouble(),
                          onChanged: onSeek,
                        ),
                      ),
                    ),
                    Text(
                      video.formattedDuration,
                      style: const TextStyle(color: Colors.white70, fontSize: 13),
                    ),
                  ],
                ),
                const SizedBox(height: 4),
                Row(
                  children: [
                    _VideoStatButton(
                      icon: video.isLiked
                          ? Icons.thumb_up_alt_rounded
                          : Icons.thumb_up_alt_outlined,
                      label: '${video.likes}',
                      color: video.isLiked ? const Color(0xFF42A5F5) : Colors.white70,
                      onTap: onLike,
                    ),
                    const SizedBox(width: 24),
                    _VideoStatButton(
                      icon: video.isDisliked
                          ? Icons.thumb_down_alt_rounded
                          : Icons.thumb_down_alt_outlined,
                      label: '${video.dislikes}',
                      color: video.isDisliked ? const Color(0xFFEF5350) : Colors.white70,
                      onTap: onDislike,
                    ),
                    const SizedBox(width: 24),
                    _VideoStatButton(
                      icon: Icons.chat_bubble_outline_rounded,
                      label: '${video.commentCount}',
                      color: Colors.white70,
                      onTap: onComment,
                    ),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _RailAction extends StatelessWidget {
  final IconData icon;
  final Color iconColor;
  final String label;
  final bool flipIcon;
  final bool isLoading;
  final VoidCallback onTap;

  const _RailAction({
    super.key,
    required this.icon,
    this.iconColor = Colors.white,
    required this.label,
    this.flipIcon = false,
    this.isLoading = false,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final iconWidget = isLoading
        ? const SizedBox(
            width: 24,
            height: 24,
            child: CircularProgressIndicator(strokeWidth: 2.2, color: Colors.white),
          )
        : Icon(icon, color: iconColor, size: 28);
    return InkWell(
      onTap: isLoading ? null : onTap,
      borderRadius: BorderRadius.circular(12),
      child: Column(
        children: [
          flipIcon
              ? Transform.scale(scaleX: -1, child: iconWidget)
              : iconWidget,
          const SizedBox(height: 4),
          Text(
            label,
            style: TextStyle(
              color: isLoading ? Colors.white70 : iconColor,
              fontSize: 12,
              fontWeight: FontWeight.w500,
            ),
          ),
        ],
      ),
    );
  }
}

class _VideoStatButton extends StatelessWidget {
  final IconData icon;
  final String label;
  final Color color;
  final VoidCallback onTap;

  const _VideoStatButton({
    required this.icon,
    required this.label,
    required this.color,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(14),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
        child: Row(
          children: [
            Icon(icon, color: color, size: 21),
            const SizedBox(width: 6),
            Text(
              label,
              style: TextStyle(color: color, fontSize: 14, fontWeight: FontWeight.w600),
            ),
          ],
        ),
      ),
    );
  }
}

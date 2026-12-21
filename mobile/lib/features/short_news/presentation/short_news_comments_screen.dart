import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/short_news_actions_service.dart';
import '../data/short_news_demo_data.dart';
import '../data/short_news_strings.dart';
import '../domain/short_news_models.dart';
import 'short_news_provider.dart';

/// Screenshot 4: Comments screen with notification toggle, numbered avatars,
/// location tags, quick emoji strip, and Tamil/English input toggle.
class ShortNewsCommentsScreen extends ConsumerStatefulWidget {
  final ShortNewsArticle article;

  const ShortNewsCommentsScreen({super.key, required this.article});

  @override
  ConsumerState<ShortNewsCommentsScreen> createState() =>
      _ShortNewsCommentsScreenState();
}

class _ShortNewsCommentsScreenState
    extends ConsumerState<ShortNewsCommentsScreen> {
  final TextEditingController _commentCtrl = TextEditingController();
  bool _tamilKeyboardMode = true;
  String? _replyToAuthor;
  String? _blockedWarning;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      ref
          .read(shortNewsProvider.notifier)
          .loadCommentsFromBackend(widget.article.id);
    });
  }

  @override
  void dispose() {
    _commentCtrl.dispose();
    super.dispose();
  }

  void _submitComment() {
    final text = _commentCtrl.text.trim();
    if (text.isEmpty) return;
    final added = ref.read(shortNewsProvider.notifier).addComment(
          widget.article.id,
          text,
          replyTo: _replyToAuthor,
        );
    if (!added) {
      setState(() {
        _blockedWarning = 'Blocked by Parental Control: please avoid abusive language.';
      });
      return;
    }
    _commentCtrl.clear();
    setState(() {
      _replyToAuthor = null;
      _blockedWarning = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final comments = state.commentsFor(widget.article.id);
    final hiddenCount = state.hiddenCommentsCount(widget.article.id);
    final notifier = ref.read(shortNewsProvider.notifier);
    final isDark = state.nightModeEnabled;

    return Scaffold(
      backgroundColor: isDark ? const Color(0xFF121418) : Colors.white,
      appBar: AppBar(
        backgroundColor: isDark ? const Color(0xFF121418) : Colors.white,
        elevation: 0.6,
        surfaceTintColor: isDark ? const Color(0xFF121418) : Colors.white,
        leading: IconButton(
          icon: Icon(Icons.arrow_back, color: isDark ? Colors.white70 : const Color(0xFF9E9E9E)),
          onPressed: () => Navigator.of(context).pop(),
        ),
        titleSpacing: 0,
        title: Text(
          widget.article.displayTitle(state.language),
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: TextStyle(
            fontSize: 16.5,
            fontWeight: FontWeight.w700,
            color: isDark ? Colors.white : const Color(0xFF1A1A1A),
          ),
        ),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 10),
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Text(
                  s.notifications,
                  style: const TextStyle(
                    fontSize: 10,
                    color: Color(0xFF424242),
                    fontWeight: FontWeight.w600,
                  ),
                ),
                SizedBox(
                  height: 26,
                  child: Transform.scale(
                    scale: 0.72,
                    child: Switch(
                      value: state.notificationsEnabled,
                      activeThumbColor: const Color(0xFF2196F3),
                      activeTrackColor: const Color(0xFF90CAF9),
                      onChanged: (val) => notifier.setNotifications(val),
                    ),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
      body: Column(
        children: [
          if (state.parentalControlEnabled)
            Container(
              width: double.infinity,
              color: const Color(0xFFE3F2FD),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
              child: Row(
                children: [
                  const Icon(Icons.shield_outlined, size: 16, color: Color(0xFF1565C0)),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      hiddenCount > 0
                          ? 'Parental control active — $hiddenCount abusive/flagged comment(s) hidden.'
                          : 'Parental control active — abusive comments are filtered.',
                      style: const TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: Color(0xFF1565C0),
                      ),
                    ),
                  ),
                ],
              ),
            ),
          if (_blockedWarning != null)
            Container(
              width: double.infinity,
              color: const Color(0xFFFFEBEE),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
              child: Row(
                children: [
                  const Icon(Icons.block, size: 16, color: Color(0xFFC62828)),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      _blockedWarning!,
                      style: const TextStyle(fontSize: 12, color: Color(0xFFC62828), fontWeight: FontWeight.w600),
                    ),
                  ),
                  InkWell(
                    onTap: () => setState(() => _blockedWarning = null),
                    child: const Icon(Icons.close, size: 16, color: Color(0xFFC62828)),
                  ),
                ],
              ),
            ),
          Expanded(
            child: comments.isEmpty
                ? Center(
                    child: Text(
                      s.firstCommentPrompt,
                      style: const TextStyle(color: Color(0xFF757575), fontSize: 15),
                    ),
                  )
                : ListView.builder(
                    padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 14),
                    itemCount: comments.length,
                    itemBuilder: (context, index) {
                      final c = comments[index];
                      final isFlagged = state.flaggedCommentIds.contains(c.id);
                      return _CommentItemTile(
                        comment: c,
                        isFlagged: isFlagged,
                        onReply: () {
                          setState(() => _replyToAuthor = c.author);
                        },
                        onCopy: () async {
                          final ok = await ShortNewsActionsService.copyToClipboard(
                            '${c.author}: ${c.text}',
                          );
                          if (!context.mounted) return;
                          ScaffoldMessenger.of(context).showSnackBar(
                            SnackBar(
                              content: Text(ok ? 'Copied comment to clipboard' : 'Copy failed'),
                              duration: const Duration(seconds: 2),
                            ),
                          );
                        },
                        onReport: () {
                          notifier.flagComment(c.id);
                        },
                        onLike: () =>
                            notifier.toggleCommentLike(widget.article.id, c.id),
                      );
                    },
                  ),
          ),

          // Reply target chip if active
          if (_replyToAuthor != null)
            Container(
              width: double.infinity,
              color: const Color(0xFFF3F6FA),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
              child: Row(
                children: [
                  Text(
                    '${s.replyingTo} @$_replyToAuthor',
                    style: const TextStyle(
                      fontSize: 12.5,
                      color: Color(0xFF1E88E5),
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const Spacer(),
                  InkWell(
                    onTap: () => setState(() => _replyToAuthor = null),
                    child: const Icon(Icons.close, size: 16, color: Color(0xFF616161)),
                  ),
                ],
              ),
            ),

          // Quick Emoji & GIF toolbar (Screenshot 4)
          Container(
            height: 46,
            decoration: const BoxDecoration(
              color: Colors.white,
              border: Border(
                top: BorderSide(color: Color(0xFFE0E0E0)),
                bottom: BorderSide(color: Color(0xFFF0F0F0)),
              ),
            ),
            child: ListView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 10),
              children: [
                TextButton(
                  onPressed: () {
                    setState(() => _commentCtrl.text += ' [GIF]');
                  },
                  style: TextButton.styleFrom(
                    minimumSize: const Size(38, 28),
                    padding: const EdgeInsets.symmetric(horizontal: 6),
                  ),
                  child: Container(
                    padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 2),
                    decoration: BoxDecoration(
                      border: Border.all(color: const Color(0xFF757575)),
                      borderRadius: BorderRadius.circular(4),
                    ),
                    child: const Text(
                      'GIF',
                      style: TextStyle(
                        fontSize: 10.5,
                        color: Color(0xFF616161),
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                ),
                const VerticalDivider(width: 14, indent: 10, endIndent: 10),
                ...ShortNewsDemoData.quickEmojis.map((emoji) {
                  return InkWell(
                    onTap: () {
                      _commentCtrl.text = '${_commentCtrl.text}$emoji';
                      _commentCtrl.selection = TextSelection.fromPosition(
                        TextPosition(offset: _commentCtrl.text.length),
                      );
                    },
                    borderRadius: BorderRadius.circular(18),
                    child: Padding(
                      padding: const EdgeInsets.symmetric(horizontal: 10),
                      child: Center(
                        child: Text(emoji, style: const TextStyle(fontSize: 22)),
                      ),
                    ),
                  );
                }),
              ],
            ),
          ),

          // Sticky Comment Input + Tamil/English Pill (Screenshot 4)
          SafeArea(
            top: false,
            child: Container(
              color: Colors.white,
              padding: const EdgeInsets.fromLTRB(14, 6, 10, 8),
              child: Row(
                children: [
                  Expanded(
                    child: TextField(
                      controller: _commentCtrl,
                      style: const TextStyle(fontSize: 15, color: Color(0xFF1A1A1A)),
                      textInputAction: TextInputAction.send,
                      onSubmitted: (_) => _submitComment(),
                      decoration: InputDecoration(
                        hintText: _tamilKeyboardMode
                            ? s.commentPlaceholder
                            : 'Write a comment...',
                        hintStyle: const TextStyle(
                          color: Color(0xFF9E9E9E),
                          fontSize: 15,
                        ),
                        border: InputBorder.none,
                        enabledBorder: InputBorder.none,
                        focusedBorder: InputBorder.none,
                        filled: false,
                        contentPadding: const EdgeInsets.symmetric(vertical: 10),
                      ),
                    ),
                  ),
                  if (_commentCtrl.text.trim().isNotEmpty)
                    IconButton(
                      icon: const Icon(Icons.send_rounded, color: Color(0xFF1E88E5)),
                      onPressed: _submitComment,
                    ),
                  const SizedBox(width: 4),
                  // "அ | Aa" toggle pill
                  GestureDetector(
                    onTap: () => setState(() => _tamilKeyboardMode = !_tamilKeyboardMode),
                    child: Container(
                      padding: const EdgeInsets.all(2),
                      decoration: BoxDecoration(
                        color: const Color(0xFFF0F2F5),
                        borderRadius: BorderRadius.circular(20),
                        border: Border.all(color: const Color(0xFFD5DCE4)),
                      ),
                      child: Row(
                        children: [
                          Container(
                            width: 30,
                            height: 30,
                            decoration: BoxDecoration(
                              color: _tamilKeyboardMode
                                  ? const Color(0xFF2196F3)
                                  : Colors.transparent,
                              shape: BoxShape.circle,
                            ),
                            alignment: Alignment.center,
                            child: Text(
                              s.scriptChip,
                              style: TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w700,
                                color: _tamilKeyboardMode
                                    ? Colors.white
                                    : const Color(0xFF757575),
                              ),
                            ),
                          ),
                          Container(
                            width: 30,
                            height: 30,
                            decoration: BoxDecoration(
                              color: !_tamilKeyboardMode
                                  ? const Color(0xFF2196F3)
                                  : Colors.transparent,
                              shape: BoxShape.circle,
                            ),
                            alignment: Alignment.center,
                            child: Text(
                              'Aa',
                              style: TextStyle(
                                fontSize: 11.5,
                                fontWeight: FontWeight.w700,
                                color: !_tamilKeyboardMode
                                    ? Colors.white
                                    : const Color(0xFF757575),
                              ),
                            ),
                          ),
                        ],
                      ),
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

class _CommentItemTile extends StatelessWidget {
  final ShortNewsComment comment;
  final bool isFlagged;
  final VoidCallback onReply;
  final VoidCallback onCopy;
  final VoidCallback onReport;
  final VoidCallback onLike;

  const _CommentItemTile({
    required this.comment,
    required this.isFlagged,
    required this.onReply,
    required this.onCopy,
    required this.onReport,
    required this.onLike,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          CircleAvatar(
            radius: 21,
            backgroundColor: comment.avatarColor,
            child: Text(
              '${comment.indexNumber}',
              style: const TextStyle(
                color: Colors.white,
                fontWeight: FontWeight.w700,
                fontSize: 14,
              ),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.fromLTRB(14, 10, 14, 12),
                  decoration: BoxDecoration(
                    color: const Color(0xFFF3F4F6),
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        comment.author,
                        style: const TextStyle(
                          fontSize: 15,
                          fontWeight: FontWeight.w800,
                          color: Color(0xFF111111),
                        ),
                      ),
                      const SizedBox(height: 2),
                      Row(
                        children: [
                          const Icon(Icons.location_on, size: 12, color: Color(0xFF9E9E9E)),
                          const SizedBox(width: 2),
                          Text(
                            comment.location,
                            style: const TextStyle(
                              fontSize: 11.5,
                              color: Color(0xFF757575),
                            ),
                          ),
                        ],
                      ),
                      if (comment.replyTo != null) ...[
                        const SizedBox(height: 4),
                        Text(
                          '@${comment.replyTo}',
                          style: const TextStyle(
                            fontSize: 12,
                            color: Color(0xFF1E88E5),
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                      const SizedBox(height: 8),
                      Text(
                        comment.text,
                        style: const TextStyle(
                          fontSize: 15,
                          color: Color(0xFF212121),
                          height: 1.4,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 6),
                Row(
                  children: [
                    Text(
                      comment.timeAgo,
                      style: const TextStyle(fontSize: 12.5, color: Color(0xFF616161)),
                    ),
                    const Text('  •  ', style: TextStyle(color: Color(0xFF9E9E9E))),
                    InkWell(
                      onTap: onReply,
                      child: const Row(
                        children: [
                          Icon(Icons.reply, size: 15, color: Color(0xFF616161)),
                          SizedBox(width: 3),
                          Text(
                            'Reply',
                            style: TextStyle(
                              fontSize: 12.5,
                              fontWeight: FontWeight.w600,
                              color: Color(0xFF424242),
                            ),
                          ),
                        ],
                      ),
                    ),
                    const Spacer(),
                    InkWell(
                      onTap: onCopy,
                      child: const Padding(
                        padding: EdgeInsets.all(4),
                        child: Icon(Icons.copy_outlined, size: 16, color: Color(0xFFBDBDBD)),
                      ),
                    ),
                    const SizedBox(width: 10),
                    InkWell(
                      onTap: onReport,
                      child: Padding(
                        padding: const EdgeInsets.all(4),
                        child: Icon(
                          isFlagged ? Icons.flag_rounded : Icons.warning_amber_rounded,
                          size: 16,
                          color: isFlagged ? const Color(0xFFE53935) : const Color(0xFFBDBDBD),
                        ),
                      ),
                    ),
                    const SizedBox(width: 10),
                    InkWell(
                      onTap: onLike,
                      child: Row(
                        children: [
                          Icon(
                            comment.isLiked ? Icons.favorite : Icons.favorite_border,
                            size: 17,
                            color: comment.isLiked ? const Color(0xFFE53935) : const Color(0xFFBDBDBD),
                          ),
                          const SizedBox(width: 4),
                          Text(
                            '${comment.likes}',
                            style: const TextStyle(fontSize: 12.5, color: Color(0xFF616161)),
                          ),
                        ],
                      ),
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

import 'package:flutter/material.dart';
import '../../data/short_news_actions_service.dart';

/// Opens a full-page Share screen with real platform actions:
/// WhatsApp, Telegram, X, Email, Copy Link, Copy Full Text, and Save Card Locally.
Future<void> showTn24ShareSheet({
  required BuildContext context,
  required String title,
  required String summary,
  required String url,
  String? badgeLabel,
  GlobalKey? captureKey,
  String? downloadBaseName,
  Map<String, dynamic>? downloadMetadata,
}) {
  return Navigator.of(context).push<void>(
    MaterialPageRoute(
      builder: (_) => _Tn24SharePage(
        title: title,
        summary: summary,
        url: url,
        badgeLabel: badgeLabel,
        captureKey: captureKey,
        downloadBaseName: downloadBaseName,
        downloadMetadata: downloadMetadata,
      ),
    ),
  );
}

class _Tn24SharePage extends StatefulWidget {
  final String title;
  final String summary;
  final String url;
  final String? badgeLabel;
  final GlobalKey? captureKey;
  final String? downloadBaseName;
  final Map<String, dynamic>? downloadMetadata;

  const _Tn24SharePage({
    required this.title,
    required this.summary,
    required this.url,
    this.badgeLabel,
    this.captureKey,
    this.downloadBaseName,
    this.downloadMetadata,
  });

  @override
  State<_Tn24SharePage> createState() => _Tn24SharePageState();
}

class _Tn24SharePageState extends State<_Tn24SharePage> {
  bool _linkCopied = false;
  bool _textCopied = false;
  bool _saving = false;
  String? _savedPath;
  String? _statusMessage;

  String get _shareMessage {
    final cleanSummary = widget.summary.trim();
    return cleanSummary.isNotEmpty
        ? '${widget.title}\n\n$cleanSummary\n\n${widget.url}'
        : '${widget.title}\n\n${widget.url}';
  }

  Future<void> _copyLink() async {
    final ok = await ShortNewsActionsService.copyToClipboard(widget.url);
    if (!mounted) return;
    setState(() {
      _linkCopied = ok;
      _statusMessage = ok ? 'Link copied to clipboard' : 'Could not copy link';
    });
  }

  Future<void> _copyFullText() async {
    final ok = await ShortNewsActionsService.copyToClipboard(_shareMessage);
    if (!mounted) return;
    setState(() {
      _textCopied = ok;
      _statusMessage = ok ? 'Full story copied to clipboard' : 'Could not copy text';
    });
  }

  Future<void> _saveImage() async {
    if (_saving) return;
    setState(() {
      _saving = true;
      _statusMessage = null;
    });
    final res = await ShortNewsActionsService.saveMediaLocally(
      boundaryKey: widget.captureKey,
      baseFilename: widget.downloadBaseName ?? 'tn24_card',
      metadata: widget.downloadMetadata ??
          {
            'title': widget.title,
            'summary': widget.summary,
            'url': widget.url,
          },
    );
    if (!mounted) return;
    setState(() {
      _saving = false;
      _savedPath = res.success ? res.location : null;
      _statusMessage = res.success
          ? 'Saved locally: ${res.location}'
          : 'Unable to save file locally';
    });
  }

  @override
  Widget build(BuildContext context) {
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
          'Share',
          style: TextStyle(
            fontSize: 19,
            fontWeight: FontWeight.w800,
            color: Color(0xFF111111),
          ),
        ),
      ),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(20, 18, 20, 28),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Story/Video Preview Card
              Container(
                padding: const EdgeInsets.all(16),
                decoration: BoxDecoration(
                  color: const Color(0xFFF5F7FA),
                  borderRadius: BorderRadius.circular(14),
                  border: Border.all(color: const Color(0xFFE3E8EF)),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (widget.badgeLabel != null && widget.badgeLabel!.isNotEmpty) ...[
                      Container(
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                        decoration: BoxDecoration(
                          color: const Color(0xFF1E88E5).withValues(alpha: 0.12),
                          borderRadius: BorderRadius.circular(6),
                        ),
                        child: Text(
                          widget.badgeLabel!,
                          style: const TextStyle(
                            fontSize: 11,
                            fontWeight: FontWeight.w700,
                            color: Color(0xFF1565C0),
                          ),
                        ),
                      ),
                      const SizedBox(height: 10),
                    ],
                    Text(
                      widget.title,
                      style: const TextStyle(
                        fontSize: 17,
                        fontWeight: FontWeight.w800,
                        color: Color(0xFF1A1A1A),
                        height: 1.35,
                      ),
                    ),
                    if (widget.summary.trim().isNotEmpty) ...[
                      const SizedBox(height: 8),
                      Text(
                        widget.summary.trim(),
                        maxLines: 4,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 14,
                          color: Color(0xFF424242),
                          height: 1.5,
                        ),
                      ),
                    ],
                    const SizedBox(height: 10),
                    Text(
                      widget.url,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontSize: 12.5,
                        color: Color(0xFF1E88E5),
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
              ),

              const SizedBox(height: 28),
              const Text(
                'Share via',
                style: TextStyle(
                  fontSize: 15,
                  fontWeight: FontWeight.w700,
                  color: Color(0xFF616161),
                ),
              ),
              const SizedBox(height: 14),

              // Direct Share Apps Row
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceAround,
                children: [
                  _ShareTargetButton(
                    icon: Icons.chat_rounded,
                    label: 'WhatsApp',
                    bgColor: const Color(0xFF25D366),
                    onTap: () async {
                      final ok = await ShortNewsActionsService.shareToWhatsApp(_shareMessage);
                      if (!mounted) return;
                      if (!ok) {
                        await _copyFullText();
                      } else if (context.mounted) {
                        Navigator.of(context).pop();
                      }
                    },
                  ),
                  _ShareTargetButton(
                    icon: Icons.send_rounded,
                    label: 'Telegram',
                    bgColor: const Color(0xFF229ED9),
                    onTap: () async {
                      final ok = await ShortNewsActionsService.shareToTelegram(
                        url: widget.url,
                        text: widget.title,
                      );
                      if (!mounted) return;
                      if (!ok) {
                        await _copyFullText();
                      } else if (context.mounted) {
                        Navigator.of(context).pop();
                      }
                    },
                  ),
                  _ShareTargetButton(
                    icon: Icons.alternate_email_rounded,
                    label: 'X',
                    bgColor: const Color(0xFF111111),
                    onTap: () async {
                      final ok = await ShortNewsActionsService.shareToX(
                        url: widget.url,
                        text: widget.title,
                      );
                      if (!mounted) return;
                      if (!ok) {
                        await _copyFullText();
                      } else if (context.mounted) {
                        Navigator.of(context).pop();
                      }
                    },
                  ),
                  _ShareTargetButton(
                    icon: Icons.mail_outline_rounded,
                    label: 'Email',
                    bgColor: const Color(0xFFEA4335),
                    onTap: () async {
                      final ok = await ShortNewsActionsService.shareByEmail(
                        subject: widget.title,
                        body: _shareMessage,
                      );
                      if (!mounted) return;
                      if (!ok) {
                        await _copyFullText();
                      } else if (context.mounted) {
                        Navigator.of(context).pop();
                      }
                    },
                  ),
                ],
              ),

              const SizedBox(height: 28),
              const Divider(height: 1, color: Color(0xFFEEEEEE)),
              const SizedBox(height: 20),

              // Real Clipboard & Local Save Actions
              Row(
                children: [
                  Expanded(
                    child: OutlinedButton.icon(
                      key: const Key('share_copy_link_btn'),
                      onPressed: _copyLink,
                      icon: Icon(
                        _linkCopied ? Icons.check_rounded : Icons.link_rounded,
                        size: 18,
                        color: _linkCopied
                            ? const Color(0xFF2E7D32)
                            : const Color(0xFF1E88E5),
                      ),
                      label: Text(
                        _linkCopied ? 'Copied!' : 'Copy Link',
                        style: TextStyle(
                          fontWeight: FontWeight.w700,
                          color: _linkCopied
                              ? const Color(0xFF2E7D32)
                              : const Color(0xFF1E88E5),
                        ),
                      ),
                      style: OutlinedButton.styleFrom(
                        padding: const EdgeInsets.symmetric(vertical: 14),
                        side: BorderSide(
                          color: _linkCopied
                              ? const Color(0xFF2E7D32)
                              : const Color(0xFFBBDEFB),
                        ),
                        shape: RoundedRectangleBorder(
                          borderRadius: BorderRadius.circular(10),
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: OutlinedButton.icon(
                      key: const Key('share_copy_text_btn'),
                      onPressed: _copyFullText,
                      icon: Icon(
                        _textCopied ? Icons.check_rounded : Icons.copy_rounded,
                        size: 18,
                        color: _textCopied
                            ? const Color(0xFF2E7D32)
                            : const Color(0xFF424242),
                      ),
                      label: Text(
                        _textCopied ? 'Copied!' : 'Copy Text',
                        style: TextStyle(
                          fontWeight: FontWeight.w700,
                          color: _textCopied
                              ? const Color(0xFF2E7D32)
                              : const Color(0xFF424242),
                        ),
                      ),
                      style: OutlinedButton.styleFrom(
                        padding: const EdgeInsets.symmetric(vertical: 14),
                        side: const BorderSide(color: Color(0xFFD5DCE4)),
                        shape: RoundedRectangleBorder(
                          borderRadius: BorderRadius.circular(10),
                        ),
                      ),
                    ),
                  ),
                ],
              ),

              if (widget.downloadBaseName != null) ...[
                const SizedBox(height: 12),
                ElevatedButton.icon(
                  key: const Key('share_save_local_btn'),
                  onPressed: _saving ? null : _saveImage,
                  icon: _saving
                      ? const SizedBox(
                          width: 16,
                          height: 16,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: Colors.white,
                          ),
                        )
                      : Icon(
                          _savedPath != null
                              ? Icons.download_done_rounded
                              : Icons.download_rounded,
                          size: 19,
                        ),
                  label: Text(
                    _savedPath != null ? 'Saved Locally' : 'Save Card Locally',
                    style: const TextStyle(fontWeight: FontWeight.w700),
                  ),
                  style: ElevatedButton.styleFrom(
                    backgroundColor: _savedPath != null
                        ? const Color(0xFF2E7D32)
                        : const Color(0xFF1A1A1A),
                    foregroundColor: Colors.white,
                    elevation: 0,
                    padding: const EdgeInsets.symmetric(vertical: 14),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(10),
                    ),
                  ),
                ),
              ],

              if (_statusMessage != null) ...[
                const SizedBox(height: 14),
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
                  decoration: BoxDecoration(
                    color: const Color(0xFFE8F5E9),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Row(
                    children: [
                      const Icon(Icons.check_circle, size: 18, color: Color(0xFF2E7D32)),
                      const SizedBox(width: 8),
                      Expanded(
                        child: Text(
                          _statusMessage!,
                          style: const TextStyle(
                            fontSize: 13,
                            fontWeight: FontWeight.w600,
                            color: Color(0xFF1B5E20),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _ShareTargetButton extends StatelessWidget {
  final IconData icon;
  final String label;
  final Color bgColor;
  final VoidCallback onTap;

  const _ShareTargetButton({
    required this.icon,
    required this.label,
    required this.bgColor,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(12),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 4),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 54,
              height: 54,
              decoration: BoxDecoration(
                color: bgColor,
                shape: BoxShape.circle,
              ),
              child: Icon(icon, color: Colors.white, size: 26),
            ),
            const SizedBox(height: 8),
            Text(
              label,
              style: const TextStyle(
                fontSize: 12.5,
                fontWeight: FontWeight.w600,
                color: Color(0xFF424242),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

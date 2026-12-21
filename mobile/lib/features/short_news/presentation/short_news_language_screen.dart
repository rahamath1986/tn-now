import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../data/short_news_strings.dart';
import 'short_news_provider.dart';

class _LanguageOption {
  final String code;
  final String nativeName;
  final String englishName;
  final String glyph;
  final Color accentColor;
  final bool fullWidth;

  const _LanguageOption({
    required this.code,
    required this.nativeName,
    required this.englishName,
    required this.glyph,
    required this.accentColor,
    this.fullWidth = false,
  });
}

/// Screenshot 1: Multi-language onboarding selection screen.
/// Shows Telugu & Tamil as full-width hero cards, followed by a 2-column grid
/// of Kannada, Hindi, Marathi, Malayalam, Gujarati, and Bangla.
class ShortNewsLanguageScreen extends ConsumerWidget {
  final bool isOnboarding;

  const ShortNewsLanguageScreen({
    super.key,
    this.isOnboarding = false,
  });

  static const List<_LanguageOption> _languages = [
    _LanguageOption(
      code: 'te',
      nativeName: 'తెలుగు',
      englishName: 'Telugu',
      glyph: 'తె',
      accentColor: Color(0xFFF48FB1),
      fullWidth: true,
    ),
    _LanguageOption(
      code: 'ta',
      nativeName: 'தமிழ்',
      englishName: 'Tamil',
      glyph: 'த',
      accentColor: Color(0xFF7CB342),
      fullWidth: true,
    ),
    _LanguageOption(
      code: 'kn',
      nativeName: 'ಕನ್ನಡ',
      englishName: 'Kannada',
      glyph: 'ಕ',
      accentColor: Color(0xFF64B5F6),
    ),
    _LanguageOption(
      code: 'hi',
      nativeName: 'हिंदी',
      englishName: 'Hindi',
      glyph: 'हि',
      accentColor: Color(0xFFFFB74D),
    ),
    _LanguageOption(
      code: 'mr',
      nativeName: 'मराठी',
      englishName: 'Marathi',
      glyph: 'म',
      accentColor: Color(0xFFE080D8),
    ),
    _LanguageOption(
      code: 'ml',
      nativeName: 'മലയാളം',
      englishName: 'Malayalam',
      glyph: 'മ',
      accentColor: Color(0xFF5C8DAA),
    ),
    _LanguageOption(
      code: 'gu',
      nativeName: 'ગુજરાતી',
      englishName: 'Gujarati',
      glyph: 'ગ',
      accentColor: Color(0xFFD4C055),
    ),
    _LanguageOption(
      code: 'bn',
      nativeName: 'বাংলা',
      englishName: 'Bangla',
      glyph: 'বা',
      accentColor: Color(0xFF6EC1CC),
    ),
  ];

  void _onSelectLanguage(
    BuildContext context,
    WidgetRef ref,
    _LanguageOption option,
  ) {
    final notifier = ref.read(shortNewsProvider.notifier);
    notifier.setPreferredLanguage(
      code: option.code,
      englishName: option.englishName,
      nativeName: option.nativeName,
    );

    if (isOnboarding) {
      notifier.setShouldPromptLocation(true);
      context.go('/short-news');
    } else {
      Navigator.of(context).pop();
      final msg = '${option.nativeName} (${option.englishName}) — ${ShortNewsStrings.of(option.code).feedRefreshed}';
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final wideOptions = _languages.where((l) => l.fullWidth).toList();
    final gridOptions = _languages.where((l) => !l.fullWidth).toList();

    return Scaffold(
      backgroundColor: const Color(0xFFF2F3F5),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(20, 18, 20, 28),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Header row
              Row(
                children: [
                  if (!isOnboarding && Navigator.of(context).canPop()) ...[
                    IconButton(
                      icon: const Icon(Icons.arrow_back, color: Color(0xFF212121)),
                      onPressed: () => Navigator.of(context).pop(),
                      padding: EdgeInsets.zero,
                      constraints: const BoxConstraints(),
                    ),
                    const SizedBox(width: 12),
                  ],
                  Expanded(
                    child: Text(
                      s.chooseLanguageTitle,
                      style: const TextStyle(
                        fontSize: 21,
                        fontWeight: FontWeight.w800,
                        color: Color(0xFF1A1A1A),
                        letterSpacing: -0.2,
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 6),
              Text(
                s.chooseLanguageSubtitle,
                style: const TextStyle(
                  fontSize: 13.5,
                  color: Color(0xFF757575),
                ),
              ),
              const SizedBox(height: 22),

              // Full-width featured language cards (Telugu, Tamil)
              for (final option in wideOptions) ...[
                _LanguageWideCard(
                  option: option,
                  isSelected: state.preferredLanguageCode == option.code,
                  onTap: () => _onSelectLanguage(context, ref, option),
                ),
                const SizedBox(height: 16),
              ],

              const SizedBox(height: 6),

              // 2-column grid of remaining language cards
              GridView.builder(
                shrinkWrap: true,
                physics: const NeverScrollableScrollPhysics(),
                itemCount: gridOptions.length,
                gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                  crossAxisCount: 2,
                  crossAxisSpacing: 14,
                  mainAxisSpacing: 14,
                  childAspectRatio: 1.56,
                ),
                itemBuilder: (context, index) {
                  final option = gridOptions[index];
                  return _LanguageGridCard(
                    option: option,
                    isSelected: state.preferredLanguageCode == option.code,
                    onTap: () => _onSelectLanguage(context, ref, option),
                  );
                },
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _LanguageWideCard extends StatelessWidget {
  final _LanguageOption option;
  final bool isSelected;
  final VoidCallback onTap;

  const _LanguageWideCard({
    required this.option,
    required this.isSelected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return Material(
      color: Colors.white,
      elevation: isSelected ? 2.5 : 1.0,
      shadowColor: Colors.black.withValues(alpha: 0.10),
      borderRadius: BorderRadius.circular(8),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Container(
          height: 102,
          decoration: BoxDecoration(
            border: Border(
              bottom: BorderSide(color: option.accentColor, width: 4),
            ),
          ),
          padding: const EdgeInsets.symmetric(horizontal: 20),
          child: Row(
            children: [
              _DecorativeScriptGlyph(
                glyph: option.glyph,
                color: option.accentColor,
                size: 46,
              ),
              const SizedBox(width: 22),
              Text(
                option.nativeName,
                style: const TextStyle(
                  fontSize: 23,
                  fontWeight: FontWeight.w800,
                  color: Color(0xFF1A1A1A),
                ),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Text(
                  option.englishName,
                  style: const TextStyle(
                    fontSize: 16.5,
                    fontWeight: FontWeight.w500,
                    color: Color(0xFF424242),
                  ),
                ),
              ),
              if (isSelected)
                Icon(Icons.check_circle_rounded, color: option.accentColor, size: 22),
            ],
          ),
        ),
      ),
    );
  }
}

class _LanguageGridCard extends StatelessWidget {
  final _LanguageOption option;
  final bool isSelected;
  final VoidCallback onTap;

  const _LanguageGridCard({
    required this.option,
    required this.isSelected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return Material(
      color: Colors.white,
      elevation: isSelected ? 2.5 : 0.8,
      shadowColor: Colors.black.withValues(alpha: 0.10),
      borderRadius: BorderRadius.circular(8),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Container(
          decoration: BoxDecoration(
            border: Border(
              bottom: BorderSide(color: option.accentColor, width: 4),
            ),
          ),
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
          child: Row(
            children: [
              _DecorativeScriptGlyph(
                glyph: option.glyph,
                color: option.accentColor,
                size: 34,
              ),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      option.nativeName,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontSize: 16.5,
                        fontWeight: FontWeight.w700,
                        color: Color(0xFF212121),
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      option.englishName,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontSize: 12.5,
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
    );
  }
}

class _DecorativeScriptGlyph extends StatelessWidget {
  final String glyph;
  final Color color;
  final double size;

  const _DecorativeScriptGlyph({
    required this.glyph,
    required this.color,
    required this.size,
  });

  @override
  Widget build(BuildContext context) {
    final boxSize = size + 18;
    return SizedBox(
      width: boxSize,
      height: boxSize,
      child: Stack(
        alignment: Alignment.center,
        clipBehavior: Clip.none,
        children: [
          // Small left decorative dot
          Positioned(
            left: -2,
            top: boxSize * 0.44,
            child: Container(
              width: 6,
              height: 6,
              decoration: BoxDecoration(
                color: color.withValues(alpha: 0.45),
                shape: BoxShape.circle,
              ),
            ),
          ),
          // Small top-right sparkle cross
          Positioned(
            right: 0,
            top: 2,
            child: Icon(
              Icons.close_rounded,
              size: 13,
              color: color.withValues(alpha: 0.72),
            ),
          ),
          Text(
            glyph,
            style: TextStyle(
              fontSize: size,
              fontWeight: FontWeight.w600,
              color: color,
              height: 1.0,
            ),
          ),
        ],
      ),
    );
  }
}

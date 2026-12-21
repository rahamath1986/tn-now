import 'package:flutter/material.dart';
import '../../domain/short_news_models.dart';

class ShortNewsBrandBadge extends StatelessWidget {
  final double scale;

  const ShortNewsBrandBadge({super.key, this.scale = 1.0});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.symmetric(horizontal: 8 * scale, vertical: 4 * scale),
      decoration: BoxDecoration(
        color: Colors.black.withValues(alpha: 0.72),
        borderRadius: BorderRadius.circular(5 * scale),
        border: Border.all(
          color: const Color(0xFFFFB300).withValues(alpha: 0.55),
          width: 0.8,
        ),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          ClipOval(
            child: Image.asset(
              'assets/images/tn24_logo.png',
              width: 20 * scale,
              height: 20 * scale,
              fit: BoxFit.cover,
              errorBuilder: (_, __, ___) => Container(
                width: 18 * scale,
                height: 18 * scale,
                decoration: BoxDecoration(
                  color: const Color(0xFFF5A623),
                  borderRadius: BorderRadius.circular(3 * scale),
                ),
                alignment: Alignment.center,
                child: Icon(
                  Icons.article_rounded,
                  size: 12 * scale,
                  color: Colors.black87,
                ),
              ),
            ),
          ),
          SizedBox(width: 5 * scale),
          Text(
            'TN24',
            style: TextStyle(
              color: Colors.white,
              fontWeight: FontWeight.w800,
              fontSize: 12.5 * scale,
              letterSpacing: 0.6,
            ),
          ),
        ],
      ),
    );
  }
}

class ShortNewsArtwork extends StatelessWidget {
  final NewsVisualTheme theme;
  final String? location;
  final bool showBrandBadge;
  final bool compact;
  final bool fullBleedDark;

  const ShortNewsArtwork({
    super.key,
    required this.theme,
    this.location,
    this.showBrandBadge = true,
    this.compact = false,
    this.fullBleedDark = false,
  });

  @override
  Widget build(BuildContext context) {
    final spec = _themeSpec(theme);

    return ClipRect(
      child: Stack(
        fit: StackFit.expand,
        children: [
          // Rich multi-stop backdrop matching editorial photography tone
          DecoratedBox(
            decoration: BoxDecoration(
              gradient: LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
                colors: spec.colors,
              ),
            ),
          ),
          // Soft ambient light orbs for depth
          Positioned(
            right: compact ? -20 : -40,
            top: compact ? -20 : -35,
            child: Container(
              width: compact ? 90 : 210,
              height: compact ? 90 : 210,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: spec.accent.withValues(alpha: 0.22),
              ),
            ),
          ),
          Positioned(
            left: compact ? -15 : -30,
            bottom: compact ? -24 : -50,
            child: Container(
              width: compact ? 80 : 190,
              height: compact ? 80 : 190,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: Colors.white.withValues(alpha: 0.08),
              ),
            ),
          ),
          // Subtle diagonal editorial grid lines
          if (!compact)
            CustomPaint(
              painter: _EditorialPatternPainter(
                color: Colors.white.withValues(alpha: 0.05),
              ),
            ),
          // Center illustrative focal motif
          Center(
            child: theme == NewsVisualTheme.welcome && !compact
                ? _buildWelcomeArtwork()
                : _buildMotif(spec),
          ),
          // Bottom vignette for crisp text/badge legibility
          if (fullBleedDark)
            const DecoratedBox(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topCenter,
                  end: Alignment.bottomCenter,
                  colors: [
                    Color(0x66000000),
                    Color(0x11000000),
                    Color(0xCC000000),
                  ],
                  stops: [0.0, 0.45, 1.0],
                ),
              ),
            )
          else
            const DecoratedBox(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topCenter,
                  end: Alignment.bottomCenter,
                  colors: [
                    Colors.transparent,
                    Color(0x55000000),
                  ],
                  stops: [0.65, 1.0],
                ),
              ),
            ),
          // Optional subtle location pill on full cards
          if (!compact && !fullBleedDark && location != null && location!.isNotEmpty)
            Positioned(
              left: 12,
              bottom: 12,
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
                decoration: BoxDecoration(
                  color: Colors.black.withValues(alpha: 0.48),
                  borderRadius: BorderRadius.circular(14),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    const Icon(Icons.location_on, size: 12, color: Color(0xFFFFCA28)),
                    const SizedBox(width: 3),
                    Text(
                      location!,
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 11,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          // Top-right short video badge or bottom-right story badge
          if (showBrandBadge && !compact)
            Positioned(
              right: 10,
              bottom: fullBleedDark ? null : 10,
              top: fullBleedDark ? 48 : null,
              child: const ShortNewsBrandBadge(),
            ),
        ],
      ),
    );
  }

  Widget _buildWelcomeArtwork() {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 24),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Container(
                width: 58,
                height: 58,
                decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: const Color(0xFFF5A623), width: 3.5),
                  color: Colors.black.withValues(alpha: 0.4),
                ),
                child: const Icon(
                  Icons.newspaper_rounded,
                  color: Color(0xFFF5A623),
                  size: 32,
                ),
              ),
              const SizedBox(width: 14),
              const Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'TN24',
                    style: TextStyle(
                      color: Colors.white,
                      fontSize: 34,
                      fontWeight: FontWeight.w900,
                      letterSpacing: 1.5,
                      height: 1.0,
                    ),
                  ),
                  SizedBox(height: 3),
                  Text(
                    '#TamilNaduReadsTN24',
                    style: TextStyle(
                      color: Color(0xFFCCCCCC),
                      fontSize: 12,
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                ],
              ),
            ],
          ),
          const SizedBox(height: 18),
          const Text(
            'Tamil Nadu’s Short News App',
            style: TextStyle(
              color: Color(0xFFE0E0E0),
              fontSize: 16,
              fontWeight: FontWeight.w500,
              letterSpacing: 0.3,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildMotif(_ArtworkSpec spec) {
    final iconSize = compact ? 38.0 : (fullBleedDark ? 92.0 : 78.0);
    return Column(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        Container(
          width: compact ? 58 : (fullBleedDark ? 148 : 122),
          height: compact ? 58 : (fullBleedDark ? 148 : 122),
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: Colors.white.withValues(alpha: 0.14),
            border: Border.all(
              color: spec.accent.withValues(alpha: 0.5),
              width: compact ? 1.5 : 2.5,
            ),
          ),
          child: Icon(
            spec.icon,
            size: iconSize,
            color: Colors.white.withValues(alpha: 0.94),
          ),
        ),
        if (!compact && !fullBleedDark) ...[
          const SizedBox(height: 10),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
            decoration: BoxDecoration(
              color: Colors.black.withValues(alpha: 0.28),
              borderRadius: BorderRadius.circular(16),
            ),
            child: Text(
              spec.label,
              style: const TextStyle(
                color: Colors.white,
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                letterSpacing: 0.3,
              ),
            ),
          ),
        ],
      ],
    );
  }

  _ArtworkSpec _themeSpec(NewsVisualTheme theme) {
    switch (theme) {
      case NewsVisualTheme.welcome:
        return const _ArtworkSpec(
          colors: [Color(0xFF1A1A1A), Color(0xFF2D2518), Color(0xFF0E0E0E)],
          accent: Color(0xFFF5A623),
          icon: Icons.newspaper_rounded,
          label: 'TN24 SHORT NEWS',
        );
      case NewsVisualTheme.policeRescue:
        return const _ArtworkSpec(
          colors: [Color(0xFF2C3E50), Color(0xFF4B5C4E), Color(0xFF1C2833)],
          accent: Color(0xFFFFD54F),
          icon: Icons.shield_rounded,
          label: 'தமிழக காவல்துறை • BREAKING',
        );
      case NewsVisualTheme.riceMarket:
        return const _ArtworkSpec(
          colors: [Color(0xFF8D6E48), Color(0xFFC9A875), Color(0xFF6B4E2E)],
          accent: Color(0xFFFFE082),
          icon: Icons.grain_rounded,
          label: 'சந்தை விலை நிலவரம்',
        );
      case NewsVisualTheme.monsoonRain:
        return const _ArtworkSpec(
          colors: [Color(0xFF1A3A5C), Color(0xFF2A5B84), Color(0xFF0D2137)],
          accent: Color(0xFF4FC3F7),
          icon: Icons.thunderstorm_rounded,
          label: 'வானிலை எச்சரிக்கை',
        );
      case NewsVisualTheme.isroSpace:
        return const _ArtworkSpec(
          colors: [Color(0xFF0F2027), Color(0xFF203A43), Color(0xFF2C5364)],
          accent: Color(0xFFFF8A65),
          icon: Icons.rocket_launch_rounded,
          label: 'ISRO • குலசேகரப்பட்டினம்',
        );
      case NewsVisualTheme.goldMarket:
        return const _ArtworkSpec(
          colors: [Color(0xFF5A3B00), Color(0xFFAD7D1A), Color(0xFF3E2700)],
          accent: Color(0xFFFFE57F),
          icon: Icons.monetization_on_rounded,
          label: 'இன்றைய தங்கம் விலை',
        );
      case NewsVisualTheme.cricketStadium:
        return const _ArtworkSpec(
          colors: [Color(0xFF1B4332), Color(0xFF2D6A4F), Color(0xFF081C15)],
          accent: Color(0xFFFFCA28),
          icon: Icons.sports_cricket_rounded,
          label: 'சேப்பாக்கம் • CRICKET',
        );
      case NewsVisualTheme.metroRail:
        return const _ArtworkSpec(
          colors: [Color(0xFF0D47A1), Color(0xFF1976D2), Color(0xFF0A2A66)],
          accent: Color(0xFF64B5F6),
          icon: Icons.train_rounded,
          label: 'கோவை மெட்ரோ திட்டம்',
        );
      case NewsVisualTheme.templeLamp:
        return const _ArtworkSpec(
          colors: [Color(0xFF4A1A03), Color(0xFF8C3B0B), Color(0xFF240B00)],
          accent: Color(0xFFFFB74D),
          icon: Icons.local_fire_department_rounded,
          label: 'ஆன்மீகம் & பாரம்பரியம்',
        );
      case NewsVisualTheme.skincare:
        return const _ArtworkSpec(
          colors: [Color(0xFFB71C1C), Color(0xFFF57C00), Color(0xFFE65100)],
          accent: Color(0xFFFFE082),
          icon: Icons.spa_rounded,
          label: 'ஆரோக்கியக் குறிப்பு',
        );
      case NewsVisualTheme.mobileReview:
        return const _ArtworkSpec(
          colors: [Color(0xFF1F2933), Color(0xFF3E4C59), Color(0xFF12181E)],
          accent: Color(0xFF38BDF8),
          icon: Icons.smartphone_rounded,
          label: 'டிஜிட்டல் & சினிமா',
        );
      case NewsVisualTheme.herbalFire:
        return const _ArtworkSpec(
          colors: [Color(0xFF3B2415), Color(0xFF6E4325), Color(0xFF21130A)],
          accent: Color(0xFFFFAB40),
          icon: Icons.whatshot_rounded,
          label: 'வானவில் சிறப்பு',
        );
      case NewsVisualTheme.backPain:
        return const _ArtworkSpec(
          colors: [Color(0xFF8E0000), Color(0xFFFBC02D), Color(0xFFBF360C)],
          accent: Color(0xFFFFF176),
          icon: Icons.accessibility_new_rounded,
          label: 'உடற்பயிற்சி வழிகாட்டி',
        );
      case NewsVisualTheme.legalAlert:
        return const _ArtworkSpec(
          colors: [Color(0xFF263238), Color(0xFF455A64), Color(0xFF1C2428)],
          accent: Color(0xFFFFD54F),
          icon: Icons.gavel_rounded,
          label: 'சட்டம் & உரிமைகள்',
        );
      case NewsVisualTheme.wildlife:
        return const _ArtworkSpec(
          colors: [Color(0xFF1B5E20), Color(0xFF388E3C), Color(0xFF0D3310)],
          accent: Color(0xFFA5D6A7),
          icon: Icons.forest_rounded,
          label: 'நீலகிரி வனப்பகுதி',
        );
    }
  }
}

class _ArtworkSpec {
  final List<Color> colors;
  final Color accent;
  final IconData icon;
  final String label;

  const _ArtworkSpec({
    required this.colors,
    required this.accent,
    required this.icon,
    required this.label,
  });
}

class _EditorialPatternPainter extends CustomPainter {
  final Color color;

  const _EditorialPatternPainter({required this.color});

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..strokeWidth = 1.0;

    const spacing = 28.0;
    for (double x = -size.height; x < size.width + size.height; x += spacing) {
      canvas.drawLine(
        Offset(x, 0),
        Offset(x + size.height * 0.6, size.height),
        paint,
      );
    }
  }

  @override
  bool shouldRepaint(covariant _EditorialPatternPainter oldDelegate) =>
      oldDelegate.color != color;
}

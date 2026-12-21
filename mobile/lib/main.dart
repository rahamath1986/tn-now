import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'core/routing/app_router.dart';
import 'core/theme/app_theme.dart';
import 'features/short_news/presentation/short_news_provider.dart';

void main() {
  runApp(const ProviderScope(child: TNNowApp()));
}

class TNNowApp extends ConsumerWidget {
  const TNNowApp({super.key});
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final router = ref.watch(routerProvider);
    final nightMode = ref.watch(
      shortNewsProvider.select((s) => s.nightModeEnabled),
    );

    return MaterialApp.router(
      title: 'TN NOW',
      themeMode: nightMode ? ThemeMode.dark : ThemeMode.light,
      theme: AppTheme.lightTheme,
      darkTheme: AppTheme.darkTheme,
      routerConfig: router,
      debugShowCheckedModeBanner: false,
    );
  }
}

class SplashScreen extends ConsumerStatefulWidget {
  const SplashScreen({super.key});

  @override
  ConsumerState<SplashScreen> createState() => _SplashScreenState();
}

class _SplashScreenState extends ConsumerState<SplashScreen> {
  @override
  void initState() {
    super.initState();
    _startOnboardingFlow();
  }

  void _startOnboardingFlow() {
    Future.delayed(const Duration(seconds: 2), () {
      if (mounted) {
        // Launch into multi-language selection onboarding, then TN24 Short News feed
        context.go('/short-language');
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.white,
      body: SafeArea(
        child: Stack(
          children: [
            // Centered TN24 brand mark matching clean white splash layout
            Center(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Row(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.center,
                    children: [
                      // Official TN24 logo mark
                      ClipOval(
                        child: Image.asset(
                          'assets/images/tn24_logo.png',
                          width: 68,
                          height: 68,
                          fit: BoxFit.cover,
                          errorBuilder: (_, __, ___) => Container(
                            width: 68,
                            height: 68,
                            color: const Color(0xFF02071A),
                            alignment: Alignment.center,
                            child: const Text(
                              'TN24',
                              style: TextStyle(
                                color: Colors.white,
                                fontWeight: FontWeight.w800,
                                fontSize: 16,
                              ),
                            ),
                          ),
                        ),
                      ),
                      const SizedBox(width: 14),
                      Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: const [
                              Text(
                                'tn24news',
                                style: TextStyle(
                                  fontSize: 33,
                                  fontWeight: FontWeight.w600,
                                  color: Color(0xFF757575),
                                  letterSpacing: 0.4,
                                  height: 1.0,
                                ),
                              ),
                              SizedBox(width: 2),
                              Text(
                                '®',
                                style: TextStyle(
                                  fontSize: 13,
                                  fontWeight: FontWeight.w600,
                                  color: Color(0xFF757575),
                                ),
                              ),
                            ],
                          ),
                          const SizedBox(height: 4),
                          const Text(
                            '#TamilNaduReadsTN24',
                            style: TextStyle(
                              fontSize: 13.5,
                              fontWeight: FontWeight.w500,
                              color: Color(0xFF7E7E7E),
                              letterSpacing: 0.2,
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                  const SizedBox(height: 28),
                  // Soft elliptical floating shadow underneath brand mark
                  Container(
                    width: 240,
                    height: 20,
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(100),
                      boxShadow: [
                        BoxShadow(
                          color: Colors.black.withValues(alpha: 0.06),
                          blurRadius: 18,
                          spreadRadius: 2,
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),

            // Bottom trust tagline
            Positioned(
              left: 0,
              right: 0,
              bottom: 34,
              child: Text.rich(
                const TextSpan(
                  style: TextStyle(
                    fontSize: 16,
                    color: Color(0xFF6E6E6E),
                    fontWeight: FontWeight.w400,
                  ),
                  children: [
                    TextSpan(text: 'Trusted by '),
                    TextSpan(
                      text: 'Tamil Nadu',
                      style: TextStyle(
                        color: Color(0xFF1A1A1A),
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    TextSpan(text: ' readers'),
                  ],
                ),
                textAlign: TextAlign.center,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

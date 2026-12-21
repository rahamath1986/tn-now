import 'package:flutter/material.dart';

enum LocationPermissionChoice {
  whileUsingPrecise,
  whileUsingApproximate,
  onlyThisTimePrecise,
  onlyThisTimeApproximate,
  deny,
}

/// Screenshot 2: Android-style dark Location Permission dialog with
/// interactive Precise / Approximate circular map previews.
Future<LocationPermissionChoice?> showLocationPermissionDialog(
  BuildContext context, {
  String appName = 'TN24',
}) {
  return showDialog<LocationPermissionChoice>(
    context: context,
    barrierDismissible: false,
    barrierColor: Colors.black.withValues(alpha: 0.58),
    builder: (ctx) => _LocationPermissionDialog(appName: appName),
  );
}

class _LocationPermissionDialog extends StatefulWidget {
  final String appName;

  const _LocationPermissionDialog({required this.appName});

  @override
  State<_LocationPermissionDialog> createState() =>
      _LocationPermissionDialogState();
}

class _LocationPermissionDialogState extends State<_LocationPermissionDialog> {
  bool _isPrecise = true;

  @override
  Widget build(BuildContext context) {
    return Dialog(
      backgroundColor: const Color(0xFF23252B),
      insetPadding: const EdgeInsets.symmetric(horizontal: 26, vertical: 24),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(28)),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(22, 26, 22, 20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(
              Icons.location_on_outlined,
              color: Color(0xFFE3E5EC),
              size: 26,
            ),
            const SizedBox(height: 16),
            Text.rich(
              TextSpan(
                style: const TextStyle(
                  fontSize: 18,
                  color: Color(0xFFECEEF4),
                  height: 1.35,
                  fontWeight: FontWeight.w400,
                ),
                children: [
                  const TextSpan(text: 'Allow '),
                  TextSpan(
                    text: widget.appName,
                    style: const TextStyle(fontWeight: FontWeight.w700),
                  ),
                  const TextSpan(text: ' to access this\ndevice\'s location?'),
                ],
              ),
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 24),

            // Precise / Approximate circular map previews
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceEvenly,
              children: [
                _MapPrecisionOption(
                  label: 'Precise',
                  isSelected: _isPrecise,
                  isPrecise: true,
                  onTap: () => setState(() => _isPrecise = true),
                ),
                _MapPrecisionOption(
                  label: 'Approximate',
                  isSelected: !_isPrecise,
                  isPrecise: false,
                  onTap: () => setState(() => _isPrecise = false),
                ),
              ],
            ),

            const SizedBox(height: 24),
            _DialogActionButton(
              label: 'While using the app',
              onTap: () => Navigator.of(context).pop(
                _isPrecise
                    ? LocationPermissionChoice.whileUsingPrecise
                    : LocationPermissionChoice.whileUsingApproximate,
              ),
            ),
            const SizedBox(height: 6),
            _DialogActionButton(
              label: 'Only this time',
              onTap: () => Navigator.of(context).pop(
                _isPrecise
                    ? LocationPermissionChoice.onlyThisTimePrecise
                    : LocationPermissionChoice.onlyThisTimeApproximate,
              ),
            ),
            const SizedBox(height: 6),
            _DialogActionButton(
              label: "Don't allow",
              onTap: () => Navigator.of(context).pop(LocationPermissionChoice.deny),
            ),
          ],
        ),
      ),
    );
  }
}

class _MapPrecisionOption extends StatelessWidget {
  final String label;
  final bool isSelected;
  final bool isPrecise;
  final VoidCallback onTap;

  const _MapPrecisionOption({
    required this.label,
    required this.isSelected,
    required this.isPrecise,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
      child: Column(
        children: [
          AnimatedContainer(
            duration: const Duration(milliseconds: 160),
            width: 108,
            height: 108,
            padding: const EdgeInsets.all(2),
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              border: Border.all(
                color: isSelected
                    ? const Color(0xFF8AB4F8)
                    : Colors.transparent,
                width: 2.5,
              ),
            ),
            child: ClipOval(
              child: CustomPaint(
                painter: isPrecise
                    ? _PreciseMapPainter()
                    : _ApproximateMapPainter(),
              ),
            ),
          ),
          const SizedBox(height: 10),
          Text(
            label,
            style: TextStyle(
              fontSize: 13.5,
              fontWeight: isSelected ? FontWeight.w600 : FontWeight.w500,
              color: isSelected
                  ? const Color(0xFFECEEF4)
                  : const Color(0xFFBDC1C6),
            ),
          ),
        ],
      ),
    );
  }
}

class _DialogActionButton extends StatelessWidget {
  final String label;
  final VoidCallback onTap;

  const _DialogActionButton({
    required this.label,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: double.infinity,
      child: TextButton(
        onPressed: onTap,
        style: TextButton.styleFrom(
          foregroundColor: const Color(0xFF669DF6),
          padding: const EdgeInsets.symmetric(vertical: 12),
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(18)),
        ),
        child: Text(
          label,
          style: const TextStyle(
            fontSize: 15.5,
            fontWeight: FontWeight.w600,
            color: Color(0xFF66A3FF),
          ),
        ),
      ),
    );
  }
}

class _PreciseMapPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final bg = Paint()..color = const Color(0xFF3A3E45);
    canvas.drawRect(Offset.zero & size, bg);

    final block = Paint()..color = const Color(0xFF474C54);
    canvas.drawRect(Rect.fromLTWH(size.width * 0.56, size.height * 0.12, 18, 22), block);
    canvas.drawRect(Rect.fromLTWH(size.width * 0.22, size.height * 0.62, 24, 18), block);

    final road = Paint()
      ..color = const Color(0xFF8C929C)
      ..strokeWidth = 1.2;

    for (double t = 0.08; t < 1.0; t += 0.2) {
      canvas.drawLine(
        Offset(size.width * t, 0),
        Offset(size.width * (t + 0.18), size.height),
        road,
      );
      canvas.drawLine(
        Offset(0, size.height * t),
        Offset(size.width, size.height * (t - 0.12)),
        road,
      );
    }

    // Small POI dots
    canvas.drawCircle(
      Offset(size.width * 0.30, size.height * 0.34),
      2.6,
      Paint()..color = const Color(0xFFF5A623),
    );
    canvas.drawCircle(
      Offset(size.width * 0.68, size.height * 0.28),
      2.6,
      Paint()..color = const Color(0xFF4FC3F7),
    );

    // Subtle accuracy halo
    final center = Offset(size.width / 2, size.height * 0.52);
    canvas.drawCircle(
      center,
      14,
      Paint()..color = const Color(0xFF8AB4F8).withValues(alpha: 0.25),
    );

    // Blue teardrop pin
    final pinPath = Path()
      ..moveTo(center.dx, center.dy + 6)
      ..quadraticBezierTo(center.dx - 11, center.dy - 6, center.dx - 10, center.dy - 14)
      ..arcToPoint(
        Offset(center.dx + 10, center.dy - 14),
        radius: const Radius.circular(10),
        clockwise: true,
      )
      ..quadraticBezierTo(center.dx + 11, center.dy - 6, center.dx, center.dy + 6)
      ..close();
    canvas.drawPath(pinPath, Paint()..color = const Color(0xFF669DF6));
    canvas.drawCircle(
      Offset(center.dx, center.dy - 14),
      4.2,
      Paint()..color = const Color(0xFFE8F0FE),
    );
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}

class _ApproximateMapPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final bg = Paint()..color = const Color(0xFF282B30);
    canvas.drawRect(Offset.zero & size, bg);

    // Subtle urban blocks
    final grid = Paint()
      ..color = const Color(0xFF3E424A)
      ..strokeWidth = 1.0;
    for (double t = 0.12; t < 1.0; t += 0.18) {
      canvas.drawLine(Offset(0, size.height * t), Offset(size.width, size.height * t), grid);
      canvas.drawLine(Offset(size.width * t, 0), Offset(size.width * t, size.height), grid);
    }

    // Highway lines
    final hwy = Paint()
      ..color = const Color(0xFFE5C07B)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2.4;

    final p1 = Path()
      ..moveTo(0, size.height * 0.65)
      ..quadraticBezierTo(size.width * 0.45, size.height * 0.32, size.width, size.height * 0.56);
    canvas.drawPath(p1, hwy);

    final p2 = Path()
      ..moveTo(size.width * 0.25, 0)
      ..quadraticBezierTo(size.width * 0.4, size.height * 0.5, size.width * 0.62, size.height);
    canvas.drawPath(p2, hwy);

    final p3 = Path()
      ..moveTo(size.width * 0.72, 0)
      ..lineTo(size.width * 0.36, size.height);
    canvas.drawPath(
      p3,
      Paint()
        ..color = const Color(0xFFCFD8DC).withValues(alpha: 0.6)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.6,
    );

    // Highway shields
    _drawShield(canvas, Offset(size.width * 0.24, size.height * 0.56));
    _drawShield(canvas, Offset(size.width * 0.62, size.height * 0.74));
  }

  void _drawShield(Canvas canvas, Offset center) {
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        Rect.fromCenter(center: center, width: 10, height: 11),
        const Radius.circular(3),
      ),
      Paint()..color = const Color(0xFF4285F4),
    );
    canvas.drawRect(
      Rect.fromCenter(center: center.translate(0, -4), width: 10, height: 3),
      Paint()..color = const Color(0xFFEA4335),
    );
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}

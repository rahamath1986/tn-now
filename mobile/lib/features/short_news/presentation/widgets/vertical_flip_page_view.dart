import 'dart:math' as math;
import 'package:flutter/material.dart';

class VerticalFlipController {
  _VerticalFlipPageViewState? _state;

  void _attach(_VerticalFlipPageViewState state) => _state = state;
  void _detach() => _state = null;

  bool get hasClients => _state != null;

  void jumpToPage(int index) => _state?._jumpToPage(index);

  Future<void> animateToPage(
    int index, {
    Duration duration = const Duration(milliseconds: 360),
  }) async {
    await _state?._animateToPage(index, duration: duration);
  }
}

/// Screenshot 4: Authentic Way2News-style 3D vertical magazine/book flip transition.
/// Dragging up folds the bottom half of the current card upward over its top half
/// while revealing the bottom half of the next card underneath (and vice versa).
class VerticalFlipPageView extends StatefulWidget {
  final int itemCount;
  final int initialPage;
  final VerticalFlipController? controller;
  final ValueChanged<int>? onPageChanged;
  final IndexedWidgetBuilder itemBuilder;

  const VerticalFlipPageView({
    super.key,
    required this.itemCount,
    this.initialPage = 0,
    this.controller,
    this.onPageChanged,
    required this.itemBuilder,
  });

  @override
  State<VerticalFlipPageView> createState() => _VerticalFlipPageViewState();
}

class _VerticalFlipPageViewState extends State<VerticalFlipPageView>
    with SingleTickerProviderStateMixin {
  late int _currentIndex;
  int? _targetIndex;
  double _progress = 0.0; // 0..1 during drag or animation
  bool _flippingForward = true; // true = swipe up to next card, false = swipe down to prev
  double _dragAccumulated = 0.0;
  late final AnimationController _animController;
  double _animStart = 0.0;
  double _animEnd = 0.0;
  bool _commitOnComplete = false;

  @override
  void initState() {
    super.initState();
    _currentIndex = widget.initialPage.clamp(0, math.max(0, widget.itemCount - 1));
    widget.controller?._attach(this);

    _animController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 320),
    )..addListener(() {
        setState(() {
          _progress = _animStart + (_animEnd - _animStart) * _animController.value;
        });
      });

    _animController.addStatusListener((status) {
      if (status == AnimationStatus.completed) {
        if (_commitOnComplete && _targetIndex != null) {
          final next = _targetIndex!;
          setState(() {
            _currentIndex = next;
            _targetIndex = null;
            _progress = 0.0;
          });
          widget.onPageChanged?.call(next);
        } else {
          setState(() {
            _targetIndex = null;
            _progress = 0.0;
          });
        }
      }
    });
  }

  @override
  void didUpdateWidget(covariant VerticalFlipPageView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller?._detach();
      widget.controller?._attach(this);
    }
    if (_currentIndex >= widget.itemCount && widget.itemCount > 0) {
      _currentIndex = widget.itemCount - 1;
    }
  }

  @override
  void dispose() {
    widget.controller?._detach();
    _animController.dispose();
    super.dispose();
  }

  void _jumpToPage(int index) {
    if (widget.itemCount == 0) return;
    final clamped = index.clamp(0, widget.itemCount - 1);
    _animController.stop();
    setState(() {
      _currentIndex = clamped;
      _targetIndex = null;
      _progress = 0.0;
    });
    widget.onPageChanged?.call(clamped);
  }

  Future<void> _animateToPage(
    int index, {
    Duration duration = const Duration(milliseconds: 360),
  }) async {
    if (widget.itemCount == 0) return;
    final clamped = index.clamp(0, widget.itemCount - 1);
    if (clamped == _currentIndex) return;

    _animController.stop();
    _animController.duration = duration;
    _targetIndex = clamped;
    _flippingForward = clamped > _currentIndex;
    _animStart = 0.0;
    _animEnd = 1.0;
    _commitOnComplete = true;
    await _animController.forward(from: 0.0);
  }

  void _onDragStart(DragStartDetails details) {
    if (widget.itemCount <= 1) return;
    if (_animController.isAnimating) {
      _animController.stop();
    }
    _dragAccumulated = 0.0;
  }

  void _onDragUpdate(DragUpdateDetails details, double height) {
    if (widget.itemCount <= 1 || height <= 0) return;
    _dragAccumulated += details.primaryDelta ?? 0.0;

    final effectiveHeight = height * 0.72;
    if (_dragAccumulated < 0) {
      // Swiping UP -> flip forward to next card
      if (_currentIndex >= widget.itemCount - 1) return;
      setState(() {
        _flippingForward = true;
        _targetIndex = _currentIndex + 1;
        _progress = (-_dragAccumulated / effectiveHeight).clamp(0.0, 1.0);
      });
    } else if (_dragAccumulated > 0) {
      // Swiping DOWN -> flip backward to previous card
      if (_currentIndex <= 0) return;
      setState(() {
        _flippingForward = false;
        _targetIndex = _currentIndex - 1;
        _progress = (_dragAccumulated / effectiveHeight).clamp(0.0, 1.0);
      });
    }
  }

  void _onDragEnd(DragEndDetails details) {
    if (_targetIndex == null) return;
    final velocity = details.primaryVelocity ?? 0.0;
    final shouldCommit = _progress > 0.28 ||
        (_flippingForward && velocity < -450) ||
        (!_flippingForward && velocity > 450);

    _animController.duration = Duration(
      milliseconds: shouldCommit
          ? ((1.0 - _progress) * 320).round().clamp(140, 320)
          : (_progress * 260).round().clamp(120, 260),
    );
    _animStart = _progress;
    _animEnd = shouldCommit ? 1.0 : 0.0;
    _commitOnComplete = shouldCommit;
    _animController.forward(from: 0.0);
  }

  @override
  Widget build(BuildContext context) {
    if (widget.itemCount == 0) return const SizedBox.shrink();

    return LayoutBuilder(
      builder: (context, constraints) {
        final height = constraints.maxHeight;
        final currentWidget = KeyedSubtree(
          key: ValueKey('flip-card-$_currentIndex'),
          child: widget.itemBuilder(context, _currentIndex),
        );

        Widget content;
        if (_targetIndex == null || _progress <= 0.001) {
          content = currentWidget;
        } else {
          final targetWidget = KeyedSubtree(
            key: ValueKey('flip-card-$_targetIndex'),
            child: widget.itemBuilder(context, _targetIndex!),
          );
          content = _buildFlipStack(
            current: currentWidget,
            target: targetWidget,
            progress: _progress,
            forward: _flippingForward,
          );
        }

        return GestureDetector(
          behavior: HitTestBehavior.opaque,
          onVerticalDragStart: _onDragStart,
          onVerticalDragUpdate: (d) => _onDragUpdate(d, height),
          onVerticalDragEnd: _onDragEnd,
          child: content,
        );
      },
    );
  }

  /// Renders the 3D fold across the horizontal center crease matching Screenshot 4.
  Widget _buildFlipStack({
    required Widget current,
    required Widget target,
    required double progress,
    required bool forward,
  }) {
    final shadowAlpha = (math.sin(progress * math.pi) * 0.36).clamp(0.0, 0.36);

    if (forward) {
      // Swiping UP:
      // Static top half = current card's top half
      // Static bottom half = target card's bottom half (revealed underneath)
      // Folding flap = current bottom half (0..0.5) -> target top half (0.5..1)
      return Stack(
        fit: StackFit.expand,
        children: [
          _HalfClip(isTop: true, child: current),
          _HalfClip(
            isTop: false,
            child: Stack(
              fit: StackFit.expand,
              children: [
                target,
                // Subtle shadow cast onto revealed bottom card
                IgnorePointer(
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      gradient: LinearGradient(
                        begin: Alignment.topCenter,
                        end: Alignment.bottomCenter,
                        colors: [
                          Colors.black.withValues(alpha: shadowAlpha * 0.85),
                          Colors.transparent,
                        ],
                        stops: const [0.0, 0.45],
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
          if (progress <= 0.5)
            Transform(
              alignment: Alignment.center,
              transform: Matrix4.identity()
                ..setEntry(3, 2, 0.0012)
                ..rotateX(progress * math.pi),
              child: _HalfClip(
                isTop: false,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    current,
                    IgnorePointer(
                      child: ColoredBox(
                        color: Colors.black.withValues(alpha: progress * 0.45),
                      ),
                    ),
                  ],
                ),
              ),
            )
          else
            Transform(
              alignment: Alignment.center,
              transform: Matrix4.identity()
                ..setEntry(3, 2, 0.0012)
                ..rotateX(-(1.0 - progress) * math.pi),
              child: _HalfClip(
                isTop: true,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    target,
                    IgnorePointer(
                      child: ColoredBox(
                        color: Colors.black.withValues(alpha: (1.0 - progress) * 0.45),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          // Crisp horizontal crease line at midpoint
          Positioned.fill(
            child: IgnorePointer(
              child: Align(
                alignment: Alignment.center,
                child: Container(
                  height: 1.5,
                  color: Colors.black.withValues(alpha: shadowAlpha * 0.9),
                ),
              ),
            ),
          ),
        ],
      );
    } else {
      // Swiping DOWN (previous card):
      // Static top half = target card's top half (revealed underneath)
      // Static bottom half = current card's bottom half
      // Folding flap = current top half (0..0.5) -> target bottom half (0.5..1)
      return Stack(
        fit: StackFit.expand,
        children: [
          _HalfClip(isTop: false, child: current),
          _HalfClip(
            isTop: true,
            child: Stack(
              fit: StackFit.expand,
              children: [
                target,
                IgnorePointer(
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      gradient: LinearGradient(
                        begin: Alignment.bottomCenter,
                        end: Alignment.topCenter,
                        colors: [
                          Colors.black.withValues(alpha: shadowAlpha * 0.85),
                          Colors.transparent,
                        ],
                        stops: const [0.0, 0.45],
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
          if (progress <= 0.5)
            Transform(
              alignment: Alignment.center,
              transform: Matrix4.identity()
                ..setEntry(3, 2, 0.0012)
                ..rotateX(-progress * math.pi),
              child: _HalfClip(
                isTop: true,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    current,
                    IgnorePointer(
                      child: ColoredBox(
                        color: Colors.black.withValues(alpha: progress * 0.45),
                      ),
                    ),
                  ],
                ),
              ),
            )
          else
            Transform(
              alignment: Alignment.center,
              transform: Matrix4.identity()
                ..setEntry(3, 2, 0.0012)
                ..rotateX((1.0 - progress) * math.pi),
              child: _HalfClip(
                isTop: false,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    target,
                    IgnorePointer(
                      child: ColoredBox(
                        color: Colors.black.withValues(alpha: (1.0 - progress) * 0.45),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          Positioned.fill(
            child: IgnorePointer(
              child: Align(
                alignment: Alignment.center,
                child: Container(
                  height: 1.5,
                  color: Colors.black.withValues(alpha: shadowAlpha * 0.9),
                ),
              ),
            ),
          ),
        ],
      );
    }
  }
}

class _HalfClip extends StatelessWidget {
  final bool isTop;
  final Widget child;

  const _HalfClip({
    required this.isTop,
    required this.child,
  });

  @override
  Widget build(BuildContext context) {
    return ClipRect(
      clipper: _HalfClipper(isTop: isTop),
      child: child,
    );
  }
}

class _HalfClipper extends CustomClipper<Rect> {
  final bool isTop;

  const _HalfClipper({required this.isTop});

  @override
  Rect getClip(Size size) {
    final half = size.height / 2;
    return isTop
        ? Rect.fromLTWH(0, 0, size.width, half)
        : Rect.fromLTWH(0, half, size.width, size.height - half);
  }

  @override
  bool shouldReclip(covariant _HalfClipper oldClipper) => oldClipper.isTop != isTop;
}

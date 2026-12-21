import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/short_news_demo_data.dart';
import '../data/short_news_strings.dart';
import '../domain/short_news_models.dart';
import 'short_news_provider.dart';
import 'widgets/location_permission_dialog.dart';

/// Screenshot 6: Location Picker with selected district chip, search, format legend,
/// and "லொகேஷனை அனுமதி" GPS auto-detect button.
class ShortNewsLocationScreen extends ConsumerStatefulWidget {
  const ShortNewsLocationScreen({super.key});

  @override
  ConsumerState<ShortNewsLocationScreen> createState() =>
      _ShortNewsLocationScreenState();
}

class _ShortNewsLocationScreenState
    extends ConsumerState<ShortNewsLocationScreen> {
  final TextEditingController _searchCtrl = TextEditingController();
  bool _showSuggestions = false;

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  List<ShortNewsLocation> get _filteredLocations {
    final q = _searchCtrl.text.trim().toLowerCase();
    if (q.isEmpty) return ShortNewsDemoData.locations;
    final isNumeric = RegExp(r'^\d+$').hasMatch(q);
    return ShortNewsDemoData.locations.where((loc) {
      if (isNumeric) {
        return loc.pincode.startsWith(q) || loc.pincode.contains(q);
      }
      return loc.name.toLowerCase().contains(q) ||
          loc.tamilName.toLowerCase().contains(q) ||
          loc.district.toLowerCase().contains(q) ||
          loc.locality.toLowerCase().contains(q) ||
          loc.pincode.contains(q);
    }).toList();
  }

  void _selectLocation(ShortNewsLocation loc) {
    ref.read(shortNewsProvider.notifier).setLocation(loc, openLocalTab: true);
    Navigator.of(context).pop();
    final pinInfo = loc.pincode.isNotEmpty ? ' • ${loc.pincode}' : '';
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(
          'Local news updated: ${loc.tamilName} (${loc.name}$pinInfo)',
        ),
      ),
    );
  }

  Future<void> _simulateGPS() async {
    final choice = await showLocationPermissionDialog(context, appName: 'TN24');
    if (!mounted) return;
    if (choice == null || choice == LocationPermissionChoice.deny) {
      ref.read(shortNewsProvider.notifier).applyLocationPermission(granted: false);
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Location permission denied. Select a district manually.')),
      );
      return;
    }

    final isPrecise = choice == LocationPermissionChoice.whileUsingPrecise ||
        choice == LocationPermissionChoice.onlyThisTimePrecise;
    const chennai = ShortNewsLocation(
      name: 'Chennai',
      tamilName: 'சென்னை',
      typeCode: 'D',
      district: 'Chennai',
    );
    final notifier = ref.read(shortNewsProvider.notifier);
    notifier.applyLocationPermission(granted: true, precise: isPrecise);
    notifier.setLocation(chennai);
    Navigator.of(context).pop();
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(
          'GPS detected (${isPrecise ? 'Precise' : 'Approximate'}): சென்னை (Chennai)',
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(shortNewsProvider);
    final s = ShortNewsStrings.of(state.language);
    final selected = state.selectedLocation;

    return Scaffold(
      backgroundColor: Colors.white,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0.6,
        surfaceTintColor: Colors.white,
        automaticallyImplyLeading: false,
        title: Text(
          s.locationTitle,
          style: const TextStyle(
            fontSize: 16.5,
            fontWeight: FontWeight.w800,
            color: Color(0xFF1A1A1A),
          ),
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.close, color: Color(0xFF757575)),
            onPressed: () => Navigator.of(context).pop(),
          ),
        ],
      ),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(22, 22, 22, 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                s.locationPrompt,
                style: const TextStyle(
                  fontSize: 16,
                  fontWeight: FontWeight.w700,
                  color: Color(0xFF212121),
                  height: 1.45,
                ),
              ),
              const SizedBox(height: 22),

              // Search box with blue selected chip (Screenshot 6)
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: const Color(0xFFD5DCE4), width: 1.2),
                ),
                child: Row(
                  children: [
                    const Icon(Icons.location_on, color: Color(0xFF9E9E9E), size: 22),
                    const SizedBox(width: 8),
                    if (!_showSuggestions)
                      Container(
                        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 7),
                        decoration: BoxDecoration(
                          color: const Color(0xFF2196F3),
                          borderRadius: BorderRadius.circular(6),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Text(
                              selected.name,
                              style: const TextStyle(
                                color: Colors.white,
                                fontWeight: FontWeight.w600,
                                fontSize: 14,
                              ),
                            ),
                            const SizedBox(width: 8),
                            InkWell(
                              onTap: () => setState(() => _showSuggestions = true),
                              child: const Icon(Icons.close, color: Colors.white, size: 16),
                            ),
                          ],
                        ),
                      ),
                    Expanded(
                      child: TextField(
                        controller: _searchCtrl,
                        style: const TextStyle(color: Color(0xFF1A1A1A), fontSize: 14.5),
                        onTap: () => setState(() => _showSuggestions = true),
                        onChanged: (_) => setState(() => _showSuggestions = true),
                        decoration: InputDecoration(
                          hintText: _showSuggestions ? s.searchDistrictHint : '',
                          border: InputBorder.none,
                          enabledBorder: InputBorder.none,
                          focusedBorder: InputBorder.none,
                          filled: false,
                          isDense: true,
                          contentPadding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
                        ),
                      ),
                    ),
                    IconButton(
                      icon: const Icon(Icons.search_rounded, color: Color(0xFF757575)),
                      onPressed: () => setState(() => _showSuggestions = true),
                      padding: EdgeInsets.zero,
                      constraints: const BoxConstraints(),
                    ),
                  ],
                ),
              ),

              const SizedBox(height: 10),
              Text(
                s.locationFormatLegend,
                style: const TextStyle(
                  fontSize: 12,
                  color: Color(0xFF757575),
                  height: 1.4,
                ),
                textAlign: TextAlign.center,
              ),

              // Interactive District / Taluk List when searching or changing chip
              if (_showSuggestions) ...[
                const SizedBox(height: 14),
                Container(
                  constraints: const BoxConstraints(maxHeight: 240),
                  decoration: BoxDecoration(
                    borderRadius: BorderRadius.circular(10),
                    border: Border.all(color: const Color(0xFFE0E0E0)),
                  ),
                  child: Material(
                    color: const Color(0xFFFAFAFA),
                    borderRadius: BorderRadius.circular(9),
                    clipBehavior: Clip.antiAlias,
                    child: _filteredLocations.isEmpty
                        ? const Padding(
                            padding: EdgeInsets.all(16),
                            child: Text(
                              'No matching city or locality found for this PIN / search.',
                              style: TextStyle(fontSize: 13.5, color: Color(0xFF757575)),
                              textAlign: TextAlign.center,
                            ),
                          )
                        : ListView.separated(
                      shrinkWrap: true,
                      itemCount: _filteredLocations.length,
                      separatorBuilder: (_, __) => const Divider(height: 1),
                      itemBuilder: (context, index) {
                        final loc = _filteredLocations[index];
                        final localityText = loc.locality.isNotEmpty
                            ? ' • ${loc.locality}'
                            : '';
                        return ListTile(
                          dense: true,
                          leading: const Icon(Icons.location_on_outlined,
                              color: Color(0xFF1E88E5), size: 20),
                          title: Row(
                            children: [
                              Expanded(
                                child: Text(
                                  '${loc.tamilName} (${loc.name})',
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: const TextStyle(
                                    color: Color(0xFF212121),
                                    fontWeight: FontWeight.w600,
                                    fontSize: 14,
                                  ),
                                ),
                              ),
                              if (loc.pincode.isNotEmpty) ...[
                                const SizedBox(width: 6),
                                Container(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 6,
                                    vertical: 2,
                                  ),
                                  decoration: BoxDecoration(
                                    color: const Color(0xFFE3F2FD),
                                    borderRadius: BorderRadius.circular(5),
                                  ),
                                  child: Text(
                                    loc.pincode,
                                    style: const TextStyle(
                                      fontSize: 11,
                                      fontWeight: FontWeight.w700,
                                      color: Color(0xFF1565C0),
                                    ),
                                  ),
                                ),
                              ],
                            ],
                          ),
                          subtitle: Text(
                            '${loc.district} (${loc.typeCode})$localityText',
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(fontSize: 11.5, color: Color(0xFF616161)),
                          ),
                          onTap: () => _selectLocation(loc),
                        );
                      },
                    ),
                  ),
                ),
              ],

              const SizedBox(height: 28),
              // "or" divider (Screenshot 6)
              Row(
                children: [
                  const Expanded(child: Divider(color: Color(0xFFE0E0E0))),
                  Container(
                    margin: const EdgeInsets.symmetric(horizontal: 10),
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
                    decoration: BoxDecoration(
                      color: const Color(0xFFE0E0E0),
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: Text(
                      s.orLabel,
                      style: const TextStyle(fontSize: 12, color: Color(0xFF616161)),
                    ),
                  ),
                  const Expanded(child: Divider(color: Color(0xFFE0E0E0))),
                ],
              ),
              const SizedBox(height: 28),

              Text(
                s.gpsPrompt,
                style: const TextStyle(
                  fontSize: 16,
                  fontWeight: FontWeight.w700,
                  color: Color(0xFF212121),
                  height: 1.45,
                ),
              ),
              const SizedBox(height: 22),

              // Blue GPS Button (Screenshot 6)
              ElevatedButton.icon(
                onPressed: _simulateGPS,
                icon: const Icon(Icons.my_location_rounded, color: Colors.white, size: 22),
                label: Text(
                  s.allowLocation,
                  style: const TextStyle(
                    fontSize: 16.5,
                    fontWeight: FontWeight.w700,
                    color: Colors.white,
                  ),
                ),
                style: ElevatedButton.styleFrom(
                  backgroundColor: const Color(0xFF2196F3),
                  padding: const EdgeInsets.symmetric(vertical: 15),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(6),
                  ),
                  elevation: 0,
                ),
              ),
              const SizedBox(height: 22),
              Material(
                color: const Color(0xFFF5F8FC),
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(10),
                  side: const BorderSide(color: Color(0xFFDCE6F2)),
                ),
                clipBehavior: Clip.antiAlias,
                child: SwitchListTile(
                  value: state.prioritizeLocalNews,
                  activeThumbColor: const Color(0xFF1E88E5),
                  title: const Text(
                    'Prioritize local news first',
                    style: TextStyle(
                      fontSize: 14.5,
                      fontWeight: FontWeight.w700,
                      color: Color(0xFF1A1A1A),
                    ),
                  ),
                  subtitle: Text(
                    selected.pincode.isNotEmpty
                        ? '${selected.name} • ${selected.locality} (${selected.pincode})'
                        : '${selected.name} (${selected.district})',
                    style: const TextStyle(fontSize: 12.5, color: Color(0xFF616161)),
                  ),
                  onChanged: (val) =>
                      ref.read(shortNewsProvider.notifier).setLocalNewsPreference(val),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

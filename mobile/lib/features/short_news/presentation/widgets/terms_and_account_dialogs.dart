import 'package:flutter/material.dart';

/// Full-page "Agree Terms & conditions" screen with
/// clickable Terms & Conditions / Privacy Policy links and full-width black Accept button.
Future<bool> showTermsAndConditionsSheet(BuildContext context) async {
  final accepted = await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (_) => const _TermsAndConditionsPage(),
    ),
  );
  return accepted ?? false;
}

class _TermsAndConditionsPage extends StatelessWidget {
  const _TermsAndConditionsPage();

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
          onPressed: () => Navigator.of(context).pop(false),
        ),
        title: const Text(
          'Agree Terms & conditions',
          style: TextStyle(
            fontSize: 18,
            fontWeight: FontWeight.w800,
            color: Color(0xFF0A0A0A),
          ),
        ),
      ),
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(24, 32, 24, 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Spacer(),
              Container(
                padding: const EdgeInsets.all(24),
                decoration: BoxDecoration(
                  color: const Color(0xFFF7F9FC),
                  borderRadius: BorderRadius.circular(16),
                  border: Border.all(color: const Color(0xFFE3E8EF)),
                ),
                child: Column(
                  children: [
                    const Icon(
                      Icons.verified_user_outlined,
                      size: 48,
                      color: Color(0xFF1E88E5),
                    ),
                    const SizedBox(height: 18),
                    const Text(
                      'I have read and agree to',
                      textAlign: TextAlign.center,
                      style: TextStyle(
                        fontSize: 16,
                        color: Color(0xFF212121),
                      ),
                    ),
                    const SizedBox(height: 8),
                    Wrap(
                      alignment: WrapAlignment.center,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      spacing: 4,
                      children: [
                        GestureDetector(
                          onTap: () => _showLegalDialog(
                            context,
                            title: 'Terms & Conditions',
                            body:
                                'By using TN24 Short News (Demo), you agree to browse responsibly, '
                                'avoid posting misleading or harmful content, and respect local community guidelines.',
                          ),
                          child: const Text(
                            'Terms & Conditions',
                            style: TextStyle(
                              fontSize: 16,
                              color: Color(0xFF1E88E5),
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                        const Text(
                          'and',
                          style: TextStyle(fontSize: 16, color: Color(0xFF212121)),
                        ),
                        GestureDetector(
                          onTap: () => _showLegalDialog(
                            context,
                            title: 'Privacy Policy',
                            body:
                                'This demo app stores all preferences, bookmarks, and sample account '
                                'selections strictly in memory. No personal data is transmitted externally.',
                          ),
                          child: const Text(
                            'Privacy Policy.',
                            style: TextStyle(
                              fontSize: 16,
                              color: Color(0xFF1E88E5),
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
              const Spacer(),
              SizedBox(
                width: double.infinity,
                height: 52,
                child: ElevatedButton(
                  onPressed: () => Navigator.of(context).pop(true),
                  style: ElevatedButton.styleFrom(
                    backgroundColor: const Color(0xFF000000),
                    foregroundColor: Colors.white,
                    elevation: 0,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(8),
                    ),
                  ),
                  child: const Text(
                    'Accept',
                    style: TextStyle(
                      fontSize: 17.5,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

void _showLegalDialog(
  BuildContext context, {
  required String title,
  required String body,
}) {
  showDialog<void>(
    context: context,
    builder: (ctx) => AlertDialog(
      backgroundColor: Colors.white,
      title: Text(
        title,
        style: const TextStyle(color: Color(0xFF111111), fontWeight: FontWeight.w800),
      ),
      content: Text(
        body,
        style: const TextStyle(color: Color(0xFF424242), height: 1.5),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(ctx).pop(),
          child: const Text('Close'),
        ),
      ],
    ),
  );
}

const String _addAccountSentinel = '__add_account__';

/// Full "Choose an account" dialog listing device-provided emails (if available)
/// plus "Add account" manual entry, Cancel, and OK button.
Future<String?> showChooseAccountDialog(
  BuildContext context, {
  List<String> demoAccounts = const [
    'reader@tn24.in',
    'arun.kumar@example.com',
    'tamil.news@tn24.in',
  ],
  String? currentEmail,
  String? helperNote,
}) async {
  final picked = await showDialog<String>(
    context: context,
    builder: (ctx) => _ChooseAccountDialog(
      accounts: demoAccounts,
      initialSelected: currentEmail,
      helperNote: helperNote,
    ),
  );

  if (picked == _addAccountSentinel && context.mounted) {
    return _showAddAccountEmailDialog(context);
  }
  return picked;
}

class _ChooseAccountDialog extends StatefulWidget {
  final List<String> accounts;
  final String? initialSelected;
  final String? helperNote;

  const _ChooseAccountDialog({
    required this.accounts,
    this.initialSelected,
    this.helperNote,
  });

  @override
  State<_ChooseAccountDialog> createState() => _ChooseAccountDialogState();
}

class _ChooseAccountDialogState extends State<_ChooseAccountDialog> {
  String? _selected;

  @override
  void initState() {
    super.initState();
    _selected = widget.initialSelected;
  }

  @override
  Widget build(BuildContext context) {
    final canConfirm = _selected != null && _selected!.isNotEmpty;

    return Dialog(
      backgroundColor: const Color(0xFFEEF1F6),
      insetPadding: const EdgeInsets.symmetric(horizontal: 28, vertical: 24),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(28)),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(22, 24, 16, 14),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Text(
              'Choose an account',
              style: TextStyle(
                fontSize: 22,
                fontWeight: FontWeight.w700,
                color: Color(0xFF1A1C1E),
              ),
            ),
            if (widget.helperNote != null && widget.helperNote!.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                widget.helperNote!,
                style: const TextStyle(
                  fontSize: 12.5,
                  color: Color(0xFF5F6368),
                  height: 1.35,
                ),
              ),
            ],
            const SizedBox(height: 12),
            Flexible(
              child: ListView(
                shrinkWrap: true,
                children: [
                  for (final email in widget.accounts)
                    _AccountRadioRow(
                      label: email,
                      selected: _selected == email,
                      onTap: () => setState(() => _selected = email),
                    ),
                  _AccountRadioRow(
                    label: 'Add account',
                    selected: _selected == _addAccountSentinel,
                    onTap: () => setState(() => _selected = _addAccountSentinel),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 8),
            Row(
              mainAxisAlignment: MainAxisAlignment.end,
              children: [
                TextButton(
                  onPressed: () => Navigator.of(context).pop(),
                  child: const Text(
                    'Cancel',
                    style: TextStyle(
                      fontSize: 15,
                      fontWeight: FontWeight.w600,
                      color: Color(0xFF1A73E8),
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                TextButton(
                  onPressed: canConfirm
                      ? () => Navigator.of(context).pop(_selected)
                      : null,
                  child: Text(
                    'OK',
                    style: TextStyle(
                      fontSize: 15,
                      fontWeight: FontWeight.w600,
                      color: canConfirm
                          ? const Color(0xFF1A73E8)
                          : const Color(0xFF9AA0A6),
                    ),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _AccountRadioRow extends StatelessWidget {
  final String label;
  final bool selected;
  final VoidCallback onTap;

  const _AccountRadioRow({
    required this.label,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(10),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 11, horizontal: 2),
        child: Row(
          children: [
            Expanded(
              child: Text(
                label,
                style: const TextStyle(
                  fontSize: 16,
                  fontWeight: FontWeight.w400,
                  color: Color(0xFF1F2328),
                  height: 1.3,
                ),
              ),
            ),
            const SizedBox(width: 12),
            Container(
              width: 22,
              height: 22,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                border: Border.all(
                  color: selected
                      ? const Color(0xFF1A73E8)
                      : const Color(0xFF49454F),
                  width: 2,
                ),
              ),
              alignment: Alignment.center,
              child: selected
                  ? Container(
                      width: 11,
                      height: 11,
                      decoration: const BoxDecoration(
                        color: Color(0xFF1A73E8),
                        shape: BoxShape.circle,
                      ),
                    )
                  : null,
            ),
          ],
        ),
      ),
    );
  }
}

Future<String?> _showAddAccountEmailDialog(BuildContext context) {
  final ctrl = TextEditingController();
  return showDialog<String>(
    context: context,
    builder: (ctx) => AlertDialog(
      backgroundColor: const Color(0xFFEEF1F6),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(24)),
      title: const Text(
        'Add account',
        style: TextStyle(color: Color(0xFF1A1C1E), fontWeight: FontWeight.w700),
      ),
      content: TextField(
        controller: ctrl,
        keyboardType: TextInputType.emailAddress,
        autofocus: true,
        style: const TextStyle(color: Color(0xFF1A1C1E)),
        decoration: const InputDecoration(
          hintText: 'Enter email address',
          border: OutlineInputBorder(),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(ctx).pop(),
          child: const Text('Cancel'),
        ),
        TextButton(
          onPressed: () {
            final value = ctrl.text.trim();
            if (value.isNotEmpty) {
              Navigator.of(ctx).pop(value);
            }
          },
          child: const Text('Add'),
        ),
      ],
    ),
  );
}

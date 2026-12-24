import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import 'composer.dart';

enum Pick { phone, computer, both }

/// One draft was changed here and somewhere else. Nothing is thrown away before the person chose.
class VersionsPage extends StatefulWidget {
  const VersionsPage(this.post, {super.key, required this.changedAt});

  final Composer post;
  final DateTime changedAt;

  @override
  State<VersionsPage> createState() => _VersionsPageState();
}

class _VersionsPageState extends State<VersionsPage> {
  bool _phone = true;

  @override
  Widget build(BuildContext context) {
    final t = context.t, post = widget.post, raw = post.theirs!;
    final other = Composer(post.api, post.workspaceId)..look(raw);
    String text(Composer p) => p.parts.map((x) => x.text).join('\n\n').trim();
    final mine = text(post), theirs = text(other);
    final (a, b) = differences(mine, theirs);
    return PmPage(
      bar: NavBar(title: t.twoVersions),
      gap: 14,
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 10,
        children: [
          BigButton(
            _phone ? t.usePhoneVersion : t.useOtherVersion,
            onTap: () => Navigator.of(context).pop(_phone ? Pick.phone : Pick.computer),
          ),
          BigButton(t.keepBoth, kind: Kind.soft, onTap: () => Navigator.of(context).pop(Pick.both)),
        ],
      ),
      children: [
        Text(t.twoVersionsText, style: Ty.body.on(context.c.ink2)),
        _Version(
          icon: 'smartphone',
          name: t.onThisPhone,
          when: context.dayAndTime(widget.changedAt),
          text: a,
          post: post,
          other: other,
          on: _phone,
          onTap: () => setState(() => _phone = true),
        ),
        _Version(
          icon: 'laptop',
          name: t.otherVersion,
          when: context.dayAndTime(Post.of(raw).updatedAt),
          text: b,
          post: other,
          other: post,
          on: !_phone,
          onTap: () => setState(() => _phone = false),
        ),
      ],
    );
  }
}

class _Version extends StatelessWidget {
  const _Version({
    required this.icon,
    required this.name,
    required this.when,
    required this.text,
    required this.post,
    required this.other,
    required this.on,
    required this.onTap,
  });

  final String icon, name, when;
  final List<(String, bool)> text;
  final Composer post, other;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, media = [for (final p in post.parts) ...p.media];
    final besides = [
      if (post.mediaMark != other.mediaMark) t.photoCount(media.length),
      if (!_same(post.channels, other.channels)) t.channelCount(post.channels.length),
      if (post.at != null && other.at?.isAtSameMomentAs(post.at!) != true)
        context.dayAndTime(post.at!),
    ];
    return Semantics(
      selected: on,
      child: Press(
        onTap: onTap,
        child: AnimatedContainer(
          duration: Motion.tab,
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: on ? c.soft : c.card,
            borderRadius: BorderRadius.circular(Radii.l),
            border: Border.all(color: on ? c.brand : c.card, width: 2),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 12,
            children: [
              Row(
                spacing: 12,
                children: [
                  IconTile(icon, color: c.brandText, ground: on ? c.card : c.soft),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          name,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: Ty.bodyS.on(c.ink),
                        ),
                        Text(when, style: Ty.cap.on(c.ink3)),
                      ],
                    ),
                  ),
                  Tick(on),
                ],
              ),
              Text.rich(
                TextSpan(
                  children: [
                    if (text.isEmpty) TextSpan(text: t.noTextYet),
                    for (final (words, changed) in text)
                      TextSpan(
                        text: words,
                        style: changed
                            ? TextStyle(color: c.brandText, fontWeight: FontWeight.w700)
                            : null,
                      ),
                  ],
                ),
                style: Ty.body.on(text.isEmpty ? c.ink3 : c.ink),
              ),
              if (besides.isNotEmpty) Text(besides.join('  ·  '), style: Ty.subS.on(c.brandText)),
            ],
          ),
        ),
      ),
    );
  }

  static bool _same(List<String> a, List<String> b) =>
      a.length == b.length && a.toSet().containsAll(b);
}

/// Both texts in pieces; true marks what the other one does not have.
(List<(String, bool)>, List<(String, bool)>) differences(String one, String two) {
  // Chinese and Japanese have no spaces: every sign counts as a word there.
  final word = RegExp(r'\s+|[\u3040-\u30ff\u3400-\u9fff]|[^\s\u3040-\u30ff\u3400-\u9fff]+');
  final a = [for (final m in word.allMatches(one)) m[0]!],
      b = [for (final m in word.allMatches(two)) m[0]!];
  var start = 0, end = 0;
  while (start < a.length && start < b.length && a[start] == b[start]) {
    start++;
  }
  while (end < a.length - start &&
      end < b.length - start &&
      a[a.length - 1 - end] == b[b.length - 1 - end]) {
    end++;
  }
  final n = a.length - start - end, m = b.length - start - end;
  final sameA = List.filled(a.length, true), sameB = List.filled(b.length, true);
  sameA.fillRange(start, start + n, false);
  sameB.fillRange(start, start + m, false);
  if (n * m < 400000) {
    final best = List.generate(n + 1, (_) => List.filled(m + 1, 0));
    for (var i = n - 1; i >= 0; i--) {
      for (var j = m - 1; j >= 0; j--) {
        best[i][j] = a[start + i] == b[start + j]
            ? best[i + 1][j + 1] + 1
            : (best[i + 1][j] > best[i][j + 1] ? best[i + 1][j] : best[i][j + 1]);
      }
    }
    for (var i = 0, j = 0; i < n && j < m;) {
      if (a[start + i] == b[start + j]) {
        sameA[start + i++] = sameB[start + j++] = true;
      } else {
        best[i + 1][j] >= best[i][j + 1] ? i++ : j++;
      }
    }
  }
  List<(String, bool)> pieces(List<String> words, List<bool> same) {
    final out = <(String, bool)>[];
    for (final (i, w) in words.indexed) {
      final changed = !same[i] && w.trim().isNotEmpty;
      out.isNotEmpty && out.last.$2 == changed
          ? out.last = (out.last.$1 + w, changed)
          : out.add((w, changed));
    }
    return out;
  }

  return (pieces(a, sameA), pieces(b, sameB));
}

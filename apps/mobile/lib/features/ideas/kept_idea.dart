import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/offline.dart';
import '../../core/session.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../compose/composer.dart';
import '../compose/kept.dart';
import 'ideas_data.dart';
import 'speak_sheet.dart';

export 'ideas_data.dart' show ideasProvider;

/// Saves an idea in one go. The phone keeps it when the server cannot take it now.
Future<ApiError?> keepIdea(ProviderContainer ref, KeptIdea idea) async {
  final box = ref.read(outboxProvider.notifier)..open(idea.key);
  ApiError? trouble;
  try {
    if (ref.read(offlineProvider)) {
      await box.put(idea.key, idea.json);
      trouble = const ApiError(Trouble.offline);
    } else if (!await idea.send(ref.read(apiProvider), box)) {
      trouble = const ApiError(Trouble.offline);
    }
  } on ApiError catch (e) {
    trouble = e;
  }
  await box.close(idea.key);
  if (trouble == null) await HapticFeedback.lightImpact();
  ref.invalidate(ideasProvider);
  return trouble;
}

/// Says where an idea stayed when it did not arrive. The plan's limit comes with the way to more.
void tellIdea(BuildContext context, ApiError? trouble) {
  if (trouble == null) return;
  final full = trouble.status == 402;
  say(
    context,
    trouble.passing ? context.t.keptHere : troubleText(context, trouble),
    bad: !trouble.passing,
    action: full ? context.t.seePlans : null,
    onAction: full ? () => context.push('/plans') : null,
  );
}

/// Speak, look at the words, save them as an idea.
Future<void> speakIdea(BuildContext context, ProviderContainer ref, {String? group}) async {
  final text = await speak(context, keep: context.t.saveIdea);
  if (text == null) return;
  final workspace = await ref.read(workspaceProvider.future);
  final (title, body) = splitIdea(text);
  final trouble = await keepIdea(
    ref,
    KeptIdea(
      key: Outbox.newKey(),
      workspaceId: workspace.id,
      title: title,
      body: body,
      group: group,
    ),
  );
  if (!context.mounted) return;
  trouble == null ? say(context, context.t.ideaSaved) : tellIdea(context, trouble);
}

/// A first line of its own is the title.
(String, String) splitIdea(String text) {
  final lines = text.trim().split('\n');
  return (lines.first.trim(), lines.skip(1).join('\n').trim());
}

/// An idea on its way to the server.
class KeptIdea {
  KeptIdea({
    required this.key,
    required this.workspaceId,
    this.old,
    this.title = '',
    this.body = '',
    this.group,
    this.sent = false,
    List<Attachment>? media,
  }) : media = media ?? [];

  factory KeptIdea.of(Kept kept) => KeptIdea(
    key: kept.key,
    workspaceId: kept.workspaceId,
    old: kept.saved == null ? null : Idea.of(kept.saved!),
    title: kept.raw['title'] as String? ?? '',
    body: kept.raw['body'] as String? ?? '',
    group: kept.raw['group'] as String?,
    sent: kept.raw['sent'] == true,
    media: [
      for (final m in kept.raw['media'] as List? ?? const [])
        Attachment.kept(m as Json, kept.folder),
    ],
  );

  final String key, workspaceId;
  final List<Attachment> media;
  Idea? old;
  String title, body;

  /// Null leaves it where it is.
  String? group;

  /// A new idea went out once and no answer came: it may be there already.
  bool sent;

  bool get empty => title.isEmpty && body.isEmpty && media.isEmpty;

  Json get json => {
    'kind': 'idea',
    'workspace_id': workspaceId,
    'saved': old?.raw,
    'title': title,
    'body': body,
    'group': group,
    'sent': sent,
    'media': [for (final m in media) m.json],
  };

  /// False while the connection is missing; the idea is kept then. Other trouble is thrown.
  Future<bool> send(Api api, Outbox box) async {
    await box.put(key, json);
    try {
      for (final m in media) {
        if (m.id == null) await m.send(api, workspaceId, () {});
        if (m.id != null) continue;
        if (m.failed) await box.put(key, {...json, 'refused': ''});
        return false;
      }
      final body = Idea.input(
        workspaceId,
        old: old,
        title: title,
        body: this.body,
        mediaIds: [for (final m in media) ?m.id],
      );
      old = Idea.of(await _store(api, box, body));
      if (group case final String group) await placeIdeaAt(api, workspaceId, old!.id, group);
      await box.drop(key);
      return true;
    } on ApiError catch (e) {
      if (e.trouble == Trouble.offline || e.trouble == Trouble.server) return false;
      if (e.trouble == Trouble.signedOut) return false;
      await box.put(key, {...json, 'refused': e.detail ?? ''});
      rethrow;
    }
  }

  Future<Json> _store(Api api, Outbox box, Json body) async {
    if (old case final Idea before) {
      try {
        return await api.put('/scratchpad/${before.id}', body);
      } on ApiError catch (e) {
        // Changed or deleted on the computer meanwhile: both notes stay.
        if (e.trouble != Trouble.conflict && e.trouble != Trouble.gone) rethrow;
        old = null;
        body = {...body}..remove('expected_revision');
      }
    }
    if (sent) {
      final there = await api.get('/scratchpad', {'workspace_id': workspaceId, 'limit': 100});
      for (final row in (there['items'] as List? ?? const []).cast<Json>()) {
        if ((row['text'] ?? '') == title && (row['draft_text'] ?? '') == this.body) return row;
      }
    }
    sent = true;
    await box.put(key, json);
    return api.post('/scratchpad', body);
  }
}

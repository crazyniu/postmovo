import '../core/api.dart';

class Person {
  const Person({
    required this.id,
    required this.name,
    required this.email,
    required this.avatar,
    required this.hasPassword,
  });

  final String id, name, email, avatar;
  final bool hasPassword;

  factory Person.of(Json j) => Person(
    id: j['id'] as String,
    name: [
      _ownName(j['display_name'] as String? ?? '', j['id'] as String),
      _ownName(j['username'] as String? ?? '', j['id'] as String),
      j['email'],
    ].whereType<String>().firstWhere((s) => s.isNotEmpty, orElse: () => ''),
    email: j['email'] as String? ?? '',
    avatar: j['avatar_url'] as String? ?? '',
    hasPassword: j['password_usable'] == true,
  );
}

/// A username the server made ends with the first signs of the account's ID, which say nobody.
String _ownName(String username, String id) {
  final end = '-${id.replaceAll('-', '').substring(0, 6)}';
  return username.endsWith(end) ? username.substring(0, username.length - end.length) : username;
}

class Workspace {
  const Workspace({
    required this.id,
    required this.name,
    required this.avatar,
    required this.role,
    required this.canEdit,
    required this.canApprove,
    required this.canConnect,
    required this.isOwner,
    required this.reviewOnly,
  });

  final String id, name, avatar, role;
  final bool canEdit, canApprove, canConnect, isOwner;

  /// Sees nothing but the posts sent to them.
  final bool reviewOnly;

  /// Posts are only ever sent to people with this role.
  bool get approves => role == 'approver' && canApprove;

  factory Workspace.of(Json j) => Workspace(
    id: j['id'] as String,
    name: j['name'] as String? ?? '',
    avatar: j['avatar_url'] as String? ?? '',
    role: j['role'] as String? ?? '',
    canEdit: j['can_edit'] == true,
    canApprove: j['can_approve'] == true,
    canConnect: j['can_connect'] == true,
    isOwner: j['organization_role'] == 'owner',
    reviewOnly: j['review_only_access'] == true,
  );
}

/// One connected account on one network.
class Channel {
  const Channel({
    required this.id,
    required this.platform,
    required this.name,
    required this.avatar,
    required this.active,
    required this.signedOut,
    required this.kind,
    required this.longPosts,
  });

  final String id, platform, name, avatar;
  final String? kind;

  /// X takes 25,000 characters from paying accounts.
  final bool active, signedOut, longPosts;

  factory Channel.of(Json j) => Channel(
    id: j['id'] as String,
    platform: j['platform'] as String,
    name: [
      j['alias'],
      j['account_username'],
      j['account_id'],
    ].whereType<String>().firstWhere((s) => s.isNotEmpty, orElse: () => ''),
    avatar: j['account_avatar_url'] as String? ?? '',
    active: j['is_active'] != false,
    signedOut: j['needs_reconnect'] == true,
    kind: j['account_kind'] as String?,
    longPosts: j['limit_profile'] == 'x-premium',
  );
}

import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/features/account/times_page.dart';

void main() {
  test('days with the same times share a card, from the first day of the week on', () {
    final week = {
      1: {540, 1080},
      2: {1080, 540},
      0: {600},
      6: {600},
      3: <int>{},
    };
    final cards = groupDays(week, 1);
    expect(cards.length, 2);
    expect(cards.first.$1, [1, 2]);
    expect(cards.first.$2, [540, 1080]);
    expect(cards.last.$1, [6, 0]);
  });
}

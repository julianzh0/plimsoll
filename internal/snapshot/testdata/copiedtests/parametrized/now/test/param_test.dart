import 'package:test/test.dart';

void main() {
  test('first look-alike', () {
    final a = 5;
    final v1 = compute(2, a);
    expect(v1, 4);
    final v2 = compute(3, a);
    expect(v2, 6);
    final v3 = compute(4, a);
    expect(v3, 8);
    final v4 = compute(5, a);
    expect(v4, 10);
    final v5 = compute(6, a);
    expect(v5, 12);
    final v6 = compute(7, a);
    expect(v6, 14);
    final v7 = compute(8, a);
    expect(v7, 16);
    final v8 = compute(9, a);
    expect(v8, 18);
    final v9 = compute(10, a);
    expect(v9, 20);
    final v10 = compute(11, a);
    expect(v10, 22);
    final v11 = compute(12, a);
    expect(v11, 24);
  });
  test('second look-alike', () {
    final a = 7;
    final v1 = compute(3, a);
    expect(v1, 6);
    final v2 = compute(4, a);
    expect(v2, 8);
    final v3 = compute(5, a);
    expect(v3, 10);
    final v4 = compute(6, a);
    expect(v4, 12);
    final v5 = compute(7, a);
    expect(v5, 14);
    final v6 = compute(8, a);
    expect(v6, 16);
    final v7 = compute(9, a);
    expect(v7, 18);
    final v8 = compute(10, a);
    expect(v8, 20);
    final v9 = compute(11, a);
    expect(v9, 22);
    final v10 = compute(12, a);
    expect(v10, 24);
    final v11 = compute(13, a);
    expect(v11, 26);
  });
  for (final a in [1, 2, 3]) {
    test('with $a', () {
    final v1 = compute(4, a);
    expect(v1, 8);
    final v2 = compute(5, a);
    expect(v2, 10);
    final v3 = compute(6, a);
    expect(v3, 12);
    final v4 = compute(7, a);
    expect(v4, 14);
    final v5 = compute(8, a);
    expect(v5, 16);
    final v6 = compute(9, a);
    expect(v6, 18);
    final v7 = compute(10, a);
    expect(v7, 20);
    final v8 = compute(11, a);
    expect(v8, 22);
    final v9 = compute(12, a);
    expect(v9, 24);
    final v10 = compute(13, a);
    expect(v10, 26);
    final v11 = compute(14, a);
    expect(v11, 28);
    });
  }
}

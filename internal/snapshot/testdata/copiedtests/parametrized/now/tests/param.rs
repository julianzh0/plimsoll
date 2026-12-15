use rstest::rstest;

#[test]
fn first() {
    let a = 5;
    let v1 = compute(2, a);
    assert_eq!(v1, 4);
    let v2 = compute(3, a);
    assert_eq!(v2, 6);
    let v3 = compute(4, a);
    assert_eq!(v3, 8);
    let v4 = compute(5, a);
    assert_eq!(v4, 10);
    let v5 = compute(6, a);
    assert_eq!(v5, 12);
    let v6 = compute(7, a);
    assert_eq!(v6, 14);
    let v7 = compute(8, a);
    assert_eq!(v7, 16);
    let v8 = compute(9, a);
    assert_eq!(v8, 18);
    let v9 = compute(10, a);
    assert_eq!(v9, 20);
    let v10 = compute(11, a);
    assert_eq!(v10, 22);
    let v11 = compute(12, a);
    assert_eq!(v11, 24);
}

#[test]
fn second() {
    let a = 7;
    let v1 = compute(3, a);
    assert_eq!(v1, 6);
    let v2 = compute(4, a);
    assert_eq!(v2, 8);
    let v3 = compute(5, a);
    assert_eq!(v3, 10);
    let v4 = compute(6, a);
    assert_eq!(v4, 12);
    let v5 = compute(7, a);
    assert_eq!(v5, 14);
    let v6 = compute(8, a);
    assert_eq!(v6, 16);
    let v7 = compute(9, a);
    assert_eq!(v7, 18);
    let v8 = compute(10, a);
    assert_eq!(v8, 20);
    let v9 = compute(11, a);
    assert_eq!(v9, 22);
    let v10 = compute(12, a);
    assert_eq!(v10, 24);
    let v11 = compute(13, a);
    assert_eq!(v11, 26);
}

#[rstest]
#[case(1)]
#[case(2)]
#[case(3)]
fn param(#[case] a: i32) {
    let v1 = compute(4, a);
    assert_eq!(v1, 8);
    let v2 = compute(5, a);
    assert_eq!(v2, 10);
    let v3 = compute(6, a);
    assert_eq!(v3, 12);
    let v4 = compute(7, a);
    assert_eq!(v4, 14);
    let v5 = compute(8, a);
    assert_eq!(v5, 16);
    let v6 = compute(9, a);
    assert_eq!(v6, 18);
    let v7 = compute(10, a);
    assert_eq!(v7, 20);
    let v8 = compute(11, a);
    assert_eq!(v8, 22);
    let v9 = compute(12, a);
    assert_eq!(v9, 24);
    let v10 = compute(13, a);
    assert_eq!(v10, 26);
    let v11 = compute(14, a);
    assert_eq!(v11, 28);
}

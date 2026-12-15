import pytest
from src.compute import compute

def test_first():
    a = 5
    v1 = compute(2, a)
    assert v1 == 4
    v2 = compute(3, a)
    assert v2 == 6
    v3 = compute(4, a)
    assert v3 == 8
    v4 = compute(5, a)
    assert v4 == 10
    v5 = compute(6, a)
    assert v5 == 12
    v6 = compute(7, a)
    assert v6 == 14
    v7 = compute(8, a)
    assert v7 == 16
    v8 = compute(9, a)
    assert v8 == 18
    v9 = compute(10, a)
    assert v9 == 20
    v10 = compute(11, a)
    assert v10 == 22
    v11 = compute(12, a)
    assert v11 == 24

def test_second():
    a = 7
    v1 = compute(3, a)
    assert v1 == 6
    v2 = compute(4, a)
    assert v2 == 8
    v3 = compute(5, a)
    assert v3 == 10
    v4 = compute(6, a)
    assert v4 == 12
    v5 = compute(7, a)
    assert v5 == 14
    v6 = compute(8, a)
    assert v6 == 16
    v7 = compute(9, a)
    assert v7 == 18
    v8 = compute(10, a)
    assert v8 == 20
    v9 = compute(11, a)
    assert v9 == 22
    v10 = compute(12, a)
    assert v10 == 24
    v11 = compute(13, a)
    assert v11 == 26

@pytest.mark.parametrize("a", [1, 2, 3])
def test_param(a):
    v1 = compute(4, a)
    assert v1 == 8
    v2 = compute(5, a)
    assert v2 == 10
    v3 = compute(6, a)
    assert v3 == 12
    v4 = compute(7, a)
    assert v4 == 14
    v5 = compute(8, a)
    assert v5 == 16
    v6 = compute(9, a)
    assert v6 == 18
    v7 = compute(10, a)
    assert v7 == 20
    v8 = compute(11, a)
    assert v8 == 22
    v9 = compute(12, a)
    assert v9 == 24
    v10 = compute(13, a)
    assert v10 == 26
    v11 = compute(14, a)
    assert v11 == 28

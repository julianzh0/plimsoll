package calc

import "testing"

func TestFirst(t *testing.T) {
	a := 5
	v1 := compute(2, a)
	if v1 != 4 {
		t.Fatal(v1)
	}
	v2 := compute(3, a)
	if v2 != 6 {
		t.Fatal(v2)
	}
	v3 := compute(4, a)
	if v3 != 8 {
		t.Fatal(v3)
	}
	v4 := compute(5, a)
	if v4 != 10 {
		t.Fatal(v4)
	}
	v5 := compute(6, a)
	if v5 != 12 {
		t.Fatal(v5)
	}
	v6 := compute(7, a)
	if v6 != 14 {
		t.Fatal(v6)
	}
	v7 := compute(8, a)
	if v7 != 16 {
		t.Fatal(v7)
	}
	v8 := compute(9, a)
	if v8 != 18 {
		t.Fatal(v8)
	}
	v9 := compute(10, a)
	if v9 != 20 {
		t.Fatal(v9)
	}
	v10 := compute(11, a)
	if v10 != 22 {
		t.Fatal(v10)
	}
	v11 := compute(12, a)
	if v11 != 24 {
		t.Fatal(v11)
	}
}

func TestSecond(t *testing.T) {
	a := 7
	v1 := compute(3, a)
	if v1 != 6 {
		t.Fatal(v1)
	}
	v2 := compute(4, a)
	if v2 != 8 {
		t.Fatal(v2)
	}
	v3 := compute(5, a)
	if v3 != 10 {
		t.Fatal(v3)
	}
	v4 := compute(6, a)
	if v4 != 12 {
		t.Fatal(v4)
	}
	v5 := compute(7, a)
	if v5 != 14 {
		t.Fatal(v5)
	}
	v6 := compute(8, a)
	if v6 != 16 {
		t.Fatal(v6)
	}
	v7 := compute(9, a)
	if v7 != 18 {
		t.Fatal(v7)
	}
	v8 := compute(10, a)
	if v8 != 20 {
		t.Fatal(v8)
	}
	v9 := compute(11, a)
	if v9 != 22 {
		t.Fatal(v9)
	}
	v10 := compute(12, a)
	if v10 != 24 {
		t.Fatal(v10)
	}
	v11 := compute(13, a)
	if v11 != 26 {
		t.Fatal(v11)
	}
}

func TestParam(t *testing.T) {
	for _, a := range []int{1, 2, 3} {
		v1 := compute(4, a)
		if v1 != 8 {
			t.Fatal(v1)
		}
		v2 := compute(5, a)
		if v2 != 10 {
			t.Fatal(v2)
		}
		v3 := compute(6, a)
		if v3 != 12 {
			t.Fatal(v3)
		}
		v4 := compute(7, a)
		if v4 != 14 {
			t.Fatal(v4)
		}
		v5 := compute(8, a)
		if v5 != 16 {
			t.Fatal(v5)
		}
		v6 := compute(9, a)
		if v6 != 18 {
			t.Fatal(v6)
		}
		v7 := compute(10, a)
		if v7 != 20 {
			t.Fatal(v7)
		}
		v8 := compute(11, a)
		if v8 != 22 {
			t.Fatal(v8)
		}
		v9 := compute(12, a)
		if v9 != 24 {
			t.Fatal(v9)
		}
		v10 := compute(13, a)
		if v10 != 26 {
			t.Fatal(v10)
		}
		v11 := compute(14, a)
		if v11 != 28 {
			t.Fatal(v11)
		}
	}
}

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

class ParamTest {
    @Test
    void first() {
        int a = 5;
        int v1 = compute(2, a);
        assertEquals(4, v1);
        int v2 = compute(3, a);
        assertEquals(6, v2);
        int v3 = compute(4, a);
        assertEquals(8, v3);
        int v4 = compute(5, a);
        assertEquals(10, v4);
        int v5 = compute(6, a);
        assertEquals(12, v5);
        int v6 = compute(7, a);
        assertEquals(14, v6);
        int v7 = compute(8, a);
        assertEquals(16, v7);
        int v8 = compute(9, a);
        assertEquals(18, v8);
        int v9 = compute(10, a);
        assertEquals(20, v9);
        int v10 = compute(11, a);
        assertEquals(22, v10);
        int v11 = compute(12, a);
        assertEquals(24, v11);
    }

    @Test
    void second() {
        int a = 7;
        int v1 = compute(3, a);
        assertEquals(6, v1);
        int v2 = compute(4, a);
        assertEquals(8, v2);
        int v3 = compute(5, a);
        assertEquals(10, v3);
        int v4 = compute(6, a);
        assertEquals(12, v4);
        int v5 = compute(7, a);
        assertEquals(14, v5);
        int v6 = compute(8, a);
        assertEquals(16, v6);
        int v7 = compute(9, a);
        assertEquals(18, v7);
        int v8 = compute(10, a);
        assertEquals(20, v8);
        int v9 = compute(11, a);
        assertEquals(22, v9);
        int v10 = compute(12, a);
        assertEquals(24, v10);
        int v11 = compute(13, a);
        assertEquals(26, v11);
    }

    @ParameterizedTest
    @ValueSource(ints = {1, 2, 3})
    void param(int a) {
        int v1 = compute(4, a);
        assertEquals(8, v1);
        int v2 = compute(5, a);
        assertEquals(10, v2);
        int v3 = compute(6, a);
        assertEquals(12, v3);
        int v4 = compute(7, a);
        assertEquals(14, v4);
        int v5 = compute(8, a);
        assertEquals(16, v5);
        int v6 = compute(9, a);
        assertEquals(18, v6);
        int v7 = compute(10, a);
        assertEquals(20, v7);
        int v8 = compute(11, a);
        assertEquals(22, v8);
        int v9 = compute(12, a);
        assertEquals(24, v9);
        int v10 = compute(13, a);
        assertEquals(26, v10);
        int v11 = compute(14, a);
        assertEquals(28, v11);
    }
}

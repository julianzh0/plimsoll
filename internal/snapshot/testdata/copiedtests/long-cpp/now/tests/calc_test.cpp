#include <gtest/gtest.h>
#include "../src/calc.h"

TEST(Calc, LongBase) {
    int v1 = add(1, 2);
    int v2 = add(2, 4);
    int v3 = add(3, 6);
    int v4 = add(4, 8);
    int v5 = add(5, 10);
    int v6 = add(6, 12);
    int v7 = add(7, 14);
    int v8 = add(8, 16);
    int v9 = add(9, 18);
    int v10 = add(10, 20);
    int v11 = add(11, 22);
    int v12 = add(12, 24);
    int v13 = add(13, 26);
    int v14 = add(14, 28);
    int v15 = add(15, 30);
    int v16 = add(16, 32);
    int v17 = add(17, 34);
    int v18 = add(18, 36);
    int v19 = add(19, 38);
}

TEST(Calc, LongCopy) {
    int v1 = add(101, 102);
    int v2 = add(102, 104);
    int v3 = add(103, 106);
    int v4 = add(104, 108);
    int v5 = add(105, 110);
    int v6 = add(106, 112);
    int v7 = add(107, 114);
    int v8 = add(108, 116);
    int v9 = add(109, 118);
    int v10 = add(110, 120);
    int v11 = add(111, 122);
    int v12 = add(112, 124);
    int v13 = add(113, 126);
    int v14 = add(114, 128);
    int v15 = add(115, 130);
    int v16 = add(116, 132);
    int v17 = add(117, 134);
    int v18 = add(118, 136);
    int v19 = add(119, 138);
}

TEST(Calc, LongExtra) {
    int v1 = add(1, 2);
    int v2 = add(2, 4);
    int v3 = add(3, 6);
    int v4 = add(4, 8);
    int v5 = add(5, 10);
    int v6 = add(6, 12);
    int v7 = add(7, 14);
    int v8 = add(8, 16);
    int v9 = add(9, 18);
    int v10 = add(10, 20);
    printf("done\n");
    int v11 = add(11, 22);
    int v12 = add(12, 24);
    int v13 = add(13, 26);
    int v14 = add(14, 28);
    int v15 = add(15, 30);
    int v16 = add(16, 32);
    int v17 = add(17, 34);
    int v18 = add(18, 36);
    int v19 = add(19, 38);
}


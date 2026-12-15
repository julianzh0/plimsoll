pub fn add(a: i32, b: i32) -> i32 { a + b }

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn LongBase() {
        let v1 = add(1, 2);
        let v2 = add(2, 4);
        let v3 = add(3, 6);
        let v4 = add(4, 8);
        let v5 = add(5, 10);
        let v6 = add(6, 12);
        let v7 = add(7, 14);
        let v8 = add(8, 16);
        let v9 = add(9, 18);
        let v10 = add(10, 20);
        let v11 = add(11, 22);
        let v12 = add(12, 24);
        let v13 = add(13, 26);
        let v14 = add(14, 28);
        let v15 = add(15, 30);
        let v16 = add(16, 32);
        let v17 = add(17, 34);
        let v18 = add(18, 36);
        let v19 = add(19, 38);
    }

    #[test]
    fn LongCopy() {
        let v1 = add(101, 102);
        let v2 = add(102, 104);
        let v3 = add(103, 106);
        let v4 = add(104, 108);
        let v5 = add(105, 110);
        let v6 = add(106, 112);
        let v7 = add(107, 114);
        let v8 = add(108, 116);
        let v9 = add(109, 118);
        let v10 = add(110, 120);
        let v11 = add(111, 122);
        let v12 = add(112, 124);
        let v13 = add(113, 126);
        let v14 = add(114, 128);
        let v15 = add(115, 130);
        let v16 = add(116, 132);
        let v17 = add(117, 134);
        let v18 = add(118, 136);
        let v19 = add(119, 138);
    }

    #[test]
    fn LongExtra() {
        let v1 = add(1, 2);
        let v2 = add(2, 4);
        let v3 = add(3, 6);
        let v4 = add(4, 8);
        let v5 = add(5, 10);
        let v6 = add(6, 12);
        let v7 = add(7, 14);
        let v8 = add(8, 16);
        let v9 = add(9, 18);
        let v10 = add(10, 20);
        println!("done");
        let v11 = add(11, 22);
        let v12 = add(12, 24);
        let v13 = add(13, 26);
        let v14 = add(14, 28);
        let v15 = add(15, 30);
        let v16 = add(16, 32);
        let v17 = add(17, 34);
        let v18 = add(18, 36);
        let v19 = add(19, 38);
    }

}

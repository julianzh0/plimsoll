using Xunit;

public class CalcTests
{
    [Fact]
    public void LongBase()
    {
        var v1 = Calc.Add(1, 2);
        var v2 = Calc.Add(2, 4);
        var v3 = Calc.Add(3, 6);
        var v4 = Calc.Add(4, 8);
        var v5 = Calc.Add(5, 10);
        var v6 = Calc.Add(6, 12);
        var v7 = Calc.Add(7, 14);
        var v8 = Calc.Add(8, 16);
        var v9 = Calc.Add(9, 18);
        var v10 = Calc.Add(10, 20);
        var v11 = Calc.Add(11, 22);
        var v12 = Calc.Add(12, 24);
        var v13 = Calc.Add(13, 26);
        var v14 = Calc.Add(14, 28);
        var v15 = Calc.Add(15, 30);
        var v16 = Calc.Add(16, 32);
        var v17 = Calc.Add(17, 34);
        var v18 = Calc.Add(18, 36);
        var v19 = Calc.Add(19, 38);
    }

    [Fact]
    public void LongCopy()
    {
        var v1 = Calc.Add(101, 102);
        var v2 = Calc.Add(102, 104);
        var v3 = Calc.Add(103, 106);
        var v4 = Calc.Add(104, 108);
        var v5 = Calc.Add(105, 110);
        var v6 = Calc.Add(106, 112);
        var v7 = Calc.Add(107, 114);
        var v8 = Calc.Add(108, 116);
        var v9 = Calc.Add(109, 118);
        var v10 = Calc.Add(110, 120);
        var v11 = Calc.Add(111, 122);
        var v12 = Calc.Add(112, 124);
        var v13 = Calc.Add(113, 126);
        var v14 = Calc.Add(114, 128);
        var v15 = Calc.Add(115, 130);
        var v16 = Calc.Add(116, 132);
        var v17 = Calc.Add(117, 134);
        var v18 = Calc.Add(118, 136);
        var v19 = Calc.Add(119, 138);
    }

    [Fact]
    public void LongExtra()
    {
        var v1 = Calc.Add(1, 2);
        var v2 = Calc.Add(2, 4);
        var v3 = Calc.Add(3, 6);
        var v4 = Calc.Add(4, 8);
        var v5 = Calc.Add(5, 10);
        var v6 = Calc.Add(6, 12);
        var v7 = Calc.Add(7, 14);
        var v8 = Calc.Add(8, 16);
        var v9 = Calc.Add(9, 18);
        var v10 = Calc.Add(10, 20);
        System.Console.WriteLine("done");
        var v11 = Calc.Add(11, 22);
        var v12 = Calc.Add(12, 24);
        var v13 = Calc.Add(13, 26);
        var v14 = Calc.Add(14, 28);
        var v15 = Calc.Add(15, 30);
        var v16 = Calc.Add(16, 32);
        var v17 = Calc.Add(17, 34);
        var v18 = Calc.Add(18, 36);
        var v19 = Calc.Add(19, 38);
    }

}

using Xunit;

public class ParamTests
{
    [Fact]
    public void First()
    {
        var a = 5;
        var v1 = Compute(2, a);
        Assert.Equal(4, v1);
        var v2 = Compute(3, a);
        Assert.Equal(6, v2);
        var v3 = Compute(4, a);
        Assert.Equal(8, v3);
        var v4 = Compute(5, a);
        Assert.Equal(10, v4);
        var v5 = Compute(6, a);
        Assert.Equal(12, v5);
        var v6 = Compute(7, a);
        Assert.Equal(14, v6);
        var v7 = Compute(8, a);
        Assert.Equal(16, v7);
        var v8 = Compute(9, a);
        Assert.Equal(18, v8);
        var v9 = Compute(10, a);
        Assert.Equal(20, v9);
        var v10 = Compute(11, a);
        Assert.Equal(22, v10);
        var v11 = Compute(12, a);
        Assert.Equal(24, v11);
    }

    [Fact]
    public void Second()
    {
        var a = 7;
        var v1 = Compute(3, a);
        Assert.Equal(6, v1);
        var v2 = Compute(4, a);
        Assert.Equal(8, v2);
        var v3 = Compute(5, a);
        Assert.Equal(10, v3);
        var v4 = Compute(6, a);
        Assert.Equal(12, v4);
        var v5 = Compute(7, a);
        Assert.Equal(14, v5);
        var v6 = Compute(8, a);
        Assert.Equal(16, v6);
        var v7 = Compute(9, a);
        Assert.Equal(18, v7);
        var v8 = Compute(10, a);
        Assert.Equal(20, v8);
        var v9 = Compute(11, a);
        Assert.Equal(22, v9);
        var v10 = Compute(12, a);
        Assert.Equal(24, v10);
        var v11 = Compute(13, a);
        Assert.Equal(26, v11);
    }

    [Theory]
    [InlineData(1)]
    [InlineData(2)]
    [InlineData(3)]
    public void Param(int a)
    {
        var v1 = Compute(4, a);
        Assert.Equal(8, v1);
        var v2 = Compute(5, a);
        Assert.Equal(10, v2);
        var v3 = Compute(6, a);
        Assert.Equal(12, v3);
        var v4 = Compute(7, a);
        Assert.Equal(14, v4);
        var v5 = Compute(8, a);
        Assert.Equal(16, v5);
        var v6 = Compute(9, a);
        Assert.Equal(18, v6);
        var v7 = Compute(10, a);
        Assert.Equal(20, v7);
        var v8 = Compute(11, a);
        Assert.Equal(22, v8);
        var v9 = Compute(12, a);
        Assert.Equal(24, v9);
        var v10 = Compute(13, a);
        Assert.Equal(26, v10);
        var v11 = Compute(14, a);
        Assert.Equal(28, v11);
    }
}

# prefixmap

字符串前缀到值的映射。查询时返回命中的最长前缀及其值。

```go
m := prefixmap.New()
_ = m.Put("ab", "1")
p, v, ok := m.Longest("abcd")
```

演示命令：

```bash
go run ./cmd/prefixmap abcd
```

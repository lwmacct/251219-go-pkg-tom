# cast

Go 泛型类型转换库 — 简洁、类型安全、零依赖。

## 安装

```shell
go get github.com/lwmacct/251219-go-pkg-cast
```

## 快速开始

```go
import "github.com/lwmacct/251219-go-pkg-cast/pkg/cast"

// 基础转换（失败返回零值）
i := cast.To[int]("42")           // 42
s := cast.To[string](3.14)        // "3.14"
b := cast.To[bool]("yes")         // true

// 带错误处理
i, err := cast.ToE[int]("invalid")

// 确信不会失败（失败 panic）
i := cast.MustTo[int]("42")
```

## 支持的类型

| 类别 | 类型                                                                             |
| ---- | -------------------------------------------------------------------------------- |
| 标量 | `bool`, `string`, `int*`, `uint*`, `float*`                                      |
| 时间 | `time.Duration`, `time.Time`                                                     |
| 切片 | `[]int`, `[]string`, `[]float64`, `[]bool`, `[]time.Duration`, `[]byte`, `[]any` |
| Map  | `map[string]any`, `map[string]string`, `map[string][]string`                     |

## 文档

```shell
go doc github.com/lwmacct/251219-go-pkg-cast/pkg/cast
```

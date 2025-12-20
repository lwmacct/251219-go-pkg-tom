# cast

Go 泛型类型转换库 — 简洁、类型安全、零依赖。

[![License](https://img.shields.io/github/license/lwmacct/251219-go-pkg-cast)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/lwmacct/251219-go-pkg-cast.svg)](https://pkg.go.dev/github.com/lwmacct/251219-go-pkg-cast)
[![Go CI](https://github.com/lwmacct/251219-go-pkg-cast/actions/workflows/go-ci.yml/badge.svg)](https://github.com/lwmacct/251219-go-pkg-cast/actions/workflows/go-ci.yml)
[![codecov](https://codecov.io/gh/lwmacct/251219-go-pkg-cast/branch/main/graph/badge.svg)](https://codecov.io/gh/lwmacct/251219-go-pkg-cast)
[![Go Report Card](https://goreportcard.com/badge/github.com/lwmacct/251219-go-pkg-cast)](https://goreportcard.com/report/github.com/lwmacct/251219-go-pkg-cast)
[![GitHub Tag](https://img.shields.io/github/v/tag/lwmacct/251219-go-pkg-cast?sort=semver)](https://github.com/lwmacct/251219-go-pkg-cast/tags)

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

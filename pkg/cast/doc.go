// Package cast 提供 Go 泛型类型转换工具。
//
// # 概述
//
// cast 提供简洁、类型安全的 API，用于在 Go 类型之间进行转换。
// 支持标量类型、时间类型、切片类型和 Map 类型，并提供合理的默认值处理。
//
// # 用法
//
// 基础转换（失败时返回零值）：
//
//	i := cast.To[int]("42")           // 42
//	s := cast.To[string](3.14)        // "3.14"
//	b := cast.To[bool]("yes")         // true
//
// 带错误处理的转换：
//
//	i, err := cast.ToE[int]("42")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// 确信不会失败时使用 MustTo（失败则 panic）：
//
//	i := cast.MustTo[int]("42")  // 42，失败则 panic
//
// # 支持的类型
//
// 标量类型：
//   - bool
//   - string
//   - int, int8, int16, int32, int64
//   - uint, uint8, uint16, uint32, uint64
//   - float32, float64
//
// 时间类型：
//   - time.Duration：支持 "1h30m" 格式或整数秒
//   - time.Time：支持多种日期格式或 Unix 时间戳
//
// 切片类型：
//   - []int, []string, []float64, []bool
//   - []time.Duration：支持 "1h,30m,5s" 格式
//   - []byte：字符串直接转换
//   - []any：保持原始类型
//
// Map 类型：
//   - map[string]any：通用配置
//   - map[string]string：简单键值对
//   - map[string][]string：HTTP headers / 查询参数
//
// # 转换规则
//
// 字符串转数值：使用 Go 标准解析函数。空字符串转换为零值且不报错。
//
// 数值转字符串：使用最简表示。整数形式的浮点数不显示小数点。
//
// 布尔值转换：识别 "true"、"false"、"yes"、"no"、"on"、"off"、
// "1"、"0"（不区分大小写）。数值类型只有 1 等于 true。
//
// time.Duration：字符串使用 time.ParseDuration 解析，整数视为秒数。
//
// time.Time：自动探测 RFC3339、"2006-01-02" 等多种格式，整数视为 Unix 时间戳。
//
// 切片转换：逗号分隔字符串 "1,2,3" 可转为 []int；[]any 可逐元素转换为 []int。
//
// Map 转换：支持从 map[any]any、map[string]any 等类型转换，键和值会自动转换。
//
// 溢出处理：超过 int64 最大值的 uint64 会被截断到最大值。
// 负数转无符号类型返回 0。
//
// # 并发安全
//
// 本包所有函数都是无状态的，可安全并发调用。
package cast

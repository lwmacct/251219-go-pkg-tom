package cast_test

import (
	"fmt"
	"time"

	"github.com/lwmacct/251219-go-pkg-cast/pkg/cast"
)

func Example_basicConversion() {
	// 字符串转整数
	i := cast.To[int]("42")
	fmt.Println("字符串转整数:", i)

	// 整数转字符串
	s := cast.To[string](123)
	fmt.Println("整数转字符串:", s)

	// 字符串转布尔值
	b := cast.To[bool]("yes")
	fmt.Println("字符串转布尔值:", b)

	// 浮点数转整数（截断小数部分）
	n := cast.To[int](3.9)
	fmt.Println("浮点数转整数:", n)

	// Output:
	// 字符串转整数: 42
	// 整数转字符串: 123
	// 字符串转布尔值: true
	// 浮点数转整数: 3
}

func Example_errorHandling() {
	// 有效转换
	i, err := cast.ToE[int]("42")
	fmt.Printf("有效: %d, err: %v\n", i, err)

	// 无效转换
	_, err = cast.ToE[int]("not-a-number")
	fmt.Printf("无效: err != nil: %v\n", err != nil)

	// 零值是有效结果，不是错误
	zero, err := cast.ToE[int]("0")
	fmt.Printf("零值: %d, err: %v\n", zero, err)

	// Output:
	// 有效: 42, err: <nil>
	// 无效: err != nil: true
	// 零值: 0, err: <nil>
}

func Example_duration() {
	// 字符串格式
	d1 := cast.To[time.Duration]("1h30m")
	fmt.Println("1h30m =", d1)

	d2 := cast.To[time.Duration]("5s")
	fmt.Println("5s =", d2)

	// 整数视为秒数
	d3 := cast.To[time.Duration](3600)
	fmt.Println("3600 秒 =", d3)

	// 浮点数视为秒数
	d4 := cast.To[time.Duration](1.5)
	fmt.Println("1.5 秒 =", d4)

	// Output:
	// 1h30m = 1h30m0s
	// 5s = 5s
	// 3600 秒 = 1h0m0s
	// 1.5 秒 = 1.5s
}

func Example_time() {
	// RFC3339 格式
	t1 := cast.To[time.Time]("2024-01-15T10:30:00Z")
	fmt.Println("RFC3339:", t1.Format("2006-01-02"))

	// 简单日期格式
	t2 := cast.To[time.Time]("2024-01-15")
	fmt.Println("日期:", t2.Format("2006-01-02"))

	// Unix 时间戳
	t3 := cast.To[time.Time](int64(1705312200))
	fmt.Println("时间戳:", t3.Year())

	// Output:
	// RFC3339: 2024-01-15
	// 日期: 2024-01-15
	// 时间戳: 2024
}

func Example_slice() {
	// 逗号分隔字符串转切片
	ints := cast.To[[]int]("1,2,3,4,5")
	fmt.Println("[]int:", ints)

	// 字符串切片
	strs := cast.To[[]string]("a,b,c")
	fmt.Println("[]string:", strs)

	// 布尔切片
	bools := cast.To[[]bool]("true,false,yes,no")
	fmt.Println("[]bool:", bools)

	// []any 转 []int
	mixed := []any{1, "2", 3.0}
	converted := cast.To[[]int](mixed)
	fmt.Println("[]any -> []int:", converted)

	// Output:
	// []int: [1 2 3 4 5]
	// []string: [a b c]
	// []bool: [true false true false]
	// []any -> []int: [1 2 3]
}

func Example_bytes() {
	// 字符串转 []byte
	b := cast.To[[]byte]("hello")
	fmt.Println("字符串转 []byte:", string(b))

	// 整数转 []byte（先转字符串）
	b2 := cast.To[[]byte](123)
	fmt.Println("整数转 []byte:", string(b2))

	// Output:
	// 字符串转 []byte: hello
	// 整数转 []byte: 123
}

func Example_boolConversion() {
	// 各种表示 true 的值
	fmt.Println(cast.To[bool]("true"))
	fmt.Println(cast.To[bool]("yes"))
	fmt.Println(cast.To[bool]("1"))
	fmt.Println(cast.To[bool]("on"))

	// 各种表示 false 的值
	fmt.Println(cast.To[bool]("false"))
	fmt.Println(cast.To[bool]("no"))
	fmt.Println(cast.To[bool]("0"))

	// Output:
	// true
	// true
	// true
	// true
	// false
	// false
	// false
}

func Example_floatFormatting() {
	// 整数形式的浮点数不显示小数点
	fmt.Println(cast.To[string](42.0))

	// 小数使用最简表示
	fmt.Println(cast.To[string](3.14))
	fmt.Println(cast.To[string](-2.5))

	// Output:
	// 42
	// 3.14
	// -2.5
}

func Example_overflowHandling() {
	// 负数转无符号类型返回 0
	u := cast.To[uint64](-1)
	fmt.Println("负数转 uint64:", u)

	// 超出 int64 最大值的 uint64 会被截断
	var big uint64 = 1 << 63 // 大于 MaxInt64
	i := cast.To[int64](big)
	fmt.Println("溢出被截断:", i > 0)

	// Output:
	// 负数转 uint64: 0
	// 溢出被截断: true
}

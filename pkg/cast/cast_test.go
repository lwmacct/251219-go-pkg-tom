package cast

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// 标量类型测试
// ============================================================================

func TestTo_StringToInt(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected int
	}{
		{"正整数字符串", "42", 42},
		{"负整数字符串", "-17", -17},
		{"零字符串", "0", 0},
		{"浮点数字符串截断", "3.14", 3},
		{"空字符串", "", 0},
		{"无效字符串", "abc", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[int](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTo_StringToFloat64(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected float64
	}{
		{"正浮点数字符串", "3.14", 3.14},
		{"负浮点数字符串", "-2.5", -2.5},
		{"零字符串", "0", 0.0},
		{"整数字符串", "42", 42.0},
		{"空字符串", "", 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[float64](tt.input)
			assert.InDelta(t, tt.expected, result, 0.001)
		})
	}
}

func TestTo_StringToBool(t *testing.T) {
	trueValues := []string{"true", "TRUE", "True", "1", "yes", "YES", "on", "ON", "t", "y"}
	for _, v := range trueValues {
		assert.True(t, To[bool](v), "期望 %q 为 true", v)
	}

	falseValues := []string{"false", "FALSE", "0", "no", "off", "f", "n", ""}
	for _, v := range falseValues {
		assert.False(t, To[bool](v), "期望 %q 为 false", v)
	}
}

func TestTo_IntToString(t *testing.T) {
	assert.Equal(t, "42", To[string](42))
	assert.Equal(t, "-17", To[string](-17))
	assert.Equal(t, "0", To[string](0))
}

func TestTo_FloatToString(t *testing.T) {
	assert.Equal(t, "42", To[string](42.0))
	assert.Equal(t, "3.14", To[string](3.14))
	assert.Equal(t, "-2.5", To[string](-2.5))
}

func TestTo_BoolToInt(t *testing.T) {
	assert.Equal(t, 1, To[int](true))
	assert.Equal(t, 0, To[int](false))
}

func TestTo_NilInput(t *testing.T) {
	assert.Equal(t, 0, To[int](nil))
	assert.InDelta(t, 0.0, To[float64](nil), 0.001)
	assert.Empty(t, To[string](nil))
	assert.False(t, To[bool](nil))
}

func TestTo_JSONNumber(t *testing.T) {
	num := json.Number("42")

	assert.Equal(t, int64(42), To[int64](num))
	assert.InDelta(t, 42.0, To[float64](num), 0.001)
	assert.Equal(t, "42", To[string](num))
}

// ============================================================================
// ToE 错误处理测试
// ============================================================================

func TestToE_ZeroValueShouldNotBeError(t *testing.T) {
	t.Run("字符串 '0' 转 int 应成功", func(t *testing.T) {
		result, err := ToE[int]("0")
		require.NoError(t, err)
		assert.Equal(t, 0, result)
	})

	t.Run("字符串 'false' 转 bool 应成功", func(t *testing.T) {
		result, err := ToE[bool]("false")
		require.NoError(t, err)
		assert.False(t, result)
	})

	t.Run("字符串 '0.0' 转 float64 应成功", func(t *testing.T) {
		result, err := ToE[float64]("0.0")
		require.NoError(t, err)
		assert.InDelta(t, 0.0, result, 0.001)
	})
}

func TestToE_InvalidConversionShouldError(t *testing.T) {
	_, err := ToE[int]("not-a-number")
	require.Error(t, err)

	_, err = ToE[float64]("not-a-float")
	require.Error(t, err)
}

// ============================================================================
// time.Duration 测试
// ============================================================================

func TestTo_Duration(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected time.Duration
	}{
		{"字符串 1h", "1h", time.Hour},
		{"字符串 30m", "30m", 30 * time.Minute},
		{"字符串 1h30m", "1h30m", time.Hour + 30*time.Minute},
		{"字符串 5s", "5s", 5 * time.Second},
		{"字符串 100ms", "100ms", 100 * time.Millisecond},
		{"整数 3600（秒）", 3600, time.Hour},
		{"整数 60（秒）", int64(60), time.Minute},
		{"浮点数 1.5（秒）", 1.5, 1500 * time.Millisecond},
		{"空字符串", "", 0},
		{"nil", nil, 0},
		{"已是 Duration", time.Hour, time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[time.Duration](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToE_Duration_Error(t *testing.T) {
	_, err := ToE[time.Duration]("invalid")
	assert.Error(t, err)
}

// ============================================================================
// time.Time 测试
// ============================================================================

func TestTo_Time(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		validate func(t *testing.T, result time.Time)
	}{
		{
			name:  "RFC3339 格式",
			input: "2024-01-15T10:30:00Z",
			validate: func(t *testing.T, result time.Time) {
				t.Helper()
				assert.Equal(t, 2024, result.Year())
				assert.Equal(t, time.January, result.Month())
				assert.Equal(t, 15, result.Day())
			},
		},
		{
			name:  "日期格式",
			input: "2024-01-15",
			validate: func(t *testing.T, result time.Time) {
				t.Helper()
				assert.Equal(t, 2024, result.Year())
				assert.Equal(t, time.January, result.Month())
				assert.Equal(t, 15, result.Day())
			},
		},
		{
			name:  "Unix 时间戳",
			input: int64(1705312200), // 2024-01-15 10:30:00 UTC
			validate: func(t *testing.T, result time.Time) {
				t.Helper()
				assert.Equal(t, 2024, result.Year())
			},
		},
		{
			name:  "空字符串",
			input: "",
			validate: func(t *testing.T, result time.Time) {
				t.Helper()
				assert.True(t, result.IsZero())
			},
		},
		{
			name:  "nil",
			input: nil,
			validate: func(t *testing.T, result time.Time) {
				t.Helper()
				assert.True(t, result.IsZero())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[time.Time](tt.input)
			tt.validate(t, result)
		})
	}
}

func TestToE_Time_Error(t *testing.T) {
	_, err := ToE[time.Time]("not-a-date")
	assert.Error(t, err)
}

// ============================================================================
// 切片类型测试
// ============================================================================

func TestTo_IntSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected []int
	}{
		{"逗号分隔字符串", "1,2,3", []int{1, 2, 3}},
		{"带空格的逗号分隔", "1, 2, 3", []int{1, 2, 3}},
		{"[]any 转换", []any{1, "2", 3.0}, []int{1, 2, 3}},
		{"已是 []int", []int{1, 2, 3}, []int{1, 2, 3}},
		{"空字符串", "", []int{}},
		{"nil", nil, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[[]int](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTo_StringSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected []string
	}{
		{"逗号分隔", "a,b,c", []string{"a", "b", "c"}},
		{"[]any 转换", []any{1, "hello", true}, []string{"1", "hello", "true"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[[]string](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTo_Float64Slice(t *testing.T) {
	result := To[[]float64]("1.1,2.2,3.3")
	expected := []float64{1.1, 2.2, 3.3}

	require.Len(t, result, 3)
	for i := range expected {
		assert.InDelta(t, expected[i], result[i], 0.001)
	}
}

func TestTo_BoolSlice(t *testing.T) {
	result := To[[]bool]("true,false,yes,no")
	expected := []bool{true, false, true, false}
	assert.Equal(t, expected, result)
}

func TestTo_Bytes(t *testing.T) {
	assert.Equal(t, []byte("hello"), To[[]byte]("hello"))
	assert.Equal(t, []byte("123"), To[[]byte](123))
	assert.Equal(t, []byte(nil), To[[]byte](nil))
}

// ============================================================================
// 边界条件测试
// ============================================================================

func TestTo_IntegerOverflow(t *testing.T) {
	t.Run("uint64 溢出截断到 int64 最大值", func(t *testing.T) {
		input := uint64(math.MaxUint64)
		result := To[int64](input)
		assert.Equal(t, int64(math.MaxInt64), result)
	})

	t.Run("负数转 uint64 返回 0", func(t *testing.T) {
		result := To[uint64](-1)
		assert.Equal(t, uint64(0), result)
	})
}

func TestTo_AllIntegerTypes(t *testing.T) {
	input := "42"

	assert.Equal(t, int(42), To[int](input))
	assert.Equal(t, int8(42), To[int8](input))
	assert.Equal(t, int16(42), To[int16](input))
	assert.Equal(t, int32(42), To[int32](input))
	assert.Equal(t, int64(42), To[int64](input))
	assert.Equal(t, uint(42), To[uint](input))
	assert.Equal(t, uint8(42), To[uint8](input))
	assert.Equal(t, uint16(42), To[uint16](input))
	assert.Equal(t, uint32(42), To[uint32](input))
	assert.Equal(t, uint64(42), To[uint64](input))
}

func TestTo_AllFloatTypes(t *testing.T) {
	input := "3.14"

	assert.InDelta(t, float32(3.14), To[float32](input), 0.001)
	assert.InDelta(t, float64(3.14), To[float64](input), 0.001)
}

// ============================================================================
// 类型间互转测试
// ============================================================================

func TestTo_CrossTypeConversion(t *testing.T) {
	// int -> float64
	assert.InDelta(t, 42.0, To[float64](42), 0.001)

	// float64 -> int（截断）
	assert.Equal(t, 3, To[int](3.9))

	// bool -> string
	assert.Equal(t, "true", To[string](true))
	assert.Equal(t, "false", To[string](false))

	// int -> bool（只有 1 是 true）
	assert.True(t, To[bool](1))
	assert.False(t, To[bool](0))
	assert.False(t, To[bool](2))
}

// ============================================================================
// MustTo 函数测试
// ============================================================================

func TestMustTo_Success(t *testing.T) {
	assert.NotPanics(t, func() {
		assert.Equal(t, 42, MustTo[int]("42"))
	})

	assert.NotPanics(t, func() {
		assert.Equal(t, "3.14", MustTo[string](3.14))
	})

	assert.NotPanics(t, func() {
		assert.True(t, MustTo[bool]("yes"))
	})
}

func TestMustTo_Panic(t *testing.T) {
	assert.Panics(t, func() {
		MustTo[int]("not-a-number")
	})

	assert.Panics(t, func() {
		MustTo[float64]("invalid")
	})
}

// ============================================================================
// Duration 切片测试
// ============================================================================

func TestTo_DurationSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected []time.Duration
	}{
		{
			name:     "逗号分隔字符串",
			input:    "1h,30m,5s",
			expected: []time.Duration{time.Hour, 30 * time.Minute, 5 * time.Second},
		},
		{
			name:     "带空格的逗号分隔",
			input:    "1h, 30m, 5s",
			expected: []time.Duration{time.Hour, 30 * time.Minute, 5 * time.Second},
		},
		{
			name:     "[]any 转换",
			input:    []any{"1h", "30m", 5},
			expected: []time.Duration{time.Hour, 30 * time.Minute, 5 * time.Second},
		},
		{
			name:     "[]string 转换",
			input:    []string{"1h", "30m", "5s"},
			expected: []time.Duration{time.Hour, 30 * time.Minute, 5 * time.Second},
		},
		{
			name:     "[]int 转换（秒）",
			input:    []int{3600, 1800, 5},
			expected: []time.Duration{time.Hour, 30 * time.Minute, 5 * time.Second},
		},
		{
			name:     "空字符串",
			input:    "",
			expected: []time.Duration{},
		},
		{
			name:     "nil",
			input:    nil,
			expected: []time.Duration{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[[]time.Duration](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// ============================================================================
// Map 类型测试
// ============================================================================

func TestTo_StringMapAny(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected map[string]any
	}{
		{
			name:     "已是 map[string]any",
			input:    map[string]any{"a": 1, "b": "hello"},
			expected: map[string]any{"a": 1, "b": "hello"},
		},
		{
			name:     "map[string]string 转换",
			input:    map[string]string{"a": "1", "b": "2"},
			expected: map[string]any{"a": "1", "b": "2"},
		},
		{
			name:     "map[any]any 转换",
			input:    map[any]any{"a": 1, "b": "hello"},
			expected: map[string]any{"a": 1, "b": "hello"},
		},
		{
			name:     "nil",
			input:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[map[string]any](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTo_StringMapString(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected map[string]string
	}{
		{
			name:     "已是 map[string]string",
			input:    map[string]string{"a": "1", "b": "2"},
			expected: map[string]string{"a": "1", "b": "2"},
		},
		{
			name:     "map[string]any 转换",
			input:    map[string]any{"a": 1, "b": 3.14, "c": true},
			expected: map[string]string{"a": "1", "b": "3.14", "c": "true"},
		},
		{
			name:     "map[any]any 转换",
			input:    map[any]any{"a": 1, "b": "hello"},
			expected: map[string]string{"a": "1", "b": "hello"},
		},
		{
			name:     "nil",
			input:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[map[string]string](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTo_StringMapStringSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected map[string][]string
	}{
		{
			name:     "已是 map[string][]string",
			input:    map[string][]string{"a": {"1", "2"}, "b": {"3"}},
			expected: map[string][]string{"a": {"1", "2"}, "b": {"3"}},
		},
		{
			name:     "map[string]any 转换",
			input:    map[string]any{"a": []any{1, 2}, "b": "single"},
			expected: map[string][]string{"a": {"1", "2"}, "b": {"single"}},
		},
		{
			name:     "nil",
			input:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := To[map[string][]string](tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToE_Map_Error(t *testing.T) {
	// 非 map 类型应返回错误
	_, err := ToE[map[string]any]("not-a-map")
	require.Error(t, err)

	// 不支持的 map 值类型
	_, err = ToE[map[string]int](map[string]any{"a": 1})
	require.Error(t, err)
}

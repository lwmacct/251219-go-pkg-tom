package cast

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ============================================================================
// 标量类型转换函数
// ============================================================================

// toFloat64E 将任意值转换为 float64。
func toFloat64E(v any) (float64, error) {
	if v == nil {
		return 0, nil
	}

	switch val := v.(type) {
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case int:
		return float64(val), nil
	case int8:
		return float64(val), nil
	case int16:
		return float64(val), nil
	case int32:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case uint:
		return float64(val), nil
	case uint8:
		return float64(val), nil
	case uint16:
		return float64(val), nil
	case uint32:
		return float64(val), nil
	case uint64:
		return float64(val), nil
	case bool:
		if val {
			return 1, nil
		}
		return 0, nil
	case string:
		if val == "" {
			return 0, nil
		}
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return 0, fmt.Errorf("无法将字符串 %q 转换为 float64: %w", val, err)
		}
		return f, nil
	case json.Number:
		f, err := val.Float64()
		if err != nil {
			return 0, fmt.Errorf("无法将 json.Number 转换为 float64: %w", err)
		}
		return f, nil
	default:
		return 0, fmt.Errorf("无法将 %T 转换为 float64", v)
	}
}

// toInt64E 将任意值转换为 int64。
func toInt64E(v any) (int64, error) {
	if v == nil {
		return 0, nil
	}

	switch val := v.(type) {
	case int64:
		return val, nil
	case int:
		return int64(val), nil
	case int8:
		return int64(val), nil
	case int16:
		return int64(val), nil
	case int32:
		return int64(val), nil
	case uint:
		//nolint:gosec // uint -> int64 溢出是类型转换的预期行为
		return int64(val), nil
	case uint8:
		return int64(val), nil
	case uint16:
		return int64(val), nil
	case uint32:
		return int64(val), nil
	case uint64:
		if val > math.MaxInt64 {
			return math.MaxInt64, nil
		}
		return int64(val), nil
	case float32:
		return int64(val), nil
	case float64:
		return int64(val), nil
	case bool:
		if val {
			return 1, nil
		}
		return 0, nil
	case string:
		if val == "" {
			return 0, nil
		}
		// 尝试整数解析
		if i, err := strconv.ParseInt(val, 10, 64); err == nil {
			return i, nil
		}
		// 尝试浮点数解析然后转整数
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return int64(f), nil
		}
		return 0, fmt.Errorf("无法将字符串 %q 转换为 int64", val)
	case json.Number:
		if i, err := val.Int64(); err == nil {
			return i, nil
		}
		if f, err := val.Float64(); err == nil {
			return int64(f), nil
		}
		return 0, errors.New("无法将 json.Number 转换为 int64")
	default:
		return 0, fmt.Errorf("无法将 %T 转换为 int64", v)
	}
}

// toUint64E 将任意值转换为 uint64。
//
//nolint:gocyclo // 类型转换函数本质上需要多分支处理各种类型
func toUint64E(v any) (uint64, error) {
	if v == nil {
		return 0, nil
	}

	switch val := v.(type) {
	case uint64:
		return val, nil
	case uint:
		return uint64(val), nil
	case uint8:
		return uint64(val), nil
	case uint16:
		return uint64(val), nil
	case uint32:
		return uint64(val), nil
	case int:
		if val < 0 {
			return 0, nil
		}
		return uint64(val), nil
	case int8:
		if val < 0 {
			return 0, nil
		}
		return uint64(val), nil
	case int16:
		if val < 0 {
			return 0, nil
		}
		return uint64(val), nil
	case int32:
		if val < 0 {
			return 0, nil
		}
		return uint64(val), nil
	case int64:
		if val < 0 {
			return 0, nil
		}
		return uint64(val), nil
	case float32:
		if val < 0 {
			return 0, nil
		}
		return uint64(val), nil
	case float64:
		if val < 0 {
			return 0, nil
		}
		return uint64(val), nil
	case bool:
		if val {
			return 1, nil
		}
		return 0, nil
	case string:
		if val == "" {
			return 0, nil
		}
		if u, err := strconv.ParseUint(val, 10, 64); err == nil {
			return u, nil
		}
		// 尝试浮点数解析然后转无符号整数
		if f, err := strconv.ParseFloat(val, 64); err == nil && f >= 0 {
			return uint64(f), nil
		}
		return 0, fmt.Errorf("无法将字符串 %q 转换为 uint64", val)
	case json.Number:
		if u, err := strconv.ParseUint(string(val), 10, 64); err == nil {
			return u, nil
		}
		if f, err := val.Float64(); err == nil && f >= 0 {
			return uint64(f), nil
		}
		return 0, errors.New("无法将 json.Number 转换为 uint64")
	default:
		return 0, fmt.Errorf("无法将 %T 转换为 uint64", v)
	}
}

// toBoolE 将任意值转换为 bool。
func toBoolE(v any) (bool, error) {
	if v == nil {
		return false, nil
	}

	switch val := v.(type) {
	case bool:
		return val, nil
	case string:
		switch strings.ToLower(val) {
		case "1", "t", "true", "yes", "y", "on":
			return true, nil
		case "0", "f", "false", "no", "n", "off", "":
			return false, nil
		default:
			return false, fmt.Errorf("无法将字符串 %q 转换为 bool", val)
		}
	case int:
		return val == 1, nil
	case int8:
		return val == 1, nil
	case int16:
		return val == 1, nil
	case int32:
		return val == 1, nil
	case int64:
		return val == 1, nil
	case uint:
		return val == 1, nil
	case uint8:
		return val == 1, nil
	case uint16:
		return val == 1, nil
	case uint32:
		return val == 1, nil
	case uint64:
		return val == 1, nil
	case float32:
		return val == 1.0, nil
	case float64:
		return val == 1.0, nil
	default:
		return false, fmt.Errorf("无法将 %T 转换为 bool", v)
	}
}

// toIntE 将任意值转换为 int。
func toIntE(v any) (int, error) {
	i, err := toInt64E(v)
	return int(i), err
}

// toUintE 将任意值转换为 uint。
func toUintE(v any) (uint, error) {
	u, err := toUint64E(v)
	return uint(u), err
}

// toStringE 将任意值转换为 string。
func toStringE(v any) (string, error) {
	if v == nil {
		return "", nil
	}

	switch val := v.(type) {
	case string:
		return val, nil
	case []byte:
		return string(val), nil
	case json.Number:
		return string(val), nil
	case fmt.Stringer:
		return val.String(), nil
	case bool:
		if val {
			return "true", nil
		}
		return "false", nil
	case int:
		return strconv.FormatInt(int64(val), 10), nil
	case int8:
		return strconv.FormatInt(int64(val), 10), nil
	case int16:
		return strconv.FormatInt(int64(val), 10), nil
	case int32:
		return strconv.FormatInt(int64(val), 10), nil
	case int64:
		return strconv.FormatInt(val, 10), nil
	case uint:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint32:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint64:
		return strconv.FormatUint(val, 10), nil
	case float32:
		return formatFloat(float64(val)), nil
	case float64:
		return formatFloat(val), nil
	default:
		// 尝试 JSON 序列化
		data, err := json.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("无法将 %T 转换为 string: %w", v, err)
		}
		return string(data), nil
	}
}

// formatFloat 将 float64 格式化为字符串，去除尾部零。
func formatFloat(f float64) string {
	// 整数形式的浮点数不显示小数点
	if math.Floor(f) == f && f >= math.MinInt64 && f <= math.MaxInt64 {
		return strconv.FormatInt(int64(f), 10)
	}
	// 使用 -1 精度让 Go 选择最短表示
	return strconv.FormatFloat(f, 'f', -1, 64)
}

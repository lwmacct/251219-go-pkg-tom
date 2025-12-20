package cast

import (
	"encoding/json"
	"fmt"
	"time"
)

// toDurationE 将任意值转换为 time.Duration。
//
// 支持的输入格式：
//   - time.Duration: 直接返回
//   - string: 使用 time.ParseDuration 解析，如 "1h30m"、"5s"、"100ms"
//   - int/int64: 视为秒数
//   - float64: 视为秒数（支持小数）
//   - json.Number: 先转为数值再处理
func toDurationE(v any) (time.Duration, error) {
	if v == nil {
		return 0, nil
	}

	switch val := v.(type) {
	case time.Duration:
		return val, nil

	case string:
		if val == "" {
			return 0, nil
		}
		d, err := time.ParseDuration(val)
		if err != nil {
			return 0, fmt.Errorf("无法将字符串 %q 转换为 time.Duration: %w", val, err)
		}
		return d, nil

	case int:
		return time.Duration(val) * time.Second, nil
	case int8:
		return time.Duration(val) * time.Second, nil
	case int16:
		return time.Duration(val) * time.Second, nil
	case int32:
		return time.Duration(val) * time.Second, nil
	case int64:
		return time.Duration(val) * time.Second, nil

	case uint:
		//nolint:gosec // uint -> int64 溢出在此上下文可接受
		return time.Duration(val) * time.Second, nil
	case uint8:
		return time.Duration(val) * time.Second, nil
	case uint16:
		return time.Duration(val) * time.Second, nil
	case uint32:
		return time.Duration(val) * time.Second, nil
	case uint64:
		//nolint:gosec // uint64 -> int64 溢出在此上下文可接受
		return time.Duration(val) * time.Second, nil

	case float32:
		return time.Duration(float64(val) * float64(time.Second)), nil
	case float64:
		return time.Duration(val * float64(time.Second)), nil

	case json.Number:
		// 优先尝试整数
		if i, err := val.Int64(); err == nil {
			return time.Duration(i) * time.Second, nil
		}
		// 其次尝试浮点数
		if f, err := val.Float64(); err == nil {
			return time.Duration(f * float64(time.Second)), nil
		}
		// 最后尝试作为字符串解析
		return toDurationE(string(val))

	default:
		return 0, fmt.Errorf("无法将 %T 转换为 time.Duration", v)
	}
}

package cast

import (
	"encoding/json"
	"fmt"
	"time"
)

// timeFormats 定义支持的时间格式（按优先级排序）
var timeFormats = []string{
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
	"2006/01/02",
	"02-01-2006",
	"02/01/2006",
	"01-02-2006",
	"01/02/2006",
	time.RFC1123,
	time.RFC1123Z,
	time.RFC822,
	time.RFC822Z,
	time.RFC850,
	time.ANSIC,
	time.UnixDate,
	time.RubyDate,
}

// toTimeE 将任意值转换为 time.Time。
//
// 支持的输入格式：
//   - time.Time: 直接返回
//   - string: 自动探测多种时间格式
//   - int/int64: 视为 Unix 时间戳（秒）
//   - float64: 视为 Unix 时间戳（支持小数秒）
//   - json.Number: 先转为数值再处理
func toTimeE(v any) (time.Time, error) {
	if v == nil {
		return time.Time{}, nil
	}

	switch val := v.(type) {
	case time.Time:
		return val, nil

	case *time.Time:
		if val == nil {
			return time.Time{}, nil
		}
		return *val, nil

	case string:
		if val == "" {
			return time.Time{}, nil
		}
		return parseTimeString(val)

	case int:
		return time.Unix(int64(val), 0), nil
	case int32:
		return time.Unix(int64(val), 0), nil
	case int64:
		return time.Unix(val, 0), nil

	case uint:
		//nolint:gosec // uint -> int64 溢出在此上下文可接受
		return time.Unix(int64(val), 0), nil
	case uint32:
		return time.Unix(int64(val), 0), nil
	case uint64:
		//nolint:gosec // uint64 -> int64 溢出在此上下文可接受
		return time.Unix(int64(val), 0), nil

	case float32:
		return unixFloatToTime(float64(val)), nil
	case float64:
		return unixFloatToTime(val), nil

	case json.Number:
		// 优先尝试整数时间戳
		if i, err := val.Int64(); err == nil {
			return time.Unix(i, 0), nil
		}
		// 其次尝试浮点数时间戳
		if f, err := val.Float64(); err == nil {
			return unixFloatToTime(f), nil
		}
		// 最后尝试作为字符串解析
		return parseTimeString(string(val))

	default:
		return time.Time{}, fmt.Errorf("无法将 %T 转换为 time.Time", v)
	}
}

// parseTimeString 尝试用多种格式解析时间字符串
func parseTimeString(s string) (time.Time, error) {
	for _, format := range timeFormats {
		if t, err := time.Parse(format, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法将字符串 %q 转换为 time.Time：未匹配任何支持的格式", s)
}

// unixFloatToTime 将浮点数 Unix 时间戳转换为 time.Time
func unixFloatToTime(f float64) time.Time {
	sec := int64(f)
	nsec := int64((f - float64(sec)) * 1e9)
	return time.Unix(sec, nsec)
}

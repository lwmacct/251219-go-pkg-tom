package cast

import (
	"fmt"
	"reflect"
	"time"
)

// To 将任意值转换为目标类型 T。
// 转换失败时返回 T 的零值。
func To[T any](v any) T {
	result, _ := ToE[T](v)
	return result
}

// MustTo 将任意值转换为目标类型 T，失败时 panic。
// 适用于确信不会失败的场景，简化代码。
//
// 用法:
//
//	i := cast.MustTo[int]("42")     // 42
//	s := cast.MustTo[string](3.14) // "3.14"
func MustTo[T any](v any) T {
	result, err := ToE[T](v)
	if err != nil {
		panic(err)
	}
	return result
}

// ToE 将任意值转换为目标类型 T，并返回错误信息。
// 如果转换不可行则返回错误。
//
// 支持的目标类型：
//   - 标量：bool, string, int*, uint*, float*
//   - 时间：time.Duration, time.Time
//   - 切片：[]int, []string, []float64, []bool, []any, []byte, []time.Duration
//   - Map：map[string]any, map[string]string, map[string][]string
func ToE[T any](v any) (T, error) {
	var zero T
	targetType := reflect.TypeOf(zero)

	// 处理 nil 目标类型（T 是 interface{}）
	if targetType == nil {
		if v == nil {
			return zero, nil
		}
		// T 是 any/interface{}，直接返回
		return any(v).(T), nil
	}

	// 根据目标类型分发
	switch targetType.Kind() {
	case reflect.Bool:
		result, err := toBoolE(v)
		return any(result).(T), err

	case reflect.String:
		result, err := toStringE(v)
		return any(result).(T), err

	case reflect.Int:
		result, err := toIntE(v)
		return any(result).(T), err
	case reflect.Int8:
		result, err := toInt64E(v)
		return any(int8(result)).(T), err
	case reflect.Int16:
		result, err := toInt64E(v)
		return any(int16(result)).(T), err
	case reflect.Int32:
		result, err := toInt64E(v)
		return any(int32(result)).(T), err
	case reflect.Int64:
		// 特殊处理 time.Duration
		if targetType == reflect.TypeFor[time.Duration]() {
			result, err := toDurationE(v)
			return any(result).(T), err
		}
		result, err := toInt64E(v)
		return any(result).(T), err

	case reflect.Uint:
		result, err := toUintE(v)
		return any(result).(T), err
	case reflect.Uint8:
		result, err := toUint64E(v)
		return any(uint8(result)).(T), err
	case reflect.Uint16:
		result, err := toUint64E(v)
		return any(uint16(result)).(T), err
	case reflect.Uint32:
		result, err := toUint64E(v)
		return any(uint32(result)).(T), err
	case reflect.Uint64:
		result, err := toUint64E(v)
		return any(result).(T), err

	case reflect.Float32:
		result, err := toFloat64E(v)
		return any(float32(result)).(T), err
	case reflect.Float64:
		result, err := toFloat64E(v)
		return any(result).(T), err

	case reflect.Struct:
		// 特殊处理 time.Time
		if targetType == reflect.TypeFor[time.Time]() {
			result, err := toTimeE(v)
			return any(result).(T), err
		}
		return zero, fmt.Errorf("不支持的结构体类型 %T", zero)

	case reflect.Slice:
		return toSliceT[T](v, targetType)

	case reflect.Map:
		return toMapT[T](v, targetType)

	default:
		return zero, fmt.Errorf("不支持的目标类型 %T", zero)
	}
}

// toSliceT 将值转换为切片类型 T
func toSliceT[T any](v any, targetType reflect.Type) (T, error) {
	var zero T
	elemType := targetType.Elem()

	// 特殊处理 []byte
	if elemType.Kind() == reflect.Uint8 {
		result, err := toBytesE(v)
		return any(result).(T), err
	}

	// 其他切片类型使用反射处理
	result, err := toSliceE(v, elemType)
	if err != nil {
		return zero, err
	}

	// 转换为目标类型
	if converted, ok := result.(T); ok {
		return converted, nil
	}

	return zero, fmt.Errorf("无法将 %T 转换为 %T", v, zero)
}

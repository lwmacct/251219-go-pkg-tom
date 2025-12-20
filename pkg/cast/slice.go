package cast

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

// toBytesE 将任意值转换为 []byte。
func toBytesE(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}

	switch val := v.(type) {
	case []byte:
		return val, nil
	case string:
		return []byte(val), nil
	default:
		// 尝试转为字符串再转 []byte
		s, err := toStringE(v)
		if err != nil {
			return nil, fmt.Errorf("无法将 %T 转换为 []byte", v)
		}
		return []byte(s), nil
	}
}

// toSliceE 将任意值转换为指定元素类型的切片。
// elemType 是目标切片的元素类型。
func toSliceE(v any, elemType reflect.Type) (any, error) {
	if v == nil {
		return reflect.MakeSlice(reflect.SliceOf(elemType), 0, 0).Interface(), nil
	}

	rv := reflect.ValueOf(v)

	// 处理字符串：按逗号分隔
	if rv.Kind() == reflect.String {
		return parseStringToSlice(rv.String(), elemType)
	}

	// 处理切片/数组
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		return convertSlice(rv, elemType)
	}

	// 单个值转为单元素切片
	return singleToSlice(v, elemType)
}

// parseStringToSlice 将逗号分隔的字符串解析为切片
func parseStringToSlice(s string, elemType reflect.Type) (any, error) {
	if s == "" {
		return reflect.MakeSlice(reflect.SliceOf(elemType), 0, 0).Interface(), nil
	}

	parts := strings.Split(s, ",")
	result := reflect.MakeSlice(reflect.SliceOf(elemType), 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		elem, err := convertToType(part, elemType)
		if err != nil {
			return nil, fmt.Errorf("解析 %q 时出错: %w", part, err)
		}
		result = reflect.Append(result, reflect.ValueOf(elem))
	}

	return result.Interface(), nil
}

// convertSlice 将切片/数组转换为目标元素类型的切片
func convertSlice(rv reflect.Value, elemType reflect.Type) (any, error) {
	length := rv.Len()
	result := reflect.MakeSlice(reflect.SliceOf(elemType), 0, length)

	for i := range length {
		elem := rv.Index(i).Interface()
		converted, err := convertToType(elem, elemType)
		if err != nil {
			return nil, fmt.Errorf("转换索引 %d 处的元素时出错: %w", i, err)
		}
		result = reflect.Append(result, reflect.ValueOf(converted))
	}

	return result.Interface(), nil
}

// singleToSlice 将单个值转换为单元素切片
func singleToSlice(v any, elemType reflect.Type) (any, error) {
	elem, err := convertToType(v, elemType)
	if err != nil {
		return nil, err
	}

	result := reflect.MakeSlice(reflect.SliceOf(elemType), 1, 1)
	result.Index(0).Set(reflect.ValueOf(elem))

	return result.Interface(), nil
}

// convertToType 将值转换为指定的反射类型
func convertToType(v any, targetType reflect.Type) (any, error) {
	switch targetType.Kind() {
	case reflect.Bool:
		return toBoolE(v)
	case reflect.String:
		return toStringE(v)
	case reflect.Int:
		return toIntE(v)
	case reflect.Int8:
		i, err := toInt64E(v)
		//nolint:gosec // int64 -> int8 溢出是类型转换的预期行为
		return int8(i), err
	case reflect.Int16:
		i, err := toInt64E(v)
		//nolint:gosec // int64 -> int16 溢出是类型转换的预期行为
		return int16(i), err
	case reflect.Int32:
		i, err := toInt64E(v)
		//nolint:gosec // int64 -> int32 溢出是类型转换的预期行为
		return int32(i), err
	case reflect.Int64:
		// 特殊处理 time.Duration
		if targetType == reflect.TypeFor[time.Duration]() {
			return toDurationE(v)
		}
		return toInt64E(v)
	case reflect.Uint:
		return toUintE(v)
	case reflect.Uint8:
		u, err := toUint64E(v)
		//nolint:gosec // uint64 -> uint8 溢出是类型转换的预期行为
		return uint8(u), err
	case reflect.Uint16:
		u, err := toUint64E(v)
		//nolint:gosec // uint64 -> uint16 溢出是类型转换的预期行为
		return uint16(u), err
	case reflect.Uint32:
		u, err := toUint64E(v)
		//nolint:gosec // uint64 -> uint32 溢出是类型转换的预期行为
		return uint32(u), err
	case reflect.Uint64:
		return toUint64E(v)
	case reflect.Float32:
		f, err := toFloat64E(v)
		return float32(f), err
	case reflect.Float64:
		return toFloat64E(v)
	case reflect.Interface:
		// any/interface{} 类型，直接返回
		return v, nil
	default:
		return nil, fmt.Errorf("不支持的切片元素类型: %v", targetType)
	}
}

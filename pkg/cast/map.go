package cast

import (
	"fmt"
	"reflect"
)

// ============================================================================
// Map 类型转换函数
// ============================================================================

// toStringMapAnyE 将任意值转换为 map[string]any。
//
// 支持的输入类型:
//   - map[string]any: 直接返回
//   - map[any]any: 将键转为字符串
//   - 其他 map 类型: 通过反射逐键转换
//
//nolint:nilnil // nil 输入返回 nil map 是期望行为
func toStringMapAnyE(v any) (map[string]any, error) {
	if v == nil {
		return nil, nil
	}

	switch m := v.(type) {
	case map[string]any:
		return m, nil

	case map[string]string:
		result := make(map[string]any, len(m))
		for k, val := range m {
			result[k] = val
		}
		return result, nil

	case map[any]any:
		result := make(map[string]any, len(m))
		for k, val := range m {
			key, err := toStringE(k)
			if err != nil {
				return nil, fmt.Errorf("无法将键 %v 转换为 string: %w", k, err)
			}
			result[key] = val
		}
		return result, nil

	default:
		// 使用反射处理其他 map 类型
		rv := reflect.ValueOf(v)
		if rv.Kind() != reflect.Map {
			return nil, fmt.Errorf("无法将 %T 转换为 map[string]any", v)
		}

		result := make(map[string]any, rv.Len())
		for _, key := range rv.MapKeys() {
			keyStr, err := toStringE(key.Interface())
			if err != nil {
				return nil, fmt.Errorf("无法将键 %v 转换为 string: %w", key.Interface(), err)
			}
			result[keyStr] = rv.MapIndex(key).Interface()
		}
		return result, nil
	}
}

// toStringMapStringE 将任意值转换为 map[string]string。
//
// 支持的输入类型:
//   - map[string]string: 直接返回
//   - map[string]any: 将值转为字符串
//   - map[any]any: 将键和值都转为字符串
//   - 其他 map 类型: 通过反射逐键值转换
//
//nolint:nilnil // nil 输入返回 nil map 是期望行为
func toStringMapStringE(v any) (map[string]string, error) {
	if v == nil {
		return nil, nil
	}

	switch m := v.(type) {
	case map[string]string:
		return m, nil

	case map[string]any:
		result := make(map[string]string, len(m))
		for k, val := range m {
			str, err := toStringE(val)
			if err != nil {
				return nil, fmt.Errorf("无法将键 %q 的值 %v 转换为 string: %w", k, val, err)
			}
			result[k] = str
		}
		return result, nil

	case map[any]any:
		result := make(map[string]string, len(m))
		for k, val := range m {
			key, err := toStringE(k)
			if err != nil {
				return nil, fmt.Errorf("无法将键 %v 转换为 string: %w", k, err)
			}
			str, err := toStringE(val)
			if err != nil {
				return nil, fmt.Errorf("无法将键 %q 的值 %v 转换为 string: %w", key, val, err)
			}
			result[key] = str
		}
		return result, nil

	default:
		// 使用反射处理其他 map 类型
		rv := reflect.ValueOf(v)
		if rv.Kind() != reflect.Map {
			return nil, fmt.Errorf("无法将 %T 转换为 map[string]string", v)
		}

		result := make(map[string]string, rv.Len())
		for _, key := range rv.MapKeys() {
			keyStr, err := toStringE(key.Interface())
			if err != nil {
				return nil, fmt.Errorf("无法将键 %v 转换为 string: %w", key.Interface(), err)
			}
			valStr, err := toStringE(rv.MapIndex(key).Interface())
			if err != nil {
				return nil, fmt.Errorf("无法将键 %q 的值转换为 string: %w", keyStr, err)
			}
			result[keyStr] = valStr
		}
		return result, nil
	}
}

// toStringMapStringSliceE 将任意值转换为 map[string][]string。
//
// 支持的输入类型:
//   - map[string][]string: 直接返回
//   - map[string]any: 将值转为 []string
//   - map[any]any: 将键转为 string，值转为 []string
//   - 其他 map 类型: 通过反射逐键值转换
//
//nolint:nilnil // nil 输入返回 nil map 是期望行为
func toStringMapStringSliceE(v any) (map[string][]string, error) {
	if v == nil {
		return nil, nil
	}

	switch m := v.(type) {
	case map[string][]string:
		return m, nil

	case map[string]any:
		result := make(map[string][]string, len(m))
		for k, val := range m {
			slice, err := toStringSliceE(val)
			if err != nil {
				return nil, fmt.Errorf("无法将键 %q 的值 %v 转换为 []string: %w", k, val, err)
			}
			result[k] = slice
		}
		return result, nil

	case map[any]any:
		result := make(map[string][]string, len(m))
		for k, val := range m {
			key, err := toStringE(k)
			if err != nil {
				return nil, fmt.Errorf("无法将键 %v 转换为 string: %w", k, err)
			}
			slice, err := toStringSliceE(val)
			if err != nil {
				return nil, fmt.Errorf("无法将键 %q 的值 %v 转换为 []string: %w", key, val, err)
			}
			result[key] = slice
		}
		return result, nil

	default:
		// 使用反射处理其他 map 类型
		rv := reflect.ValueOf(v)
		if rv.Kind() != reflect.Map {
			return nil, fmt.Errorf("无法将 %T 转换为 map[string][]string", v)
		}

		result := make(map[string][]string, rv.Len())
		for _, key := range rv.MapKeys() {
			keyStr, err := toStringE(key.Interface())
			if err != nil {
				return nil, fmt.Errorf("无法将键 %v 转换为 string: %w", key.Interface(), err)
			}
			slice, err := toStringSliceE(rv.MapIndex(key).Interface())
			if err != nil {
				return nil, fmt.Errorf("无法将键 %q 的值转换为 []string: %w", keyStr, err)
			}
			result[keyStr] = slice
		}
		return result, nil
	}
}

// toStringSliceE 将任意值转换为 []string（辅助函数）。
func toStringSliceE(v any) ([]string, error) {
	if v == nil {
		return nil, nil
	}

	switch val := v.(type) {
	case []string:
		return val, nil

	case []any:
		result := make([]string, len(val))
		for i, item := range val {
			str, err := toStringE(item)
			if err != nil {
				return nil, fmt.Errorf("索引 %d 处转换失败: %w", i, err)
			}
			result[i] = str
		}
		return result, nil

	case string:
		// 单个字符串转为单元素切片
		return []string{val}, nil

	default:
		// 尝试反射处理
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
			result := make([]string, rv.Len())
			for i := range rv.Len() {
				str, err := toStringE(rv.Index(i).Interface())
				if err != nil {
					return nil, fmt.Errorf("索引 %d 处转换失败: %w", i, err)
				}
				result[i] = str
			}
			return result, nil
		}

		// 单个值转为单元素切片
		str, err := toStringE(v)
		if err != nil {
			return nil, err
		}
		return []string{str}, nil
	}
}

// toMapT 将值转换为 Map 类型 T
func toMapT[T any](v any, targetType reflect.Type) (T, error) {
	var zero T
	keyType := targetType.Key()
	elemType := targetType.Elem()

	// 目前只支持 string 作为键类型
	if keyType.Kind() != reflect.String {
		return zero, fmt.Errorf("不支持的 Map 键类型: %v，仅支持 string", keyType)
	}

	// 根据值类型分发
	switch elemType.Kind() {
	case reflect.Interface:
		// map[string]any
		result, err := toStringMapAnyE(v)
		if err != nil {
			return zero, err
		}
		//nolint:forcetypeassert // 已确认 T 为 map[string]any
		return any(result).(T), nil

	case reflect.String:
		// map[string]string
		result, err := toStringMapStringE(v)
		if err != nil {
			return zero, err
		}
		//nolint:forcetypeassert // 已确认 T 为 map[string]string
		return any(result).(T), nil

	case reflect.Slice:
		// 检查是否是 map[string][]string
		if elemType.Elem().Kind() == reflect.String {
			result, err := toStringMapStringSliceE(v)
			if err != nil {
				return zero, err
			}
			//nolint:forcetypeassert // 已确认 T 为 map[string][]string
			return any(result).(T), nil
		}
		return zero, fmt.Errorf("不支持的 Map 值类型: %v", elemType)

	default:
		return zero, fmt.Errorf("不支持的 Map 值类型: %v", elemType)
	}
}

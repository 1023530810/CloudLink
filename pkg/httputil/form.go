package httputil

import (
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

// EncodeForm 将结构体编码为 application/x-www-form-urlencoded 格式
func EncodeForm(data interface{}) (string, error) {
	values := url.Values{}

	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return "", nil
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// 获取 form tag
		tag := field.Tag.Get("form")
		if tag == "" || tag == "-" {
			continue
		}

		// 处理 omitempty
		omitEmpty := strings.Contains(tag, "omitempty")
		fieldName := strings.Split(tag, ",")[0]

		// 检查是否为空值
		if omitEmpty && isZeroValue(fieldValue) {
			continue
		}

		// 转换值为字符串
		strValue := valueToString(fieldValue)
		if strValue != "" {
			values.Set(fieldName, strValue)
		}
	}

	return values.Encode(), nil
}

// EncodeFormMap 将 map 编码为 application/x-www-form-urlencoded 格式
func EncodeFormMap(data map[string]interface{}) string {
	values := url.Values{}

	for key, val := range data {
		if val == nil {
			continue
		}

		strValue := valueToString(reflect.ValueOf(val))
		if strValue != "" {
			values.Set(key, strValue)
		}
	}

	return values.Encode()
}

// DecodeForm 将 application/x-www-form-urlencoded 格式解码为 map
func DecodeForm(formData string) (map[string]string, error) {
	values, err := url.ParseQuery(formData)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for key, vals := range values {
		if len(vals) > 0 {
			result[key] = vals[0]
		}
	}

	return result, nil
}

// valueToString 将反射值转换为字符串
func valueToString(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	default:
		return ""
	}
}

// isZeroValue 检查值是否为零值
func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map:
		return v.IsNil()
	default:
		return false
	}
}

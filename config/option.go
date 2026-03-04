package config

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/mengnan827/xy/encoding"
)

// 解析器
type Decoder func(*KeyValue, map[string]any) error

// 占位符 处理器 例如: ${NACOS_PORT:8848}
type Resolver func(map[string]any) error

// 合并器
type Merge func(dst any, src any) error

type (
	Option  func(*options)
	options struct {
		sources  []Source
		decoder  Decoder
		resolver Resolver
		merge    Merge
	}
)

func WithSource(s ...Source) Option {
	return func(o *options) {
		o.sources = s
	}
}

func WithDecoder(d Decoder) Option {
	return func(o *options) {
		o.decoder = d
	}
}

func WithResolver(r Resolver) Option {
	return func(o *options) {
		o.resolver = r
	}
}

func WithMergeFunc(m Merge) Option {
	return func(o *options) {
		o.merge = m
	}
}

func WithResolveActualTypes(enableConvertToType bool) Option {
	return func(o *options) {
		o.resolver = newActualTypesResolver(enableConvertToType)
	}
}

func newActualTypesResolver(enableConvertToType bool) func(map[string]any) error {
	return func(input map[string]any) error {
		mapper := mapper(input)
		return resolver(input, mapper, enableConvertToType)
	}
}

func defaultResolver(input map[string]any) error {
	mapper := mapper(input)
	return resolver(input, mapper, false)
}

func resolver(input map[string]any, mapper func(name string) string, toType bool) error {
	var resolve func(map[string]any) error
	resolve = func(sub map[string]any) error {
		for k, v := range sub {
			switch vt := v.(type) {
			case string:
				sub[k] = expand(vt, mapper, toType)
			case map[string]any:
				if err := resolve(vt); err != nil {
					return err
				}
			case []any:
				for i, t := range vt {
					switch it := t.(type) {
					case string:
						vt[i] = expand(it, mapper, toType)
					case map[string]any:
						if err := resolve(it); err != nil {
							return err
						}
					}
				}
				sub[k] = vt
			}
		}
		return nil
	}
	return resolve(input)
}

func mapper(input map[string]any) func(name string) string {
	mapper := func(name string) string {
		args := strings.SplitN(strings.TrimSpace(name), ":", 2)
		if v, has := readValue(input, args[0]); has {
			s, _ := v.String()
			return s
		} else if len(args) > 1 {
			return args[1]
		}
		return ""
	}
	return mapper
}

func convertToType(input string) any {
	if strings.HasPrefix(input, "\"") && strings.HasSuffix(input, "\"") {
		return strings.Trim(input, "\"")
	}
	if input == "true" || input == "false" {
		b, _ := strconv.ParseBool(input)
		return b
	}
	if strings.Contains(input, ".") {
		if f, err := strconv.ParseFloat(input, 64); err == nil {
			return f
		}
	}
	if i, err := strconv.ParseInt(input, 10, 64); err == nil {
		return i
	}
	return input
}

func defaultDecoder(keyValue *KeyValue, target map[string]any) error {
	// 默认解析器
	if len(keyValue.Format) <= 0 {
		keys := strings.Split(keyValue.Key, ".")
		for i, key := range keys {
			if i == len(keys)-1 {
				target[key] = keyValue.Value
			} else {
				sub := make(map[string]any)
				target[key] = sub
				target = sub
			}
		}
		return nil
	}
	if codeC := encoding.GetCodec(keyValue.Format); codeC != nil {
		return codeC.Unmarshal(keyValue.Value, &target)
	}
	return fmt.Errorf("unsupported key: %s format: %s", keyValue.Key, keyValue.Format)
}

func expand(s string, mapping func(string) string, toType bool) any {
	r := regexp.MustCompile(`\${(.*?)}`)
	re := r.FindAllStringSubmatch(s, -1)
	var ct any
	for _, i := range re {
		if len(i) == 2 {
			m := mapping(i[1])
			if toType {
				ct = convertToType(m)
				return ct
			}
			s = strings.ReplaceAll(s, i[0], m)
		}
	}
	return s
}

package config

// 解析器
type Decoder func(*KeyValue, map[string]any) error

// 占位符 处理器 例如: ${NACOS_PORT:8848}
type Resolver func(map[string]any) error

// 合并器
type Merge func(dst any, src any) error

type Option func(*options)
type options struct {
	sources  []Source
	decoder  Decoder
	resolver Resolver
	merge    Merge
}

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

func defaultDecoder(keyValue *KeyValue, target map[string]any) error {
	if len(keyValue.Format) <= 0 {

	}
}

package config

type KeyValue struct {
	Key    string // key
	Value  []byte // value
	Format string // 存储格式 YAML TOML ....
}

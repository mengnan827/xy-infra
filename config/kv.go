package config

type KeyValue struct {
	Key    string // key
	Value  []byte // value
	Format string // 存储格式 YAML TOML ....
}

type BaseConfig struct {
	// nacos 配置
	NacosConfig
	// 应用名称
	AppName string `json:"app_name"`
	// 应用版本
	AppVersion string `json:"app_version"`
}

type NacosConfig struct {
	DataId    string `json:"data_id"`
	Group     string `json:"group"`
	Namespace string `json:"namespace"`
	Url       string `json:"url"`
	Port      uint64 `json:"port"`
}

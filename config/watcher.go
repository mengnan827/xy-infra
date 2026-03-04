package config

type Watcher interface {
	/**
	发生阻塞, 直到满足以下任一条件
	1. 配置发生变化
	2. 调用Stop()方法
	3. 发生错误
	*/
	Next() ([]*KeyValue, error)
	// 停止监听
	Stop() error
}

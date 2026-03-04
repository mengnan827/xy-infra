package config

type Source interface {
	Load() ([]*KeyValue, error)
	Watch() (Watcher, error)
}

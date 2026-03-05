package env

import (
	"os"
	"strings"

	"github.com/mengnan827/xy/config"
)

type env struct {
	prefixes []string
}

func NewSource() config.Source {
	return &env{}
}

func (e *env) Load() (kvs []*config.KeyValue, err error) {
	return e.load(os.Environ()), nil
}

func (e *env) load(envs []string) []*config.KeyValue {
	var kvs []*config.KeyValue
	for _, env := range envs {
		k, v, _ := strings.Cut(env, "=")
		if k == "" {
			continue
		}
		kvs = append(kvs, &config.KeyValue{
			Key:   k,
			Value: []byte(v),
		})
	}
	return kvs
}

func (e *env) Watch() (config.Watcher, error) {
	w, err := NewWatcher()
	if err != nil {
		return nil, err
	}
	return w, nil
}

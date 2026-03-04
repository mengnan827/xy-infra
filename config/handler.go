package config

import (
	"bytes"
	"encoding/gob"
	"sync"
)

type Handler interface {
	Value(string) (Value, bool)
	Source( ([]byte, error)
	Resolve() error
	Merge(...*KeyValue) error
}

type HandlerValue struct {
	lock   sync.Mutex
	values map[string]any
}

// 深拷贝 Map
func cloneMap(src map[string]any) (map[string]any, error) {
	// https://gist.github.com/soroushjp/0ec92102641ddfc3ad5515ca76405f4d
	var buf bytes.Buffer
	gob.Register(map[string]any{})
	gob.Register([]any{})
	enc := gob.NewEncoder(&buf)
	dec := gob.NewDecoder(&buf)
	err := enc.Encode(src)
	if err != nil {
		return nil, err
	}
	var clone map[string]any
	err = dec.Decode(&clone)
	if err != nil {
		return nil, err
	}
	return clone, nil
}

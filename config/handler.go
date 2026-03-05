package config

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

type Handler interface {
	Value(string) (Value, bool)
	Source() ([]byte, error)
	Resolve() error
	Merge(...*KeyValue) error
}

type HandlerValue struct {
	lock    sync.Mutex
	options options
	values  map[string]any
}

func newHandlerValue(opts options) Handler {
	return &HandlerValue{
		options: opts,
		values:  make(map[string]any),
		lock:    sync.Mutex{},
	}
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

func convertMap(src any) any {
	switch m := src.(type) {
	case map[string]any:
		dst := make(map[string]any, len(m))
		for k, v := range m {
			dst[k] = convertMap(v)
		}
		return dst
	case map[any]any:
		dst := make(map[string]any, len(m))
		for k, v := range m {
			dst[fmt.Sprint(k)] = convertMap(v)
		}
		return dst
	case []any:
		dst := make([]any, len(m))
		for k, v := range m {
			dst[k] = convertMap(v)
		}
		return dst
	case []byte:
		return string(m)
	default:
		return src
	}
}

func (h *HandlerValue) cloneMap() (map[string]any, error) {
	h.lock.Lock()
	defer h.lock.Unlock()
	return cloneMap(h.values)
}

func (h *HandlerValue) Merge(kvs ...*KeyValue) error {
	deepCopyMap, err := h.cloneMap()
	if err != nil {
		return err
	}
	h.lock.Lock()
	defer h.lock.Unlock()
	for _, kv := range kvs {
		next := make(map[string]any)
		if err = h.options.decoder(kv, next); err != nil {
			return err
		}
		if err = h.options.merge(&deepCopyMap, convertMap(next)); err != nil {
			return err
		}
	}
	h.values = deepCopyMap
	return nil
}

func (h *HandlerValue) Source() ([]byte, error) {
	h.lock.Lock()
	defer h.lock.Unlock()
	return marshalJSON(convertMap(h.values))
}

func (h *HandlerValue) Resolve() error {
	h.lock.Lock()
	defer h.lock.Unlock()
	return h.options.resolver(h.values)
}

func (h *HandlerValue) Value(key string) (Value, bool) {
	h.lock.Lock()
	defer h.lock.Unlock()
	return readValue(h.values, key)
}

func readValue(values map[string]any, path string) (Value, bool) {
	var (
		next = values
		keys = strings.Split(path, ".")
		last = len(keys) - 1
	)
	for idx, key := range keys {
		value, ok := next[key]
		if !ok {
			return nil, false
		}
		if idx == last {
			av := &atomicValue{}
			av.Store(value)
			return av, true
		}
		switch vm := value.(type) {
		case map[string]any:
			next = vm
		default:
			return nil, false
		}
	}
	return nil, false
}

func marshalJSON(v any) ([]byte, error) {
	return json.Marshal(v)
}

func unmarshalJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

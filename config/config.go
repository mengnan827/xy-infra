package config

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"time"

	"dario.cat/mergo"
	_ "github.com/mengnan827/xy/encoding/toml"
	_ "github.com/mengnan827/xy/encoding/xml"
	_ "github.com/mengnan827/xy/encoding/yaml"
)

var ErrKeyNotFound = errors.New("key Not Found")

type Observer func(string, Value)

type Config interface {
	Load() error
	Scan(v any) error
	Value(key string) Value
	Watch(key string, o Observer) error
	Close() error
}

type config struct {
	opts         options
	handlerValue Handler
	cached       sync.Map
	observers    sync.Map
	watchers     []Watcher
}

func New(opts ...Option) Config {
	o := options{
		decoder:  defaultDecoder,
		resolver: defaultResolver,
		merge: func(dst, src any) error {
			// override
			return mergo.Map(dst, src, mergo.WithOverride)
		},
	}
	for _, opt := range opts {
		opt(&o)
	}
	return &config{
		opts:         o,
		handlerValue: newHandlerValue(o),
	}
}

func (c *config) Load() error {
	for _, src := range c.opts.sources {
		kvs, err := src.Load()
		if err != nil {
			return err
		}
		if err = c.handlerValue.Merge(kvs...); err != nil {
			return err
		}
		w, err := src.Watch()
		if err != nil {
			return err
		}
		c.watchers = append(c.watchers, w)
		go c.watch(w)
	}
	if err := c.handlerValue.Resolve(); err != nil {
		return err
	}
	return nil
}

func (c *config) watch(w Watcher) {
	for {
		kvs, err := w.Next()
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			time.Sleep(time.Second)
			continue
		}
		if err := c.handlerValue.Merge(kvs...); err != nil {
			continue
		}
		if err := c.handlerValue.Resolve(); err != nil {
			continue
		}
		c.cached.Range(func(key, value any) bool {
			k := key.(string)
			v := value.(Value)
			if n, ok := c.handlerValue.Value(k); ok && reflect.TypeOf(n.Load()) == reflect.TypeOf(v.Load()) && !reflect.DeepEqual(n.Load(), v.Load()) {
				v.Store(n.Load())
				if o, ok := c.observers.Load(k); ok {
					o.(Observer)(k, v)
				}
			}
			return true
		})
	}
}

func (c *config) Value(key string) Value {
	if v, ok := c.cached.Load(key); ok {
		return v.(Value)
	}
	if v, ok := c.handlerValue.Value(key); ok {
		c.cached.Store(key, v)
		return v
	}
	return &errValue{err: ErrKeyNotFound}
}

func (c *config) Scan(v any) error {
	data, err := c.handlerValue.Source()
	if err != nil {
		return err
	}
	return unmarshalJSON(data, v)
}

func (c *config) Watch(key string, o Observer) error {
	if v := c.Value(key); v.Load() == nil {
		return ErrKeyNotFound
	}
	c.observers.Store(key, o)
	return nil
}

func (c *config) Close() error {
	for _, w := range c.watchers {
		if err := w.Stop(); err != nil {
			return err
		}
	}
	return nil
}

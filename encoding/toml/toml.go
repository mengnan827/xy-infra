package toml

import (
	"github.com/mengnan827/xy/encoding"
	"github.com/pelletier/go-toml/v2"
)

const Name = "toml"

func init() {
	encoding.RegisterCodec(tomlC{})
}

type tomlC struct{}

func (tomlC) Marshal(v any) ([]byte, error) {
	return toml.Marshal(v)
}

func (tomlC) Unmarshal(data []byte, v any) error {
	return toml.Unmarshal(data, v)
}

func (tomlC) Name() string {
	return Name
}

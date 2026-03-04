package yaml

import (
	"github.com/mengnan827/xy/encoding"
	"gopkg.in/yaml.v3"
)

const Name = "yaml"

func init() {
	encoding.RegisterCodec(yamlC{})
}

type yamlC struct{}

func (yamlC) Marshal(v any) ([]byte, error) {
	return yaml.Marshal(v)
}

func (yamlC) Unmarshal(data []byte, v any) error {
	return yaml.Unmarshal(data, v)
}

func (yamlC) Name() string {
	return Name
}

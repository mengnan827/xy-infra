package xml

import (
	"encoding/xml"

	"github.com/mengnan827/xy/encoding"
)

const Name = "xml"

func init() {
	encoding.RegisterCodec(xmlC{})
}

type xmlC struct{}

func (xmlC) Marshal(v any) ([]byte, error) {
	return xml.Marshal(v)
}

func (xmlC) Unmarshal(data []byte, v any) error {
	return xml.Unmarshal(data, v)
}

func (xmlC) Name() string {
	return Name
}

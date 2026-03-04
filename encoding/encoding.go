package encoding

import "strings"

type Codec interface {
	Name() string
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
}

var registeredCodeM = make(map[string]Codec)

func RegisterCodec(CodeC Codec) {
	if CodeC == nil {
		panic("cannot register a nil Codec")
	}
	if CodeC.Name() == "" {
		panic("cannot register Codec with empty string result for Name()")
	}
	contentSubType := strings.ToLower(CodeC.Name())
	registeredCodeM[contentSubType] = CodeC
}

func GetCodec(contentSubtype string) Codec {
	return registeredCodeM[contentSubtype]
}

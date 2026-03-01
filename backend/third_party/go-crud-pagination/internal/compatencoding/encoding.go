package encoding

import "encoding/json"

// Codec matches the minimal interface used by go-crud pagination.
type Codec interface {
	Name() string
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
}

type jsonCodec struct{}

func (jsonCodec) Name() string { return "json" }

func (jsonCodec) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func (jsonCodec) Unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func GetCodec(name string) Codec {
	if name == "" || name == "json" {
		return jsonCodec{}
	}
	return jsonCodec{}
}

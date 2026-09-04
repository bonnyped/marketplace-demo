package codec

import (
	"encoding/json"
	"fmt"
)

type jsonCodec[T any] struct{}

func NewCodecJson[T any]() Codec[T] {
	return jsonCodec[T]{}
}

func (jsonCodec[T]) Encode(v *T) ([]byte, error) {
	encoded, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode JSON: %w", err)
	}

	return encoded, nil
}

func (jsonCodec[T]) Decode(data []byte) (*T, error) {
	var v T

	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("unmarshal JSON: %w", err)
	}

	return &v, nil
}

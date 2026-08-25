package store

import "encoding/json"

func Encode(value any) ([]byte, error) {
	return json.Marshal(value)
}

func Decode(data []byte, value any) error {
	return json.Unmarshal(data, value)
}

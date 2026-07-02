// Package kafka wraps franz-go with protobuf serialization, consumer-group
// consumption, idempotent processing and DLQ routing per ADR-002.
package kafka

import "google.golang.org/protobuf/proto"

// Encode serializes a protobuf event payload.
func Encode(msg proto.Message) ([]byte, error) {
	return proto.Marshal(msg)
}

// Decode deserializes a protobuf event payload.
func Decode(data []byte, msg proto.Message) error {
	return proto.Unmarshal(data, msg)
}

package kafka

import "google.golang.org/protobuf/encoding/protowire"

// ExtractEventID reads the event_id from a serialized event payload.
// Every AES event message declares `string event_id = 1` (ADR-002), so the
// id is decodable without knowing the concrete type. Returns "" when the
// payload has no string field 1.
func ExtractEventID(payload []byte) string {
	b := payload
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return ""
		}
		b = b[n:]
		if num == 1 && typ == protowire.BytesType {
			v, n := protowire.ConsumeBytes(b)
			if n < 0 {
				return ""
			}
			return string(v)
		}
		n = protowire.ConsumeFieldValue(num, typ, b)
		if n < 0 {
			return ""
		}
		b = b[n:]
	}
	return ""
}

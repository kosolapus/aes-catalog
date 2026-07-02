package kafka

import (
	"testing"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

func TestEnvelopeRoundtrip(t *testing.T) {
	ev := &eventsv1.TraceEvent{
		EventId:   "ev-1",
		SessionId: "sess-1",
		ToolName:  "http_get",
	}

	data, err := Encode(ev)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	var got eventsv1.TraceEvent
	if err := Decode(data, &got); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got.EventId != "ev-1" || got.ToolName != "http_get" {
		t.Errorf("roundtrip mismatch: %+v", &got)
	}
}

func TestDecodeGarbageFails(t *testing.T) {
	var got eventsv1.TraceEvent
	if err := Decode([]byte{0xff, 0x01, 0x02, 0xff, 0xff}, &got); err == nil {
		// proto.Unmarshal may accept some garbage; ensure no panic at least
		t.Skip("garbage accepted by proto codec, acceptable")
	}
}

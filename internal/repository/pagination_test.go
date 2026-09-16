package repository

import "testing"

func TestPageTokenRoundTrip(t *testing.T) {
	token := encodePageToken(100, 25)
	offset, limit, err := decodePageToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if offset != 100 || limit != 25 {
		t.Errorf("offset=%d limit=%d, want 100/25", offset, limit)
	}
}

func TestDecodePageTokenEmpty(t *testing.T) {
	offset, limit, err := decodePageToken("")
	if err != nil || offset != 0 || limit != 0 {
		t.Fatalf("empty token: offset=%d limit=%d err=%v", offset, limit, err)
	}
}

func TestDecodePageTokenInvalid(t *testing.T) {
	if _, _, err := decodePageToken("not-valid"); err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestPageLimitDefault(t *testing.T) {
	if got := pageLimit(0); got != defaultPageSize {
		t.Errorf("pageLimit(0) = %d, want %d", got, defaultPageSize)
	}
}

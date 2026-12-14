package repository

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const defaultPageSize = 50

// encodePageToken returns an opaque offset:limit token.
func encodePageToken(offset, limit int) string {
	raw := fmt.Sprintf("%d:%d", offset, limit)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodePageToken(token string) (offset, limit int, err error) {
	if token == "" {
		return 0, 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid page_token")
	}
	parts := strings.SplitN(string(raw), ":", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid page_token")
	}
	offset, err = strconv.Atoi(parts[0])
	if err != nil || offset < 0 {
		return 0, 0, fmt.Errorf("invalid page_token offset")
	}
	limit, err = strconv.Atoi(parts[1])
	if err != nil || limit <= 0 {
		return 0, 0, fmt.Errorf("invalid page_token limit")
	}
	return offset, limit, nil
}

func pageLimit(requested int32) int {
	if requested <= 0 {
		return defaultPageSize
	}
	return int(requested)
}

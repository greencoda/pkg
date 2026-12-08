package test

import (
	"io"
)

func BytesBufferToStringOrEmpty(body io.Reader) string {
	responseBody, err := io.ReadAll(body)
	if err != nil {
		return ""
	}

	return string(responseBody)
}

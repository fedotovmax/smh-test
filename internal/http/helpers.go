package http

import "net/http"

func GetContentType(data []byte) string {

	mimeType := http.DetectContentType(data)

	return mimeType
}

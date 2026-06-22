package auth

import (
	"strings"
	"net/http"
	"errors"
)

func GetAPIKey(headers http.Header) (string, error) {
	header := headers.Get("Authorization")
	if len(header) == 0 {
		return "", errors.New("couldn't find the Authorization header bozo")
	}
	splitedHeader := strings.Split(header, " ")
	if len(splitedHeader) != 2 {
		return "", errors.New("unkncown error occured")
	}
	if splitedHeader[0] != "ApiKey" {
		return "", errors.New("unknown error occured")
	}
	return splitedHeader[1], nil
}
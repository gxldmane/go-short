package token

import (
	"errors"
	"net/url"
)

type CreateDto struct {
	Url string
}

func (t *CreateDto) Validate() error {
	if !isValidURL(t.Url) {
		return errors.New("url dont valid")
	}
	return nil
}

func isValidURL(str string) bool {
	if str == "" {
		return false
	}

	parsedURL, err := url.Parse(str)
	if err != nil {
		return false
	}

	if parsedURL.Scheme == "" {
		return false
	}

	if parsedURL.Host == "" {
		return false
	}

	return true
}

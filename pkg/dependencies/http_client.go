package dependencies

import (
	"encoding/json"
	"net/http"
)

type HTTPClient[T any] interface {
	Get(req *http.Request) (T, error)
}

type HTTPClientImpl[T any] struct {
}

func NewHTTPClient[T any]() *HTTPClientImpl[T] {
	return &HTTPClientImpl[T]{}
}

func (t *HTTPClientImpl[T]) Get(
	req *http.Request,
) (*T, error) {
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

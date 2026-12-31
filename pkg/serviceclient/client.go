// Package serviceclient calls the internal routes of the other ODS Quiz services. The initiatives,
// quiz and admin APIs keep identical copies; change them together.
package serviceclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	tokenHeader = "X-Service-Token"

	// requestTimeout leaves room for the called service to start from zero instances.
	requestTimeout = 20 * time.Second
	maxErrorBody   = 4 << 10
)

// Error is an answer other than 200, with the code the service gave, if any.
type Error struct {
	Status int
	Code   string
}

func (e *Error) Error() string {
	return fmt.Sprintf("service answered %d %s", e.Status, e.Code)
}

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: requestTimeout},
	}
}

func (c *Client) Get(path string, result any) error {
	return c.call(http.MethodGet, path, nil, result)
}

func (c *Client) Post(path string, body, result any) error {
	return c.call(http.MethodPost, path, body, result)
}

func (c *Client) Put(path string, body, result any) error {
	return c.call(http.MethodPut, path, body, result)
}

func (c *Client) call(method, path string, body, result any) error {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(encoded)
	}

	request, err := http.NewRequest(method, c.baseURL+path, payload)
	if err != nil {
		return err
	}
	request.Header.Set(tokenHeader, c.token)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		var answer struct {
			Code string `json:"code"`
		}
		_ = json.NewDecoder(io.LimitReader(response.Body, maxErrorBody)).Decode(&answer)
		return &Error{Status: response.StatusCode, Code: answer.Code}
	}

	return json.NewDecoder(response.Body).Decode(result)
}

// From returns the answer of the service, if it is what failed.
func From(err error) (*Error, bool) {
	var serviceErr *Error
	ok := errors.As(err, &serviceErr)
	return serviceErr, ok
}

// HasCode reports whether the service refused the call with the code. A 404 without the expected code
// means a wrong address, never a missing record.
func HasCode(err error, code string) bool {
	serviceErr, ok := From(err)
	return ok && serviceErr.Code == code
}

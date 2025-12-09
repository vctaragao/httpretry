package httpretry

import (
	"io"
	"net/http"
	"net/url"
	"strings"
)

type HttpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	httpClient HttpClient
	backoff    Backoff
	maxRetry   int
}

func NewClient() *Client {
	return &Client{
		httpClient: http.DefaultClient,
		maxRetry:   1,
		backoff: Backoff{
			Delay:     0,
			MaxDelay:  0,
			Multipler: 1,
		},
	}
}

func (c *Client) WithHttpClient(httpClient HttpClient) {
	c.httpClient = httpClient
}

func (c *Client) WithBackoff(b Backoff) {
	c.backoff = b
}

func (c *Client) WithMaxRetry(r int) {
	c.maxRetry = r
}

func (c *Client) Do(req *http.Request) (*http.Response, error) {
	var errs []error
	currentBackoffTime := c.backoff.Delay

	for r := range c.maxRetry {
		resp, err := c.httpClient.Do(req)
		if err != nil {
			errs = append(errs, err)
			currentBackoffTime = c.backoff.backoff(r, currentBackoffTime)

			continue
		}

		return resp, nil
	}

	return nil, errs[0]
}

func (c *Client) Get(url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	return c.doWithBackoff(req)
}

func (c *Client) Head(url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodHead, url, nil)
	if err != nil {
		return nil, err
	}

	return c.doWithBackoff(req)
}

func (c *Client) PostForm(url string, data url.Values) (resp *http.Response, err error) {
	return c.Post(url, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
}

func (c *Client) Post(url, contentType string, body io.Reader) (resp *http.Response, err error) {
	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", contentType)

	return c.doWithBackoff(req)
}

func (c *Client) doWithBackoff(req *http.Request) (*http.Response, error) {
	var errs []error
	currentBackoffTime := c.backoff.Delay

	for r := range c.maxRetry {
		resp, err := c.httpClient.Do(req)
		if err != nil {
			errs = append(errs, err)
			currentBackoffTime = c.backoff.backoff(r, currentBackoffTime)

			continue
		}

		return resp, nil
	}

	return nil, errs[0]

}

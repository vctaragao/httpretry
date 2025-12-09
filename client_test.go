package httpretry_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vctaragao/httpretry"
)

type TestCase struct {
	desc       string
	method     string
	body       []byte
	respStatus int
	respBody   []byte
}

func TestClientDo(t *testing.T) {
	testCases := []TestCase{
		{
			desc:       "success GET",
			method:     http.MethodGet,
			body:       []byte(""),
			respStatus: http.StatusOK,
			respBody:   []byte("teste response"),
		},
		{
			desc:       "success POST",
			method:     http.MethodPost,
			body:       []byte("test body post"),
			respStatus: http.StatusOK,
			respBody:   []byte("teste response"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, r.Method, tc.method)

				reqBody, err := io.ReadAll(r.Body)
				assert.NoError(t, err)

				assert.Equal(t, tc.body, reqBody)

				w.WriteHeader(tc.respStatus)
				w.Write(tc.respBody)
			}))

			defer testServer.Close()

			req, err := http.NewRequest(tc.method, testServer.URL, bytes.NewReader(tc.body))
			assert.NoError(t, err)

			client := httpretry.NewClient()
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tc.respStatus, resp.StatusCode)

			respBody, err := io.ReadAll(resp.Body)
			assert.NoError(t, err)

			assert.Equal(t, tc.respBody, respBody)

		})
	}
}

type MockHttpResponse struct {
	resp *http.Response
	err  error
}

type MockHttpClient struct {
	call                 int
	responseMappedByCall map[int]MockHttpResponse
}

func (m *MockHttpClient) Do(req *http.Request) (*http.Response, error) {
	m.call++
	mockResponse := m.responseMappedByCall[m.call]

	return mockResponse.resp, mockResponse.err
}

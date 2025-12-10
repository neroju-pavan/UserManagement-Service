package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

type HTTPClient struct {
	client  *resty.Client
	baseurl string
}

func NewHTTPClient(baseurl string) *HTTPClient {
	client := resty.New().
		SetBaseURL(baseurl).
		SetTimeout(30 * time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(100 * time.Millisecond). //retry after 100ms
		SetRetryMaxWaitTime(2 * time.Second).     //toatl wait time 2s
		AddRetryCondition(func(r *resty.Response, err error) bool {
			return err != nil || (r != nil && r.StatusCode() >= 500)
		})

		//http transport
	client.SetTransport(&http.Transport{
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,

		DisableKeepAlives: false,
	})
	return &HTTPClient{
		client:  client,
		baseurl: baseurl,
	}
}
func (h *HTTPClient) Get(ctx context.Context, path string, request any, response any) error {

	req := h.client.R().
		SetContext(ctx).
		SetResult(response)

	// If request is a map of query params → add them

	_, err := req.Get(path)
	if err != nil {
		return err
	}

	return nil
}

func (h *HTTPClient) GetWithHeaders(
	ctx context.Context,
	path string,
	headers map[string]string,
	response any,
) error {

	req := h.client.R().
		SetContext(ctx).
		SetResult(response)

	// Forward incoming Authorization if exists
	if auth := ctx.Value("Authorization"); auth != nil {
		req.SetHeader("Authorization", auth.(string))
	}

	// Add custom headers
	if len(headers) > 0 {
		req.SetHeaders(headers)
	}

	_, err := req.Get(path)
	if err != nil {
		return err
	}

	return nil
}

func (h *HTTPClient) PostWithHeader(
	ctx context.Context,
	path string,
	body any,
	headers map[string]string,
	response any,
) error {

	req := h.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(response)

	// Forward Authorization
	if auth := ctx.Value("Authorization"); auth != nil {
		req.SetHeader("Authorization", auth.(string))
	}

	// Add custom headers
	if len(headers) > 0 {
		req.SetHeaders(headers)
	}

	_, err := req.Post(path)
	if err != nil {
		return err
	}

	return nil
}

func (h *HTTPClient) Post(
	ctx context.Context,
	path string,
	body any,
	response any,
) error {

	req := h.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(response)

	_, err := req.Post(path)
	return err
}

func (h *HTTPClient) Put(
	ctx context.Context,
	path string,
	body any,
	response any,
) error {

	req := h.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(response)

	_, err := req.Put(path)
	return err
}

func (h *HTTPClient) Patch(
	ctx context.Context,
	path string,
	body any,
	response any,
) error {

	req := h.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(response)

	_, err := req.Patch(path)
	return err
}

func (h *HTTPClient) Delete(
	ctx context.Context,
	path string,
	response any,
) error {

	req := h.client.R().
		SetContext(ctx).
		SetResult(response)

	_, err := req.Delete(path)
	return err
}

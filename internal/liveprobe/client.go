package liveprobe

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"time"
)

const endpoint = "https://127.0.0.1:2999/liveclientdata/allgamedata"

type Client struct{ http *http.Client }

func NewClient() *Client {
	// Developer probe owns its transport; no inherited proxy, remote target or
	// authentication. Self-signed TLS is accepted only on this fixed loopback URL.
	t := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}, MaxIdleConnsPerHost: 1, IdleConnTimeout: 15 * time.Second}
	return &Client{&http.Client{Transport: t, Timeout: 800 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) Read(ctx context.Context) (Observation, error) {
	return c.read(ctx, nil)
}

func (c *Client) read(ctx context.Context, replay *links) (Observation, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Observation{}, errors.New("live endpoint unavailable")
	}
	response, err := c.http.Do(req)
	if err != nil {
		return Observation{}, errors.New("live endpoint unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Observation{}, errors.New("live endpoint unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxBody+1))
	if err != nil {
		return Observation{}, errInvalid
	}
	return decode(data, replay)
}

func (c *Client) Close() { c.http.CloseIdleConnections() }

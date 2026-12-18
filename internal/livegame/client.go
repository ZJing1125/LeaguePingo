// Package livegame reads the local, read-only Live Client Data API.
package livegame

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
	// This transport is private to a fixed loopback endpoint. It never follows
	// redirects, uses proxies, or accepts a remote URL from the renderer.
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}, MaxIdleConnsPerHost: 1, IdleConnTimeout: 15 * time.Second}
	return &Client{http: &http.Client{Transport: transport, Timeout: 800 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) Read(ctx context.Context) (Raw, error) {
	return c.read(ctx, (*Raw).UnmarshalJSON)
}

func (c *Client) readContribution(ctx context.Context) (Raw, error) {
	return c.read(ctx, (*Raw).decodeContribution)
}

func (c *Client) readRanked(ctx context.Context) (Raw, error) {
	return c.read(ctx, (*Raw).decodeRanked)
}

type frameDecoder func(*Raw, []byte) error

func (c *Client) read(ctx context.Context, parse frameDecoder) (Raw, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Raw{}, errors.New("live data unavailable")
	}
	response, err := c.http.Do(r)
	if err != nil {
		return Raw{}, errors.New("live data unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Raw{}, errors.New("live data unavailable")
	}
	return readFrame(io.LimitReader(response.Body, (2<<20)+1), parse)
}

func decode(reader io.Reader) (Raw, error) {
	return decodeFrame(reader, false)
}

func decodeFrame(reader io.Reader, contribution bool) (Raw, error) {
	if contribution {
		return readFrame(reader, (*Raw).decodeContribution)
	}
	return readFrame(reader, (*Raw).UnmarshalJSON)
}
func readFrame(reader io.Reader, parse frameDecoder) (Raw, error) {
	data, err := io.ReadAll(reader)
	if err != nil || len(data) > 2<<20 {
		return Raw{}, errors.New("invalid live data")
	}
	var raw Raw
	// The custom decoder already calls json.Unmarshal on its wire projection;
	// calling json.Unmarshal on Raw first would scan the full payload twice.
	if parse(&raw, data) != nil || raw.Game.Time == nil || *raw.Game.Time < 0 || *raw.Game.Time > 7*24*60*60 || raw.Game.MapNumber <= 0 || raw.Game.Mode == "" {
		return Raw{}, errors.New("invalid live data")
	}
	return raw, nil
}

func (c *Client) Close() { c.http.CloseIdleConnections() }

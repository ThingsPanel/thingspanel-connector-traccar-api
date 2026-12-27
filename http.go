package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func endpoint(cfg map[string]any, key string, httpsOnly bool) (*url.URL, error) {
	u, err := url.Parse(value(cfg, key))
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && (httpsOnly || u.Scheme != "http")) {
		return nil, fmt.Errorf("invalid %s (absolute HTTP(S) URL, no credentials/query/fragment)", key)
	}
	return u, nil
}
func getJSON(ctx context.Context, u *url.URL, token string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("invalid upstream request")
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	c := &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("upstream request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("upstream HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20+1))
	if err != nil || len(raw) > 8<<20 {
		return fmt.Errorf("upstream response too large or unreadable")
	}
	if err = json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("invalid upstream JSON")
	}
	return nil
}
func withPath(base *url.URL, path string) *url.URL {
	u := *base
	u.Path = strings.TrimRight(u.Path, "/") + path
	u.RawPath = ""
	return &u
}
func putNumber(out map[string]any, key string, p *float64) {
	if p != nil {
		out[key] = *p
	}
}

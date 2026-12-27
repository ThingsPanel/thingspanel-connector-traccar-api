package main

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

func Schema() map[string]any {
	return map[string]any{"type": "object", "required": []string{"base_url", "token"}, "properties": map[string]any{
		"base_url": map[string]any{"type": "string", "title": "Traccar HTTPS URL"},
		"token":    map[string]any{"type": "string", "format": "password", "title": "授权账号 Token"},
	}}
}

type trackerDevice struct {
	ID                     int64
	Name, UniqueID, Status string
	PositionID             int64
	Disabled               bool
}
type position struct {
	ID, DeviceID                                           int64
	Valid                                                  *bool
	Outdated                                               bool
	FixTime                                                string
	Latitude, Longitude, Altitude, Speed, Course, Accuracy *float64
}

func trackerConfig(cfg map[string]any) (*url.URL, string, error) {
	u, e := endpoint(cfg, "base_url", true)
	if e != nil {
		return nil, "", e
	}
	tok := value(cfg, "token")
	if tok == "" {
		return nil, "", fmt.Errorf("token required")
	}
	return u, tok, nil
}
func devices(ctx context.Context, cfg map[string]any) (*url.URL, string, []trackerDevice, error) {
	u, t, e := trackerConfig(cfg)
	if e != nil {
		return nil, "", nil, e
	}
	var d []trackerDevice
	if e = getJSON(ctx, withPath(u, "/api/devices"), t, &d); e != nil {
		return nil, "", nil, e
	}
	s := map[int64]bool{}
	for _, v := range d {
		if v.ID <= 0 || s[v.ID] {
			return nil, "", nil, fmt.Errorf("invalid or repeated Traccar ID")
		}
		s[v.ID] = true
	}
	return u, t, d, nil
}
func Discover(ctx context.Context, cfg map[string]any) ([]Device, error) {
	_, _, ds, e := devices(ctx, cfg)
	if e != nil {
		return nil, e
	}
	out := []Device{}
	for _, d := range ds {
		if d.Disabled {
			continue
		}
		n := d.Name
		if n == "" {
			n = "Traccar device " + strconv.FormatInt(d.ID, 10)
		}
		out = append(out, Device{ID: strconv.FormatInt(d.ID, 10), Name: n, Description: "Authorized Traccar device"})
	}
	return out, nil
}
func Collect(ctx context.Context, cfg map[string]any) (map[string]map[string]any, error) {
	u, t, ds, e := devices(ctx, cfg)
	if e != nil {
		return nil, e
	}
	var ps []position
	if e = getJSON(ctx, withPath(u, "/api/positions"), t, &ps); e != nil {
		return nil, e
	}
	pm := map[int64]position{}
	for _, p := range ps {
		if p.ID <= 0 || p.DeviceID <= 0 {
			continue
		}
		if _, ok := pm[p.ID]; ok {
			return nil, fmt.Errorf("duplicate position ID")
		}
		pm[p.ID] = p
	}
	out := map[string]map[string]any{}
	for _, d := range ds {
		if d.Disabled {
			continue
		}
		m := map[string]any{"tracker_status": d.Status, "observed_at": time.Now().UTC().Format(time.RFC3339)}
		if p, ok := pm[d.PositionID]; ok && p.DeviceID == d.ID && p.Valid != nil && *p.Valid && !p.Outdated && p.Latitude != nil && p.Longitude != nil && *p.Latitude >= -90 && *p.Latitude <= 90 && *p.Longitude >= -180 && *p.Longitude <= 180 {
			ft, e := time.Parse(time.RFC3339, p.FixTime)
			if e == nil && time.Since(ft) >= -5*time.Minute && time.Since(ft) <= 2*time.Hour {
				putNumber(m, "latitude", p.Latitude)
				putNumber(m, "longitude", p.Longitude)
				putNumber(m, "altitude_m", p.Altitude)
				putNumber(m, "course_deg", p.Course)
				putNumber(m, "accuracy_m", p.Accuracy)
				if p.Speed != nil && *p.Speed >= 0 {
					m["speed_kmh"] = *p.Speed * 1.852
				}
				m["position_valid"] = true
				m["fix_time"] = p.FixTime
			}
		}
		if _, ok := m["position_valid"]; !ok {
			m["position_valid"] = false
		}
		out[strconv.FormatInt(d.ID, 10)] = m
	}
	return out, nil
}

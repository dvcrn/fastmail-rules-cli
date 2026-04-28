package jmap

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

func decodeMethod(resp *Response, idx int, expectedMethod string, dst any) error {
	if idx >= len(resp.MethodResponses) {
		return fmt.Errorf("missing method response %d", idx)
	}
	parts := resp.MethodResponses[idx]
	if len(parts) < 2 {
		return fmt.Errorf("malformed method response %d", idx)
	}

	var method string
	if err := json.Unmarshal(parts[0], &method); err != nil {
		return err
	}
	if method == "error" {
		var me MethodError
		if err := json.Unmarshal(parts[1], &me); err != nil {
			return err
		}
		label := me.Type
		if me.SubType != "" {
			label += "/" + me.SubType
		}
		if me.Description != "" {
			return fmt.Errorf("JMAP method error: %s: %s", label, me.Description)
		}
		return fmt.Errorf("JMAP method error: %s", label)
	}
	if expectedMethod != "" && method != expectedMethod {
		return fmt.Errorf("expected %s, got %s", expectedMethod, method)
	}
	return json.Unmarshal(parts[1], dst)
}

func firstSetError(m map[string]MethodError) error {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	first := m[keys[0]]
	label := first.Type
	if first.SubType != "" {
		label += "/" + first.SubType
	}
	if first.Description != "" {
		return fmt.Errorf("%s: %s", label, first.Description)
	}
	return fmt.Errorf("%s", label)
}

func sanitizeRulePayload(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		switch k {
		case "id", "created", "updated", "previousFileInName":
			continue
		default:
			out[k] = v
		}
	}
	return out
}

func applyCommonHeaders(req *http.Request, token, cookie string, extraHeaders map[string]string, jsonBody bool) {
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	for k, v := range extraHeaders {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
			continue
		}
		if !shouldForwardHeader(k) {
			continue
		}
		req.Header.Set(k, v)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	if jsonBody && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
}

func shouldForwardHeader(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "authorization", "cookie", "content-length", "content-encoding", "accept-encoding", "connection", "host", "te":
		return false
	default:
		return true
	}
}

// FirstNonEmpty returns the first non-empty string from the arguments.
func FirstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func firstMapValue(m map[string]string) string {
	for _, v := range m {
		return v
	}
	return ""
}

// CloneStringMap returns a shallow copy of the map.
func CloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// MergeStringMaps returns a new map with base entries overridden by override entries.
func MergeStringMaps(base, override map[string]string) map[string]string {
	if len(base) == 0 && len(override) == 0 {
		return nil
	}
	out := CloneStringMap(base)
	if out == nil {
		out = map[string]string{}
	}
	for k, v := range override {
		out[k] = v
	}
	return out
}

package curl

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Extract struct {
	URL     string            `json:"url,omitempty"`
	Token   string            `json:"token,omitempty"`
	Cookie  string            `json:"cookie,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type Request struct {
	URL     string            `json:"url,omitempty"`
	Method  string            `json:"method,omitempty"`
	Token   string            `json:"token,omitempty"`
	Cookie  string            `json:"cookie,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

// ParseCommand parses a curl command string and extracts auth, cookies, and headers.
func ParseCommand(text string) (Extract, error) {
	req, err := ParseRequest(text)
	if err != nil {
		return Extract{}, err
	}
	return Extract{
		URL:     req.URL,
		Token:   req.Token,
		Cookie:  req.Cookie,
		Headers: req.Headers,
	}, nil
}

// ParseRequest parses a curl command string and extracts method, auth, cookies, headers, and body.
func ParseRequest(text string) (Request, error) {
	args, err := shellSplit(text)
	if err != nil {
		return Request{}, fmt.Errorf("parse curl command: %w", err)
	}
	if len(args) == 0 {
		return Request{}, errors.New("empty curl command")
	}
	if args[0] == "curl" {
		args = args[1:]
	}

	headers := map[string]string{}
	url := ""
	method := ""
	body := ""

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-H" || arg == "--header":
			if i+1 >= len(args) {
				return Request{}, fmt.Errorf("missing value for %s", arg)
			}
			i++
			name, value, ok := parseHeaderValue(args[i])
			if ok {
				headers[name] = value
			}
		case strings.HasPrefix(arg, "--header="):
			name, value, ok := parseHeaderValue(strings.TrimPrefix(arg, "--header="))
			if ok {
				headers[name] = value
			}
		case strings.HasPrefix(arg, "-H") && len(arg) > 2:
			name, value, ok := parseHeaderValue(arg[2:])
			if ok {
				headers[name] = value
			}
		case arg == "--url":
			if i+1 >= len(args) {
				return Request{}, fmt.Errorf("missing value for %s", arg)
			}
			i++
			url = args[i]
		case strings.HasPrefix(arg, "--url="):
			url = strings.TrimPrefix(arg, "--url=")
		case arg == "-b" || arg == "--cookie":
			if i+1 >= len(args) {
				return Request{}, fmt.Errorf("missing value for %s", arg)
			}
			i++
			headers["Cookie"] = args[i]
		case strings.HasPrefix(arg, "--cookie="):
			headers["Cookie"] = strings.TrimPrefix(arg, "--cookie=")
		case arg == "-A" || arg == "--user-agent":
			if i+1 >= len(args) {
				return Request{}, fmt.Errorf("missing value for %s", arg)
			}
			i++
			headers["User-Agent"] = args[i]
		case strings.HasPrefix(arg, "--user-agent="):
			headers["User-Agent"] = strings.TrimPrefix(arg, "--user-agent=")
		case arg == "-X" || arg == "--request":
			if i+1 >= len(args) {
				return Request{}, fmt.Errorf("missing value for %s", arg)
			}
			i++
			method = strings.ToUpper(args[i])
		case strings.HasPrefix(arg, "--request="):
			method = strings.ToUpper(strings.TrimPrefix(arg, "--request="))
		case arg == "--data" || arg == "--data-raw" || arg == "--data-binary" || arg == "-d":
			if i+1 >= len(args) {
				return Request{}, fmt.Errorf("missing value for %s", arg)
			}
			i++
			body = args[i]
		case strings.HasPrefix(arg, "--data="):
			body = strings.TrimPrefix(arg, "--data=")
		case strings.HasPrefix(arg, "--data-raw="):
			body = strings.TrimPrefix(arg, "--data-raw=")
		case strings.HasPrefix(arg, "--data-binary="):
			body = strings.TrimPrefix(arg, "--data-binary=")
		case strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://"):
			if url == "" {
				url = arg
			}
		}
	}
	if method == "" {
		if body != "" {
			method = "POST"
		} else {
			method = "GET"
		}
	}

	authorization := strings.TrimSpace(firstNonEmpty(headers["Authorization"], headers["authorization"]))
	token := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer"))
	cookie := strings.TrimSpace(firstNonEmpty(headers["Cookie"], headers["cookie"]))
	delete(headers, "Authorization")
	delete(headers, "authorization")
	delete(headers, "Cookie")
	delete(headers, "cookie")
	for k := range headers {
		if !ShouldForwardHeader(k) {
			delete(headers, k)
		}
	}

	return Request{
		URL:     url,
		Method:  method,
		Token:   token,
		Cookie:  cookie,
		Headers: headers,
		Body:    body,
	}, nil
}

// ShouldForwardHeader returns whether a header should be forwarded to the API.
func ShouldForwardHeader(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "authorization", "cookie", "content-length", "content-encoding", "accept-encoding", "connection", "host", "te":
		return false
	default:
		return true
	}
}

// ShellQuote wraps a string in single quotes, escaping embedded single quotes.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

// PrintExtractEnv prints the extracted auth as shell export statements.
func PrintExtractEnv(extracted Extract) {
	if extracted.Token != "" {
		fmt.Printf("export FASTMAIL_TOKEN=%s\n", ShellQuote(extracted.Token))
	}
	if extracted.Cookie != "" {
		fmt.Printf("export FASTMAIL_COOKIE=%s\n", ShellQuote(extracted.Cookie))
	}
	if len(extracted.Headers) > 0 {
		b, _ := json.Marshal(extracted.Headers)
		fmt.Printf("export FASTMAIL_EXTRA_HEADERS=%s\n", ShellQuote(string(b)))
	}
}

func parseHeaderValue(s string) (string, string, bool) {
	before, after, ok := strings.Cut(s, ":")
	if !ok {
		return "", "", false
	}
	name := strings.TrimSpace(before)
	value := strings.TrimSpace(after)
	if name == "" {
		return "", "", false
	}
	return name, value, true
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func shellSplit(input string) ([]string, error) {
	var args []string
	var buf strings.Builder
	inSingle := false
	inDouble := false
	inANSIC := false
	escaped := false

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		args = append(args, buf.String())
		buf.Reset()
	}

	for i := 0; i < len(input); i++ {
		ch := input[i]
		if escaped {
			if ch != '\n' {
				buf.WriteByte(ch)
			}
			escaped = false
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			} else {
				buf.WriteByte(ch)
			}
			continue
		}
		if inANSIC {
			if ch == '\\' {
				if i+1 < len(input) {
					i++
					next := input[i]
					if next != '\n' {
						buf.WriteByte(next)
					}
				} else {
					buf.WriteByte(ch)
				}
				continue
			}
			if ch == '\'' {
				inANSIC = false
			} else {
				buf.WriteByte(ch)
			}
			continue
		}
		if inDouble {
			switch ch {
			case '"':
				inDouble = false
			case '\\':
				if i+1 < len(input) {
					next := input[i+1]
					i++
					if next != '\n' {
						buf.WriteByte(next)
					}
				} else {
					buf.WriteByte(ch)
				}
			default:
				buf.WriteByte(ch)
			}
			continue
		}

		switch ch {
		case '$':
			if i+1 < len(input) && input[i+1] == '\'' {
				inANSIC = true
				i++
			} else {
				buf.WriteByte(ch)
			}
		case '\\':
			escaped = true
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case ' ', '\t', '\n', '\r':
			flush()
		default:
			buf.WriteByte(ch)
		}
	}
	if escaped {
		buf.WriteByte('\\')
	}
	if inSingle || inDouble || inANSIC {
		return nil, errors.New("unterminated quoted string in curl command")
	}
	flush()
	return args, nil
}

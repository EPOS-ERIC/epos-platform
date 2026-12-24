package chat

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	inspectURLToolName  = "inspect_url"
	inspectURLBodyLimit = 32 << 10
	inspectURLTimeout   = 5 * time.Second
)

var inspectURLTool = modelTool{
	Type: "function",
	Function: toolDefinition{
		Name:        inspectURLToolName,
		Description: "Fetch a user-supplied HTTP or HTTPS URL with GET to inspect an API spec or sample response. Follows redirects and returns the final status, headers, and first 32 KiB of the response body. Use at most once per turn.",
		Parameters: []byte(`{
			"type": "object",
			"additionalProperties": false,
			"required": ["url"],
			"properties": {"url": {"type": "string", "description": "URL supplied by the user."}}
		}`),
	},
}

func (s *Service) callInspectURLTool(ctx context.Context, call toolCall) (string, error) {
	var args struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args, json.RejectUnknownMembers(true)); err != nil {
		return "Expected a URL to inspect.", nil
	}

	ctx, cancel := context.WithTimeout(ctx, inspectURLTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSpace(args.URL), nil)
	if err != nil || req.URL.Host == "" || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
		return "Expected a valid HTTP or HTTPS URL.", nil
	}

	response, err := s.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "The URL request timed out.", nil
		}

		return "Could not fetch the URL.", nil
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, inspectURLBodyLimit+1))
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "Reading the URL response timed out.", nil
		}

		return "Could not read the URL response.", nil
	}

	data, err := json.Marshal(struct {
		Status    int         `json:"status"`
		Headers   http.Header `json:"headers"`
		Body      string      `json:"body"`
		Truncated bool        `json:"truncated"`
	}{
		Status:    response.StatusCode,
		Headers:   response.Header,
		Body:      string(body[:min(len(body), inspectURLBodyLimit)]),
		Truncated: len(body) > inspectURLBodyLimit,
	}, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return "", fmt.Errorf("encode URL inspection result: %w", err)
	}

	return string(data), nil
}

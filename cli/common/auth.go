package common

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TrimAuthURL normalizes configured AAI endpoint values to auth root URL form.
func TrimAuthURL(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	endpoint = strings.TrimSuffix(endpoint, "/")
	endpoint = strings.TrimSuffix(endpoint, "/oauth2/userinfo")

	return endpoint
}

// RequestManagedToken obtains a managed AAI administrator token.
func RequestManagedToken(root, email, password string) (string, error) {
	endpoint, err := url.JoinPath(root, "oauth/token")
	if err != nil {
		return "", fmt.Errorf("build AAI token URL: %w", err)
	}

	form := url.Values{
		"grant_type": {"password"},
		"username":   {email},
		"password":   {password},
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create AAI token request: %w", err)
	}

	req.SetBasicAuth("local-dev-client", "dev-secret")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{
		Timeout:       5 * time.Minute,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request AAI token: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AAI token request failed with HTTP status %d; check the configured administrator credentials", res.StatusCode)
	}

	var response struct {
		AccessToken string `json:"access_token"`
	}

	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&response); err != nil {
		return "", fmt.Errorf("decode AAI token response: %w", err)
	}

	if response.AccessToken == "" {
		return "", fmt.Errorf("AAI token response did not contain an access token")
	}

	return response.AccessToken, nil
}

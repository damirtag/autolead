package espocrm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

const (
	maxRetries   = 3
	retryBackoff = time.Second
	reqTimeout   = 5 * time.Second
)

type Client struct {
	baseURL     string
	apiKey      string
	bearerToken string
	http        *http.Client
	log         *zap.Logger
}

func New(baseURL, apiKey, bearerToken string, log *zap.Logger) *Client {
	return &Client{
		baseURL:     strings.TrimRight(baseURL, "/"),
		apiKey:      apiKey,
		bearerToken: bearerToken,
		http:        &http.Client{Timeout: reqTimeout},
		log:         log,
	}
}

// Lead is the EspoCRM Lead record shape returned by the API.
type Lead struct {
	ID             string `json:"id"`
	PhoneNumber    string `json:"phoneNumber"`
	WhatsAppNumber string `json:"whatsappNumber"`
	WhatsAppChatID string `json:"whatsappChatId"`
	FirstName      string `json:"firstName"`
}

type searchResponse struct {
	Total int    `json:"total"`
	List  []Lead `json:"list"`
}

// CreateRequest maps to the EspoCRM Lead creation payload.
type CreateRequest struct {
	PhoneNumber    string `json:"phoneNumber"`
	CSource        string `json:"csource"`
	Status         string `json:"status"`
	Description    string `json:"description"`
	WhatsAppNumber string `json:"whatsappNumber,omitempty"`
	WhatsAppChatID string `json:"whatsappChatId,omitempty"`
	FirstName      string `json:"firstName,omitempty"`
	AssignedUserID string `json:"assignedUserId,omitempty"`
}

// UpdateRequest carries only the fields updated on an existing Lead.
type UpdateRequest struct {
	LastMessage     string `json:"cLastWhatsappMessage"`
	LastMessageDate string `json:"cLastWhatsappMsgDate"`
}

// FindLeadByPhone searches for a Lead by phoneNumber OR whatsappNumber.
// Returns nil, nil when no matching Lead exists.
func (c *Client) FindLeadByPhone(ctx context.Context, phone string) (*Lead, error) {
	params := url.Values{}
	params.Set("where[0][type]", "or")
	params.Set("where[0][value][0][type]", "equals")
	params.Set("where[0][value][0][attribute]", "phoneNumber")
	params.Set("where[0][value][0][value]", phone)
	params.Set("where[0][value][1][type]", "equals")
	params.Set("where[0][value][1][attribute]", "whatsappNumber")
	params.Set("where[0][value][1][value]", phone)
	params.Set("maxSize", "1")

	endpoint := fmt.Sprintf("%s/api/v1/Lead?%s", c.baseURL, params.Encode())

	var result searchResponse
	if err := c.doWithRetry(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, err
	}
	if result.Total == 0 {
		return nil, nil
	}
	return &result.List[0], nil
}

// CreateLead creates a new Lead and returns the created record.
func (c *Client) CreateLead(ctx context.Context, req CreateRequest) (*Lead, error) {
	endpoint := fmt.Sprintf("%s/api/v1/Lead", c.baseURL)
	var result Lead
	if err := c.doWithRetry(ctx, http.MethodPost, endpoint, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateLead applies a partial update to an existing Lead.
func (c *Client) UpdateLead(ctx context.Context, id string, req UpdateRequest) error {
	endpoint := fmt.Sprintf("%s/api/v1/Lead/%s", c.baseURL, id)
	return c.doWithRetry(ctx, http.MethodPut, endpoint, req, nil)
}

func (c *Client) doWithRetry(ctx context.Context, method, rawURL string, body interface{}, out interface{}) error {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
	}

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			wait := time.Duration(1<<uint(attempt-1)) * retryBackoff
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
			c.log.Warn("retrying espocrm request",
				zap.Int("attempt", attempt+1),
				zap.String("method", method),
				zap.Error(lastErr),
			)
		}

		lastErr = c.do(ctx, method, rawURL, bodyBytes, out)
		if lastErr == nil {
			return nil
		}
	}
	return lastErr
}

func (c *Client) do(ctx context.Context, method, rawURL string, body []byte, out interface{}) error {
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	c.setAuth(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.log.Warn("espocrm error response",
			zap.String("method", method),
			zap.Int("status", resp.StatusCode),
			zap.ByteString("body", respBody),
		)
		return fmt.Errorf("espocrm returned %d", resp.StatusCode)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func (c *Client) setAuth(req *http.Request) {
	switch {
	case c.apiKey != "":
		req.Header.Set("X-Api-Key", c.apiKey)
	case c.bearerToken != "":
		req.Header.Set("Authorization", "Bearer "+c.bearerToken)
	}
}

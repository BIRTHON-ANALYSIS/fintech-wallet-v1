package paystack

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const baseURL = "https://api.paystack.co"

type Client struct {
	secret     string
	httpClient *http.Client
}

func NewClient(secret string) (*Client, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return nil, errors.New("PAYSTACK_SECRET_KEY is required")
	}

	return &Client{
		secret: secret,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}, nil
}

type InitializeRequest struct {
	Email       string         `json:"email"`
	Amount      int64          `json:"amount"`
	Currency    string         `json:"currency"`
	Reference   string         `json:"reference"`
	CallbackURL string         `json:"callback_url,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

type InitializeData struct {
	AuthorizationURL string `json:"authorization_url"`
	AccessCode       string `json:"access_code"`
	Reference        string `json:"reference"`
}

type initializeResponse struct {
	Status  bool           `json:"status"`
	Message string         `json:"message"`
	Data    InitializeData `json:"data"`
}

type VerifyData struct {
	Status        string `json:"status"`
	Reference     string `json:"reference"`
	Amount        int64  `json:"amount"`
	Currency      string `json:"currency"`
	TransactionID int64  `json:"id"`
	Channel       string `json:"channel"`
}

type verifyResponse struct {
	Status  bool       `json:"status"`
	Message string     `json:"message"`
	Data    VerifyData `json:"data"`
}

func (c *Client) Initialize(
	ctx context.Context,
	input InitializeRequest,
) (InitializeData, error) {
	if input.Email == "" ||
		input.Amount <= 0 ||
		input.Reference == "" {
		return InitializeData{}, errors.New(
			"email, positive amount and reference are required",
		)
	}

	if input.Currency != "NGN" {
		return InitializeData{}, errors.New(
			"this Paystack funding flow supports NGN only",
		)
	}

	body, err := json.Marshal(input)
	if err != nil {
		return InitializeData{}, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		baseURL+"/transaction/initialize",
		bytes.NewReader(body),
	)
	if err != nil {
		return InitializeData{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.secret)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return InitializeData{}, fmt.Errorf(
			"Paystack initialization request: %w", err,
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return InitializeData{}, fmt.Errorf(
			"Paystack initialization returned HTTP %d",
			resp.StatusCode,
		)
	}

	var result initializeResponse
	if err := json.NewDecoder(
		io.LimitReader(resp.Body, 1<<20),
	).Decode(&result); err != nil {
		return InitializeData{}, err
	}

	if !result.Status ||
		result.Data.AuthorizationURL == "" ||
		result.Data.Reference != input.Reference {
		return InitializeData{}, errors.New(
			"Paystack returned an invalid initialization response",
		)
	}

	return result.Data, nil
}

func (c *Client) Verify(
	ctx context.Context,
	reference string,
) (VerifyData, error) {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return VerifyData{}, errors.New("payment reference is required")
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		baseURL+"/transaction/verify/"+reference,
		nil,
	)
	if err != nil {
		return VerifyData{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.secret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return VerifyData{}, fmt.Errorf(
			"Paystack verification request: %w", err,
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return VerifyData{}, fmt.Errorf(
			"Paystack verification returned HTTP %d",
			resp.StatusCode,
		)
	}

	var result verifyResponse
	if err := json.NewDecoder(
		io.LimitReader(resp.Body, 1<<20),
	).Decode(&result); err != nil {
		return VerifyData{}, err
	}

	if !result.Status {
		return VerifyData{}, errors.New(
			"Paystack verification was unsuccessful",
		)
	}

	if result.Data.Reference != reference {
		return VerifyData{}, errors.New(
			"Paystack reference mismatch",
		)
	}

	return result.Data, nil
}

func (c *Client) VerifyWebhookSignature(
	body []byte,
	signature string,
) bool {
	signature = strings.TrimSpace(signature)
	if signature == "" {
		return false
	}

	mac := hmac.New(sha512.New, []byte(c.secret))
	_, _ = mac.Write(body)

	provided, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	return hmac.Equal(provided, mac.Sum(nil))
}

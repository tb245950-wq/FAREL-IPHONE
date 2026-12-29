package mlclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Feature mapping is deliberately outside this transport until the ML team approves it.
type Request struct {
	ContractVersion       string          `json:"contract_version"`
	RequestID             string          `json:"request_id"`
	FeatureSchemaVersion  string          `json:"feature_schema_version"`
	RequestedModelVersion string          `json:"requested_model_version"`
	Features              json.RawMessage `json:"features"`
}
type Response struct {
	ContractVersion      string    `json:"contract_version"`
	RequestID            string    `json:"request_id"`
	FeatureSchemaVersion string    `json:"feature_schema_version"`
	ModelVersion         string    `json:"model_version"`
	PredictedPriority    string    `json:"predicted_priority"`
	Confidence           *float64  `json:"confidence,omitempty"`
	PredictedAt          time.Time `json:"predicted_at"`
}

type Predictor interface {
	Predict(context.Context, Request) (Response, error)
}

type Client struct {
	endpoint, token string
	http            *http.Client
	retries         int
}

var requestIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func New(endpoint, serviceToken string, timeout time.Duration, retries int) (*Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || !(u.Scheme == "http" || u.Scheme == "https") || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || serviceToken == "" || timeout <= 0 || retries < 0 || retries > 1 {
		return nil, errors.New("invalid internal ML client configuration")
	}
	return &Client{endpoint: strings.TrimRight(endpoint, "/"), token: serviceToken, http: &http.Client{Timeout: timeout}, retries: retries}, nil
}

func (c *Client) Predict(ctx context.Context, request Request) (Response, error) {
	if request.ContractVersion != "v1" || !requestIDPattern.MatchString(request.RequestID) || request.FeatureSchemaVersion == "" || request.RequestedModelVersion == "" || len(request.Features) == 0 || !json.Valid(request.Features) || !bytes.HasPrefix(bytes.TrimSpace(request.Features), []byte("{")) {
		return Response{}, errors.New("invalid ML request envelope")
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return Response{}, errors.New("invalid ML request")
	}
	for attempt := 0; attempt <= c.retries; attempt++ {
		httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/v1/priority:predict", bytes.NewReader(payload))
		if err != nil {
			return Response{}, errors.New("ML request unavailable")
		}
		httpRequest.Header.Set("Content-Type", "application/json")
		httpRequest.Header.Set("Authorization", "Bearer "+c.token)
		resp, err := c.http.Do(httpRequest)
		if err != nil {
			return Response{}, errors.New("ML service unavailable or timed out")
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		resp.Body.Close()
		if readErr != nil {
			return Response{}, errors.New("ML response unavailable")
		}
		if resp.StatusCode == http.StatusServiceUnavailable && attempt < c.retries {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return Response{}, fmt.Errorf("ML service returned HTTP %d", resp.StatusCode)
		}
		var result Response
		if json.Unmarshal(body, &result) != nil || result.ContractVersion != request.ContractVersion || result.RequestID != request.RequestID || result.FeatureSchemaVersion != request.FeatureSchemaVersion || result.ModelVersion != request.RequestedModelVersion || result.PredictedAt.IsZero() || result.PredictedAt.After(time.Now().Add(5*time.Minute)) || result.Confidence != nil || !(result.PredictedPriority == "P1" || result.PredictedPriority == "P2" || result.PredictedPriority == "P3" || result.PredictedPriority == "P4") {
			return Response{}, errors.New("invalid ML response")
		}
		return result, nil
	}
	return Response{}, errors.New("ML service unavailable")
}

func (c *Client) Ready(ctx context.Context) bool {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"/ready", nil)
	if err != nil {
		return false
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	response, err := c.http.Do(request)
	if err != nil {
		return false
	}
	defer response.Body.Close()
	return response.StatusCode == http.StatusOK
}

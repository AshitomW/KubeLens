package cli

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

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// HTTPBackend queries a running `kubelens serve` instance and returns the exact
// same canonical domain types used by DirectBackend and the Web UI.
type HTTPBackend struct {
	baseURL string
	client  *http.Client
}

// NewHTTPBackend constructs a CLI backend talking to the KubeLens HTTP API.
func NewHTTPBackend(baseURL string) *HTTPBackend {
	return &HTTPBackend{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (h *HTTPBackend) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	fullURL := h.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return fmt.Errorf(errmsg.CLIHTTPRequestFailed, h.baseURL, err)
	}
	return h.do(req, out)
}

func (h *HTTPBackend) postJSON(ctx context.Context, path string, body any, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return fmt.Errorf(errmsg.CLIHTTPRequestFailed, h.baseURL, err)
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.baseURL+path, &buf)
	if err != nil {
		return fmt.Errorf(errmsg.CLIHTTPRequestFailed, h.baseURL, err)
	}
	req.Header.Set("Content-Type", "application/json")
	return h.do(req, out)
}

func (h *HTTPBackend) do(req *http.Request, out any) error {
	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf(errmsg.CLIHTTPRequestFailed, h.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf(errmsg.CLIHTTPUnexpectedStatus, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf(errmsg.CLIHTTPDecodeFailed, err)
	}
	return nil
}

func (h *HTTPBackend) Overview(ctx context.Context, namespace string, _ time.Duration) (diagnostic.ClusterOverview, error) {
	q := url.Values{}
	if namespace != "" {
		q.Set("namespace", namespace)
	}
	var out diagnostic.ClusterOverview
	return out, h.getJSON(ctx, "/api/v1/overview", q, &out)
}

func (h *HTTPBackend) Workloads(ctx context.Context, namespace, selector string) ([]diagnostic.WorkloadInfo, error) {
	q := url.Values{}
	if namespace != "" {
		q.Set("namespace", namespace)
	}
	if selector != "" {
		q.Set("selector", selector)
	}
	var resp struct {
		Items []diagnostic.WorkloadInfo `json:"items"`
	}
	return resp.Items, h.getJSON(ctx, "/api/v1/workloads", q, &resp)
}

func (h *HTTPBackend) WorkloadDetail(ctx context.Context, namespace, kind, name string) (diagnostic.WorkloadInfo, error) {
	var out diagnostic.WorkloadInfo
	path := fmt.Sprintf("/api/v1/workloads/%s/%s/%s", url.PathEscape(namespace), url.PathEscape(kind), url.PathEscape(name))
	return out, h.getJSON(ctx, path, nil, &out)
}

func (h *HTTPBackend) Investigate(ctx context.Context, namespace, kind, name string, since time.Duration) (diagnostic.Investigation, error) {
	payload := map[string]any{
		"kind":      kind,
		"namespace": namespace,
		"name":      name,
		"since":     since.String(),
	}
	var out diagnostic.Investigation
	return out, h.postJSON(ctx, "/api/v1/investigations/run", payload, &out)
}

func (h *HTTPBackend) ActiveInvestigations(ctx context.Context, namespace, _ string, since time.Duration) ([]diagnostic.Investigation, error) {
	q := url.Values{}
	if namespace != "" {
		q.Set("namespace", namespace)
	}
	if since > 0 {
		q.Set("since", since.String())
	}
	var resp struct {
		Items []diagnostic.Investigation `json:"items"`
	}
	return resp.Items, h.getJSON(ctx, "/api/v1/investigations", q, &resp)
}

func (h *HTTPBackend) Events(ctx context.Context, namespace string, since time.Duration, eventType, reason, kind string) ([]diagnostic.EventInfo, error) {
	q := url.Values{}
	if namespace != "" {
		q.Set("namespace", namespace)
	}
	if since > 0 {
		q.Set("since", since.String())
	}
	if eventType != "" {
		q.Set("type", eventType)
	}
	if reason != "" {
		q.Set("reason", reason)
	}
	if kind != "" {
		q.Set("kind", kind)
	}
	var resp struct {
		Items []diagnostic.EventInfo `json:"items"`
	}
	return resp.Items, h.getJSON(ctx, "/api/v1/events", q, &resp)
}

func (h *HTTPBackend) Nodes(ctx context.Context) ([]diagnostic.NodeInfo, error) {
	var resp struct {
		Items []diagnostic.NodeInfo `json:"items"`
	}
	return resp.Items, h.getJSON(ctx, "/api/v1/nodes", nil, &resp)
}

func (h *HTTPBackend) NodeDetail(ctx context.Context, name string) (diagnostic.NodeInfo, error) {
	var out diagnostic.NodeInfo
	return out, h.getJSON(ctx, "/api/v1/nodes/"+url.PathEscape(name), nil, &out)
}

func (h *HTTPBackend) ResourceAnalysis(ctx context.Context, namespace string) (diagnostic.ResourceAnalysis, error) {
	q := url.Values{}
	if namespace != "" {
		q.Set("namespace", namespace)
	}
	var out diagnostic.ResourceAnalysis
	return out, h.getJSON(ctx, "/api/v1/resources/analyze", q, &out)
}


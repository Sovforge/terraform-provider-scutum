package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client is a minimal Scutum API client used by the Terraform provider.
type Client struct {
	base   string
	apiKey string
	http   *http.Client
}

// TLSOptions controls how the client verifies the hub's certificate. Scutum
// generates a self-signed certificate by default, so one of these is
// usually needed unless the hub has a publicly trusted certificate.
type TLSOptions struct {
	// CAFile is a PEM file with the CA (or the self-signed certificate)
	// that signed the hub's certificate.
	CAFile string
	// Insecure skips certificate verification entirely.
	Insecure bool
}

// New returns a client for the Scutum API at baseURL, authenticating with
// an API key.
func New(baseURL, apiKey string, opts TLSOptions) (*Client, error) {
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if opts.CAFile != "" {
		pem, err := os.ReadFile(opts.CAFile)
		if err != nil {
			return nil, fmt.Errorf("read CA file: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("CA file %s contains no PEM certificates", opts.CAFile)
		}
		tlsCfg.RootCAs = pool
	}
	if opts.Insecure {
		tlsCfg.InsecureSkipVerify = true //nolint:gosec // explicitly requested by the user
	}
	return &Client{
		base:   strings.TrimRight(baseURL, "/"),
		apiKey: apiKey,
		http: &http.Client{
			Timeout:   60 * time.Second,
			Transport: &http.Transport{TLSClientConfig: tlsCfg},
		},
	}, nil
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+"/api"+path, r)
	if err != nil {
		return err
	}
	// Scutum takes API keys in X-API-Key; a Bearer token must be a session.
	req.Header.Set("X-API-Key", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("scutum API %s %s: %d %s", method, path, resp.StatusCode, string(data))
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

// ── Node ──────────────────────────────────────────────────────────────────────

type Node struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Address   string `json:"address"`
	PublicKey string `json:"public_key"`
}

func (c *Client) CreateNode(ctx context.Context, n Node) (Node, error) {
	var out Node
	return out, c.do(ctx, http.MethodPost, "/nodes", n, &out)
}

func (c *Client) GetNode(ctx context.Context, id string) (Node, error) {
	var out Node
	return out, c.do(ctx, http.MethodGet, "/nodes/"+id, nil, &out)
}

func (c *Client) DeleteNode(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/nodes/"+id, nil, nil)
}

// ── Node group ────────────────────────────────────────────────────────────────

type Group struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (c *Client) CreateGroup(ctx context.Context, g Group) (Group, error) {
	var out Group
	return out, c.do(ctx, http.MethodPost, "/groups", g, &out)
}

func (c *Client) GetGroup(ctx context.Context, id string) (Group, error) {
	var out Group
	return out, c.do(ctx, http.MethodGet, "/groups/"+id, nil, &out)
}

// UpdateGroup changes a group's name and description.
func (c *Client) UpdateGroup(ctx context.Context, g Group) error {
	return c.do(ctx, http.MethodPut, "/groups/"+g.ID, map[string]string{"name": g.Name, "description": g.Description}, nil)
}

func (c *Client) DeleteGroup(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/groups/"+id, nil, nil)
}

// AddGroupMember adds a single node to a group. The real API has no bulk
// "set members" endpoint — membership is managed one node at a time via
// POST/DELETE on /groups/{id}/members(/{nodeId}).
func (c *Client) AddGroupMember(ctx context.Context, groupID, nodeID string) error {
	return c.do(ctx, http.MethodPost, "/groups/"+groupID+"/members", map[string]string{"node_id": nodeID}, nil)
}

func (c *Client) RemoveGroupMember(ctx context.Context, groupID, nodeID string) error {
	return c.do(ctx, http.MethodDelete, "/groups/"+groupID+"/members/"+nodeID, nil, nil)
}

func (c *Client) GetGroupNodes(ctx context.Context, groupID string) ([]Node, error) {
	var out []Node
	return out, c.do(ctx, http.MethodGet, "/groups/"+groupID+"/nodes", nil, &out)
}

// ── Federation peer ───────────────────────────────────────────────────────────

type FederationPeer struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	HubURL      string `json:"hub_url"`
	WGEndpoint  string `json:"wg_endpoint"`
	WGPublicKey string `json:"wg_public_key"`
	MeshCIDR    string `json:"mesh_cidr"`
	AllowedIPs  string `json:"allowed_ips"`
}

func (c *Client) CreateFederationPeer(ctx context.Context, p FederationPeer) (FederationPeer, error) {
	var out FederationPeer
	return out, c.do(ctx, http.MethodPost, "/federation/peers", p, &out)
}

func (c *Client) GetFederationPeer(ctx context.Context, id string) (FederationPeer, error) {
	var out FederationPeer
	return out, c.do(ctx, http.MethodGet, "/federation/peers/"+id, nil, &out)
}

func (c *Client) DeleteFederationPeer(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/federation/peers/"+id, nil, nil)
}

// ── Webhook ───────────────────────────────────────────────────────────────────

type Webhook struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	URL     string   `json:"url"`
	Secret  string   `json:"secret"`
	Events  []string `json:"events"`
	Enabled bool     `json:"enabled"`
}

func (c *Client) CreateWebhook(ctx context.Context, w Webhook) (Webhook, error) {
	var out Webhook
	return out, c.do(ctx, http.MethodPost, "/webhooks", w, &out)
}

func (c *Client) GetWebhook(ctx context.Context, id string) (Webhook, error) {
	var out Webhook
	return out, c.do(ctx, http.MethodGet, "/webhooks/"+id, nil, &out)
}

func (c *Client) UpdateWebhook(ctx context.Context, id string, w Webhook) (Webhook, error) {
	var out Webhook
	return out, c.do(ctx, http.MethodPut, "/webhooks/"+id, w, &out)
}

func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/webhooks/"+id, nil, nil)
}

// ── User ──────────────────────────────────────────────────────────────────────
// Matches POST/PUT /users exactly: username, password, and roles (a list of
// role *names*, e.g. "admin" — not role UUIDs, and there is no email field
// on a Scutum user account).

type User struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Password string   `json:"password,omitempty"`
	Roles    []string `json:"roles,omitempty"`
}

func (c *Client) CreateUser(ctx context.Context, u User) (User, error) {
	var out User
	return out, c.do(ctx, http.MethodPost, "/users", u, &out)
}

func (c *Client) GetUser(ctx context.Context, id string) (User, error) {
	var out User
	return out, c.do(ctx, http.MethodGet, "/users/"+id, nil, &out)
}

func (c *Client) UpdateUser(ctx context.Context, id string, u User) (User, error) {
	var out User
	return out, c.do(ctx, http.MethodPut, "/users/"+id, u, &out)
}

func (c *Client) DeleteUser(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/users/"+id, nil, nil)
}

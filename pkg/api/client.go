package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const BaseURL = "https://api.raindrop.io/rest/v1"

type Client struct {
	httpClient *http.Client
	authHeader string
}

func NewClient(authHeader string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		authHeader: authHeader,
	}
}

func (c *Client) doRequest(method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(method, BaseURL+path, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// Raindrop represents a bookmark
type Raindrop struct {
	ID      int      `json:"_id"`
	Title   string   `json:"title"`
	Link    string   `json:"link"`
	Excerpt string   `json:"excerpt"`
	Domain  string   `json:"domain"`
	Tags    []string `json:"tags"`
	Created string   `json:"created"`
	Type    string   `json:"type"`
	Collection struct {
		ID int `json:"$id"`
	} `json:"collection"`
}

// RaindropsResponse is the API response for listing raindrops
type RaindropsResponse struct {
	Result bool       `json:"result"`
	Items  []Raindrop `json:"items"`
	Count  int        `json:"count"`
}

// ListRaindropsParams are parameters for listing raindrops
type ListRaindropsParams struct {
	CollectionID int
	Search       string
	Sort         string
	PerPage      int
	Page         int
}

func (c *Client) ListRaindrops(params ListRaindropsParams) (*RaindropsResponse, error) {
	path := fmt.Sprintf("/raindrops/%d", params.CollectionID)

	// Build query string
	query := "?"
	if params.Search != "" {
		query += fmt.Sprintf("search=%s&", params.Search)
	}
	if params.Sort != "" {
		query += fmt.Sprintf("sort=%s&", params.Sort)
	}
	if params.PerPage > 0 {
		query += fmt.Sprintf("perpage=%d&", params.PerPage)
	}
	if params.Page > 0 {
		query += fmt.Sprintf("page=%d&", params.Page)
	}

	if query != "?" {
		path += query[:len(query)-1] // Remove trailing &
	}

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var resp RaindropsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// RaindropResponse is the API response for getting a single raindrop
type RaindropResponse struct {
	Result bool     `json:"result"`
	Item   Raindrop `json:"item"`
}

func (c *Client) GetRaindrop(id int) (*RaindropResponse, error) {
	path := fmt.Sprintf("/raindrop/%d", id)

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var resp RaindropResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// Collection represents a collection
type Collection struct {
	ID      int    `json:"_id"`
	Title   string `json:"title"`
	Count   int    `json:"count"`
	Created string `json:"created"`
	Parent  *struct {
		ID int `json:"$id"`
	} `json:"parent,omitempty"`
}

// CollectionsResponse is the API response for listing collections
type CollectionsResponse struct {
	Result bool         `json:"result"`
	Items  []Collection `json:"items"`
}

func (c *Client) ListCollections(childrenOnly bool) (*CollectionsResponse, error) {
	path := "/collections"
	if childrenOnly {
		path = "/collections/childrens"
	}

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var resp CollectionsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CollectionResponse is the API response for getting a single collection
type CollectionResponse struct {
	Result bool       `json:"result"`
	Item   Collection `json:"item"`
}

func (c *Client) GetCollection(id int) (*CollectionResponse, error) {
	path := fmt.Sprintf("/collection/%d", id)

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var resp CollectionResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// User represents a user
type User struct {
	ID       int    `json:"_id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	FullName string `json:"fullName"`
}

// UserResponse is the API response for getting user info
type UserResponse struct {
	Result bool `json:"result"`
	User   User `json:"user"`
}

func (c *Client) GetUser() (*UserResponse, error) {
	data, err := c.doRequest("GET", "/user", nil)
	if err != nil {
		return nil, err
	}

	var resp UserResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Session struct {
		AccessToken string `json:"access_token"`
	} `json:"session"`
	Msg    string `json:"msg"`
	Status int    `json:"status"`
}

// creating a new client with the base url
func CreateNewClient(baseUrl string) *Client {
	return &Client{
		baseURL: baseUrl,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// authenticating user and storing JWT token
func (c *Client) Login(email string, password string) error {
	// creating body for POST request
	body, err := json.Marshal(
		loginRequest{
			Email:    email,
			Password: password,
		},
	)
	if err != nil {
		return fmt.Errorf("[ERROR] failed to marshal login request: %w", err)
	}

	// sending POST request
	resp, err := c.httpClient.Post(
		c.baseURL+"/auth/login",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("[ERROR] login request failed: %w", err)
	}
	defer resp.Body.Close()

	// response
	var loginResp loginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	if err != nil {
		return fmt.Errorf("[ERROR] failed to decode login response: %w", err)
	}

	// if no auth token found - error
	if loginResp.Session.AccessToken == "" {
		return fmt.Errorf("[ERROR] login failed: %s", loginResp.Msg)
	}

	// storing the token for subsequent requests
	c.token = loginResp.Session.AccessToken
	logger.Log("[SUCCESS] token set", "success")
	return nil
}

// making authenticated GET requests
func (c *Client) Get(path string) ([]byte, int, error) {
	// request
	req, err := http.NewRequest(
		http.MethodGet,
		c.baseURL+path,
		nil,
	)
	if err != nil { // failed to create GET request
		return nil, 0, fmt.Errorf("[ERROR] failed to create GET request: %w", err)
	}

	// attaching the JWT token
	req.Header.Set("Authorization", "Bearer "+c.token)

	// getting response
	res, err := c.httpClient.Do(req)
	if err != nil { // GET request failed
		return nil, 0, fmt.Errorf("[ERROR] GET request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, res.StatusCode, fmt.Errorf("[ERROR] failed to read GET response: %w", err)
	}

	logger.Log("[SUCCESS] successful GET request", "success")

	return body, res.StatusCode, nil
}

// making authenticated POST requests
func (c *Client) Post(path string, payload any) ([]byte, int, error) {
	// making the json payload
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, fmt.Errorf("[ERROR] failed to marshal POST payload: %w", err)
	}

	// creating request
	req, err := http.NewRequest(
		http.MethodPost,
		c.baseURL+path,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("[ERROR] failed to create POST request: %w", err)
	}
	// attaching the JWT token and content type
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	// sending the request and receiving the response
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("[ERROR] POST request failed: %w", err)
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, res.StatusCode, fmt.Errorf("[ERROR] failed to read POST response: %w", err)
	}

	logger.Log("[SUCCESS] successful POST request", "success")
	return resBody, res.StatusCode, nil
}

package service

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	"intern-energy-station/server/internal/config"
)

type GitHubOAuthService struct {
	clientID     string
	clientSecret string
	redirectURL  string
	frontendURL  string
	httpClient   *http.Client
}

type GitHubProfile struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

type githubTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	Description string `json:"error_description"`
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func NewGitHubOAuthService(cfg config.Config) *GitHubOAuthService {
	return &GitHubOAuthService{
		clientID:     cfg.GitHubClientID,
		clientSecret: cfg.GitHubClientSecret,
		redirectURL:  cfg.GitHubRedirectURL,
		frontendURL:  cfg.FrontendBaseURL,
		httpClient:   &http.Client{Timeout: 12 * time.Second},
	}
}

func (s *GitHubOAuthService) Configured() bool {
	return s.clientID != "" && s.clientSecret != "" && s.redirectURL != ""
}

func (s *GitHubOAuthService) NewState() (string, error) {
	random := make([]byte, 24)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}

func (s *GitHubOAuthService) AuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", s.clientID)
	params.Set("redirect_uri", s.redirectURL)
	params.Set("scope", "read:user user:email")
	params.Set("state", state)
	return "https://github.com/login/oauth/authorize?" + params.Encode()
}

func (s *GitHubOAuthService) FetchProfile(code string) (GitHubProfile, error) {
	if !s.Configured() {
		return GitHubProfile{}, errors.New("github oauth is not configured")
	}
	token, err := s.exchangeToken(code)
	if err != nil {
		return GitHubProfile{}, err
	}
	profile, err := s.fetchUser(token)
	if err != nil {
		return GitHubProfile{}, err
	}
	if profile.Email == "" {
		profile.Email = s.fetchPrimaryEmail(token)
	}
	return profile, nil
}

func (s *GitHubOAuthService) SuccessURL() string {
	return s.frontendURL + "/?auth=github_success"
}

func (s *GitHubOAuthService) FailedURL(reason string) string {
	params := url.Values{}
	if reason != "" {
		params.Set("reason", reason)
	}
	suffix := "?auth=github_failed"
	if encoded := params.Encode(); encoded != "" {
		suffix += "&" + encoded
	}
	return s.frontendURL + "/" + suffix
}

func (s *GitHubOAuthService) exchangeToken(code string) (string, error) {
	payload := map[string]string{
		"client_id":     s.clientID,
		"client_secret": s.clientSecret,
		"code":          code,
		"redirect_uri":  s.redirectURL,
	}
	body, _ := json.Marshal(payload)
	request, err := http.NewRequest(http.MethodPost, "https://github.com/login/oauth/access_token", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	response, err := s.httpClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	if response.StatusCode >= 300 {
		return "", errors.New("github token exchange failed")
	}
	var token githubTokenResponse
	if err := json.Unmarshal(content, &token); err != nil {
		return "", err
	}
	if token.Error != "" || token.AccessToken == "" {
		if token.Description != "" {
			return "", errors.New(token.Description)
		}
		return "", errors.New("github token exchange failed")
	}
	return token.AccessToken, nil
}

func (s *GitHubOAuthService) fetchUser(token string) (GitHubProfile, error) {
	request, err := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return GitHubProfile{}, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := s.httpClient.Do(request)
	if err != nil {
		return GitHubProfile{}, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return GitHubProfile{}, errors.New("github user fetch failed")
	}
	var profile GitHubProfile
	if err := json.NewDecoder(response.Body).Decode(&profile); err != nil {
		return GitHubProfile{}, err
	}
	return profile, nil
}

func (s *GitHubOAuthService) fetchPrimaryEmail(token string) string {
	request, err := http.NewRequest(http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return ""
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := s.httpClient.Do(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return ""
	}
	var emails []githubEmail
	if err := json.NewDecoder(response.Body).Decode(&emails); err != nil {
		return ""
	}
	for _, item := range emails {
		if item.Primary && item.Verified {
			return item.Email
		}
	}
	for _, item := range emails {
		if item.Verified {
			return item.Email
		}
	}
	return ""
}

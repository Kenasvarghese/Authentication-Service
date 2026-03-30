package security

import (
	"context"
	"encoding/json"
	"errors"

	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type GoogleAuthConfig struct {
	ClientID     string `required:"true" split_words:"true"`
	ClientSecret string `required:"true" split_words:"true"`
	RedirectURL  string `required:"true" split_words:"true"`
}
type googleAuthProvider struct {
	config      *oauth2.Config
	userInfoURL string
}

type GoogleAuth interface {
	GetAuthURL() (string, string)
	GetUserInfo(code string) (*domain.GoogleUserInfo, error)
}

func newGoogleAuthProvider(cfg GoogleAuthConfig) GoogleAuth {
	return &googleAuthProvider{
		config: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     google.Endpoint,
			Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email"},
		},
		userInfoURL: "https://www.googleapis.com/oauth2/v2/userinfo",
	}
}

func (g *googleAuthProvider) GetAuthURL() (string, string) {
	state := uuid.New().String()
	return g.config.AuthCodeURL(state, oauth2.SetAuthURLParam("prompt", "select_account")), state
}

func (g *googleAuthProvider) GetUserInfo(code string) (*domain.GoogleUserInfo, error) {
	token, err := g.config.Exchange(context.Background(), code)
	if err != nil {
		return nil, err
	}
	client := g.config.Client(context.Background(), token)
	resp, err := client.Get(g.userInfoURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var userInfo map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	// Extract email from userInfo response
	if email, ok := userInfo["email"].(string); ok {
		if id, ok := userInfo["id"].(string); ok {
			return &domain.GoogleUserInfo{
				ID:    id,
				Email: email,
			}, nil
		}
	}
	return nil, errors.New("email or id not found in user info")
}

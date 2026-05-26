package auth

import (
	"context"
	"fmt"
	"net/http"
	"todo-list/internal"
	"todo-list/internal/auth/provider"

	"golang.org/x/oauth2"
)

type OAuthProvider interface {
	Name() string
	Config() *oauth2.Config
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
	GetUserInfo(ctx context.Context, token *oauth2.Token) (provider.UserInfo, error)
}

type Handler struct {
	providers map[string]OAuthProvider
}

func NewHandler(googleClientID, googleClientSecret string) *Handler {
	googleProvider := provider.NewGoogleConfig(
		googleClientID,
		googleClientSecret,
		"http://localhost:8080/api/login/google/callback",
	)

	return &Handler{
		providers: map[string]OAuthProvider{
			googleProvider.Name(): googleProvider,
		},
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	// 透過 Path Value 分辨透過哪個 Identity Provider 登入
	providerName := r.PathValue("provider")

	// 透過 map 取得 OAuth Provider 的實作
	oauthProvider, ok := h.providers[providerName]
	if !ok {
		http.Error(w, "Unsupported provider", http.StatusBadRequest)
		return
	}

	// 取得前端傳入的參數
	redirectURL := r.URL.Query().Get("c")
	if redirectURL == "" {
		http.Error(w, "Missing redirect URL", http.StatusBadRequest)
		return
	}
	frontendRedirectURL := r.URL.Query().Get("r")

	// 利用 state 的特性確保後續後端知道要回傳至前端的哪裡
	state := fmt.Sprintf("%s?r=%s", redirectURL, frontendRedirectURL)

	// 透過 OAuth Provider 組合重新導向的 URL
	authURL := oauthProvider.Config().AuthCodeURL(state, oauth2.AccessTypeOffline)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	// 透過 Path Value 分辨透過哪個 Identity Provider 登入
	providerName := r.PathValue("provider")

	// 透過 map 取得 OAuth Provider 的實作
	oauthProvider, ok := h.providers[providerName]
	if !ok {
		http.Error(w, "Unsupported provider", http.StatusBadRequest)
		return
	}

	// 取得使用者授權後的 Authorization Grant
	code := r.URL.Query().Get("code")
	// 取得剛剛放入的 state
	state := r.URL.Query().Get("state")
	// 驗證 OAuth 流程是否有出錯，或是被使用者拒絕授權
	oauthErr := r.URL.Query().Get("error")
	if oauthErr != "" {
		http.Redirect(w, r, fmt.Sprintf("%s&error=%s", state, oauthErr), http.StatusFound)
		return
	}

	// 透過 Authorization Grant 交換 Access Token
	token, err := oauthProvider.Exchange(r.Context(), code)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 透過 Access Token 獲取使用者資訊
	userInfo, err := oauthProvider.GetUserInfo(r.Context(), token)
	if err != nil {
		http.Error(w, "Failed to get user info: "+err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println("User Info:", userInfo)

	// 重新導向回前端
	redirectURL := state
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

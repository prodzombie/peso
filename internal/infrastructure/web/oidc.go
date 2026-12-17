package web

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"peso/internal/config"
	"peso/internal/domain/user"
	"peso/internal/infrastructure/middleware"
	"peso/internal/interfaces"
)

type oidcLogin struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
	profiles interfaces.ProfileRepository
}

func newOIDCLogin(cfg *config.OIDC, profiles interfaces.ProfileRepository) (*oidcLogin, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, err
	}
	return &oidcLogin{
		oauth: oauth2.Config{
			Endpoint:     provider.Endpoint(),
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email", "groups", "peso"},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		profiles: profiles,
	}, nil
}

func flowCookie(value string, age int) *http.Cookie {
	return &http.Cookie{Name: "__Host-peso_oidc_flow", Value: value, Path: "/", MaxAge: age,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

func (login *oidcLogin) start(w http.ResponseWriter, r *http.Request) {
	state, nonce, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	http.SetCookie(w, flowCookie(state+"."+nonce+"."+verifier, 600))
	location := login.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, location, http.StatusFound)
}

func (h *AuthHandlers) oidcCallback(w http.ResponseWriter, r *http.Request) {
	clear := flowCookie("", -1)
	http.SetCookie(w, clear)
	flow, err := r.Cookie(clear.Name)
	if err != nil {
		http.Error(w, "Accesso non valido: riparti dalla pagina di login", http.StatusBadRequest)
		return
	}
	parts := strings.Split(flow.Value, ".")
	q := r.URL.Query()
	if len(parts) != 3 || parts[0] == "" || parts[0] != q.Get("state") || parts[1] == "" || parts[2] == "" || q.Get("code") == "" || q.Has("error") {
		http.Error(w, "Accesso scaduto o annullato: riprova", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	token, err := h.oidc.oauth.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(parts[2]))
	if err != nil {
		http.Error(w, "Accesso non riuscito", http.StatusBadGateway)
		return
	}
	raw, _ := token.Extra("id_token").(string)
	idToken, err := h.oidc.verifier.Verify(ctx, raw)
	if err != nil || idToken.Nonce != parts[1] || idToken.Subject == "" {
		http.Error(w, "Identità non valida", http.StatusForbidden)
		return
	}
	var claims struct {
		user.Identity
		Groups []string `json:"groups"`
	}
	if err := idToken.Claims(&claims); err != nil || (!slices.Contains(claims.Groups, "family") && !slices.Contains(claims.Groups, "admin")) {
		http.Error(w, "Il tuo account non ha accesso a Peso", http.StatusForbidden)
		return
	}
	id, err := h.oidc.profiles.ResolveIdentity(claims.Identity)
	if err != nil {
		h.logger.Warn("oidc_profile_link_failed")
		http.Error(w, "Impossibile collegare il profilo", http.StatusForbidden)
		return
	}
	sess, err := h.authService.CreateSession(id)
	if err != nil {
		http.Error(w, "Impossibile avviare la sessione", http.StatusInternalServerError)
		return
	}
	middleware.SetSessionCookie(w, sess.Token(), true)
	http.Redirect(w, r, "/users/"+url.PathEscape(id.String()), http.StatusSeeOther)
}

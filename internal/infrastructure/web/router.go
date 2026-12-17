package web

import (
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"

	assets "peso"
	"peso/internal/application"
	"peso/internal/config"
	"peso/internal/infrastructure/logging"
	"peso/internal/infrastructure/middleware"
	"peso/internal/interfaces"
)

type mergedFileServer struct {
	fs1, fs2 http.FileSystem
}

func (m *mergedFileServer) Open(name string) (http.File, error) {
	if m.fs1 != nil {
		if f, err := m.fs1.Open(name); err == nil {
			return f, nil
		}
	}
	if m.fs2 != nil {
		return m.fs2.Open(name)
	}
	return nil, fmt.Errorf("file not found: %s", name)
}

func (m *mergedFileServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	http.FileServer(m).ServeHTTP(w, r)
}

func NewRouter(
	weightTracker *application.WeightTracker,
	goalTracker *application.GoalTracker,
	markerTracker *application.MarkerTracker,
	authService *application.AuthService,
	profiles interfaces.ProfileRepository,
	provider *config.OIDC,
	logger *slog.Logger,
) (http.Handler, error) {
	mux := http.NewServeMux()

	handlers := NewHandlers(weightTracker, goalTracker, profiles, logger)
	authHandlers := NewAuthHandlers(authService, logger)

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /ready", readyHandler)

	registerStaticRoutes(mux, logger)

	mux.HandleFunc("GET /login", authHandlers.LoginPageHandler)
	if provider != nil {
		login, err := newOIDCLogin(provider, profiles)
		if err != nil {
			return nil, err
		}
		authHandlers.oidc = login
		mux.HandleFunc("POST /login", http.NotFound)
		mux.HandleFunc("GET /auth/oidc", login.start)
		mux.HandleFunc("GET /auth/oidc/callback", authHandlers.oidcCallback)
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		})
	} else {
		mux.HandleFunc("GET /{$}", handlers.HomeHandler)
		mux.HandleFunc("POST /login", authHandlers.LoginHandler)
		mux.HandleFunc("GET /register", authHandlers.RegisterPageHandler)
		mux.HandleFunc("POST /register", authHandlers.RegisterHandler)
		mux.HandleFunc("GET /set-password", authHandlers.SetPasswordPageHandler)
		mux.HandleFunc("POST /set-password", authHandlers.SetPasswordHandler)
	}
	mux.HandleFunc("POST /logout", authHandlers.LogoutHandler)
	mux.HandleFunc("GET /logout", authHandlers.LogoutHandler)

	owner := func(pattern string, handle http.HandlerFunc) {
		mux.HandleFunc(pattern, middleware.RequireOwner(profiles, handle))
	}
	owner("GET /users/{userID}", handlers.UserDashboardHandler)
	owner("GET /users/{userID}/onboarding", handlers.Onboarding)
	owner("POST /users/{userID}/onboarding", handlers.Onboarding)
	owner("GET /users/{userID}/profile", handlers.Profile)
	owner("POST /users/{userID}/profile", handlers.Profile)
	owner("GET /users/{userID}/recent-weights", handlers.RecentWeightsHandler)
	owner("GET /users/{userID}/weight-form", handlers.WeightFormHandler)
	owner("GET /users/{userID}/goal-form", handlers.GoalFormHandler)
	owner("GET /users/{userID}/goal-summary", handlers.GoalSummaryHandler)
	owner("GET /users/{userID}/goal-badge", handlers.GoalBadgeHandler)
	owner("GET /users/{userID}/stat-hero", handlers.StatHeroHandler)
	owner("GET /users/{userID}/stat-pills", handlers.StatPillsHandler)

	owner("POST /api/weights", handlers.AddWeightHandler)
	owner("DELETE /api/weights/{userID}/{weightID}", handlers.DeleteWeightHandler)
	owner("GET /api/weights/{userID}", handlers.WeightHistoryHandler)
	owner("GET /api/weights/latest/{userID}", handlers.WeightLatestHandler)
	owner("POST /api/goals", handlers.AddGoalHandler)

	markers := markerHandlers{tracker: markerTracker, logger: logger}
	owner("GET /api/markers", markers.list)
	owner("POST /api/markers", markers.save)
	owner("PUT /api/markers/{id}", markers.save)
	owner("DELETE /api/markers/{id}", markers.delete)

	var handler http.Handler = mux
	handler = middleware.SessionMiddleware(authService, provider != nil)(handler)
	handler = logging.RequestLogger(logger)(handler)
	handler = logging.Recoverer(logger)(handler)
	handler = logging.RequestID(handler)

	return handler, nil
}

func registerStaticRoutes(mux *http.ServeMux, logger *slog.Logger) {
	var fs1, fs2 http.FileSystem

	if staticSub, err := fs.Sub(assets.FS, "static"); err == nil {
		fs1 = http.FS(staticSub)
		logger.Info("static_fs_loaded", "source", "static/")
	} else {
		logger.Error("static_fs_failed", "error", err)
	}

	if webStaticSub, err := fs.Sub(assets.FS, "web/static"); err == nil {
		fs2 = http.FS(webStaticSub)
		logger.Info("web_static_fs_loaded", "source", "web/static/")
	} else {
		logger.Error("web_static_fs_failed", "error", err)
	}

	staticHandler := &mergedFileServer{fs1, fs2}
	mux.HandleFunc("GET /static/{filepath...}", func(w http.ResponseWriter, r *http.Request) {
		http.StripPrefix("/static/", staticHandler).ServeHTTP(w, r)
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy"}`))
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ready"}`))
}

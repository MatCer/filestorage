package web

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
	"github.com/gtsteffaniak/go-logger/logger"
)

type publicListenerKey struct{}

// isPublicListener reports whether the request arrived on http.publicPort. Such
// requests are always anonymous, whatever credentials they carry.
func isPublicListener(r *http.Request) bool {
	public, _ := r.Context().Value(publicListenerKey{}).(bool)
	return public
}

func newHandlers() (private, public http.Handler) {
	router := http.NewServeMux()
	publicRoutes := http.NewServeMux()
	configureHTTPRouter(router, http.NewServeMux(), publicRoutes, http.NewServeMux())
	return muxWithMiddleware(router), newPublicListenerHandler(publicRoutes)
}

// newPublicListenerHandler serves share pages, their API and static assets only,
// so http.publicPort can face the internet while the main port stays private.
func newPublicListenerHandler(publicRoutes *http.ServeMux) http.Handler {
	base := settings.Config.Http.BaseURL
	router := http.NewServeMux()
	router.Handle(base+"public/", http.StripPrefix(base+"public", publicRoutes))
	router.HandleFunc("GET "+base+"health", healthHandler)
	next := muxWithMiddleware(router)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), publicListenerKey{}, true)))
	})
}

// startPublicListener returns nil when http.publicPort is not configured.
func startPublicListener(handler http.Handler) *http.Server {
	cfg := settings.Config.Http
	if cfg.PublicPort == 0 {
		return nil
	}
	srv := &http.Server{
		Addr:              settings.HTTPListenAddr(cfg.PublicListen, cfg.PublicPort),
		Handler:           handler,
		ConnContext:       settings.AttachConnContext,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		logger.Fatalf("Could not start public share listener: %v", err)
	}
	logger.Infof("Public shares only at    : http://%s%spublic/share/", srv.Addr, cfg.BaseURL)
	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("Public share listener error: %v", err)
		}
	}()
	return srv
}

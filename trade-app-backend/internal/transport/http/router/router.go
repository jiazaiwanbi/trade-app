package router

import (
	"net/http"
	"time"

	platformauth "github.com/jiazaiwanbi/second-hand-platform/internal/platform/auth"
	platformmiddleware "github.com/jiazaiwanbi/second-hand-platform/internal/platform/http/middleware"
	"github.com/jiazaiwanbi/second-hand-platform/internal/platform/logger"
	"github.com/jiazaiwanbi/second-hand-platform/internal/transport/http/handler"
)

func New(
	appLogger *logger.Logger,
	timeout time.Duration,
	tokenManager *platformauth.TokenManager,
	readyHandler http.Handler,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	listingHandler *handler.ListingHandler,
	orderHandler *handler.OrderHandler,
	adminHandler *handler.AdminHandler,
	disputeHandler *handler.DisputeHandler,
) http.Handler {
	r := http.NewServeMux()

	r.HandleFunc("/healthz", handler.Healthz)
	r.Handle("/readyz", readyHandler)
	r.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	r.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	r.HandleFunc("GET /api/v1/categories", listingHandler.ListCategories)
	r.HandleFunc("GET /api/v1/listings", listingHandler.List)
	r.HandleFunc("GET /api/v1/listings/{id}", listingHandler.Get)

	authed := func(next http.Handler) http.Handler {
		return platformmiddleware.Chain(next, platformmiddleware.Auth(tokenManager))
	}
	adminOnly := func(next http.Handler) http.Handler {
		return platformmiddleware.Chain(next, platformmiddleware.Auth(tokenManager), platformmiddleware.RequireAdmin())
	}

	r.Handle("/api/v1/listings", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			listingHandler.Create(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/listings/{id}", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			listingHandler.Update(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/orders", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			orderHandler.Create(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/orders/{id}/cancel", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			orderHandler.Cancel(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/orders/{id}/pay", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			orderHandler.Pay(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/orders/{id}/ship", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			orderHandler.Ship(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/orders/{id}/receive", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			orderHandler.Receive(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/orders/{id}/disputes", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			disputeHandler.Open(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/disputes/{id}", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			disputeHandler.Get(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/disputes/{id}/messages", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			disputeHandler.AddMessage(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/users/me", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userHandler.GetMe(w, r)
		case http.MethodPatch:
			userHandler.UpdateMe(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})))
	r.Handle("/api/v1/users/me/listings", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			listingHandler.ListMine(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/users/me/orders", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			orderHandler.ListMine(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/users/me/disputes", authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			disputeHandler.ListMine(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))

	r.Handle("/api/v1/admin/users", adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			adminHandler.ListUsers(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/admin/users/{id}", adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			adminHandler.GetUser(w, r)
		case http.MethodPatch:
			adminHandler.UpdateUser(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})))
	r.Handle("/api/v1/admin/listings", adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			adminHandler.ListListings(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/admin/listings/{id}/approve", adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			adminHandler.ApproveListing(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/admin/listings/{id}/reject", adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			adminHandler.RejectListing(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/admin/disputes", adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			adminHandler.ListDisputes(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))
	r.Handle("/api/v1/admin/disputes/{id}/resolve", adminOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			adminHandler.ResolveDispute(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})))

	return platformmiddleware.Chain(
		r,
		platformmiddleware.Timeout(timeout),
		platformmiddleware.RequestID(),
		platformmiddleware.Recovery(appLogger),
		platformmiddleware.RequestLogger(appLogger),
	)
}

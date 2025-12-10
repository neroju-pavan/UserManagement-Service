package http

import (
	"context"
	"fmt"
	"gateway/config"
	"gateway/handler"
	middlewares "gateway/http/middleware"
	"gateway/service"

	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	config      config.Config
	authHandler *handler.AuthHandler
	userHandler *handler.UserHandler
	authsvc     *service.AuthService
	Authorize   *service.AuthorizeService
}

func NewServer(config config.Config, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, authsvc *service.AuthService, authorize *service.AuthorizeService) *Server {
	return &Server{
		config:      config,
		authHandler: authHandler,
		userHandler: userHandler,
		authsvc:     authsvc,
		Authorize:   authorize,
	}
}
func (s *Server) Listen(ctx context.Context, port string) error {

	// Create handlers (Dependency Injection)

	//	authHandler := handler.NewAuthHandler(s.Auth)

	r := chi.NewRouter()

	// // Global middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// API group
	r.Route("/api/v1", func(r chi.Router) {

		r.Route("/auth", func(r chi.Router) {
			r.With(middlewares.AuthMiddleWare(s.authsvc), middlewares.RequirePermission(s.Authorize, "user.read.self")).
				Get("/user/{Id}", s.authHandler.GetUserByID)

			r.Post("/login", s.authHandler.LoginHandler)
			r.Post("/logout", s.authHandler.LogoutHandler)
			r.Post("/access-token", s.authHandler.GenerateAccessTokenHandler)
			r.Post("/token-gen", s.authHandler.GenerateResetTokenRequest)

		})
		r.Route("/users", func(r chi.Router) {

			// Get user by ID (self read)
			r.With(middlewares.AuthMiddleWare(s.authsvc),
				middlewares.RequirePermission(s.Authorize, "user.read.self")).
				Get("/{Id}", s.userHandler.GetUserById)

			// Create user (admin permission)
			r.With(middlewares.AuthMiddleWare(s.authsvc),
				middlewares.RequirePermission(s.Authorize, "user.create.all")).
				Post("/", s.userHandler.CreateUser)

			// Get user by email (admin permission)
			r.With(middlewares.AuthMiddleWare(s.authsvc),
				middlewares.RequirePermission(s.Authorize, "user.view.all")).
				Get("/username/{email}", s.userHandler.GetUserByEmail)

			// Public route: check username
			r.Post("/{username}/check", s.userHandler.CheckUsernameHandler)

			// Get user by username (self read or admin)
			r.With(middlewares.AuthMiddleWare(s.authsvc),
				middlewares.RequirePermission(s.Authorize, "user.read.self")).
				Get("/user/{username}", s.userHandler.GetUserByUsername)

			// Get all users (admin)
			r.With(middlewares.AuthMiddleWare(s.authsvc),
				middlewares.RequirePermission(s.Authorize, "user.view.all")).
				Get("/all", s.userHandler.GetAllUsers)

			// Update user (self update)
			r.With(middlewares.AuthMiddleWare(s.authsvc),
				middlewares.RequirePermission(s.Authorize, "user.update.self")).
				Put("/{Id}", s.userHandler.UpdateUser)

			// Delete user (self delete)
			r.With(middlewares.AuthMiddleWare(s.authsvc),
				middlewares.RequirePermission(s.Authorize, "user.delete.self")).
				Delete("/{Id}", s.userHandler.DeleteUser)
		})

	})
	addr := port
	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}
	errCh := make(chan error, 1)

	go func() {
		fmt.Printf("🚀 Server running on %s\n", addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err

	case <-ctx.Done():
		fmt.Println("\n🛑 Shutting down gracefully...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

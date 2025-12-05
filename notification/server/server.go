package server

import (
	"context"
	"fmt"
	"net/http"

)

type Server struct{

	
}

 func NewServer() *Server{
	return &Server{}
 }

func (s *Server) Listen(ctx context.Context, addr string, handler http.Handler) error {
	srv := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	errCh := make(chan error, 1)

	go func() {
		fmt.Println(" HTTP Server running on", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err

	case <-ctx.Done():
		fmt.Println(" Shutting down gracefully")
		return srv.Shutdown(ctx)
	}
}

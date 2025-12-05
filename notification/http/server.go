package http

// import (
// 	"context"
// 	"fmt"
// 	"net/http"

// 	"notification/kafka"
// 	"time"
// )

// type Server struct {
// 	Kafka *kafka.NewKafkaNotificationConsumer
// }

// func NewServer(kafka *kafka.NewKafkaNotificationConsumer) *Server {
// 	return &Server{

// 		Kafak: kafka,
// 	}
// }

// func (s *Server) Listen(ctx context.Context, addr string) error {

// 	// HTTP Server
// 	server := &http.Server{
// 		Addr: addr,
// 	}

// 	errCh := make(chan error, 1)

// 	go func() {
// 		fmt.Printf("🚀 Server running on %s\n", addr)
// 		errCh <- server.ListenAndServe()
// 	}()

// 	select {
// 	case err := <-errCh:
// 		return err

// 	case <-ctx.Done():
// 		fmt.Println("\n🛑 Shutting down gracefully...")
// 		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		return server.Shutdown(shutdownCtx)
// 	}
// }

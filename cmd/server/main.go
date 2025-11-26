package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PROD-B2B-GGJ-Platform/attendance-tracking-service/internal/config"
	"github.com/PROD-B2B-GGJ-Platform/attendance-tracking-service/internal/handler"
	"github.com/PROD-B2B-GGJ-Platform/attendance-tracking-service/internal/service"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	cfg := config.Load()
	attendanceService := service.NewAttendanceService(cfg)
	
	// Start batch processor
	go attendanceService.StartBatchProcessor(context.Background())

	attendanceHandler := handler.NewAttendanceHandler(attendanceService)

	router := mux.NewRouter()

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	}).Methods("GET")

	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/attendance/checkin", attendanceHandler.CheckIn).Methods("POST")
	api.HandleFunc("/attendance/checkout", attendanceHandler.CheckOut).Methods("POST")
	api.HandleFunc("/attendance/employee/{id}", attendanceHandler.GetEmployeeAttendance).Methods("GET")
	api.HandleFunc("/attendance/report", attendanceHandler.GetAttendanceReport).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	srv := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      c.Handler(router),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("Starting attendance tracking service on %s", cfg.ServerAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}


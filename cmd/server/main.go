package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"vpscontrol/internal/config"
	"vpscontrol/internal/handlers"
	"vpscontrol/internal/middleware"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	cfg := config.Load()
	log.Printf("Connecting to DB: host=%s port=%s user=%s dbname=%s", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBName)

	db, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Error pinging database: %v", err)
	}

	log.Println("Database connected successfully")

	router := mux.NewRouter()

	h := handlers.NewHandler(db, cfg)

	api := router.PathPrefix("/api").Subrouter()
	api.Use(middleware.Logger)
	api.Use(middleware.ContentType)
	api.Use(h.AuthMiddleware)

	api.HandleFunc("/auth/login", h.Login).Methods("POST")
	api.HandleFunc("/auth/register", h.Register).Methods("POST")

	api.HandleFunc("/metrics", h.GetMetrics).Methods("GET")
	api.HandleFunc("/metrics/stream", h.MetricsStream).Methods("GET")

	api.HandleFunc("/services", h.GetServices).Methods("GET")
	api.HandleFunc("/services/{name}/start", h.StartService).Methods("POST")
	api.HandleFunc("/services/{name}/stop", h.StopService).Methods("POST")
	api.HandleFunc("/services/{name}/restart", h.RestartService).Methods("POST")
	api.HandleFunc("/services/{name}/status", h.GetServiceStatus).Methods("GET")

	api.HandleFunc("/users", h.GetSSHUsers).Methods("GET")
	api.HandleFunc("/users", h.CreateSSHUser).Methods("POST")
	api.HandleFunc("/users/{id}", h.DeleteSSHUser).Methods("DELETE")

	api.HandleFunc("/files", h.ListFiles).Methods("GET")
	api.HandleFunc("/files/content", h.GetFileContent).Methods("GET")
	api.HandleFunc("/files/upload", h.UploadFile).Methods("POST")
	api.HandleFunc("/files/delete", h.DeleteFile).Methods("DELETE")
	api.HandleFunc("/files/mkdir", h.CreateDirectory).Methods("POST")

	api.HandleFunc("/logs", h.GetLogs).Methods("GET")
	api.HandleFunc("/logs/{service}", h.GetServiceLogs).Methods("GET")

	api.HandleFunc("/firewall/rules", h.GetFirewallRules).Methods("GET")
	api.HandleFunc("/firewall/rules", h.AddFirewallRule).Methods("POST")
	api.HandleFunc("/firewall/rules/{id}", h.DeleteFirewallRule).Methods("DELETE")
	api.HandleFunc("/firewall/enable", h.EnableFirewall).Methods("POST")
	api.HandleFunc("/firewall/disable", h.DisableFirewall).Methods("POST")

	api.HandleFunc("/backups", h.GetBackups).Methods("GET")
	api.HandleFunc("/backups/create", h.CreateBackup).Methods("POST")
	api.HandleFunc("/backups/{id}/restore", h.RestoreBackup).Methods("POST")
	api.HandleFunc("/backups/{id}", h.DeleteBackup).Methods("DELETE")

	api.HandleFunc("/terminal", h.WebTerminal).Methods("GET")
	api.HandleFunc("/terminal/ws", h.TerminalWS)
	api.HandleFunc("/terminal/exec", h.TerminalExec).Methods("POST")

	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(router)

	port := cfg.ServerPort
	if port == "" {
		port = "8080"
	}

	fmt.Printf("VPS Control Panel running on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

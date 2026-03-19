package server

import (
	"database/sql"
	"log"
	"net/http"

	"readwise-go/internal/config"
	"readwise-go/internal/mailer"

	"github.com/gorilla/mux"
)

type APIServer struct {
	addr string
	db   *sql.DB
}

func NewAPIServer(addr string, db *sql.DB) *APIServer {
	return &APIServer{addr: addr, db: db}
}

func (s *APIServer) Run() {
	router := mux.NewRouter()
	subrouter := router.PathPrefix("/api/v1").Subrouter()

	store := mailer.NewStore(s.db)
	mailClient := mailer.NewSendGridMailer(config.Envs.SendGridAPIKey, config.Envs.SendGridFromEmail)

	service := mailer.NewService(store, mailClient)
	service.RegisterRoutes(subrouter)

	log.Println("Starting API server on ", s.addr)

	log.Fatal(http.ListenAndServe(s.addr, router))
}
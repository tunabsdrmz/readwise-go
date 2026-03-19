package mailer

import "github.com/gorilla/mux"

func (s *Service) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/users/{userID}/parse-kindle-file", s.handleParseKindleFile).Methods("POST")
	router.HandleFunc("/cloud/send-daily-insights", s.handleSendDailyInsights).Methods("GET")
}
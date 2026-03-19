package mailer

import (
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"

	"readwise-go/internal/types"
	"readwise-go/internal/utils"

	"github.com/gorilla/mux"
)

type Service struct {
	store  Storage
	mailer Mailer
}

func NewService(store Storage, mailer Mailer) *Service {
	return &Service{store: store, mailer: mailer}
}

func (s *Service) handleParseKindleFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["userID"]

	file, _, err := r.FormFile("file")
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, fmt.Sprintf("Error parsing file: %v", err))
		return
	}

	defer file.Close()

	// parse that multipart file
	raw, err := parseKindleExtractFile(file)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, fmt.Sprintf("Error parsing file: %v", err))
		return
	}

	userIDint, _ := strconv.Atoi(userID)
	if err := s.createDataFromRawBook(raw, userIDint); err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, fmt.Sprintf("Error creating data from raw book: %v", err))
		return
	}

	utils.WriteJSON(w, http.StatusOK, "Successfully parsed file")
}

func (s *Service) handleSendDailyInsights(w http.ResponseWriter, r *http.Request) {
	// get users
	users, err := s.store.GetUsers()
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	// loop over users and get random highlights
	for _, u := range users {
		hs, err := s.store.GetRandomHighlights(3, u.ID)
		if err != nil {
			utils.WriteJSON(w, http.StatusInternalServerError, err.Error())
			return
		}

		if len(hs) == 0 {
			continue
		}

		insights, err := s.buildInsights(hs)
		if err != nil {
			utils.WriteJSON(w, http.StatusInternalServerError, err.Error())
			return
		}

		err = s.mailer.SendInsights(insights, u)
		if err != nil {
			utils.WriteJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	utils.WriteJSON(w, http.StatusOK, nil)
}

func parseKindleExtractFile(file multipart.File) (*types.RawExtractBook, error) {
	decoder := json.NewDecoder(file)

	raw := new(types.RawExtractBook)
	if err := decoder.Decode(raw); err != nil {
		return nil, err
	}

	return raw, nil
}

func (s *Service) createDataFromRawBook(raw *types.RawExtractBook, userID int) error {
	_, err := s.store.GetBookByISBN(raw.ASIN)
	if err != nil {
		s.store.CreateBook(types.Book{
			ISBN:    raw.ASIN,
			Title:   raw.Title,
			Authors: raw.Authors,
		})
	}

	// create highlights
	hs := make([]types.Highlight, len(raw.Highlights))
	for i, h := range raw.Highlights {
		hs[i] = types.Highlight{
			Text:     h.Text,
			Location: h.Location.URL,
			Note:     h.Note,
			UserID:   userID,
			BookID:   raw.ASIN,
		}
	}

	err = s.store.CreateHighlights(hs)
	if err != nil {
		log.Println("Error creating highlights: ", err)
		return err
	}

	return nil
}

func (s *Service) buildInsights(hs []*types.Highlight) ([]*types.DailyInsight, error) {
	var insights []*types.DailyInsight

	for _, h := range hs {
		book, err := s.store.GetBookByISBN(h.BookID)
		if err != nil {
			return nil, err
		}

		insights = append(insights, &types.DailyInsight{
			Text:        h.Text,
			Note:        h.Note,
			BookAuthors: book.Authors,
			BookTitle:   book.Title,
		})
	}

	return insights, nil
}
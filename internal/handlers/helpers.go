package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/alshashiguchi/pantry-api/internal/models"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, models.APIError{Status: status, Message: message})
}

func decodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return err
	}
	if err := validate.Struct(dst); err != nil {
		respondError(w, http.StatusUnprocessableEntity, "Validação falhou: "+err.Error())
		return err
	}
	return nil
}

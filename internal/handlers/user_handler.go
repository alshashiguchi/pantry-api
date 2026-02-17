package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/alshashiguchi/pantry-api/internal/auth"
	"github.com/alshashiguchi/pantry-api/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserHandler struct {
	db         *pgxpool.Pool
	jwtService *auth.JWTService
}

func NewUserHandler(db *pgxpool.Pool, jwtService *auth.JWTService) *UserHandler {
	return &UserHandler{db: db, jwtService: jwtService}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decodeAndValidate(w, r, &req); err != nil {
		return // decodeAndValidate já enviou a resposta de erro
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Verifica se email já existe
	var exists bool
	err := h.db.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", req.Email,
	).Scan(&exists)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	if exists {
		respondError(w, http.StatusConflict, "Email já cadastrado")
		return
	}

	// NUNCA armazene senha em texto puro
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro ao processar senha")
		return
	}

	var user models.User
	err = h.db.QueryRow(ctx,
		`INSERT INTO users (name, email, password) 
		 VALUES ($1, $2, $3) 
		 RETURNING id, name, email, created_at, updated_at`,
		req.Name, req.Email, hashedPassword,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro ao criar usuário")
		return
	}

	respondJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decodeAndValidate(w, r, &req); err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var user models.User
	var hashedPassword string
	err := h.db.QueryRow(ctx,
		"SELECT id, name, email, password, created_at, updated_at FROM users WHERE email = $1",
		req.Email,
	).Scan(&user.ID, &user.Name, &user.Email, &hashedPassword, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		// Mensagem genérica de propósito — NÃO revele se o email existe ou não.
		// Previne "user enumeration attacks".
		respondError(w, http.StatusUnauthorized, "Email ou senha incorretos")
		return
	}

	if !auth.CheckPassword(req.Password, hashedPassword) {
		respondError(w, http.StatusUnauthorized, "Email ou senha incorretos")
		return
	}

	token, err := h.jwtService.GenerateToken(user.ID, user.Email)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro ao gerar token")
		return
	}

	respondJSON(w, http.StatusOK, models.LoginResponse{Token: token, User: user})
}

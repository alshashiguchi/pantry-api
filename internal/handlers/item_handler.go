package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/alshashiguchi/pantry-api/internal/middleware"
	"github.com/alshashiguchi/pantry-api/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ItemHandler struct {
	db *pgxpool.Pool
}

func NewItemHandler(db *pgxpool.Pool) *ItemHandler {
	return &ItemHandler{db: db}
}

// Extrai o ID do usuário do context (colocado pelo AuthMiddleware)
func getUserID(r *http.Request) uuid.UUID {
	return r.Context().Value(middleware.UserIDKey).(uuid.UUID)
}

// POST /api/v1/items
func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	var req models.CreateItemRequest
	if err := decodeAndValidate(w, r, &req); err != nil {
		return
	}

	// "2006-01-02" é o formato de referência do Go (data de nascimento do Go)
	expiresAt, err := time.Parse("2006-01-02", req.ExpiresAt)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Formato de data inválido. Use: AAAA-MM-DD")
		return
	}

	if expiresAt.Before(time.Now().Truncate(24 * time.Hour)) {
		respondError(w, http.StatusBadRequest, "Data de vencimento não pode ser no passado")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var item models.PantryItem
	err = h.db.QueryRow(ctx,
		`INSERT INTO pantry_items (user_id, name, description, quantity, unit, expires_at) 
		 VALUES ($1, $2, $3, $4, $5, $6) 
		 RETURNING id, user_id, name, description, quantity, unit, expires_at, created_at, updated_at`,
		userID, req.Name, req.Description, req.Quantity, req.Unit, expiresAt,
	).Scan(&item.ID, &item.UserID, &item.Name, &item.Description,
		&item.Quantity, &item.Unit, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro ao criar mantimento")
		return
	}

	respondJSON(w, http.StatusCreated, item)
}

// GET /api/v1/items — suporta ?expiring=true
func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	query := `SELECT id, user_id, name, description, quantity, unit, expires_at, created_at, updated_at 
			  FROM pantry_items WHERE user_id = $1`
	if r.URL.Query().Get("expiring") == "true" {
		query += " AND expires_at <= NOW() + INTERVAL '7 days'"
	}
	query += " ORDER BY expires_at ASC" // mais urgentes primeiro

	rows, err := h.db.Query(ctx, query, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro ao buscar mantimentos")
		return
	}
	defer rows.Close()

	items := make([]models.PantryItem, 0) // [] vazio no JSON, não null
	for rows.Next() {
		var item models.PantryItem
		if err := rows.Scan(&item.ID, &item.UserID, &item.Name, &item.Description,
			&item.Quantity, &item.Unit, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
			respondError(w, http.StatusInternalServerError, "Erro ao ler mantimento")
			return
		}
		items = append(items, item)
	}

	respondJSON(w, http.StatusOK, items)
}

// GET /api/v1/items/{id}
func (h *ItemHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var item models.PantryItem
	err = h.db.QueryRow(ctx,
		`SELECT id, user_id, name, description, quantity, unit, expires_at, created_at, updated_at 
		 FROM pantry_items WHERE id = $1 AND user_id = $2`,
		itemID, userID,
	).Scan(&item.ID, &item.UserID, &item.Name, &item.Description,
		&item.Quantity, &item.Unit, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "Mantimento não encontrado")
		return
	}

	respondJSON(w, http.StatusOK, item)
}

// PATCH /api/v1/items/{id} — atualização parcial
func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	var req models.UpdateItemRequest
	if err := decodeAndValidate(w, r, &req); err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Monta query dinamicamente — só atualiza campos enviados
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.Quantity != nil {
		setClauses = append(setClauses, fmt.Sprintf("quantity = $%d", argIdx))
		args = append(args, *req.Quantity)
		argIdx++
	}
	if req.Unit != nil {
		setClauses = append(setClauses, fmt.Sprintf("unit = $%d", argIdx))
		args = append(args, *req.Unit)
		argIdx++
	}
	if req.ExpiresAt != nil {
		expiresAt, err := time.Parse("2006-01-02", *req.ExpiresAt)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Formato de data inválido. Use: AAAA-MM-DD")
			return
		}
		setClauses = append(setClauses, fmt.Sprintf("expires_at = $%d", argIdx))
		args = append(args, expiresAt)
		argIdx++
	}

	if len(setClauses) == 0 {
		respondError(w, http.StatusBadRequest, "Nenhum campo para atualizar")
		return
	}

	// Sempre atualiza updated_at
	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", argIdx))
	args = append(args, time.Now())
	argIdx++

	args = append(args, itemID, userID)

	setStr := ""
	for i, s := range setClauses {
		if i > 0 {
			setStr += ", "
		}
		setStr += s
	}

	query := fmt.Sprintf(
		`UPDATE pantry_items SET %s WHERE id = $%d AND user_id = $%d
		 RETURNING id, user_id, name, description, quantity, unit, expires_at, created_at, updated_at`,
		setStr, argIdx, argIdx+1,
	)

	var item models.PantryItem
	err = h.db.QueryRow(ctx, query, args...).Scan(
		&item.ID, &item.UserID, &item.Name, &item.Description,
		&item.Quantity, &item.Unit, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "Mantimento não encontrado")
		return
	}

	respondJSON(w, http.StatusOK, item)
}

// DELETE /api/v1/items/{id}
func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// WHERE user_id = impede deletar item de outro usuário
	result, err := h.db.Exec(ctx,
		"DELETE FROM pantry_items WHERE id = $1 AND user_id = $2", itemID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro ao deletar")
		return
	}
	if result.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "Mantimento não encontrado")
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204 — sucesso sem body
}

// GET /api/v1/items/expiring — notificações de vencimento
func (h *ItemHandler) GetExpiring(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.Query(ctx,
		`SELECT id, user_id, name, description, quantity, unit, expires_at, created_at, updated_at 
		 FROM pantry_items 
		 WHERE user_id = $1 AND expires_at <= NOW() + INTERVAL '7 days' AND expires_at >= NOW()
		 ORDER BY expires_at ASC`, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Erro ao buscar itens")
		return
	}
	defer rows.Close()

	notifications := make([]models.ExpiryNotification, 0)
	now := time.Now()

	for rows.Next() {
		var item models.PantryItem
		if err := rows.Scan(&item.ID, &item.UserID, &item.Name, &item.Description,
			&item.Quantity, &item.Unit, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
			continue
		}

		daysLeft := int(item.ExpiresAt.Sub(now).Hours() / 24)
		message := fmt.Sprintf("⚠️ %s vence em %d dia(s)!", item.Name, daysLeft)
		if daysLeft == 0 {
			message = fmt.Sprintf("🚨 %s vence HOJE!", item.Name)
		}

		notifications = append(notifications, models.ExpiryNotification{
			Item: item, DaysLeft: daysLeft, Message: message,
		})
	}

	respondJSON(w, http.StatusOK, notifications)
}

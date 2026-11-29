package users

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/yehtetaung/murmur/internal/platform/httpx"
)

func (h *Handler) target(w http.ResponseWriter, r *http.Request) (int64, bool) {
	var id int64
	err := h.db.QueryRow(r.Context(),
		`SELECT id FROM users WHERE handle = $1`,
		r.PathValue("handle")).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "user not found")
		return 0, false
	}
	if err != nil {
		httpx.ServerError(w, r, err)
		return 0, false
	}
	return id, true
}

func (h *Handler) Follow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)
	if !ok {
		return
	}

	if followee == ID(r.Context()) {
		httpx.Error(w, http.StatusBadRequest, "you can't follow yourself")
		return
	}

	_, err := h.db.Exec(r.Context(),
		`INSERT INTO follows (follower_id, followee_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		ID(r.Context()),
		followee)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Unfollow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)
	if !ok {
		return
	}
	_, err := h.db.Exec(r.Context(),
		`DELETE FROM follows WHERE follower_id = $1 AND followee_id = $2`,
		ID(r.Context()),
		followee)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package projects

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var posts, videos, media, integrations int
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM posts WHERE project_id = $1 AND deleted_at IS NULL`, id).Scan(&posts)
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM videos WHERE project_id = $1 AND deleted_at IS NULL`, id).Scan(&videos)
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM media WHERE project_id = $1 AND deleted_at IS NULL`, id).Scan(&media)
	h.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM integrations WHERE project_id = $1 AND deleted_at IS NULL`, id).Scan(&integrations)

	httperror.WriteJSON(w, http.StatusOK, map[string]int{
		"totalPosts":   posts,
		"totalVideos":  videos,
		"totalMedia":   media,
		"integrations": integrations,
	})
}

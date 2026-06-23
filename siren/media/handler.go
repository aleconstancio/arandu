package media

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

type Handler struct {
	repo    *Repository
	uploadDir string
}

func NewHandler(repo *Repository, uploadDir string) *Handler {
	return &Handler{repo: repo, uploadDir: uploadDir}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/upload", h.Upload)
	r.Delete("/{id}", h.Delete)
	return r
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	items, err := h.repo.List(r.Context(), orgID)
	if err != nil {
		httperror.SendInternalError(w, r, "MEDIA_LIST_FAILED", err, http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []Media{}
	}
	httperror.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Failed to parse multipart form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httperror.SendError(w, "VALIDATION_ERROR", "File is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if err := os.MkdirAll(h.uploadDir, 0755); err != nil {
		httperror.SendInternalError(w, r, "UPLOAD_DIR_FAILED", err, http.StatusInternalServerError)
		return
	}

	fileName := filepath.Base(header.Filename)
	if fileName == "." || fileName == ".." {
		httperror.SendError(w, "INVALID_FILENAME", "Invalid filename", http.StatusBadRequest)
		return
	}
	if len(fileName) > 255 {
		fileName = fileName[len(fileName)-255:]
	}
	destPath := filepath.Join(h.uploadDir, fileName)

	dest, err := os.Create(destPath)
	if err != nil {
		httperror.SendInternalError(w, r, "FILE_CREATE_FAILED", err, http.StatusInternalServerError)
		return
	}
	defer dest.Close()

	if _, err := io.Copy(dest, file); err != nil {
		httperror.SendInternalError(w, r, "FILE_WRITE_FAILED", err, http.StatusInternalServerError)
		return
	}

	url := "/uploads/" + fileName
	mimeType := header.Header.Get("Content-Type")
	size := int(header.Size)

	media, err := h.repo.Create(r.Context(), orgID, url, fileName, mimeType, size)
	if err != nil {
		httperror.SendInternalError(w, r, "MEDIA_CREATE_FAILED", err, http.StatusInternalServerError)
		return
	}
	httperror.WriteJSON(w, http.StatusCreated, media)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.repo.Delete(r.Context(), id); err != nil {
		httperror.SendError(w, "MEDIA_DELETE_FAILED", err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

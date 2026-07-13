package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"shortener/internal/domain"
	"shortener/internal/shortcode"
	"time"

	"github.com/go-chi/chi/v5"
)

type URLHandler struct {
	repo      domain.URLRepository
	cache     domain.URLCache
	log       *slog.Logger
	clickChan chan string
}

func NewURLHandler(repo domain.URLRepository, cache domain.URLCache, log *slog.Logger) *URLHandler {
	h := URLHandler{
		repo:      repo,
		cache:     cache,
		log:       log,
		clickChan: make(chan string, 100000),
	}
	go h.clickBatchWorker()
	return &h
}

type createURLRequest struct {
	OriginalURL string `json:"original_url"`
}

func (h *URLHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req createURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	url, err := url.ParseRequestURI(req.OriginalURL)
	if err != nil {
		http.Error(w, "invalid original url", http.StatusBadRequest)
		return
	}
	if url.Scheme != "http" && url.Scheme != "https" {
		http.Error(w, "invalid original url", http.StatusBadRequest)
		return
	}
	shortCode, err := shortcode.Generate(8)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	u := &domain.URL{
		ShortCode:   shortCode,
		OriginalURL: req.OriginalURL,
	}
	if err := h.repo.Create(r.Context(), u); err != nil {
		http.Error(w, "failed to create url", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(u)
}

func (h *URLHandler) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "shortCode")
	ctx := r.Context()
	var originalURL string
	cachedURL, err := h.cache.Get(ctx, code)
	if err == nil {
		originalURL = cachedURL
	} else if errors.Is(err, domain.ErrCacheMiss) {
		u, err := h.repo.GetByShortCode(ctx, code)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			h.log.Error("db get error", slog.String("error", err.Error()))
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		originalURL = u.OriginalURL

		go func(ctx context.Context, shortCode, originalURL string) {
			isPopular, err := h.cache.IsPopular(ctx, shortCode)
			if err != nil {
				h.log.Warn("failed to check popularity", slog.String("error", err.Error()))
				return
			}
			if isPopular {
				if err := h.cache.Set(ctx, shortCode, originalURL, 24*time.Hour); err != nil {
					h.log.Warn("failed to cache popular url", slog.String("error", err.Error()))
				} else {
					h.log.Info("url cached due to popularity", slog.String("code", shortCode))
				}
			}
		}(context.Background(), code, originalURL)
	} else {
		h.log.Error("redis fatal error", slog.String("error", err.Error()))
		u, err := h.repo.GetByShortCode(ctx, code)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			h.log.Error("db get error", slog.String("error", err.Error()))
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		originalURL = u.OriginalURL
	}
	select {
	case h.clickChan <- code:
	default:
		h.log.Warn("click channel full, dropped analytics for", slog.String("code", code))
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func (h *URLHandler) clickBatchWorker() {
	buffer := make(map[string]int)
	ticker := time.NewTicker(2 * time.Second)
	for {
		select {
		case code := <-h.clickChan:
			buffer[code]++

		case <-ticker.C:
			if len(buffer) == 0 {
				continue
			}

			snapshot := buffer
			buffer = make(map[string]int)

			for code, count := range snapshot {
				if err := h.repo.AddClicks(context.Background(), code, count); err != nil {
					h.log.Error("failed to flush clicks", slog.String("code", code), slog.String("error", err.Error()))
				}
			}
		}
	}
}

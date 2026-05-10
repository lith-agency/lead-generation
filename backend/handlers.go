package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type scrapeRequest struct {
	Source     string `json:"source"`
	Query      string `json:"query"`
	LiAt       string `json:"li_at,omitempty"`
	MaxResults int    `json:"maxResults,omitempty"`
}

func handlePostScrape(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req scrapeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Source != "maps" && req.Source != "linkedin" {
			jsonError(w, `source must be "maps" or "linkedin"`, http.StatusBadRequest)
			return
		}
		if req.Source == "linkedin" && len(req.LiAt) < 20 {
			jsonError(w, "li_at is required and must be at least 20 characters", http.StatusBadRequest)
			return
		}

		id := uuid.NewString()
		job := &Job{
			ID:         id,
			Status:     StatusPending,
			Source:     req.Source,
			Query:      req.Query,
			LiAt:       req.LiAt,
			MaxResults: req.MaxResults,
			Results:    []any{},
			CreatedAt:  time.Now().UTC(),
		}
		store.Add(job)
		slog.Info("job created", "jobId", id, "source", req.Source, "query", req.Query)

		go runJob(id, req, store)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"jobId": id})
	}
}

func handleGetScrape(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "jobId")
		view, ok := store.View(id)
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "job not found"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(view)
	}
}

// --- dispatch ---

func runJob(id string, req scrapeRequest, store *Store) {
	store.Update(id, func(j *Job) { j.Status = StatusRunning })
	slog.Info("job running", "jobId", id, "source", req.Source)

	var results []any
	var errMsg *string

	switch req.Source {
	case "maps":
		results, errMsg = runMapsJob(id, req)
	case "linkedin":
		results, errMsg = runLinkedInJob(id, req)
	}

	store.Update(id, func(j *Job) {
		if errMsg != nil {
			j.Status = StatusError
			j.ErrMsg = errMsg
		} else {
			j.Status = StatusDone
			j.Results = results
		}
	})

	finalStatus := StatusDone
	if errMsg != nil {
		finalStatus = StatusError
	}
	slog.Info("job finished", "jobId", id, "source", req.Source, "status", finalStatus)
}

func runMapsJob(id string, req scrapeRequest) ([]any, *string) {
	slog.Info("maps stub running", "jobId", id, "query", req.Query)
	time.Sleep(2 * time.Second)
	return []any{
		map[string]string{"name": "Placeholder Business", "address": "123 Main St"},
	}, nil
}

func runLinkedInJob(id string, req scrapeRequest) ([]any, *string) {
	// req.LiAt is available for auth but never logged
	slog.Info("linkedin stub running", "jobId", id, "query", req.Query, "li_at", "[redacted]")
	time.Sleep(2 * time.Second)
	return []any{
		map[string]string{"name": "Placeholder Profile", "title": "Placeholder Title"},
	}, nil
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

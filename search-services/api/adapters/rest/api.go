package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"

	"yadro.com/course/api/core"
)

func NewPingHandler(log *slog.Logger, pingers map[string]core.Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			repliesMap = make(map[string]string, len(pingers))
			mu         sync.Mutex
			wg         sync.WaitGroup
		)

		for name, pinger := range pingers {
			wg.Go(func() {
				if err := pinger.Ping(r.Context()); err != nil {
					log.Warn("pinger unavailable", "name", name, "error", err)
					mu.Lock()
					repliesMap[name] = "unavailable"
					mu.Unlock()
				} else {
					mu.Lock()
					repliesMap[name] = "ok"
					mu.Unlock()
				}
			})
		}

		wg.Wait()

		w.Header().Set("Content-Type", "application/json")

		err := json.NewEncoder(w).Encode(core.PingResponse{
			Replies: repliesMap,
		})
		if err != nil {
			log.Error("failed to encode json", "error", err)
		}
	}
}

func NewUpdateHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := updater.Update(r.Context()); err != nil {
			if errors.Is(err, core.ErrAlreadyExists) {
				w.WriteHeader(http.StatusAccepted)
				return
			}
			log.Error("failed to update", "error", err)
			http.Error(w, "failed to update", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func NewUpdateStatsHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats, err := updater.Stats(r.Context())
		if err != nil {
			log.Error("failed to get stats", "error", err)
			http.Error(w, "failed to get stats", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err = json.NewEncoder(w).Encode(stats); err != nil {
			log.Error("failed to encode json", "error", err)
		}
	}
}

func NewUpdateStatusHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status, err := updater.Status(r.Context())
		if err != nil {
			log.Error("failed to get status", "error", err)
			http.Error(w, "failed to get status", http.StatusInternalServerError)
			return
		}
	
		if err := json.NewEncoder(w).Encode(
			core.StatusResponse{Status: status},
			); err != nil {
				log.Error("failed to encode json", "error", err)
		}
	}
}

func NewDropHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := updater.Drop(r.Context())
		if err != nil {
			if errors.Is(err, core.ErrAlreadyExists) {
				log.Error("failed to drop db: update is running", "error", err)
				http.Error(w, "failed to drop db", http.StatusConflict)
			}
			log.Error("failed to drop db", "error", err)
			http.Error(w, "failed to drop db", http.StatusInternalServerError)
		}
	}
}

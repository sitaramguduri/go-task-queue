package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/sitaram/go-task-queue/internal/queue"
	"github.com/sitaram/go-task-queue/internal/store"
)

type Deps struct {
	Queue *queue.Queue
	Store *store.Memory
}

func Router(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	submit := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()
		body, _ := io.ReadAll(r.Body)

		id := randID(12)
		t := &store.Task{ID: id, Payload: body, Status: store.StatusPending}
		d.Store.Put(t)
		d.Queue.Push(t)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
	}
	mux.HandleFunc("/submit", submit)  // exact
	mux.HandleFunc("/submit/", submit) // trailing slash

	status := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/status/")
		if t, ok := d.Store.Get(id); ok {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(t)
			return
		}
		http.NotFound(w, r)
	}
	mux.HandleFunc("/status/", status)

	return mux
}

func randID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

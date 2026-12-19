package main

import (
	"crypto/rand"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	alphabet         = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	maxExpirySeconds = 365 * 24 * 60 * 60 // one year
)

var (
	store   *Store
	baseURL string // set in main from BASE_URL
)

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func newCode() string {
	b := make([]byte, 6)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

// validURL reports whether s is an absolute http or https URL with a host.
func validURL(s string) bool {
	u, err := url.ParseRequestURI(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func shorten(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL       string `json:"url"`
		ExpiresIn *int64 `json:"expires_in"` // seconds; omit for no expiry
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		reply(w, 400, map[string]string{"error": "invalid JSON body"})
		return
	}
	if !validURL(req.URL) {
		reply(w, 400, map[string]string{"error": "url must be a valid http or https URL"})
		return
	}
	var ttl time.Duration
	if req.ExpiresIn != nil {
		if *req.ExpiresIn < 1 || *req.ExpiresIn > maxExpirySeconds {
			reply(w, 400, map[string]string{"error": "expires_in must be between 1 and 31536000 seconds"})
			return
		}
		ttl = time.Duration(*req.ExpiresIn) * time.Second
	}
	for {
		code := newCode()
		ok, err := store.Add(code, req.URL, ttl)
		if err != nil {
			log.Println("save failed:", err)
			reply(w, 500, map[string]string{"error": "could not save"})
			return
		}
		if ok {
			reply(w, 201, map[string]string{"code": code, "short": baseURL + "/" + code})
			return
		}
	}
}

func redirect(w http.ResponseWriter, r *http.Request) {
	long, found, err := store.Get(r.PathValue("code"))
	if err != nil {
		log.Println("lookup failed:", err)
		reply(w, 500, map[string]string{"error": "could not look up link"})
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, long, http.StatusFound)
}

func health(w http.ResponseWriter, r *http.Request) {
	if err := store.Ping(); err != nil {
		log.Println("health check failed:", err)
		reply(w, 503, map[string]string{"status": "redis unreachable"})
		return
	}
	reply(w, 200, map[string]string{"status": "ok"})
}

func main() {
	port := getenv("PORT", "8080")
	baseURL = strings.TrimRight(getenv("BASE_URL", "http://localhost:"+port), "/")
	var err error
	store, err = NewStore(getenv("REDIS_URL", "redis://localhost:6379"))
	if err != nil {
		log.Fatal("invalid REDIS_URL: ", err)
	}
	if err := store.Ping(); err != nil {
		log.Fatal("redis unreachable: ", err)
	}
	http.HandleFunc("GET /health", health)
	http.HandleFunc("POST /shorten", shorten)
	http.HandleFunc("GET /{code}", redirect)
	log.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

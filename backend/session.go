package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

type session struct {
	csrf, role string
	id         int
	expires    time.Time
}

var mu sync.Mutex
var sessions = map[string]session{}

func cookie(w http.ResponseWriter, r *http.Request, k string) {
	http.SetCookie(w, &http.Cookie{Name: "TRIPVORASESSID", Value: k, Path: "/", MaxAge: 7200, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil})
}
func respond(w http.ResponseWriter, c int, m M) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(c)
	json.NewEncoder(w).Encode(m)
}

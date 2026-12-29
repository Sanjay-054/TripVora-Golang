package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"os"
	"strconv"
	"strings"
)

type M = map[string]any
type Q interface {
	Query(string, ...any) (*sql.Rows, error)
	Exec(string, ...any) (sql.Result, error)
}

var db *sql.DB

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func ck(e error) {
	if e != nil {
		panic(e)
	}
}

type failure struct {
	code int
	msg  string
}

func must(b bool, m string, c int) {
	if !b {
		panic(failure{c, m})
	}
}
func s(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
func n(v any) int     { f, _ := strconv.ParseFloat(s(v), 64); return int(f) }
func f(v any) float64 { x, _ := strconv.ParseFloat(s(v), 64); return x }
func rows(q Q, query string, args ...any) []M {
	r, e := q.Query(query, args...)
	ck(e)
	defer r.Close()
	cols, e := r.Columns()
	ck(e)
	out := []M{}
	for r.Next() {
		v := make([]any, len(cols))
		p := make([]any, len(cols))
		for i := range v {
			p[i] = &v[i]
		}
		ck(r.Scan(p...))
		m := M{}
		for i, k := range cols {
			if b, ok := v[i].([]byte); ok {
				m[k] = string(b)
			} else {
				m[k] = v[i]
			}
		}
		out = append(out, m)
	}
	ck(r.Err())
	return out
}
func row(q Q, t string, a ...any) M {
	r := rows(q, t, a...)
	if len(r) > 0 {
		return r[0]
	}
	return nil
}
func ex(q Q, t string, a ...any) int64 {
	r, e := q.Exec(t, a...)
	ck(e)
	id, _ := r.LastInsertId()
	return id
}
func hash(p string) string {
	b, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	ck(e)
	return string(b)
}
func match(h, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(strings.Replace(h, "$2y$", "$2a$", 1)), []byte(p)) == nil
}
func token() string { b := make([]byte, 32); _, e := rand.Read(b); ck(e); return hex.EncodeToString(b) }

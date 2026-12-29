package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	defer func() {
		if e := recover(); e != nil {
			if x, ok := e.(failure); ok {
				respond(w, x.code, M{"ok": false, "message": x.msg})
			} else {
				log.Print(e)
				respond(w, 500, M{"ok": false, "message": "Internal server error"})
			}
		}
	}()
	mu.Lock()
	defer mu.Unlock()
	k := ""
	if c, e := r.Cookie("TRIPVORASESSID"); e == nil {
		k = c.Value
	}
	for key, value := range sessions {
		if time.Now().After(value.expires) {
			delete(sessions, key)
		}
	}
	ss, ok := sessions[k]
	if !ok {
		k = token()
		ss = session{csrf: token(), expires: time.Now().Add(2 * time.Hour)}
		sessions[k] = ss
		cookie(w, r, k)
	}
	a := r.URL.Query().Get("action")
	reads := map[string]bool{"csrf": true, "me": true, "destinations": true, "attractions": true, "hotels": true, "vehicles": true, "my-trips": true, "invoice": true, "admin-stats": true, "admin-list": true}
	must((reads[a] && r.Method == "GET") || (!reads[a] && r.Method == "POST"), "Method not allowed", 405)
	if a == "csrf" {
		respond(w, 200, M{"ok": true, "csrf": ss.csrf})
		return
	}
	if r.Method != "GET" {
		must(subtle.ConstantTimeCompare([]byte(ss.csrf), []byte(r.Header.Get("X-CSRF-Token"))) == 1, "Invalid CSRF token", 403)
	}
	d := M{}
	if r.Method != "GET" {
		ck(json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&d))
	}
	g := r.URL.Query().Get
	id := func(role string) int { must(ss.role == role && ss.id > 0, "Login required", 401); return ss.id }
	out := M{"ok": true}
	status := 200
	switch a {
	case "register":
		name, phone, email, u, p, addr := strings.TrimSpace(s(d["name"])), regexp.MustCompile(`\D`).ReplaceAllString(s(d["phone"]), ""), strings.ToLower(strings.TrimSpace(s(d["email"]))), strings.TrimSpace(s(d["username"])), s(d["password"]), strings.TrimSpace(s(d["address"]))
		_, e := mail.ParseAddress(email)
		must(name != "" && len(phone) == 10 && e == nil && len(u) >= 4 && len(p) >= 8 && len(p) <= 72 && addr != "", "Invalid registration details", 422)
		must(row(db, "SELECT id FROM users WHERE email=? OR username=?", email, u) == nil, "Email or username already exists", 409)
		tx, e := db.Begin()
		ck(e)
		defer tx.Rollback()
		uid := ex(tx, "INSERT INTO users(name,phone,email,username,password_hash,address) VALUES(?,?,?,?,?,?)", name, phone, email, u, hash(p), addr)
		v, e := rand.Int(rand.Reader, big.NewInt(900000))
		ck(e)
		otp := fmt.Sprint(v.Int64() + 100000)
		ex(tx, "INSERT INTO otp_tokens(user_id,otp_hash,expires_at) VALUES(?,?,DATE_ADD(NOW(),INTERVAL 10 MINUTE))", uid, hash(otp))
		ck(tx.Commit())
		out["user_id"] = uid
		out["message"] = "Account created. Use development OTP when enabled; configure email for production."
		out["dev_otp"] = nil
		if env("APP_ENV", "local") == "local" && env("MAIL_MODE", "dev") == "dev" {
			out["dev_otp"] = otp
		}
		status = 201
	case "verify-otp":
		uid, otp := n(d["user_id"]), s(d["otp"])
		must(uid > 0 && regexp.MustCompile(`^[0-9]{6}$`).MatchString(otp), "Invalid OTP", 422)
		tx, e := db.Begin()
		ck(e)
		defer tx.Rollback()
		v := row(tx, "SELECT *,expires_at>=NOW() valid FROM otp_tokens WHERE user_id=? ORDER BY id DESC LIMIT 1 FOR UPDATE", uid)
		must(v != nil, "OTP not found", 404)
		must(v["used_at"] == nil, "OTP already used", 409)
		must(n(v["valid"]) == 1, "OTP expired", 410)
		must(n(v["attempts"]) < 5, "Too many attempts", 429)
		if !match(s(v["otp_hash"]), otp) {
			ex(tx, "UPDATE otp_tokens SET attempts=attempts+1 WHERE id=?", v["id"])
			ck(tx.Commit())
			must(false, "Incorrect OTP", 422)
		}
		ex(tx, "UPDATE otp_tokens SET used_at=NOW() WHERE id=?", v["id"])
		ex(tx, "UPDATE users SET email_verified_at=NOW() WHERE id=?", uid)
		ck(tx.Commit())
		out["message"] = "Email verified. Please login."
	case "login", "admin-login":
		role := "user"
		identity := strings.TrimSpace(s(d["identity"]))
		if a == "admin-login" {
			role = "admin"
			identity = strings.TrimSpace(s(d["username"]))
		}
		p := s(d["password"])
		must(identity != "" && p != "", "Enter login credentials", 422)
		var u M
		if role == "admin" {
			u = row(db, "SELECT * FROM admins WHERE username=?", identity)
		} else {
			u = row(db, "SELECT * FROM users WHERE username=? OR email=? LIMIT 1", identity, identity)
		}
		must(u != nil && match(s(u["password_hash"]), p), "Invalid credentials", 401)
		if role == "user" {
			must(u["email_verified_at"] != nil, "Verify email before login", 403)
		}
		delete(sessions, k)
		k = token()
		ss.expires = time.Now().Add(2 * time.Hour)
		ss.role = role
		ss.id = n(u["id"])
		sessions[k] = ss
		cookie(w, r, k)
		delete(u, "password_hash")
		out["user"] = u
	case "logout":
		delete(sessions, k)
		k = token()
		sessions[k] = session{csrf: ss.csrf, expires: time.Now().Add(2 * time.Hour)}
		cookie(w, r, k)
	case "me":
		role := ss.role
		uid := id(role)
		table := "users"
		if role == "admin" {
			table = "admins"
		}
		u := row(db, "SELECT id,name,username FROM "+table+" WHERE id=?", uid)
		must(u != nil, "Account not found", 401)
		out["role"] = role
		out["user"] = u
	case "destinations":
		out["items"] = rows(db, "SELECT * FROM destinations ORDER BY name")
	case "attractions", "hotels", "vehicles":
		tail := " ORDER BY name"
		if a == "hotels" {
			tail = " AND active=1 ORDER BY price_per_night"
		}
		if a == "vehicles" {
			tail = " AND active=1 ORDER BY vehicle_type"
		}
		items := rows(db, "SELECT * FROM "+a+" WHERE destination_id=?"+tail, n(g("destination_id")))
		if a != "attractions" {
			for _, item := range items {
				start, end := g("start_date"), g("end_date")
				if a == "hotels" {
					c := row(db, "SELECT COUNT(*) c FROM trips WHERE hotel_id=? AND status='booked' AND start_date<? AND end_date>?", item["id"], end, start)
					remaining := max(0, n(item["rooms_total"])-n(c["c"]))
					item["rooms_available"] = remaining
					item["available"] = remaining > 0
				} else {
					c := row(db, "SELECT COUNT(*) c FROM trips WHERE vehicle_id=? AND status='booked' AND start_date<=? AND end_date>=?", item["id"], end, start)
					item["available"] = n(c["c"]) == 0
				}
			}
		}
		out["items"] = items
	case "quote", "book":
		out = quote(d, id("user"), a == "book")
		if a == "book" {
			status = 201
		}
	case "itinerary":
		id("user")
		days := max(1, min(60, n(d["days"])))
		plan := make([][]M, days)
		for i := range plan {
			plan[i] = []M{}
		}
		i := 0
		for _, v := range rows(db, "SELECT id,name,duration_minutes FROM attractions WHERE destination_id=? ORDER BY id", n(d["destination_id"])) {
			if ids(d)[n(v["id"])] {
				plan[i%days] = append(plan[i%days], v)
				i++
			}
		}
		out["days"] = plan
	case "my-trips":
		out["items"] = rows(db, "SELECT t.*,d.name destination_name,h.name hotel_name,v.name vehicle_name FROM trips t JOIN destinations d ON d.id=t.destination_id LEFT JOIN hotels h ON h.id=t.hotel_id LEFT JOIN vehicles v ON v.id=t.vehicle_id WHERE t.user_id=? ORDER BY t.id DESC", id("user"))
	case "invoice":
		v := row(db, "SELECT t.*,u.name customer_name,u.email,u.phone,u.address,d.name destination_name,h.name hotel_name,v.name vehicle_name FROM trips t JOIN users u ON u.id=t.user_id JOIN destinations d ON d.id=t.destination_id LEFT JOIN hotels h ON h.id=t.hotel_id LEFT JOIN vehicles v ON v.id=t.vehicle_id WHERE t.id=? AND t.user_id=?", n(g("id")), id("user"))
		must(v != nil, "Invoice not found", 404)
		v["attractions"] = rows(db, "SELECT a.name,a.entry_price FROM trip_attractions ta JOIN attractions a ON a.id=ta.attraction_id WHERE ta.trip_id=?", v["id"])
		out["invoice"] = v
	case "demo-pay":
		must(env("APP_ENV", "local") == "local" && env("DEMO_PAYMENT", "1") == "1", "Demo payments disabled", 403)
		ex(db, "UPDATE trips SET payment_status='paid' WHERE id=? AND user_id=? AND status='booked'", n(d["trip_id"]), id("user"))
		out["message"] = "DEMO payment recorded (no real money charged)"
	case "admin-stats":
		id("admin")
		out["stats"] = row(db, "SELECT COUNT(*) bookings,COALESCE(SUM(CASE WHEN payment_status='paid' THEN total ELSE 0 END),0) revenue FROM trips")
		for k, t := range map[string]string{"customers": "users", "vehicles": "vehicles", "hotels": "hotels"} {
			out[k] = row(db, "SELECT COUNT(*) total FROM "+t)["total"]
		}
	case "admin-list":
		id("admin")
		t := g("table")
		must(fields[t] != nil || t == "users" || t == "trips" || t == "reviews", "Invalid table", 422)
		v := rows(db, "SELECT * FROM "+t+" ORDER BY id DESC LIMIT 200")
		for _, m := range v {
			delete(m, "password_hash")
		}
		out["items"] = v
	case "admin-save":
		id("admin")
		t := s(d["table"])
		must(fields[t] != nil, "Invalid table", 422)
		cols, marks, sets := []string{}, []string{}, []string{}
		args := []any{}
		for _, k := range fields[t] {
			if v, ok := d[k]; ok {
				cols = append(cols, k)
				marks = append(marks, "?")
				sets = append(sets, k+"=?")
				args = append(args, v)
			}
		}
		must(len(cols) > 0, "No fields", 422)
		uid := int64(n(d["id"]))
		if uid > 0 {
			ex(db, "UPDATE "+t+" SET "+strings.Join(sets, ",")+" WHERE id=?", append(args, uid)...)
		} else {
			uid = ex(db, "INSERT INTO "+t+"("+strings.Join(cols, ",")+") VALUES("+strings.Join(marks, ",")+")", args...)
		}
		out["id"] = uid
	case "admin-delete":
		id("admin")
		t := s(d["table"])
		must(fields[t] != nil, "Invalid table", 422)
		uid := n(d["id"])
		must(uid > 0, "Invalid ID", 422)
		q := "DELETE FROM " + t
		if t == "hotels" || t == "vehicles" {
			q = "UPDATE " + t + " SET active=0"
		}
		ex(db, q+" WHERE id=?", uid)
	default:
		must(false, "Unknown API action", 404)
	}
	respond(w, status, out)
}

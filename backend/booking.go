package main

import (
	"database/sql"
	"math"
	"time"
)

func quote(d M, uid int, save bool) M {
	dest, people, h, v := n(d["destination_id"]), n(d["people"]), n(d["hotel_id"]), n(d["vehicle_id"])
	start, end := s(d["start_date"]), s(d["end_date"])
	a, e := time.Parse("2006-01-02", start)
	b, e2 := time.Parse("2006-01-02", end)
	must(e == nil && e2 == nil && !b.Before(a) && start >= time.Now().Format("2006-01-02"), "Invalid travel dates", 422)
	days := int(b.Sub(a).Hours()/24) + 1
	must(days <= 60 && people >= 1 && people <= 20, "Trip duration or people out of range", 422)
	var q Q = db
	var tx *sql.Tx
	if save {
		tx, e = db.Begin()
		ck(e)
		defer tx.Rollback()
		q = tx
	}
	lock := ""
	if save {
		lock = " FOR UPDATE"
	}
	must(row(q, "SELECT id FROM destinations WHERE id=?"+lock, dest) != nil, "Destination not found", 422)
	selected := ids(d)
	must(len(selected) <= 30, "Too many attractions", 422)
	at, ht, vt := 0.0, 0.0, 0.0
	for i := range selected {
		r := row(q, "SELECT entry_price FROM attractions WHERE destination_id=? AND id=?", dest, i)
		must(r != nil, "Invalid attraction selection", 422)
		at += f(r["entry_price"]) * float64(people)
	}
	if h != 0 {
		r := row(q, "SELECT * FROM hotels WHERE id=? AND destination_id=? AND active=1", h, dest)
		must(r != nil, "Hotel not available", 422)
		c := row(q, "SELECT COUNT(*) c FROM trips WHERE hotel_id=? AND status='booked' AND start_date<? AND end_date>?", h, end, start)
		must(n(c["c"]) < n(r["rooms_total"]), "Hotel sold out for dates", 409)
		ht = math.Round(float64(days-1)*f(r["price_per_night"])*100) / 100
	}
	helmet := d["helmet"] == true || n(d["helmet"]) != 0
	if v != 0 {
		r := row(q, "SELECT * FROM vehicles WHERE id=? AND destination_id=? AND active=1", v, dest)
		must(r != nil, "Vehicle not available", 422)
		c := row(q, "SELECT COUNT(*) c FROM trips WHERE vehicle_id=? AND status='booked' AND start_date<=? AND end_date>=?", v, end, start)
		must(n(c["c"]) == 0, "Vehicle already booked for these dates", 409)
		vt = math.Round(float64(days)*f(r["price_per_day"])*100) / 100
		if helmet && s(r["vehicle_type"]) == "bike" {
			vt += 50 * float64(days)
		}
	}
	total := at + ht + vt
	out := M{"ok": true, "days": days, "nights": days - 1, "attractions_total": at, "hotel_total": ht, "vehicle_total": vt, "total": total}
	if save {
		tid := ex(q, "INSERT INTO trips(user_id,destination_id,start_date,end_date,people,hotel_id,vehicle_id,helmet,attractions_total,hotel_total,vehicle_total,total) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", uid, dest, start, end, people, nullable(h), nullable(v), helmet, at, ht, vt, total)
		for i := range selected {
			ex(q, "INSERT INTO trip_attractions(trip_id,attraction_id) VALUES(?,?)", tid, i)
		}
		ck(tx.Commit())
		out["trip_id"] = tid
	}
	return out
}

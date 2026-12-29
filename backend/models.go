package main

var fields = map[string][]string{"destinations": {"name", "description", "image_url"}, "attractions": {"destination_id", "name", "description", "image_url", "entry_price", "duration_minutes"}, "hotels": {"destination_id", "name", "description", "image_url", "rating", "price_per_night", "rooms_total", "active"}, "vehicles": {"destination_id", "name", "vehicle_type", "registration_number", "image_url", "price_per_day", "active"}}

func ids(d M) map[int]bool {
	m := map[int]bool{}
	if a, ok := d["attraction_ids"].([]any); ok {
		for _, v := range a {
			m[n(v)] = true
		}
	}
	return m
}
func nullable(i int) any {
	if i == 0 {
		return nil
	}
	return i
}

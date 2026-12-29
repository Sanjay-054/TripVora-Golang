# TripVora — Angular + Go + MySQL

## Windows setup
Install Go 1.23+, Node.js LTS and MySQL (XAMPP MySQL is fine). Apache is only needed if using phpMyAdmin. Extract anywhere.

1. Import `database/schema.sql` using phpMyAdmin for a fresh database. Back up existing data first; do not reimport if already using the original database.
2. Open PowerShell in `backend` and run:

```powershell
$env:DB_PORT="4309"
go mod tidy
go run .
```

Use port 3306 instead if that is your MySQL port. Other defaults: DB_HOST=127.0.0.1, DB_NAME=tripvora, DB_USER=root, DB_PASS empty. Set environment variables as needed. Go listens on port 8080.

3. In a second PowerShell window in `frontend`:

```powershell
npm install
npm start
```

Open http://localhost:4200.

4. To create an admin, in another terminal in `backend` (with the same DB environment):

```powershell
go run . create-admin admin "ChooseAStrongUniquePassword123!"
```

5. Register, enter the displayed development OTP, and log in. Demo payments do not charge money.

Sessions are held in Go process memory and reset on restart. Only development OTP delivery is implemented; real email requires integration. Passwords use bcrypt (maximum 72 bytes). The backend is formatted but compilation and live database tests could not be completed in the offline conversion environment. Run `go mod tidy` and `go test ./...` locally to verify dependencies and compilation.

## Features
- Angular 19 frontend, responsive premium navy/gold interface; TypeScript HTTP service and session-based login.
- Go HTTP handlers, database/sql, and trip pricing functions.
- Parameterized MySQL queries.
- Secure password hashes, OTP hashes, OTP expiry/attempts/single-use, session regeneration, CSRF protection, role checks.
- Destination, attractions, hotels, vehicles, trip booking, booking history, demo payment, printable invoice.
- Admin login, management tables, add/edit/deactivate hotels/vehicles, destinations/attractions, customer and trip visibility, business overview.

## Important development limitations
- **Not a real hotel reservation platform:** sample hotels and inventory; one room per booking; no external hotel provider connection.
- **Not a real payment integration:** demo payment action is intentionally blocked when `APP_ENV` is not `local`.
- **Not real email by default:** local development OTP is displayed on screen; configure an authenticated SMTP provider and remove OTP disclosure for production.
- Hotel availability is based on date overlap and total rooms; vehicle overlap is prevented. Database-level transaction serialization is used for booking, but high-scale deployments require additional operational safeguards.
- Itinerary is a simple distribution of selected attractions across days; real routing, opening hours, ferry availability and map integrations are future work.
- Prices and ratings in seed data are demo figures. Real attraction fees and hotel rates must be verified.
- Admin delete for hotels/vehicles deactivates them, preserving booking history. Deleting destinations/attractions referenced by bookings is restricted by foreign keys.
- Before any public deployment: configure HTTPS, real SMTP, payment provider/webhook verification, production environment variables, secrets, server access restrictions, rate limiting, security testing and backup/restore.

## Useful URLs
- Angular UI: `http://localhost:4200`
- API test: `http://127.0.0.1:8080/api?action=destinations`
- phpMyAdmin: `http://localhost/phpmyadmin/`

## Existing RideRent data
This project creates a **new** `tripvora` database; it does not automatically migrate the earlier `vehicle_rental` database. Back up your old database before changing anything. Customer/admin accounts must be registered or migrated explicitly.

## Upgrade notes
Customer navigation now includes Hotels, Vehicles and Generate Plan. Choose a destination and dates first. Catalogs share the current trip state and query date-specific inventory. Review the quote, generate the schematic animated itinerary, then confirm and pay in demo mode. The hotel and vehicle reference projects informed catalog cards and filtering; their separate accounts and databases are not imported. Existing TripVora sample inventory is retained; generic local illustrations appear where no image URL exists. The Go backend is split into six files in one package; run `go run .`, not `go run main.go`.

Verification: Go formatting succeeded. Go dependency downloads failed because network access was unavailable; Go compilation, Angular compilation and MySQL integration are not verified. No production readiness claim. Navigation uses separate views, not URL routes. Remaining work includes real hotel room types, detailed amenities/reviews, actual route data, reservation expiry, login rate limiting and concurrency improvements. Payment and OTP remain demo only.

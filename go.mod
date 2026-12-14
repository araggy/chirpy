module github.com/araggy/chirpy

go 1.27.2

require (
	// required by sqlc's generated out files
	github.com/google/uuid v1.6.0
	// .env file operations
	github.com/joho/godotenv v1.5.1
	// a Postgres driver so program can communicate with database
	github.com/lib/pq v1.12.3
)

require (
	github.com/alexedwards/argon2id v1.0.0 // indirect
	golang.org/x/crypto v0.14.0 // indirect
	golang.org/x/sys v0.13.0 // indirect
)

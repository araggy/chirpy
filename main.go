package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/araggy/chirpy/helpers"
	"github.com/araggy/chirpy/internal/auth"
	"github.com/araggy/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	/*
		The atomic.Int32 type is a really cool standard-library type that allows us to safely increment
		and read an integer value across multiple goroutines (HTTP requests)
	*/
	fileServerHits atomic.Int32
	db             *database.Queries
}

type parameters struct {
	Body     string    `json:"body,omitempty"`
	Email    string    `json:"email,omitempty"`
	Password string    `json:"password,omitempty"`
	UserID   uuid.UUID `json:"user_id,omitempty"`
}

type returnVals struct {
	Error string `json:"error,omitempty"`
	Body  string `json:"body,omitempty"`
	// User fields
	ID        uuid.UUID `json:"id,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	Email     string    `json:"email,omitempty"`
	// Chirp fields
	UserID uuid.UUID `json:"user_id,omitempty"`
}

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

// apiConfig Struct Middleware interface (method) to increment fileServerHits
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		log.Println("Adding one to file server hits..")
		cfg.fileServerHits.Add(1)
		next.ServeHTTP(writer, req)
	})
}

// apiConfig Struct Middleware interface (method) to display fileServerHits in response body
func (cfg *apiConfig) middlewareMetricsDis(writer http.ResponseWriter, req *http.Request) {
	log.Println("Serving admin html..")
	writer.Header().Set("Content-Type", "text/html")
	writer.Write([]byte(fmt.Sprintf(`<html>
		<body>
			<h1>Welcome, Chirpy Admin</h1>
			<p>Chirpy has been visited %d times!</p>
		</body>
</html>`, cfg.fileServerHits.Load())))

}

// apiConfig Struct Middleware interface (method) to reset fileServerHits
func (cfg *apiConfig) middlewareMetricsRes(writer http.ResponseWriter, req *http.Request) {
	log.Println("Resetting metrics..")
	hitsZeroMsg := fmt.Sprintf("Hits reset to zero\n")
	writer.Write([]byte(hitsZeroMsg))
	cfg.fileServerHits.Store(0)
}

// API healthz
func handlerReadiness(writer http.ResponseWriter, req *http.Request) {
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(http.StatusOK) // 200
	writer.Write([]byte(http.StatusText(http.StatusOK)))
}

func (cfg *apiConfig) createUser(writer http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		log.Printf("Error decoding parameters: %s\n", err)
		helpers.RespondWithBody(writer, 500)
		return
	}

	if params.Email == "" || params.Password == "" {
		log.Println("All user fields are required")
		code := 400
		helpers.RespondWithBody(writer, code)
		return
	}

	hashPw, err := auth.HashPassword(params.Password)

	if err != nil {
		log.Printf("Error hashing PW: %s\n", err)
		helpers.RespondWithBody(writer, 500)
	}

	ctx := req.Context()
	userParams := database.CreateUserParams{Email: params.Email, HashedPassword: hashPw}
	dbUser, err := cfg.db.CreateUser(ctx, userParams)

	if err != nil {
		log.Printf("Error creating user: %s\n", err)
		code := 500
		helpers.RespondWithBody(writer, code)
		return
	}

	newUser := User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	}

	helpers.RespondWithJSON(writer, 201, newUser)
	log.Printf("Created user with email: %s\n", newUser.Email)
}

func (cfg *apiConfig) truncateUser(writer http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	platform := os.Getenv("PLATFORM")

	if platform == "dev" {
		err := cfg.db.TruncateUser(ctx)

		if err != nil {
			log.Printf("Error in performing db operation %s\n", err)
			return
		}

		helpers.RespondWithBody(writer, 200)
		log.Println("Truncated users table")
	} else {
		helpers.RespondWithBody(writer, 403)
		log.Println("Admin not authenticated for db operation")
	}

}

func (cfg *apiConfig) createChirp(writer http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		log.Printf("Error decoding parameters: %s\n", err)
		helpers.RespondWithBody(writer, 500)
		return
	}

	// params is a struct with data populated successfully at this point

	// Validates chirp length
	reqBodyLen := len(params.Body)
	if reqBodyLen > 140 {
		log.Printf("Request body is over 140 characters. Received %d characters which is an invalid chirp\n", reqBodyLen)
		helpers.RespondWithError(writer, 400, returnVals{Error: "Invalid chirp is over 140 characters"})
		return
	}

	// Validate chirp
	log.Printf("Request body is 140 character or less, valid. Received %d characters\n", reqBodyLen)
	cleanBody := helpers.CensorProfane(params.Body)

	ctx := req.Context()
	dbChirpParams := database.CreateChirpParams{Body: cleanBody, UserID: params.UserID}
	dbChirp, err := cfg.db.CreateChirp(ctx, dbChirpParams)

	if err != nil {
		log.Printf("Error creating chirp: %s\n", err)
		code := 500
		helpers.RespondWithBody(writer, code)
		return
	}

	newChirp := Chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	}

	helpers.RespondWithJSON(writer, 201, newChirp)
	return
}

func (cfg *apiConfig) getChirps(writer http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	dbChirps, err := cfg.db.GetChirps(ctx)

	if err != nil {
		log.Printf("Error in retrieving chirps: %s\n", err)
		code := 500
		helpers.RespondWithBody(writer, code)
		return
	}

	chirps := []Chirp{}

	for _, dbChirp := range dbChirps {
		chirp := Chirp{
			ID:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			Body:      dbChirp.Body,
			UserID:    dbChirp.UserID,
		}
		chirps = append(chirps, chirp)
	}

	helpers.RespondWithJSON(writer, 200, chirps)
	log.Printf("Returned %d chirps", len(chirps))
}

func (cfg *apiConfig) getChirp(writer http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	chirpID, err := uuid.Parse(req.PathValue("chirpID"))

	if err != nil {
		log.Printf("Failed to parse ID given: %s\n", err)
		code := 400
		helpers.RespondWithBody(writer, code)
		return
	}

	dbChirp, err := cfg.db.GetChirp(ctx, chirpID)

	if err != nil {
		log.Printf("Chirp ID not found: %s\n", err)
		helpers.RespondWithBody(writer, 404)
		return
	}

	chirp := Chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	}

	helpers.RespondWithJSON(writer, 200, chirp)
	log.Printf("Returned chirp with UUID: %s", chirp.ID)
}

func (cfg *apiConfig) userLogin(writer http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		log.Printf("Error decoding parameters: %s\n", err)
		helpers.RespondWithBody(writer, 500)
		return
	}

	if params.Email == "" || params.Password == "" {
		log.Println("All user fields are required")
		code := 400
		helpers.RespondWithBody(writer, code)
		return
	}

	ctx := req.Context()
	dbUser, err := cfg.db.GetUser(ctx, params.Email)

	if err != nil {
		log.Printf("User not found: %s\n", err)
		helpers.RespondWithBody(writer, 404)
		return
	}

	matched, err := auth.CheckPasswordHash(params.Password, dbUser.HashedPassword)

	if err != nil {
		log.Printf("Incorrect password: %s\n", err)
		helpers.RespondWithBody(writer, 401)
		return
	}

	if matched {
		log.Println("Login successful")
		user := User{
			ID:        dbUser.ID,
			CreatedAt: dbUser.CreatedAt,
			UpdatedAt: dbUser.UpdatedAt,
			Email:     dbUser.Email,
		}

		helpers.RespondWithJSON(writer, 200, user)
	} else {
		log.Println("Login invalid")
		helpers.RespondWithBody(writer, 401)
	}

}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)

	if err != nil {
		log.Printf("Error in establishing connection to database %s\n", err)
		return
	}

	const filePathRoot = "."
	const port = "8080"

	dbQueries := database.New(db)

	apiCfg := apiConfig{db: dbQueries}

	mux := http.NewServeMux()

	// Increments metrics by one each app endpoint hit
	mux.Handle("/app", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(filePathRoot)))))

	mux.HandleFunc("GET /api/healthz", handlerReadiness)

	// Metrics Display Handler
	mux.HandleFunc("GET /admin/metrics", apiCfg.middlewareMetricsDis) // Display metrics

	// Truncates User Table
	mux.HandleFunc("POST /admin/reset", apiCfg.truncateUser) // Truncates users db table

	// Create User Handler
	mux.HandleFunc("POST /api/users", apiCfg.createUser)

	// Create Chirp Handler
	mux.HandleFunc("POST /api/chirps", apiCfg.createChirp)

	// Get Chirps Handler
	mux.HandleFunc("GET /api/chirps", apiCfg.getChirps)

	// Get Chirp
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.getChirp)

	// Login
	mux.HandleFunc("POST /api/login", apiCfg.userLogin)

	// Server def
	server := http.Server{
		Addr:    ":" + port,
		Handler: mux}

	log.Printf("Serving files from %s on port %s\n", filePathRoot, port)
	log.Fatal(server.ListenAndServe())
}

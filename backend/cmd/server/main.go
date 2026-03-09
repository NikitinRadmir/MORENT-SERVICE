package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"morent-backend/internal/config"
	"morent-backend/internal/di"
	gqlschema "morent-backend/internal/graphql"
	"morent-backend/internal/handlers"
	"morent-backend/internal/migrations"
	"morent-backend/internal/seed"
	"morent-backend/internal/server"
	"morent-backend/internal/service"
)

func main() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)

	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatal("Ошибка загрузки конфигурации:", err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Ошибка получения sql.DB:", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("Ошибка ping БД:", err)
	}
	log.Println("Подключение к БД установлено")

	if err := migrations.RunMigrations(db); err != nil {
		log.Fatal("Ошибка выполнения миграций:", err)
	}

	if len(os.Args) > 1 && os.Args[1] == "seed" {
		if err := seed.RunSeed(db); err != nil {
			log.Fatal("Ошибка выполнения seed:", err)
		}
	}

	container, err := di.NewContainer(cfg, db)
	if err != nil {
		log.Fatal("Ошибка инициализации контейнера DI:", err)
	}

	// ---- GraphQL схема и хендлер ----
	schema, err := gqlschema.NewSchema(container)
	if err != nil {
		log.Fatal("Ошибка инициализации GraphQL схемы:", err)
	}

	groups := []server.RouteGroup{
		// --- Cars (новый формат с "/:id") ---
		{
			Prefix: "/cars",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "/", Handler: container.CarHandler.GetAll},
				{Method: http.MethodGet, Path: "/:id", Handler: container.CarHandler.GetById},
				{Method: http.MethodGet, Path: "/filtered", Handler: container.CarHandler.GetFiltered},
				{Method: http.MethodPost, Path: "/", Handler: container.CarHandler.CreateCar},
				{Method: http.MethodPut, Path: "/:id", Handler: container.CarHandler.UpdateCar},
				{Method: http.MethodDelete, Path: "/:id", Handler: container.CarHandler.DeleteCar},
			},
		},
		// Старые роуты для совместимости с фронтом
		{
			Prefix: "/Cars",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "/GetAll", Handler: container.CarHandler.GetAll},
				{Method: http.MethodGet, Path: "/GetById/", Handler: container.CarHandler.GetById},
				{Method: http.MethodGet, Path: "/GetFiltered", Handler: container.CarHandler.GetFiltered},
				{Method: http.MethodPost, Path: "/Create", Handler: container.CarHandler.CreateCar},
				{Method: http.MethodPut, Path: "/Update/", Handler: container.CarHandler.UpdateCar},
				{Method: http.MethodDelete, Path: "/Delete/", Handler: container.CarHandler.DeleteCar},
			},
		},

		// --- Comments ---
		{
			Prefix: "/comments",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "/:carId", Handler: container.CommentHandler.GetCarComments},
				{Method: http.MethodPost, Path: "/", Handler: container.CommentHandler.CreateComment},
				{Method: http.MethodPut, Path: "/:id", Handler: container.CommentHandler.UpdateComment},
				{Method: http.MethodDelete, Path: "/:id", Handler: container.CommentHandler.DeleteComment},
			},
		},
		// Старые роуты 
		{
			Prefix: "/Comments",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "/GetCarComments/", Handler: container.CommentHandler.GetCarComments},
				{Method: http.MethodPost, Path: "/Create", Handler: container.CommentHandler.CreateComment},
				{Method: http.MethodPut, Path: "/Update/", Handler: container.CommentHandler.UpdateComment},
				{Method: http.MethodDelete, Path: "/Delete/", Handler: container.CommentHandler.DeleteComment},
			},
		},

		// --- Auth  ---
		{
			Prefix: "/auth",
			Routes: []server.Route{
				{Method: http.MethodPost, Path: "/register", Handler: container.AuthHandler.Register},
				{Method: http.MethodPost, Path: "/login", Handler: container.AuthHandler.Login},
				{Method: http.MethodGet, Path: "/profile", Handler: container.AuthHandler.Profile},
				{Method: http.MethodPut, Path: "/profile", Handler: container.AuthHandler.UpdateProfile},
				{Method: http.MethodPut, Path: "/password", Handler: container.AuthHandler.ChangePassword},
			},
		},
		// Старые Auth-роуты
		{
			Prefix: "/Auth",
			Routes: []server.Route{
				{Method: http.MethodPost, Path: "/Register", Handler: container.AuthHandler.Register},
				{Method: http.MethodPost, Path: "/Login", Handler: container.AuthHandler.Login},
				{Method: http.MethodGet, Path: "/Profile", Handler: container.AuthHandler.Profile},
				{Method: http.MethodPut, Path: "/Profile", Handler: container.AuthHandler.UpdateProfile},
				{Method: http.MethodPut, Path: "/Password", Handler: container.AuthHandler.ChangePassword},
			},
		},

		// --- Favorites ---
		{
			Prefix: "/favorites",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "/", Handler: container.FavoriteHandler.List},
				{Method: http.MethodPost, Path: "/", Handler: container.FavoriteHandler.Add},
				{Method: http.MethodDelete, Path: "/:carId", Handler: container.FavoriteHandler.Remove},
			},
		},
		// Старые Favorites-роуты
		{
			Prefix: "/Favorites",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "", Handler: container.FavoriteHandler.List},
				{Method: http.MethodPost, Path: "", Handler: container.FavoriteHandler.Add},
				{Method: http.MethodDelete, Path: "/", Handler: container.FavoriteHandler.Remove},
			},
		},

		// --- Rentals ---
		{
			Prefix: "/rentals",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "/", Handler: container.RentalHandler.List},
				{Method: http.MethodPost, Path: "/", Handler: container.RentalHandler.Create},
				{Method: http.MethodGet, Path: "/car/:id", Handler: container.RentalHandler.BookedDates},
			},
		},
		// Старые Rentals-роуты
		{
			Prefix: "/Rentals",
			Routes: []server.Route{
				{Method: http.MethodGet, Path: "", Handler: container.RentalHandler.List},
				{Method: http.MethodPost, Path: "", Handler: container.RentalHandler.Create},
				{Method: http.MethodGet, Path: "/Car/", Handler: container.RentalHandler.BookedDates},
			},
		},

		// --- Media ---
		{
			Prefix: "/media",
			Routes: []server.Route{
				{Method: http.MethodPost, Path: "/upload", Handler: container.MediaHandler.Upload},
			},
		},
		{
			Prefix: "/Media",
			Routes: []server.Route{
				{Method: http.MethodPost, Path: "/Upload", Handler: container.MediaHandler.Upload},
			},
		},
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodOptions {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"morent-backend"}`))
	}))

	mux.HandleFunc("/swagger.json", enableCORS(server.SwaggerJSON))
	mux.HandleFunc("/swagger", enableCORS(server.SwaggerUI))
	mux.HandleFunc("/swagger/", enableCORS(server.SwaggerUI))

	// GraphQL endpoint
	mux.HandleFunc("/graphql", enableCORS(handlers.NewGraphQLHandler(schema)))

	server.RegisterRouteGroupsToMux(mux, groups, enableCORS)

	adminOnly := func(h http.HandlerFunc) http.HandlerFunc {
		return enableCORS(withAdmin(container.AuthService, h))
	}

	mux.HandleFunc("/Admin/Users", adminOnly(container.AdminHandler.ListUsers))
	mux.HandleFunc("/Admin/Rentals", adminOnly(container.AdminHandler.ListRentals))
	mux.HandleFunc("/Admin/Favorites", adminOnly(container.AdminHandler.ListFavorites))
	mux.HandleFunc("/Admin/Comments", adminOnly(container.AdminHandler.ListComments))
	mux.HandleFunc("/Admin/Logs", adminOnly(container.AdminHandler.ListLogs))
	mux.HandleFunc("/Admin/Users/", adminOnly(container.AdminHandler.DeleteUser))
	mux.HandleFunc("/Admin/Rentals/", adminOnly(container.AdminHandler.DeleteRental))
	mux.HandleFunc("/Admin/Favorites/", adminOnly(container.AdminHandler.DeleteFavorite))
	mux.HandleFunc("/Admin/Comments/", adminOnly(container.AdminHandler.DeleteComment))

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if errLog := container.Storage.AppendDailyLog(context.Background(), "minio heartbeat (5m)"); errLog != nil {
				log.Println("minio log write error:", errLog)
			}
		}
	}()

	mux.HandleFunc("/", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"Not Found","message":"The requested resource was not found"}`))
	}))

	port := ":1488"
	fmt.Printf("Сервер запущен на порту %s\n", port)
	fmt.Print("http://localhost:1488/")
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		next(w, r)
	}
}

func extractBearerToken(r *http.Request) string {
	token := r.Header.Get("Authorization")
	if token == "" {
		return ""
	}
	token = strings.TrimSpace(token)
	lower := strings.ToLower(token)
	if strings.HasPrefix(lower, "bearer ") {
		return strings.TrimSpace(token[7:])
	}
	return token
}

func withAdmin(auth *service.AuthService, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := extractBearerToken(r)
		if token == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}
		user, err := auth.GetUserByToken(token)
		if err != nil || user == nil || strings.ToLower(strings.TrimSpace(user.Role)) != "admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

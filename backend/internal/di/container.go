package di

import (
	"morent-backend/internal/config"
	"morent-backend/internal/handlers"
	"morent-backend/internal/repository"
	"morent-backend/internal/service"
	"morent-backend/internal/storage"

	"gorm.io/gorm"
)

type Container struct {
	Config             *config.Config
	DB                 *gorm.DB
	CarRepository      *repository.CarRepository
	CommentRepository  *repository.CommentRepository
	FavoriteRepository *repository.FavoriteRepository
	SessionRepository  *repository.SessionRepository
	RentalRepository   *repository.RentalRepository
	UserRepository     *repository.UserRepository
	CarService         *service.CarService
	CommentService     *service.CommentService
	FavoriteService    *service.FavoriteService
	RentalService      *service.RentalService
	AuthService        *service.AuthService
	Storage            *storage.MinioStorage
	LogService         *service.LogService
	AdminHandler       *handlers.AdminHandler
	MediaHandler       *handlers.MediaHandler
	CarHandler         *handlers.CarHandler
	CommentHandler     *handlers.CommentHandler
	AuthHandler        *handlers.AuthHandler
	FavoriteHandler    *handlers.FavoriteHandler
	RentalHandler      *handlers.RentalHandler
}

func NewContainer(cfg *config.Config, db *gorm.DB) (*Container, error) {
	minioStore, err := storage.NewMinioStorage(cfg)
	if err != nil {
		return nil, err
	}

	logService := service.NewLogService(minioStore)

	carRepo := repository.NewCarRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	userRepo := repository.NewUserRepository(db)
	favoriteRepo := repository.NewFavoriteRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	rentalRepo := repository.NewRentalRepository(db)

	carService := service.NewCarService(carRepo)
	commentService := service.NewCommentService(commentRepo, rentalRepo)
	favoriteService := service.NewFavoriteService(favoriteRepo, carRepo)
	rentalService := service.NewRentalService(rentalRepo, carRepo)
	authService := service.NewAuthService(userRepo, sessionRepo)

	carHandler := handlers.NewCarHandler(carService, logService)
	commentHandler := handlers.NewCommentHandler(commentService, authService)
	authHandler := handlers.NewAuthHandler(authService, logService)
	favoriteHandler := handlers.NewFavoriteHandler(authService, favoriteService, logService)
	rentalHandler := handlers.NewRentalHandler(authService, rentalService, logService)
	mediaHandler := handlers.NewMediaHandler(cfg, minioStore)
	adminHandler := handlers.NewAdminHandler(userRepo, carRepo, rentalRepo, favoriteRepo, commentRepo, logService)

	return &Container{
		Config:             cfg,
		DB:                 db,
		Storage:            minioStore,
		CarRepository:      carRepo,
		CommentRepository:  commentRepo,
		FavoriteRepository: favoriteRepo,
		SessionRepository:  sessionRepo,
		RentalRepository:   rentalRepo,
		UserRepository:     userRepo,
		CarService:         carService,
		CommentService:     commentService,
		FavoriteService:    favoriteService,
		RentalService:      rentalService,
		AuthService:        authService,
		AdminHandler:       adminHandler,
		MediaHandler:       mediaHandler,
		CarHandler:         carHandler,
		CommentHandler:     commentHandler,
		AuthHandler:        authHandler,
		FavoriteHandler:    favoriteHandler,
		RentalHandler:      rentalHandler,
	}, nil
}

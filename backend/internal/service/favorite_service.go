package service

import (
	"errors"

	"morent-backend/internal/models"
	"morent-backend/internal/repository"
)

var ErrCarNotFound = errors.New("car not found")

type FavoriteService struct {
	favoriteRepo *repository.FavoriteRepository
	carRepo      *repository.CarRepository
}

func NewFavoriteService(favRepo *repository.FavoriteRepository, carRepo *repository.CarRepository) *FavoriteService {
	return &FavoriteService{
		favoriteRepo: favRepo,
		carRepo:      carRepo,
	}
}

func (s *FavoriteService) List(userID uint) ([]models.Car, error) {
	favs, err := s.favoriteRepo.ListByUser(userID)
	if err != nil {
		return nil, err
	}
	cars := make([]models.Car, 0, len(favs))
	for _, fav := range favs {
		if fav.Car.ID != 0 {
			cars = append(cars, fav.Car)
		}
	}
	return cars, nil
}

func (s *FavoriteService) Add(userID, carID uint) error {
	car, err := s.carRepo.GetByID(int(carID))
	if err != nil {
		return err
	}
	if car == nil {
		return ErrCarNotFound
	}
	return s.favoriteRepo.Create(userID, carID)
}

func (s *FavoriteService) Remove(userID, carID uint) error {
	return s.favoriteRepo.Delete(userID, carID)
}

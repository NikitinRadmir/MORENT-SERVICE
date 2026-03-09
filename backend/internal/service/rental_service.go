package service

import (
	"errors"
	"time"

	"morent-backend/internal/models"
	"morent-backend/internal/repository"
)

type RentalService struct {
	rentalRepo *repository.RentalRepository
	carRepo    *repository.CarRepository
}

func NewRentalService(rentalRepo *repository.RentalRepository, carRepo *repository.CarRepository) *RentalService {
	return &RentalService{
		rentalRepo: rentalRepo,
		carRepo:    carRepo,
	}
}

var ErrInvalidRentalPeriod = errors.New("invalid rental period")

func (s *RentalService) CreateRental(userID, carID uint, startDate, endDate time.Time, totalPrice float64) (*models.RentalResponse, error) {
	car, err := s.carRepo.GetByID(int(carID))
	if err != nil {
		return nil, err
	}
	if car == nil {
		return nil, ErrCarNotFound
	}

	if endDate.Before(startDate) || endDate.Equal(startDate) {
		return nil, ErrInvalidRentalPeriod
	}

	rental := models.Rental{
		UserID:     userID,
		CarID:      carID,
		StartDate:  startDate,
		EndDate:    endDate,
		TotalPrice: totalPrice,
		Car:        *car,
	}

	if errCreate := s.rentalRepo.Create(&rental); errCreate != nil {
		return nil, errCreate
	}

	resp := rental.ToResponse()
	return &resp, nil
}

func (s *RentalService) ListRentals(userID uint) ([]models.RentalResponse, error) {
	rentals, err := s.rentalRepo.ListByUser(userID)
	if err != nil {
		return nil, err
	}

	responses := make([]models.RentalResponse, 0, len(rentals))
	for _, rental := range rentals {
		responses = append(responses, rental.ToResponse())
	}
	return responses, nil
}

func (s *RentalService) ListCarBookings(carID uint) ([]models.Rental, error) {
	return s.rentalRepo.ListByCar(carID)
}

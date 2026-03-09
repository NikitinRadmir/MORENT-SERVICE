package repository

import (
	"morent-backend/internal/models"

	"gorm.io/gorm"
)

type RentalRepository struct {
	db *gorm.DB
}

func NewRentalRepository(db *gorm.DB) *RentalRepository {
	return &RentalRepository{db: db}
}

func (r *RentalRepository) ListAll() ([]models.Rental, error) {
	var rentals []models.Rental
	err := r.db.Preload("Car").Order("created_at DESC").Find(&rentals).Error
	return rentals, err
}

func (r *RentalRepository) Create(rental *models.Rental) error {
	return r.db.Create(rental).Error
}

func (r *RentalRepository) ListByUser(userID uint) ([]models.Rental, error) {
	var rentals []models.Rental
	err := r.db.Preload("Car").Where("user_id = ?", userID).Order("created_at DESC").Find(&rentals).Error
	return rentals, err
}

func (r *RentalRepository) ListByCar(carID uint) ([]models.Rental, error) {
	var rentals []models.Rental
	err := r.db.Where("car_id = ?", carID).Order("start_date ASC").Find(&rentals).Error
	return rentals, err
}

func (r *RentalRepository) HasRental(userID, carID uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Rental{}).
		Where("user_id = ? AND car_id = ?", userID, carID).
		Count(&count).Error
	return count > 0, err
}

func (r *RentalRepository) Delete(id uint) error {
	return r.db.Delete(&models.Rental{}, id).Error
}

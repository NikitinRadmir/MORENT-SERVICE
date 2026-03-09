package service

import (
	"errors"

	"morent-backend/internal/models"
	"morent-backend/internal/repository"
)

type CommentService struct {
	repo       *repository.CommentRepository
	rentalRepo *repository.RentalRepository
}

func NewCommentService(repo *repository.CommentRepository, rentalRepo *repository.RentalRepository) *CommentService {
	return &CommentService{repo: repo, rentalRepo: rentalRepo}
}

func (s *CommentService) GetByCarID(carID int) ([]models.Comment, error) {
	return s.repo.GetByCarID(carID)
}

func (s *CommentService) UserCanComment(userID, carID uint) (bool, error) {
	return s.rentalRepo.HasRental(userID, carID)
}

func (s *CommentService) Create(comment *models.Comment) error {
	return s.repo.CreateComment(comment)
}

func (s *CommentService) Update(comment *models.Comment) error {
	if comment.ID == 0 {
		return errors.New("comment ID must be provided")
	}
	return s.repo.UpdateComment(comment)
}

func (s *CommentService) Delete(id uint) error {
	return s.repo.DeleteComment(id)
}



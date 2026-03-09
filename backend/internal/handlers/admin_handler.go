package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"morent-backend/internal/models"
	"morent-backend/internal/repository"
	"morent-backend/internal/service"
)

type AdminHandler struct {
	userRepo     *repository.UserRepository
	carRepo      *repository.CarRepository
	rentalRepo   *repository.RentalRepository
	favoriteRepo *repository.FavoriteRepository
	commentRepo  *repository.CommentRepository
	logService   *service.LogService
}

func NewAdminHandler(
	userRepo *repository.UserRepository,
	carRepo *repository.CarRepository,
	rentalRepo *repository.RentalRepository,
	favoriteRepo *repository.FavoriteRepository,
	commentRepo *repository.CommentRepository,
	logService *service.LogService,
) *AdminHandler {
	return &AdminHandler{
		userRepo:     userRepo,
		carRepo:      carRepo,
		rentalRepo:   rentalRepo,
		favoriteRepo: favoriteRepo,
		commentRepo:  commentRepo,
		logService:   logService,
	}
}

// ---- Users ----

func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	users, err := h.userRepo.ListAll()
	logEvent := service.LogEvent{
		Time:   time.Now(),
		Type:   service.LogCRUD,
		Action: "list_users",
		Result: "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	json.NewEncoder(w).Encode(users)
}

func (h *AdminHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if u.ID == 0 {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	err := h.userRepo.Update(&u)
	logEvent := service.LogEvent{
		Time:   time.Now(),
		Type:   service.LogCRUD,
		UserID: u.ID,
		Action: "update_user",
		Data:   u,
		Result: "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	json.NewEncoder(w).Encode(u)
}

func (h *AdminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDFromPath(r.URL.Path)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	err := h.userRepo.Delete(id)
	logEvent := service.LogEvent{
		Time:   time.Now(),
		Type:   service.LogCRUD,
		UserID: id,
		Action: "delete_user",
		Result: "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	w.WriteHeader(http.StatusNoContent)
}

// ---- Rentals ----

func (h *AdminHandler) ListRentals(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rents, err := h.rentalRepo.ListAll()
	logEvent := service.LogEvent{
		Time:   time.Now(),
		Type:   service.LogCRUD,
		Action: "list_rentals",
		Result: "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	json.NewEncoder(w).Encode(rents)
}

func (h *AdminHandler) DeleteRental(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDFromPath(r.URL.Path)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	err := h.rentalRepo.Delete(uint(id))
	logEvent := service.LogEvent{
		Time:     time.Now(),
		Type:     service.LogCRUD,
		UserID:   nil,
		ObjectID: id,
		Action:   "delete_rental",
		Result:   "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	w.WriteHeader(http.StatusNoContent)
}

// ---- Favorites ----

func (h *AdminHandler) ListFavorites(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	favs, err := h.favoriteRepo.ListAll()
	logEvent := service.LogEvent{
		Time:   time.Now(),
		Type:   service.LogCRUD,
		Action: "list_favorites",
		Result: "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	json.NewEncoder(w).Encode(favs)
}

func (h *AdminHandler) DeleteFavorite(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		http.Error(w, "invalid path, expected /Admin/Favorites/{userId}/{carId}", http.StatusBadRequest)
		return
	}
	userID, err1 := strconv.ParseUint(parts[len(parts)-2], 10, 64)
	carID, err2 := strconv.ParseUint(parts[len(parts)-1], 10, 64)
	if err1 != nil || err2 != nil {
		http.Error(w, "invalid ids", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	err := h.favoriteRepo.Remove(uint(userID), uint(carID))
	logEvent := service.LogEvent{
		Time:     time.Now(),
		Type:     service.LogCRUD,
		UserID:   userID,
		ObjectID: carID,
		Action:   "delete_favorite",
		Result:   "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	w.WriteHeader(http.StatusNoContent)
}

// ---- Comments ----

func (h *AdminHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	comments, err := h.commentRepo.ListAll()
	logEvent := service.LogEvent{
		Time:   time.Now(),
		Type:   service.LogCRUD,
		Action: "list_comments",
		Result: "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	json.NewEncoder(w).Encode(comments)
}

func (h *AdminHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	var c models.Comment
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if c.ID == 0 {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	err := h.commentRepo.Update(&c)
	logEvent := service.LogEvent{
		Time:     time.Now(),
		Type:     service.LogCRUD,
		ObjectID: c.ID,
		Action:   "update_comment",
		Data:     c,
		Result:   "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	json.NewEncoder(w).Encode(c)
}

func (h *AdminHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDFromPath(r.URL.Path)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	err := h.commentRepo.Delete(uint(id))
	logEvent := service.LogEvent{
		Time:     time.Now(),
		Type:     service.LogCRUD,
		ObjectID: id,
		Action:   "delete_comment",
		Result:   "success",
	}
	if err != nil {
		logEvent.Result = "error"
		logEvent.Message = err.Error()
		_ = h.logService.LogEvent(ctx, logEvent)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = h.logService.LogEvent(ctx, logEvent)
	w.WriteHeader(http.StatusNoContent)
}

// ListLogs возвращает список событий аудита за сегодняшний день.
// Используется в админке для просмотра истории изменений.
func (h *AdminHandler) ListLogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	events, err := h.logService.GetDailyEvents(ctx, time.Now())
	if err != nil {
		http.Error(w, "failed to load logs: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(events)
}

// ---- Helpers ----

func parseIDFromPath(path string) (uint64, bool) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 {
		return 0, false
	}
	id, err := strconv.ParseUint(parts[len(parts)-1], 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}



package repository

import (
	"rasangar-skate-project/internal/domain"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *domain.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := r.db.Where("LOWER(email) = LOWER(?)", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*domain.User, error) {
	var user domain.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByRole(role string) ([]domain.User, error) {
	var users []domain.User
	err := r.db.Where("role = ?", role).Order("created_at DESC").Find(&users).Error
	return users, err
}

func (r *UserRepository) FindCustomersWithStats() ([]domain.CustomerWithStats, error) {
	var results []domain.CustomerWithStats
	err := r.db.Table("users").
		Select(`users.*,
			COUNT(orders.id) AS total_orders,
			COALESCE(SUM(CASE WHEN orders.status IN ('paid','completed') THEN orders.net_total ELSE 0 END), 0) AS total_spent`).
		Joins("LEFT JOIN orders ON orders.user_id = users.id").
		Where("users.role = ? AND users.deleted_at IS NULL", "customer").
		Group("users.id").
		Order("users.created_at DESC").
		Scan(&results).Error
	return results, err
}

func (r *UserRepository) Update(user *domain.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&domain.User{}, id).Error
}

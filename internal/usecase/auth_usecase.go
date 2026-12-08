package usecase

import (
	"errors"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/repository"
	"rasangar-skate-project/internal/utils"

	"strings"
)

type AuthUsecase struct {
	userRepo *repository.UserRepository
}

func NewAuthUsecase(userRepo *repository.UserRepository) *AuthUsecase {
	return &AuthUsecase{userRepo: userRepo}
}

func (u *AuthUsecase) Login(req domain.LoginRequest) (string, *domain.User, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		return "", nil, errors.New("email dan password wajib diisi")
	}

	user, err := u.userRepo.FindByEmail(email)
	if err != nil {
		return "", nil, errors.New("email atau password salah")
	}

	if user.Status != "active" {
		return "", nil, errors.New("akun Anda sedang dinonaktifkan, hubungi Manager")
	}

	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		return "", nil, errors.New("email atau password salah")
	}

	token, err := utils.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", nil, errors.New("gagal membuat token autentikasi")
	}

	return token, user, nil
}

func (u *AuthUsecase) Register(req domain.RegisterRequest) (string, *domain.User, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	if name == "" || email == "" || len(req.Password) < 6 {
		return "", nil, errors.New("nama, email, dan password (minimal 6 karakter) wajib diisi")
	}

	if existing, _ := u.userRepo.FindByEmail(email); existing != nil {
		return "", nil, errors.New("email sudah terdaftar, silakan gunakan email lain")
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return "", nil, errors.New("gagal memproses keamanan password")
	}

	user := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         "customer",
		Phone:        strings.TrimSpace(req.Phone),
		Address:      strings.TrimSpace(req.Address),
		Status:       "active",
	}

	if err := u.userRepo.Create(user); err != nil {
		return "", nil, err
	}

	token, err := utils.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (u *AuthUsecase) GetProfile(userID uint) (*domain.User, error) {
	return u.userRepo.FindByID(userID)
}

// Manager CRUD: Karyawan (Admin)
func (u *AuthUsecase) ListEmployees() ([]domain.User, error) {
	return u.userRepo.FindByRole("admin")
}

func (u *AuthUsecase) CreateEmployee(req domain.StaffUpsertRequest) (*domain.User, error) {
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" {
		return nil, errors.New("nama dan email karyawan wajib diisi")
	}
	if existing, _ := u.userRepo.FindByEmail(req.Email); existing != nil {
		return nil, errors.New("email sudah digunakan akun lain")
	}

	rawPass := req.Password
	if rawPass == "" {
		rawPass = "admin123"
	}
	hash, err := utils.HashPassword(rawPass)
	if err != nil {
		return nil, err
	}

	pos := strings.TrimSpace(req.Position)
	if pos == "" {
		pos = "Admin Toko"
	}
	status := req.Status
	if status != "inactive" {
		status = "active"
	}

	emp := &domain.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        strings.TrimSpace(req.Email),
		PasswordHash: hash,
		Role:         "admin",
		Position:     &pos,
		Phone:        strings.TrimSpace(req.Phone),
		Address:      strings.TrimSpace(req.Address),
		Status:       status,
	}
	if err := u.userRepo.Create(emp); err != nil {
		return nil, err
	}
	return emp, nil
}

func (u *AuthUsecase) UpdateEmployee(id uint, req domain.StaffUpsertRequest) (*domain.User, error) {
	emp, err := u.userRepo.FindByID(id)
	if err != nil || emp.Role != "admin" {
		return nil, errors.New("data karyawan admin tidak ditemukan")
	}

	if req.Name != "" {
		emp.Name = strings.TrimSpace(req.Name)
	}
	if req.Email != "" {
		emp.Email = strings.TrimSpace(req.Email)
	}
	if req.Position != "" {
		pos := strings.TrimSpace(req.Position)
		emp.Position = &pos
	}
	emp.Phone = strings.TrimSpace(req.Phone)
	emp.Address = strings.TrimSpace(req.Address)
	if req.Status == "active" || req.Status == "inactive" {
		emp.Status = req.Status
	}
	if req.Password != "" {
		hash, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		emp.PasswordHash = hash
	}

	if err := u.userRepo.Update(emp); err != nil {
		return nil, err
	}
	return emp, nil
}

func (u *AuthUsecase) DeleteEmployee(id uint) error {
	emp, err := u.userRepo.FindByID(id)
	if err != nil || emp.Role != "admin" {
		return errors.New("karyawan admin tidak ditemukan")
	}
	return u.userRepo.Delete(id)
}

// Manager CRUD: User (Pembeli)
func (u *AuthUsecase) ListCustomers() ([]domain.CustomerWithStats, error) {
	return u.userRepo.FindCustomersWithStats()
}

func (u *AuthUsecase) CreateCustomer(req domain.CustomerUpsertRequest) (*domain.User, error) {
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" {
		return nil, errors.New("nama dan email pembeli wajib diisi")
	}
	if existing, _ := u.userRepo.FindByEmail(req.Email); existing != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	rawPass := req.Password
	if rawPass == "" {
		rawPass = "skater123"
	}
	hash, err := utils.HashPassword(rawPass)
	if err != nil {
		return nil, err
	}

	status := req.Status
	if status != "inactive" {
		status = "active"
	}

	cust := &domain.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        strings.TrimSpace(req.Email),
		PasswordHash: hash,
		Role:         "customer",
		Phone:        strings.TrimSpace(req.Phone),
		Address:      strings.TrimSpace(req.Address),
		Status:       status,
	}
	if err := u.userRepo.Create(cust); err != nil {
		return nil, err
	}
	return cust, nil
}

func (u *AuthUsecase) UpdateCustomer(id uint, req domain.CustomerUpsertRequest) (*domain.User, error) {
	cust, err := u.userRepo.FindByID(id)
	if err != nil || cust.Role != "customer" {
		return nil, errors.New("data user pembeli tidak ditemukan")
	}

	if req.Name != "" {
		cust.Name = strings.TrimSpace(req.Name)
	}
	if req.Email != "" {
		cust.Email = strings.TrimSpace(req.Email)
	}
	cust.Phone = strings.TrimSpace(req.Phone)
	cust.Address = strings.TrimSpace(req.Address)
	if req.Status == "active" || req.Status == "inactive" {
		cust.Status = req.Status
	}
	if req.Password != "" {
		hash, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		cust.PasswordHash = hash
	}

	if err := u.userRepo.Update(cust); err != nil {
		return nil, err
	}
	return cust, nil
}

func (u *AuthUsecase) DeleteCustomer(id uint) error {
	cust, err := u.userRepo.FindByID(id)
	if err != nil || cust.Role != "customer" {
		return errors.New("user pembeli tidak ditemukan")
	}
	return u.userRepo.Delete(id)
}

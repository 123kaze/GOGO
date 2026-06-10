package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"intern-energy-station/server/internal/config"
	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const accessTokenCookieName = "access_token"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserDisabled       = errors.New("user disabled")
	ErrDemoAuthDisabled   = errors.New("demo auth disabled")
)

type AuthService struct {
	users           *repository.UserRepository
	authRepo        *repository.AuthRepository
	jwtSecret       []byte
	expiresHours    int
	cookieSecure    bool
	demoAuthEnabled bool
	appEnv          string
}

type CurrentUserDTO struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	Department  string `json:"department"`
	Position    string `json:"position"`
	InternID    *uint  `json:"internId,omitempty"`
	MentorID    *uint  `json:"mentorId,omitempty"`
	AvatarURL   string `json:"avatarUrl"`
	Status      string `json:"status"`
	AccessScope string `json:"accessScope"`
	DemoMode    bool   `json:"demoMode"`
}

type jwtClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	Email  string `json:"email"`
	Exp    int64  `json:"exp"`
}

func NewAuthService(cfg config.Config, users *repository.UserRepository, authRepo *repository.AuthRepository) (*AuthService, error) {
	secret := []byte(cfg.JWTSecret)
	if len(secret) == 0 {
		if cfg.AppEnv == "production" {
			return nil, errors.New("JWT_SECRET is required in production")
		}
		generated := make([]byte, 32)
		if _, err := rand.Read(generated); err != nil {
			return nil, err
		}
		secret = []byte(base64.RawURLEncoding.EncodeToString(generated))
	}
	expiresHours := cfg.JWTExpiresHours
	if expiresHours <= 0 {
		expiresHours = 24
	}
	return &AuthService{
		users:           users,
		authRepo:        authRepo,
		jwtSecret:       secret,
		expiresHours:    expiresHours,
		cookieSecure:    cfg.CookieSecure,
		demoAuthEnabled: cfg.DemoAuthEnabled,
		appEnv:          cfg.AppEnv,
	}, nil
}

func (s *AuthService) Login(email, password string) (model.User, string, error) {
	user, err := s.users.FindByEmail(strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return model.User{}, "", ErrInvalidCredentials
	}
	if user.Status != model.UserStatusActive {
		return model.User{}, "", ErrUserDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return model.User{}, "", ErrInvalidCredentials
	}
	token, err := s.IssueToken(user)
	return user, token, err
}

func (s *AuthService) DemoLogin(role string) (model.User, string, error) {
	if !s.demoAuthEnabled {
		return model.User{}, "", ErrDemoAuthDisabled
	}
	emailByRole := map[string]string{
		model.RoleIntern:    "intern@example.com",
		model.RoleMentor:    "mentor@example.com",
		model.RoleHR:        "hr@example.com",
		model.RoleRecruiter: "recruiter@example.com",
		model.RoleAdmin:     "admin@example.com",
	}
	email := emailByRole[role]
	if email == "" {
		return model.User{}, "", ErrInvalidCredentials
	}
	user, err := s.users.FindByEmail(email)
	if err != nil {
		return model.User{}, "", err
	}
	if user.Status != model.UserStatusActive {
		return model.User{}, "", ErrUserDisabled
	}
	token, err := s.IssueToken(user)
	return user, token, err
}

func (s *AuthService) IssueToken(user model.User) (string, error) {
	claims := jwtClaims{
		UserID: user.ID,
		Role:   user.Role,
		Email:  user.Email,
		Exp:    time.Now().Add(time.Duration(s.expiresHours) * time.Hour).Unix(),
	}
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	headerBytes, _ := json.Marshal(header)
	claimsBytes, _ := json.Marshal(claims)
	unsigned := base64.RawURLEncoding.EncodeToString(headerBytes) + "." + base64.RawURLEncoding.EncodeToString(claimsBytes)
	signature := s.sign(unsigned)
	return unsigned + "." + signature, nil
}

func (s *AuthService) ValidateToken(token string) (model.User, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return model.User{}, ErrInvalidCredentials
	}
	unsigned := parts[0] + "." + parts[1]
	if subtleCompare(s.sign(unsigned), parts[2]) == false {
		return model.User{}, ErrInvalidCredentials
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return model.User{}, ErrInvalidCredentials
	}
	var claims jwtClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return model.User{}, ErrInvalidCredentials
	}
	if claims.Exp < time.Now().Unix() {
		return model.User{}, ErrInvalidCredentials
	}
	user, err := s.users.GetByID(claims.UserID)
	if err != nil {
		return model.User{}, ErrInvalidCredentials
	}
	if user.Status != model.UserStatusActive {
		return model.User{}, ErrUserDisabled
	}
	return user, nil
}

func (s *AuthService) CookieName() string {
	return accessTokenCookieName
}

func (s *AuthService) CookieSecure() bool {
	return s.cookieSecure
}

func (s *AuthService) CookieMaxAge() int {
	return s.expiresHours * 3600
}

func (s *AuthService) DemoAuthEnabled() bool {
	return s.demoAuthEnabled
}

func (s *AuthService) ToDTO(user model.User) CurrentUserDTO {
	return CurrentUserDTO{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Role:        user.Role,
		Department:  user.Department,
		Position:    user.Position,
		InternID:    user.InternID,
		MentorID:    user.MentorID,
		AvatarURL:   user.AvatarURL,
		Status:      user.Status,
		AccessScope: accessScope(user),
		DemoMode:    s.demoAuthEnabled,
	}
}

func (s *AuthService) ListUsers() ([]CurrentUserDTO, error) {
	users, err := s.users.List()
	if err != nil {
		return nil, err
	}
	result := make([]CurrentUserDTO, 0, len(users))
	for _, user := range users {
		result = append(result, s.ToDTO(user))
	}
	return result, nil
}

func (s *AuthService) FindOrCreateGitHubUser(profile GitHubProfile) (model.User, error) {
	providerUserID := fmt.Sprintf("%d", profile.ID)
	identity, err := s.authRepo.FindIdentity("github", providerUserID)
	if err == nil {
		user, userErr := s.users.GetByID(identity.UserID)
		if userErr != nil {
			return model.User{}, userErr
		}
		if user.Status != model.UserStatusActive {
			return model.User{}, ErrUserDisabled
		}
		return user, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return model.User{}, err
	}

	email := strings.TrimSpace(strings.ToLower(profile.Email))
	var user model.User
	if email != "" {
		existing, findErr := s.users.FindByEmail(email)
		if findErr == nil {
			user = existing
		} else if findErr != gorm.ErrRecordNotFound {
			return model.User{}, findErr
		}
	}
	if user.ID == 0 {
		status := model.UserStatusPending
		role := model.RoleRecruiter
		if s.demoAuthEnabled {
			status = model.UserStatusActive
		}
		if email == "" {
			email = fmt.Sprintf("github-%d@example.invalid", profile.ID)
		}
		user = model.User{
			Name:       nonEmpty(profile.Name, profile.Login),
			Email:      email,
			Role:       role,
			Department: "外部验证用户",
			Position:   "GitHub OAuth 用户",
			AvatarURL:  profile.AvatarURL,
			Status:     status,
		}
		if err := s.users.Create(&user); err != nil {
			return model.User{}, err
		}
	} else {
		user.AvatarURL = nonEmpty(user.AvatarURL, profile.AvatarURL)
		if err := s.users.Save(&user); err != nil {
			return model.User{}, err
		}
	}

	identity = model.AuthIdentity{
		UserID:         user.ID,
		Provider:       "github",
		ProviderUserID: providerUserID,
		ProviderLogin:  profile.Login,
		ProviderEmail:  email,
	}
	if err := s.authRepo.CreateIdentity(&identity); err != nil {
		return model.User{}, err
	}
	if user.Status != model.UserStatusActive {
		return model.User{}, ErrUserDisabled
	}
	return user, nil
}

func (s *AuthService) sign(unsigned string) string {
	mac := hmac.New(sha256.New, s.jwtSecret)
	mac.Write([]byte(unsigned))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func subtleCompare(a, b string) bool {
	return hmac.Equal([]byte(a), []byte(b))
}

func accessScope(user model.User) string {
	switch user.Role {
	case model.RoleIntern:
		return "仅可查看自己的成长路径、周报和 AI 建议"
	case model.RoleMentor:
		return "仅可查看自己带教的实习生与导师反馈"
	case model.RoleHR:
		return "可查看全体实习生、风险看板和干预状态"
	case model.RoleRecruiter:
		return "可查看适岗分析、过程证据和人才池标签"
	case model.RoleAdmin:
		return "管理员演示身份，可切换角色并重置演示数据"
	default:
		return "待管理员配置访问范围"
	}
}

func nonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

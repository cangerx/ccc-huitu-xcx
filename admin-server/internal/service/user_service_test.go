package service

import (
	"errors"
	"testing"

	"github.com/casbin/casbin/v3"
	casbinmodel "github.com/casbin/casbin/v3/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestValidateAdminPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "empty", password: "", wantErr: ErrPasswordRequired},
		{name: "too short", password: "abc123", wantErr: ErrPasswordWeak},
		{name: "letters only", password: "abcdefgh", wantErr: ErrPasswordWeak},
		{name: "digits only", password: "123456789", wantErr: ErrPasswordWeak},
		{name: "default admin", password: "admin123", wantErr: ErrPasswordWeak},
		{name: "valid", password: "Admin2026Secure", wantErr: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAdminPassword(tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestUserServiceCreateRejectsWeakPassword(t *testing.T) {
	svc, _ := userServiceTestService(t)
	_, err := svc.Create(CreateUserInput{UserName: "operator", Password: "123456"})
	if !errors.Is(err, ErrPasswordWeak) {
		t.Fatalf("expected weak password error, got %v", err)
	}
}

func TestUserServiceResetPasswordRejectsWeakPassword(t *testing.T) {
	svc, db := userServiceTestService(t)
	user := model.User{Username: "operator", Password: "placeholder"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}

	err := svc.ResetPassword(user.ID, "123456")

	if !errors.Is(err, ErrPasswordWeak) {
		t.Fatalf("expected weak password error, got %v", err)
	}
}

func TestUserServiceCreateAcceptsStrongPassword(t *testing.T) {
	svc, _ := userServiceTestService(t)
	user, err := svc.Create(CreateUserInput{UserName: "operator", Password: "Admin2026Secure"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if user.ID == 0 {
		t.Fatalf("expected persisted user, got %#v", user)
	}
}

func userServiceTestService(t *testing.T) (*UserService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Role{}, &model.UserRole{}); err != nil {
		t.Fatal(err)
	}
	m, err := casbinmodel.NewModelFromString(`[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && keyMatch2(r.obj, p.obj) && r.act == p.act
`)
	if err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	return NewUserService(db, enforcer), db
}

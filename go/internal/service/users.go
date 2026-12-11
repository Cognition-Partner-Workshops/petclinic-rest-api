package service

import (
	"context"
	"strings"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/model"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const rolePrefix = "ROLE_"

// Users is the Go counterpart of UserServiceImpl plus Spring Security's JDBC user lookup.
type Users struct{ pool Pool }

func NewUsers(pool Pool) *Users { return &Users{pool: pool} }

// AddUser saves the user like em.merge: insert or overwrite the user row, then add each role. Role
// names get the ROLE_ prefix. The password is stored as given (a known Java bug kept for parity).
func (s *Users) AddUser(ctx context.Context, u model.User) (model.User, error) {
	if len(u.Roles) == 0 {
		return u, apperr.New("IllegalArgumentException")
	}
	for i := range u.Roles {
		if !strings.HasPrefix(u.Roles[i].Name, rolePrefix) {
			u.Roles[i].Name = rolePrefix + u.Roles[i].Name
		}
	}
	c := &Clinic{pool: s.pool}
	err := c.tx(ctx, func(r *repository.Repository) error {
		existing, err := r.FindUser(ctx, u.Username)
		if err != nil {
			return err
		}
		if existing == nil {
			err = r.InsertUser(ctx, u)
		} else {
			err = r.UpdateUser(ctx, u)
		}
		if err != nil {
			return err
		}
		for _, role := range u.Roles {
			if err := r.InsertRole(ctx, u.Username, role.Name); err != nil {
				return err
			}
		}
		return nil
	})
	return u, err
}

// Authenticate checks HTTP Basic credentials the way JdbcDaoImpl + BCryptPasswordEncoder do and returns
// the user's authorities. Unknown, disabled or role-less users and non-BCrypt passwords all fail.
func (s *Users) Authenticate(ctx context.Context, username, password string) ([]string, bool, error) {
	u, err := repository.New(s.pool).FindUser(ctx, username)
	if err != nil || u == nil {
		return nil, false, err
	}
	if u.Enabled == nil || !*u.Enabled || len(u.Roles) == 0 || u.Password == nil {
		return nil, false, nil
	}
	if bcrypt.CompareHashAndPassword([]byte(*u.Password), []byte(password)) != nil {
		return nil, false, nil
	}
	roles := make([]string, len(u.Roles))
	for i, r := range u.Roles {
		roles[i] = r.Name
	}
	return roles, true, nil
}

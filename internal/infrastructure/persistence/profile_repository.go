package persistence

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"peso/internal/domain/goal"
	"peso/internal/domain/user"
	"peso/internal/domain/weight"
	"peso/internal/interfaces"
)

type profileRepository struct{ db *DB }

func NewProfileRepository(db *DB) interfaces.ProfileRepository {
	return &profileRepository{db}
}

func (r *profileRepository) OnboardingRequired(id user.UserID) (bool, error) {
	var required bool
	err := r.db.QueryRow("SELECT NOT onboarded FROM users WHERE id=? AND active", id).Scan(&required)
	return required, err
}

func (r *profileRepository) UpdateName(id user.UserID, name string) error {
	_, err := r.db.Exec("UPDATE users SET name=?, updated_at=CURRENT_TIMESTAMP WHERE id=?", name, id)
	return err
}

func (r *profileRepository) CompleteOnboarding(id user.UserID, name string, first weight.WeightValue, target *goal.Goal) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Only the submission that changes the flag can add the initial measurement.
	err = tx.QueryRow(`UPDATE users SET name=?, onboarded=TRUE, updated_at=CURRENT_TIMESTAMP
		WHERE id=? AND active AND NOT onboarded RETURNING id`, name, id).Scan(&id)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	now := time.Now()
	_, err = tx.Exec(`INSERT INTO weights (id,user_id,value,unit,measured_at)
		VALUES (?,?,?,'kg',?)`, fmt.Sprintf("weight_%s_%d", id, now.UnixNano()), id, first, now)
	if err != nil {
		return err
	}
	if target != nil {
		_, err = tx.Exec(`INSERT INTO goals (id,user_id,target_weight,unit,target_date)
			VALUES (?,?,?,'kg',?)`, target.ID(), id, target.TargetWeight(), target.TargetDate().ToTime())
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *profileRepository) ResolveIdentity(identity user.Identity) (user.UserID, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var id user.UserID
	err = tx.QueryRow(`SELECT user_id FROM oidc_identities JOIN users ON users.id = user_id
		WHERE issuer = ? AND subject = ? AND active`, identity.Issuer, identity.Subject).Scan(&id)
	if err != sql.ErrNoRows {
		return id, err
	}

	id, err = user.NewUserID(identity.ProfileID)
	if err != nil || id == "." || id == ".." || strings.ContainsAny(id.String(), "/?#") {
		return "", errors.New("invalid Homelab profile ID")
	}
	name := cmp.Or(strings.TrimSpace(identity.Name), id.String())
	_, err = tx.Exec(`INSERT INTO users (id, name, email) VALUES (?, ?, ?)
		ON CONFLICT(id) DO NOTHING`, id, name, identity.Email)
	if err != nil {
		return "", err
	}
	// SQLite enforces one link per issuer and profile, including concurrent sign-ins.
	err = tx.QueryRow(`INSERT INTO oidc_identities (issuer, subject, user_id)
		SELECT ?, ?, id FROM users WHERE id = ? AND active RETURNING user_id`,
		identity.Issuer, identity.Subject, id).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, tx.Commit()
}

package user

import (
	"Trade-y-exp/internal/models"
	"database/sql"
)

func (r *Repository) getStats(username string) (activeCount, freezeCount, closedCount, rejectedCount int, err error) {
	q := `
        SELECT 
            COUNT(*) FILTER (WHERE status = 'active') AS active_count,
            COUNT(*) FILTER (WHERE status = 'freeze') AS freeze_count,
			COUNT(*) FILTER (WHERE status = 'closed') AS closed_count,
			COUNT(*) FILTER (WHERE status = 'rejected') AS rejected_count
        FROM skills 
        WHERE username = $1
    `
	err = r.db.QueryRow(q, username).Scan(&activeCount, &freezeCount, &closedCount, &rejectedCount)
	return
}

func (r *Repository) GetMyProfile(userId string) (*models.ProfileRequest, error) {
	u := &models.ProfileRequest{}
	var firstName, lastName, socialLink sql.NullString
	q := `SELECT username, email, first_name, last_name, social_link, created_at FROM users WHERE id = $1`
	err := r.db.QueryRow(q, userId).Scan(&u.Username, &u.Email, &firstName, &lastName, &socialLink, &u.CreatedAt)
	if firstName.Valid {
		u.FirstName = firstName.String
	}
	if lastName.Valid {
		u.LastName = lastName.String
	}
	if socialLink.Valid {
		u.SocialLink = socialLink.String
	}

	active, freeze, closed, rejected, err := r.getStats(u.Username)
	if err != nil {
		return nil, err
	}
	u.ActiveType = active
	u.FreezeType = freeze
	u.ClosedType = closed
	u.RejectedType = rejected

	u.ResultActive = int(closed / (active + freeze + closed + rejected) * 100)

	return u, err
}

func (r *Repository) GetProfile(username string) (*models.ProfileRequest, error) {
	u := &models.ProfileRequest{}
	var firstName, lastName, socialLink sql.NullString
	q := `SELECT username, first_name, last_name, social_link, created_at, raiting FROM users WHERE username = $1`
	err := r.db.QueryRow(q, username).Scan(&u.Username, &firstName, &lastName, &socialLink, &u.CreatedAt, &u.Raiting)
	if firstName.Valid {
		u.FirstName = firstName.String
	}
	if lastName.Valid {
		u.LastName = lastName.String
	}
	if socialLink.Valid {
		u.SocialLink = socialLink.String
	}

	active, freeze, closed, rejected, err := r.getStats(u.Username)
	if err != nil {
		return nil, err
	}
	u.ActiveType = active
	u.FreezeType = freeze
	u.ClosedType = closed
	u.RejectedType = rejected

	u.ResultActive = int(closed / (active + freeze + closed + rejected) * 100)
	return u, err
}

func (r *Repository) GetMyProfileStatic(userId string) (*models.ProfileRequest, error) {
	u := &models.ProfileRequest{}
	var socialLink sql.NullString
	q := `SELECT username, email, social_link, created_at, raiting FROM users WHERE id = $1`
	err := r.db.QueryRow(q, userId).Scan(&u.Username, &u.Email, &socialLink, &u.CreatedAt, &u.Raiting)
	if socialLink.Valid {
		u.SocialLink = socialLink.String
	}
	return u, err
}

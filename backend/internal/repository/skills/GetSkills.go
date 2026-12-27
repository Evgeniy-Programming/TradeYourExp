package skills

import (
	"Trade-y-exp/internal/models"
	"Trade-y-exp/pkg/repo"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func (sr *SkillRepository) GetAllSkills(pagg *models.Paggination) ([]models.SkillFull, error) {
	if pagg.Limit < 1 || pagg.Limit > 100 {
		pagg.Limit = 30
	}
	if pagg.Offset < 0 {
		pagg.Offset = 0
	}

	rows, err := sr.db.Query(`
        SELECT 
            s.id, s.username, s.skill, s.exchange, s.category, COALESCE(u.raiting, 0), s.created_at
        FROM skills s
        LEFT JOIN users u ON s.username = u.username
        WHERE s.status IN ('active', 'pending')
        ORDER BY s.id DESC
        LIMIT $1 OFFSET $2
    `, pagg.Limit, pagg.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]models.SkillFull, 0)
	for rows.Next() {
		var s models.SkillFull
		if err := rows.Scan(&s.ID, &s.Username, &s.Skill, &s.Exchange, &s.Category, &s.Raiting, &s.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func (sr *SkillRepository) GetSkillsByCategory(ctx context.Context, category string) ([]models.SkillFull, error) {
	if !repo.IsValidCategory(category) {
		return nil, errors.New("category is invalid")
	}

	rows, err := sr.db.QueryContext(ctx, `
        SELECT 
            s.id, s.username, s.skill, s.exchange, s.category, s.raiting,
            COALESCE(sd.description, '') as description,
            COALESCE(sd.media, '') as media,
            COALESCE(sd.created_at, s.created_at) as created_at
        FROM skills s
        LEFT JOIN skill_descriptions sd ON s.id = sd.skill_id
        WHERE s.category = $1
		ORDER BY s.id DESC
	`, category)

	if err != nil {
		return nil, fmt.Errorf("query skills by category: %w", err)
	}
	defer rows.Close()

	var skills []models.SkillFull
	for rows.Next() {
		var s models.SkillFull
		if err := rows.Scan(&s.ID, &s.Username, &s.Skill, &s.Exchange, &s.Category, &s.Raiting,
			&s.Description, &s.Media, &s.CreatedAt); err != nil {
			return nil, err
		}
		skills = append(skills, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return skills, nil
}

func (sr *SkillRepository) GetSkillByFilters(ctx context.Context, search string) (*[]models.SkillFull, error) {
	var records []models.SkillFull

	search = "%" + strings.ReplaceAll(strings.ReplaceAll(search, "%", "\\%"), "_", "\\_") + "%"

	rows, err := sr.db.QueryContext(ctx, `
		SELECT 
			s.id, 
			COALESCE(sd.description, '') as description,
			COALESCE(sd.media, '') as media,
			COALESCE(sd.created_at, NOW()) as created_at,
			s.skill, 
			s.exchange, 
			s.username,
			s.raiting, 
			s.category
		FROM skills s
		LEFT JOIN skill_descriptions sd ON s.id = sd.skill_id
		WHERE 
			LOWER(
				COALESCE(sd.description, '') || ' ' ||
				COALESCE(s.skill, '') || ' ' ||
				COALESCE(s.exchange, '') || ' ' ||
				COALESCE(s.username, '') || ' ' ||
				COALESCE(s.category, '')
			) LIKE LOWER($1)
		ORDER BY COALESCE(sd.created_at, s.created_at) DESC
	`, search)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var record models.SkillFull
		if err := rows.Scan(
			&record.ID,
			&record.Description,
			&record.Media,
			&record.CreatedAt,
			&record.Skill,
			&record.Exchange,
			&record.Username,
			&record.Raiting,
			&record.Category,
		); err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &records, nil
}

func (sr *SkillRepository) GetDescriptionBySkillID(ctx context.Context, skillID int) (*models.SkillDescription, error) {
	var desc models.SkillDescription
	err := sr.db.QueryRowContext(ctx, `
        SELECT 
            sd.id, sd.skill_id, sd.description, sd.media, sd.created_at,
            s.skill, s.exchange, s.username, s.raiting
        FROM skill_descriptions sd
        JOIN skills s ON s.id = sd.skill_id
        WHERE sd.skill_id = $1
    `, skillID).Scan(
		&desc.ID, &desc.SkillID, &desc.Description, &desc.Media, &desc.CreatedAt,
		&desc.Skill, &desc.Exchange, &desc.Username, &desc.Raiting,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &desc, err
}

func (sr *SkillRepository) GetAllDescriptions(ctx context.Context) ([]models.SkillDescription, error) {
	rows, err := sr.db.QueryContext(ctx, `
        SELECT sd.id, sd.skill_id, sd.description, sd.media, sd.created_at,
               s.skill, s.exchange, s.username, s.raiting
        FROM skill_descriptions sd
        JOIN skills s ON s.id = sd.skill_id
        ORDER BY sd.created_at DESC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var descs []models.SkillDescription
	for rows.Next() {
		var d models.SkillDescription
		if err := rows.Scan(&d.ID, &d.SkillID, &d.Description, &d.Media, &d.CreatedAt,
			&d.Skill, &d.Exchange, &d.Username, &d.Raiting); err != nil {
			return nil, err
		}
		descs = append(descs, d)
	}
	return descs, rows.Err()
}

package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SetJobSkills replaces a job's skill list with the given names.
// Missing skills are created. Names are matched without regard to
// upper/lower case, so "Go" and "go" are the same skill.
func SetJobSkills(jobID int, names []string) error {
	// Everything below happens in one transaction: all or nothing.
	tx, err := DB.Begin()
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	// If we return early with an error, Rollback undoes the work.
	// After a successful Commit, Rollback does nothing, so this is safe.
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM job_skills WHERE job_id = ?`, jobID); err != nil {
		return fmt.Errorf("clearing job skills: %w", err)
	}

	added := make(map[int]bool) // skill IDs already attached in this call

	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		skillID, err := findOrCreateSkill(tx, name)
		if err != nil {
			return err
		}
		if added[skillID] {
			continue
		}
		added[skillID] = true

		if _, err := tx.Exec(
			`INSERT INTO job_skills (job_id, skill_id) VALUES (?, ?)`,
			jobID, skillID,
		); err != nil {
			return fmt.Errorf("attaching skill to job: %w", err)
		}
	}

	return tx.Commit()
}

// findOrCreateSkill returns the ID of the skill with this name,
// creating it when it does not exist yet. It runs inside a transaction.
func findOrCreateSkill(tx *sql.Tx, name string) (int, error) {
	var id int

	// COLLATE NOCASE makes this comparison ignore upper/lower case.
	err := tx.QueryRow(
		`SELECT id FROM skills WHERE name = ? COLLATE NOCASE`, name,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("looking up skill: %w", err)
	}

	result, err := tx.Exec(`INSERT INTO skills (name) VALUES (?)`, name)
	if err != nil {
		return 0, fmt.Errorf("creating skill: %w", err)
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("getting skill ID: %w", err)
	}
	return int(newID), nil
}

// GetJobSkillNames returns the names of the skills a job requires.
func GetJobSkillNames(jobID int) ([]string, error) {
	return queryNames(`
		SELECT s.name
		FROM job_skills js
		JOIN skills s ON s.id = js.skill_id
		WHERE js.job_id = ?
		ORDER BY s.name`, jobID)
}

// GetUserSkillNames returns the names of the skills on a user's profile.
func GetUserSkillNames(userID int) ([]string, error) {
	return queryNames(`
		SELECT s.name
		FROM user_skills us
		JOIN skills s ON s.id = us.skill_id
		WHERE us.user_id = ?
		ORDER BY s.name`, userID)
}

// queryNames runs a query that returns one text column and collects it.
func queryNames(query string, args ...any) ([]string, error) {
	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying skill names: %w", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scanning skill name: %w", err)
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

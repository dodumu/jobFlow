package database_test

import (
	"slices"
	"testing"

	"jobFlow/database"
)

// createJobForSkillsTest inserts a company owner, a company and one job,
// and returns the job's ID.
func createJobForSkillsTest(t *testing.T) int {
	t.Helper()

	res, err := database.DB.Exec(`
		INSERT INTO users (first_name, last_name, username, password_hash, email, date_of_birth, role)
		VALUES ('Co', 'Owner', 'coowner', 'x', 'co@example.com', '1990-01-01', 'company')`)
	if err != nil {
		t.Fatal(err)
	}
	userID, _ := res.LastInsertId()

	res, err = database.DB.Exec(`
		INSERT INTO companies (user_id, company_name, description, website, location, industry, company_size)
		VALUES (?, 'Acme', 'd', 'https://acme.example', 'Lagos', 'Tech', '1-10')`, userID)
	if err != nil {
		t.Fatal(err)
	}
	companyID, _ := res.LastInsertId()

	res, err = database.DB.Exec(`
		INSERT INTO jobs (company_id, title, description, requirements, location, employment_type, salary_min, salary_max, deadline)
		VALUES (?, 'Backend Dev', 'd', 'r', 'Lagos', 'Full-time', 1, 2, '2099-01-01')`, companyID)
	if err != nil {
		t.Fatal(err)
	}
	jobID, _ := res.LastInsertId()

	return int(jobID)
}

func TestSetJobSkillsStoresAndDeduplicates(t *testing.T) {
	setupAIJobsTestDB(t)
	jobID := createJobForSkillsTest(t)

	// "Go", "go" and " GO " are one skill; the blank entry is ignored.
	err := database.SetJobSkills(jobID, []string{"Go", "go", " GO ", "", "SQL"})
	if err != nil {
		t.Fatal(err)
	}

	got, err := database.GetJobSkillNames(jobID)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Go", "SQL"}
	if !slices.Equal(got, want) {
		t.Fatalf("skills = %v, want %v", got, want)
	}
}

func TestSetJobSkillsReplacesTheOldList(t *testing.T) {
	setupAIJobsTestDB(t)
	jobID := createJobForSkillsTest(t)

	if err := database.SetJobSkills(jobID, []string{"Go", "SQL"}); err != nil {
		t.Fatal(err)
	}
	if err := database.SetJobSkills(jobID, []string{"Docker"}); err != nil {
		t.Fatal(err)
	}

	got, err := database.GetJobSkillNames(jobID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"Docker"}) {
		t.Fatalf("skills = %v, want [Docker]", got)
	}
}

func TestSetJobSkillsReusesExistingSkillRows(t *testing.T) {
	setupAIJobsTestDB(t)
	jobID := createJobForSkillsTest(t)

	if err := database.SetJobSkills(jobID, []string{"Go"}); err != nil {
		t.Fatal(err)
	}
	// Same skill typed in a different case, set again.
	if err := database.SetJobSkills(jobID, []string{"gO"}); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM skills`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected 1 skill row, got %d", count)
	}
}

func TestGetUserSkillNames(t *testing.T) {
	setupAIJobsTestDB(t)
	userID := createAIJobsTestUser(t, "skilled")

	if err := database.AddSkillsByName(userID, "Go"); err != nil {
		t.Fatal(err)
	}
	if err := database.AddSkillsByName(userID, "SQL"); err != nil {
		t.Fatal(err)
	}

	got, err := database.GetUserSkillNames(userID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"Go", "SQL"}) {
		t.Fatalf("skills = %v, want [Go SQL]", got)
	}
}

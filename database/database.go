package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type DBExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
}

var DB *sql.DB

func InitDB(path string) error {
	dsn := path +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("pinging database: %w", err)
	}

	DB = db

	if err := CreateTables(); err != nil {
		db.Close()
		DB = nil
		return fmt.Errorf("initializing database: %w", err)
	}

	return nil
}
func CreateTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		first_name TEXT NOT NULL,
		last_name TEXT NOT NULL,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		date_of_birth TEXT NOT NULL,
		role TEXT NOT NULL
			CHECK (role IN ('individual', 'company')),
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
		CREATE TABLE IF NOT EXISTS ai_jobs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		type TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'queued',
		input TEXT NOT NULL DEFAULT '{}',
		result TEXT,
		error TEXT,
		model TEXT,
		prompt_version TEXT,
		attempts INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		started_at DATETIME,
		finished_at DATETIME,

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_ai_jobs_status_created
		ON ai_jobs (status, created_at);
		
	CREATE TABLE IF NOT EXISTS password_reset_codes (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,

    	user_id INTEGER NOT NULL,

    	code_hash TEXT NOT NULL,

    	expires_at DATETIME NOT NULL,

    	attempts INTEGER NOT NULL DEFAULT 0,

    	verified_at DATETIME,

    	used_at DATETIME,

    	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    	FOREIGN KEY (user_id)
        	REFERENCES users(id)
        	ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS password_reset_authorizations (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	user_id INTEGER NOT NULL,
    	token_hash TEXT NOT NULL,
    	expires_at DATETIME NOT NULL,
    	used_at DATETIME,
    	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	
	CREATE TABLE IF NOT EXISTS companies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL UNIQUE,
		company_name TEXT NOT NULL,
		description TEXT NOT NULL,
		website TEXT NOT NULL,
		location TEXT NOT NULL,
		logo TEXT,
		industry TEXT NOT NULL,
		company_size TEXT NOT NULL,
		founded_year INTEGER,
		verification_status TEXT NOT NULL DEFAULT 'unverified',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS jobs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		company_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		requirements TEXT NOT NULL,
		location TEXT NOT NULL,
		employment_type TEXT NOT NULL,
		salary_min INTEGER NOT NULL,
		salary_max INTEGER NOT NULL,
		deadline DATETIME NOT NULL,
		status TEXT NOT NULL DEFAULT 'open'
			CHECK (status IN ('open', 'closed')),
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME,

		CHECK (salary_min >= 0),
		CHECK (salary_max >= salary_min),

		FOREIGN KEY (company_id)
			REFERENCES companies(id)
			ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS applications (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		job_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		cover_letter TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending'
			CHECK (status IN ('pending', 'accepted', 'rejected', 'withdrawn')),
		applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME,

		FOREIGN KEY (job_id)
			REFERENCES jobs(id)
			ON DELETE CASCADE,

		FOREIGN KEY (user_id)
			REFERENCES users(id)
			ON DELETE CASCADE,

			UNIQUE (user_id, job_id)
	);

	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		token TEXT NOT NULL UNIQUE,
		expires_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS login_attempts (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,

    	username TEXT NOT NULL,
    	ip_address TEXT NOT NULL,

    	failed_attempts INTEGER NOT NULL DEFAULT 0,

    	last_attempt_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    	blocked_until DATETIME,

    	UNIQUE (username, ip_address)
	);
	CREATE TABLE IF NOT EXISTS user_profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL UNIQUE,
		profile_picture TEXT,
		headline TEXT,
		bio TEXT,
		location TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME,

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS experiences (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		company TEXT NOT NULL,
		position TEXT NOT NULL,
		start_date DATETIME NOT NULL,
		end_date DATETIME,
		description TEXT,
		currently_working INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME,

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS education (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		institution TEXT NOT NULL,
		degree TEXT NOT NULL,
		field_of_study TEXT NOT NULL,
		start_date DATETIME NOT NULL,
		end_date DATETIME,
		description TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME,

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS skills (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);

	CREATE TABLE IF NOT EXISTS user_skills (
		user_id INTEGER NOT NULL,
		skill_id INTEGER NOT NULL,

		PRIMARY KEY (user_id, skill_id),

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (skill_id) REFERENCES skills(id) ON DELETE CASCADE
	);
		CREATE TABLE IF NOT EXISTS job_skills (
		job_id INTEGER NOT NULL,
		skill_id INTEGER NOT NULL,

		PRIMARY KEY (job_id, skill_id),

		FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE,
		FOREIGN KEY (skill_id) REFERENCES skills(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS user_preferences (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL UNIQUE,
		salary_min INTEGER,
		salary_max INTEGER,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME,

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS employment_types (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);

	CREATE TABLE IF NOT EXISTS user_employment_types (
		user_id INTEGER NOT NULL,
		employment_type_id INTEGER NOT NULL,

		PRIMARY KEY (user_id, employment_type_id),

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (employment_type_id) REFERENCES employment_types(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS work_arrangements (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);

	CREATE TABLE IF NOT EXISTS user_work_arrangements (
		user_id INTEGER NOT NULL,
		work_arrangement_id INTEGER NOT NULL,

		PRIMARY KEY (user_id, work_arrangement_id),

		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (work_arrangement_id) REFERENCES work_arrangements(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    user_id INTEGER,
    company_id INTEGER,

    content TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'normal',

    shared_post_id INTEGER,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE,
    FOREIGN KEY (shared_post_id) REFERENCES posts(id) ON DELETE SET NULL,

    CHECK (
        (user_id IS NOT NULL AND company_id IS NULL)
        OR
        (user_id IS NULL AND company_id IS NOT NULL)
    )
);

	CREATE TABLE IF NOT EXISTS post_likes (
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

		PRIMARY KEY (post_id, user_id),

		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS post_shares (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS follows (
		follower_id INTEGER NOT NULL,
		following_id INTEGER NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

		PRIMARY KEY (follower_id, following_id),

		FOREIGN KEY (follower_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (following_id) REFERENCES users(id) ON DELETE CASCADE,

		CHECK (follower_id != following_id)
	);

	CREATE TABLE IF NOT EXISTS notifications (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	user_id INTEGER NOT NULL,
    	actor_id INTEGER,
    	notification_type TEXT NOT NULL,
    	message TEXT NOT NULL,
    	link TEXT,
    	is_read BOOLEAN NOT NULL DEFAULT FALSE,
    	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    	FOREIGN KEY (user_id)
        	REFERENCES users(id)
        	ON DELETE CASCADE,

    	FOREIGN KEY (actor_id)
        	REFERENCES users(id)
        	ON DELETE SET NULL
	);

	CREATE INDEX IF NOT EXISTS idx_notifications_user_read_created
	ON notifications (user_id, is_read, created_at);
	`

	_, err := DB.Exec(query)
	if err != nil {
		return fmt.Errorf("creating tables: %w", err)
	}

	_, err = DB.Exec(`
		INSERT OR IGNORE INTO employment_types (name)
		VALUES
			('Full-time'),
			('Part-time'),
			('Contract'),
			('Internship'),
			('Freelance')
	`)
	if err != nil {
		return fmt.Errorf("seeding employment types: %w", err)
	}

	_, err = DB.Exec(`
		INSERT OR IGNORE INTO work_arrangements (name)
		VALUES
			('Remote'),
			('Hybrid'),
			('On-site')
	`)

	if err != nil {
		return fmt.Errorf("seeding work arrangements: %w", err)
	}

	// Add job_id to existing notifications tables when needed.
	var jobIDColumnExists bool

	rows, err := DB.Query(`PRAGMA table_info(notifications)`)
	if err != nil {
		return fmt.Errorf("checking notifications schema: %w", err)
	}

	for rows.Next() {
		var cid int
		var name, columnType string
		var notNull, primaryKey int
		var defaultValue sql.NullString

		if err := rows.Scan(
			&cid,
			&name,
			&columnType,
			&notNull,
			&defaultValue,
			&primaryKey,
		); err != nil {
			rows.Close()
			return fmt.Errorf("reading notifications schema: %w", err)
		}

		if name == "job_id" {
			jobIDColumnExists = true
		}
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterating notifications schema: %w", err)
	}
	rows.Close()

	if !jobIDColumnExists {
		_, err := DB.Exec(`
        ALTER TABLE notifications
        ADD COLUMN job_id INTEGER REFERENCES jobs(id) ON DELETE CASCADE
    `)
		if err != nil {
			return fmt.Errorf("adding job_id to notifications: %w", err)
		}
	}

	_, err = DB.Exec(`
    CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_job_notification
    ON notifications (user_id, job_id)
    WHERE notification_type = 'new_job'
      AND job_id IS NOT NULL
`)
	if err != nil {
		return fmt.Errorf("creating unique job notification index: %w", err)
	}

	return nil

}

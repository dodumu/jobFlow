package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"jobFlow/constants"
	"jobFlow/database"
	"jobFlow/matching"
	"jobFlow/models"
	"jobFlow/utils"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func JobsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, r)
		return
	}

	user, ok := currentUser(w, r, "You must be logged in to view jobs.")
	if !ok {
		return
	}

	jobs, err := database.GetJobs()
	if err != nil {
		log.Printf("JobsHandler GetJobs error: %v", err)
		serverError(w, r, "We couldn't load jobs right now.")
		return
	}

	data := models.JobsPageData{
		Jobs:      jobs,
		IsCompany: user.Role == constants.RoleCompany,
	}

	if err := utils.RenderTemplate(w, r, "jobs.html", data); err != nil {
		log.Printf("JobsHandler RenderTemplate jobs.html error: %v", err)
		return
	}
}

func JobDetailsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, r)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/jobs/")

	if idStr == "" {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Invalid Job",
			"A valid job ID is required.",
		)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Invalid Job",
			"The job ID provided is invalid.",
		)
		return
	}

	job, err := database.GetJobByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			notFound(w, r, "Job Not Found", "The job you're looking for could not be found.")
			return
		}

		log.Printf("JobDetailsHandler GetJobByID error: %v", err)
		serverError(w, r, "We couldn't load this job right now.")
		return
	}

	userID, ok := utils.GetUserID(r)
	if !ok {
		unauthorized(w, r, "You must be logged in to view this job.")
		return
	}

	user, err := database.GetUserByID(userID)
	if err != nil {
		log.Printf("JobDetailsHandler GetUserByID error: %v", err)
		serverError(w, r, "We couldn't load your account information.")
		return
	}

	canEdit := false

	if user.Role == constants.RoleCompany {
		company, err := database.GetCompanyByUserID(userID)
		if err != nil {
			log.Printf("JobDetailsHandler GetCompanyByUserID error: %v", err)
		} else if company.ID == job.CompanyID {
			canEdit = true
		}
	}
	skills, err := database.GetJobSkillNames(job.ID)
	if err != nil {
		log.Printf("JobDetailsHandler GetJobSkillNames error: %v", err)
	}
	data := models.JobDetailsData{
		Job:      job,
		CanEdit:  canEdit,
		UserRole: user.Role,
		Skills:   skills,
	}
	if user.Role == constants.RoleIndividual && len(skills) > 0 {
		mine, err := database.GetUserSkillNames(userID)
		if err != nil {
			log.Printf("JobDetailsHandler GetUserSkillNames error: %v", err)
		} else {
			result := matching.Score(skills, mine)
			data.ShowMatch = true
			data.MatchScore = result.Score
			data.MatchedSkills = result.Matched
			data.MissingSkills = result.Missing
		}
	}
	if err := utils.RenderTemplate(w, r, "job.html", data); err != nil {
		log.Printf(
			"JobDetailsHandler RenderTemplate job.html error: %v",
			err,
		)
		return
	}
}
func CreateJobHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := utils.GetUserID(r)
	if !ok {
		unauthorized(w, r, "You must be logged in to create a job.")
		return
	}

	company, err := database.GetCompanyByUserID(userID)
	if err != nil {
		forbidden(w, r, "Only company accounts can create jobs.")
		return
	}

	switch r.Method {
	case http.MethodGet:
		data := struct {
			CompanyID int
		}{
			CompanyID: company.ID,
		}

		if err := utils.RenderTemplate(
			w,
			r,
			"create-job.html",
			data,
		); err != nil {
			log.Printf(
				"CreateJobHandler RenderTemplate create-job.html error: %v",
				err,
			)
			return
		}

	case http.MethodPost:
		title := strings.TrimSpace(r.FormValue("title"))
		description := strings.TrimSpace(r.FormValue("description"))
		requirements := strings.TrimSpace(r.FormValue("requirements"))
		location := strings.TrimSpace(r.FormValue("location"))
		employmentType := strings.TrimSpace(r.FormValue("employment_type"))
		salaryMin := strings.TrimSpace(r.FormValue("salary_min"))
		salaryMax := strings.TrimSpace(r.FormValue("salary_max"))
		deadlineStr := strings.TrimSpace(r.FormValue("deadline"))
		skills, err := utils.ParseSkills(r.FormValue("skills"))
		if err != nil {
			RenderError(w, r, http.StatusBadRequest, "Invalid Skills", err.Error())
		}

		if title == "" ||
			description == "" ||
			requirements == "" ||
			location == "" ||
			employmentType == "" ||
			salaryMin == "" ||
			salaryMax == "" ||
			deadlineStr == "" {

			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Missing Information",
				"Please complete all required job fields.",
			)
			return
		}

		minSalary, err := strconv.Atoi(salaryMin)
		if err != nil || minSalary < 0 {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Salary",
				"Minimum salary must be a valid non-negative number.",
			)
			return
		}

		maxSalary, err := strconv.Atoi(salaryMax)
		if err != nil || maxSalary < 0 {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Salary",
				"Maximum salary must be a valid non-negative number.",
			)
			return
		}

		if minSalary > maxSalary {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Salary Range",
				"Minimum salary cannot be greater than maximum salary.",
			)
			return
		}

		deadline, err := time.Parse("2006-01-02", deadlineStr)
		if err != nil {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Deadline",
				"Please provide a valid application deadline.",
			)
			return
		}

		job := models.Job{
			CompanyID:      company.ID,
			Title:          title,
			Description:    description,
			Requirements:   requirements,
			Location:       location,
			EmploymentType: employmentType,
			SalaryMin:      minSalary,
			SalaryMax:      maxSalary,
			Deadline:       deadline,
			Status:         constants.JobStatusOpen,
		}

		newJob, err := database.CreateJob(job)
		if err != nil {
			log.Printf("CreateJobHandler CreateJob error: %v", err)
			serverError(w, r, "We couldn't create the job right now.")
			return
		}

		if err := database.SetJobSkills(newJob, skills); err != nil {
			log.Printf("CreateJobHandler SetJobSkills error: %v", err)
			serverError(w, r, "The job was created, but its skills could ot be saved. Please edite the job and try againg")
		}

		http.Redirect(
			w,
			r,
			fmt.Sprintf("/jobs/%d", newJob),
			http.StatusSeeOther,
		)

	default:
		methodNotAllowed(w, r)
	}
}
func EditJobHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {

		methodNotAllowed(w, r)
		return
	}

	userID, ok := utils.GetUserID(r)
	if !ok {
		unauthorized(w, r, "You must be logged in to edit a job.")
		return
	}

	jobID := strings.TrimPrefix(r.URL.Path, "/jobs/")
	jobID = strings.TrimSuffix(jobID, "/edit")

	jobIDInt, err := strconv.Atoi(jobID)
	if err != nil || jobIDInt <= 0 {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Invalid Job",
			"The job ID provided is invalid.",
		)
		return
	}

	job, err := database.GetJobByID(jobIDInt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			notFound(w, r, "Job Not Found", "The job you're looking for could not be found.")
			return
		}

		log.Printf("EditJobHandler GetJobByID error: %v", err)
		serverError(w, r, "We couldn't load this job right now.")
		return
	}

	company, err := database.GetCompanyByUserID(userID)
	if err != nil {
		forbidden(w, r, "Only company accounts can edit jobs.")
		return
	}

	if job.CompanyID != company.ID {
		forbidden(w, r, "You don't have permission to edit this job.")
		return
	}

	if r.Method == http.MethodGet {
		names, err := database.GetJobSkillNames(job.ID)
		if err != nil {
			log.Printf("EditJobHandler GetJobSkillNames error: %v", err)
		}

		data := struct {
			models.Job
			SkillsText string
		}{
			Job:        job,
			SkillsText: strings.Join(names, ", "),
		}

		if err := utils.RenderTemplate(w, r, "edit-job.html", data); err != nil {
			log.Printf("EditJobHandler RenderTemplate edit-job.html errror: %v", err)
		}
		return
	}

	if r.Method == http.MethodPost {
		title := strings.TrimSpace(r.FormValue("title"))
		description := strings.TrimSpace(r.FormValue("description"))
		location := strings.TrimSpace(r.FormValue("location"))
		employmentType := strings.TrimSpace(r.FormValue("employment_type"))
		salaryMin := strings.TrimSpace(r.FormValue("salary_min"))
		salaryMax := strings.TrimSpace(r.FormValue("salary_max"))
		deadlineStr := strings.TrimSpace(r.FormValue("deadline"))
		skills, err := utils.ParseSkills(r.FormValue("skills"))
		if err != nil {
			RenderError(w, r, http.StatusBadRequest, "invalid skills", err.Error())
		}

		if title == "" ||
			description == "" ||
			location == "" ||
			employmentType == "" ||
			salaryMin == "" ||
			salaryMax == "" ||
			deadlineStr == "" {

			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Missing Information",
				"Please complete all required job fields.",
			)
			return
		}

		minSalary, err := strconv.Atoi(salaryMin)
		if err != nil || minSalary < 0 {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Salary",
				"Minimum salary must be a valid non-negative number.",
			)
			return
		}

		maxSalary, err := strconv.Atoi(salaryMax)
		if err != nil || maxSalary < 0 {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Salary",
				"Maximum salary must be a valid non-negative number.",
			)
			return
		}

		if minSalary > maxSalary {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Salary Range",
				"Minimum salary cannot be greater than maximum salary.",
			)
			return
		}

		deadline, err := time.Parse("2006-01-02", deadlineStr)
		if err != nil {
			RenderError(
				w,
				r,
				http.StatusBadRequest,
				"Invalid Deadline",
				"Please provide a valid application deadline.",
			)
			return
		}

		job.Title = title
		job.Description = description
		job.Location = location
		job.EmploymentType = employmentType
		job.SalaryMin = minSalary
		job.SalaryMax = maxSalary
		job.Deadline = deadline

		if err := database.UpdateJob(job.ID, job); err != nil {
			log.Printf("EditJobHandler UpdateJob error: %v", err)
			serverError(w, r, "We couldn't update this job right now.")
			return
		}

		if err := database.SetJobSkills(job.ID, skills); err != nil {
			log.Printf("EditJobHandler SetJobSkills error: %v", err)
			serverError(w, r, "The Job was updated, but its skill could not be saved. Please edit the job and try again")
			return
		}
		http.Redirect(
			w,
			r,
			fmt.Sprintf("/jobs/%d", job.ID),
			http.StatusSeeOther,
		)
	}
}
func CloseJobHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, r)
		return
	}
	userID, ok := utils.GetUserID(r)
	if !ok {
		unauthorized(w, r, "You must be logged in to close a job.")
		return
	}

	jobID, err := utils.GetPathID(r, "id")
	if err != nil || jobID <= 0 {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Invalid Job",
			"The job ID provided is invalid.",
		)
		return
	}

	job, err := database.GetJobByID(jobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			notFound(w, r, "Job Not Found", "The job you're looking for could not be found.")
			return
		}

		log.Printf("CloseJobHandler GetJobByID error: %v", err)
		serverError(w, r, "We couldn't load this job right now.")
		return
	}

	company, err := database.GetCompanyByUserID(userID)
	if err != nil {
		forbidden(w, r, "Only company accounts can close jobs.")
		return
	}

	if job.CompanyID != company.ID {
		forbidden(w, r, "You don't have permission to close this job.")
		return
	}

	if job.Status == constants.JobStatusClosed {
		http.Redirect(
			w,
			r,
			fmt.Sprintf("/jobs/%d", job.ID),
			http.StatusSeeOther,
		)
		return
	}

	if err := database.CloseJob(job.ID); err != nil {
		log.Printf("CloseJobHandler CloseJob error: %v", err)
		serverError(w, r, "We couldn't close this job right now.")
		return
	}

	http.Redirect(
		w,
		r,
		fmt.Sprintf("/jobs/%d", job.ID),
		http.StatusSeeOther,
	)
}
func ApplyJobHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		methodNotAllowed(w, r)
		return
	}

	user, ok := currentUser(w, r, "You must be logged in to apply for a job.")
	if !ok {
		return
	}

	jobID := strings.TrimPrefix(r.URL.Path, "/jobs/")
	jobID = strings.TrimSuffix(jobID, "/apply")

	jobIDInt, err := strconv.Atoi(jobID)
	if err != nil || jobIDInt <= 0 {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Invalid Job",
			"The job ID provided is invalid.",
		)
		return
	}

	job, err := database.GetJobByID(jobIDInt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			notFound(w, r, "Job Not Found", "The job you're looking for could not be found.")
			return
		}

		log.Printf("ApplyJobHandler GetJobByID error: %v", err)
		serverError(w, r, "We couldn't load this job right now.")
		return
	}

	if job.Status != constants.JobStatusOpen {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Applications Closed",
			"This job is no longer accepting applications.",
		)
		return
	}
	if job.DeadlinePassed(time.Now().UTC()) {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Application Closed",
			"The deadline for this job has passed.",
		)
		return
	}

	if user.Role != constants.RoleIndividual {
		forbidden(w, r, "Only individual accounts can apply for jobs.")
		return
	}

	hasApplied, err := database.HasUserApplied(jobIDInt, user.ID)
	if err != nil {
		log.Printf("ApplyJobHandler HasUserApplied error: %v", err)
		serverError(w, r, "We couldn't check your application status.")
		return
	}

	if hasApplied {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Already Applied",
			"You have already applied for this job.",
		)
		return
	}

	if r.Method == http.MethodGet {
		err = utils.RenderTemplate(w, r, "apply-job.html", job)
		if err != nil {
			log.Printf(
				"ApplicationHandler RenderTemplate applications.html error: %v",
				err)
		}

		return
	}

	coverLetter := strings.TrimSpace(r.FormValue("cover_letter"))

	if coverLetter == "" {
		RenderError(
			w,
			r,
			http.StatusBadRequest,
			"Cover Letter Required",
			"Please provide a cover letter before submitting your application.",
		)
		return
	}

	application := models.Application{
		JobID:       jobIDInt,
		UserID:      user.ID,
		CoverLetter: coverLetter,
		Status:      "pending",
	}

	applicationID, err := database.CreateApplication(application)
	if err != nil {
		log.Printf("ApplyJobHandler CreateApplication error: %v", err)
		serverError(w, r, "We couldn't submit your application right now.")
		return
	}
	company, err := database.GetCompanyByID(job.CompanyID)
	if err != nil {
		log.Printf("ApplyJObHandler GetCompanyByID error: %v", err)
	} else {
		_, err = database.CreateNotification(
			int64(company.UserID),
			sql.NullInt64{Int64: int64(user.ID), Valid: true},
			"application",
			fmt.Sprintf("%s applied for %s", user.FirstName, job.Title),
			fmt.Sprintf("/applications/%d", applicationID),
		)
	}
	http.Redirect(w, r, fmt.Sprintf("/applications/%d", applicationID), http.StatusSeeOther)
}

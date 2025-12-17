package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"session-17/service"
	"strconv"
	"strings"
)

type SubmissionHandler struct {
	SubmissionService service.SubmissionService
	Templates *template.Template
}

func NewSubmissionHandler(templates *template.Template, submissionService service.SubmissionService) SubmissionHandler {
	return SubmissionHandler{
		SubmissionService: submissionService,
		Templates: templates,
	}
}

// Retrieve all submissions by lecturer
func (SubmissionHandler *SubmissionHandler) List(w http.ResponseWriter, r *http.Request) {
	// get lecturer id
	c, _ := r.Cookie("session")
	idStr := strings.TrimPrefix(c.Value, "lumos-")
	lecturerID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid lecturer ID", http.StatusBadRequest)
		return
	}

	submissions, err := SubmissionHandler.SubmissionService.GetAllSubmissions(lecturerID)
	if err != nil {
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := SubmissionHandler.Templates.ExecuteTemplate(w, "submission", submissions); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Retrieve all submissions by student
func (SubmissionHandler *SubmissionHandler) ListStudent(w http.ResponseWriter, r *http.Request) {
	// get lecturer id
	c, _ := r.Cookie("session")
	idStr := strings.TrimPrefix(c.Value, "lumos-")
	studentID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	submissions, err := SubmissionHandler.SubmissionService.GetStudentSubmissions(studentID)
	if err != nil {
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := SubmissionHandler.Templates.ExecuteTemplate(w, "submission_student", submissions); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// See grade form
func (h *SubmissionHandler) GradeView(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	assignmentIDStr := r.URL.Query().Get("assignment_id")

	assignmentID, _ := strconv.Atoi(assignmentIDStr)

	studentIDStr := r.URL.Query().Get("student_id")

	studentID, _ := strconv.Atoi(studentIDStr)

	fmt.Println("id :", assignmentID)
	fmt.Println("id :", studentID)

	submission, err := h.SubmissionService.FindSubmission(studentID, assignmentID)
	if err != nil {
		return
	}
	
	if err := h.Templates.ExecuteTemplate(w, "grade_form", submission); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}


// Update grade
func (SubmissionHandler *SubmissionHandler) UpdateGrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/lecturer/grade", http.StatusSeeOther)
		return
	}

	// get assignment id
	assignmentID, err := strconv.Atoi(r.FormValue("assignment_id"))
	if err != nil {
		http.Error(w, "Invalid assignment ID", http.StatusBadRequest)
		return
	}

	// get student id
	studentID, err := strconv.Atoi(r.FormValue("student_id"))
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	// get grade
	grade, err := strconv.ParseFloat(r.FormValue("grade"), 64)
	if err != nil {
		http.Error(w, "Invalid grade", http.StatusBadRequest)
		return
	}

	// update grade
	if err := SubmissionHandler.SubmissionService.GradeSubmission(studentID, assignmentID, grade); err != nil {
		http.Error(w, "error submit grade", http.StatusBadRequest)
		return
	}

	// redirect to submission list
	http.Redirect(w, r, "/lecturer/submissions", http.StatusSeeOther)
}
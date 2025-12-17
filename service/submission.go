// service/lecturer_service.go
package service

import (
	"fmt"
	"session-17/model"
	"session-17/repository"
)

type SubmissionService interface {
	GetAllSubmissions(lecturerId int) ([]model.Submission, error)
	GradeSubmission(studentID, assignmentID int, grade float64) error
	FindSubmission(studentID, assignmentID int) (*model.Submission, error)
	GetStudentSubmissions(studentID int) ([]model.Submission, error)
}

type submissionService struct {
	Repo repository.Repository
}

func NewSubmissionService(subRepo repository.Repository) SubmissionService {
	return &submissionService{
		Repo: subRepo,
	}
}

func (submissionService *submissionService) GetAllSubmissions(lecturerId int) ([]model.Submission, error) {
	return submissionService.Repo.SubmissionRepo.GetAllWithStudentAndAssignment(lecturerId)
}

func (submissionService *submissionService) GetStudentSubmissions(studentID int) ([]model.Submission, error) {
	return submissionService.Repo.SubmissionRepo.GetStudentSubmissions(studentID)
}

func (submissionService *submissionService) FindSubmission(studentID, assignmentID int) (*model.Submission, error) {
	return submissionService.Repo.SubmissionRepo.FindByStudentAndAssignment(studentID, assignmentID)
}

func (s *submissionService) GradeSubmission(studentID, assignmentID int, grade float64) error {	
	// Cek apakah submission-nya ada
	sub, err := s.Repo.SubmissionRepo.FindByStudentAndAssignment(studentID, assignmentID)
	if err != nil {
		return fmt.Errorf("submission not found: %w", err)
	}

	// Update nilai
	sub.Grade = &grade
	fmt.Println(studentID, assignmentID)
	fmt.Println(sub)
	
	return s.Repo.SubmissionRepo.UpdateGrade(sub)
}

package services

import (
	"github.com/ASPCODES/ObservAI/apps/api/internal/errors"
	"github.com/ASPCODES/ObservAI/apps/api/internal/models"
	"github.com/ASPCODES/ObservAI/apps/api/internal/repositories"
	"github.com/google/uuid"
)

type ProjectService interface {
	Create(userID uuid.UUID, name, description string) (*models.Project, error)
	List(userID uuid.UUID) ([]models.Project, error)
	Get(id uuid.UUID, userID uuid.UUID) (*models.Project, error)
	Update(id uuid.UUID, userID uuid.UUID, name, description string) (*models.Project, error)
	Delete(id uuid.UUID, userID uuid.UUID) error
}

type projectService struct {
	repo repositories.ProjectRepository
}

func NewProjectService(repo repositories.ProjectRepository) ProjectService {
	return &projectService{repo}
}

func (s *projectService) Create(userID uuid.UUID, name, description string) (*models.Project, error) {
	project := &models.Project{
		UserID:      userID,
		Name:        name,
		Description: description,
	}
	if err := s.repo.Create(project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *projectService) List(userID uuid.UUID) ([]models.Project, error) {
	return s.repo.ListByUserID(userID)
}

func (s *projectService) Get(id uuid.UUID, userID uuid.UUID) (*models.Project, error) {
	project, err := s.repo.GetByID(id, userID)
	if err != nil {
		return nil, errors.ErrProjectNotFound
	}
	return project, nil
}

func (s *projectService) Update(id uuid.UUID, userID uuid.UUID, name, description string) (*models.Project, error) {
	project, err := s.repo.GetByID(id, userID)
	if err != nil {
		return nil, errors.ErrProjectNotFound
	}

	project.Name = name
	project.Description = description

	if err := s.repo.Update(project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *projectService) Delete(id uuid.UUID, userID uuid.UUID) error {
	if _, err := s.repo.GetByID(id, userID); err != nil {
		return errors.ErrProjectNotFound
	}
	return s.repo.Delete(id, userID)
}

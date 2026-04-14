package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/hardikbhati/taskflow/internal/model"
	"github.com/hardikbhati/taskflow/internal/repository"
)

var ErrForbidden = errors.New("forbidden")

type ProjectService struct {
	projectRepo repository.ProjectRepository
}

func NewProjectService(projectRepo repository.ProjectRepository) *ProjectService {
	return &ProjectService{projectRepo: projectRepo}
}

func (s *ProjectService) Create(ctx context.Context, ownerID uuid.UUID, req *model.CreateProjectRequest) (*model.Project, error) {
	project := &model.Project{
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     ownerID,
	}
	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *ProjectService) List(ctx context.Context, userID uuid.UUID, page, limit int) ([]model.Project, int, error) {
	offset := (page - 1) * limit
	return s.projectRepo.List(ctx, userID, limit, offset)
}

func (s *ProjectService) GetByID(ctx context.Context, id uuid.UUID) (*model.Project, error) {
	return s.projectRepo.GetByID(ctx, id)
}

func (s *ProjectService) Update(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, req *model.UpdateProjectRequest) (*model.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if project.OwnerID != userID {
		return nil, ErrForbidden
	}

	if req.Name != nil {
		project.Name = *req.Name
	}
	if req.Description != nil {
		project.Description = *req.Description
	}

	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *ProjectService) Delete(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) error {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}

	if project.OwnerID != userID {
		return ErrForbidden
	}

	return s.projectRepo.Delete(ctx, projectID)
}

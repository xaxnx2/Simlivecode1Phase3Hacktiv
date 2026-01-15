package service

import (
	model "simlivecode11/Model"
	repository "simlivecode11/Repository"
)

type GameService struct {
	repo repository.GameRepository
}

func NewGameServ(repo repository.GameRepository) GameService {
	return GameService{repo: repo}
}

func (s *GameService) Create(g model.Game) error {
	return s.repo.Create(g)
}

func (s *GameService) Get() ([]model.Game, error) {
	return s.repo.Get()
}

func (s *GameService) GetById(g model.Game) (model.Game, error) {
	return s.repo.GetById(g)
}

func (s *GameService) Update(g model.Game) error {
	return s.repo.Update(g)
}

func (s *GameService) Delete(g model.Game) error {
	return s.repo.Delete(g)
}

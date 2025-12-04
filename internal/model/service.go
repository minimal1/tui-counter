package model

type Repository interface {
	Get() (int, error)
	Reset() error
	Increment() error
	Decrement() error
}

type CountService struct {
	repository Repository
}

func NewCountService(repository Repository) *CountService {
	service := CountService{
		repository: repository,
	}

	return &service
}

func (cs *CountService) CurrentCount() (int, error) {
	return cs.repository.Get()
}

func (cs *CountService) UpCount() error {
	return cs.repository.Increment()
}

func (cs *CountService) DownCount() error {
	return cs.repository.Decrement()
}

func (cs *CountService) ResetCount() error {
	return cs.repository.Reset()
}

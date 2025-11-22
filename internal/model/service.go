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

func (cs *CountService) CurrentCount() int {
	count, _ := cs.repository.Get()

	return count
}

func (cs *CountService) UpCount() error {
	cs.repository.Increment()

	return nil
}

func (cs *CountService) DownCount() error {
	cs.repository.Decrement()

	return nil
}

func (cs *CountService) ResetCount() error {
	cs.repository.Reset()

	return nil
}

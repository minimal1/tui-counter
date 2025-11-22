package model

type MemoryRepository struct {
	value int
}

func NewMemoryRepository() *MemoryRepository {
	repository := MemoryRepository{
		value: 0,
	}

	return &repository
}

func (mr *MemoryRepository) Get() (int, error) {
	return mr.value, nil
}
func (mr *MemoryRepository) Increment() error {
	mr.value += 1

	return nil
}
func (mr *MemoryRepository) Decrement() error {
	mr.value -= 1

	return nil
}
func (mr *MemoryRepository) Reset() error {
	mr.value = 0

	return nil
}

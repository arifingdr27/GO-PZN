package simples

type BarRepository struct {
}

func NewBarRepository() *BarRepository {
	return &BarRepository{}
}

type BarService struct {
	*BarRepository
}

func NewBarService(barService *BarRepository) *BarService {
	return &BarService{
		BarRepository: barService,
	}
}

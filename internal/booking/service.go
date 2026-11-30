package booking

type Service struct {
	store BookingStore // DI
}

func NewService(store BookingStore) *Service {
	return &Service{store: store}
}

func (s *Service) Book(b Booking) error {
	return s.store.Book(b)
}

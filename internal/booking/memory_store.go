package booking

type MemoryStore struct {
	bookings map[string]Booking // "A2"(seatID) -> booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{bookings: make(map[string]Booking)}
}

func (s *MemoryStore) Book(b Booking) error {
	if _, exists := s.bookings[b.SeatID]; exists {
		return ErrSeatAlreadyBooked
	}

	s.bookings[b.SeatID] = b

	return nil
}

func (s *MemoryStore) ListBookings(movieID string) []Booking {
	list := make([]Booking, 0)
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			list = append(list, b)
		}
	}

	return list
}

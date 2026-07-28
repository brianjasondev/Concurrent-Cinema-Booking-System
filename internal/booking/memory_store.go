package booking

type MemoryStore struct{
	bookings map[string]Booking
}

func NewMemoryStore() *MemoryStore{
	return &MemoryStore{
		bookings: map[string]Booking{},
	}
}
func (s *MemoryStore) Book(b Booking) error{
	if _, exists := s.bookings[b.SeatID]; exists{
		return ErrSeatAlreadyBooked
	}

	s.bookings[b.seatID]=b
	return nil
}
func(s *MemoryStore)	ListBookings(movieID string) []Booking{
	var result []Booking
	for _, b := range s.bookings{
		if b.MovieID = moovieID{
			result = append(result,b)
		}
	}
	return result
}
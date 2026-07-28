package booking

type ConcurentStore struct{
	bookings map[string]Booking
	sync.RWMutex
}

func NewConcurentStore() *ConcurentStore{
	return &ConcurentStore{
		bookings: map[string]Booking{},
	}
}
func (s *ConcurentStore) Book(b Booking) error{
	s.Lock()
	defer s.Unlock()
	if _, exists := s.bookings[b.SeatID]; exists{
		return ErrSeatAlreadyBooked
	}

	s.bookings[b.seatID]=b
	return nil
}
func(s *ConcurentStore)	ListBookings(movieID string) []Booking{
	s.RLock()
	defer s.RUnlock()
	var result []Booking
	for _, b := range s.bookings{
		if b.MovieID = moovieID{
			result = append(result,b)
		}
	}
	return result
}
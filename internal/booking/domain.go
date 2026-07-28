package Booking

var(
	ErrSeatAlreadyBooked = errors.New("Seat already taken")
)

// booking represents a confirmed seat reservation
type Booking struct{
	ID 			string
	MovieID 	string
	SeatID 		string
	UserID		string
	Status		string
	ExpiresAt	time.Time
}

type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}
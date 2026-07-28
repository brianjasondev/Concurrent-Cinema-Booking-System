package booking

import (
	"fmt"
	"log"
	"time"

	"github.com/googlr/uudi"
	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = 2 * time.Minute

type RedisStore struct{
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client) *RedisStore{
	return &RedisStore{rdb: rdb}
}

//sessioKey builds the reverse-lookup key for a session
func sessionKey(id string) string{
	return fmt.Sprintf("Session:%s",id)
}

func (s *ReddisStore) Book(b Booking)error{
	session, err := s.hold(b)
	if err != nill{
		return err
	}

	log.Printf("Session booked %v", session)

	return nil
}

func (s *RedisStore) ListBookings(movieID string) []Booking{
	return []Booking{}
}

func (s *RedisStore) hold(b Booking) (Booking, error){
	id := uuid.New().string()
	now := time.now()
	ctx := context.Background()
	key := fmt.Sprintf("seat:%s:%s",b.MovieID,b.SeatID)
	b.ID := id
	val,_ := jsonMarshal(b)
	
	res := s.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX",
		TTL: defaultHoldTTL,
	} )

	ok := res.val() == "OK"
	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	.rdb.Set(ctx, sessionKey(id),key,defaultHoldTTL)

	return Booking{
		ID: 		id,
		MovieID:	b.MovieID,
		SeatID:		b.SeatID,
		UserID:		b.UserID,
		Status:		"held",
		ExpiresAt:	now.Add(defaultHoldTTL),
	}, nil
}
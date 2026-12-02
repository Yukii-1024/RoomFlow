package statistics

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

type DashboardCounts struct {
	TotalRooms       int
	OccupiedRooms    int
	AvailableRooms   int
	UnavailableRooms int
	TodayCheckIns    int
	TodayCheckOuts   int
}

func (r *Repository) Dashboard(ctx context.Context, hotelID int64, today time.Time) (DashboardCounts, error) {
	var c DashboardCounts
	var activeRooms int
	err := r.db.QueryRow(ctx,
		`SELECT
		     (SELECT count(*)::int FROM rooms WHERE hotel_id = $1) AS total_rooms,
		     (SELECT count(*)::int FROM rooms WHERE hotel_id = $1 AND status = 'active') AS active_rooms,
		     (SELECT count(*)::int FROM rooms WHERE hotel_id = $1 AND status <> 'active') AS unavailable_rooms,
		     (SELECT count(*)::int FROM bookings
		       WHERE hotel_id = $1 AND status IN ('confirmed', 'checked_in')
		         AND check_in <= $2 AND check_out > $2) AS booked_rooms,
		     (SELECT count(*)::int FROM bookings
		       WHERE hotel_id = $1 AND status <> 'cancelled' AND check_in = $2) AS today_check_ins,
		     (SELECT count(*)::int FROM bookings
		       WHERE hotel_id = $1 AND status IN ('checked_in', 'checked_out')
		         AND check_out = $2) AS today_check_outs`,
		hotelID, today).
		Scan(&c.TotalRooms, &activeRooms, &c.UnavailableRooms, &c.OccupiedRooms,
			&c.TodayCheckIns, &c.TodayCheckOuts)
	if err != nil {
		return DashboardCounts{}, err
	}
	if c.OccupiedRooms > activeRooms {
		c.OccupiedRooms = activeRooms
	}
	c.AvailableRooms = activeRooms - c.OccupiedRooms
	return c, nil
}

type OccupancyCounts struct {
	ActiveRooms        int
	OccupiedRoomNights int
}

func (r *Repository) Occupancy(ctx context.Context, hotelID int64, start, end time.Time) (OccupancyCounts, error) {
	var c OccupancyCounts
	err := r.db.QueryRow(ctx,
		`SELECT
		     (SELECT count(*)::int FROM rooms WHERE hotel_id = $1 AND status = 'active') AS active_rooms,
		     COALESCE((
		         SELECT SUM(LEAST(check_out, $3::date) - GREATEST(check_in, $2::date))
		         FROM bookings
		         WHERE hotel_id = $1 AND status <> 'cancelled'
		           AND check_in < $3 AND check_out > $2
		     ), 0)::int AS occupied_room_nights`,
		hotelID, start, end).
		Scan(&c.ActiveRooms, &c.OccupiedRoomNights)
	if err != nil {
		return OccupancyCounts{}, err
	}
	return c, nil
}

type roomStatusRoomRow struct {
	ID           int64
	RoomNo       string
	RoomTypeName string
	Status       string
}

type roomStatusBookingRow struct {
	ID          int64
	RoomID      int64
	BookingNo   string
	ContactName string
	CheckIn     time.Time
	CheckOut    time.Time
	Status      string
}

// RoomStatus loads the physical rooms of a hotel, the bookings occupying them
// within [start, end), and the number of still unassigned confirmed bookings.
func (r *Repository) RoomStatus(ctx context.Context, hotelID int64, start, end time.Time) ([]roomStatusRoomRow, []roomStatusBookingRow, int, error) {
	rows, err := r.db.Query(ctx,
		`SELECT r.id, r.room_no, rt.name, r.status
		 FROM rooms r
		 JOIN room_types rt ON rt.hotel_id = r.hotel_id AND rt.id = r.room_type_id
		 WHERE r.hotel_id = $1
		 ORDER BY r.room_no, r.id`,
		hotelID)
	if err != nil {
		return nil, nil, 0, err
	}
	rooms, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (roomStatusRoomRow, error) {
		var room roomStatusRoomRow
		err := row.Scan(&room.ID, &room.RoomNo, &room.RoomTypeName, &room.Status)
		return room, err
	})
	if err != nil {
		return nil, nil, 0, err
	}

	bookingRows, err := r.db.Query(ctx,
		`SELECT id, room_id, COALESCE(booking_no, ''), contact_name, check_in, check_out, status
		 FROM bookings
		 WHERE hotel_id = $1 AND room_id IS NOT NULL
		   AND status IN ('confirmed', 'checked_in')
		   AND check_in < $3 AND check_out > $2
		 ORDER BY room_id, check_in, id`,
		hotelID, start, end)
	if err != nil {
		return nil, nil, 0, err
	}
	bookings, err := pgx.CollectRows(bookingRows, func(row pgx.CollectableRow) (roomStatusBookingRow, error) {
		var b roomStatusBookingRow
		err := row.Scan(&b.ID, &b.RoomID, &b.BookingNo, &b.ContactName, &b.CheckIn, &b.CheckOut, &b.Status)
		return b, err
	})
	if err != nil {
		return nil, nil, 0, err
	}

	var unassigned int
	err = r.db.QueryRow(ctx,
		`SELECT count(*)::int
		 FROM bookings
		 WHERE hotel_id = $1 AND room_id IS NULL AND status = 'confirmed'
		   AND check_in < $3 AND check_out > $2`,
		hotelID, start, end).Scan(&unassigned)
	if err != nil {
		return nil, nil, 0, err
	}
	return rooms, bookings, unassigned, nil
}

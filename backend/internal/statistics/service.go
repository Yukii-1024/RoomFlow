package statistics

import (
	"context"
	"time"

	"github.com/Yukii-1024/RoomFlow/backend/internal/hotel"
	"github.com/Yukii-1024/RoomFlow/backend/internal/httpx"
	"github.com/Yukii-1024/RoomFlow/backend/internal/money"
)

type Service struct {
	repo   *Repository
	hotels *hotel.Service
}

func NewService(repo *Repository, hotels *hotel.Service) *Service {
	return &Service{repo: repo, hotels: hotels}
}

type Dashboard struct {
	HotelID          int64
	TotalRooms       int
	OccupiedRooms    int
	AvailableRooms   int
	UnavailableRooms int
	TodayCheckIns    int
	TodayCheckOuts   int
}

func (s *Service) Dashboard(ctx context.Context, managerID, hotelID int64) (Dashboard, error) {
	if err := s.hotels.RequireManager(ctx, managerID, hotelID); err != nil {
		return Dashboard{}, err
	}
	counts, err := s.repo.Dashboard(ctx, hotelID, httpx.Today())
	if err != nil {
		return Dashboard{}, httpx.Internal(err)
	}
	return Dashboard{
		HotelID:          hotelID,
		TotalRooms:       counts.TotalRooms,
		OccupiedRooms:    counts.OccupiedRooms,
		AvailableRooms:   counts.AvailableRooms,
		UnavailableRooms: counts.UnavailableRooms,
		TodayCheckIns:    counts.TodayCheckIns,
		TodayCheckOuts:   counts.TodayCheckOuts,
	}, nil
}

type Occupancy struct {
	HotelID             int64
	StartDate           time.Time
	EndDate             time.Time
	TotalRooms          int
	RoomNightsAvailable int
	RoomNightsOccupied  int
	OccupancyRate       float64
	RevenueCents        int64
	OrderCount          int
	ADRCents            int64
	RevPARCents         int64
	Daily               []DailyRevenue
}

// divideRound divides cents by n, rounding half up to the nearest cent.
func divideRound(cents int64, n int) int64 {
	if n <= 0 {
		return 0
	}
	return (cents + int64(n)/2) / int64(n)
}

func (s *Service) Occupancy(ctx context.Context, managerID, hotelID int64, start, end time.Time) (Occupancy, error) {
	days := httpx.Nights(start, end)
	if days <= 0 {
		return Occupancy{}, httpx.BadRequest("结束日期必须晚于开始日期")
	}
	if err := s.hotels.RequireManager(ctx, managerID, hotelID); err != nil {
		return Occupancy{}, err
	}
	counts, err := s.repo.Occupancy(ctx, hotelID, start, end)
	if err != nil {
		return Occupancy{}, httpx.Internal(err)
	}
	revenue, err := s.repo.Revenue(ctx, hotelID, start, end)
	if err != nil {
		return Occupancy{}, httpx.Internal(err)
	}
	daily, err := s.repo.DailyRevenue(ctx, hotelID, start, end)
	if err != nil {
		return Occupancy{}, httpx.Internal(err)
	}
	available := counts.ActiveRooms * days
	var rate float64
	if available > 0 {
		rate = money.FormatRate(float64(counts.OccupiedRoomNights) / float64(available))
	}
	var adr, revpar int64
	if counts.OccupiedRoomNights > 0 {
		adr = divideRound(revenue.RevenueCents, counts.OccupiedRoomNights)
	}
	if available > 0 {
		revpar = divideRound(revenue.RevenueCents, available)
	}
	return Occupancy{
		HotelID:             hotelID,
		StartDate:           start,
		EndDate:             end,
		TotalRooms:          counts.ActiveRooms,
		RoomNightsAvailable: available,
		RoomNightsOccupied:  counts.OccupiedRoomNights,
		OccupancyRate:       rate,
		RevenueCents:        revenue.RevenueCents,
		OrderCount:          revenue.OrderCount,
		ADRCents:            adr,
		RevPARCents:         revpar,
		Daily:               daily,
	}, nil
}

// Room state values exposed by the room status matrix.
const (
	RoomStateFree        = "free"
	RoomStateBooked      = "booked"
	RoomStateCheckedIn   = "checked_in"
	RoomStateMaintenance = "maintenance"
	RoomStateInactive    = "inactive"
)

const maxRoomStatusNights = 31

type RoomStatusDay struct {
	Date        time.Time
	State       string
	BookingID   int64
	BookingNo   string
	ContactName string
}

type RoomStatusRoom struct {
	ID           int64
	RoomNo       string
	RoomTypeName string
	Status       string
	Days         []RoomStatusDay
}

type RoomStatus struct {
	HotelID            int64
	StartDate          time.Time
	EndDate            time.Time
	Dates              []time.Time
	UnassignedBookings int
	Rooms              []RoomStatusRoom
}

// RoomStatus builds the per-room, per-night state matrix for [start, end).
func (s *Service) RoomStatus(ctx context.Context, managerID, hotelID int64, start, end time.Time) (RoomStatus, error) {
	nights := httpx.Nights(start, end)
	if nights <= 0 {
		return RoomStatus{}, httpx.BadRequest("结束日期必须晚于开始日期")
	}
	if nights > maxRoomStatusNights {
		return RoomStatus{}, httpx.BadRequest("查询区间最多 31 晚")
	}
	if err := s.hotels.RequireManager(ctx, managerID, hotelID); err != nil {
		return RoomStatus{}, err
	}
	rooms, bookings, unassigned, err := s.repo.RoomStatus(ctx, hotelID, start, end)
	if err != nil {
		return RoomStatus{}, httpx.Internal(err)
	}

	dates := make([]time.Time, nights)
	for i := range dates {
		dates[i] = start.AddDate(0, 0, i)
	}

	bookingsByRoom := make(map[int64][]roomStatusBookingRow, len(rooms))
	for _, b := range bookings {
		bookingsByRoom[b.RoomID] = append(bookingsByRoom[b.RoomID], b)
	}

	result := make([]RoomStatusRoom, 0, len(rooms))
	for _, room := range rooms {
		days := make([]RoomStatusDay, nights)
		for i, d := range dates {
			days[i] = RoomStatusDay{Date: d, State: RoomStateFree}
		}
		if room.Status != "active" {
			state := RoomStateMaintenance
			if room.Status == "inactive" {
				state = RoomStateInactive
			}
			for i := range days {
				days[i].State = state
			}
		} else {
			for _, b := range bookingsByRoom[room.ID] {
				from := httpx.Nights(start, b.CheckIn)
				if from < 0 {
					from = 0
				}
				to := httpx.Nights(start, b.CheckOut)
				if to > nights {
					to = nights
				}
				state := RoomStateBooked
				if b.Status == "checked_in" {
					state = RoomStateCheckedIn
				}
				for i := from; i < to; i++ {
					// checked_in wins over booked; booked only fills free nights.
					if state != RoomStateCheckedIn && days[i].State != RoomStateFree {
						continue
					}
					days[i].State = state
					days[i].BookingID = b.ID
					days[i].BookingNo = b.BookingNo
					days[i].ContactName = b.ContactName
				}
			}
		}
		result = append(result, RoomStatusRoom{
			ID:           room.ID,
			RoomNo:       room.RoomNo,
			RoomTypeName: room.RoomTypeName,
			Status:       room.Status,
			Days:         days,
		})
	}

	return RoomStatus{
		HotelID:            hotelID,
		StartDate:          start,
		EndDate:            end,
		Dates:              dates,
		UnassignedBookings: unassigned,
		Rooms:              result,
	}, nil
}

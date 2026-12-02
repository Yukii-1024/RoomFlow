package statistics

import (
	"net/http"

	"github.com/Yukii-1024/RoomFlow/backend/internal/httpx"
	"github.com/Yukii-1024/RoomFlow/backend/internal/money"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type dashboardDTO struct {
	HotelID          int64 `json:"hotel_id"`
	TotalRooms       int   `json:"total_rooms"`
	OccupiedRooms    int   `json:"occupied_rooms"`
	AvailableRooms   int   `json:"available_rooms"`
	UnavailableRooms int   `json:"unavailable_rooms"`
	TodayCheckIns    int   `json:"today_check_ins"`
	TodayCheckOuts   int   `json:"today_check_outs"`
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	p := httpx.MustPrincipal(r.Context())
	hotelID, err := httpx.QueryInt64(r, "hotel_id")
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	d, err := h.svc.Dashboard(r.Context(), p.UserID, hotelID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dashboardDTO{
		HotelID:          d.HotelID,
		TotalRooms:       d.TotalRooms,
		OccupiedRooms:    d.OccupiedRooms,
		AvailableRooms:   d.AvailableRooms,
		UnavailableRooms: d.UnavailableRooms,
		TodayCheckIns:    d.TodayCheckIns,
		TodayCheckOuts:   d.TodayCheckOuts,
	})
}

type occupancyDailyRevenueDTO struct {
	Date    string `json:"date"`
	Revenue string `json:"revenue"`
}

type occupancyDTO struct {
	HotelID             int64                      `json:"hotel_id"`
	StartDate           string                     `json:"start_date"`
	EndDate             string                     `json:"end_date"`
	TotalRooms          int                        `json:"total_rooms"`
	RoomNightsAvailable int                        `json:"room_nights_available"`
	RoomNightsOccupied  int                        `json:"room_nights_occupied"`
	OccupancyRate       float64                    `json:"occupancy_rate"`
	RevenueTotal        string                     `json:"revenue_total"`
	OrderCount          int                        `json:"order_count"`
	ADR                 string                     `json:"adr"`
	RevPAR              string                     `json:"revpar"`
	Daily               []occupancyDailyRevenueDTO `json:"daily"`
}

func (h *Handler) Occupancy(w http.ResponseWriter, r *http.Request) {
	p := httpx.MustPrincipal(r.Context())
	hotelID, err := httpx.QueryInt64(r, "hotel_id")
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	start, err := httpx.QueryDate(r, "start_date")
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	end, err := httpx.QueryDate(r, "end_date")
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	o, err := h.svc.Occupancy(r.Context(), p.UserID, hotelID, start, end)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	daily := make([]occupancyDailyRevenueDTO, 0, len(o.Daily))
	for _, d := range o.Daily {
		daily = append(daily, occupancyDailyRevenueDTO{
			Date:    httpx.FormatDate(d.Date),
			Revenue: money.Format(d.RevenueCents),
		})
	}
	httpx.WriteJSON(w, http.StatusOK, occupancyDTO{
		HotelID:             o.HotelID,
		StartDate:           httpx.FormatDate(o.StartDate),
		EndDate:             httpx.FormatDate(o.EndDate),
		TotalRooms:          o.TotalRooms,
		RoomNightsAvailable: o.RoomNightsAvailable,
		RoomNightsOccupied:  o.RoomNightsOccupied,
		OccupancyRate:       o.OccupancyRate,
		RevenueTotal:        money.Format(o.RevenueCents),
		OrderCount:          o.OrderCount,
		ADR:                 money.Format(o.ADRCents),
		RevPAR:              money.Format(o.RevPARCents),
		Daily:               daily,
	})
}

type roomStatusDayDTO struct {
	Date        string `json:"date"`
	State       string `json:"state"`
	BookingID   int64  `json:"booking_id,omitempty"`
	BookingNo   string `json:"booking_no,omitempty"`
	ContactName string `json:"contact_name,omitempty"`
}

type roomStatusRoomDTO struct {
	ID           int64              `json:"id"`
	RoomNo       string             `json:"room_no"`
	RoomTypeName string             `json:"room_type_name"`
	Status       string             `json:"status"`
	Days         []roomStatusDayDTO `json:"days"`
}

type roomStatusDTO struct {
	HotelID            int64               `json:"hotel_id"`
	StartDate          string              `json:"start_date"`
	EndDate            string              `json:"end_date"`
	Dates              []string            `json:"dates"`
	UnassignedBookings int                 `json:"unassigned_bookings"`
	Rooms              []roomStatusRoomDTO `json:"rooms"`
}

func (h *Handler) RoomStatus(w http.ResponseWriter, r *http.Request) {
	p := httpx.MustPrincipal(r.Context())
	hotelID, err := httpx.QueryInt64(r, "hotel_id")
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	start, err := httpx.QueryDate(r, "start_date")
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	end, err := httpx.QueryDate(r, "end_date")
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	status, err := h.svc.RoomStatus(r.Context(), p.UserID, hotelID, start, end)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	dates := make([]string, len(status.Dates))
	for i, d := range status.Dates {
		dates[i] = httpx.FormatDate(d)
	}
	rooms := make([]roomStatusRoomDTO, len(status.Rooms))
	for i, room := range status.Rooms {
		days := make([]roomStatusDayDTO, len(room.Days))
		for j, day := range room.Days {
			days[j] = roomStatusDayDTO{
				Date:        httpx.FormatDate(day.Date),
				State:       day.State,
				BookingID:   day.BookingID,
				BookingNo:   day.BookingNo,
				ContactName: day.ContactName,
			}
		}
		rooms[i] = roomStatusRoomDTO{
			ID:           room.ID,
			RoomNo:       room.RoomNo,
			RoomTypeName: room.RoomTypeName,
			Status:       room.Status,
			Days:         days,
		}
	}

	httpx.WriteJSON(w, http.StatusOK, roomStatusDTO{
		HotelID:            status.HotelID,
		StartDate:          httpx.FormatDate(status.StartDate),
		EndDate:            httpx.FormatDate(status.EndDate),
		Dates:              dates,
		UnassignedBookings: status.UnassignedBookings,
		Rooms:              rooms,
	})
}

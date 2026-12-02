// Package agent adapts bounded, read-only business APIs to Eino tools.
package agent

import (
	"time"
)

type Config struct {
	BaseURL    string
	APIKey     string
	Model      string
	BackendURL string
	Timeout    time.Duration
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Message string    `json:"message"`
	History []Message `json:"history"`
	HotelID int64     `json:"hotel_id,omitempty"`
}

type StayRequest struct {
	HotelID    int64  `json:"hotel_id" jsonschema:"minimum=1"`
	RoomTypeID int64  `json:"room_type_id" jsonschema:"minimum=1"`
	CheckIn    string `json:"check_in" jsonschema_description:"入住日期，YYYY-MM-DD，不早于今天"`
	CheckOut   string `json:"check_out" jsonschema_description:"退房日期，YYYY-MM-DD，晚于入住"`
	Guests     int    `json:"guests" jsonschema:"minimum=1,maximum=20"`
}

type Quote struct {
	Currency      string `json:"currency"`
	Nights        int    `json:"nights"`
	RoomRateTotal string `json:"room_rate_total"`
	Fees          string `json:"fees"`
	Total         string `json:"total"`
}

type StayOption struct {
	HotelID        int64    `json:"hotel_id"`
	HotelName      string   `json:"hotel_name"`
	City           string   `json:"city"`
	Address        string   `json:"address"`
	RoomTypeID     int64    `json:"room_type_id"`
	RoomTypeName   string   `json:"room_type_name"`
	CheckIn        string   `json:"check_in"`
	CheckOut       string   `json:"check_out"`
	Guests         int      `json:"guests"`
	MaxGuests      int      `json:"max_guests"`
	AvailableCount int      `json:"available_count"`
	Facilities     []string `json:"facilities"`
	Amenities      []string `json:"amenities"`
	Features       []string `json:"features"`
	Quote          Quote    `json:"quote"`
	MatchNotes     []string `json:"match_notes"`
}

type OrderSummary struct {
	ID           int64  `json:"id"`
	BookingNo    string `json:"booking_no"`
	Status       string `json:"status"`
	HotelID      int64  `json:"hotel_id"`
	HotelName    string `json:"hotel_name"`
	RoomTypeID   int64  `json:"room_type_id"`
	RoomTypeName string `json:"room_type_name"`
	CheckIn      string `json:"check_in"`
	CheckOut     string `json:"check_out"`
	Guests       int    `json:"guests"`
	Currency     string `json:"currency"`
	TotalAmount  string `json:"total_amount"`
}

type OrderGroup struct {
	HotelID  int64          `json:"hotel_id,omitempty"`
	Items    []OrderSummary `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int            `json:"total"`
}

type ChatResponse struct {
	Reply     string       `json:"reply"`
	Options   []StayOption `json:"options"`
	Orders    []OrderGroup `json:"orders"`
	Draft     *StayOption  `json:"draft"`
	ToolsUsed []string     `json:"tools_used"`
}

type hotel struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	City        string   `json:"city"`
	Address     string   `json:"address"`
	Description string   `json:"description"`
	Facilities  []string `json:"facilities"`
}

type roomType struct {
	ID          int64    `json:"id"`
	HotelID     int64    `json:"hotel_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	BasePrice   string   `json:"base_price"`
	MaxGuests   int      `json:"max_guests"`
	Amenities   []string `json:"amenities"`
	Features    []string `json:"features"`
}

type availability struct {
	RoomTypes []struct {
		TypeID         int64 `json:"type_id"`
		AvailableCount int   `json:"available_count"`
	} `json:"room_types"`
}

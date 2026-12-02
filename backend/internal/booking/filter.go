package booking

import (
	"net/http"
	"strings"
	"time"

	"github.com/Yukii-1024/RoomFlow/backend/internal/httpx"
)

// ListFilter is used by both page queries and the Agent's read-only tools.
type ListFilter struct {
	Status       string
	BookingNo    string
	CheckInFrom  *time.Time
	CheckInTo    *time.Time
	CheckOutFrom *time.Time
	CheckOutTo   *time.Time
}

func (f ListFilter) validate() error {
	switch f.Status {
	case "", "confirmed", "checked_in", "checked_out", "cancelled":
	default:
		return httpx.BadRequest("订单状态必须为 confirmed、checked_in、checked_out 或 cancelled")
	}
	if len(f.BookingNo) > 64 {
		return httpx.BadRequest("订单号不能超过 64 个字符")
	}
	if f.CheckInFrom != nil && f.CheckInTo != nil && f.CheckInTo.Before(*f.CheckInFrom) {
		return httpx.BadRequest("入住日期筛选的结束日期不能早于开始日期")
	}
	if f.CheckOutFrom != nil && f.CheckOutTo != nil && f.CheckOutTo.Before(*f.CheckOutFrom) {
		return httpx.BadRequest("退房日期筛选的结束日期不能早于开始日期")
	}
	return nil
}

func filterFromRequest(r *http.Request) (ListFilter, error) {
	q := r.URL.Query()
	f := ListFilter{Status: strings.TrimSpace(q.Get("status")), BookingNo: strings.TrimSpace(q.Get("booking_no"))}
	for _, field := range []struct {
		name string
		dst  **time.Time
	}{
		{"check_in_from", &f.CheckInFrom}, {"check_in_to", &f.CheckInTo},
		{"check_out_from", &f.CheckOutFrom}, {"check_out_to", &f.CheckOutTo},
	} {
		if raw := q.Get(field.name); raw != "" {
			date, err := httpx.ParseDate(raw)
			if err != nil {
				return ListFilter{}, err
			}
			*field.dst = &date
		}
	}
	return f, f.validate()
}

package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/Yukii-1024/RoomFlow/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

type bookingSample struct {
	key, status, contact, request string
	arrival, departure, guests    int
}

var bookingSamples = []bookingSample{
	{"ARR", "confirmed", "林小满", "预计 18:00 到店，请尽量安排安静房间。", 0, 2, 2},
	{"STAY", "checked_in", "周向晚", "需要额外一条毛巾。", -1, 2, 2},
	{"DEP", "checked_in", "沈初晴", "中午退房后需要寄存行李。", -2, 0, 1},
	{"OUT", "checked_out", "许知秋", "希望远离电梯。", -5, -3, 2},
	{"CAN", "cancelled", "苏青禾", "行程调整。", 3, 5, 1},
	{"NEXT", "confirmed", "陈远山", "同行有儿童，麻烦准备儿童用品。", 4, 7, 3},
}

func seedBookings(ctx context.Context, tx pgx.Tx) (string, error) {
	hotelIDs, err := tx.Query(ctx, `
		SELECT h.id
		FROM hotels h
		JOIN hotel_managers hm ON hm.hotel_id = h.id
		JOIN users u ON u.id = hm.user_id
		WHERE h.status = 'active' AND right(h.name, length($1::text)) = $1
		  AND lower(u.email) = $2 AND u.role = 'manager'
		ORDER BY h.id`, demoSuffix, demoManager)
	if err != nil {
		return "", err
	}
	ids, err := pgx.CollectRows(hotelIDs, pgx.RowTo[int64])
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", errors.New("没有上架的演示酒店，请先选择 2 填充酒店")
	}
	guestID, err := demoAccount(ctx, tx, demoGuest, "林小满", "customer")
	if err != nil {
		return "", err
	}
	// Match the booking API's lock order for inventory changes.
	if _, err := tx.Exec(ctx, `
		SELECT id FROM room_types WHERE hotel_id = ANY($1::bigint[]) ORDER BY id FOR UPDATE`, ids); err != nil {
		return "", err
	}

	today := httpx.Today()
	var added, skipped int
	for _, hotelID := range ids {
		for _, sample := range bookingSamples {
			number := fmt.Sprintf("RF-DEMO-%d-%s-%s", hotelID, today.Format("20060102"), sample.key)
			checkIn := today.AddDate(0, 0, sample.arrival)
			checkOut := today.AddDate(0, 0, sample.departure)
			tag, err := tx.Exec(ctx, insertBooking, hotelID, guestID, number, checkIn, checkOut,
				sample.guests, sample.contact, sample.request, sample.status)
			if err != nil {
				return "", fmt.Errorf("生成订单 %s: %w", number, err)
			}
			added += int(tag.RowsAffected())
			skipped += 1 - int(tag.RowsAffected())
		}
	}
	return fmt.Sprintf("已新增 %d 笔订单，跳过 %d 笔（当日样例已存在或没有合适库存）。\n老板可在订单列表搜索 RF-DEMO，顾客可在我的订单查看记录。", added, skipped), nil
}

// Count overlap the same way as the availability API. Assign a physical room
// only to stays with a check-in event.
const insertBooking = `
	WITH candidate AS (
		SELECT rt.id, rt.base_price, assigned.id AS room_id
		FROM room_types rt
		LEFT JOIN LATERAL (
			SELECT r.id
			FROM rooms r
			WHERE r.room_type_id = rt.id AND r.status = 'active'
			  AND NOT EXISTS (
				SELECT 1 FROM bookings b
				WHERE b.room_id = r.id AND b.status IN ('checked_in', 'checked_out')
				  AND b.check_in < $5::date AND b.check_out > $4::date
			  )
			ORDER BY r.id LIMIT 1
			FOR UPDATE OF r
		) assigned ON $9::text IN ('checked_in', 'checked_out')
		WHERE rt.hotel_id = $1 AND rt.status = 'active' AND rt.max_guests >= $6
		  AND ($9 NOT IN ('checked_in', 'checked_out') OR assigned.id IS NOT NULL)
		  AND ($9 NOT IN ('confirmed', 'checked_in') OR
			(SELECT count(*) FROM rooms r WHERE r.room_type_id = rt.id AND r.status = 'active') >
			(SELECT count(*) FROM bookings b WHERE b.room_type_id = rt.id
			 AND b.status IN ('confirmed', 'checked_in')
			 AND b.check_in < $5::date AND b.check_out > $4::date))
		ORDER BY rt.base_price, rt.id
		LIMIT 1
	)
	INSERT INTO bookings (hotel_id, user_id, booking_no, room_type_id, room_id, check_in, check_out,
		guests, contact_name, contact_phone, special_requests, status, total_amount,
		created_at, cancelled_at, checked_in_at, checked_out_at)
	SELECT $1, $2, $3, id, room_id, $4, $5, $6, $7, '00000000000', $8, $9,
		base_price * ($5::date - $4::date), LEAST(now(), $4::date - interval '2 days'),
		CASE WHEN $9 = 'cancelled' THEN now() END,
		CASE WHEN $9 IN ('checked_in', 'checked_out') THEN $4::date + interval '15 hours' END,
		CASE WHEN $9 = 'checked_out' THEN $5::date + interval '11 hours' END
	FROM candidate
	ON CONFLICT (booking_no) DO NOTHING
`

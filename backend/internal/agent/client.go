package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/Yukii-1024/RoomFlow/backend/internal/auth"
	"github.com/Yukii-1024/RoomFlow/backend/internal/httpx"
)

type apiClient struct {
	baseURL string
	token   string
	http    *http.Client
	calls   atomic.Int32
}

func (c *apiClient) call(ctx context.Context, method, path string, query url.Values, body, out any) error {
	if !auth.AgentReadAllowed(method, "/api/v1"+path) {
		return httpx.Forbidden("工具只能调用明确开放的只读接口")
	}
	if c.calls.Add(1) > 80 {
		return httpx.BadRequest("本轮查询范围过大，请缩小条件或分轮查询")
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	endpoint := c.baseURL + "/api/v1" + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return httpx.NewError(http.StatusBadGateway, "AGENT_BACKEND_ERROR", "查询业务接口失败")
	}
	defer res.Body.Close()
	var envelope struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Data    any    `json:"data"`
	}
	envelope.Data = out
	dec := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	if err := dec.Decode(&envelope); err != nil {
		return httpx.NewError(http.StatusBadGateway, "AGENT_BACKEND_ERROR", "业务接口响应无效或超出查询大小限制")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || envelope.Code != "OK" {
		return httpx.NewError(res.StatusCode, envelope.Code, envelope.Message)
	}
	return nil
}

func strictObject(raw string, out any) error {
	if len(raw) > 16*1024 || !strings.HasPrefix(strings.TrimSpace(raw), "{") {
		return httpx.BadRequest("工具参数必须是单个 JSON 对象且不超过 16KB")
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return httpx.BadRequest("工具参数类型错误或含未允许字段：" + err.Error())
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return httpx.BadRequest("工具参数只能包含一个 JSON 对象")
	}
	return nil
}

func validateStay(checkIn, checkOut string, guests int) error {
	start, err := httpx.ParseDate(checkIn)
	if err != nil {
		return err
	}
	end, err := httpx.ParseDate(checkOut)
	if err != nil {
		return err
	}
	if start.Before(httpx.Today()) || !end.After(start) || httpx.Nights(start, end) > 90 {
		return httpx.BadRequest("入住不得早于今天，退房须晚于入住，单次查询最多 90 晚")
	}
	if guests < 1 || guests > 20 {
		return httpx.BadRequest("入住人数须为 1 至 20 的整数")
	}
	return nil
}

func stayQuery(in StayRequest) url.Values {
	return url.Values{"check_in": {in.CheckIn}, "check_out": {in.CheckOut}, "guests": {strconv.Itoa(in.Guests)}}
}

func (c *apiClient) draft(ctx context.Context, in StayRequest) (*StayOption, error) {
	if in.HotelID <= 0 || in.RoomTypeID <= 0 {
		return nil, httpx.BadRequest("酒店和房型 ID 必须为正整数")
	}
	if err := validateStay(in.CheckIn, in.CheckOut, in.Guests); err != nil {
		return nil, err
	}
	var h hotel
	if err := c.call(ctx, http.MethodGet, fmt.Sprintf("/hotels/%d", in.HotelID), nil, nil, &h); err != nil {
		return nil, err
	}
	var rt roomType
	if err := c.call(ctx, http.MethodGet, fmt.Sprintf("/room-types/%d", in.RoomTypeID), nil, nil, &rt); err != nil {
		return nil, err
	}
	if rt.HotelID != h.ID || in.Guests > rt.MaxGuests {
		return nil, httpx.BadRequest("房型不属于该酒店或入住人数超过房型上限")
	}
	var avail availability
	if err := c.call(ctx, http.MethodGet, fmt.Sprintf("/hotels/%d/availability", h.ID), stayQuery(in), nil, &avail); err != nil {
		return nil, err
	}
	count := 0
	for _, item := range avail.RoomTypes {
		if item.TypeID == rt.ID {
			count = item.AvailableCount
			break
		}
	}
	if count <= 0 {
		return nil, httpx.Conflict("ROOM_NOT_AVAILABLE", "所选房型在该日期内无可订客房")
	}
	option := optionFor(h, rt, in, count)
	if err := c.call(ctx, http.MethodPost, "/quotes", nil, in, &option.Quote); err != nil {
		return nil, err
	}
	return &option, nil
}

func optionFor(h hotel, rt roomType, in StayRequest, count int) StayOption {
	return StayOption{
		HotelID: h.ID, HotelName: h.Name, City: h.City, Address: h.Address,
		RoomTypeID: rt.ID, RoomTypeName: rt.Name, MaxGuests: rt.MaxGuests,
		CheckIn: in.CheckIn, CheckOut: in.CheckOut, Guests: in.Guests, AvailableCount: count,
		Facilities: h.Facilities, Amenities: rt.Amenities, Features: rt.Features,
		MatchNotes: []string{"实时查询结果；草稿未下单、未锁库存，确认时将再次校验。"},
	}
}

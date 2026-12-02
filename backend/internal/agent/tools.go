package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/Yukii-1024/RoomFlow/backend/internal/httpx"
	"github.com/Yukii-1024/RoomFlow/backend/internal/money"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

type runTools struct {
	client  *apiClient
	role    string
	hotelID int64
	mu      sync.Mutex
	calls   int
	result  ChatResponse
}

type safeTool[T any] struct {
	info  *schema.ToolInfo
	scope *runTools
	run   func(context.Context, T) (any, error)
}

func makeTool[T any](s *runTools, name, description string, fn func(context.Context, T) (any, error)) (tool.BaseTool, error) {
	params, err := utils.GoStruct2ParamsOneOf[T]()
	if err != nil {
		return nil, err
	}
	return &safeTool[T]{info: &schema.ToolInfo{Name: name, Desc: description, ParamsOneOf: params}, scope: s, run: fn}, nil
}

func (t *safeTool[T]) Info(context.Context) (*schema.ToolInfo, error) { return t.info, nil }

func (t *safeTool[T]) InvokableRun(ctx context.Context, raw string, _ ...tool.Option) (string, error) {
	t.scope.mu.Lock()
	t.scope.calls++
	overBudget := t.scope.calls > 10
	t.scope.mu.Unlock()
	if overBudget {
		return "", httpx.BadRequest("本轮工具调用已达上限，请缩小问题范围")
	}
	var input T
	err := strictObject(raw, &input)
	var result any
	if err == nil {
		result, err = t.run(ctx, input)
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		var he *httpx.HTTPError
		code, message := "QUERY_FAILED", "业务查询失败，请勿推测结果"
		if errors.As(err, &he) && he.Status < 500 {
			code, message = he.Code, he.Message
		}
		data, marshalErr := json.Marshal(map[string]string{"error": code, "message": message})
		return string(data), marshalErr
	}
	t.scope.mu.Lock()
	t.scope.result.ToolsUsed = append(t.scope.result.ToolsUsed, t.info.Name)
	switch value := result.(type) {
	case *searchResult:
		// A new search supersedes earlier search conditions within this turn.
		t.scope.result.Options = value.Options
	case *StayOption:
		t.scope.result.Draft = value
	case *OrderGroup:
		t.scope.result.Orders = append(t.scope.result.Orders, *value)
	case *OrderSummary:
		t.scope.result.Orders = append(t.scope.result.Orders, OrderGroup{HotelID: value.HotelID, Items: []OrderSummary{*value}, Page: 1, PageSize: 1, Total: 1})
	}
	t.scope.mu.Unlock()
	data, err := json.Marshal(result)
	return string(data), err
}

type searchInput struct {
	City           string   `json:"city" jsonschema:"minLength=1,maxLength=100"`
	Location       string   `json:"location,omitempty" jsonschema_description:"游玩地点或希望靠近的地点；只能匹配酒店公开地址介绍，无法核实距离"`
	CheckIn        string   `json:"check_in" jsonschema_description:"明确的入住日期 YYYY-MM-DD"`
	CheckOut       string   `json:"check_out" jsonschema_description:"明确的退房日期 YYYY-MM-DD"`
	Guests         int      `json:"guests" jsonschema:"minimum=1,maximum=20"`
	BudgetPerNight string   `json:"budget_per_night,omitempty" jsonschema_description:"每晚最高预算，十进制字符串；未指定则省略"`
	Preferences    []string `json:"preferences,omitempty" jsonschema_description:"环境或设施偏好，最多8项；如 quiet_floor、non_smoking、parking，也可用用户原词"`
	Page           int      `json:"page,omitempty" jsonschema:"minimum=1,maximum=100"`
}

type searchResult struct {
	Options       []StayOption `json:"options"`
	Page          int          `json:"page"`
	HotelsScanned int          `json:"hotels_scanned"`
	HotelsTotal   int          `json:"hotels_total"`
	Note          string       `json:"note"`
}

func (s *runTools) search(ctx context.Context, in searchInput) (any, error) {
	in.City = strings.TrimSpace(in.City)
	in.Location = strings.TrimSpace(in.Location)
	if in.City == "" || utf8.RuneCountInString(in.City) > 100 || utf8.RuneCountInString(in.Location) > 100 {
		return nil, httpx.BadRequest("请提供城市，城市及游玩地点最多 100 个字符")
	}
	if err := validateStay(in.CheckIn, in.CheckOut, in.Guests); err != nil {
		return nil, err
	}
	if len(in.Preferences) > 8 {
		return nil, httpx.BadRequest("最多查询 8 项偏好")
	}
	for _, p := range in.Preferences {
		if strings.TrimSpace(p) == "" || utf8.RuneCountInString(p) > 40 {
			return nil, httpx.BadRequest("偏好不能为空且最多 40 个字符")
		}
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.Page < 1 || in.Page > 100 {
		return nil, httpx.BadRequest("查询页码须为 1 至 100")
	}
	var budget *int64
	if in.BudgetPerNight != "" {
		value, err := money.Parse(in.BudgetPerNight)
		if err != nil {
			return nil, httpx.BadRequest(err.Error())
		}
		budget = &value
	}
	var hotels struct {
		Items []hotel `json:"items"`
		Total int     `json:"total"`
	}
	if err := s.client.call(ctx, http.MethodGet, "/hotels", url.Values{"city": {in.City}, "page": {strconv.Itoa(in.Page)}, "page_size": {"20"}}, nil, &hotels); err != nil {
		return nil, err
	}
	type candidate struct {
		option StayOption
		score  int
		price  int64
	}
	var candidates []candidate
	for _, h := range hotels.Items {
		stay := StayRequest{HotelID: h.ID, CheckIn: in.CheckIn, CheckOut: in.CheckOut, Guests: in.Guests}
		var avail availability
		if err := s.client.call(ctx, http.MethodGet, fmt.Sprintf("/hotels/%d/availability", h.ID), stayQuery(stay), nil, &avail); err != nil {
			return nil, err
		}
		if len(avail.RoomTypes) == 0 {
			continue
		}
		var types struct {
			Items []roomType `json:"items"`
		}
		if err := s.client.call(ctx, http.MethodGet, fmt.Sprintf("/hotels/%d/room-types", h.ID), nil, nil, &types); err != nil {
			return nil, err
		}
		for _, rt := range types.Items {
			count := 0
			for _, a := range avail.RoomTypes {
				if a.TypeID == rt.ID {
					count = a.AvailableCount
					break
				}
			}
			if count <= 0 || rt.MaxGuests < in.Guests {
				continue
			}
			price, err := money.Parse(rt.BasePrice)
			if err != nil {
				return nil, err
			}
			if budget != nil && price > *budget {
				continue
			}
			stay.RoomTypeID = rt.ID
			option := optionFor(h, rt, stay, count)
			score := 0
			locationText := strings.ToLower(h.Name + " " + h.Address + " " + h.Description)
			if in.Location != "" {
				if strings.Contains(locationText, strings.ToLower(in.Location)) {
					score += 2
					option.MatchNotes = append(option.MatchNotes, "酒店公开资料包含地点「"+in.Location+"」；距离尚未核实。")
				} else {
					option.MatchNotes = append(option.MatchNotes, "公开资料无法确认与「"+in.Location+"」的位置关系，请核对地址。")
				}
			}
			text := strings.ToLower(locationText + " " + rt.Name + " " + rt.Description + " " + strings.Join(h.Facilities, " ") + " " + strings.Join(rt.Amenities, " ") + " " + strings.Join(rt.Features, " "))
			for _, preference := range in.Preferences {
				term := strings.ToLower(strings.TrimSpace(preference))
				if alias, ok := preferenceAliases[term]; ok {
					term = alias
				}
				if strings.Contains(text, term) {
					score++
					option.MatchNotes = append(option.MatchNotes, "公开资料匹配偏好："+preference)
				} else {
					option.MatchNotes = append(option.MatchNotes, "资料未确认偏好："+preference)
				}
			}
			candidates = append(candidates, candidate{option: option, score: score, price: price})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		return candidates[i].price < candidates[j].price
	})
	result := &searchResult{Options: make([]StayOption, 0, 3), Page: in.Page, HotelsScanned: len(hotels.Items), HotelsTotal: hotels.Total,
		Note: "仅比较当前页最多20家酒店，按资料中的偏好匹配后按价格排序；未确认的偏好及距离须由顾客核对。没有结果时不得编造酒店。"}
	for _, candidate := range candidates[:min(3, len(candidates))] {
		option := candidate.option
		stay := StayRequest{HotelID: option.HotelID, RoomTypeID: option.RoomTypeID, CheckIn: option.CheckIn, CheckOut: option.CheckOut, Guests: option.Guests}
		if err := s.client.call(ctx, http.MethodPost, "/quotes", nil, stay, &option.Quote); err != nil {
			return nil, err
		}
		result.Options = append(result.Options, option)
	}
	return result, nil
}

var preferenceAliases = map[string]string{
	"安静": "quiet_floor", "安静楼层": "quiet_floor", "无烟": "non_smoking", "停车": "parking", "停车场": "parking",
	"早餐": "breakfast", "空调": "air_conditioning", "高层": "high_floor", "湖景": "lake_view", "园景": "garden_view",
	"双床": "twin_beds", "大床": "king_bed", "无障碍": "accessible", "浴缸": "bathtub", "阳台": "balcony", "无线网络": "wifi",
}

type orderInput struct {
	HotelID     int64  `json:"hotel_id,omitempty" jsonschema_description:"管理者查询时必须为自己所属酒店，顾客查询不填写"`
	Status      string `json:"status,omitempty" jsonschema:"enum=confirmed,enum=checked_in,enum=checked_out,enum=cancelled"`
	BookingNo   string `json:"booking_no,omitempty"`
	CheckInFrom string `json:"check_in_from,omitempty" jsonschema_description:"入住起始日期 YYYY-MM-DD，包含当天"`
	CheckInTo   string `json:"check_in_to,omitempty" jsonschema_description:"入住结束日期 YYYY-MM-DD，包含当天"`
	Page        int    `json:"page,omitempty" jsonschema:"minimum=1,maximum=100"`
}

func (s *runTools) orders(ctx context.Context, in orderInput) (any, error) {
	if in.Page == 0 {
		in.Page = 1
	}
	if in.Page < 1 || in.Page > 100 || len(in.BookingNo) > 64 {
		return nil, httpx.BadRequest("页码须为1至100，订单号最多64字符")
	}
	switch in.Status {
	case "", "confirmed", "checked_in", "checked_out", "cancelled":
	default:
		return nil, httpx.BadRequest("无效的订单状态")
	}
	for _, date := range []string{in.CheckInFrom, in.CheckInTo} {
		if date != "" {
			if _, err := httpx.ParseDate(date); err != nil {
				return nil, err
			}
		}
	}
	if in.CheckInFrom != "" && in.CheckInTo != "" && in.CheckInTo < in.CheckInFrom {
		return nil, httpx.BadRequest("入住筛选结束日期不能早于开始日期")
	}
	path := "/bookings"
	query := url.Values{"page": {strconv.Itoa(in.Page)}, "page_size": {"20"}, "status": {in.Status}, "booking_no": {in.BookingNo}, "check_in_from": {in.CheckInFrom}, "check_in_to": {in.CheckInTo}}
	if s.role == "manager" {
		if in.HotelID <= 0 || (s.hotelID > 0 && in.HotelID != s.hotelID) {
			return nil, httpx.Forbidden("请选择当前查询范围内所属酒店")
		}
		path = "/manager/bookings"
		query.Set("hotel_id", strconv.FormatInt(in.HotelID, 10))
	} else if in.HotelID != 0 {
		return nil, httpx.BadRequest("顾客工具仅查询当前账号自己的订单，不接受 hotel_id")
	}
	var result OrderGroup
	if err := s.client.call(ctx, http.MethodGet, path, query, nil, &result); err != nil {
		return nil, err
	}
	result.HotelID = in.HotelID
	return &result, nil
}

type bookingIDInput struct {
	BookingID int64 `json:"booking_id" jsonschema:"minimum=1"`
}

type noInput struct{}

func (s *runTools) tools() ([]tool.BaseTool, error) {
	var tools []tool.BaseTool
	add := func(t tool.BaseTool, err error) error {
		if err == nil {
			tools = append(tools, t)
		}
		return err
	}
	if s.role == "customer" {
		if err := add(makeTool(s, "search_stays", "按明确城市、日期、人数搜索多个真实可订方案，读取实际库存及报价，地点和环境偏好仅据酒店公开资料匹配。缺少城市、日期或人数时先追问。", s.search)); err != nil {
			return nil, err
		}
		if err := add(makeTool(s, "prepare_booking_draft", "读取顾客所选方案的实时库存与报价，生成未落库、未锁库存的草稿。正式确认预订必须由顾客在前端点击按钮，工具不能创建订单或支付。", func(ctx context.Context, in StayRequest) (any, error) {
			return s.client.draft(ctx, in)
		})); err != nil {
			return nil, err
		}
		if err := add(makeTool(s, "list_my_bookings", "只查询当前顾客本人的订单，支持状态、订单号、入住日期和分页筛选。分页数据不是全库汇总。", s.orders)); err != nil {
			return nil, err
		}
	} else {
		if err := add(makeTool(s, "list_managed_hotels", "查询当前管理者自己所属的酒店，先获取真实ID再查订单。", func(ctx context.Context, _ noInput) (any, error) {
			var result struct {
				Items []hotel `json:"items"`
			}
			err := s.client.call(ctx, http.MethodGet, "/manager/hotels", nil, nil, &result)
			return result, err
		})); err != nil {
			return nil, err
		}
		if err := add(makeTool(s, "list_hotel_bookings", "查询当前管理者所属酒店的订单，必须指定真实酒店ID；支持状态、订单号、入住日期和分页。禁止SQL或修改订单。", s.orders)); err != nil {
			return nil, err
		}
	}
	if err := add(makeTool(s, "get_booking", "使用真实订单ID查询详情，由业务API校验订单归属，绝不修改订单。", func(ctx context.Context, in bookingIDInput) (any, error) {
		if in.BookingID <= 0 {
			return nil, httpx.BadRequest("订单ID必须为正整数")
		}
		var result OrderSummary
		if err := s.client.call(ctx, http.MethodGet, fmt.Sprintf("/bookings/%d", in.BookingID), nil, nil, &result); err != nil {
			return nil, err
		}
		if s.hotelID > 0 && result.HotelID != s.hotelID {
			return nil, httpx.Forbidden("订单不属于当前选定酒店范围")
		}
		return &result, nil
	})); err != nil {
		return nil, err
	}
	return tools, nil
}

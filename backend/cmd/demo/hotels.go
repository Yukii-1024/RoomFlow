package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/Yukii-1024/RoomFlow/backend/internal/auth"
	"github.com/jackc/pgx/v5"
)

const (
	demoManager  = "manager@demo.roomflow.test"
	demoGuest    = "guest@demo.roomflow.test"
	demoPassword = "RoomFlowDemo2026!"
	demoSuffix   = "（RoomFlow 演示）"
)

type roomType struct {
	name, description   string
	price, guests, area int
	features            []string
}

type hotel struct {
	name, city, address, description string
	facilities                       []string
	rooms                            []roomType
}

var hotels = []hotel{
	{"正阳里胡同酒店", "北京", "东城区前门大街及大栅栏一带",
		"藏在前门商圈的小型院落酒店，适合逛大栅栏、天安门和故宫。内院房避开街面，临街房适合想体验胡同烟火气的住客。",
		[]string{"中式早餐", "行李寄存", "自助洗衣"}, []roomType{
			{"胡同大床房", "1.5 米大床，沿街外窗，适合预算有限的两人短住。", 329, 2, 19, []string{"大床", "外窗"}},
			{"静院双床房", "两张 1.2 米单人床，窗朝内院，配遮光窗帘。", 459, 2, 25, []string{"双床", "安静", "庭院景"}},
			{"四人家庭房", "一张大床加两张单人床，配儿童脚凳和独立淋浴。", 699, 4, 42, []string{"亲子", "四人", "多床"}},
		}},
	{"京华中轴城市酒店", "北京", "前门地铁站及北京坊一带",
		"在前门商圈走偏商务的路线，方便安排前门、故宫和国家博物馆行程。设有全天前台和自助洗衣，方便早出晚归。",
		[]string{"自助洗衣", "早餐厅", "24 小时前台"}, []roomType{
			{"轻住大床房", "1.8 米大床，带小书桌和遮光帘，适合两人城市短住。", 399, 2, 21, []string{"大床", "书桌"}},
			{"商务双床房", "两张单床，双人工作区带独立插座，窗户朝内街。", 529, 2, 30, []string{"双床", "安静", "书桌"}},
			{"三人亲子房", "一张大床与一张单床，提供儿童洗漱用品。", 629, 3, 35, []string{"亲子", "多床"}},
		}},
	{"浦岸拾光酒店", "上海", "黄浦区南京东路外滩段",
		"以南京东路步行街和外滩夜游为主的城市酒店。江景只在指定房型提供，基础客房朝城市街区。",
		[]string{"早餐厅", "健身房", "行李寄存"}, []roomType{
			{"街景双床房", "两张 1.2 米单床，适合结伴出游，窗朝城市街区。", 468, 2, 26, []string{"双床", "城景"}},
			{"外滩江景大床房", "1.8 米大床配落地窗，房窗朝黄浦江。", 899, 2, 36, []string{"大床", "江景", "落地窗"}},
			{"江景家庭套房", "独立起居区，一张大床与两张单床，适合四人入住。", 1299, 4, 60, []string{"江景", "亲子", "套房"}},
		}},
	{"黄浦弄堂旅居", "上海", "黄浦区南京东路地铁站商圈",
		"主打轻量出行和较长住宿，南京东路地铁站附近可换乘，适合安排外滩及人民广场行程。公共茶水区提供微波炉。",
		[]string{"自助洗衣", "公共微波炉", "行李寄存"}, []roomType{
			{"单人城市房", "1.2 米单人床，带阅读灯和行李架。", 279, 1, 15, []string{"单人床", "书桌"}},
			{"静巷大床房", "窗朝内街，配置双层玻璃和 1.8 米大床。", 379, 2, 23, []string{"安静", "大床"}},
			{"长住三人房", "一张大床和一张单人床，配小冰箱与餐桌，适合结伴长住。", 489, 3, 31, []string{"多床", "小冰箱"}},
		}},
	{"湖滨栖雨酒店", "杭州", "上城区湖滨商圈、龙翔桥站一带",
		"适合从湖滨散步到西湖，回店后可在茶室喝茶。部分房型朝西湖方向，低楼层客房以街景为主。",
		[]string{"早餐厅", "茶室", "行李寄存"}, []roomType{
			{"湖滨舒适大床房", "1.8 米大床、遮光帘及小书桌，窗朝街区。", 369, 2, 23, []string{"大床", "书桌"}},
			{"湖景大床房", "高楼层湖向飘窗，带茶桌与独立书写区。", 599, 2, 38, []string{"大床", "湖景", "高楼层"}},
			{"湖畔家庭房", "一张大床与两张单人床，可借儿童床护栏。", 729, 4, 43, []string{"亲子", "多床", "四人"}},
		}},
	{"西溪慢汀度假酒店", "杭州", "西湖区西溪湿地周家村入口一带",
		"湿地周边的低层度假酒店，适合安排西溪湿地步行与乘船游览。院内有停车位和室内儿童活动角。",
		[]string{"免费停车", "儿童活动区", "自助早餐"}, []roomType{
			{"园景双床房", "两张单床，落地窗朝庭院，可放两件大行李。", 429, 2, 30, []string{"双床", "园景"}},
			{"露台大床房", "配独立小露台与浴缸，浴室干湿分离。", 569, 2, 36, []string{"露台", "大床", "浴缸"}},
			{"亲子家庭套房", "一张大床与两张单床，带儿童绘本和独立起居室。", 789, 4, 56, []string{"亲子", "套房", "四人"}},
		}},
}

func demoAccount(ctx context.Context, tx pgx.Tx, email, name, role string) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, `SELECT id FROM users WHERE lower(email) = $1 AND role = $2`, email, role).Scan(&id)
	if !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}

	hash, err := auth.HashPassword(demoPassword)
	if err != nil {
		return 0, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, name, role)
		VALUES ($1, $2, $3, $4) RETURNING id`, email, hash, name, role).Scan(&id)
	return id, err
}

func seedHotels(ctx context.Context, tx pgx.Tx, managerEmail string) (string, error) {
	manager, err := demoAccount(ctx, tx, demoManager, "演示老板", "manager")
	if err != nil {
		return "", err
	}
	if _, err = demoAccount(ctx, tx, demoGuest, "林小满", "customer"); err != nil {
		return "", err
	}
	owners := []int64{manager}
	if managerEmail != "" {
		var existing int64
		err := tx.QueryRow(ctx, `SELECT id FROM users WHERE lower(email) = lower($1) AND role = 'manager'`,
			managerEmail).Scan(&existing)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("找不到老板账号 %s，请先注册", managerEmail)
		}
		if err != nil {
			return "", err
		}
		owners = append(owners, existing)
	}

	var createdHotels, createdTypes, createdRooms int
	for _, sample := range hotels {
		var hotelID int64
		err := tx.QueryRow(ctx, `SELECT id FROM hotels WHERE city = $1 AND name = $2 ORDER BY id LIMIT 1`,
			sample.city, sample.name+demoSuffix).Scan(&hotelID)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `
				INSERT INTO hotels (name, city, address, description, facilities, status)
				VALUES ($1, $2, $3, $4, $5, 'active') RETURNING id`,
				sample.name+demoSuffix, sample.city, sample.address, sample.description, sample.facilities).Scan(&hotelID)
			createdHotels++
		}
		if err != nil {
			return "", err
		}
		if _, err = tx.Exec(ctx, `
			INSERT INTO hotel_managers (hotel_id, user_id)
			SELECT $1, unnest($2::bigint[]) ON CONFLICT DO NOTHING`, hotelID, owners); err != nil {
			return "", err
		}

		for floor, room := range sample.rooms {
			var typeID int64
			err := tx.QueryRow(ctx, `SELECT id FROM room_types WHERE hotel_id = $1 AND name = $2 ORDER BY id LIMIT 1`,
				hotelID, room.name).Scan(&typeID)
			if errors.Is(err, pgx.ErrNoRows) {
				err = tx.QueryRow(ctx, `
					INSERT INTO room_types (hotel_id, name, description, base_price, max_guests, area, amenities, features)
					VALUES ($1, $2, $3, $4::int, $5, $6::int, ARRAY['无线网络', '空调', '独立卫浴'], $7) RETURNING id`,
					hotelID, room.name, room.description, room.price, room.guests, room.area, room.features).Scan(&typeID)
				createdTypes++
			}
			if err != nil {
				return "", err
			}
			for number := 1; number <= 4; number++ {
				status, reason := "active", ""
				if floor == 0 && number == 4 {
					status, reason = "maintenance", "空调保养"
				}
				tag, err := tx.Exec(ctx, `
					INSERT INTO rooms (hotel_id, room_type_id, room_no, features, status, status_reason)
					VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (hotel_id, room_no) DO NOTHING`,
					hotelID, typeID, fmt.Sprintf("%d%02d", floor+2, number), room.features, status, reason)
				if err != nil {
					return "", err
				}
				createdRooms += int(tag.RowsAffected())
			}
		}
	}

	message := fmt.Sprintf("新增 %d 家酒店、%d 个房型、%d 间客房。\n老板：%s\n顾客：%s\n演示账号初始密码：%s",
		createdHotels, createdTypes, createdRooms, demoManager, demoGuest, demoPassword)
	if managerEmail != "" {
		message += "\n演示酒店也已分配给：" + managerEmail
	}
	return message, nil
}

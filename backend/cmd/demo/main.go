// Command demo prepares a RoomFlow database for interactive demonstrations.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/Yukii-1024/RoomFlow/backend/internal/config"
	"github.com/Yukii-1024/RoomFlow/backend/internal/database"
	"github.com/Yukii-1024/RoomFlow/backend/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	manager := flag.String("manager-email", "", "将演示酒店同时分配给这个已注册的老板账号")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, strings.TrimSpace(*manager)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, manager string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("读取数据库配置失败（请从 backend 目录运行）: %w", err)
	}
	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		// Connection errors may contain details from the configured URL.
		return errors.New("无法连接 PostgreSQL，请检查 DATABASE_URL 和数据库服务")
	}
	defer db.Close()

	var target string
	if err := db.QueryRow(ctx, `SELECT current_database() || ' / ' || current_schema()`).Scan(&target); err != nil {
		return err
	}
	pg := db.Config().ConnConfig
	fmt.Printf("RoomFlow 演示工具 · %s:%d · %s\n", pg.Host, pg.Port, target)
	input := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n1. 清空数据库\n2. 填充酒店和房型\n3. 填充演示订单\n0. 退出\n请选择：")
		if !input.Scan() {
			return input.Err()
		}

		var action func(context.Context, pgx.Tx) (string, error)
		switch strings.TrimSpace(input.Text()) {
		case "0":
			return nil
		case "1":
			fmt.Printf("将永久删除 %s 中的全部订单、客房、房型、酒店及注册账号。\n输入 清空 确认：", target)
			if !input.Scan() {
				return input.Err()
			}
			if strings.TrimSpace(input.Text()) != "清空" {
				fmt.Println("已取消。")
				continue
			}
			action = clearData
		case "2":
			action = func(ctx context.Context, tx pgx.Tx) (string, error) {
				return seedHotels(ctx, tx, manager)
			}
		case "3":
			action = seedBookings
		default:
			fmt.Println("请输入 0、1、2 或 3。")
			continue
		}

		actionCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		message, err := apply(actionCtx, db, action)
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			fmt.Println("操作失败：", err)
		} else {
			fmt.Println(message)
		}
	}
}

func apply(ctx context.Context, db *pgxpool.Pool, action func(context.Context, pgx.Tx) (string, error)) (string, error) {
	if err := database.Migrate(ctx, db, migrations.FS); err != nil {
		return "", err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(context.Background())

	// Serialize demo operations even when multiple copies of the CLI are running.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(74260821)`); err != nil {
		return "", err
	}
	message, err := action(ctx, tx)
	if err != nil {
		return "", err
	}
	return message, tx.Commit(ctx)
}

func clearData(ctx context.Context, tx pgx.Tx) (string, error) {
	// Keep sequences increasing so old login tokens cannot refer to new users.
	_, err := tx.Exec(ctx, `TRUNCATE bookings, rooms, room_types, hotel_managers, hotels, users`)
	return "业务数据已清空。重新登录前请先填充数据或注册账号。", err
}

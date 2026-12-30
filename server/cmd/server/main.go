package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	v1 "im/server/internal/api/v1"
	"im/server/internal/cache"
	"im/server/internal/config"
	"im/server/internal/model"
	"im/server/internal/pkg/jwt"
	"im/server/internal/pkg/logger"
	"im/server/internal/repository"
	"im/server/internal/router"
	"im/server/internal/service"
	"im/server/internal/ws"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "配置文件路径")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	lg := logger.Init(cfg.Log.Level, cfg.Log.Format)
	lg.Info("starting im server", "addr", cfg.Server.Addr, "mode", cfg.Server.Mode)

	db, err := openMySQL(cfg, lg)
	if err != nil {
		lg.Error("连接 MySQL 失败", "err", err)
		os.Exit(1)
	}

	if cfg.MySQL.AutoMigrate {
		if err := db.AutoMigrate(
			&model.User{}, &model.Friendship{}, &model.FriendRequest{}, &model.FriendGroup{},
			&model.Conversation{}, &model.ConversationMember{}, &model.Message{},
			&model.File{}, &model.MessageDeletion{},
			&model.Moment{}, &model.MomentLike{}, &model.MomentComment{},
			&model.AIConversation{}, &model.AIMessage{},
		); err != nil {
			lg.Error("数据库迁移失败", "err", err)
			os.Exit(1)
		}
		lg.Info("auto migrate done")
	}

	rdb := cache.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB, cfg.Redis.PoolSize)
	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := rdb.Ping(pingCtx); err != nil {
		cancel()
		lg.Error("连接 Redis 失败", "addr", cfg.Redis.Addr, "err", err)
		os.Exit(1)
	}
	cancel()

	tm := jwt.NewManager(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.AccessExpire, cfg.JWT.RefreshExpire)
	captcha := cache.NewCaptcha()

	userRepo := repository.NewUserRepo(db)
	friendRepo := repository.NewFriendRepo(db)
	chatRepo := repository.NewChatRepo(db)
	momentRepo := repository.NewMomentRepo(db)
	aiRepo := repository.NewAIRepo(db)

	hub := ws.NewHub(rdb, tm, lg)

	authSvc := service.NewAuthService(userRepo, rdb, captcha, tm, lg)
	userSvc := service.NewUserService(userRepo, friendRepo, rdb, lg)
	friendSvc := service.NewFriendService(userRepo, friendRepo, rdb, hub, lg)
	chatSvc := service.NewChatService(userRepo, friendRepo, chatRepo, hub, lg)
	fileSvc := service.NewFileService(chatRepo, "data/files", lg)
	momentSvc := service.NewMomentService(userRepo, friendRepo, momentRepo, chatRepo, hub, lg)
	aiSvc := service.NewAIService(aiRepo, fileSvc, cfg.AI, lg)

	engine := router.New(router.Deps{
		Config: cfg,
		Log:    lg,
		Auth:   v1.NewAuthHandler(authSvc),
		User:   v1.NewUserHandler(userSvc),
		Friend: v1.NewFriendHandler(friendSvc),
		Chat:   v1.NewChatHandler(chatSvc),
		File:   v1.NewFileHandler(fileSvc),
		Moment: v1.NewMomentHandler(momentSvc),
		AI:     v1.NewAIHandler(aiSvc),
		Hub:    hub,
		JWT:    tm,
		Cache:  rdb,
		DB:     db,
	})

	srv := &http.Server{
		Addr:         cfg.Server.Addr,
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		lg.Info("http server listening", "addr", cfg.Server.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			lg.Error("http server stopped unexpectedly", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	lg.Info("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		lg.Error("graceful shutdown failed", "err", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	_ = rdb.Close()
	lg.Info("bye")
}

func openMySQL(cfg *config.Config, lg *slog.Logger) (*gorm.DB, error) {
	lv := gormlogger.Silent
	switch cfg.MySQL.LogLevel {
	case "error":
		lv = gormlogger.Error
	case "warn":
		lv = gormlogger.Warn
	case "info":
		lv = gormlogger.Info
	}

	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{
		Logger:                                   gormlogger.Default.LogMode(lv),
		DisableForeignKeyConstraintWhenMigrating: true,
		TranslateError:                           true,
	})
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.MySQL.ConnMaxLifetime)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	lg.Info("mysql connected")
	return db, nil
}

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/elsyarif/boilerplate-gin/delivery/http"
	"github.com/elsyarif/boilerplate-gin/domain/event"
	"github.com/elsyarif/boilerplate-gin/infrastructure/repository/database"
	"github.com/elsyarif/boilerplate-gin/infrastructure/security"
	"github.com/elsyarif/boilerplate-gin/infrastructure/service"
	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/elsyarif/boilerplate-gin/pkg/database/mysql"
	"github.com/elsyarif/boilerplate-gin/pkg/httpserver"
	"github.com/elsyarif/boilerplate-gin/pkg/logger"
	"github.com/elsyarif/boilerplate-gin/pkg/rmqp"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.NewConfig("./", "config", "yml")
	if err != nil {
		fmt.Println(err)
		return
	}
	db := mysql.New(cfg).Connect()

	defer func(db *sql.DB) {
		err = db.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(db)

	logs := logger.NewLogger(cfg)

	ctx := context.Background()

	rmqServer, err := rmqp.NewServer(ctx, cfg, cfg.RMQ.ServerExchange)
	if err != nil {
		log.Fatal(err)
	}

	passwordHash := security.NewPasswordHash()
	userRepository := database.NewUserRepositoryMysql(cfg, db)

	authService := service.NewAuthService(userRepository, passwordHash)
	eventService := service.NewRabbitMQEventPublisher(cfg, logs, rmqServer)

	handler := gin.New()

	handler.GET("/cfg", func(c *gin.Context) {
		c.JSONP(200, gin.H{
			"status":  "success",
			"message": "OK service running...",
			"data": gin.H{
				"config": cfg,
			},
		})
	})

	http.NewRoutes(handler, &http.Routes{
		Cfg:            cfg,
		Log:            logs,
		UserRepository: userRepository,
		AuthService:    authService,
		EventPublish:   eventService,
	})

	// routes adapter

	hs := httpserver.New(handler, cfg,
		httpserver.Port("", cfg.HttpServer.Port),
		httpserver.ReadTimeout(cfg.HttpServer.ReadTimeout),
		httpserver.WriteTimeout(cfg.HttpServer.WriteTimeout),
	)

	go func() {
		for dataQueue := range rmqp.DataQueue {
			eventRegiserUser := &event.UserRegistered{}
			_ = json.Unmarshal(dataQueue.Body, &eventRegiserUser)
			fmt.Println("header ", dataQueue.Headers)
			fmt.Println("body umarshal", fmt.Sprintf("%+v", eventRegiserUser))

			err := dataQueue.Ack(false)
			if err != nil {
				fmt.Println("consume error")
				return
			}
		}
	}()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, syscall.SIGINT, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		fmt.Println("interrupt: ", s)
		fmt.Println("shutting down server...")
	case err := <-hs.Notify():
		fmt.Println("app httpServer.notify err: ", err)
	}

	err = hs.Shutdown()
	if err != nil {
		fmt.Println("app httpServer.shutdown err: ", err, "\n")
	}
}

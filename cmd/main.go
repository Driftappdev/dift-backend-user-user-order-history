package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"dift_userinfo_go/user-order-history/config"
	httpadapter "dift_userinfo_go/user-order-history/internal/adapter/http"
	natsconsumer "dift_userinfo_go/user-order-history/internal/adapter/nats_consumer"
	repositoryadapter "dift_userinfo_go/user-order-history/internal/adapter/repository"
	rewardadapter "dift_userinfo_go/user-order-history/internal/adapter/reward_event"
	natsinfra "dift_userinfo_go/user-order-history/internal/integration/nats"
	dbinfra "dift_userinfo_go/user-order-history/internal/integration/postgres"
	"dift_userinfo_go/user-order-history/internal/route"
	"dift_userinfo_go/user-order-history/internal/service"
	handlerlogic "dift_userinfo_go/user-order-history/internal/service/handler_logic"
	eventing "dift_userinfo_go/user-order-history/internal/servicecore/eventing"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("load config error: %v", err)
	}

	db, err := dbinfra.NewPostgres(cfg.Postgres.DSN)
	if err != nil {
		log.Fatalf("connect db error: %v", err)
	}
	defer dbinfra.CloseDB(db)

	natsConn, err := natsinfra.NewConnection(cfg.NATS.URL)
	if err != nil {
		log.Fatalf("connect nats error: %v", err)
	}
	defer natsConn.Close()

	repo := repositoryadapter.NewOrderPostgresRepository(db)
	rawPublisher := natsinfra.NewProducer(natsConn)
	natsPublisher, err := eventing.NewReliablePublisher(rawPublisher)
	if err != nil {
		log.Fatalf("init reliable publisher failed: %v", err)
	}
	rewardProducer := rewardadapter.NewRewardProducer(natsPublisher, cfg.NATS.RewardSubject)

	commandSvc := service.NewOrderCommandService(repo, rewardProducer)
	querySvc := service.NewOrderQueryService(repo)

	handler := handlerlogic.NewOrderEventHandler(commandSvc)
	consumer := natsconsumer.NewOrderEventConsumer(handler)
	subscriber := natsinfra.NewSubscriber(natsConn)
	reliableSubscriber, err := eventing.NewReliableSubscriber()
	if err != nil {
		log.Fatalf("init reliable subscriber failed: %v", err)
	}

	if err := subscriber.Subscribe(
		ctx,
		cfg.NATS.OrderSubject,
		cfg.NATS.QueueGroup,
		reliableSubscriber.Wrap(ctx, cfg.NATS.OrderSubject, consumer.Handle),
	); err != nil {
		log.Fatalf("subscribe error: %v", err)
	}

	mw := httpadapter.NewMiddlewareSet("user-order-history")
	r := gin.Default()
	r.Use(
		httpadapter.Recover(mw),
		httpadapter.AccessLog(mw),
		httpadapter.RateLimit(mw),
	)
	route.RegisterOrderRoutes(r, querySvc)

	httpSrv := &http.Server{
		Addr:              ":" + cfg.HTTP.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("http server stopped: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

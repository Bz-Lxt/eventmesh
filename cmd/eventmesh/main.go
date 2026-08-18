package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/eventmesh/config"
	"github.com/Bz-Lxt/eventmesh/engine"
	"github.com/Bz-Lxt/eventmesh/httpapi"
)

func main() {
	var (
		dir  = flag.String("data", "data", "data directory")
		addr = flag.String("addr", ":8080", "listen address")
		web  = flag.String("web", "web", "static ui directory (embedded assets take precedence)")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{Dir: *dir, Addr: *addr, Web: *web}))
	if err != nil {
		log.Fatal(err)
	}
	m, err := engine.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer m.Close()
	srv := httpapi.New(m, cfg.Addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("eventmesh listen %s data=%s", cfg.Addr, cfg.Dir)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}

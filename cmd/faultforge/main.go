package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/DucChau/faultforge/internal/config"
	"github.com/DucChau/faultforge/internal/proxy"
)

var version = "0.1.0"

func main() {
	configPath := flag.String("config", "faultforge.yaml", "path to fault rules config")
	listenAddr := flag.String("listen", ":9090", "address the proxy listens on")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("faultforge v%s\n", version)
		os.Exit(0)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("❌  failed to load config %s: %v", *configPath, err)
	}

	log.Printf("⚡ faultforge v%s — chaos proxy starting", version)
	log.Printf("   upstream : %s", cfg.Upstream)
	log.Printf("   listen   : %s", *listenAddr)
	log.Printf("   rules    : %d loaded", len(cfg.Rules))

	handler := proxy.New(cfg)

	srv := &http.Server{
		Addr:    *listenAddr,
		Handler: handler,
	}

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	log.Printf("🔥 proxy is live — point your client at http://localhost%s", *listenAddr)

	<-stop
	log.Println("🛑 shutting down gracefully...")
}
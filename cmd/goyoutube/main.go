// Command goyoutube runs the YouTube audio plugin as a gRPC server.
package main

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"google.golang.org/grpc"

	pb "github.com/brutalzinn/goyoutube/gen/goyoutube/v1"
	"github.com/brutalzinn/goyoutube/internal/server"
)

func main() {
	addr := flag.String("addr", env("GOYOUTUBE_ADDR", "127.0.0.1:50052"), "gRPC listen address")
	cache := flag.String("cache", env("GOYOUTUBE_CACHE", defaultCache()), "audio cache folder")
	ytdlp := flag.String("yt-dlp", env("GOYOUTUBE_YTDLP", "yt-dlp"), "yt-dlp binary")
	flag.Parse()

	srv, err := server.New(*cache, *ytdlp)
	if err != nil {
		log.Fatal(err)
	}
	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	g := grpc.NewServer()
	pb.RegisterAudioSourceServer(g, srv)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; g.GracefulStop() }()

	log.Printf("goyoutube listening on %s (cache %s)", lis.Addr(), *cache)
	if err := g.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func defaultCache() string {
	d, err := os.UserCacheDir()
	if err != nil {
		return "cache"
	}
	return filepath.Join(d, "goyoutube")
}

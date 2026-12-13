// Command goyoutube-get fetches a YouTube URL's audio from a goyoutube server.
//
//	goyoutube-get -o out.mp3 https://youtu.be/ID
//	goyoutube-get            # prints health
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/brutalzinn/goyoutube/client"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:50052", "goyoutube address")
	out := flag.String("o", "out.mp3", "output file")
	start := flag.String("start", "", "clip start, e.g. 0:10")
	end := flag.String("end", "", "clip end, e.g. 0:20")
	flag.Parse()

	c, err := client.Dial(*addr)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if flag.NArg() == 0 {
		h, err := c.Health(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %s\n", h.State, h.Message)
		return
	}
	r, err := c.Fetch(ctx, &client.Request{Url: flag.Arg(0), StartAt: *start, EndAt: *end})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, r.Audio, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s: %d bytes, video %s, cached=%v, %d ms\n", *out, len(r.Audio), r.VideoId, r.Cached, r.LatencyMs)
}

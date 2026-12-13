// Package server implements the goyoutube AudioSource gRPC service.
package server

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/brutalzinn/goyoutube/gen/goyoutube/v1"
)

type Server struct {
	pb.UnimplementedAudioSourceServer
	cacheDir string
	ytdlp    string
	mu       sync.Mutex // one download per key at a time
	inflight map[string]*sync.Mutex
}

func New(cacheDir, ytdlp string) (*Server, error) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, err
	}
	return &Server{cacheDir: cacheDir, ytdlp: ytdlp, inflight: map[string]*sync.Mutex{}}, nil
}

var idRe = regexp.MustCompile(`(?:v=|youtu\.be/|shorts/|embed/)([A-Za-z0-9_-]{11})`)

// VideoID extracts the 11-character id from a YouTube URL.
func VideoID(url string) (string, error) {
	m := idRe.FindStringSubmatch(url)
	if m == nil {
		return "", fmt.Errorf("not a YouTube URL: %q", url)
	}
	return m[1], nil
}

func (s *Server) lock(key string) func() {
	s.mu.Lock()
	m, ok := s.inflight[key]
	if !ok {
		m = &sync.Mutex{}
		s.inflight[key] = m
	}
	s.mu.Unlock()
	m.Lock()
	return m.Unlock
}

func (s *Server) Fetch(ctx context.Context, r *pb.FetchRequest) (*pb.FetchResponse, error) {
	t0 := time.Now()
	url := strings.TrimSpace(r.GetUrl())
	id, err := VideoID(url)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	key := id
	if r.GetStartAt() != "" || r.GetEndAt() != "" {
		h := sha1.Sum([]byte(r.GetStartAt() + "|" + r.GetEndAt()))
		key = id + "_" + hex.EncodeToString(h[:4])
	}
	path := filepath.Join(s.cacheDir, key+".mp3")

	unlock := s.lock(key)
	defer unlock()

	cached := true
	if _, err := os.Stat(path); err != nil {
		cached = false
		if err := s.download(ctx, url, path, r.GetStartAt(), r.GetEndAt()); err != nil {
			return nil, status.Error(codes.Unavailable, err.Error())
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.FetchResponse{
		Audio: b, Format: "mp3", VideoId: id, Cached: cached,
		LatencyMs: time.Since(t0).Milliseconds(),
	}, nil
}

func (s *Server) download(ctx context.Context, url, path, start, end string) error {
	tmp := path + ".part.mp3"
	args := []string{"-q", "--no-playlist", "-x", "--audio-format", "mp3", "-o", tmp, "--force-overwrites"}
	if start != "" || end != "" {
		if start == "" {
			start = "0"
		}
		section := "*" + start + "-"
		if end != "" {
			section += end
		} else {
			section += "inf"
		}
		args = append(args, "--download-sections", section)
	}
	args = append(args, url)
	out, err := exec.CommandContext(ctx, s.ytdlp, args...).CombinedOutput()
	if err != nil {
		os.Remove(tmp)
		return fmt.Errorf("yt-dlp: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return os.Rename(tmp, path)
}

func (s *Server) Health(ctx context.Context, _ *pb.HealthRequest) (*pb.HealthResponse, error) {
	out, err := exec.CommandContext(ctx, s.ytdlp, "--version").Output()
	if err != nil {
		return &pb.HealthResponse{State: pb.HealthResponse_STATE_ERROR, Message: "yt-dlp not found: " + err.Error()}, nil
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return &pb.HealthResponse{State: pb.HealthResponse_STATE_ERROR, Message: "ffmpeg not found (yt-dlp needs it for mp3)"}, nil
	}
	return &pb.HealthResponse{State: pb.HealthResponse_STATE_READY, Message: "yt-dlp " + strings.TrimSpace(string(out))}, nil
}

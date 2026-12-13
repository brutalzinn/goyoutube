# goyoutube

A gRPC plugin for [focus-helper](https://github.com/brutalzinn/focus-helper) that
fetches the audio of a YouTube video with `yt-dlp`, caches it as MP3 and returns
the bytes. The caller (focus-helper) plays it. Sibling of
[goboeing](https://github.com/brutalzinn/goboeing), the voice plugin.

## API (`proto/goyoutube/v1/player.proto`)

| RPC | |
|---|---|
| `Fetch(url, start_at, end_at)` | MP3 bytes, `video_id`, `cached`, `latency_ms`. `start_at`/`end_at` (e.g. `0:10`) cut a clip. |
| `Health()` | `READY` with the yt-dlp version, or `ERROR` saying what is missing |

## Run

```sh
sudo apt install -y ffmpeg && pipx install yt-dlp   # or: sudo apt install yt-dlp
make build
./bin/goyoutube                      # 127.0.0.1:50052, cache in ~/.cache/goyoutube
./bin/goyoutube-get                  # health
./bin/goyoutube-get -o a.mp3 -start 0:10 -end 0:20 https://youtu.be/VIDEO_ID
```

Flags / env: `-addr` `GOYOUTUBE_ADDR`, `-cache` `GOYOUTUBE_CACHE`, `-yt-dlp` `GOYOUTUBE_YTDLP`.

## Develop

`make proto` (needs `buf`, `protoc-gen-go`, `protoc-gen-go-grpc`), `make test`.

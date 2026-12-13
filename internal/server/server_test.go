package server

import "testing"

func TestVideoID(t *testing.T) {
	for url, want := range map[string]string{
		"https://www.youtube.com/watch?v=-VVML0k5xsk":        "-VVML0k5xsk",
		"https://youtu.be/W5Z-d1Zx02o?t=3":                   "W5Z-d1Zx02o",
		"https://www.youtube.com/shorts/8trgESN1Eks":         "8trgESN1Eks",
		"https://www.youtube.com/watch?list=x&v=q47QIEua2eA": "q47QIEua2eA",
	} {
		got, err := VideoID(url)
		if err != nil || got != want {
			t.Errorf("VideoID(%q) = %q, %v; want %q", url, got, err, want)
		}
	}
	if _, err := VideoID("https://example.com"); err == nil {
		t.Error("expected error for non-YouTube URL")
	}
}

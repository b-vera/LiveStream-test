package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type LiveStream struct {
	segments       []string
	sequence       int
	mu             sync.Mutex
	nextSegmentNum int
	totalSegments  int
}

var stream *LiveStream

func InitStream() {
	stream = &LiveStream{
		segments:       []string{},
		sequence:       0,
		nextSegmentNum: 3,
		totalSegments:  64,
	}

	loadExistingSegments()

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			stream.rotate()
		}
	}()
}

func loadExistingSegments() {
	files, err := os.ReadDir("./segments")
	if err != nil {
		fmt.Println("Error leyendo segmentos:", err)
		return
	}

	var segments []string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".ts") {
			segments = append(segments, file.Name())
		}
	}

	sort.Strings(segments)

	if len(segments) >= 3 {
		stream.segments = segments[:3]
		stream.nextSegmentNum = 3
	} else {
		stream.segments = segments
		stream.nextSegmentNum = len(segments)
	}
}

func (ls *LiveStream) rotate() {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if len(ls.segments) > 0 {
		ls.segments = ls.segments[1:]
	}

	nextNum := ls.nextSegmentNum % ls.totalSegments
	ls.segments = append(ls.segments, fmt.Sprintf("segment%d.ts", nextNum))

	ls.nextSegmentNum++
	ls.sequence++
}

func StreamHandler(w http.ResponseWriter, r *http.Request) {
	stream.mu.Lock()
	segments := stream.segments
	sequence := stream.sequence
	stream.mu.Unlock()

	var sb strings.Builder
	fmt.Fprintf(&sb, "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:10\n#EXT-X-MEDIA-SEQUENCE:%d\n", sequence)
	for _, seg := range segments {
		fmt.Fprintf(&sb, "#EXTINF:10.0,\n/segment?name=%s\n", seg)
	}

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-cache")
	fmt.Fprint(w, sb.String())
}

func SegmentHandler(w http.ResponseWriter, r *http.Request) {
	segmentName := r.URL.Query().Get("name")

	segmentPath := filepath.Join("./segments", filepath.Base(segmentName))

	if _, err := os.Stat(segmentPath); os.IsNotExist(err) {
		http.Error(w, "Segmento no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "video/mp2t")
	http.ServeFile(w, r, segmentPath)
}

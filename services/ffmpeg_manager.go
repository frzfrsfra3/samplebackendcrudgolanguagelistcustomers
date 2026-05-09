package services

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"iptv-backend/config"
)

type FFmpegManager struct {
	mu       sync.Mutex
	active   map[int]*exec.Cmd
}

var FFMpeg = &FFmpegManager{
	active: make(map[int]*exec.Cmd),
}

func (m *FFmpegManager) StartStream(streamID int, slug, sourceURL string) (int, error) {
	cfg := config.AppConfig
	outDir := filepath.Join(cfg.HLSBasePath, slug)
	os.MkdirAll(outDir, 0755)
	// clean old files
	// args: ffmpeg args with hls flags (identical to original)
	args := []string{
		"-hide_banner", "-loglevel", "warning",
		"-user_agent", "VLC/3.0.18",
		"-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "10",
		"-i", sourceURL,
		"-c", "copy",
		"-f", "hls",
		"-hls_time", "4",
		"-hls_list_size", "6",
		"-hls_flags", "delete_segments+append_list+omit_endlist",
		"-hls_segment_type", "mpegts",
		"-hls_segment_filename", filepath.Join(outDir, "index%d.ts"),
		filepath.Join(outDir, "index.m3u8"),
	}
	cmd := exec.Command(cfg.FFmpegBinary, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	err := cmd.Start()
	if err != nil {
		return 0, err
	}
	m.mu.Lock()
	m.active[streamID] = cmd
	m.mu.Unlock()
	go func() {
		cmd.Wait()
		m.mu.Lock()
		delete(m.active, streamID)
		m.mu.Unlock()
	}()
	return cmd.Process.Pid, nil
}

func (m *FFmpegManager) StopStream(streamID int) {
	m.mu.Lock()
	cmd, exists := m.active[streamID]
	if exists {
		cmd.Process.Kill()
		delete(m.active, streamID)
	}
	m.mu.Unlock()
}
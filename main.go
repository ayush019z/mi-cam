package main

import (
	"slices"

	"github.com/AlexxIT/go2rtc/internal/api"
	"github.com/AlexxIT/go2rtc/internal/api/ws"
	"github.com/AlexxIT/go2rtc/internal/app"
	"github.com/AlexxIT/go2rtc/internal/debug"
	"github.com/AlexxIT/go2rtc/internal/exec"
	"github.com/AlexxIT/go2rtc/internal/ffmpeg"
	"github.com/AlexxIT/go2rtc/internal/hls"
	"github.com/AlexxIT/go2rtc/internal/http"
	"github.com/AlexxIT/go2rtc/internal/mjpeg"
	"github.com/AlexxIT/go2rtc/internal/mp4"
	"github.com/AlexxIT/go2rtc/internal/rtsp"
	"github.com/AlexxIT/go2rtc/internal/streams"
	"github.com/AlexxIT/go2rtc/internal/webrtc"
	"github.com/AlexxIT/go2rtc/internal/xiaomi"
	"github.com/AlexxIT/go2rtc/pkg/shell"
)

func main() {
	app.Version = "0.1.0-micam"

	type module struct {
		name string
		init func()
	}

	modules := []module{
		{"", app.Init},          // init config and logs
		{"api", api.Init},       // init API before all others
		{"ws", ws.Init},         // init WS API endpoint
		{"", streams.Init},      // stream registry
		{"http", http.Init},     // HTTP server
		{"rtsp", rtsp.Init},     // RTSP server (for NVR / VLC / ffmpeg)
		{"webrtc", webrtc.Init}, // WebRTC server
		{"mp4", mp4.Init},       // MP4 API
		{"hls", hls.Init},       // HLS API
		{"mjpeg", mjpeg.Init},   // MJPEG & snapshot API
		{"exec", exec.Init},     // optional exec source
		{"ffmpeg", ffmpeg.Init}, // optional ffmpeg transcoding
		{"xiaomi", xiaomi.Init}, // Xiaomi Mi Home cameras (MISS + legacy)
		{"debug", debug.Init},   // debug endpoint
		{"", streams.Start},     // start configured streams
	}

	for _, m := range modules {
		if app.Modules == nil || m.name == "" || slices.Contains(app.Modules, m.name) {
			m.init()
		}
	}

	shell.WaitForSignal()
}

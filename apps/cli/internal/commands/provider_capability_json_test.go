package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestProviderCapabilitiesPreserveFullWireContract(t *testing.T) {
	// The full capability schema includes content constraints, notices, and
	// media fields beyond the CLI's human-readable table columns.
	const source = `{"$schema":"https://example.test/api/v1/schemas/CapabilitiesOutputBody.json","profiles":[{"key":"short_video","name":"Short video","description":"Short-form video."}],"capabilities":[{"provider":"discord","profile":"short_text","output_profile":"discord.text","intents":["post"],"media_shapes":["text"],"label":"Discord message","native_scheduling":false,"openpost_queued":true,"requires_app_review":false,"requires_public_media":false,"capability_revision":"2026-12","content":{"body":{"required":false,"max_length":2000},"title":{"required":false},"description":{"required":false},"alt_text":{"required":false}},"media":{"min_count":0,"max_count":0,"allowed_mimes":[],"requires_public_url":false,"requires_https_fetchable":false},"settings":[{"key":"tts","type":"boolean"}]},{"provider":"tiktok","profile":"short_video","output_profile":"tiktok.video","intents":["post"],"media_shapes":["video"],"label":"TikTok video","native_scheduling":false,"openpost_queued":true,"requires_app_review":true,"requires_public_media":true,"content":{"body":{"required":false,"max_length":2200},"title":{"required":false},"description":{"required":false},"alt_text":{"required":false}},"media":{"min_count":1,"max_count":1,"allowed_mimes":["video/mp4"],"allowed_video_codecs":["h264"],"max_frame_rate":60,"min_width":360,"requires_public_url":false,"requires_https_fetchable":true},"settings":[{"key":"privacy_level","type":"select","options_source":"tiktok_privacy_levels","required":true}],"notices":[{"key":"privacy_required","placement":"publish","text":"Choose a privacy setting."}],"capability_revision":"2026-12"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/capabilities" {
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(source))
	}))
	defer srv.Close()
	for _, filter := range [][]string{nil, {"--provider", "tiktok"}, {"--content-profile", "short_video"}, {"--provider", "missing"}} {
		args := []string{"--instance", srv.URL, "--token", "op_cli_test", "--json", "provider", "capabilities"}
		out, err := executeRootCaptureStdout(t, append(args, filter...)...)
		if err != nil {
			t.Fatal(err)
		}
		var got, want map[string]any
		if err = json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal([]byte(source), &want); err != nil {
			t.Fatal(err)
		}
		items := want["capabilities"].([]any)
		if len(filter) > 0 {
			if filter[1] == "missing" {
				items = []any{}
			} else {
				items = items[1:]
			}
		}
		want["capabilities"] = items
		if !reflect.DeepEqual(got, want) {
			t.Errorf("filter=%v\ngot %s\nwant %+v", filter, out, want)
		}
	}
}

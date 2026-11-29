package app

import (
	"context"
	"testing"
)

func TestSwitchRoomBenchmarkReplay(t *testing.T) {
	t.Chdir("../..")
	options := benchmarkOptions{
		workload: "switch-room", profile: "gameplay", viewport: "full",
		raster: "single", filter: "none", color: "none",
		width: 180, height: 65, frames: 18, warmup: 3, fps: 60, tile: 32,
	}
	single, err := runTerminalReplay(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	options.raster, options.filter, options.viewport = "batched", "cpu", "centered"
	batched, err := runTerminalReplay(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	if single.State != batched.State || single.State.Tick == 0 {
		t.Fatalf("replay state differs by pipeline or viewport: %+v versus %+v", single.State, batched.State)
	}
	last := single.Frames[len(single.Frames)-1]
	if last.Width != options.width-1 || last.Height >= options.height || !last.Presented || last.Bytes == 0 {
		t.Fatalf("invalid full-grid presentation: %+v", last)
	}
	centered := batched.Frames[len(batched.Frames)-1]
	if centered.Width > 160 || centered.Height > 60 {
		t.Fatalf("centered viewport exceeded its budget: %+v", centered)
	}
}

func TestPacedFullscreenReplayUsesGamePresenter(t *testing.T) {
	t.Chdir("../..")
	o := benchmarkOptions{workload: "switch-room", profile: "gameplay", viewport: "full", raster: "batched", filter: "cpu", color: "truecolor", width: 239, height: 54, frames: 8, warmup: 2, fps: 60, tile: 32, paced: true}
	result, err := runTerminalReplay(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	last := result.Frames[len(result.Frames)-1]
	if result.Presentation != "latest frame" || !last.Presented || last.InputToWriteNS <= 0 || last.Width != 238 || last.Height != 50 || result.Delivery.Bytes == 0 {
		t.Fatalf("presenter %q, final frame %+v", result.Presentation, last)
	}
}

func TestReplayGridBudgets(t *testing.T) {
	for _, check := range []struct {
		w, h    int
		live    bool
		limit   int
		allowed bool
	}{
		{239, 54, true, 0, true},
		{256, 256, true, 0, true},
		{257, 256, true, 0, false},
		{1024, 512, true, 0, false},
		{1024, 512, false, 0, true},
		{1024, 512, true, 524288, true},
		{4096, 4096, false, 0, false},
		{4097, 10, true, 1000000, false},
	} {
		err := validateBenchmarkGrid(check.w, check.h, check.live, check.limit)
		if (err == nil) != check.allowed {
			t.Errorf("%+v: %v", check, err)
		}
	}
}

package congestion

import (
	"testing"

	"github.com/sagernet/quic-go/congestion"
)

func TestInitialWindow(t *testing.T) {
	const size congestion.ByteCount = 1280
	if got := NewCubicSender(DefaultClock{}, size, false).GetCongestionWindow(); got != 32*size {
		t.Fatalf("legacy window = %d", got)
	}
	for packets, count := range map[int]int{0: 32, 1: minCongestionWindowPackets, 16: 16, 64: 64, 128: 128, 20001: int(MaxCongestionWindowPackets)} {
		want := congestion.ByteCount(count) * size

		if got := NewCubicSenderWithInitialWindow(DefaultClock{}, size, false, packets).GetCongestionWindow(); got != want {
			t.Fatalf("packets=%d, window=%d, want %d", packets, got, want)
		}
		if got := NewCubicSenderWithInitialWindow(DefaultClock{}, size, true, packets).GetCongestionWindow(); got != want {
			t.Fatalf("packets=%d, window=%d, want %d", packets, got, want)
		}
	}
}

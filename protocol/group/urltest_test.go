package group

import (
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/common/urltest"
	C "github.com/sagernet/sing-box/constant"
	N "github.com/sagernet/sing/common/network"
)

func TestSelectForDialAfterProbeFailure(t *testing.T) {
	detour := outbound.NewAdapter(C.TypeDirect, "test-outbound", []string{N.NetworkTCP}, nil)
	history := urltest.NewHistoryStorage()
	group := &URLTestGroup{
		outbounds: []adapter.Outbound{detour},
		history:   history,
	}

	selected, err := group.selectForDial(N.NetworkTCP)
	if err != nil || selected != detour {
		t.Fatalf("initial fallback selection = %v, %v; want %v, nil", selected, err, detour)
	}

	group.hasChecked.Store(true)
	if _, err = group.selectForDial(N.NetworkTCP); err == nil {
		t.Fatal("dial selection succeeded after all probe histories were deleted")
	}

	history.StoreURLTestHistory(detour.Tag(), &adapter.URLTestHistory{Delay: 10})
	selected, err = group.selectForDial(N.NetworkTCP)
	if err != nil || selected != detour {
		t.Fatalf("selection with healthy history = %v, %v; want %v, nil", selected, err, detour)
	}
}

package troubleshoot

import (
	"context"
	"slices"
	"testing"
	"time"

	"go.sia.tech/core/types"
	"go.sia.tech/coreutils/chain"
	"go.sia.tech/coreutils/rhp/v4/quic"
	"go.sia.tech/coreutils/rhp/v4/siamux"
	"go.sia.tech/coreutils/threadgroup"
	"go.uber.org/zap"
)

func TestMissingQUICAddress(t *testing.T) {
	const missingQUIC = "host has not announced a QUIC address, which is required for browser and mobile clients: check that hostd was able to get a TLS certificate"

	m := &Manager{
		tg:       threadgroup.New(),
		log:      zap.NewNop(),
		cooldown: make(map[types.PublicKey]time.Time),
	}
	defer m.Close()

	test := func(t *testing.T, addrs []chain.NetAddress, want bool) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		res, err := m.TestHost(ctx, Host{PublicKey: types.GeneratePrivateKey().PublicKey(), RHP4NetAddresses: addrs})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range res.RHP4 {
			if got := slices.Contains(r.Errors, missingQUIC); got != want {
				t.Fatalf("expected missing QUIC error %t, got %t: %v", want, got, r.Errors)
			}
		}
	}

	test(t, []chain.NetAddress{{Protocol: siamux.Protocol, Address: "127.0.0.1:1"}}, true)
	test(t, []chain.NetAddress{
		{Protocol: siamux.Protocol, Address: "127.0.0.1:1"},
		{Protocol: quic.Protocol, Address: "127.0.0.1:1"},
	}, false)
}

func TestDuplicateProtocol(t *testing.T) {
	m := &Manager{
		tg:       threadgroup.New(),
		log:      zap.NewNop(),
		cooldown: make(map[types.PublicKey]time.Time),
	}
	defer m.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := m.TestHost(ctx, Host{PublicKey: types.GeneratePrivateKey().PublicKey(), RHP4NetAddresses: []chain.NetAddress{
		{Protocol: siamux.Protocol, Address: "127.0.0.1:1"},
		{Protocol: siamux.Protocol, Address: "127.0.0.1:2"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	const duplicate = `duplicate protocol "siamux"`
	if slices.Contains(res.RHP4[0].Errors, duplicate) {
		t.Fatalf("unexpected duplicate error on first address: %v", res.RHP4[0].Errors)
	} else if !slices.Contains(res.RHP4[1].Errors, duplicate) {
		t.Fatalf("expected duplicate error on second address: %v", res.RHP4[1].Errors)
	}
	if res.RHP4[1].NetAddress.Address != "127.0.0.1:2" {
		t.Fatalf("expected duplicate result to keep its address, got %q", res.RHP4[1].NetAddress.Address)
	}
}

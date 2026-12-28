package cmd

import (
	"testing"

	zpb "google.golang.org/grpc/channelz/grpc_channelz_v1"
)

func TestPrettyAddressUnix(t *testing.T) {
	const path = "/tmp/channelz.sock"
	addr := &zpb.Address{Address: &zpb.Address_UdsAddress_{
		UdsAddress: &zpb.Address_UdsAddress{Filename: path},
	}}
	if got := prettyAddress(addr); got != path {
		t.Errorf("prettyAddress() = %q, want %q", got, path)
	}
}

func TestPrettyAddressOther(t *testing.T) {
	addr := &zpb.Address{Address: &zpb.Address_OtherAddress_{
		OtherAddress: &zpb.Address_OtherAddress{Name: "in-process"},
	}}
	if got := prettyAddress(addr); got != "in-process" {
		t.Errorf("prettyAddress() = %q, want in-process", got)
	}
	if got := prettyAddress(nil); got != "" {
		t.Errorf("prettyAddress(nil) = %q, want empty string", got)
	}
}

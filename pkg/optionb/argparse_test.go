package optionb_test

import (
	"testing"

	"github.com/tedtasman/optionb/pkg/optionb"
)

// ParseArguments
const (
	alpha = 1 << iota
	beta
	gamma
	delta
	epsilon
)

func TestParseArgumentsBools(t *testing.T) {
	g := &optionb.Group{
		Bools: []*optionb.BoolFlag{
			{Short: 'a', Long: "alpha", Value: alpha},
			{Short: 'b', Long: "beta", Value: beta},
			{Short: 'c', Long: "gamma", Value: gamma},
			{Short: 'd', Long: "delta", Value: delta},
			{Short: 'e', Long: "epsilon", Value: epsilon},
		},
		Strings: []*optionb.StringFlag{
			{Short: 's', Long: "sigma"},
			{Short: 't', Long: "tau"},
			{Short: 'u', Long: "upsilon"},
		},
	}
	args := []string{"-a", "--beta", "-cd", "do", "not", "parse", "these"}
	wantArgs := args[3:]
	gotArgs, err := g.ParseArguments(args)
	if err != nil {
		t.Error(err)
	}
	if len(gotArgs) != len(wantArgs) {
		t.Errorf("got wrong size arguments back. Wanted length: %d, got length: %d", len(wantArgs), len(gotArgs))
	}
	for i := range len(wantArgs) {
		if gotArgs[i] != wantArgs[i] {
			t.Errorf("got wrong arguments back. Wanted %v, got %v", wantArgs, gotArgs)
		}
	}
	wantValues := []uint{alpha, beta, gamma, delta}
	for _, value := range wantValues {
		if !g.Has(value) {
			t.Errorf("options set improperly. Wanted %d in mask", value)
		}
	}
}

func TestParseStringsBools(t *testing.T) {
	sigma := &optionb.StringFlag{Short: 's', Long: "sigma"}
	tau := &optionb.StringFlag{Short: 't', Long: "tau"}
	upsilon := &optionb.StringFlag{Short: 'u', Long: "upsilon"}
	g := &optionb.Group{
		Bools: []*optionb.BoolFlag{
			{Short: 'a', Long: "alpha", Value: alpha},
			{Short: 'b', Long: "beta", Value: beta},
			{Short: 'c', Long: "gamma", Value: gamma},
		},
		Strings: []*optionb.StringFlag{sigma, tau, upsilon},
	}
	args := []string{"-s", "s-value", "--tau", "t-value", "-u", "u-value", "ignore", "this"}
	wantArgs := args[6:]
	gotArgs, err := g.ParseArguments(args)
	if err != nil {
		t.Error(err)
	}
	if len(gotArgs) != len(wantArgs) {
		t.Errorf("got wrong size arguments back. Wanted length: %d, got length: %d", len(wantArgs), len(gotArgs))
	}
	for i := range len(wantArgs) {
		if gotArgs[i] != wantArgs[i] {
			t.Errorf("got wrong arguments back. Wanted %v, got %v", wantArgs, gotArgs)
		}
	}
	if len(gotArgs) != len(wantArgs) {
		t.Errorf("got wrong size arguments back. Wanted length: %d, got length: %d", len(wantArgs), len(gotArgs))
	}
	if sigma.Value != "s-value" {
		t.Errorf("got wrong value for sigma. Wanted: s-value, got %s", sigma.Value)
	}
	if tau.Value != "t-value" {
		t.Errorf("got wrong value for tau. Wanted: t-value, got %s", sigma.Value)
	}
	if upsilon.Value != "u-value" {
		t.Errorf("got wrong value for upsilon. Wanted: u-value, got %s", sigma.Value)
	}
}

// End ParseArguments

// NextArg
func TestNextArgShortensByOne(t *testing.T) {
	start := []string{"one", "two", "three"}
	want := 2
	got := len(optionb.NextArg(start))
	if want != got {
		t.Errorf("did not shorten by one. Wanted length: %d, Got length: %d", want, got)
	}
}

func TestNextArgRemovesFront(t *testing.T) {
	start := []string{"one", "two", "three"}
	want := "two"
	got := optionb.NextArg(start)[0]
	if want != got {
		t.Errorf("did not remove from the front. Wanted item: %s, Got item: %s", want, got)
	}
}

func TestNextArgHandlesLastItem(t *testing.T) {
	start := []string{"one"}
	want := 0
	got := len(optionb.NextArg(start))
	if want != got {
		t.Errorf("did not return empty slice after last item. Wanted length: %d, Got length: %d", want, got)
	}
}

func TestNextArgHandlesEmpty(t *testing.T) {
	start := []string{}
	want := 0
	got := len(optionb.NextArg(start))
	if want != got {
		t.Errorf("did not return empty slice from empty slice. Wanted length: %d, Got length: %d", want, got)
	}
}

// End NextArg

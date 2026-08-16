package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunProducesAllStrategies(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-nodes=5", "-keys=100", "-replicas=10,20"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"naive", "ring", "vnode k=10", "vnode k=20"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("output missing %q:\n%s", want, out.String())
		}
	}
}

func TestRunRejectsInvalidConfiguration(t *testing.T) {
	for _, args := range [][]string{
		{"-nodes=1"},
		{"-keys=0"},
		{"-replicas=0"},
		{"unexpected"},
	} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Fatalf("run(%q) succeeded, want error", args)
		}
	}
}

func TestParseReplicas(t *testing.T) {
	got, err := parseReplicas("1, 50,150")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 50, 150}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("replicas[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

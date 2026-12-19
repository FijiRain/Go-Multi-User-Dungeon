package main

import (
	"testing"
)

func TestFloodCmd(t *testing.T) {
	t.Log("Test flood command")
	clientTest := &Client{}
	count := 16
	for i := range count {
		got := watchCmdFlood(clientTest)
		switch {
		case i < 15:
			want := false
			if want != got {
				t.Fatalf("call %d got %v, want %v", i, got, want)
			}
		case i == 15:
			want := true
			if want != got {
				t.Fatalf("call %d got %v, want %v", i, got, want)
			}
		}
	}
}

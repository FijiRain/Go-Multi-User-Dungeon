package protocol

import (
	"errors"
	"testing"
)

// Table-driven tests ____
func TestParseLine(t *testing.T) {
	tests := []struct {
		name    string // nom du test
		input   string // str qu'on envoie
		wantcmd string //
		wantmsg string
		wanterr error
	}{
		{name: "utf8", input: "\xff", wanterr: ErrInvalidUTF8},
		{name: "validchar", input: "\a", wanterr: ErrForbChar},
		{name: "emptyline", input: "   ", wanterr: ErrOnlySpaces},
		{name: "nominal maj", input: "MOVE north", wantcmd: "MOVE", wantmsg: "north"},
		{name: "nominal min", input: "move north", wantcmd: "MOVE", wantmsg: "north"},
		{name: "nominal multiword", input: "TAKE  Healing Potion\r\n", wantcmd: "TAKE", wantmsg: "Healing Potion"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, msg, err := ParseLine(tc.input)
			if !errors.Is(err, tc.wanterr) { // errors.Is(nil, nil) == true, donc verifie les d'erreur ET l'absence d'erreur sur les cas valides
				t.Fatalf("got err %v, want %v", err, tc.wanterr)
			}
			if cmd != tc.wantcmd || msg != tc.wantmsg {
				t.Errorf("got %s %s, want %s %s", cmd, msg, tc.wantcmd, tc.wantmsg)
			}
		})
	}
}

// Separated tests _____

// func TestUTF8(t *testing.T) {
// 	t.Log("Test UTF8")
// 	want := ErrInvalidUTF8
// 	_, _, err := ParseLine("\xff")
// 	if !errors.Is(err, want) {
// 		t.Errorf("got %q, want %q", err, want)
// 	}
// }

// func TestValidChar(t *testing.T) {
// 	t.Log("Test ValidChar")
// 	want := ErrForbChar
// 	_, _, err := ParseLine("\a")
// 	if !errors.Is(err, want) {
// 		t.Errorf("got %q, want %q", err, want)
// 	}
// }

// func TestEmptyLine(t *testing.T) {
// 	t.Log("Test Empty line")
// 	want := ErrOnlySpaces
// 	_, _, err := ParseLine("     ")
// 	if !errors.Is(err, want) {
// 		t.Errorf("got %q, want %q", err, want)
// 	}
// }

// func TestNominaMaj(t *testing.T) {
// 	t.Log("Test Nominal")
// 	want1 := "CONNECT"
// 	want2 := "player"
// 	cmd, name, err := ParseLine("CONNECT player")
// 	if err != nil {
// 		t.Fatal()
// 	}
// 	if want1 != cmd || want2 != name {
// 		t.Errorf("got %s %s, want %s %s", cmd, name, want1, want2)

// 	}
// }

// func TestNominalMin(t *testing.T) {
// 	t.Log("Test Nominal")
// 	want1 := "MOVE"
// 	want2 := "north"
// 	cmd, name, err := ParseLine("move north")
// 	if err != nil {
// 		t.Fatal()
// 	}
// 	if want1 != cmd || want2 != name {
// 		t.Errorf("got %s %s, want %s %s", cmd, name, want1, want2)

// 	}
// }

// func TestMultiWords(t *testing.T) {
// 	t.Log("Test Nominal")
// 	want1 := "TAKE"
// 	want2 := "Healing Potion"
// 	cmd, name, err := ParseLine("TAKE  Healing Potion\r\n")
// 	if err != nil {
// 		t.Fatal()
// 	}
// 	if want1 != cmd || want2 != name {
// 		t.Errorf("got %s %s, want %s %s", cmd, name, want1, want2)

// 	}
// }

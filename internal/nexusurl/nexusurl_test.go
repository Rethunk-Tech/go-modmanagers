package nexusurl

import "testing"

var idCases = map[string]int{
	"https://www.nexusmods.com/stardewvalley/mods/1915":      1915,
	"https://www.nexusmods.com/stardewvalley/Mods/1915/?tab": 1915,
	"https://www.nexusmods.com/stardewvalley/mods/0":         0,
	"https://www.nexusmods.com/stardewvalley/mods/x":         0,
	"":       0,
	"://bad": 0,
}

func FuzzID(f *testing.F) {
	for raw := range idCases {
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if id := ID(raw); id < 0 {
			t.Fatalf("ID(%q) = %d", raw, id)
		}
	})
}

func TestID(t *testing.T) {
	t.Parallel()
	for raw, want := range idCases {
		if got := ID(raw); got != want {
			t.Errorf("ID(%q) = %d, want %d", raw, got, want)
		}
	}
}

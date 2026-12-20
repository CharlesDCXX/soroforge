package stellar

import (
	"strings"
	"testing"
)

func FuzzParseHashHex(f *testing.F) {
	f.Add("")
	f.Add("   ")
	f.Add("2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824")
	f.Add("  2CF24DBA5FB0A30E26E83B2AC5B9E29E1B161E5C1FA7425E73043362938B9824\n")
	f.Add("0x2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824")
	f.Add("abcd")
	f.Add(strings.Repeat("a", 63))
	f.Add(strings.Repeat("a", 66))
	f.Add("zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz")
	f.Add("\x00\xff\xfe")

	f.Fuzz(func(t *testing.T, input string) {
		h, err := ParseHashHex(input)
		if err == nil {
			if got := HashHex(h); got != strings.ToLower(strings.TrimSpace(input)) {
				t.Fatalf("round-trip mismatch for %q: got %q", input, got)
			}
		}
	})
}

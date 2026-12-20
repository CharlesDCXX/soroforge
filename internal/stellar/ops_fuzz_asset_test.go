package stellar

import "testing"

func FuzzParseAsset(f *testing.F) {
	const issuer = "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN"

	f.Add("")
	f.Add("   ")
	f.Add("native")
	f.Add("  native\n")
	f.Add("USDC:" + issuer)
	f.Add("LONGERASSET1:" + issuer)
	f.Add("TOOLONGASSET1:" + issuer)
	f.Add("USDC:INVALID")
	f.Add(":missingcode")
	f.Add("USDC:")
	f.Add("USDC:" + issuer + ":extra")
	f.Add("\x00:\xff")

	f.Fuzz(func(t *testing.T, input string) {
		_, _ = ParseAsset(input)
	})
}

package views

// ShortPIN is the answer to a 10-digit PIN typed into Cook's search or put in
// a /check/ path: never a Cook parcel. Cook's PINs have 14 digits; a 10-digit
// one read as Cook's "…0000" could be a Lake County owner's PIN landing on a
// stranger's Cook home. Lake is set when Lake is on and the PIN is a Lake
// home: its check (or, from the townships search, its township's page).
type ShortPIN struct {
	Lake *ShortPINLake
}

// ShortPINLake is the Lake home a 10-digit PIN names.
type ShortPINLake struct {
	URL, Label string
}

// notCookPIN says what a Cook PIN looks like, once, wherever a 10-digit PIN
// is turned away; cookIfCook says it beside a Lake match, for the Cook owner
// who typed only part of their PIN (a Lake owner's bill has 10 digits).
const (
	notCookPIN = "We check Cook County homes, whose PINs have 14 digits. Type all 14 from your tax bill."
	cookIfCook = "If your home is in Cook County, type all 14 digits of its PIN from your tax bill."
)

package strui

// Spacing (styles/units.css --s-*). Base 1rem; down halves, up doubles.
// The scale references itself, so one --s-n override re-scales all.
var (
	SzNormal   = Size{"--s-n", "1rem"}
	SzSmall    = Size{"--s-s", "calc(var(--s-n) / 2)"}
	SzXSmall   = Size{"--s-xs", "calc(var(--s-s) / 2)"}
	SzXXSmall  = Size{"--s-xxs", "calc(var(--s-xs) / 2)"}
	SzXXXSmall = Size{"--s-xxxs", "calc(var(--s-xxs) / 2)"}
	SzLarge    = Size{"--s-l", "calc(2 * var(--s-n))"}
	SzXLarge   = Size{"--s-xl", "calc(2 * var(--s-l))"}
	SzXXLarge  = Size{"--s-xxl", "calc(2 * var(--s-xl))"}
	SzXXXLarge = Size{"--s-xxxl", "calc(2 * var(--s-xxl))"}
)

// Type scale (styles/units.css --fs-*), in emission order.
var (
	FsNormal   = FontSize{"--fs-n", "12pt"}
	FsSmall    = FontSize{"--fs-s", "11pt"}
	FsXSmall   = FontSize{"--fs-xs", "10pt"}
	FsXXSmall  = FontSize{"--fs-xxs", "9pt"}
	FsXXXSmall = FontSize{"--fs-xxxs", "7pt"}
	FsLarge    = FontSize{"--fs-l", "13pt"}
	FsXLarge   = FontSize{"--fs-xl", "15pt"}
	FsXXLarge  = FontSize{"--fs-xxl", "17pt"}
	FsXXXLarge = FontSize{"--fs-xxxl", "22pt"}
)

// Weights (styles/units.css --fw-*).
var (
	FwNormal = FontWeight{"--fw-n", "450"}
	FwLight  = FontWeight{"--fw-l", "300"}
	FwBold   = FontWeight{"--fw-b", "600"}
)

// Durations (styles/units.css --du-*).
var (
	DuNormal = Duration{"--du-n", "1024ms"}
	DuFast   = Duration{"--du-f", "256ms"}
	DuSlow   = Duration{"--du-s", "2048ms"}
)

// Colors (styles/colors.css): Apple-HIG system colors + semantic
// surfaces, each with a light and dark value. Static colors set both
// to the same value, so every color follows the same path through the
// emitter — no special-casing.
var (
	ClWhite       = Color{"--c-white", "white", "white"}
	ClBlack       = Color{"--c-black", "black", "black"}
	ClTransparent = Color{"--c-transparent", "transparent", "transparent"}
	ClInherit     = Color{"--c-inherit", "inherit", "inherit"}

	ClRed    = Color{"--c-red", "rgb(233,21,45)", "rgb(255,97,101)"}
	ClOrange = Color{"--c-orange", "rgb(197,83,0)", "rgb(255,160,86)"}
	ClYellow = Color{"--c-yellow", "rgb(161,106,0)", "rgb(254,223,67)"}
	ClGreen  = Color{"--c-green", "rgb(0,137,50)", "rgb(74,217,104)"}
	ClMint   = Color{"--c-mint", "rgb(0,133,117)", "rgb(84,223,203)"}
	ClTeal   = Color{"--c-teal", "rgb(0,129,152)", "rgb(59,221,236)"}
	ClCyan   = Color{"--c-cyan", "rgb(0,126,174)", "rgb(109,217,255)"}
	ClBlue   = Color{"--c-blue", "rgb(30,110,244)", "rgb(92,184,255)"}
	ClIndigo = Color{"--c-indigo", "rgb(86,74,222)", "rgb(167,179,255)"}
	ClPurple = Color{"--c-purple", "rgb(176,47,194)", "rgb(234,141,255)"}
	ClPink   = Color{"--c-pink", "rgb(231,18,77)", "rgb(255,138,196)"}
	ClBrown  = Color{"--c-brown", "rgb(149,109,81)", "rgb(219,166,121)"}
	ClGray   = Color{"--c-gray", "rgb(142,142,142)", "rgb(142,142,142)"}

	ClBackground = Color{"--c-background", "white", "black"}
	ClForeground = Color{"--c-foreground", "rgb(28,28,28)", "rgb(242,242,242)"}
	ClHighlight  = Color{"--c-highlight", "rgb(242,242,242)", "rgb(28,28,28)"}
)

// Catalogs list every token in emission order, so Stylesheet output is
// deterministic and mirrors styles/units.css + styles/colors.css.
var (
	sizeTokens       = []Size{SzNormal, SzSmall, SzXSmall, SzXXSmall, SzXXXSmall, SzLarge, SzXLarge, SzXXLarge, SzXXXLarge}
	fontSizeTokens   = []FontSize{FsNormal, FsSmall, FsXSmall, FsXXSmall, FsXXXSmall, FsLarge, FsXLarge, FsXXLarge, FsXXXLarge}
	fontWeightTokens = []FontWeight{FwNormal, FwLight, FwBold}
	durationTokens   = []Duration{DuNormal, DuFast, DuSlow}
	colorTokens      = []Color{ClWhite, ClBlack, ClTransparent, ClInherit, ClRed, ClOrange, ClYellow, ClGreen, ClMint, ClTeal, ClCyan, ClBlue, ClIndigo, ClPurple, ClPink, ClBrown, ClGray, ClBackground, ClForeground, ClHighlight}
)

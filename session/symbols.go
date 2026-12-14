package session

import (
	"strconv"
	"strings"
)

// nvdaSymbols are the names NVDA speaks single characters by when it spells
// them (typed characters, moving by character, the review cursor's
// character): its English symbols.dic, every single-character symbol, as
// characterProcessing reads them at the spelling level (all). The braille
// patterns, named by their dots, are added by brailleSymbol.
var nvdaSymbols = map[string]string{
	"\x00": "blank", "\t": "tab", "\n": "line feed", "\f": "page break", "\r": "carriage return",
	" ": "space", " ": "space", "!": "bang", "！": "fullwidth exclamation mark", "\"": "quote",
	"#": "number", "$": "dollar", "£": "pound", "€": "euro", "¢": "cents", "¥": "yen", "₹": "rupee",
	"ƒ": "florin", "¤": "currency sign", "%": "percent", "‰": "per mille", "&": "and", "'": "tick",
	"(": "left paren", ")": "right paren", "*": "star", ",": "comma", "、": "ideographic comma",
	"،": "arabic comma", "-": "dash", ".": "dot", "．": "fullwidth full stop", "/": "slash",
	":": "colon", "：": "fullwidth colon", ";": "semi", "؛": "arabic semicolon", "；": "fullwidth semicolon",
	"?": "question", "؟": "arabic question mark", "？": "fullwidth question mark", "@": "at",
	"[": "left bracket", "]": "right bracket", "\\": "backslash", "^": "caret", "_": "line", "`": "graav",
	"{": "left brace", "}": "right brace", "|": "bar", "¦": "broken bar", "~": "tilda",
	"¡": "inverted exclamation point", "¿": "inverted question mark", "·": "middle dot",
	"‚": "single low quote", "„": "double low quote", "′": "prime", "″": "double prime", "‴": "triple prime",
	"‐": "hyphen", "•": "bullet", "…": "dot dot dot", "“": "left quote", "”": "right quote",
	"‘": "left tick", "’": "right tick", "–": "en dash", "—": "em dash", "­": "soft hyphen",
	"⁃": "hyphen bullet", "●": "circle", "○": "white circle", "¨": "diaeresis", "¯": "macron",
	"´": "acute", "¸": "cedilla", "‎": "left to right mark", "‏": "right to left mark",
	"¶": "paragraph marker", "■": "black square", "▪": "black square", "◾": "black square",
	"□": "white square", "◦": "white bullet", "⇨": "right white arrow", "➔": "right-pointing arrow",
	"➢": "right arrowhead", "❖": "black diamond minus white X", "♣": "black club", "♦": "black diamond",
	"◆": "black diamond", "§": "section", "°": "degrees", "«": "double left pointing angle bracket",
	"»": "double right pointing angle bracket", "µ": "micro",
	"⁰": "superscript 0", "¹": "superscript 1", "²": "superscript 2", "³": "superscript 3",
	"⁴": "superscript 4", "⁵": "superscript 5", "⁶": "superscript 6", "⁷": "superscript 7",
	"⁸": "superscript 8", "⁹": "superscript 9", "⁺": "superscript plus", "⁼": "superscript equals",
	"⁽": "superscript left paren", "⁾": "superscript right paren", "ⁿ": "superscript n",
	"₀": "subscript 0", "₁": "subscript 1", "₂": "subscript 2", "₃": "subscript 3", "₄": "subscript 4",
	"₅": "subscript 5", "₆": "subscript 6", "₇": "subscript 7", "₈": "subscript 8", "₉": "subscript 9",
	"₊": "subscript plus", "₋": "subscript minus", "₌": "subscript equals", "₍": "subscript left paren",
	"₎": "subscript right paren", "®": "registered", "™": "trademark", "©": "copyright", "℠": "ServiceMark",
	"←": "left arrow", "↑": "up arrow", "→": "right arrow", "↓": "down arrow", "✓": "check", "✔": "check",
	"🡺": "right arrow", "†": "dagger", "‡": "double dagger", "‣": "triangular bullet", "✗": "x-shaped bullet",
	"⊕": "circled plus", "⊖": "circled minus", "⇄": "right arrow over left arrow", "⇒": "double right arrow",
	"♩": "quarter note", "♪": "eighth note", "♫": "beamed eighth notes", "+": "plus", "−": "minus",
	"×": "times", "⋅": "times", "⨯": "times", "∕": "divided by", "⁄": "divided by", "÷": "divide by",
	"∓": "minus or plus", "±": "plus or Minus", "∖": "set minus", "⊍": "multiset multiplication",
	"𝒫": "power set of the set", "𝔓": "power set of the set", "℘": "power set of the set",
	"∁": "complement of the set", "∅": "empty set", "⊂": "subset of", "⊄": "not a subset of",
	"⊃": "superset of", "⊅": "not a superset of", "⊆": "subset of or equal to",
	"⊈": "neither a subset of nor equal to", "⊇": "superset of or equal to",
	"⊉": "neither a superset of nor equal to", "⊌": "multiset", "=": "equals",
	"≃": "asymptotically equal to", "≄": "not asymptotically equal to", "≅": "approximately equal to",
	"≆": "approximately but not actually equal to", "≈": "almost Equal to", "≌": "all equal to",
	"≍": "equivalent to", "≭": "not equivalent to", "≎": "geometrically equivalent to",
	"≑": "geometrically equal to", "≚": "equiangular to", "≬": "between", "≠": "not equal to",
	"≡": "identical to", "≣": "strictly identical to", "≢": "not identical to", "∼": "similar to",
	"≙": "estimates", "≟": "questioned equal to", "<": "less", ">": "greater",
	"≤": "less-than or equal to", "≦": "less-than or equal to", "≪": "much smaller than",
	"≥": "greater-than or equal to", "≧": "greater-than or equal to", "≫": "much bigger than",
	"≶": "less than or greater than", "≷": "greater than or less than", "≮": "not less than",
	"≯": "not greater than", "⁻": "superscript minus", "∘": "ring Operator", "∂": "partial derivative",
	"∇": "gradient of", "⃗": "vector between", "△": "triangle", "▭": "rectangle", "∟": "right angle",
	"∠": "angle", "∥": "parallel to", "∦": "not parallel to", "⊥": "perpendicular to", "⟂": "orthogonal to",
	"‖": "norm of vector", "̂": "hat", "∿": "sine wave", "∡": "measured Angle", "∢": "spherical Angle",
	"∀": "for all", "∃": "there exists", "∄": "there does not exist", "⇏": "does not imply",
	"⇐": "is implied by", "∈": "element of", "∉": "not an element of", "∊": "small element of",
	"∋": "contains as member", "∌": "does not contain as member", "∍": "small contains as member",
	"∎": "end of proof", "∏": "n-ary product", "∐": "n-ary coproduct", "∑": "n-ary summation",
	"√": "square root", "∛": "cube root", "∜": "fourth root", "∝": "proportional to", "∞": "infinity",
	"∧": "and", "∨": "or", "¬": "not", "∩": "intersection", "∪": "union", "∫": "integral",
	"∬": "double Integral", "∭": "triple Integral", "∮": "contour Integral", "∯": "surface Integral",
	"∰": "volume Integral", "∱": "clockwise Integral", "∲": "clockwise contour Integral",
	"∳": "anticlockwise Contour Integral", "∴": "therefore", "∵": "because", "∶": "ratio",
	"∷": "proportion", "∹": "excess", "∺": "geometric proportion", "≀": "wreath product",
	"≏": "difference between", "≐": "approaches the limit", "∙": "bullet Operator", "∣": "divides",
	"∤": "does not divide", "≔": "colon equals", "≕": "equals colon", "≺": "precedes", "≻": "succeeds",
	"⊀": "does not precede", "⊁": "does not succeed", "¼": "one quarter", "½": "one half",
	"¾": "three quarters", "⅐": "one seventh", "⅑": "one ninth", "⅒": "one tenth", "⅓": "one third",
	"⅔": "two thirds", "⅕": "one fifth", "⅖": "two fifths", "⅗": "three fifths", "⅘": "four fifths",
	"⅙": "one sixth", "⅚": "five sixths", "⅛": "one eighth", "⅜": "three eighths", "⅝": "five eighths",
	"⅞": "seven eighths", "𝔸": "algebraic numbers", "ℂ": "complex numbers",
	"ℑ": "imaginary part of complex number", "ℍ": "quaternions", "ℕ": "natural numbers",
	"𝕁": "nonnegative (whole) numbers", "ℚ": "rational numbers", "ℝ": "real numbers",
	"ℜ": "real part of complex number", "ℤ": "integers", "ℵ": "aleph number", "ℶ": "beth number",
	"⌘": "mac Command key", "⌥": "mac Option key", "⠀": "space",
}

// brailleSymbol is NVDA's name for a braille pattern (U+2801 to U+28FF):
// "braille" and its raised dots ("braille 1 2 4"), or "" for another
// character.
func brailleSymbol(r rune) string {
	if r <= 0x2800 || r > 0x28FF {
		return ""
	}
	dots := []string{"braille"}
	for d := 0; d < 8; d++ {
		if (r-0x2800)&(1<<d) != 0 {
			dots = append(dots, strconv.Itoa(d+1))
		}
	}
	return strings.Join(dots, " ")
}

// nvdaSymbolOrder are symbols.dic's symbols in its order (its complex
// symbols' entries, which come first, left out), as NVDA's symbol
// pronunciation dialog lists them: what nvdaSymbols names, its
// multi-character symbols, and last the braille patterns U+2801 to
// U+28FF, which brailleSymbol names.
var nvdaSymbolOrder = func() []string {
	order := []string{
		"\x00", "\t", "\n", "\f", "\r", " ", "\u00a0", "!", "！", "\"", "#", "$", "£", "€",
		"¢", "¥", "₹", "ƒ", "¤", "%", "‰", "&", "'", "(", ")", "*", ",", "、",
		"،", "-", ".", "．", "/", ":", "：", ";", "؛", "；", "?", "؟", "？", "@",
		"[", "]", "\\", "^", "_", "`", "{", "}", "|", "¦", "~", "¡", "¿", "·",
		"‚", "„", "′", "″", "‴", "‐", "•", "…", "...", "“", "”", "‘", "’", "–",
		"—", "\u00ad", "⁃", "●", "○", "¨", "¯", "´", "¸", "\u200e", "\u200f", "¶", "■", "▪",
		"◾", "□", "◦", "⇨", "➔", "➢", "❖", "♣", "♦", "◆", "§", "°", "«", "»",
		"µ", "⁰", "¹", "²", "³", "⁴", "⁵", "⁶", "⁷", "⁸", "⁹", "⁺", "⁼", "⁽",
		"⁾", "ⁿ", "₀", "₁", "₂", "₃", "₄", "₅", "₆", "₇", "₈", "₉", "₊", "₋",
		"₌", "₍", "₎", "®", "™", "©", "℠", "←", "↑", "→", "↓", "✓", "✔", "🡺",
		"†", "‡", "‣", "✗", "⊕", "⊖", "⇄", "⇒", "♩", "♪", "♫", "♬ ", "+", "−",
		"×", "⋅", "⨯", "∕", "⁄", "÷", "∓", "±", "∖", "⊍", "𝒫", "𝔓", "℘", "∁",
		"∅", "⊂", "⊄", "⊃", "⊅", "⊆", "⊈", "⊇", "⊉", "⊌", "=", "≃", "≄", "≅",
		"≆", "≈", "≌", "≍", "≭", "≎", "≑", "≚", "≬", "≠", "≡", "≣", "≢", "∼",
		"≙", "≟", "<", ">", "≤", "≦", "≪", "≥", "≧", "≫", "≶", "≷", "≮", "≯",
		"⁻", "∘", "∂", "∇", "⃗", "△", "▭", "∟", "∠", "∥", "∦", "⊥", "⟂", "‖",
		"̂", "∿", "∡", "∢", "∀", "∃", "∄", "⇏", "⇐", "∈", "∉", "∊", "∋", "∌",
		"∍", "∎", "∏", "∐", "∑", "√", "∛", "∜", "∝", "∞", "∧", "∨", "¬", "∩",
		"∪", "∫", "∬", "∭", "∮", "∯", "∰", "∱", "∲", "∳", "∴", "∵", "∶", "∷",
		"∹", "∺", "≀", "≏", "≐", "∙", "∣", "∤", "≔", "≕", "≺", "≻", "⊀", "⊁",
		"¼", "½", "¾", "⅐", "⅑", "⅒", "⅓", "⅔", "⅕", "⅖", "⅗", "⅘", "⅙", "⅚",
		"⅛", "⅜", "⅝", "⅞", "𝔸", "ℂ", "ℑ", "ℍ", "ℕ", "𝕁", "ℚ", "ℝ", "ℜ", "ℤ",
		"ℵ", "ℶ", "⌘", "⌥", "⠀",
	}
	for r := rune(0x2801); r <= 0x28FF; r++ {
		order = append(order, string(r))
	}
	return order
}()

// nvdaSymbolDisplayNames are the display names symbols.dic gives (its
// lines' "# " comments), the dialog's Symbol column; another symbol is
// shown as itself.
var nvdaSymbolDisplayNames = map[string]string{"\x00": "null", " ": "no-break space"}

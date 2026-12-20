package session

import (
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// nvdaSymbols are NVDA's English single-character symbol names
// (preset.NVDAEnglishSymbols).
var nvdaSymbols = preset.NVDAEnglishSymbols

// brailleSymbol is NVDA's name for a braille pattern
// (preset.NVDABrailleSymbol), "" for another character.
func brailleSymbol(r rune) string { return preset.NVDABrailleSymbol(r) }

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
		"†", "‡", "‣", "✗", "⊕", "⊖", "⇄", "⇒", "☭", "♩", "♪", "♫", "♬ ", "+", "−",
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

package preset

import (
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// NVDABrailleTable is one of the braille tables NVDA ships
// (brailleTables/__tables.py's addTable): its liblouis file, its display
// name (a message id, translated in NVDA's language), whether the Braille
// panel's "Output table" and "Input table" lists offer it, and the NVDA
// languages it is the automatic table for (outputForLangs, inputForLangs).
type NVDABrailleTable struct {
	File, Name          string
	noOutput, noInput   bool
	outputFor, inputFor []string
}

// NVDABrailleDefaultTable is the table for a language no table names
// (brailleTables.DEFAULT_TABLE): Unified English Braille Code grade 1.
const NVDABrailleDefaultTable = "en-ueb-g1.ctb"

// nvdaBrailleTables are the tables in addTable's order.
var nvdaBrailleTables = []NVDABrailleTable{
	{File: "afr-za-g1.ctb", Name: "Afrikaans grade 1", outputFor: []string{"af_ZA"}, inputFor: []string{"af_ZA"}},
	{File: "afr-za-g2.ctb", Name: "Afrikaans grade 2"},
	{File: "akk.utb", Name: "Akkadian (US) grade 1"},
	{File: "akk-borger.utb", Name: "Akkadian (Borger) grade 1"},
	{File: "ar-ar-comp8.utb", Name: "Arabic 8 dot computer braille"},
	{File: "ar-ar-g1.utb", Name: "Arabic grade 1", outputFor: []string{"ar"}, inputFor: []string{"ar"}},
	{File: "ar-ar-g2.ctb", Name: "Arabic grade 2"},
	{File: "as-in-g1.utb", Name: "Assamese grade 1", outputFor: []string{"as"}, inputFor: []string{"as"}},
	{File: "ba.utb", Name: "Bashkir grade 1", noInput: true},
	{File: "be-in-g1.utb", Name: "Bengali grade 1"},
	{File: "bel-comp.utb", Name: "Belarusian computer braille"},
	{File: "bel.utb", Name: "Belarusian literary braille"},
	{File: "bel-detailed.utb", Name: "Belarusian literary braille (detailed)"},
	{File: "bg.ctb", Name: "Bulgarian 8 dot computer braille", inputFor: []string{"bg"}},
	{File: "bg.utb", Name: "Bulgarian grade 1", outputFor: []string{"bg"}},
	{File: "ca-g1.ctb", Name: "Catalan grade 1", outputFor: []string{"ca"}, inputFor: []string{"ca"}},
	{File: "ckb-g1.ctb", Name: "Central Kurdish grade 1", outputFor: []string{"ckb"}, inputFor: []string{"ckb"}},
	{File: "cop-eg-comp8.utb", Name: "Coptic 8 dot computer braille", noInput: true},
	{File: "cop.utb", Name: "Coptic grade 1", noInput: true},
	{File: "cuneiform-transliterated.utb", Name: "Cuneiform (transliterated) grade 1"},
	{File: "cuneiform-transliterated-compact.utb", Name: "Cuneiform (transliterated, compact diacritics) grade 1"},
	{File: "cy-cy-g1.utb", Name: "Welsh grade 1"},
	{File: "cy-cy-g2.ctb", Name: "Welsh grade 2"},
	{File: "cs-comp8.utb", Name: "Czech 8 dot computer braille"},
	{File: "cs-g1.ctb", Name: "Czech grade 1", outputFor: []string{"cs"}, inputFor: []string{"cs"}},
	{File: "da-dk-g08.ctb", Name: "Danish 8 dot computer braille"},
	{File: "da-dk-g08_1993.ctb", Name: "Danish 8 dot computer braille (1993)"},
	{File: "da-dk-g16.ctb", Name: "Danish 6 dot grade 1", outputFor: []string{"da"}, inputFor: []string{"da"}},
	{File: "da-dk-g16_1993.ctb", Name: "Danish 6 dot grade 1 (1993)"},
	{File: "da-dk-g18.ctb", Name: "Danish 8 dot grade 1"},
	{File: "da-dk-g18_1993.ctb", Name: "Danish 8 dot grade 1 (1993)"},
	{File: "da-dk-g26.ctb", Name: "Danish 6 dot grade 2"},
	{File: "da-dk-g26_1993.ctb", Name: "Danish 6 dot grade 2 (1993)"},
	{File: "da-dk-g28.ctb", Name: "Danish 8 dot grade 2"},
	{File: "da-dk-g28_1993.ctb", Name: "Danish 8 dot grade 2 (1993)"},
	{File: "de-comp6.utb", Name: "German 6 dot computer braille"},
	{File: "de-de-comp8.ctb", Name: "German 8 dot computer braille"},
	{File: "de-g0.utb", Name: "German grade 0", noInput: true},
	{File: "de-g0-detailed.utb", Name: "German grade 0 (detailed)"},
	{File: "de-g1.ctb", Name: "German grade 1", noInput: true, outputFor: []string{"de"}},
	{File: "de-g1-detailed.ctb", Name: "German grade 1 (detailed)", inputFor: []string{"de"}},
	{File: "de-g2.ctb", Name: "German grade 2", noInput: true},
	{File: "de-g2-detailed.ctb", Name: "German grade 2 (detailed)", noInput: true},
	{File: "el.ctb", Name: "Greek (Greece)", outputFor: []string{"el"}, inputFor: []string{"el"}},
	{File: "en-gb-comp8.ctb", Name: "English (U.K.) 8 dot computer braille"},
	{File: "en-gb-g1.utb", Name: "English (U.K.) grade 1"},
	{File: "en-GB-g2.ctb", Name: "English (U.K.) grade 2"},
	{File: "en-g3.ctb", Name: "English grade 3", noInput: true},
	{File: "en-nabcc.utb", Name: "English North American Braille Computer Code"},
	{File: "en-nz-g1.utb", Name: "English (New Zealand) grade 1"},
	{File: "en-nz-g2.ctb", Name: "English (New Zealand) grade 2"},
	{File: "en-ueb-g1.ctb", Name: "Unified English Braille Code grade 1"},
	{File: "en-ueb-g2.ctb", Name: "Unified English Braille Code grade 2"},
	{File: "en-us-comp6.ctb", Name: "English (U.S.) 6 dot computer braille"},
	{File: "en-us-comp8-ext.utb", Name: "English (U.S.) 8 dot computer braille"},
	{File: "en-us-g1.ctb", Name: "English (U.S.) grade 1"},
	{File: "en-us-g2.ctb", Name: "English (U.S.) grade 2"},
	{File: "eo-g1.ctb", Name: "Esperanto grade 1"},
	{File: "Es-Es-G0.utb", Name: "Spanish 8 dot computer braille", outputFor: []string{"es", "gl"}, inputFor: []string{"es", "gl"}},
	{File: "es-g1.ctb", Name: "Spanish grade 1"},
	{File: "es-g2.ctb", Name: "Spanish grade 2"},
	{File: "es-no.utb", Name: "Spanish (Norway)"},
	{File: "et-6dot.utb", Name: "Estonian 6 dot", noInput: true},
	{File: "et-g0.utb", Name: "Estonian grade 0"},
	{File: "ethio-g1.ctb", Name: "Ethiopic grade 1", outputFor: []string{"am"}, inputFor: []string{"am"}},
	{File: "fa-ir-comp8.ctb", Name: "Persian 8 dot computer braille", inputFor: []string{"fa"}},
	{File: "fa-ir-g1.utb", Name: "Persian grade 1", outputFor: []string{"fa"}},
	{File: "fi.utb", Name: "Finnish 6 dot"},
	{File: "fi-fi-8dot.ctb", Name: "Finnish 8 dot computer braille", outputFor: []string{"fi"}, inputFor: []string{"fi"}},
	{File: "fil-g2.ctb", Name: "Filipino grade 2"},
	{File: "fr-bfu-comp6.utb", Name: "French (unified) 6 dot computer braille"},
	{File: "fr-bfu-comp8.utb", Name: "French (unified) 8 dot computer braille", outputFor: []string{"fr"}, inputFor: []string{"fr"}},
	{File: "fr-bfu-g2.ctb", Name: "French (unified) grade 2"},
	{File: "ga-g1.utb", Name: "Irish grade 1", outputFor: []string{"ga"}, inputFor: []string{"ga"}},
	{File: "ga-g2.ctb", Name: "Irish grade 2"},
	{File: "gu-in-g1.utb", Name: "Gujarati grade 1", outputFor: []string{"gu"}, inputFor: []string{"gu"}},
	{File: "grc-international-en.utb", Name: "Greek international braille (2-cell accented letters)"},
	{File: "grc-international-en-composed.utb", Name: "Greek international braille (single-cell accented letters)"},
	{File: "grc-international-es.utb", Name: "Spanish for Greek text"},
	{File: "hbo.utb", Name: "Hebrew (Biblical) IHBC"},
	{File: "hbo-cantillated.utb", Name: "Hebrew (Biblical) full cantillation"},
	{File: "hbo-slim.utb", Name: "Hebrew (Biblical) Slim"},
	{File: "he-IL.utb", Name: "Israeli grade 1"},
	{File: "he-IL-comp8.utb", Name: "Hebrew computer braille", outputFor: []string{"he"}, inputFor: []string{"he"}},
	{File: "hi-in-g1.utb", Name: "Hindi grade 1", outputFor: []string{"hi"}, inputFor: []string{"hi"}},
	{File: "hr-comp8.utb", Name: "Croatian 8 dot computer braille", outputFor: []string{"hr"}, inputFor: []string{"hr"}},
	{File: "hr-g1.ctb", Name: "Croatian grade 1"},
	{File: "ht-g1.utb", Name: "Haitian Creole Braille"},
	{File: "hu-hu-comp8.ctb", Name: "Hungarian 8 dot computer braille"},
	{File: "hu-hu-g1.ctb", Name: "Hungarian grade 1", outputFor: []string{"hu"}, inputFor: []string{"hu"}},
	{File: "hu-hu-g2.ctb", Name: "Hungarian grade 2"},
	{File: "is.ctb", Name: "Icelandic 8 dot computer braille", outputFor: []string{"is"}, inputFor: []string{"is"}},
	{File: "IPA.utb", Name: "International Phonetic Alphabet", noInput: true},
	{File: "it-it-comp6.utb", Name: "Italian 6 dot", outputFor: []string{"it"}, inputFor: []string{"it"}},
	{File: "it-it-comp8.utb", Name: "Italian 8 dot computer braille"},
	{File: "ja-kantenji.utb", Name: "Japanese (Kantenji) literary braille", noInput: true, outputFor: []string{"ja"}},
	{File: "ja-rokutenkanji.utb", Name: "Japanese (Rokuten Kanji) Braille"},
	{File: "ka-in-g1.utb", Name: "Kannada grade 1", outputFor: []string{"kn"}, inputFor: []string{"kn"}},
	{File: "ka.utb", Name: "Georgian literary braille"},
	{File: "kk.utb", Name: "Kazakh grade 1", noInput: true},
	{File: "km-g1.utb", Name: "Khmer grade 1", outputFor: []string{"km"}, inputFor: []string{"km"}},
	{File: "kmr.tbl", Name: "Northern Kurdish grade 0"},
	{File: "ko-2006-g1.ctb", Name: "Korean grade 1 (2006)"},
	{File: "ko-2006-g2.ctb", Name: "Korean grade 2 (2006)"},
	{File: "ko-g1.ctb", Name: "Korean grade 1", outputFor: []string{"ko"}, inputFor: []string{"ko"}},
	{File: "ko-g2.ctb", Name: "Korean grade 2"},
	{File: "ks-in-g1.utb", Name: "Kashmiri grade 1"},
	{File: "ky-g1.utb", Name: "Kyrgyz braille", outputFor: []string{"ky"}, inputFor: []string{"ky"}},
	{File: "lo-g1.utb", Name: "Lao Grade 1"},
	{File: "lg-ug-g1.utb", Name: "Luganda literary braille"},
	{File: "lt-8dot.utb", Name: "Lithuanian 8 dot"},
	{File: "lt-6dot.utb", Name: "Lithuanian 6 dot", outputFor: []string{"lt"}, inputFor: []string{"lt"}},
	{File: "Lv-Lv-g1.utb", Name: "Latvian grade 1"},
	{File: "mao-nz-g1.ctb", Name: "Māori Braille"},
	{File: "mk-g1.utb", Name: "Macedonian grade 1"},
	{File: "ml-in-g1.utb", Name: "Malayalam grade 1"},
	{File: "mn-in-g1.utb", Name: "Manipuri grade 1"},
	{File: "ms-my-g2.ctb", Name: "Malay grade 2"},
	{File: "mn-MN-g1.utb", Name: "Mongolian grade 1", outputFor: []string{"mn"}, inputFor: []string{"mn"}},
	{File: "mn-MN-g2.ctb", Name: "Mongolian grade 2"},
	{File: "mr-in-g1.utb", Name: "Marathi grade 1"},
	{File: "my-g1.utb", Name: "Burmese grade 1", outputFor: []string{"my"}, inputFor: []string{"my"}},
	{File: "my-g2.ctb", Name: "Burmese grade 2", noInput: true},
	{File: "nl-NL-g0.utb", Name: "Dutch 6 dot"},
	{File: "nl-comp8.utb", Name: "Dutch 8 dot", outputFor: []string{"nl"}, inputFor: []string{"nl"}},
	{File: "no-no-8dot.utb", Name: "Norwegian 8 dot computer braille"},
	{File: "No-No-g0.utb", Name: "Norwegian grade 0"},
	{File: "No-No-g1.ctb", Name: "Norwegian grade 1", outputFor: []string{"nb_NO"}, inputFor: []string{"nb_NO"}},
	{File: "No-No-g2.ctb", Name: "Norwegian grade 2"},
	{File: "No-No-g3.ctb", Name: "Norwegian grade 3"},
	{File: "np-in-g1.utb", Name: "Nepali grade 1", outputFor: []string{"ne"}, inputFor: []string{"ne"}},
	{File: "nso-za-g1.utb", Name: "Sepedi grade 1"},
	{File: "nso-za-g2.ctb", Name: "Sepedi grade 2"},
	{File: "ny-mw.utb", Name: "Chichewa (Malawi) literary braille"},
	{File: "or-in-g1.utb", Name: "Oriya grade 1"},
	{File: "ovd-6g0.utb", Name: "Elfdalian 6 dot"},
	{File: "ovd-8g0.utb", Name: "Elfdalian 8 dot"},
	{File: "pl-pl-comp8.ctb", Name: "Polish 8 dot computer braille", outputFor: []string{"pl"}, inputFor: []string{"pl"}},
	{File: "Pl-Pl-g1.utb", Name: "Polish literary braille"},
	{File: "pt-comp6.utb", Name: "Portuguese 6 dot computer braille"},
	{File: "pt-pt-comp8.ctb", Name: "Portuguese 8 dot computer braille"},
	{File: "Pt-Pt-g1.utb", Name: "Portuguese grade 1", outputFor: []string{"pt"}, inputFor: []string{"pt"}},
	{File: "Pt-Pt-g2.ctb", Name: "Portuguese grade 2"},
	{File: "pu-in-g1.utb", Name: "Punjabi grade 1"},
	{File: "ro-g0.utb", Name: "Romanian 6 dot", outputFor: []string{"ro"}, inputFor: []string{"ro"}},
	{File: "ro.ctb", Name: "Romanian"},
	{File: "ru-comp6.utb", Name: "Russian 6 dot computer braille"},
	{File: "ru-comp8.utb", Name: "Russian 8 dot computer braille"},
	{File: "ru-litbrl.ctb", Name: "Russian literary braille", outputFor: []string{"ru"}, inputFor: []string{"ru"}},
	{File: "ru-litbrl-detailed.utb", Name: "Russian literary braille (detailed)"},
	{File: "ru-ru-g1.ctb", Name: "Russian contracted braille", noInput: true},
	{File: "rw-rw-g1.utb", Name: "Kinyarwanda literary braille"},
	{File: "sa-in-g1.utb", Name: "Sanskrit grade 1"},
	{File: "sah.utb", Name: "Yakut grade 1", noInput: true},
	{File: "Se-Se.ctb", Name: "Swedish 8 dot computer braille"},
	{File: "sk-g1.ctb", Name: "Slovak grade 1", outputFor: []string{"sk"}, inputFor: []string{"sk"}},
	{File: "sl-si-comp8.ctb", Name: "Slovenian 8 dot computer braille"},
	{File: "sl-si-g1.utb", Name: "Slovenian grade 1", outputFor: []string{"sl"}, inputFor: []string{"sl"}},
	{File: "smi-6g0.utb", Name: "Sami 6 dot"},
	{File: "smi-8g0.utb", Name: "Sami 8 dot"},
	{File: "sot-za-g1.ctb", Name: "Sesotho grade 1"},
	{File: "sot-za-g2.ctb", Name: "Sesotho grade 2"},
	{File: "sr-g1.ctb", Name: "Serbian grade 1"},
	{File: "sr-Cyrl.ctb", Name: "Serbian Cyrillic grade 1"},
	{File: "sv-g0.utb", Name: "Swedish uncontracted braille", outputFor: []string{"sv"}},
	{File: "sv-6g0d.utb", Name: "Swedish uncontracted braille (detailed)"},
	{File: "sv-6g0p.utb", Name: "Swedish uncontracted braille (phonetics)"},
	{File: "sv-g1.ctb", Name: "Swedish partially contracted braille"},
	{File: "sv-6g1d.ctb", Name: "Swedish partially contracted braille (detailed)"},
	{File: "sv-g2.ctb", Name: "Swedish contracted braille"},
	{File: "sv-6g2d.ctb", Name: "Swedish contracted braille (detailed)"},
	{File: "sv-8g0n.utb", Name: "Swedish 8 dot uncontracted braille"},
	{File: "sv-8g0d.utb", Name: "Swedish 8 dot uncontracted braille (detailed)"},
	{File: "sv-8g1n.ctb", Name: "Swedish 8 dot partially contracted braille"},
	{File: "sv-8g1d.ctb", Name: "Swedish 8 dot partially contracted braille (detailed)"},
	{File: "sv-8g2n.ctb", Name: "Swedish 8 dot contracted braille"},
	{File: "sv-8g2d.ctb", Name: "Swedish 8 dot contracted braille (detailed)"},
	{File: "sw-ke-g1.utb", Name: "Swahili (Kenya) grade 1"},
	{File: "sw-ke-g1-2.ctb", Name: "Swahili (Kenya) grade 1.2"},
	{File: "sw-ke-g1-3.ctb", Name: "Swahili (Kenya) grade 1.3"},
	{File: "sw-ke-g1-4.ctb", Name: "Swahili (Kenya) grade 1.4"},
	{File: "sw-ke-g1-5.ctb", Name: "Swahili (Kenya) grade 1.5"},
	{File: "sw-ke-g2.ctb", Name: "Swahili (Kenya) Grade 2"},
	{File: "syc.utb", Name: "Syriac grade 1"},
	{File: "ta-ta-g1.ctb", Name: "Tamil grade 1", outputFor: []string{"ta"}, inputFor: []string{"ta"}},
	{File: "tt.utb", Name: "Tatar grade 1", noInput: true},
	{File: "te-in-g1.utb", Name: "Telugu grade 1"},
	{File: "th-comp8-backward.utb", Name: "Thai 8 dot computer braille", noOutput: true},
	{File: "th-g0.utb", Name: "Thai grade 0", noInput: true},
	{File: "th-g1.utb", Name: "Thai grade 1", noInput: true, outputFor: []string{"th"}},
	{File: "th-g2.ctb", Name: "Thai grade 2", noInput: true},
	{File: "tr.ctb", Name: "Turkish 8 dot computer braille"},
	{File: "tr-g1.ctb", Name: "Turkish grade 1", outputFor: []string{"tr"}, inputFor: []string{"tr"}},
	{File: "tr-g2.ctb", Name: "Turkish grade 2"},
	{File: "tsn-za-g1.ctb", Name: "Setswana grade 1"},
	{File: "tsn-za-g2.ctb", Name: "Setswana grade 2"},
	{File: "uga.utb", Name: "Ugaritic grade 1"},
	{File: "uk.utb", Name: "Ukrainian grade 1", outputFor: []string{"uk"}, inputFor: []string{"uk"}},
	{File: "uk-detailed.utb", Name: "Ukrainian literary braille (detailed)"},
	{File: "uk-eu.utb", Name: "Ukrainian braille with European letters"},
	{File: "uk-comp.utb", Name: "Ukrainian computer braille"},
	{File: "ur-pk-g1.utb", Name: "Urdu grade 1", outputFor: []string{"ur"}, inputFor: []string{"ur"}},
	{File: "ur-pk-g2.ctb", Name: "Urdu grade 2"},
	{File: "uz-g1.utb", Name: "Uzbek grade 1"},
	{File: "unicode-braille.utb", Name: "Unicode braille", noOutput: true},
	{File: "vi-vn-g0.utb", Name: "Vietnamese grade 0", inputFor: []string{"vi"}},
	{File: "ve-za-g1.utb", Name: "Tshivenda grade 1"},
	{File: "ve-za-g2.ctb", Name: "Tshivenda grade 2"},
	{File: "vi-vn-g1.ctb", Name: "Vietnamese grade 1", noInput: true, outputFor: []string{"vi"}},
	{File: "vi-vn-g2.ctb", Name: "Vietnamese grade 2", noInput: true},
	{File: "vi-saigon-g1.ctb", Name: "Southern Vietnamese grade 1", noInput: true},
	{File: "xh-za-g1.utb", Name: "Xhosa grade 1"},
	{File: "xh-za-g2.ctb", Name: "Xhosa grade 2"},
	{File: "yi.utb", Name: "Yiddish grade 1"},
	{File: "zhcn-cbs.ctb", Name: "Chinese common braille (simplified Chinese characters)", noInput: true, outputFor: []string{"zh_CN"}},
	{File: "zh-chn.ctb", Name: "Chinese (China, Mandarin) Current Braille System (no tones)"},
	{File: "zhcn-g1.ctb", Name: "Chinese (China, Mandarin) Current Braille System", outputFor: []string{"zh_HK"}, inputFor: []string{"zh_HK"}},
	{File: "zhcn-g2.ctb", Name: "Chinese (China, Mandarin) Double-phonic Braille System"},
	{File: "zh-hk.ctb", Name: "Chinese (Hong Kong, Cantonese)"},
	{File: "zh-tw.ctb", Name: "Chinese (Taiwan, Mandarin)", outputFor: []string{"zh_TW"}, inputFor: []string{"zh_TW"}},
	{File: "zu-za-g1.utb", Name: "Zulu grade 1"},
	{File: "zu-za-g2.ctb", Name: "Zulu grade 2"},
}

// NVDABrailleTables are the tables the Braille panel's "Output table"
// (output) or "Input table" list offers after its "Automatic" option, in
// its order (listTables: sorted by display name with strxfrm; here
// collated ignoring case, by NVDA's English names, so each keeps its place whatever
// NVDA's language).
func NVDABrailleTables(output bool) []NVDABrailleTable {
	var out []NVDABrailleTable
	for _, t := range nvdaBrailleTables {
		if (output && !t.noOutput) || (!output && !t.noInput) {
			out = append(out, t)
		}
	}
	// Locale collation, as strxfrm does: "Māori" sorts as a variant of "Maori".
	cl := collate.New(language.English, collate.IgnoreCase)
	slices.SortStableFunc(out, func(x, y NVDABrailleTable) int {
		return cl.CompareString(x.Name, y.Name)
	})
	return out
}

// NVDABrailleAutoTable is the table "Automatic" stands for, for output or
// input, with NVDA's language lang ("de", "pt_BR";
// getDefaultTableForCurLang): the table for the language, else for its
// root ("pt"), else NVDABrailleDefaultTable. Where two tables name a
// language, the later one has it (addTable overwrites).
func NVDABrailleAutoTable(lang string, output bool) NVDABrailleTable {
	lang = strings.ReplaceAll(lang, "-", "_")
	forLang := func(l string) (NVDABrailleTable, bool) {
		var found NVDABrailleTable
		ok := false
		for _, t := range nvdaBrailleTables {
			langs := t.inputFor
			if output {
				langs = t.outputFor
			}
			if slices.Contains(langs, l) {
				found, ok = t, true
			}
		}
		return found, ok
	}
	if t, ok := forLang(lang); ok {
		return t
	}
	root, _, _ := strings.Cut(lang, "_")
	if t, ok := forLang(root); ok {
		return t
	}
	for _, t := range nvdaBrailleTables {
		if t.File == NVDABrailleDefaultTable {
			return t
		}
	}
	panic("preset: no braille table " + NVDABrailleDefaultTable)
}

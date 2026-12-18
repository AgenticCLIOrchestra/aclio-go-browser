// Package wordseg is the word segmenters NVDA and Chromium use, ported to
// Go with their own data: ICU's word break iterator with its dictionary
// break engines (ICUWordBounds, what NVDA's ICU word segmentation strategy
// and Chromium's IA2 word boundaries both ask Windows' or Chrome's ICU for)
// and cppjieba, NVDA's Chinese word segmenter (JiebaWordEnds). The
// dictionaries are embedded (dict/README.md says where they come from),
// each read the first time text needs it.
package wordseg

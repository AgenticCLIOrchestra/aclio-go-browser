# Word segmentation dictionaries

The data `wordseg` segments words with, gzipped (`gzip -9 -n`) and read the first time it is needed.

ICU's break iterator dictionaries, from `icu4c/source/data/brkitr/dictionaries` of
[unicode-org/icu](https://github.com/unicode-org/icu) at tag `release-78.3` (the ICU that Node 24 has, which the tests'
expectations come from): `thaidict.txt`, `laodict.txt`, `khmerdict.txt`, `burmesedict.txt` and `cjdict.txt`, with what
ICU's `gendict` drops when it builds them dropped here too (the byte order mark, `#` comments, white space at a line's
ends, empty lines):

```sh
sed 's/^\xEF\xBB\xBF//' thaidict.txt | sed 's/#.*$//' | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' | grep -v '^$' | gzip -9 -n > thaidict.txt.gz
```

They are under ICU's licence, with the third-party terms it gives for cjdict, laodict and burmesedict, kept here as
[LICENSE-ICU](LICENSE-ICU) (ICU's `LICENSE` at that tag).

cppjieba's dictionaries, from `dict` of [yanyiwu/cppjieba](https://github.com/yanyiwu/cppjieba) at commit `b3602bef`
(the one NVDA's `include/cppjieba` submodule has; NVDA installs these three files): `jieba.dict.utf8` without its
part-of-speech column, which segmentation doesn't read (`awk '{print $1" "$2}'`), `hmm_model.utf8` as it is, and
`user.dict.utf8` as it is, not gzipped. They are under cppjieba's MIT licence, kept here as
[LICENSE-cppjieba](LICENSE-cppjieba).

They are data, kept apart from the code that reads them (`wordseg/*.go`).

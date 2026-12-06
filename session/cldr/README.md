# NVDA's English CLDR symbols

`cldr.dic` is NVDA's English `cldr.dic` ("Unicode Consortium data (including emoji)", the symbol dictionary NVDA
enables by default), byte for byte: `locale/en/cldr.dic` of
[nvaccess/nvda-cldr](https://github.com/nvaccess/nvda-cldr)'s `main-out` branch at commit `0ade4307` ("Generated from
171adae"), the commit NVDA's `include/nvda-cldr` submodule points at. nvda-cldr's `build.py` generates it from the
Unicode CLDR's English annotations (`common/annotations/en_001.xml` and `en.xml`, then `common/annotationsDerived`'s,
CLDR 49): each character or sequence's text-to-speech name, its colons removed, at level `none`.

It is Unicode CLDR data, not NVDA's text, under the Unicode License v3 ([LICENSE](LICENSE)), kept apart from the code
that reads it (`session/cldr.go`).

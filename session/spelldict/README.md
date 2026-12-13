# English (US) Hunspell dictionary

`en_US.dic` and `en_US.aff` are the Hunspell en_US dictionary derived from SCOWL (version 2020.12.07, size 60, with
the affix file's 2024 apostrophe fix), byte for byte: `en/en_US.dic` and `en/en_US.aff` of
[LibreOffice/dictionaries](https://github.com/LibreOffice/dictionaries) at commit `79195b01`. Chrome's own en-US
spell-check dictionary (its `.bdic`) is built from the same Hunspell en_US word list, but on Windows
Chrome uses the Windows spell checker by default (the `.bdic` is only its fallback for languages Windows
has none for). This list stands in for the Windows checker, which accepts and rejects some words differently.

The word list is under SCOWL's copyright and the affix file under Geoff Kuenning's Ispell BSD licence, as
`README_en_US.txt` in that repository states; it is kept here as [LICENSE](LICENSE). It is data, kept apart from the
code that reads it (`session/spellcheck.go`).

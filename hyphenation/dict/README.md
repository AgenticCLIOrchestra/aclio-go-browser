# Hyphenation dictionaries

The LibreOffice / Hyphen patterns `hyphenation` hyphenates words with, as they are in the `pyphen/dictionaries` folder of
the [Pyphen](https://github.com/Kozea/Pyphen) 0.18.1 wheel (`pyphen-0.18.1-py3-none-any.whl`, sha256
`0aa9051e15928cecadd4c632cea0258ba57215b2a197a39baa46abcdb0f47e84`), the Pyphen NVDA pins (`pyproject.toml`) and so
ships: `hyph_en_GB.dic` and `hyph_en_US.dic`, unchanged, read the first time they are needed.

They are under the BSD-style licences their READMEs give, kept here unchanged as
[README_hyph_en_GB.txt](README_hyph_en_GB.txt) and [README_hyph_en_US.txt](README_hyph_en_US.txt).

Pyphen's other dictionaries are not here: `hyphenation.Positions` resolves a locale to the dictionary Pyphen would use
among all of them, and gives no positions when that one is not here.

They are data, kept apart from the code that reads them (`hyphenation/*.go`).

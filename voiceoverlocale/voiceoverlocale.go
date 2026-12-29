// Package voiceoverlocale words the simulated VoiceOver in one of Chromium's
// locales, from Chromium's own files for it, which the caller hands over:
// its accessibility strings (ax_strings_<locale>.xtb, the role descriptions
// Chrome hands VoiceOver) and its image annotation strings
// (auto_image_annotation_strings_<locale>.xtb, an unlabeled image's prompt
// and role). This package holds none of those translations;
// github.com/agenticcliorchestra/aclio-go-browser-voiceover-locales
// (BSD-licensed, as Chromium) has every locale's files:
//
//	de, _ := voiceoverlocales.Get("de")
//	loc, err := voiceoverlocale.Load(
//		voiceoverlocale.Files{Code: de.Code, Strings: de.Strings, ImageStrings: de.ImageStrings},
//	)
//
// A nil *Locale is VoiceOver's English, which every function here takes as
// is.
package voiceoverlocale

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Files are one of Chromium's locales' files, as Chromium has them; a file
// the locale doesn't have is nil.
type Files struct {
	// Code is Chromium's code for the locale ("de", "pt-BR").
	Code         string
	Strings      []byte // ax_strings_<locale>.xtb
	ImageStrings []byte // auto_image_annotation_strings_<locale>.xtb
}

// Locale is Chrome's wording in a locale, loaded with Load.
type Locale struct {
	code string
	// messages are the translations by message id.
	messages map[string]string
}

// Load loads a locale from its files and any to fall back to, in order: a
// message is translated by the first that has it, and one none has stays
// English. The first is the locale itself, and must have its Strings.
func Load(files ...Files) (*Locale, error) {
	if len(files) == 0 {
		return nil, errors.New("voiceoverlocale: no files")
	}
	if files[0].Code == "" {
		return nil, errors.New("voiceoverlocale: the locale has no code")
	}
	if len(files[0].Strings) == 0 {
		return nil, fmt.Errorf("voiceoverlocale: %s has no ax_strings", files[0].Code)
	}
	l := &Locale{code: files[0].Code, messages: map[string]string{}}
	for _, f := range files {
		for _, x := range []struct {
			name string
			data []byte
		}{{"ax_strings", f.Strings}, {"auto_image_annotation_strings", f.ImageStrings}} {
			if len(x.data) == 0 {
				continue
			}
			messages, err := parseXTB(x.data)
			if err != nil {
				return nil, fmt.Errorf("voiceoverlocale: %s's %s: %w", f.Code, x.name, err)
			}
			for id, text := range messages {
				if _, ok := l.messages[id]; !ok {
					l.messages[id] = text
				}
			}
		}
	}
	return l, nil
}

// Code is the locale's code, "en" for nil (VoiceOver's English).
func Code(l *Locale) string {
	if l == nil {
		return "en"
	}
	return l.code
}

// Message is l's translation of the message with Chromium's id id, its
// placeholders as "{NAME}"; false when it has none, or l is nil.
func Message(l *Locale, id string) (string, bool) {
	if l == nil {
		return "", false
	}
	text, ok := l.messages[id]
	return text, ok
}

// parseXTB is the translations of an .xtb file by message id, a placeholder
// (<ph name="HEADING_LEVEL" />) as "{HEADING_LEVEL}".
func parseXTB(data []byte) (map[string]string, error) {
	out := map[string]string{}
	d := xml.NewDecoder(bytes.NewReader(data))
	id := ""
	var text strings.Builder
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			switch tok.Name.Local {
			case "translation":
				id = attr(tok, "id")
				text.Reset()
			case "ph":
				text.WriteString("{" + attr(tok, "name") + "}")
			}
		case xml.CharData:
			if id != "" {
				text.Write(tok)
			}
		case xml.EndElement:
			if tok.Name.Local == "translation" && id != "" {
				if text.Len() > 0 {
					out[id] = text.String()
				}
				id = ""
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no translations")
	}
	return out, nil
}

// attr is e's attribute name, "" for none.
func attr(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

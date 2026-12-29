package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

// testVoiceOverLocale is a made-up locale in Chromium's format, with code
// code: a few of the words Chrome hands VoiceOver, upper-cased.
func testVoiceOverLocale(t *testing.T, code string) *voiceoverlocale.Locale {
	t.Helper()
	l, err := voiceoverlocale.Load(voiceoverlocale.Files{Code: code,
		Strings: []byte(`<?xml version="1.0" ?>
<!DOCTYPE translationbundle>
<translationbundle lang="` + code + `">
<translation id="901834265349196618">EMAIL</translation>
<translation id="4160057747563657758">PHONE</translation>
<translation id="6281763101136022427">ADDRESS</translation>
<translation id="5516424706154626233">DATE</translation>
<translation id="3670698553867754311">WEEK</translation>
<translation id="6755330956360078551">TOOLTIP</translation>
<translation id="1821985195704844674">TREE GRID</translation>
<translation id="8053789581856978548">SEARCH FIELD</translation>
<translation id="5643186887447432888">BUTTON</translation>
<translation id="8461852803063341183">RADIO</translation>
<translation id="190587075670221089">DELETED</translation>
<translation id="1930711995431081526">STATUS</translation>
<translation id="2291999235780842123">CHECKBOX</translation>
<translation id="3040011195152428237">LINK</translation>
<translation id="10623998915015855">ON/OFF</translation>
<translation id="7740050170769002709">PAGE</translation>
<translation id="3557673793733683882">TITLE&#160;<ph name="HEADING_LEVEL" /></translation>
</translationbundle>`),
		ImageStrings: []byte(`<translationbundle lang="` + code + `">
<translation id="7745230546936012372">OPEN THE MENU</translation>
<translation id="3685101356851116974">MAC IMAGE</translation>
<translation id="7533959249147584474">WINDOWS IMAGE</translation>
</translationbundle>`)})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

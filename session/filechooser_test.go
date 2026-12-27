package session

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The file chooser: the names Windows reads from File name, read only as
// plain artifact names; NVDA's words for the Open dialog; its keys.
func TestFileChooser(t *testing.T) {
	t.Run("names", func(t *testing.T) {
		for _, c := range []struct {
			text     string
			multiple bool
			want     []string
		}{
			{"", false, nil},
			{"   ", true, nil},
			{"cv.txt", false, []string{"cv.txt"}},
			{"  cv.txt ", false, []string{"cv.txt"}},
			{`"cv.txt"`, false, []string{"cv.txt"}},
			{`"a.txt" "b.txt"`, true, []string{"a.txt", "b.txt"}},
			{`"a.txt""b.txt"`, true, []string{"a.txt", "b.txt"}},
			{`"a.txt" "b.txt"`, false, []string{`"a.txt" "b.txt"`}}, // one name to a single input: not found
			{`"a.txt" b.txt`, true, []string{`"a.txt" b.txt`}},
			{"my file.txt", true, []string{"my file.txt"}},
		} {
			if got := fileChooserNames(c.text, c.multiple); !reflect.DeepEqual(got, c.want) {
				t.Errorf("%q (multiple %v): %q, want %q", c.text, c.multiple, got, c.want)
			}
		}
	})

	t.Run("read through the artifacts root", func(t *testing.T) {
		dir := t.TempDir()
		art := filepath.Join(dir, "artifacts")
		if err := os.MkdirAll(filepath.Join(art, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(art, "cv.txt"), []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("no"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(dir, "secret.txt"), filepath.Join(art, "link.txt")); err != nil {
			t.Fatal(err)
		}
		f, err := readUpload(art, "cv.txt", newBudget())
		if err != nil || f.Name != "cv.txt" || string(f.Buffer) != "hello" {
			t.Errorf("cv.txt: %+v, %v", f, err)
		}
		for _, name := range []string{"missing.txt", "../secret.txt", "sub/cv.txt", "/etc/passwd", "sub", ".", "..", `C:\x.txt`, ""} {
			if _, err := readUpload(art, name, newBudget()); err != errFileNotFound {
				t.Errorf("%q: %v, want not found", name, err)
			}
		}
		// A link out of the artifacts directory is refused by the root.
		if _, err := readUpload(art, "link.txt", newBudget()); err == nil {
			t.Error("link.txt: read through a symlink out of the artifacts dir")
		}
		if _, err := readUpload(filepath.Join(dir, "none"), "cv.txt", newBudget()); err != errFileNotFound {
			t.Errorf("no artifacts dir: %v", err)
		}
	})

	t.Run("wording", func(t *testing.T) {
		said := func(jd *jsDialog, prev *preset.FocusedElement) []string {
			return preset.AnnounceNVDA(nil, nil, fileChooserElement(jd), prev)
		}
		jd := &jsDialog{kind: fileChooserKind, title: fileChooserTitle, focus: jsField}
		if got, want := said(jd, nil), []string{"Open", "dialog", "File name:", "combo box", "blank"}; !reflect.DeepEqual(got, want) {
			t.Errorf("opening: %q, want %q", got, want)
		}
		field := fileChooserElement(jd)
		if !preset.NVDAEditable(field) {
			t.Error("File name isn't editable to NVDA")
		}
		jd.focus = jsOK
		if got, want := said(jd, field), []string{"Open", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Open: %q, want %q", got, want)
		}
		jd.focus = jsCancel
		if got, want := said(jd, field), []string{"Cancel", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Cancel: %q, want %q", got, want)
		}
		jd.focus, jd.errorBox = jsMessageOK, "x.txt\nFile not found.\nCheck the file name and try again."
		if got, want := said(jd, nil), []string{"Open", "dialog", jd.errorBox, "OK", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("File not found: %q, want %q", got, want)
		}
		if got := dialogWhat(jd); got != "the Open dialog" {
			t.Errorf("dialogWhat: %q", got)
		}
		if got := fileChooserResult(&jsDialog{kind: fileChooserKind, multiple: true}); !strings.Contains(got, "double quotes") || !strings.Contains(got, `"Open"`) {
			t.Errorf("result for a multiple input: %q", got)
		}
	})

	t.Run("keys", func(t *testing.T) {
		art := t.TempDir()
		if err := os.WriteFile(filepath.Join(art, "cv.txt"), []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		newDialog := func() (*announcer, *jsDialog) {
			a := &announcer{nvda: nvdaOf(&Browser{})}
			jd := &jsDialog{kind: fileChooserKind, title: fileChooserTitle, focus: jsField, dir: art}
			a.nvda.jsDialog = jd
			sayJSDialogControl(a, jd)
			a.said = nil
			return a, jd
		}
		key := func(a *announcer, jd *jsDialog, k string) (string, bool, bool, []string) {
			a.said = nil
			msg, accept, closes := jsDialogKeyLocked(a, jd, parseKey(k), 0)
			return msg, accept, closes, preset.NVDASaid(a.said)
		}

		// Tab and Shift+Tab go round File name, Open and Cancel.
		a, jd := newDialog()
		for _, step := range []struct {
			key  string
			want []string
		}{
			{"Tab", []string{"Open", "button"}},
			{"Tab", []string{"Cancel", "button"}},
			{"Tab", []string{"File name:", "combo box", "blank"}},
			{"Shift+Tab", []string{"Cancel", "button"}},
			{"Shift+Tab", []string{"Open", "button"}},
		} {
			if _, _, closes, said := key(a, jd, step.key); closes || !reflect.DeepEqual(said, step.want) {
				t.Errorf("%s: said %q, closes %v, want %q", step.key, said, closes, step.want)
			}
		}
		// Open with File name empty does nothing.
		if msg, _, closes, said := key(a, jd, "Enter"); closes || len(said) != 0 || !strings.Contains(msg, "empty") {
			t.Errorf("Open, empty: %q, said %q, closes %v", msg, said, closes)
		}
		// Typing is echoed, and edits File name.
		a, jd = newDialog()
		var said []string
		for _, k := range []string{"n", "o", "Backspace", "o"} {
			_, _, _, s := key(a, jd, k)
			said = append(said, s...)
		}
		if want := []string{"n", "o", "o", "o"}; string(jd.text) != "no" || !reflect.DeepEqual(said, want) {
			t.Errorf("typing: %q, said %q, want %q", string(jd.text), said, want)
		}
		// A missing name: the message box; Tab stays; Enter closes it, back
		// in File name with its text selected.
		msg, _, closes, said := key(a, jd, "Enter")
		if want := []string{"Open", "dialog", "no File not found. Check the file name and try again.", "OK", "button"}; closes || !reflect.DeepEqual(said, want) || !strings.Contains(msg, "File not found") {
			t.Errorf("missing name: %q, said %q, want %q", msg, said, want)
		}
		if _, _, closes, said := key(a, jd, "Tab"); closes || len(said) != 0 || jd.focus != jsMessageOK {
			t.Errorf("Tab in the message box: said %q", said)
		}
		if _, _, closes, said := key(a, jd, "NVDA+t"); closes || !reflect.DeepEqual(said, []string{"Open"}) {
			t.Errorf("NVDA+T in the message box: said %q", said)
		}
		if _, _, closes, said := key(a, jd, "Escape"); closes || !reflect.DeepEqual(said, []string{"Open", "dialog", "File name:", "combo box", "selected no"}) || jd.focus != jsField {
			t.Errorf("closing the message box: said %q, closes %v", said, closes)
		}
		// An artifact's name: Open closes it, with the file read.
		jd.text = []rune("cv.txt")
		jsSelectAll(jd, false)
		if msg, accept, closes, _ := key(a, jd, "Enter"); !accept || !closes || len(jd.files) != 1 || string(jd.files[0].Buffer) != "hello" || !strings.Contains(msg, `"cv.txt"`) {
			t.Errorf("Open on cv.txt: %q, accept %v, closes %v, files %+v", msg, accept, closes, jd.files)
		}
		// Escape, and Space on Cancel, close it choosing nothing; Space on
		// Open picks.
		a, jd = newDialog()
		if _, accept, closes, _ := key(a, jd, "Escape"); accept || !closes {
			t.Errorf("Escape: accept %v, closes %v", accept, closes)
		}
		a, jd = newDialog()
		jd.focus = jsCancel
		if _, accept, closes, _ := key(a, jd, "Space"); accept || !closes {
			t.Errorf("Space on Cancel: accept %v, closes %v", accept, closes)
		}
		a, jd = newDialog()
		jd.text, jd.focus = []rune("cv.txt"), jsOK
		if _, accept, closes, _ := key(a, jd, "Space"); !accept || !closes {
			t.Errorf("Space on Open: accept %v, closes %v", accept, closes)
		}
		// NVDA+T says the title.
		a, jd = newDialog()
		if _, _, _, said := key(a, jd, "NVDA+t"); !reflect.DeepEqual(said, []string{"Open"}) {
			t.Errorf("NVDA+T: said %q", said)
		}
	})

	t.Run("VoiceOver", func(t *testing.T) {
		art := t.TempDir()
		if err := os.WriteFile(filepath.Join(art, "cv.txt"), []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		// Opening, as openFileChooser does: AppKit's open sheet, "sheet" with
		// no title (Chrome sets none), then File name in VoiceOver's focus
		// wording.
		a := &announcer{nvda: nvdaOf(&Browser{}), hintsOff: true}
		jd := &jsDialog{kind: fileChooserKind, title: fileChooserTitle, focus: jsField, dir: art}
		a.nvda.jsDialog = jd
		sayJSDialogControl(a, jd)
		nvdaOpened := preset.NVDASaid(a.said)
		sayJSDialogVO(a, jd)
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, nvdaOpened) {
			t.Errorf("VoiceOver changed NVDA's speech: %q, want %q", got, nvdaOpened)
		}
		vo := func(f func()) []string {
			a.said = nil
			f()
			return preset.VoiceOverSaid(a.said)
		}
		opened := []string{"sheet", "File name:", "list box pop-up", "combo box"}
		if got := preset.VoiceOverSaid(a.said); !reflect.DeepEqual(got, opened) {
			t.Errorf("opening: VoiceOver %q, want %q", got, opened)
		}
		k := func(s string) func() {
			return func() { jsDialogKeyLocked(a, jd, parseKey(s), 0) }
		}
		voKey := func(s string) func() {
			return func() { jsDialogVOKey(a, jd, parseKey(s)) }
		}
		// Tab and Shift+Tab: each control in VoiceOver's words.
		if got := vo(k("Tab")); len(got) < 2 || !reflect.DeepEqual(got[:2], []string{"Open", "button"}) {
			t.Errorf("Tab: VoiceOver %q", got)
		}
		if got := vo(k("Tab")); len(got) < 2 || !reflect.DeepEqual(got[:2], []string{"Cancel", "button"}) {
			t.Errorf("Tab to Cancel: VoiceOver %q", got)
		}
		if got := vo(k("Shift+Tab")); len(got) < 2 || !reflect.DeepEqual(got[:2], []string{"Open", "button"}) {
			t.Errorf("Shift+Tab: VoiceOver %q", got)
		}
		// VO+ArrowLeft goes to File name, focus following; VO+ArrowLeft again
		// is the sheet's start: it has no title to stop on.
		if got := vo(voKey("VO+ArrowLeft")); len(got) == 0 || got[0] != "File name:" || jd.focus != jsField {
			t.Errorf("VO+ArrowLeft: VoiceOver %q, focus %v", got, jd.focus)
		}
		if got := vo(voKey("VO+ArrowLeft")); !reflect.DeepEqual(got, []string{voSoundBoundary}) {
			t.Errorf("VO+ArrowLeft past File name: VoiceOver %q", got)
		}
		// Typing is echoed.
		var typed []string
		for _, c := range []string{"n", "o"} {
			typed = append(typed, vo(k(c))...)
		}
		if !reflect.DeepEqual(typed, []string{"n", "o"}) {
			t.Errorf("typing: VoiceOver %q", typed)
		}
		// A missing name: the message box as the sheet with its text; VO+Space
		// on its OK closes it, back in File name.
		if got, want := vo(k("Enter")), []string{"sheet", "no File not found. Check the file name and try again.", "OK", "button"}; len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) {
			t.Errorf("missing name: VoiceOver %q, want it to start %q", got, want)
		}
		if items := jsVOItems(jd); len(items) != 2 || !items[0].isText || items[1].control != jsMessageOK {
			t.Errorf("the message box's items: %+v", items)
		}
		if got := vo(voKey("VO+Space")); len(got) < 2 || !reflect.DeepEqual(got[:2], []string{"sheet", "File name:"}) || jd.focus != jsField || jd.errorBox != "" {
			t.Errorf("VO+Space on OK: VoiceOver %q, focus %v", got, jd.focus)
		}
		// The walk: File name, Open, Cancel, in AppKit's button names.
		if items := jsVOItems(jd); len(items) != 3 || items[0].control != jsField || items[1].control != jsOK || items[2].control != jsCancel {
			t.Errorf("the sheet's items: %+v", items)
		}
		// VO+Space on Open picks the file; on Cancel closes it.
		jd.text = []rune("cv.txt")
		jd.voCursor = 1 // Open
		if msg, accept, closes := jsDialogVOKey(a, jd, parseKey("VO+Space")); !accept || !closes || len(jd.files) != 1 || !strings.Contains(msg, `"cv.txt"`) {
			t.Errorf("VO+Space on Open: %q, accept %v, closes %v", msg, accept, closes)
		}
		jd.voCursor = 2 // Cancel
		if msg, accept, closes := jsDialogVOKey(a, jd, parseKey("VO+Space")); accept || !closes || !strings.Contains(msg, "no file was chosen") {
			t.Errorf("VO+Space on Cancel: %q, accept %v, closes %v", msg, accept, closes)
		}
	})

	// Command+Shift+G (Meta+Shift+g), the Mac way to type a path: AppKit's
	// "Go to the folder:" field, which VoiceOver says as a sheet; Return goes
	// to the name, back in File name, and Return again uploads it. NVDA says
	// nothing of the field; Escape gives File name back as it was.
	t.Run("Go to the folder", func(t *testing.T) {
		art := t.TempDir()
		if err := os.WriteFile(filepath.Join(art, "cv.txt"), []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		a := &announcer{nvda: nvdaOf(&Browser{}), hintsOff: true}
		jd := &jsDialog{kind: fileChooserKind, title: fileChooserTitle, focus: jsField, dir: art}
		a.nvda.jsDialog = jd
		sayJSDialogControl(a, jd)
		sayJSDialogVO(a, jd)
		key := func(k string) (string, bool, bool, []string, []string) {
			a.said = nil
			msg, accept, closes := jsDialogKeyLocked(a, jd, parseKey(k), 0)
			return msg, accept, closes, preset.NVDASaid(a.said), preset.VoiceOverSaid(a.said)
		}
		msg, _, closes, nvda, vo := key("Meta+Shift+g")
		if want := []string{"sheet", "Go to the folder:", "edit text"}; closes || len(nvda) != 0 || len(vo) < 2 || !reflect.DeepEqual(vo[:2], want[:2]) || !jd.goTo || !strings.Contains(msg, "Go to the folder:") {
			t.Errorf("Meta+Shift+g: %q, NVDA %q, VoiceOver %q, want VoiceOver to start %q", msg, nvda, vo, want[:2])
		}
		if items := jsVOItems(jd); len(items) != 1 || items[0].control != jsField {
			t.Errorf("the Go to field's items: %+v", items)
		}
		for _, c := range []string{"c", "v", ".", "t", "x", "t"} {
			if _, _, _, _, vo := key(c); len(vo) == 0 {
				t.Errorf("typing %q in the Go to field: no VoiceOver echo", c)
			}
		}
		// Select all: VoiceOver says it, NVDA nothing.
		if _, _, _, nvda, vo := key("Meta+a"); len(nvda) != 0 || len(vo) == 0 {
			t.Errorf("Meta+a in the Go to field: NVDA %q, VoiceOver %q", nvda, vo)
		}
		msg, accept, closes, nvda, vo := key("Enter")
		if accept || closes || jd.goTo || jd.focus != jsField || string(jd.text) != "cv.txt" || len(nvda) != 0 || len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"File name:", "cv.txt"}) || !strings.Contains(msg, "Return again") {
			t.Errorf("Return in the Go to field: %q, NVDA %q, VoiceOver %q, text %q", msg, nvda, vo, string(jd.text))
		}
		if _, accept, closes, _, _ := key("Enter"); !accept || !closes || len(jd.files) != 1 || string(jd.files[0].Buffer) != "hello" {
			t.Errorf("Return again: accept %v, closes %v, files %+v", accept, closes, jd.files)
		}

		// Escape closes the field, File name and focus as they were.
		jd.files, jd.text, jd.focus = nil, []rune("keep"), jsOK
		key("Meta+Shift+g")
		key("x")
		if _, accept, closes, nvda, vo := key("Escape"); accept || closes || jd.goTo || jd.focus != jsOK || string(jd.text) != "keep" || len(nvda) != 0 || len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Open", "button"}) {
			t.Errorf("Escape in the Go to field: closes %v, focus %v, text %q, NVDA %q, VoiceOver %q", closes, jd.focus, string(jd.text), nvda, vo)
		}
		// NVDA's own Windows keys are untouched: Meta+Shift+g isn't one, and
		// Command+Shift+G isn't Meta.
		if !isGoToKey(parseKey("Command+Shift+G")) || !isGoToKey(parseKey("Cmd+Shift+g")) || isGoToKey(parseKey("Control+Shift+g")) || !isGoToKey(parseKey("Meta+Shift+G")) {
			t.Error("isGoToKey: wrong keys")
		}
	})
}

func newBudget() *int64 { b := int64(maxUpload); return &b }

// TestReadUploadTotalBudget checks that a pick stays under maxUpload in total:
// two 30 MB files exceed it, and so does a single file of exactly maxUpload.
func TestReadUploadTotalBudget(t *testing.T) {
	art := t.TempDir()
	for _, n := range []string{"a.bin", "b.bin"} {
		f, err := os.Create(filepath.Join(art, n))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Truncate(30 << 20); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	b := newBudget()
	if _, err := readUpload(art, "a.bin", b); err != nil {
		t.Fatalf("first 30 MB file: %v", err)
	}
	if _, err := readUpload(art, "b.bin", b); err == nil || err == errFileNotFound {
		t.Errorf("second 30 MB file should exceed the total, got %v", err)
	}
	f, err := os.Create(filepath.Join(art, "exact.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxUpload); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err := readUpload(art, "exact.bin", newBudget()); err == nil || err == errFileNotFound {
		t.Errorf("a single file of exactly maxUpload should be refused, got %v", err)
	}
}

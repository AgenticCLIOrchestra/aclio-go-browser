package session

import "fmt"

// VoiceOver Recognition's image recognition menu (VO-Shift-R), new in
// macOS 27. AFB (afb.org/watchos-macos-features-27): "Additional options
// are available by pressing VO-Shift-R. That will bring up an image
// recognition menu… A list of options, including Image Description and
// Screen Description", usable "from anywhere on your Mac"; AppleVis's
// macOS overview adds asking about an image. Image Description is
// VO-Shift-L's description (Apple's VoiceOver Recognition category,
// vocbaf20181f): real VoiceOver describes the image's pixels with Apple
// Intelligence (on-device, less detailed, with On-Device Mode on), which
// the simulation stands in for with the image's accessible name. Screen
// Description and Ask About Image need a vision model the simulation
// lacks: they say nothing, and the result says what VoiceOver would do.
// Apple prints neither the menu's title nor what it says as it opens: the
// words are low confidence (voWords). Like the Actions menu, VoiceOver
// says the menu's name and the selected item; ArrowUp / ArrowDown move,
// Return or Space runs the item, Escape or Fn-Tab closes, and keys go to
// it, not the page or NVDA.

// voRecognitionItems are the menu's items in order, as voWords keys.
var voRecognitionItems = []string{"imageDescription", "screenDescription", "askAboutImage"}

// voDescribeImageKey is VO-Shift-L, which Image Description runs.
const voDescribeImageKey = "VO+Shift+L"

// voOpenRecognition opens the image recognition menu (VO-Shift-R), saying
// its name and its first item.
func voOpenRecognition(a *announcer) (bool, *string, error) {
	var items []voItem
	for _, w := range voRecognitionItems {
		items = append(items, voItem{node: -1, text: voWords[w], name: voWords[w]})
	}
	name := voWords["imageRecognitionMenu"]
	url := ""
	if a.page != nil {
		url = a.page.URL()
	}
	m := &voMenu{recognition: true, url: url, lists: []voList{{name: name, items: items}}}
	a.vo.menu = m
	voFilter(m)
	voSayMenu(a, m, name, voSelected(m))
	msg := fmt.Sprintf("VoiceOver opened its image recognition menu (%s: %s, %s, %s; macOS 27, its words low confidence): ArrowUp / ArrowDown move through it, typing filters it, Return or Space runs the selected item, Escape closes. Keys go to it, not the page or NVDA.",
		voCount(m), voWords["imageDescription"], voWords["screenDescription"], voWords["askAboutImage"])
	return true, &msg, nil
}

// voRunRecognition runs the image recognition menu m's selected item
// (Return or Space), m closed, and reports it as what (m's name).
func voRunRecognition(a *announcer, m *voMenu, what string) (string, error) {
	switch voRecognitionItems[m.shown[m.sel]] {
	case "imageDescription":
		msg, err := voRunCommand(a, voCommand{key: voDescribeImageKey, category: "Interaction", desc: "Describe an image or photo"})
		if err != nil || msg == nil {
			return "", err
		}
		return fmt.Sprintf("%s closed and VoiceOver ran %s, as %s does: %s", what, voWords["imageDescription"], voDescribeImageKey, *msg), nil
	case "screenDescription":
		return what + " closed. " + voWords["screenDescription"] + " isn't simulated, and nothing was said: real VoiceOver (macOS 27) describes what the whole screen shows, from its pixels, with Apple Intelligence (on-device and less detailed with On-Device Mode on), which needs a vision model the simulation doesn't have. It doesn't read the accessibility tree for this, so what users hear depends on how the page looks.", nil
	default:
		return what + " closed. " + voWords["askAboutImage"] + " isn't simulated, and nothing was said: real VoiceOver (macOS 27) lets the user type a question about the image under the VoiceOver cursor and answers it from the image's pixels with Apple Intelligence, not from its alt text, which needs a vision model the simulation doesn't have.", nil
	}
}

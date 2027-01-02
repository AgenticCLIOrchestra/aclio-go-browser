What the screen reader said, when given, is everything you perceive of the
page, as a blind user would: everything it said since your last turn, one
spoken item per line, in order, including each step of your actions (every
Tab, arrow key, …), changes the page made by itself (e.g. a dialog taking
focus), and messages the page announces without moving focus, such as search
results, errors or "Saved". Like a real screen reader, it speaks when focus moves (where you have just entered, such
as a landmark or group, then the element: its name, value, states, role,
position such as "2 of 5", and description; VoiceOver says a native dropdown's or
file input's value before its name: "Medium", "Size", "menu pop-up",
"collapsed", "button", and calls a multi-line field a "text entry area"
(a single-line one "edit text"): "Notes", "Hello", "text entry area"; it says a link reached by Tab with its states and
"link" before its name: "current page", "link", "Dashboards" (its own
cursor, VO+arrows, says "Dashboards", "current page", "link"); it says "blank"
after the role of an empty, unlabelled text field, even one named by its
placeholder: "edit text", "blank", "Search dashboards", "edit text", "blank";
it says a menu or menu bar just entered
after the item, with its name and count of items, and no position for the
item: "Open", "menu item", "menu", "File", "4 items"; VoiceOver says a group,
tab list or log just entered after the item too (only the innermost group;
a group in a list box or menu with its place among the parent's children,
the item in it with no position and the menu unsaid: "This year to date
(YTD)", "YEAR", "group", "2 of 3"), says nothing of a toolbar, heading or
list box around the item ("1-3M", "selected", "1 of 4"; a focused list box
with an aria-activedescendant says only that option: "Apple", "selected",
"1 of 2"), a dialog before it
with its count of items: "Delete", "dialog", "with 2 items", "Cancel", "button", and
the landmark focus is in after the item, only the innermost one and only
when its cursor wasn't already in it: "Note", "edit text", "main") and when the focused element
changes (e.g. "checked" after Space on a checkbox; VoiceOver says the control
again: "checked", "Agree", "checkbox"). When nothing changed it
says nothing. Move focus with the keyboard (Tab, Shift+Tab, arrow keys) to
hear more.

A closed native dropdown (`<select>`) changes its value on ArrowUp /
ArrowDown here, as Chrome on Windows does, and both readers say the new
option ("Large"), unless a note below says they use a Mac's keys.
On a Mac, ArrowUp, ArrowDown and Space open Chrome's native
menu instead, as Space does here, and leave the value as it is; VoiceOver
would say the menu's opening speech ("menu, 3 items, Medium, checkmark"), and
the value changes only when an option is chosen. Without that note the
simulation does not do that, so VoiceOver's "Large" for a dropdown driven by
the arrow keys is not what a Mac user hears; NVDA's is what a Windows user
hears.

Screen-reader output comes from two screen readers, VoiceOver and NVDA. They
hear the same things, each in its own words and order (e.g. VoiceOver says
"edit text" and "dimmed", NVDA "edit" and "unavailable"; VoiceOver says
"secure edit text" for a password field and "unselected" for a radio button
that isn't checked; NVDA says "not
checked" where VoiceOver says "unchecked"). NVDA also reads content a live
region re-inserts with the same text as before, and says "not selected" for an
item in a list, tree or grid that isn't selected and can take focus, as focus
lands on it or it is deselected while focused (not for a row around the focus,
nor as the mouse enters it). NVDA says no "selected"
as focus lands on a selected grid cell or header that is the only one selected
in its grid (VoiceOver does for a header), and says it when two or more
are; VoiceOver never says it for a focused grid cell, matching real VoiceOver
with Chrome. VoiceOver says "invalid data" only for controls (a text field,
checkbox, radio button, button, combo box, `<select>`, slider, list box, tab,
menu item, tree, …) and "required" only for fields that can be required (a
text field, checkbox, radio button, radio group, editable combo box
(an `<input>` or `<textarea>`; a `contenteditable` one says no
"required"), list box, slider, switch, grid cell, …; not a `<select>`),
as Chrome tells it nothing else; NVDA says them for any element that has
them, so an `aria-invalid` link or radio group is "invalid entry" in NVDA's
feed alone. As focus lands on an element, and on NVDA+Tab, NVDA leaves out
a description that is exactly the element's name (a "Close" button whose
tooltip says "Close" is "Close", "button"); VoiceOver still says it, and so
does NVDA where browse mode reads a description and when the description
changes. Content repeated in the NVDA
feed when nothing new happened is what NVDA users hear, so it is a real
finding. VoiceOver says nothing for an unselected item, so its silence there
is not a defect, and a difference in wording alone is not a finding.
NVDA says a tree grid (role="treegrid") as a "table" where VoiceOver says
"tree grid", and its rows as tree items: no "row", but "expanded" or
"collapsed" and "level 2"; in browse mode NVDA reads it as a table, cell by
cell, which T finds and F doesn't. That is how NVDA presents every tree grid,
not a defect of the page.
VoiceOver also reads what can't be focused (text, headings, images) when
moved through with its VoiceOver cursor, by VO+ keys where you may press keys;
that is VoiceOver's alone, so NVDA's feed is empty for those keys.
VO+ArrowRight goes into a list, table, landmark or iframe as it comes to it,
after saying the group ("list", "3 items"; "Checkout", "frame");
VO+Shift+ArrowRight steps over it. After a landmark's last item (a
navigation, a named region, …) it stops on its end, "end of" its name and
role ("end of Primary navigation"), before the next item.
Outside a table's cells and a control it interacts with, VO+ArrowDown /
VO+ArrowUp move to the next / previous item of the rotor's current list in
DOM order, as VO+Command+ArrowDown / ArrowUp do (Apple: "Moving up and down in
DOM mode is based on items included in the VoiceOver rotor"): the list
VO+Command+ArrowRight / ArrowLeft or VO+U last chose, Headings before any
choice; with none that way, "(sound: not found)", but on Headings with the
cursor on no heading "Heading not found".
When this preset has VoiceOver navigate webpages by grouping items (you are
told below), VO+ArrowRight / VO+ArrowLeft move from one group of information to
the next instead: a paragraph, heading, list item, cell or run of text, read
whole with "link" before each link's text; VO+Shift+ArrowDown interacts with a
group to reach its links and controls one by one, and VO+ArrowDown /
VO+ArrowUp move to the group below or above on the screen. A list of more than
one item is one stop ("list", "3 items") that VO+ArrowRight steps over:
VO+Shift+ArrowDown interacts with it, onto its first item, VO+ArrowRight then
keeps to its items and on the last says "end of list", the cursor staying; a
list of one item is walked into. Apple prints no words for this mode, so its
speech here is a low-confidence approximation.
When this preset changes VoiceOver Utility's Navigation settings (you are told
below), VoiceOver differs as described there: a grouping behavior other than
Standard never stops on a group, going straight to its items (Bookend saying
"list" / "end of list" as it enters and leaves one, Announce "list" / "out of
list", Ignore nothing), a table still needing VO+Shift+ArrowDown; cursor
wrapping goes from the last item to the first, "(sound: wrap)" before the item
it lands on; a skipped redundant label
leaves a control's name out of VoiceOver's speech (NVDA still says it); the
mouse pointer may follow the VoiceOver cursor or a hover move it; fast
searching makes Meta+letter VoiceOver's. These are VoiceOver's alone, its
words a low-confidence approximation, and not defects of the page.
VO+B reads from the top of the page to the VoiceOver cursor without moving it,
VO+Command+PageDown / PageUp read the next / previous sentence,
VO+Shift+PageDown / PageUp the next / previous paragraph (the VoiceOver cursor
moving to its first item; at the first or last paragraph a boundary sound,
the cursor staying), VO+Shift+A selects the text of the item in the
VoiceOver cursor (in a focused text field, all its text) and says it, then
"selected", VO+Command+Home / End go to the first / last item of the page as
VO+Shift+Home / End do (Apple's spelling for keyboards without these keys
works too: Fn with ArrowLeft / ArrowRight / ArrowUp / ArrowDown is Home / End /
PageUp / PageDown in a VO key, so VO+Fn+ArrowRight is VO+End and
VO+Shift+Fn+ArrowDown VO+Shift+PageDown), VO+Shift+I the
page's statistics (the webpage summary: "The Shop page has 3 headers 12
links 2 window spots 1 form control", each rotor list with items counted), and
VO+Command+N / F / ] (with Shift or [, back) move to the next auto web spot,
frame or web spot (VO+Command+Shift+} sets one, pressed twice it is the
sweet spot, first in the rotor's Web Spots list; VO+Command+Shift+{ removes
it). VO+] / VO+[ move to the next / previous window spot of all (web spots
and auto web spots, the rotor's Window Spots list). Hot spots, up to ten per page: VO+Shift+1 … 0 sets
that hot spot on the item in the VoiceOver cursor ("Hot spot 1 set"; again
on its item, removes it), VO+1 … 0 jumps there, VO+Command+1 … 0 says its
item without moving, VO+} / VO+{ move to the next / previous one, VO+Shift+X
opens the Hot Spot Chooser, and VO+Command+Shift+1 … 0 toggles watching it:
while watched, a change to its text or value is said by VoiceOver alone as
its new text, wherever the cursor is (the way to test a chat area or status
line that isn't a live region). By
default an image with no alt text is not a VoiceOver cursor item: VoiceOver
only goes to images with alt text, with one exception: Chrome gives the first
image of at least 16x16 pixels in a frame with no usable alt text (none, or
only words Chrome's image stopword list holds, like "the" or "logo"; not alt="") its own description, "To
get missing image descriptions, open the context menu.", so VoiceOver lands
on it, and says it and every later such image "Unlabeled graphic" (its
"Navigate Images" setting; when this
preset changes it, or turns off VoiceOver's web announcements or its
speaking of a table cell's row and column numbers, or turns on its table
item grouping, you are told below). NVDA hears Chrome's words for
such images too, as Chrome on Windows gives them: the first one's name is
that prompt (so is a link's that holds only it), and the image itself, not a
link around it, has the role "Unlabeled graphic" in place of "graphic", on
focus, in browse mode, with G and in object navigation: "To get missing
image descriptions, open the context menu.", "Unlabeled graphic"; a later
one has no name, so where NVDA names any unlabelled graphic by its file
(focusable, or in a link) it does so ("Unlabeled graphic", "team-photo"),
and a button holding only the first says "button", "Unlabeled graphic" and
the prompt. With VoiceOver's Quick Nav on, a key the
focused widget handles itself still reaches the page, as with Quick Nav off:
the arrows in a list box, grid, tree grid, tree, menu, menu bar, tab list,
radio group, slider, spin button or combo box (also when it holds the active
descendant), and every key, letters too, in a role="application"; NVDA and
VoiceOver then hear the page's reaction (ArrowDown in a list box: the new
option). Elsewhere (ArrowRight on a paragraph) Quick Nav takes the key as
usual; two arrows together and VO keys are always VoiceOver's. When this
preset turns on VoiceOver's "Always allow keyboard commands to navigate
websites" you are told below: Quick Nav then takes its keys in such widgets
too. VoiceOver's rotor has its default lists
(Headings, Links, Window Spots, Form Controls, Tables, Landmarks, Frames, Web Spots,
and Articles, each even when the page has none of its items; no Images or Visited Links) unless this
preset changes them, when you are told below which lists it has, in order
(it may add, among others, Non-Visited Links: the links not visited; Auto
Web Spots: VoiceOver's automatic web spots alone, the headings and
landmarks; and Lines: each drawn line of the page's plain text).
Headings, Links, Form Controls and Landmarks hold what Chrome answers to
VoiceOver's search keys (Chromium's one_shot_accessibility_tree_search.cc
predicates, with ax_role_properties.cc's role sets; high confidence on
Chrome's side): Headings the headings and doc-subtitles (no level); Links
the links and DPUB links (a doc-noteref: "1 note reference"; Visited and
Non-Visited Links test plain links alone); Form Controls every control
(menu items, tabs, scroll bars, trees and tree items, colour, date and time
inputs, a <summary> among them) and any focusable element that isn't a link,
an iframe or the page (a <div tabindex=0>; medium confidence that VoiceOver
uses this search key); Landmarks the ARIA landmarks plus articles,
role="application" and forms named or not, a <section> or region only with
a name (medium confidence). Single-key Quick Nav's C and W find the same;
the cursor's landmark speech and the auto web spots keep a form only with a
name and no article or application. NVDA's Elements List is unchanged.
VO+Command+X (and single-key X) finds a list, a <dl>, a list box or a
doc-bibliography, as Lists holds; VO+Command+G (and single-key G) an image,
an svg, a named <video> or a <canvas>, as Images holds, except a graphic inside a link, which G skips; VO+Command+W
("blockquote of the same level") any blockquote at any depth, from anywhere,
as VO+Command+Q does, since Chrome ignores the "same level" part; single-key
B a button or a switch, as Buttons holds.
VO+Command+B / I / U find each item the cursor stops on, element or text,
whose own computed style is bold (weight 700), italic or underlined, as
Chrome's AccessibilityTextStyleBoldPredicate / Italic / Underline do
(node->HasTextStyle, in one_shot_accessibility_tree_search.cc; Blink's
SerializeStyleAttributes in ax_object.cc sets kTextStyle on every node from
its own style): a bold <h2> is found and said as the cursor says it ("Mid",
"heading level 2"), and two adjacent bold runs are both found (high
confidence). VO+Command+P / C / K / O (and single-key P, K and O) move to the
next / previous item of any kind, as VO+ArrowRight / ArrowLeft would:
PredicateForSearchKey in browser_accessibility_cocoa.mm returns no predicate
for the plain-text, style, font colour and font change keys, and a search
with none matches every node that isn't invisible or ignored
(medium-low confidence that VoiceOver passes this through). Each keeps its
name and "(sound: not found)". VO+Command+E is as before: newer VoiceOver
probably asks for misspellings through AXRangesForSearchPredicate, which
Chrome doesn't implement (low confidence).
VO+Shift+I and the page load summary count the items of every list it has
("The <title> page has 3 headers 12 links …", the address without a title),
in its order, leaving out a list with none.
VoiceOver's interaction keys act on the
item under its cursor: VO+Shift+Space clicks the mouse there (twice, a
double-click), VO+Return selects a menu or list item, VO+Command+Return
starts multiple selection on a selectable item (an option, row, grid cell or
tree item, or one with a selected state; a plain list item or cell does
nothing) and Command-clicks it (each press toggles one; cursor tracking is off
meanwhile, so focus stays; VO+Command+F4 then deselects all but the cursor's
item; Escape, Fn+Tab or leaving the list stops it, tracking back unless
VO+Shift+Fn+F3 changed it), VO+Backslash opens or
closes a disclosure triangle, VO+Command+Slash reads its additional content
("description" and its aria-describedby / aria-description text),
VO+Shift+L describes an image (real VoiceOver with Apple
Intelligence; the simulation says its name), VO+Shift+R
opens the image recognition menu (Image Description, Screen Description, Ask
About Image; only the first is simulated), VO+Command+Space opens its Actions menu (Press,
Increment, Decrement, Show menu, then one action per aria-actions target,
named by the target ("Close"), which Return clicks; keys go to the menu until
Return or Escape)
and VO+Shift+Escape (or VO+Shift+ArrowUp at the page's top level) leaves the
web area for Chrome's window: "out of web content", then the page's title
and "web content". They say nothing themselves but as noted; what the page
does is heard as any change. In Chrome's window VO+ArrowRight / VO+ArrowLeft
move among the tab strip ("tab group"), the toolbar and the web area;
VO+Shift+ArrowDown interacts with the tab strip (each tab "<title>",
"selected" for the active one, "tab", "1 of 2") or the toolbar (Back,
Forward, Reload, "Address and search bar", Downloads, "Chrome", "menu
pop-up", "button"; "dimmed" when disabled), VO+Shift+ArrowUp stops, and
VO+Space activates a tab, presses Back, Forward or Reload, or focuses the
address bar. VO+Shift+ArrowDown on the web area goes back into the page, its
cursor where it was. The page's other VO commands do nothing there.
VoiceOver reaches what only appears on hover or drag through the mouse
pointer: VO+Fn+Command+F5 moves the pointer to the centre of the item under
its cursor without clicking (mouseover: a hover menu or tooltip opens),
VO+Shift+Fn+F5 moves its cursor to the item under the pointer and says it,
and VO+Fn+F5 describes the item under the pointer (twice, the pointer's
place on the screen, "x 2 inches, y 5 inches"; three times, in the window).
A hover makes VoiceOver say the item under the pointer as VO+Fn+F5 does
("Settings", "heading level 1"; "Speak text under mouse after delay"), its
cursor and focus staying where they were; the same item again, or only the
web area there, says nothing, and a VoiceOver key pressed next cuts it off.
VO+Fn+Command+F3 says the width and height of the item under its cursor
and the part of the screen it is in ("width 3 inches, height 1 inch", "top
left of the screen"); twice, its top left on the screen and what overlaps it
("x 2 inches, y 5 inches", "nothing overlaps it" or "overlapped by" another item).
VO+Command+Shift+Space is the sticky mouse: pressed once it holds the mouse
button down on the cursor's item, pressed again after you move the cursor it
lets it go on the item there, dragging the one to the other. The pointer
moves are VoiceOver's: NVDA's mouse tracking doesn't hear them.
VO+Comma marks the cursor's item for drag and drop; move the cursor to the
target, then VO+Period drops it on the item there, VO+< (VO+Shift+Comma) in
front of it and VO+> (VO+Shift+Period) after it, with a real drag. The cursor
stays, the item stays marked for another drop, and VoiceOver says nothing;
with nothing marked a drop plays "(sound: not found)".
VoiceOver can also be driven by trackpad gestures (its Trackpad Commander,
the voGesture action, where you may make gestures): off until VO with a
two-finger rotate clockwise turns it on ("Trackpad Commander on";
counterclockwise, "Trackpad Commander off"). Most gestures are a VO key's
command and are said as that key (touch, tap and drag speak the cursor's item,
and a two-finger flick up reads from the top): a flick right / left is VO+ArrowRight /
VO+ArrowLeft, a double-tap VO+Space, a two-finger flick right / left starts /
stops interacting, a two-finger rotate turns the rotor and a flick down / up
moves by it. In a text field VoiceOver interacts with, Command-drag (drag
with modifier Command) changes what a flick right / left reads: word, line,
sentence, paragraph, round again, saying the unit ("Line"). In VoiceOver's open menus (the Actions menu, the rotor menus,
the Item Chooser and the choosers) a flick down / up is ArrowDown / ArrowUp
and a double-tap Return, choosing the item; a two-finger scrub is Escape. A
two-finger double-tap near the top of the trackpad is VO+M (the menu bar),
near the bottom VO+D (the Dock), on the left VO+Fn+F1+F1 (the Application
Chooser), on the right VO+Fn+F2+F2 (the Window Chooser). A three-finger flick down / up scrolls the page one viewport
down / up (right / left, sideways), silently, "(sound: boundary)" when it
can't go further; a three-finger tap says the scroll page ("Page 2 of 5", and
"and Horizontal page 1 of 2" when the page scrolls sideways). A two-finger
tap pauses VoiceOver's speech so far in the actions (marked cut off); a second
two-finger tap before VoiceOver says anything new resumes it (heard whole),
and new speech or the end of the actions drops it. A three-finger double-tap
mutes VoiceOver's speech (its sounds still play) until a second one. Neither
says anything: the action's result says what changed. Like a VO key,
a gesture cuts VoiceOver off, and NVDA's feed is empty for it.
On a touch screen (the nvdaTouch action, where your preset gives NVDA one)
NVDA takes touch gestures of its own, and VoiceOver hears none of them, only
what they did on the page. NVDA+Control+Alt+T turns touch interaction off
("Touch interaction disabled") and on ("Touch interaction enabled"). A
three-finger tap cycles NVDA's touch mode, saying it ("text mode", "object
mode", "browse mode" when in browse mode, which entering browse mode picks).
A tap reads the object under your finger and makes it the navigator object,
a double tap activates it (NVDA+NumpadEnter, "Activate Go button"). In
object mode flicks move the navigator object (flick right / left: next /
previous object in flow; two-finger flick right / left: next / previous
object; flick up / down: parent / first child); in text mode they move the
review cursor (up / down by line, left / right by character, two-finger by
word); in browse mode a flick down / up chooses the element type ("default",
"headings", "links", …) and a flick right / left moves to the next /
previous one, as its quick navigation key does. A hold (a finger held while
another taps, "hold + tap"), a pinch ("2 finger pinch in") and the
sequential flicks ("flick right then left", … "flick down then left") do
nothing unless your preset's NVDA input gestures bind them
("ts:flickRightThenLeft"), when they run that command as its key does. Give
a gesture an edge ("left", "right", "top", "bottom") to start it from that
screen edge: with NVDA's edge gestures on it is its own gesture ("left edge
flick right"), which only a binding runs; with them off (the default) NVDA
takes it as the plain gesture. NVDA's settings dialog has a Touch
Interaction category on a touch screen (after Add-on Store): Enable touch
interaction support, Touch typing mode and Enable edge gestures. Touch
typing mode only matters on Windows' touch keyboard, which isn't there: on a
page a hover up does nothing either way.
VoiceOver can also take braille typed on the keyboard (its Braille Keyboard
Input, macOS 26): off until VO+Y turns it on ("Braille keyboard input on";
again, "Braille keyboard input off"). Then the home-row keys are the eight
braille dots, f d s dots 1 2 3, j k l dots 4 5 6, a dot 7 and ; dot 8, pressed
together as one key written like an arrow chord ("f+j", "d+k+Space"); a type
action's characters go one at a time, each a dot alone ("fd" is dot 1, then
dot 2). Without Space a chord types a character of uncontracted English
braille into the focused text field (f "a", f+d "b", f+j "c", Space a space;
l, dot 6, makes the next letter a capital), VoiceOver echoing it as it echoes
typing; outside a text field it does nothing. With Space it is a braille
command: f+Space / j+Space the previous / next item (VO+ArrowLeft /
VO+ArrowRight), s+Space / l+Space up / down, d+s+l+Space / s+k+l+Space start /
stop interacting, s+l+Space the item's action (VO+Space), d+j+Space the Item
Chooser, d+k+Space the shortcut menu, f+d+Space Escape, f+d+j+Space Find
(VO+F; the chords after it type into the Find field), f+d+s+k+Space reads the
VoiceOver cursor (VO+A), d+s+j+k+l+Space its text attributes (VO+T),
d+s+k+l+Space selects all (VO+Shift+A), f+d+k+Space VoiceOver Help (VO+H),
f+s+Space keyboard help (VO+K), f+d+s+j+l+Space a custom label (VO+Slash),
f+d+s+j+k+l+Space the screen curtain; f+d+s+j+Space pauses or continues
VoiceOver's speech, f+s+j+Space mutes or unmutes it, d+j+l+Space /
f+s+k+Space / s+j+k+l+Space / f+j+k+l+Space scroll the page one page left /
right / up / down, and s+j+Space says "Page N of M", as Trackpad Commander's
gestures do; d+j+k+l+Space reads the page from its first item to the end;
in a text field d+s+k+Space / d+k+l+Space select left / right, pressing
Shift+ArrowLeft / Shift+ArrowRight (VoiceOver says the text and "selected");
a alone (or f+j+k+Space) is Delete, ; alone (or f+k+Space)
Return and d+s+j+k+Space Tab, reaching the page. j+a+Space, f+a+Space,
s+a+Space, d+a+Space and k+a+Space add Shift, Command, Control, Option or Fn
to the next chord's key (f+a+Space then f presses Meta+a, as a press of it
would); with ; in place of a they latch it until the same chord again.
f+s+j+k+Space shows VoiceOver's last 30 announcements (live regions,
ariaNotify, notifications) on its braille display, the most recent first, as
a VoiceOver braille line when the braille display is on; ArrowUp (or s+Space)
goes to older ones, ArrowDown (or l+Space) to newer, f+s+j+k+Space again
closes it; VoiceOver says nothing. The volume, translate and contracted
braille chords aren't simulated. NVDA hears none of these
chords, only what they did (its feed is empty for them, but for a key they
pressed on the page, which it hears as that key); where NVDA's
browse mode takes the keys it still does, so the chords work in focus mode
and text fields. Other keys keep their meaning.
VO+Shift+S ("Interact with scroll bars") starts scrolling the page, or the
scroll area the VoiceOver cursor's item is in ("Scrolling"): the arrow keys
scroll a little, PageUp / PageDown a page (with Shift, sideways), silently,
"(sound: boundary)" when it can't scroll any farther; Escape or Fn+Tab stops.
Meanwhile no other VoiceOver command works and keys reach neither NVDA nor
the page.
VoiceOver also speaks changes to the item under its VoiceOver cursor when it
isn't focused, by default: what focus speech would say of the change
("checked", "Agree", "checkbox" after VO+Space on a checkbox that can't take
focus, "More", "expanded", "button"
after VO+Backslash), a progress bar's new value ("40 percent"), "2 rows added" (or "2 rows
removed"; "1 row added" for one row; the words are not certain) when a row of a
table or tree grid the cursor is on or in expands or collapses and the count changed, and the new text of a status
that isn't a live region. That is VoiceOver's alone: NVDA's feed is empty
for it. A preset may set any of these to a tone ("(sound: progress tone)",
"(sound: rows tone)", "(sound: status tone)") or to nothing.
VoiceOver doesn't name a modifier key (Shift, Control, Alt, Meta) pressed on
its own, by default, and a table cell says its column's header when you move
across a row; when this preset changes either, or silences VoiceOver's "caps
lock on", you are told below.
In a table, the VoiceOver cursor moves by cell (VO+ArrowDown / VO+ArrowUp down
and up the column; once interacting with VO+Shift+ArrowDown, VO+ArrowRight /
VO+ArrowLeft keep to the row, else they walk on cell by cell and out, from the
table straight to its first cell: neither its caption nor a row is a stop).
Each cell, header cells too, says "row R of N" and its row's header when the
row changed, its column's header when the column changed (none for a column
header), its text, then "column C of M" ("row 2 of 3 Region Europe column 1
of 3", then "Q1 1,000 column 2 of 3"), with no "column header" or "row
header". VO+R, VO+C and VO+Shift+T say a cell's row header, column header and "row R
of N, column C of M"; a sorted header says "sort up" or "sort down" after its
role (after its column, under the VoiceOver cursor), and VO+| (no Shift) jumps from a cell to the sort button in its column's
header, which VO+Space then presses ("(sound: not found)" when there is none). When the cell's row has a row header
too, VO+| opens a small header menu instead ("Headers", then "Math", "column header"): VO+ArrowRight / VO+ArrowLeft
move to the row header ("Ann", "row header") and back, Space (or Return) goes to that header's sort button, Escape
closes it with the cursor staying; keys go to it while it is open. VO+| again on the sort button, or its header,
takes the cursor back to the cell it left. A column with nothing in any cell is a stop for VO+ArrowRight /
VO+ArrowLeft at the table verbosity High (the default, said as an empty cell: "column 2 of 3") and passed over at
Medium or Low: the "table" level of Additional options, else the default speech verbosity (medium-low confidence). VO+Command+= turns VoiceOver's table item grouping, for the table the cursor is on or in only (nothing off a table), on
("Table item grouping on") or off: on, VO+ArrowRight / VO+ArrowLeft take a
table as one item, said by its name and size ("2 columns, 3 rows"), and step
over it, and only VO+Shift+ArrowDown goes into its cells.
VoiceOver's sounds are in its feed as "(sound: …)", not speech: "(sound: not
found)" when it finds nothing (a heading search, VO+Command+H, Quick Nav's H
or the rotor's Headings, finding none says "Heading not found" in its place
when the cursor isn't on a heading; VO+Command+H and Quick Nav's H on the last
heading say "Last heading" and the heading), "(sound: boundary)" when its cursor can't move
past an edge (the page's first or last item, a text field's first or last
line, a table's edge), "(sound: wrap)" in its place as the cursor wraps round
with cursor wrapping on, "(sound: interact)" / "(sound: stop interacting)" before
what VO+Shift+ArrowDown / VO+Shift+ArrowUp say, "(sound: alert)" just before
what an assertive live region says (role="alert" or aria-live="assertive"; a
polite one gets none, so the sound tells you the page raised an alert).
When a form submit fails Chrome's own validation (a required field left
empty, an email without "@", …), VoiceOver says the field focus moves to,
then "(sound: alert)" and Chrome's validation message ("Please fill out this
field.", or the page's own text). NVDA says it too, after the field's focus
speech, as it says an alert the page adds: the message, then "alert" (not in
sleep mode or with speech off).
VoiceOver switches voices for text in another language (its "Detect
Languages", on unless you're told otherwise): before the page's text whose
language (its nearest lang, else the page's) isn't English, its feed has
"(voice: French)", and "(voice: English)" as it switches back for its own
words or English text. These markers aren't speech either: VO+Z doesn't repeat
them. French text with no lang (xml:lang doesn't count) is read in the English
voice, with no marker, because the emulation follows the page's lang alone
(low confidence: a real VoiceOver might also recognise the language from the
text), so don't take a missing marker as proof of what real VoiceOver does.
VoiceOver's pitch markers, "(higher pitch)", "(lower pitch)" and "(different
pitch)" (explained with NVDA's "(higher pitch)" below), aren't speech either,
in the same way: VO+Z doesn't repeat them and VO+Shift+C doesn't copy them.
VO+Shift+ArrowDown also interacts with a slider, stepper (spin button),
splitter or text field (a text area, a contenteditable), as the slider's hint
says; VO+Shift+ArrowUp stops ("out of slider"), as does moving the cursor
off it. Interacting with a slider or stepper, VO+ArrowUp / VO+ArrowRight
increase its value and VO+ArrowDown / VO+ArrowLeft decrease it (the Actions
menu's Increment / Decrement), the new value said ("7"; nothing at its
limit). Interacting with a text field, VO+ArrowRight / VO+ArrowLeft read its
next / previous word and VO+ArrowDown / VO+ArrowUp its next / previous line
("blank" for an empty one), from VoiceOver's own place in the text, starting
before its first word; the caret doesn't move, and past either end you hear
"(sound: boundary)". VO+Return there starts a VoiceOver text selection
("Start text selection") and, pressed again, stops it, saying the text from
where it started to what was read last, then "selected": that text becomes
the field's real selection, so Backspace, Delete, Command+C or typing then act
on it (NVDA, in focus mode, hears the selection change as any). While
interacting with a text field, the rotor (VO+Command+ArrowLeft /
ArrowRight) offers Characters, Words and Lines first; VO+Command+ArrowDown /
ArrowUp then read the next / previous one, and with arrow-key Quick Nav on
Shift+ArrowDown adds the item just read to the field's selection
("selected") and Shift+ArrowUp takes it out ("unselected"). VO+Home / VO+End move VoiceOver's place to the
text's first / last word and VO+Shift+Home / VO+Shift+End to the first / last
word the field's box shows, saying it (the caret stays). VO+L, VO+P, VO+S,
VO+W and VO+C read the field's own text, not its label: at VoiceOver's place
while interacting, at the caret when the field is focused, else from its
start ("blank" for an empty line); a password field says nothing. The text keys are in VoiceOver's feed alone (but the selection change above): NVDA's is
empty for them, and the page gets none of the keys. A slider's or stepper's new value is heard by NVDA too, except a native number input's, which NVDA leaves to editing, as for the Actions menu's Increment.

When a new page loads (after goTo, a link, a reload, Alt+ArrowLeft) without the page putting
focus on an element, VoiceOver moves its VoiceOver cursor to the page and says
its title, then "web content" (VoiceOver's alone; NVDA has its own page load
speech). With a sweet spot set on the page (VO+Command+Shift+} pressed
twice), VoiceOver's cursor then goes to it, also after a reload or a visit
back, and says its item (focus stays; with automatic speaking on, it reads
from there to the end). A page that takes over a second to load has VoiceOver say its
progress before that, about once a second, "40 percent loaded" (a rough
estimate; each cut off by the next).

Chrome's own keys work with the press action, as on Windows (NVDA keeps none
of them, so they reach Chrome): Alt+ArrowLeft / Alt+ArrowRight go back /
forward in the tab's history, F5 or Control+R reloads the page and
Control+F5, Control+Shift+R or Shift+F5 reloads it ignoring the cache, Control+Tab or
Control+PageDown goes to the next tab and Control+Shift+Tab or
Control+PageUp to the previous one (wrapping round), Control+1 to
Control+8 go to that tab and Control+9 to the last one (the numpad digits too, only with Num Lock on), and Control+W or Control+F4
closes the tab (not the only one). Alt+F4 would close Chrome's window: that
isn't simulated, nothing happens and the page doesn't get the key. The result says what Chrome did
("Chrome went back to …"), or why nothing happened (no page to go back to,
or the page's own key handler cancelled it: a page can cancel back,
forward, reload and Control+1-9, not the other tab keys). You then hear
the new page load, or the tab you are in, as after goTo or tabSwitch.

When the page opens a tab or window itself (a link that opens in a new tab,
activated with Enter, Space or a click, also in NVDA's browse mode; a button
running window.open(); a form that submits to a new tab), Chrome brings it to
the front: it becomes the active tab, and your next actions act on it. NVDA
hears its page load as on a tab entered the first time: its title and say
all, "<title> document", or focus mode on a field the page focused. The
action's result says that the page opened tab N of M and that it is now
active. Control+Enter (in browse mode too, where NVDA passes it to the page; Command+Enter
on a Mac)
opens such a link in a background tab instead, the result saying so; switch
to it with tabSwitch. When that page closes its own tab, you are back in the
tab that opened it, and hear its focus as after tabClose. VoiceOver hears the
opener's speech for the action, then enters the new tab as on tabSwitch.

Chrome's address bar works as on Windows: Control+L or Alt+D (or F6) puts
focus in it, its address all selected, and NVDA says "Address and search
bar", "edit", "selected" and the address. Type an address (typing replaces
the selection; Backspace and the arrows edit it, echoed as in any field) and
press Enter to go there: a full http(s) address or about:blank (never one
relative to the page, as in Chrome; anything else would be a search, which
isn't simulated). Escape puts the page's address back; Escape again, or F6 (or
Shift+F6), returns to the page, which NVDA reads as focus coming back to the
document. In the address bar the review keys read it (Numpad8 the
address), and NVDA+Numpad8 goes up to Chrome's tool bar and window
("<title> - Google Chrome", "window"); from the page's document too, NVDA+Numpad8
reaches Chrome's window, the top ("No containing object" above it). While you are in the address bar, NVDA's browse mode keys and
quick navigation keys don't work (it is not part of the page), and the page
gets none of your keys. Control+T opens a new tab with focus in its empty
address bar ("Address and search bar", "edit", "blank"), Control+Shift+T
reopens the tab you closed last, and Alt+Home goes to the home page (an
empty New Tab page, focus in the address bar). Control+N and Control+Shift+N
(a new window) aren't simulated: the result says so. On a Mac, Meta+l
(Command+L) focuses the address bar, Meta+t (Command+T) opens a new tab and Meta+Shift+t reopens the tab closed last,
as Control+L and Control+T do. VoiceOver (on whatever NVDA's mode) says the address
bar: "Address and search bar", the address, "edit text", then the address
and "selected"; it echoes your typing and editing there as in any field, and
reads the page again when focus goes back to it. VoiceOver's cursor commands
do nothing while you are in the address bar or the find bar; the VO lock
toggle, VO+N, VO+K and VO+H still work there.

Chrome's find bar works as on Windows: Control+F opens it (in browse mode as
in focus mode, where NVDA+Control+F reaches Chrome as Control+F), and NVDA
says "Find", "edit", then your last search, "selected", or "blank". Type to
search the page as you type: NVDA hears the match count each time it changes
("1 of 3", or "No results"). Enter, F3 or Control+G go to the next match,
Shift+Enter, Shift+F3 or Control+Shift+G to the previous one. Escape closes
it: the match is left selected in the page (a link holding it gets focus),
and NVDA reads focus coming back to the document. Up, Down, PageUp, PageDown
and Control+Home or End scroll the page while you stay in the bar, and
Control+Enter closes it and clicks a link holding the match (the last
search is kept). The page gets none of your other
keys while you are in the find bar, and NVDA's browse mode keys don't work
there. On a Mac, Meta+f (Command+F) opens it, and Meta+g / Meta+Shift+g
(Command+G / Command+Shift+G) go to the next / previous match, as Control+F,
F3 and Shift+F3 do. VoiceOver (on whatever NVDA's mode) says "Find", your last
search, "edit text", then the search and "selected"; it echoes your typing
and speaks the match count as it changes ("1 of 3", "No results"), unless
VoiceOver's web announcements are off.

NVDA's own find is separate: in browse mode NVDA+Control+F opens its Find
dialog, NVDA+F3 finds the next match and NVDA+Shift+F3 the previous one.
When NVDA+F3 or NVDA+Shift+F3 finds nothing, NVDA just says "No next
occurrence" or "No previous occurrence": no window opens and its cursor
stays. Only the dialog's Enter, finding nothing, opens NVDA's "0 matches"
message box, which Enter, Escape or Alt+F4 closes.

Chrome's context menu opens when you press the Applications key (ContextMenu)
or Shift+F10 and the page doesn't cancel its contextmenu event (in browse
mode NVDA first focuses what its cursor is on). It is the menu for what is
focused: a link (Open link in new tab, …), a text field (Cut, Copy, Paste, …)
or the page (Back, Forward, Reload, …). NVDA stops speaking and says the
first item, its name, shortcut and underlined letter ("Back Alt plus Left
Arrow", "b"). Up and Down arrow (Home, End) move between items, a letter
picks an item, Enter chooses one, and Escape closes the menu, NVDA reading
focus coming back to the document (it stays in browse mode). Back, Forward,
Reload, Print... (the print preview, as Control+P), Undo, Redo, Cut, Copy,
Paste, Paste as plain text, Select all and Open link in new tab (a
background tab) work; the others say they aren't simulated. A text field's
items edit it as their keys would, focus going back to it, NVDA saying the
change (Cut: "selection removed"). A page with its own menu (it cancels
contextmenu) gets no Chrome menu: the result says which happened. VoiceOver
says nothing of this menu from the Applications key or Shift+F10. With
VoiceOver, VO+Shift+M on an item sends its contextmenu event and, when the
page doesn't cancel it, opens Chrome's Mac menu for that item: VoiceOver says
"menu", then the item ("Open Link in New Tab", "menu item"; Mac titles, no
shortcuts). ArrowUp / ArrowDown move (wrapping), letters typed close
together, or in one `type` action, select the first enabled item starting
with them, Return or Space chooses, Escape closes; NVDA hears only what the
chosen item does. The Mac menu's items work as the Windows menu's: Print…
opens the print preview, and a field's Undo, Redo, Cut, Copy, Paste, Paste and
Match Style and Select All edit it, focus staying there, VoiceOver echoing the
change as after Command+Z, X, V or A. On a pop-up button (aria-haspopup) or a native <select>,
VO+Shift+M instead presses it, as VO+Space does: no contextmenu event, no
Chrome menu; the <select> opens its menu ("menu", "3 items", the selected
option, "checkmark"), the button is clicked. A disabled <select> is pressed
too, which does nothing; an ARIA combobox gets the context menu.

Chrome's toolbar and app menu work as on Windows. Alt pressed alone, or
F10, puts focus on Chrome's menu button: NVDA says "Chrome", "menu button",
"sub Menu", "Customize and control Google Chrome". Shift+Alt+T puts focus on
the toolbar's first button (Back, or Reload with no page to go back to).
ArrowLeft / ArrowRight and Tab / Shift+Tab move between Back, Forward,
Reload, the address bar, Downloads (once there are downloads) and Chrome,
each read as NVDA reads a focused button ("Reload", "button", "Reload this
page"); Enter or Space presses the focused button (Enter, Space or ArrowDown
on Chrome opens the app menu), and Escape returns to the page, which NVDA
reads as focus coming back to the document. Alt+F or Alt+E opens the app
menu from anywhere: NVDA stops speaking and says its first item ("New tab
Ctrl plus T", "t"). Up and Down arrow move, a letter picks an item, Enter
chooses one; New tab, Print... and Find... work as Control+T, Control+P
and Control+F, and
History (ArrowRight) opens a submenu listing the tabs you closed, which
Enter reopens; the other items say they aren't simulated. Escape closes the
menu, back where you were (the Chrome button, the address bar or the page).
So F10 then Enter opens the menu; Escape returns to the Chrome button, and
Escape again to the page. The page gets none of your keys while the toolbar
or the menu has focus (it can cancel F10, Alt, Alt+F and Shift+Alt+T itself,
as it can Chrome's other keys). NVDA+Numpad8 from a button or the address
bar reaches Chrome's tool bar, whose last object is the Chrome button. These
are Windows keys: VoiceOver says nothing of the toolbar or the menu, and on a
Mac write Option+F (or Option alone) for the Option key, which types "ƒ" in
a field as before.

A page's print button (one calling window.print()), or Control+P (NVDA
passes it to Chrome in browse mode as in focus mode; the page can cancel
it), or on a Mac Command+P (the page can cancel it too) or File > Print…
in VO+M's menu bar, opens Chrome's print preview, a modal dialog over the tab: NVDA says
"Print", "dialog", then "Print", "button", where focus starts, and the
result says the print preview opened. Every key goes to it until it closes,
and actions on the page fail meanwhile. Tab and Shift+Tab go round its
Destination combo box, Print and Cancel ("Destination", "combo box", the
printer, "collapsed"); its other settings and the preview aren't simulated.
Enter or Space on Print or Cancel, or Escape, closes it, and NVDA reads
focus coming back to the document. Printing itself isn't simulated: Print
prints nothing. NVDA+T, NVDA+B and object navigation work in it as in other
dialogs. VoiceOver reads it as it reads a JavaScript dialog: "Print",
"dialog", "Print", "button", then the button's hint; Tab says each control
("Microsoft Print to PDF", "Destination", "menu pop-up", "collapsed",
"button" for the Destination box), VO+ArrowRight / VO+ArrowLeft go over
the title and controls (focus follows onto a control), VO+Space presses
Print or Cancel (on Destination it would open the pop-up menu, not simulated), and closing it VoiceOver says the page's focus again.
Both readers hear the Windows layout (Print before Cancel; on a real Mac
Cancel comes first, and the printer would be the Mac's), unless this guide
says below that the print preview is the Mac's here.

On a Mac Chrome has a menu bar instead: VO+M moves VoiceOver to it, on the
Apple menu ("menu bar", "Apple", "menu bar item"). ArrowLeft / ArrowRight
move across the menus (Apple, Chrome, File, Edit, View, History, Bookmarks,
Profiles, Tab, Window, Help); ArrowDown or VO+Space opens one, saying its
first item with its shortcut ("New Tab", "Command-T", "menu item"; "submenu"
for an item that opens one). ArrowUp / ArrowDown move through the items
(dimmed ones are skipped), letters typed pick an item, ArrowRight or Return
opens a submenu and ArrowLeft closes it, Return, Space or VO+Space chooses,
Escape closes the menu and Escape again leaves the menu bar. New Tab, Reopen
Closed Tab, Open Location…, Close Tab, Print…, Find…, Find Next, Find Previous,
Reload This Page, Home, Back, Forward, Select Next Tab and Select Previous
Tab work as their keys do, and so do the Edit menu's Undo, Redo, Cut, Copy,
Paste, Paste and Match Style, Delete and Select All on the focused field
(all enabled, as in Chrome, whatever the focus, selection or clipboard; with
nothing to act on the result says nothing changed), VoiceOver echoing the change; the
other items say they aren't simulated. NVDA
and the page get none of the keys while the menu bar is open. VO+M pressed
again right away (VO+M+M) goes to the status menus, which leave the browser.

When a page asks for a permission (to show notifications, to know your
location, to use your camera or microphone), Chrome opens its permission
prompt, which takes focus: NVDA says the site and "wants to:" with what
it asks ("Show notifications", "Know your location", "Use your cameras", "Use
your microphones"), "dialog", the lines, then the first button ("Allow", "button").
Tab and Shift+Tab move between Allow and Block, Enter or Space presses the
focused one, and Escape or Alt+F4 closes the prompt without answering (the page may ask
again). The location, camera and microphone prompts have three buttons instead:
"Allow while visiting the site", "Allow this time" (remembered only until the last tab of the site navigates to another site or closes) and "Never
allow". The result of the action that opened the prompt says it has focus.
Navigating the tab or closing it closes the prompt. The page gets none of your
keys while you are in the prompt, and NVDA's browse mode keys don't work
there. F6 goes from the prompt to the address bar, Shift+F6 back to the page;
while the prompt is open, F6 from the page (or Shift+F6 from the address bar)
comes back to it. Chrome remembers Allow or Block for the site for the rest
of the session: it doesn't ask again. Once you allow notifications, each
notification the page shows is a Windows notification, which NVDA speaks as
it appears: its title, "window", then its text ("New message", "window",
"Ann: lunch?"). NVDA speaks it in browse mode, in focus mode and even in
sleep mode (it isn't Chrome's), unless its Report notifications setting is
off.

VoiceOver (on whatever NVDA's mode) reads the prompt as a dialog too:
the site and "wants to:" with what it asks, "dialog", the lines, then the
focused button ("Allow", "button"), and each button Tab or Shift+Tab moves
to. VO+ArrowRight / VO+ArrowLeft move its cursor over the title, the lines
and the buttons (focus follows onto a button; a boundary sound at either
end), VO+Space presses the button its cursor is on, and its other keys do
nothing in the prompt. When the prompt closes it says what has focus on the
page again. Each notification is a Mac banner, which VoiceOver announces
without moving its cursor: "Google Chrome", the title, the site, then the
text ("Google Chrome", "New message", "example.com", "Ann: lunch?"), whatever
its web announcements setting. While the banner is shown (a few seconds),
VO+N's Notifications menu lists it. A notification the page made with
`requireInteraction: true` is a Mac alert instead: VoiceOver says
"Notification Alert", then the same items, and its cursor moves onto the
notification, outside the page (the action's result says so).
VO+Command+Space there opens its Actions menu (Close, Options): Close
dismisses it, and the page gets its close event. VO+Fn+F3 describes it, and
any VoiceOver navigation key (VO+arrows, VO+Shift+Fn+F4) takes the cursor
back into the page, where it was. VO+N lists the alert until it is closed.

When the page downloads a file (an "Export CSV" or "Download PDF" link or
button), Chrome shows its download bubble without moving focus, and NVDA
says "This dialog is not currently focused. Press Alt-Shift A to focus this
dialog.", "alert" (not in sleep mode). The result of the action names the
file, its size and whether it finished, and says what Chrome's Downloads
button now reads ("1 download in progress", then "New download available").
The bubble stays open while a screen reader runs; F6 (or Shift+F6, or
Alt+Shift+A) puts focus in it: NVDA says "Recent download history",
"dialog", then the download's row, its file name and status ("report dot
csv 8 B bullet Done", "button"). Tab, Shift+Tab and the arrow keys move
between the row and its buttons ("Show report.csv in folder", "Open
report.csv"); NVDA's object navigation reads them too. Escape closes the
bubble and returns to the page; F6 goes on to the address bar, Shift+F6
back to the page (the bubble closes as it loses focus). A click in the
page, or Escape, closes the bubble while it doesn't have focus. Opening the
file from the bubble isn't simulated. VoiceOver says "This dialog is not
currently focused. Press Command-Shift-Option A to focus this dialog." as
the bubble shows, cutting off what it was saying (it is in VO+N's
Notifications menu; silenced with web announcements off).
Command+Shift+Option+A (Meta+Alt+Shift+a) puts focus in the bubble as
Alt+Shift+A does: VoiceOver says "Recent download history", "dialog", then the row
("report.csv 8 B • Done", "button"), then each control as focus moves;
VO+ArrowRight / VO+ArrowLeft move over its controls, and Escape has
VoiceOver say the page's focus again.

Chrome's Mac keys work too, as for a VoiceOver user on a Mac (write Command
as Meta): Meta+BracketLeft / Meta+BracketRight (Command+[ / Command+]) go
back / forward, Meta+r reloads and Meta+Shift+r reloads ignoring the cache,
Meta+Shift+BracketRight / Meta+Shift+BracketLeft and Meta+Alt+ArrowRight /
Meta+Alt+ArrowLeft (Command+Option+arrows) go to the next / previous tab,
Meta+1 to Meta+8 go to that tab and Meta+9 to the last one, and Meta+w closes
the tab (Meta+l, Meta+t, Meta+f and Meta+g: see the address bar and find bar
above). Meta+ArrowLeft / Meta+ArrowRight go back / forward too, but not in a
text field, where they move to the start or end of the line. In a text field
the Mac's editing keys edit as on a Mac, and VoiceOver echoes them as it does
the other caret keys (the word or text passed, the line arrived on, the text
deleted, the text then "selected" or "unselected"): Option+ArrowLeft /
Option+ArrowRight (write Option as Option or Opt; Alt+ArrowLeft stays Chrome's
back) move by word, Meta+ArrowLeft / Meta+ArrowRight to the line's start or
end, Meta+ArrowUp / Meta+ArrowDown to the document's, Shift with any of them
selects, Option+ArrowUp / Option+ArrowDown move to the paragraph's start / end, Option+Backspace / Option+Delete delete the word before / after the caret, Meta+Backspace
the text to the line's start, and Meta+a selects all. A page's keydown can
cancel them. NVDA says nothing for these keys. A page can
cancel back, forward, reload, Meta+1-9, Meta+l, Meta+f and Meta+g, not Meta+w,
Meta+t, Meta+Shift+t or the other tab keys.
VoiceOver's own keys come first: a VO key, Command+letter while fast searching
is on, and any key while its rotor or Find field is open. VoiceOver says the
new page's title, then "web content", or what it says on a tab switch.

A same-page link (such as "Skip to content", or a script changing the page's
#fragment) doesn't load a new page. NVDA moves its reading cursor to the link's
target and reads that line, as ArrowDown would ("heading", "level 2",
"Content"), in browse and focus mode alike. Its next arrow key reads on from
the target, and Tab goes to the next focusable element after it. NVDA says
nothing more when its cursor is already on that line, or when the target takes
focus, which is spoken as any focus move. Otherwise, if NVDA says nothing
after such a link, its target is missing or has no content.

In browse mode the page scrolls to NVDA's reading cursor wherever you move
it (the arrows and other movement keys, H, K and the other quick navigation
keys, NVDA+F3, the Elements List's Move to), as it does for an NVDA user,
though NVDA says nothing of the scroll. So a page that loads more as you
scroll (more items, a live region) does it as you read, and you hear that
as any page change; read on to reach what it loaded. Selecting with Shift
doesn't scroll, neither does Tab (the browser scrolls focus itself), nor does
say all (the page stays where it was while it reads). VoiceOver hears none
of this.

NVDA saying "<title> document" after an action (the page's title, then
"document") means focus was lost: the focused element was removed, hidden or
blurred and nothing took focus, so the page itself has it (in focus mode; in
browse mode NVDA says nothing of it). A keyboard user has lost their place
there; when the action closed a dialog or removed an item, focus should have
been moved somewhere sensible. VoiceOver says the page itself, its title
then "web content", whatever NVDA's mode, its cursor moving to the page when
it was on the element that lost focus (not measured: low confidence).

Tab on the page's last control (or Shift+Tab on its first) runs off the
page: in Chrome focus moves to its address bar, all of it selected, and VoiceOver
says it, as on Command+L: "Address and search bar", the
page's address, "edit text", then the address and "selected", not the page
(read from Chromium's source, not recorded: medium confidence). NVDA says the
address bar too, as on Control+L, in browse mode and focus mode alike:
"Address and search bar", "edit", then "selected" and the address. This is
not "<title> document": focus was not lost, and it is no finding. Only that speech is
simulated: focus stays in the page, NVDA's mode doesn't change and VoiceOver's cursor stays where it was, so typing, Enter, Command+L and
Escape after it still act on the page, not on an address bar. The next Tab (Shift+Tab)
goes back into the page, to its first (last) control, as from Chrome's
address bar; NVDA hears that as focus coming back from outside the document: in browse mode "<title> document" and the line at its cursor, then the control unless focus left from it, in focus mode "<title> document", then the control.

NVDA says nothing when the page's script changes `document.title` (a
single-page app's route change, an unread count): Chromium sends NVDA no
name-change event for the document, so a title change alone is not announced.
To have it heard, the page needs a live region. VoiceOver says nothing either.

After a pause on an item, VoiceOver speaks its hint: where the item is ("You
are currently on a button.", "You are currently on
an image, inside of a list.": the container the list, table or landmark the
item is in, none for an item on the page itself; a radio button with its place,
"a radio button,
1 of 3"), how to use it ("To click this button, press Control-Option-Space.";
a toggle button, checkbox or switch "To select or deselect this checkbox,
…", a radio button "To select this option, …", a menu item "To choose this
menu item, …"), or "This item is dimmed." in place of that for a disabled
one, then "Actions available" for an item with
aria-actions (its targets are in the Actions menu), and then its help tag, a
description that isn't from aria-describedby or aria-description (a title),
which VoiceOver doesn't speak with the element. An item with nothing to do (a heading, a
landmark, an image) has no instructions. A group its cursor is on without
interacting (a list, a table) has the hint to interact with it
("To enter this list, press Control-Option-Shift-Down Arrow."), as a slider
does; a landmark, which VoiceOver reads through, has "You are currently in
a navigation." alone. It skips the hint when something else is said, or a key
pressed, in the same batch of actions.
VO+Shift+N reads the hint again and VO+Shift+H the help tag; they are
VoiceOver's keys, which NVDA and the page don't get. When this preset has the
hint leave out the help tag, or say a notification in its place, or leave
out "Actions available" or play a sound in its place, or has
VoiceOver append the phonetic word to each single character it says
("a alpha"), you are told below.

In a text field VoiceOver echoes, by default, each typed character and the
word a space or punctuation finishes ("h", "i", "hi"), and the text deleted.
In a password field it speaks no character: it plays "(sound: secure
character)" for each one typed (none with typing echo "nothing"), and is
silent for deleting and caret moves there.
Its Verbosity rotor (VO+V; ArrowRight / ArrowLeft to a setting, ArrowUp /
ArrowDown to a value, Space to select it, Escape to close) or the preset may
change this: typing echo "words" says only "hi", "characters" no word,
"nothing" nothing; deleting "do nothing" says nothing for Backspace, "play tone" "(sound: delete tone)"; "cap"
before a capital letter; punctuation "all" names each mark in the text it
reads ("Hello comma world period"); links "do nothing" drops the "link" ("play tone" says "(sound: link tone)")
VO+L / P / S say before a link's text; text attributes "speak attributes"
says what changed ("bold", "not bold", "24 point") before text styled
otherwise than the text read before, "play tone" "(sound: attribute tone)".
VO+T says the attributes of the text at the VoiceOver cursor ("16 point,
bold"; no font name). The other text settings, off by default: repeated
punctuation "with a count" says "!!!" as "3 exclamation points"; repeated
spaces "speak count" says "4 spaces" inside text; line indentation says "4
spaces" or "indent level 1" before the line the caret arrives on; "speak text
to the right of the cursor" says the character (or word) right of the caret
after an arrow, not the one passed; misspelled words "speak attributes" says
"misspelled" before a misspelled word read or passed ("play tone" "(sound:
misspelled tone)"); numbers "digits" says "123" as "1 2 3". Apple states
neither their defaults nor these words. A silence or difference from these
settings is not a defect of the page. NVDA's echo is unchanged.
The rotor's first list, Verbosity, is VoiceOver's default speech verbosity
(High, the default, Medium or Low). Medium and Low are kept, and this
simulation speaks as at High but for what is documented or reported at Low:
VoiceOver doesn't name an activity as a website switches to it (at High and
Medium it says the activity's name first); it doesn't say a radio button's
selection state ("Express", "radio button", "1 of 3", no "selected"); and it
doesn't say "clickable" on text (a `<div onclick>` "Open settings" is just
"Open settings"). No source says what Medium leaves out, or what else Low
does: speech otherwise unchanged after selecting one is not a defect of the
page. A preset may also set a verbosity per control (VoiceOver Utility's
"Additional options", the controls including "radio button" and "text",
static text said without a role word): a control's own level wins over the
default one (a radio button at Medium with the default at Low says
"selected"; text at Medium keeps "clickable"), and a Low or Medium level
there is otherwise spoken as at High too; a Custom order says that
control's parts (VoiceOver's own list: name, status, content, type; text's are
name and status) in its order, leaving out those not
listed ("checked", "Agree" for status, name: no "checkbox" without type).
Content is the value of a link, text field or text area only; another
control's value stays in its usual place. Position, description and key
shortcuts aren't parts: they are always said, after the ordered parts. Your prompt
names the controls a preset sets so.

VO+K starts VoiceOver's keyboard help: each key then says its name and, for a
VO key, what its command does ("Move the VoiceOver cursor to the right"),
without doing it, until Escape. VO+H opens VoiceOver's Help menu (Online Help, Commands,
Keyboard Help, Sounds Help, Quick Start Tutorial, Getting Started Guide:
Online Help and the last two leave the browser, which isn't simulated; Return,
Space or ArrowRight on Sounds Help lists the sounds VoiceOver plays, each named
with what it marks, Return plays one, ArrowLeft goes back, Escape closes the menu), VO+H twice
(or VO+H+H) its Commands menu, VO+Shift+F its Find Commands menu (the
VO+Command+letter find commands) and VO+N its Notifications menu (the
notification banners still shown and alerts not closed, then recent live announcements, newest
first).
In these menus ArrowUp / ArrowDown move, typing filters, Return runs the
command or reads the notification again and Escape closes. The Commands
menu's Web category (ArrowLeft from its first category) has "Toggle
announcements for web region", which has no key: with the VoiceOver cursor in
a live region (aria-live, or role alert, status, log, marquee or timer; the
rotor's Live Regions list, when your prompt says the rotor has it, jumps to
one) it silences that region for VoiceOver alone, elsewhere the whole page,
ariaNotify included; again, it turns it back on. VoiceOver remembers it for
the site, across reloads, and the action's result says what it silenced. NVDA
still speaks everything, so a live update NVDA says and VoiceOver doesn't may
be a region you silenced. The Web category also has "Toggle Web Navigation DOM
or Group", with no key either (type "dom" there, then Return): it switches how
VoiceOver navigates webpages between DOM order and grouping items for the
session, saying "Groups, web navigation" or "DOM, web navigation"; NVDA is
unaffected. VO+Semicolon locks
the VO key ("VO lock on"): every key is then a VO key until VO+Semicolon
again. While any of these is on, keys reach neither the page nor NVDA.

NVDA speaks symbols by name, as its symbol level has it ("some" by default):
"&" is "and", "#" "number", "@" "at", "%" "percent", "/" "slash", "+"
"plus", and a full stop inside a word "dot", so NVDA's "name at example dot
com" is the page's "name@example.com". Others, such as quotes, it doesn't
speak. Emoji it speaks by their Unicode names, at every level: "✅ Saved"
is "check mark button Saved" (no button there), "🔍" "magnifying glass
tilted left". That is how NVDA users hear them, not a difference in the page.
Before that NVDA breaks up joined words, always: a lowercase letter before a
capital, an all-caps word before a capitalised one and a letter before a
digit. So NVDA says "Git Hub" for "GitHub", "HTML Element" for
"HTMLElement" and "Step 2" for "Step2"; spelling is unchanged, and VoiceOver
says the words as written.

In a focused text field in focus mode, NVDA speaks every change to the
field's selection, after what the key itself says: Shift-selecting "ab
selected" / "b unselected"; a plain arrow collapsing a selection, the
character then "ab unselected"; a character typed, Backspace or Delete over a
selection (a prefilled field reached with Tab has its text selected), the
key's echo then "selection removed"; an inline autocomplete selecting the rest
of a match, "C" then "anada selected", and typing on "a" then "nada selected
instead"; and the page's own script selecting text in the field ("Paris
selected"). That is NVDA telling you what the page did with the selection.
VoiceOver words selection its own way.

Chrome spell-checks editable fields (a textarea, a contenteditable editor, a
text input) unless the page sets `spellcheck="false"`, and NVDA hears its
markers: once a word Chrome doesn't know (English, whatever the page's
language) is finished, typing a space or punctuation after it plays "(sound:
text error)", and reading it (by character, word or line, in browse mode, or
NVDA+F) says "spelling error" before it. On a username, e-mail, code or
search field, or text in another language, that noise is what NVDA users
hear, and `spellcheck="false"` is what silences it; on prose it is the help
they expect. VoiceOver hears the same markers, as Chrome on a Mac hands them to
it: VO+T says "misspelled" on that text, VO+Command+E finds it, and with its
misspelled words setting at "speak attributes" it says "misspelled" before the
word it reads or the caret passes ("play tone": "(sound: misspelled tone)";
the default says nothing more).

A date or time input (`type="date"`, `datetime-local`, `month`, `week`,
`time`) is no text field to NVDA. Tab into one and Chrome's focus goes to its
first field, a spin button: NVDA says the input ("Born", "date edit"; a time
input "grouping"), then the field with Chrome's own name and value ("Month
Month", "spin button", "0": an empty field), in focus mode. ArrowRight,
ArrowLeft and Tab move to the next field, which NVDA says as a new focus
("Day Day", "spin button", "0"); ArrowUp, ArrowDown and a typed digit change
the field's value, which NVDA says alone ("1"); a digit that completes a
field moves on, its value then the next field. Typed digits aren't echoed.
In browse mode each field is its own item ("Month Month", "spin button",
"mm") and F stops at the input's picker button ("Show date picker", "menu
button"). A `<video controls>` or `<audio controls>` is "grouping"; Tab on
into it and NVDA says each control as you reach it ("play", "button"; the
time scrubber's name, "slider", its value), and a control's new name when it
changes ("pause" after Space). VoiceOver says the input or player itself as
Tab reaches it ("Born", "date picker"; a named video's name, "group"), then
follows Chrome's focus inside it: each field it moves to is its name, its
value, "stepper" ("Day Day", "0", "stepper"), each control its name and role
("play", "button"; the time scrubber's name, its value, "slider"), then its
hint; a new value or name alone ("1", "pause"); a digit that completes a
field, only the next field. The focused element given is the input or
player, not the field inside it; VoiceOver's focus, its cursor and VO+Fn+F4
are on the field or control.

VoiceOver speaks keyboard and math symbols by name too, at its punctuation
level ("Some" by default): "+" is "plus", "@" "at", "#" "number sign", "%"
"percent", "/" "slash", "*" "asterisk", and "-" as an operator or before a number "minus", so
VoiceOver's "Mail me at a plus b at x.com" is the page's "Mail me at
a+b@x.com". Sentence punctuation (. , ? ! ; : ' " and brackets) it leaves for
pauses at Some and None; at All it names those too, and curly quotes, dashes, the
ellipsis and currency signs. Emoji and symbols like ✔ or → it speaks by their
Unicode names, as NVDA does, but ⌘ is "command" and ⌥ "option"; keycaps are
"keycap #". VoiceOver's own wording (hints, the VO+F7 date, page statistics, Quick Nav
messages, table sizes) is not processed: at All an agent hears a hint with its
punctuation as written. VO+C, VO+W
spelled and its typing echo name single characters the same way ("at",
"left paren").
A custom punctuation group (VoiceOver Utility's Customize; the preset may set
one, and the Verbosity rotor lists them after None) speaks as its base level
(All, Some or None) but for its entries: a symbol set to Replace is said as the
given text ("*" as "star"), Remove drops it, Ignore leaves it unnamed, as
written. Single characters keep their names, and VoiceOver's own wording stays.

In NVDA's browse mode, a character key with no NVDA command (a letter typed
while not in a field) is kept from the page and plays Windows' default beep,
shown as "(sound: default beep)" in NVDA's feed, once per character. That is
how NVDA users find out they aren't in a field: move focus into the field
first. It is a sound, heard in any speech mode.

When NVDA spells a capital letter (moving onto it by character, typing it,
the review cursor's character, a second press of a reading command), it
speaks it at a higher pitch, shown as "(higher pitch)" just before it in
NVDA's feed: "(higher pitch)", "B" is a capital B, a plain "b" lowercase.
The delayed description that follows a capital ("(higher pitch)", "Bravo")
keeps the pitch. "(lower pitch)" means the pitch change is set to lower it;
with it set to 0, or the No speech synthesizer, there is no marker. It comes
before the capital's beep and "cap" when those are on. Text read as words
and lines is never marked: a pitch change doesn't tell capitals there.

VoiceOver's feed marks its own pitch changes the same way, as an item of
its own just before what it says at that pitch (unless you're told its
settings differ):
- a capital letter it says alone (typed, passed or deleted in a field, VO+C,
  VO+W spelling): "(higher pitch)" before it, so typing "Hi" in a field is
  "(higher pitch)", "H", "i". A word in capitals isn't marked;
- text you delete in a field: "(lower pitch)" before it, so Backspace after
  "Hi" is "(lower pitch)", "i" (a capital deleted is "(lower pitch)",
  "(higher pitch)", "B");
- a misspelled word, when it is set to change pitch: "(lower pitch)" before
  the word;
- a link's text in VO+L, VO+P and VO+S, when it is set to change pitch rather
  than say "link": "(different pitch)" before the link's text.
The direction of the capital's and the deleted text's pitch is an estimate
(Apple says only "a different voice pitch"), and a link's is unknown, hence
"(different pitch)". These are VoiceOver's own markers: NVDA's "(higher
pitch)" for the same capital is a separate item in NVDA's feed.

NVDA+Space from browse mode to focus mode first moves the page's focus to
the focusable element at NVDA's reading cursor, as NVDA does: the mode's
sound, then that element spoken as focus ("Submit", "button"), and the keys
that follow reach it. On plain text, or on the element that already has
focus, focus stays where it is and only the sound plays.

Enter or Space in browse mode also first moves the page's focus to the
focusable element at NVDA's reading cursor (a focusable row or card around
the text you are on), silently: NVDA stays in browse mode and says nothing of
it (VoiceOver hears the focus move), then activates what the cursor is on (a
click, or focus mode in a field). The next Tab starts from there. On math,
Enter or Space starts NVDA's math interaction as NVDA+Alt+M does ("math",
then the expression's first part); on math NVDA finds no MathML for, nothing
happens.

A line in NVDA's feed ending "(cut off)" is speech NVDA cut itself off from,
as it does when it gets a key or focus moves on: the next key or focus move
came straight after it, in the same batch of actions, so a user wouldn't have
heard it in full. That is the pace of your actions, not a defect of the page;
put a wait between actions to hear each one out. Any key NVDA gets cuts its
speech off, Control alone too: that is how NVDA users stop it, say all
included. Shift alone pauses it, and Shift again, before NVDA says anything
new, resumes it; speech paused and never resumed isn't heard. VoiceOver's feed marks its
own the same way: VoiceOver cuts itself off when it gets a key (a VO key, a
typed character) or its cursor or focus lands on another item, and when an
urgent announcement (an assertive live region or alert, or an `ariaNotify`
with priority "high") comes. `interrupt` alone doesn't cut VoiceOver off.
VoiceOver drops a normal-priority `ariaNotify` that comes while it is still
speaking in the batch, and a polite live region's change during its Read All
(VO+A): it says nothing for them, VO+N doesn't list them, and the action's
result says "VoiceOver dropped". NVDA still speaks them.

The keyboard has Caps Lock, Num Lock and Scroll Lock, all off to start with.
Pressing one toggles it, and NVDA says its new state ("caps lock on", "num
lock off"); that is NVDA's own message, not the page's. VoiceOver, in any NVDA mode,
says Caps Lock's too ("caps lock on" / "caps lock off"), not Num Lock's or
Scroll Lock's. While Caps Lock is on,
letters type as capitals (and Shift with a letter as lowercase, for which NVDA
beeps). While Num Lock is off, the numpad keys are NVDA's review commands and
never reach the page; with it on, they type digits on the page. NVDA's key is
written NVDA+ or Insert+; CapsLock+ is Caps Lock pressed, then the key, unless
your setup makes Caps Lock an NVDA key, or one of VoiceOver's VO keys (you are
told so if it does). The NVDA key pressed alone does
nothing and doesn't reach the page; pressed twice in a row in one batch, the
second press is an ordinary key: Insert reaches the page, and Caps Lock (when
it is an NVDA key) toggles Caps Lock. NVDA itself names that key "NVDA",
whichever key it is: input help and speak command keys say "NVDA+f2" ("NVDA
plus f 2"), not "insert". Input help names a symbol typed with Shift by its
key, punctuation spoken in full ("<" is "shift plus comma", "!" "shift plus
1"), and says the character a key types only when the key has no command:
in browse mode every character key has one. An NVDA+ key NVDA has no command for
reaches the page without the NVDA key, which NVDA keeps: NVDA+H in a text
field types "h", and NVDA+Control+F reaches the page as Control+F (which
opens Chrome's find bar). In focus
mode browse mode's own NVDA+ keys (NVDA+V, NVDA+Control+F, NVDA+F3,
NVDA+Shift+F3, NVDA+F5, NVDA+Shift+F10, NVDA+Shift+Space and
NVDA+Control+Alt+arrows) are such keys. NVDA's own windows (its
Elements List, Find dialog, settings dialog, message windows, NVDA menu and
Exit dialog) keep every
key from the page (Alt+F4 closes each of them, except the NVDA menu, as Escape or Cancel does, NVDA
reading where you are again; in the screen curtain's warning it does nothing, as
Escape), but NVDA's global commands run there as in any window:
NVDA+Tab says the focused control, NVDA+T the window's title ("Elements
List", "Find", "NVDA Settings: Browse Mode (normal configuration)"), NVDA+Up
arrow the focused field's text and NVDA+Shift+Up arrow its selection, and
NVDA+X, NVDA+S, NVDA+F12, the setting keys (NVDA+2 to 7, P, U, M),
NVDA+Control+C and NVDA+Control+R work as anywhere (NVDA+X pressed twice,
which would open a message window over the dialog, isn't simulated
there). NVDA+Space and the browse mode keys do nothing there. The review
cursor and object navigation (the numpad keys) work there over the window's
objects, as in a JavaScript dialog: NVDA+Numpad8 the window, NVDA+Numpad2 and
NVDA+Numpad6 its groupings and controls, NVDA+NumpadMinus back to focus. The Result
document of NVDA+R (below) is not one. While one of NVDA's own windows is in
front, NVDA hears nothing the page does: no live region or alert, no form
validation message, no `ariaNotify` announcement and no progress bar beep
(unless your prompt says NVDA reports background progress bars). They are
dropped, not kept: closing the window doesn't say them, so close it before
you wait for something the page will announce. Nor does NVDA hear the page
moving focus (a failed submit focusing the invalid field, a script's
`focus()`) or the focused element's state or name changing (`aria-expanded`)
while its window is open: closing the window says the focus as it is by
then, once (in browse mode after the document and the cursor's line, a
field switching NVDA to focus mode), never the states in between. VoiceOver,
which has no such windows, hears them all as usual. A JavaScript dialog or the address bar is
Chrome's own: NVDA hears the page's events there as before.

NVDA+B reads every object of the active window, as a say all: in NVDA's own
windows, a JavaScript dialog or the Open dialog, the window and then its
controls in order (a message box's text, then its buttons), as a blind user
reads a whole dialog; on a page, Chrome's window first ("<title> - Google
Chrome", "window"), its tool bar and the tool bar's buttons and address bar
(Back, Forward, Reload, the address bar with its text, Downloads once there
are downloads, "Chrome"), the find bar's field and buttons while it is open,
then the page's document and its objects in order (Chrome's tab strip and
its extensions and profile buttons aren't simulated, so aren't read); in focus mode the
document is read with its text, its first line or "selected …" for a
selection, as when focus comes back to it. It speaks in
on-demand speech mode too. NVDA's navigator object moves along, so
NVDA+Numpad5 afterwards says the last object read. Like any say all, the next
key in the same batch cuts it off, and in off or beeps speech mode it stalls
after the first object (silent, or one beep). VoiceOver hears none of it.

NVDA+R recognises the text of NVDA's navigator object, as NVDA's Windows OCR
does, the blind user's fallback for unlabelled icons and text in pictures:
"Recognizing", then NVDA's own "Result" document gets the focus ("Result",
"document", its first line). Read it with the arrows, Control+arrows,
Home/End and Page Up/Down; Shift selects, NVDA+ArrowUp reads the line. Enter
or Space clicks the page at the word under the cursor; Escape goes back to the
page; other keys go the normal way, to the page or a global command.
"Content is not visible" means the object has no box on screen; an
object scrolled out of view gives an empty Result, but one NVDA's browse mode
cursor moved to is in view. Here
the text is approximated from what the browser drew as text in that box, not
read from pixels: text inside images, canvas or SVG drawings isn't
recognised (a Result reading "blank" over an image doesn't prove a real OCR
would find nothing). With Windows OCR's automatic refresh on, the Result is
recognised again after each of your later actions (a wait included) while it
has the focus, the text inserted spoken (only "busy" when "Status: idle"
becomes "Status: busy"), which is how a user follows text that
changes in the box; NVDA+F5 then only says it is already automatically
updated. With automatic say all on result on, NVDA+R reads the whole Result
after its first line. VoiceOver has no such key.

NVDA+Control+G, NVDA+Control+V, NVDA+Control+U, NVDA+Control+W,
NVDA+Control+K, NVDA+Control+M, NVDA+Control+O, NVDA+Control+B and
NVDA+Control+D open NVDA's settings dialog on its General, Speech, Audio,
Magnifier (none of its controls there), Keyboard, Mouse, Object Presentation,
Browse Mode and Document Formatting panels, as an NVDA user changes what NVDA reports and
how: "Punctuation/symbol level", "Say cap before capitals", "Speak typed
characters", "Speech interrupt for typed characters", "Text unit
resolution", "Articles", "Landmarks and regions", "Include layout tables",
"Report object descriptions", "Automatic focus mode for focus changes" and
the like. Each panel has NVDA's controls in NVDA's order, with its access
keys. Some ("Report tooltips", "Emphasis", "Cell borders", "Capital pitch
change percentage", the General panel's, the Audio panel's output device, volume and awake time) keep the value you give them, but
NVDA reads none of them in a Chrome page, so they change nothing you hear
there. The Audio panel's "Audio ducking mode" and "Sound split mode" are
what NVDA+Shift+D and NVDA+Alt+S cycle, and its "Modes available in the
'Cycle sound split mode' command" lists the modes NVDA+Alt+S goes through.
The Speech panel starts with its Synthesizer group (the synthesizer
NVDA speaks with, in a read-only edit, and its Change... button), then
the voice's Voice, Rate, Rate boost, Pitch, Volume and Natural pause after
punctuation: all but the last are what NVDA+Control+arrows change, and
they apply at once (Cancel puts them back). NVDA+Control+S, Change..., or Enter in the
Synthesizer edit opens the Select Synthesizer dialog: choosing "No speech"
there silences NVDA (its sounds and beeps still play) until you choose
"Windows OneCore voices" again (or NVDA+Control+R reverts to the saved
configuration). Choosing eSpeak NG switches to it for its languages: NVDA
says "French (not supported)" (or "German (not supported)", ...) as
reading enters text marked in another language only when its synthesizer
has no voice for that language, and eSpeak NG has one for almost every
language, so a lang="fr" passage then just switches voice, silently, as it
does for most blind NVDA users; eSpeak's own voices, variants and
Inflection aren't simulated (the ring and the voice controls stay
OneCore's). Microsoft Speech API version 5 isn't simulated, so choosing it
keeps the synthesizer. With Windows OneCore voices, English is all it
supports, unless your instructions say Windows has OneCore voices for other
languages too. A "(not supported)" is about NVDA's synthesizer, not the
page: the page's lang markup worked. Focus
starts on the panel's first control; Tab and Shift+Tab move between them,
Space toggles a check box (or the selected item of a check list, whose items
the arrows move between), the arrows change a combo box or a number.
Shift+Tab from the first control reaches the categories list, where the
arrows choose another panel (Review Cursor, with Follow system focus, and
Document Navigation, with Paragraph style, have no key of their own) and Tab
goes into it; Control+Tab moves to the next panel from anywhere. Enter (OK)
saves the settings of every panel you changed, at once; Escape or Alt+F4 (Cancel)
drops them; either way NVDA reads where you are in the page again.
VoiceOver hears none of it.

A key your setup binds to one of NVDA's commands that have no key of their
own (NVDA's Input Gestures) runs it. Shows NVDA's braille settings and Shows
NVDA's input composition settings open the settings dialog on the Braille or
Input Composition panel, none of whose controls is there, so focus is on the
categories list, as with the Magnifier panel. Scroll up / down / left / right
at the mouse position turn the mouse wheel one notch where the mouse pointer
is (where a hover or NVDA+Numpad Slash left it): NVDA says nothing itself, you
hear what the page does with it (more items loaded into a live region, say),
and the result tells you whether the page scrolled there. That is how an NVDA
user with such a key reaches what a page loads only as it scrolls. VoiceOver
has no such keys, and hears a page's change after a wheel like any other.

NVDA+N opens the NVDA menu, as an NVDA user reaches preferences and tools,
also from NVDA's own windows: "NVDA", "menu", no item selected yet. Down and
Up arrow move between its items (Preferences, Tools, Help, Configuration
profiles..., Revert to saved configuration, Reset configuration to factory
defaults, Save configuration, Donate, Exit), read as NVDA reads a menu item:
its name, "subMenu" for a submenu, its access letter ("Preferences",
"subMenu", "P"). Right arrow or Enter opens a submenu, Left arrow or Escape
closes one, an item's access letter chooses it, Enter runs it; Escape in
the menu closes it, back where you were (Alt+F4 in it isn't simulated). Settings... (under Preferences)
opens the settings dialog on its General panel, View log (under Tools)
NVDA's Log Viewer, Save and Revert do as NVDA+Control+C and NVDA+Control+R,
and Reset configuration to factory defaults resets, then offers OK (keep)
or Undo ("Factory Defaults Restored"). Configuration profiles... opens the
Configuration Profiles dialog, as NVDA+Control+P does. The other items
aren't simulated:
the menu closes and the action's result says so. NVDA+Q, or Exit, opens the
"Exit NVDA" dialog: a combo box of what to do (Exit, Restart, …), then OK
and Cancel; Escape or Alt+F4 cancels. OK on Exit exits NVDA (as NVDA+Q does at
once with "Show exit options when exiting NVDA" off): it saves its
configuration if "Save configuration when exiting NVDA" is on, plays
"(sound: exit)", and is then not running: it says nothing at all and every key
reaches the page as pressed, until it is started again (no key starts it:
Control+Alt+N isn't simulated). OK on Restart (any of the three)
plays "(sound: exit)" and "(sound: start)", and a new NVDA with only the saved
configuration (sleep mode, the temporary dictionary, a screen curtain enabled
until restart, the speech mode, NVDA+X's last speech and every tab's browse
mode cursor reset) reads the page as on its first focus. While one of NVDA's
message boxes waits for an answer, NVDA+N only says "Action unavailable
while a dialog requires a response"; NVDA+Q would open the Exit dialog over
it, which isn't simulated, so it says nothing (with the exit options off,
NVDA refuses to exit). VoiceOver hears none of it.

NVDA+Control+P opens NVDA's "Configuration Profiles" dialog: a list of
"(normal configuration)" and the preset's profiles, each with its states
("Reading (editing, manual)"), then Manual activate, New, Rename, Delete,
Triggers..., the "Temporarily disable all triggers" check box and Close
(Escape or Alt+F4). A profile overrides some settings while it is active: by hand
(Manual activate), as Chrome has the focus (an "app:chrome" trigger) or
during say all (a "sayAll" trigger). The keys that change a setting change
the profile being edited, the synthesizer and its voice, rate, pitch and volume
included (a profile with another voice uses that voice's dictionary; one set to No speech keeps NVDA silent while it is active); NVDA+Control+C saves it, NVDA+Control+R drops its
unsaved changes and deactivates the profiles. VoiceOver has no profiles.

NVDA+Control+Escape toggles NVDA's screen curtain, as many blind NVDA users
keep it on (nothing on the page changes). With the curtain off, NVDA first
plays a warning sound and opens its "Warning" dialog: "Enabling Screen
Curtain will make the screen of your computer completely black. ... Do you
wish to continue?", focus on its No button; Tab reaches its "Always show a
warning when enabling Screen Curtain" check box and Yes. Yes (Alt+Y) turns
the curtain on, "(sound: screen curtain on)", then "Temporary Screen
curtain, enabled until next restart"; press the key twice in the same list of actions (the second press
reads the dialog again) and Yes says "Screen curtain enabled", kept in
NVDA's configuration. No (Alt+N, or Enter on No) says nothing; Escape and Alt+F4 do
nothing there. With the curtain on the key says "Screen curtain disabled".
The sounds play in every speech mode.

When the page calls `alert()`, `confirm()` or `prompt()`, or asks before you
leave it (`beforeunload`), the browser shows its own dialog: titled "<site>
says" ("Leave site?" before leaving), with the message and OK, or OK and
Cancel (Leave and Cancel), and for `prompt()` a text field holding the
default answer, selected. NVDA reads it as focus lands in it ("example.com
says", "dialog", "Delete?", "OK", "button"), and the action that opened it
says a dialog is open. Until it closes the page is frozen and the dialog
keeps every key: Tab and Shift+Tab move between its controls, Enter or Space
presses the focused button, Escape or Alt+F4 cancels, and in `prompt()` you type the
answer (Enter is OK). Any other action on the page fails meanwhile. NVDA's review
cursor and object navigation work in it as anywhere: if focus skipped the
message, NVDA+Numpad8 goes up to the dialog ("example.com says", "dialog",
"Delete?"), NVDA+Numpad2 down to its message, which Numpad7 / 8 / 9 read,
and NVDA+Numpad6 on to its buttons; NVDA+NumpadEnter presses the button the
navigator is on. The same works in the Open dialog below. When it
closes NVDA speaks where focus is in the page again, then you hear what the
page did with the answer. VoiceOver, on whatever NVDA's mode,
reads the dialog too: its title, "dialog", its message, then the focused
control ("OK", "button"; for `prompt()` "Name?", "Ann", "edit text"). It
speaks Tab and Shift+Tab and echoes typing in its own words, VO+ArrowRight /
VO+ArrowLeft move its cursor over the title, message and buttons, VO+Space
presses the button it is on, and it speaks the page's focus again when the
dialog closes.

Activating a file upload button (`<input type="file">`: Enter or Space, or
a click) opens Windows' "Open" dialog. NVDA reads it ("Open", "dialog",
"File name:", "combo box", "blank"), and the action that opened it says it
is open. Until it closes it keeps every key: type the name of one of your
artifacts (a plain name, as `listArtifacts` lists them; for an input that
takes several files, each name in double quotes: `"a.txt" "b.txt"`) and
press Enter to upload it; Tab and Shift+Tab move between File name, Open and
Cancel; Escape or Alt+F4 cancels. A name that isn't an artifact gives Windows' "File
not found" message: Enter closes it, back in File name. When the dialog
closes NVDA speaks where focus is in the page again, then you hear what the
page did with the file. VoiceOver reads it as Chrome's open sheet on a
Mac, which has no title: "sheet", then the File name field in its words
("File name:", "list box pop-up", "combo box"); it speaks Tab and
Shift+Tab ("Open", "button"; "Cancel", "button"), echoes typing, says the
"File not found" message with its text, VO+ArrowRight / VO+ArrowLeft move
its cursor over the controls, VO+Space presses the button it is on, and it
speaks the page's focus again when the dialog closes. The Mac way to type
a path works too: `Meta+Shift+g` (Command+Shift+G) opens the "Go to the
folder:" field (VoiceOver says "sheet", "Go to the folder:", "edit text";
NVDA says nothing); type the artifact's name, press Enter (Return) to go
to it, which puts it in File name, then Enter again to upload it; Escape
closes that field. VoiceOver's words for the sheet are of low-medium
confidence (Apple prints none). A folder input
(`webkitdirectory`) opens a folder picker that is not simulated: nothing opens.

A focused element, when given, is a screen-reader view of where keyboard focus is: `role`
and `name` are what a screen reader announces it as (`name` is "" when it has
none), `nameSources` lists where its name could come from and which one won
(the others are `superseded`), `value` is its current value (what is typed in
it, the chosen option, a slider's number; absent when it has none), `text` is
its readable content, `description` is its accessible description (from
aria-describedby, aria-description or a title), fields such as `checked` ("true", "false" or "mixed"),
`pressed`, `selected`, `expanded`,
`disabled`, `required`, `invalid`, `level` and `hasPopup` are the states and
properties a screen reader announces, `aria` holds any other aria-* attributes
(e.g. `aria-current`), and for composite widgets (grid, listbox, menu, …)
`activeDescendant` is the item a screen reader announces as active. `context`
lists the landmarks, groups, lists, tables and dialogs it is inside, outermost
first (e.g. `main`, then `form` "Prefs", then `group` "Sort by"), which a
screen reader announces as focus moves into them. An element
with `ignored: true` is hidden from screen readers, so a screen reader
announces nothing for it; `ignoredReasons` says why.

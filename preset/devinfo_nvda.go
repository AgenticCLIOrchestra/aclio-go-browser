package preset

// NVDARoleName is the name of NVDA's role for fe (a member of NVDA's
// controlTypes.Role: "BUTTON", "LINK", "EDITABLETEXT", "TOGGLEBUTTON", …),
// as NVDA+F1's developer info logs it (NVDAObject._get_devInfo's
// "role: {self.role.name}"), from the same table NVDA's speech uses: how
// Chrome exposes each role to NVDA. "" when the table has no role for it.
func NVDARoleName(fe *FocusedElement) string {
	// A <figcaption> or <dl> has no ARIA role, but its Chromium role is
	// NVDA's CAPTION or LIST (roleOfNVDA).
	if fe == nil || (fe.Role == nil && fe.ChromeRole != "Figcaption" && fe.ChromeRole != "DescriptionList") {
		return ""
	}
	return roleOfNVDA(elementOf(fe)).kind
}

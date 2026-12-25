package domain

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"strings"
)

// LockedBrowser is Safe Exam Browser set up for one portal (0048). A page can check that it runs under exactly these
// settings: the browser derives a key from its settings file, and so can we.
// https://safeexambrowser.org/developer/seb-config-key.html
type LockedBrowser struct {
	// Portal is the web app of the school, such as https://app.example.sch.id, without a slash at the end.
	Portal string
}

type setting struct {
	key   string
	value any // string, bool or int
}

// settings are in alphabetical order, which the key needs. Names differ early, so ignoring case changes nothing.
func (b LockedBrowser) settings() []setting {
	return []setting{
		{"allowPreferencesWindow", false},
		{"allowQuit", false},
		{"allowScreenSharing", false},
		{"allowSpellCheck", false},
		{"allowVirtualMachine", false},
		{"browserWindowWebView", 3}, // the modern engine for every page: only that one tells a page its key
		{"enablePrintScreen", false},
		{"quitURL", b.Portal + "/my-children?seb=quit"}, // the way out, shown after handing in
		{"sendBrowserExamKey", true},
		{"startURL", b.Portal + "/my-children"},
	}
}

// Key is the Config Key: the hash of the settings as JSON without spaces or escapes.
func (b LockedBrowser) Key() string {
	parts := make([]string, 0, len(b.settings()))
	for _, s := range b.settings() {
		value := fmt.Sprint(s.value)
		if text, ok := s.value.(string); ok {
			value = `"` + text + `"`
		}
		parts = append(parts, `"`+s.key+`":`+value)
	}
	return hash("{" + strings.Join(parts, ",") + "}")
}

// Room is the address of one exam in the portal.
func (b LockedBrowser) Room(child, sitting string) string {
	return b.Portal + "/my-children/" + child + "/exams/" + sitting
}

// Proves tells whether the browser showed this page under our settings. Whoever has the file can work the proof out by
// hand, so it raises the bar and is no guarantee.
func (b LockedBrowser) Proves(page, proof string) bool {
	return subtle.ConstantTimeCompare([]byte(hash(page+b.Key())), []byte(strings.ToLower(proof))) == 1
}

func hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// File is what the browser opens: a property list, packed, marked as plain data, and packed again.
// https://safeexambrowser.org/developer/seb-file-format.html
func (b LockedBrowser) File() ([]byte, error) {
	var list bytes.Buffer
	list.WriteString(xml.Header + `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n<plist version=\"1.0\"><dict>")
	for _, s := range b.settings() {
		list.WriteString("<key>" + s.key + "</key>")
		switch v := s.value.(type) {
		case string:
			list.WriteString("<string>")
			if err := xml.EscapeText(&list, []byte(v)); err != nil {
				return nil, fmt.Errorf("write setting: %w", err)
			}
			list.WriteString("</string>")
		case bool:
			fmt.Fprintf(&list, "<%t/>", v)
		default:
			fmt.Fprintf(&list, "<integer>%d</integer>", v)
		}
	}
	list.WriteString("</dict></plist>\n")
	inner, err := pack(list.Bytes())
	if err != nil {
		return nil, err
	}
	return pack(append([]byte("plnd"), inner...))
}

func pack(data []byte) ([]byte, error) {
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	if _, err := w.Write(data); err != nil {
		return nil, fmt.Errorf("pack settings: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("pack settings: %w", err)
	}
	return out.Bytes(), nil
}

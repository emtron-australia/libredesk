package conversation

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	// Known tags only, so a plain address such as <david@example.com> stays intact.
	notificationHTMLTag      = regexp.MustCompile(`(?i)</?(?:a|abbr|b|blockquote|body|br|code|div|em|font|h[1-6]|head|html|i|img|li|ol|p|pre|script|span|strong|style|table|tbody|td|th|thead|tr|u|ul)\b[^>]*>`)
	notificationBlockBreak   = regexp.MustCompile(`(?i)<\s*/?\s*(?:br|p|div|li|tr|h[1-6]|blockquote|ul|ol|table|thead|tbody)\b[^>]*/?\s*>`)
	notificationAngleEmail   = regexp.MustCompile(`<[^<>\s]+@[^<>\s]+>`)
	notificationMarkdownLink = regexp.MustCompile(`\[([^\]]*)\]\(([^)]+)\)`)
	notificationURL          = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^\s<>"']+`)
	notificationBlankLines   = regexp.MustCompile(`\n{3,}`)
	notificationEmailStrip   = bluemonday.StrictPolicy()
)

// notificationPlainText turns customer text into a plain excerpt for agent email.
// Tags and link targets are removed, and remaining URLs are rewritten so a mail
// client does not turn them into clickable links.
func notificationPlainText(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return ""
	}
	text = stripNotificationHTML(text)
	text = notificationMarkdownLink.ReplaceAllString(text, "$1")
	return defangNotificationURLs(strings.TrimSpace(text))
}

func stripNotificationHTML(text string) string {
	if !notificationHTMLTag.MatchString(text) {
		return text
	}
	var emails []string
	protected := notificationAngleEmail.ReplaceAllStringFunc(text, func(addr string) string {
		emails = append(emails, addr)
		return fmt.Sprintf("\x00EMAIL%d\x00", len(emails)-1)
	})
	protected = notificationBlockBreak.ReplaceAllString(protected, "\n")
	plain := html.UnescapeString(notificationEmailStrip.Sanitize(protected))
	for i, addr := range emails {
		plain = strings.ReplaceAll(plain, fmt.Sprintf("\x00EMAIL%d\x00", i), addr)
	}
	plain = strings.ReplaceAll(plain, "\r\n", "\n")
	lines := strings.Split(plain, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	plain = notificationBlankLines.ReplaceAllString(strings.Join(lines, "\n"), "\n\n")
	return strings.TrimSpace(plain)
}

func defangNotificationURLs(text string) string {
	return notificationURL.ReplaceAllStringFunc(text, func(raw string) string {
		trimmed := strings.TrimRight(raw, ".,);]")
		suffix := raw[len(trimmed):]
		defanged := trimmed
		if i := strings.Index(strings.ToLower(defanged), "://"); i >= 0 {
			defanged = defanged[:i] + "[:]" + defanged[i+1:]
		}
		defanged = strings.ReplaceAll(defanged, ".", "[.]")
		return defanged + suffix
	})
}

func notificationEmailData(data map[string]any) {
	conversation, ok := data["Conversation"].(map[string]any)
	if !ok {
		return
	}
	if subject, ok := conversation["Subject"].(string); ok {
		conversation["Subject"] = notificationPlainText(subject)
	}
}

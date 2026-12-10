package kit

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

var allowedTags = map[string]struct{}{
	"p": {}, "div": {}, "br": {}, "strong": {}, "b": {}, "em": {}, "i": {}, "u": {}, "s": {}, "strike": {},
	"ul": {}, "ol": {}, "li": {}, "h1": {}, "h2": {}, "h3": {}, "h4": {}, "h5": {}, "h6": {},
	"blockquote": {}, "pre": {}, "code": {}, "hr": {}, "del": {},
	"table": {}, "thead": {}, "tbody": {}, "tr": {}, "th": {}, "td": {},
	"a": {}, "span": {}, "img": {},
}

var dropTags = map[string]struct{}{
	"script": {}, "style": {}, "iframe": {}, "object": {}, "embed": {}, "svg": {}, "math": {}, "template": {},
}

// SanitizeHTML 清洗富文本 HTML，只保留白名单标签和安全属性。
func SanitizeHTML(input string) string {
	doc, err := html.Parse(strings.NewReader(input))
	if err != nil {
		return ""
	}
	body := findBody(doc)
	if body == nil {
		return ""
	}
	sanitizeChildren(body)
	var b strings.Builder
	for child := body.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&b, child); err != nil {
			return ""
		}
	}
	return b.String()
}

func findBody(node *html.Node) *html.Node {
	if node.Type == html.ElementNode && strings.EqualFold(node.Data, "body") {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if body := findBody(child); body != nil {
			return body
		}
	}
	return nil
}

func sanitizeChildren(parent *html.Node) {
	for child := parent.FirstChild; child != nil; {
		next := child.NextSibling
		switch child.Type {
		case html.TextNode:
		case html.ElementNode:
			tag := strings.ToLower(child.Data)
			if _, drop := dropTags[tag]; drop {
				parent.RemoveChild(child)
				child = next
				continue
			}
			if _, allowed := allowedTags[tag]; !allowed {
				sanitizeChildren(child)
				for grandchild := child.FirstChild; grandchild != nil; {
					grandchildNext := grandchild.NextSibling
					child.RemoveChild(grandchild)
					parent.InsertBefore(grandchild, child)
					grandchild = grandchildNext
				}
				parent.RemoveChild(child)
				child = next
				continue
			}
			sanitizeAttributes(child)
			sanitizeChildren(child)
		default:
			parent.RemoveChild(child)
		}
		child = next
	}
}

func sanitizeAttributes(node *html.Node) {
	tag := strings.ToLower(node.Data)
	attrs := node.Attr[:0]
	for _, attr := range node.Attr {
		name := strings.ToLower(attr.Key)
		switch tag {
		case "a":
			if name == "href" {
				if safeLink(attr.Val) {
					attr.Val = strings.TrimSpace(attr.Val)
					attrs = append(attrs, attr)
				}
				continue
			}
			if name == "target" && (attr.Val == "_blank" || attr.Val == "_self") {
				attrs = append(attrs, attr)
			}
		case "img":
			if name == "src" && safeImage(attr.Val) {
				attrs = append(attrs, attr)
				continue
			}
			if name == "alt" {
				attrs = append(attrs, attr)
			}
		}
	}
	node.Attr = attrs
}

func safeLink(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	lower := strings.ToLower(value)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "#") || strings.HasPrefix(value, "/") {
		return true
	}
	parsed, err := url.Parse(value)
	return err == nil && parsed.Scheme == ""
}

func safeImage(value string) bool {
	value = strings.TrimSpace(value)
	lower := strings.ToLower(value)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(value, "/")
}

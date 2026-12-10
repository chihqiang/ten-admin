package kit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeHTML(t *testing.T) {
	input := `<p onclick="alert(1)">hello<script>alert(1)</script><a href="javascript:alert(1)">x</a><img src="javascript:alert(1)" onerror="x"><strong>ok</strong></p>`
	got := SanitizeHTML(input)
	assert.NotContains(t, got, "script")
	assert.NotContains(t, got, "onclick")
	assert.NotContains(t, got, "javascript:")
	assert.NotContains(t, got, "onerror")
	assert.Contains(t, got, "hello")
	assert.Contains(t, got, "<strong>ok</strong>")
}

func TestSanitizeHTMLLinksAndImages(t *testing.T) {
	got := SanitizeHTML(`<p><a href="https://example.com" target="_blank">link</a><img src="/uploads/a.png" alt="a"><img src="data:image/png;base64,x"></p>`)
	assert.Contains(t, got, `href="https://example.com"`)
	assert.Contains(t, got, `target="_blank"`)
	assert.Contains(t, got, `src="/uploads/a.png"`)
	assert.NotContains(t, got, "data:image")
}

func TestSanitizeHTMLMarkdownTags(t *testing.T) {
	input := `<h2>标题</h2><p><del>删除</del><code>inline</code></p><pre><code class="language-go">fmt.Println("x")</code></pre><hr><table><thead><tr><th>名称</th></tr></thead><tbody><tr><td>值</td></tr></tbody></table>`
	got := SanitizeHTML(input)
	assert.Contains(t, got, "<h2>标题</h2>")
	assert.Contains(t, got, "<del>删除</del>")
	assert.Contains(t, got, "<code>inline</code>")
	assert.Contains(t, got, "<pre><code")
	assert.Contains(t, got, "<hr")
	assert.Contains(t, got, "<table>")
	assert.Contains(t, got, "<th>名称</th>")
	assert.Contains(t, got, "<td>值</td>")
}

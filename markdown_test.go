package main

import (
	"strings"
	"testing"
)

func TestRenderMarkdownAcademicExtensions(t *testing.T) {
	md := `# Título

Texto con nota al pie.[^1] Y una nota inline.^[Nota directa]

[^1]: Contenido de la nota.

| a | b |
|---|---|
| 1 | 2 |

Ecuación: $x^2$ y H~2~O.

Pero el *texto* también.

3. empieza en tres
4. sigue
`
	out := renderMarkdown(md, "")

	for _, want := range []string{
		`class="footnote-ref"`,
		`class="footnotes"`,
		`Contenido de la nota.`,
		`Nota directa`,
		`class="footnote-return"`,
		`<table>`,
		`math`,
		`<sub>2</sub>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderMarkdownFootnoteLinksResolved(t *testing.T) {
	md := `Ver nota.[^n]

[^n]: Con [enlace](/destino).
`
	out := renderMarkdown(md, "https://example.com/blog/entrada/")
	if !strings.Contains(out, `href="https://example.com/destino"`) {
		t.Errorf("relative link in footnote not resolved:\n%s", out)
	}
	if !strings.Contains(out, `href="#fn:n"`) {
		t.Errorf("footnote anchor missing:\n%s", out)
	}
	if !strings.Contains(out, `id="fn:n"`) {
		t.Errorf("footnote item anchor missing:\n%s", out)
	}
	if !strings.Contains(out, `href="#fnref:n"`) {
		t.Errorf("footnote return link missing:\n%s", out)
	}
}

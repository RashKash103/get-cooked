package site

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/RashKash103/get-cooked/internal/expr"
	"github.com/RashKash103/get-cooked/internal/i18n"
	"github.com/RashKash103/get-cooked/internal/runtime"
)

// The functions in this file render the dynamic regions of a recipe page.
// web/src/ui/blocks.ts mirrors them exactly so the page can re-render when
// the reader changes servings or options. Keep the markup identical.

func esc(s string) string { return html.EscapeString(s) }

// fracRe matches a fraction built with the fraction slash (U+2044) in any
// script's digits ("١⁄٢").
var fracRe = regexp.MustCompile(`(\p{Nd}+)\x{200E}?\x{2044}(\p{Nd}+)(\x{200E}?)`)

// diagonalFractions sets the numerator raised and the denominator lowered so
// fractions read as fractions in any script, independent of font support.
// Mirrored by diagonalFractions in web/src/ui/blocks.ts.
func diagonalFractions(h string) string {
	return fracRe.ReplaceAllString(h, `<span class="frac"><sup>$1</sup>&#8260;<sub>$2</sub></span>$3`)
}

// RecipeURL builds the link to a recipe with optional state.
func RecipeURL(base, slug string, servings float64, options map[string]any) string {
	u := base + "recipes/" + slug + "/"
	var q []string
	if servings > 0 {
		q = append(q, "s="+expr.FormatNumber(servings))
	}
	keys := make([]string, 0, len(options))
	for k := range options {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		var v string
		switch x := options[k].(type) {
		case bool:
			v = "0"
			if x {
				v = "1"
			}
		case float64:
			v = expr.FormatNumber(x)
		default:
			v = fmt.Sprint(x)
		}
		q = append(q, "o."+url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	if len(q) > 0 {
		u += "?" + strings.Join(q, "&")
	}
	return u
}

func linkHref(base string, l *runtime.LinkM) string {
	return RecipeURL(base, l.Slug, l.Servings, l.Options)
}

func renderTimes(m *runtime.Model, cat *i18n.Catalog) string {
	var sb strings.Builder
	for _, t := range m.Times {
		cls := "time"
		if t.ID == "total" {
			cls = "time time-total"
		}
		fmt.Fprintf(&sb, `<div class="%s"><dt>%s</dt><dd>%s</dd></div>`, cls, esc(t.Label), esc(t.Text))
	}
	if m.Makes != nil {
		fmt.Fprintf(&sb, `<div class="time time-makes"><dt>%s</dt><dd>%s</dd></div>`, esc(cat.T("makes")), esc(m.Makes.String()))
	}
	return sb.String()
}

func renderEquipment(m *runtime.Model) string {
	var sb strings.Builder
	for _, e := range m.Equipment {
		sb.WriteString(`<li class="equip">` + esc(e.Name))
		if e.Note != "" {
			sb.WriteString(` <span class="equip-note">` + esc(e.Note) + `</span>`)
		}
		sb.WriteString(`</li>`)
	}
	return sb.String()
}

func renderIngredients(m *runtime.Model, base string, cat *i18n.Catalog) string {
	var sb strings.Builder
	for _, s := range m.Ingredients {
		sb.WriteString(`<section class="ing-section">`)
		if s.Title != "" {
			sb.WriteString(`<h3 class="ing-title">` + esc(s.Title) + `</h3>`)
		}
		sb.WriteString(`<ul class="ing-list">`)
		for _, it := range s.Items {
			fmt.Fprintf(&sb, `<li class="ing" data-id="%s"><label class="ing-label"><input type="checkbox" class="ing-check" data-id="%s"><span class="ing-text">`, esc(it.ID), esc(it.ID))
			if it.Q != nil {
				sb.WriteString(`<span class="qty">` + esc(it.Q.String()) + `</span>` + esc(it.J))
			}
			if it.Link != nil {
				fmt.Fprintf(&sb, `<a class="ing-name ing-link" href="%s">%s</a>`, esc(linkHref(base, it.Link)), esc(it.Name))
			} else {
				sb.WriteString(`<span class="ing-name">` + esc(it.Name) + `</span>`)
			}
			if it.Note != "" {
				sb.WriteString(`<span class="ing-note">, ` + esc(it.Note) + `</span>`)
			}
			if len(it.Uses) > 0 {
				parts := make([]string, len(it.Uses))
				for i, u := range it.Uses {
					parts[i] = esc(cat.T("uses", "q", u.Q, "n", cat.Num(fmt.Sprint(u.N))))
				}
				sb.WriteString(`<span class="ing-uses">` + strings.Join(parts, " · ") + `</span>`)
			}
			sb.WriteString(`</span></label>`)
			if it.Swap != "" {
				fmt.Fprintf(&sb, `<button type="button" class="swap-btn" data-swap="%s" aria-haspopup="dialog"><svg class="icon" aria-hidden="true"><use href="#i-swap"></use></svg>%s</button>`, esc(it.Swap), esc(cat.T("swap")))
			}
			sb.WriteString(`</li>`)
		}
		sb.WriteString(`</ul></section>`)
	}
	return sb.String()
}

func renderSegs(segs []runtime.Seg, base string, label string) string {
	var sb strings.Builder
	for _, s := range segs {
		switch s.T {
		case "ing":
			inner := ""
			if s.Q != "" {
				inner = `<span class="ref-q">` + esc(s.Q) + `</span>` + esc(s.J)
			}
			inner += esc(s.V)
			// The mention itself ticks the ingredient off; a recipe it links
			// to opens from the arrow beside it.
			fmt.Fprintf(&sb, `<span class="ref" data-ing="%s">%s</span>`, esc(s.ID), inner)
			if s.Link != nil {
				fmt.Fprintf(&sb, `<a class="ref-open" href="%s"><svg class="icon" aria-hidden="true"><use href="#i-arrow"></use></svg><span class="sr-only">%s</span></a>`, esc(linkHref(base, s.Link)), esc(s.V))
			}
		case "eq":
			sb.WriteString(`<span class="ref-eq">` + esc(s.V) + `</span>`)
		case "timer":
			max := ""
			if s.Max > 0 {
				max = fmt.Sprintf(` data-max="%s"`, expr.FormatNumber(s.Max))
			}
			fmt.Fprintf(&sb, `<button type="button" class="timer-chip" data-min="%s"%s data-label="%s"><svg class="icon" aria-hidden="true"><use href="#i-timer"></use></svg>%s</button>`,
				expr.FormatNumber(s.Min), max, esc(label), esc(s.V))
		default:
			sb.WriteString(esc(s.V))
		}
	}
	return sb.String()
}

func renderSteps(m *runtime.Model, base string, cat *i18n.Catalog) string {
	var sb strings.Builder
	for _, s := range m.Steps {
		sb.WriteString(`<section class="step-section">`)
		if s.Title != "" {
			sb.WriteString(`<h3 class="step-title">` + esc(s.Title) + `</h3>`)
		}
		sb.WriteString(`<ol class="step-list">`)
		for _, st := range s.Items {
			n := cat.Num(fmt.Sprint(st.N))
			label := cat.T("step", "n", n)
			fmt.Fprintf(&sb, `<li class="step" data-n="%d" data-k="%s"><button type="button" class="step-num" aria-label="%s">%s</button><div class="step-body"><p class="step-text">%s</p>`,
				st.N, esc(st.K), esc(cat.T("mark_done", "n", n)), n, renderSegs(st.Segs, base, label))
			if st.Note != "" {
				sb.WriteString(`<p class="step-note">` + esc(st.Note) + `</p>`)
			}
			if st.Image != "" {
				fmt.Fprintf(&sb, `<img class="step-img" src="%s" alt="" loading="lazy">`, esc(st.Image))
			}
			sb.WriteString(`</div></li>`)
		}
		sb.WriteString(`</ol></section>`)
	}
	return sb.String()
}

func renderNotes(m *runtime.Model, warnings bool) string {
	var sb strings.Builder
	icons := map[string]string{"warning": "i-alert", "tip": "i-sparkle", "info": "i-info"}
	for _, n := range m.Notes {
		if (n.Kind == "warning") != warnings {
			continue
		}
		fmt.Fprintf(&sb, `<aside class="note note-%s"><svg class="icon" aria-hidden="true"><use href="#%s"></use></svg><p>%s</p></aside>`,
			esc(n.Kind), icons[n.Kind], esc(n.Text))
	}
	return sb.String()
}

package recipe

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/RashKash103/get-cooked/internal/expr"
	"github.com/RashKash103/get-cooked/internal/tmpl"
)

// Includes: a recipe can bring in another recipe's ingredients and steps
// (a brown butter, a pie crust) at an amount of its own:
//
//	ingredients:
//	  - include: brown-butter
//	    amount: 6
//	    unit: tbsp          # measured against what it makes (optional)
//	    with: { toast: 4 }  # set its options and params
//	steps:
//	  - include: brown_butter   # where its steps go (default: first)
//	  - include: brown_butter.finish   # or one of its step sections
//
// The included recipe is compiled on its own (in the same language), then
// copied in with every id, option and var prefixed by the include's id
// ("brown_butter__butter"). Its `servings` and `scale` become vars computed
// from the amount, its options set with `with:` become vars, and the rest
// stay options the reader can change. The result is an ordinary compiled
// recipe, so both runtimes, conversions, swaps, the shopping list and
// exports need nothing special.

// IncludeSep joins an include's id to the ids it brings in.
const IncludeSep = "__"

type includeDraft struct {
	id     string
	prefix string
	it     *IngItem
	part   *Recipe
	loc    Loc
	title  string
	when   *expr.Expr
	bound  map[string]*expr.Expr // options and params set with `with:`
	eq     map[string]string     // its equipment id → id in this recipe
	keys   map[string]string     // its Ings keys → keys in this recipe
	placed map[int]bool          // its step sections placed so far
	rest   bool                  // `- include: id` placed the rest
}

// include resolves an `include:` ingredient entry (pass 1): it compiles the
// other recipe and declares the ingredient ids it brings in.
func (cc *cctx) include(it *IngItem, slug string) *includeDraft {
	l := cc.loc(it.Pos, 0)
	id := it.ID
	if id == "" {
		id = identFrom(it.Include)
	}
	if !idRe.MatchString(id) {
		cc.errAt(l, "include id %q must be lowercase letters, digits and underscores", id)
		return nil
	}
	if cc.includes[id] != nil || cc.ingIDs[id] {
		cc.errAt(l, "duplicate id %q; give the include an `id:` of its own", id)
		return nil
	}
	if cc.Include == nil {
		cc.errAt(l, "include: %q needs the rest of the site; validate or build the whole site", it.Include)
		return nil
	}
	chain := append(append([]string(nil), cc.Chain...), slug)
	for _, s := range chain {
		if s == it.Include {
			cc.errAt(l, "include: recipes include each other in a loop: %s → %s", strings.Join(chain, " → "), it.Include)
			return nil
		}
	}
	part, ds := cc.Include(it.Include, chain)
	if part == nil || ds.HasErrors() {
		msg := fmt.Sprintf("include: recipe %q not found", it.Include)
		if part != nil || len(ds) > 0 {
			msg = fmt.Sprintf("include: recipe %q has errors; fix it first", it.Include)
			for _, e := range ds {
				if !e.Warn {
					msg += fmt.Sprintf(" (%s:%d: %s)", filepath.Base(e.File), e.Line, e.Msg)
					break
				}
			}
		}
		cc.errAt(l, "%s", msg)
		return nil
	}
	d := &includeDraft{id: id, prefix: id + IncludeSep, it: it, part: part, loc: l, bound: map[string]*expr.Expr{}, eq: map[string]string{}, keys: map[string]string{}, placed: map[int]bool{}}
	d.title = cc.tr(it.Title)
	if d.title == "" {
		d.title = part.Title
	}
	for _, sec := range part.C.Ingredients {
		for _, ic := range sec.Items {
			cc.ingIDs[d.prefix+ic.ID] = true
			for _, sp := range ic.Split {
				if cc.parts[d.prefix+ic.ID] == nil {
					cc.parts[d.prefix+ic.ID] = map[string]bool{}
				}
				cc.parts[d.prefix+ic.ID][sp.ID] = true
			}
		}
	}
	for k := range part.C.Ings {
		nk := k
		if strings.HasPrefix(k, "@") && strings.Contains(k, ":") {
			nk = "@" + d.prefix + k[1:] // a per-recipe override
		}
		d.keys[k] = nk
	}
	cc.includes[id] = d
	cc.incOrder = append(cc.incOrder, d)
	return d
}

// includeSetup compiles each include's amount and `with:` (pass 2, once the
// recipe's own symbols are known) and adds its vars, options and equipment.
func (cc *cctx) includeSetup(comp *Compiled) {
	for _, d := range cc.incOrder {
		it, pc := d.it, d.part.C
		rn := d.renamer()
		d.when = cc.when(it.When)

		// with: its options and params.
		known := map[string]string{}
		for _, o := range pc.Options {
			known[o.ID] = "option"
		}
		for id := range d.part.Params {
			known[id] = "param"
		}
		for _, kv := range orderedPairs(&it.With) {
			id := kv[0].Value
			if known[id] == "" {
				names := make([]string, 0, len(known))
				for k := range known {
					names = append(names, k)
				}
				sort.Strings(names)
				msg := fmt.Sprintf("with.%s: recipe %q has no option or param %q", id, it.Include, id)
				if s := suggest(id, names); s != "" {
					msg += fmt.Sprintf(" (did you mean %q?)", s)
				}
				cc.errAt(cc.loc(kv[0].Line, kv[0].Column), "%s", msg)
				continue
			}
			var src Src
			if err := src.UnmarshalYAML(kv[1]); err != nil {
				cc.errAt(cc.loc(kv[0].Line, kv[0].Column), "with.%s must be an expression", id)
				continue
			}
			if e := cc.expr(src, "with."+id); e != nil {
				d.bound[id] = e
			}
		}
		for _, o := range pc.Options {
			if e := d.bound[o.ID]; e != nil {
				comp.Vars = append(comp.Vars, VarC{ID: d.prefix + o.ID, E: e, L: d.loc})
			}
		}

		// Its servings, from the amount; its scale from those.
		def := pc.Servings.Default
		servings := cc.includeServings(d)
		if servings == nil {
			continue
		}
		comp.Vars = append(comp.Vars, VarC{ID: d.prefix + "servings", E: &expr.Expr{Root: servings, Src: "servings of " + it.Include}, L: d.loc})
		scale := &expr.Expr{Root: binary("/", varNode(d.prefix+"servings"), numNode(def))}
		if pc.Scale != nil {
			scale = rn.expr(pc.Scale)
		}
		comp.Vars = append(comp.Vars, VarC{ID: d.prefix + "scale", E: scale, L: d.loc})

		// Its params and vars (in its dependency order).
		for _, v := range pc.Vars {
			if e := d.bound[v.ID]; e != nil {
				comp.Vars = append(comp.Vars, VarC{ID: d.prefix + v.ID, E: e, L: d.loc})
				continue
			}
			comp.Vars = append(comp.Vars, VarC{ID: d.prefix + v.ID, E: rn.expr(v.E), L: v.L})
		}

		// Options it doesn't set stay the reader's to change.
		for _, o := range pc.Options {
			if d.bound[o.ID] != nil {
				continue
			}
			oc := o
			oc.ID = d.prefix + o.ID
			oc.When = and(d.when, rn.expr(o.When))
			if o.Swap != "" {
				oc.Swap = d.prefix + o.Swap
			}
			comp.Options = append(comp.Options, oc)
		}

		// Equipment: the same piece (by name) is listed once.
		have := map[string]string{}
		for _, e := range comp.Equipment {
			if e.When == nil && e.Name.IsStatic() {
				have[strings.ToLower(e.Name.String())] = e.ID
			}
		}
		for _, e := range pc.Equipment {
			if e.When == nil && e.Name.IsStatic() {
				if id, ok := have[strings.ToLower(e.Name.String())]; ok {
					d.eq[e.ID] = id
					continue
				}
			}
			d.eq[e.ID] = d.prefix + e.ID
		}
		rn = d.renamer()
		for _, e := range pc.Equipment {
			if d.eq[e.ID] != d.prefix+e.ID {
				continue
			}
			comp.Equipment = append(comp.Equipment, EquipC{ID: d.eq[e.ID], When: and(d.when, rn.expr(e.When)), Name: rn.tmpl(e.Name), Note: rn.tmpl(e.Note), L: e.L})
		}
	}
}

// includeServings is the included recipe's servings, from the include's
// amount: in its servings unit, or measured against what it makes.
func (cc *cctx) includeServings(d *includeDraft) *expr.Node {
	it, pc := d.it, d.part.C
	def := pc.Servings.Default
	scaled := it.Scale == nil || *it.Scale
	var amount *expr.Node
	switch {
	case !it.Amount.Set && it.Unit != "":
		cc.errAt(d.loc, "include: give an `amount:` with `unit:`")
		return nil
	case !it.Amount.Set:
		amount = numNode(def)
		if scaled {
			amount = binary("*", amount, varNode("scale"))
		}
	case it.Amount.Hi != nil:
		cc.errAt(d.loc, "include: the amount can't be a range")
		return nil
	default:
		a := cc.amountC(it.Amount.Src, it.Scale)
		if a == nil {
			return nil
		}
		switch {
		case a.E != nil:
			amount = a.E.Root
		case a.S:
			amount = binary("*", numNode(*a.N), varNode("scale"))
		default:
			amount = numNode(*a.N)
		}
	}
	if it.Unit == "" {
		return amount
	}
	m := pc.Makes
	if m == nil {
		cc.errAt(d.loc, "include: recipe %q doesn't say what it makes, so it can't be measured in %s; add `makes:` to it or give the amount in its %s", it.Include, it.Unit, pc.Servings.Other)
		return nil
	}
	u, ok := cc.Units.Lookup(it.Unit)
	if !ok {
		cc.errAt(d.loc, "include: unknown unit %q", it.Unit)
		return nil
	}
	f, ok := cc.Units.Convert(1, u.ID, m.Unit, pc.Ings[m.Key])
	if !ok {
		cc.errAt(d.loc, "include: %s can't be converted to %s (what %q makes is measured in %s); add a density or weight to its `makes:`", unitName(cc.Units, u.ID), unitName(cc.Units, m.Unit), it.Include, m.Unit)
		return nil
	}
	// amount (in unit) × f (makes units per unit) ÷ makes per serving.
	return binary("*", amount, numNode(f*def/m.Amount))
}

// includeIngredients adds an include's ingredient sections.
func (cc *cctx) includeIngredients(comp *Compiled, d *includeDraft, r *Recipe) {
	rn := d.renamer()
	for i, sec := range d.part.C.Ingredients {
		sc := IngSectionC{Title: sec.Title, When: and(d.when, rn.expr(sec.When)), L: sec.L, Items: []IngC{}}
		if sc.Title == "" || i == 0 && len(d.part.C.Ingredients) == 1 {
			sc.Title = d.title
		}
		for _, ic := range sec.Items {
			c := ic
			c.ID = d.prefix + ic.ID
			c.Ref = d.key(ic.Ref)
			c.Amount = rn.amount(ic.Amount)
			c.When = rn.expr(ic.When)
			c.Note = rn.tmpl(ic.Note)
			if ic.Swap != "" {
				c.Swap = d.prefix + ic.Swap
			}
			c.Split = nil
			for _, sp := range ic.Split {
				c.Split = append(c.Split, SplitC{ID: sp.ID, A: *rn.amount(&sp.A)})
			}
			if ic.Recipe != nil {
				ref := *ic.Recipe
				ref.Key = d.key(ref.Key)
				ref.With = nil
				for _, w := range ic.Recipe.With {
					ref.With = append(ref.With, WithC{ID: w.ID, Type: w.Type, E: rn.expr(w.E)})
				}
				c.Recipe = &ref
			}
			sc.Items = append(sc.Items, c)
			if cat, ok := d.part.IngCategories[ic.ID]; ok {
				r.IngCategories[c.ID] = cat
			}
		}
		comp.Ingredients = append(comp.Ingredients, sc)
	}
}

// includeSteps returns the include's step sections that aren't placed yet
// and pick accepts (by index), marking them placed.
func (cc *cctx) includeSteps(d *includeDraft, pick func(i int, sec StepSectionC) bool) []StepSectionC {
	rn := d.renamer()
	var out []StepSectionC
	for i, sec := range d.part.C.Steps {
		if d.placed[i] || !pick(i, sec) {
			continue
		}
		d.placed[i] = true
		sc := StepSectionC{Title: sec.Title, When: and(d.when, rn.expr(sec.When)), L: sec.L, Items: []StepC{}}
		if sc.Title == "" {
			sc.Title = d.title
		}
		for _, st := range sec.Items {
			img := st.Image
			if img != "" && !strings.Contains(img, "://") && !filepath.IsAbs(img) {
				if abs, err := filepath.Abs(filepath.Join(filepath.Dir(d.part.Path), img)); err == nil {
					img = abs // its folder, not this recipe's
				}
			}
			id := st.ID
			if id != "" {
				id = d.prefix + id
			}
			sc.Items = append(sc.Items, StepC{ID: id, When: rn.expr(st.When), Text: rn.tmpl(st.Text), Note: rn.tmpl(st.Note), Image: img, L: st.L})
		}
		out = append(out, sc)
	}
	return out
}

// placeInclude handles `- include: id` (the sections not placed by name)
// and `- include: id.section` (one section) in steps.
func (cc *cctx) placeInclude(ref string, named map[string]bool, l Loc) []StepSectionC {
	id, sec, _ := strings.Cut(ref, ".")
	d := cc.includes[id]
	if d == nil {
		msg := fmt.Sprintf("include: %q isn't an include in `ingredients:`", id)
		ids := make([]string, 0, len(cc.includes))
		for k := range cc.includes {
			ids = append(ids, k)
		}
		sort.Strings(ids)
		if s := suggest(id, ids); s != "" {
			msg += fmt.Sprintf(" (did you mean %q?)", s)
		}
		cc.errAt(l, "%s", msg)
		return nil
	}
	if sec == "" {
		if d.rest {
			cc.errAt(l, "include: the steps of %q are already placed", id)
			return nil
		}
		d.rest = true
		return cc.includeSteps(d, func(_ int, s StepSectionC) bool { return s.ID == "" || !named[id+"."+s.ID] })
	}
	var ids []string
	found := -1
	for i, s := range d.part.C.Steps {
		if s.ID != "" {
			ids = append(ids, s.ID)
		}
		if s.ID == sec && found < 0 {
			found = i
		}
	}
	switch {
	case found < 0:
		msg := fmt.Sprintf("include: %q has no step section %q", d.it.Include, sec)
		if s := suggest(sec, ids); s != "" {
			msg += fmt.Sprintf(" (did you mean %q?)", id+"."+s)
		} else if len(ids) > 0 {
			msg += fmt.Sprintf(" (it has: %s)", strings.Join(ids, ", "))
		} else {
			msg += " (its steps have no sections; place them all with `- include: " + id + "`)"
		}
		cc.errAt(l, "%s", msg)
		return nil
	case d.placed[found]:
		cc.errAt(l, "include: the %q steps of %q are already placed", sec, id)
		return nil
	}
	return cc.includeSteps(d, func(i int, _ StepSectionC) bool { return i == found })
}

// includeRest adds the includes' notes and conversion info, and puts the
// steps of includes that weren't placed before the recipe's own.
func (cc *cctx) includeRest(comp *Compiled) {
	var first []StepSectionC
	for _, d := range cc.incOrder {
		rn := d.renamer()
		first = append(first, cc.includeSteps(d, func(int, StepSectionC) bool { return true })...)
		for _, n := range d.part.C.Notes {
			comp.Notes = append(comp.Notes, NoteC{When: and(d.when, rn.expr(n.When)), Kind: n.Kind, Text: rn.tmpl(n.Text), L: n.L})
		}
		for k, info := range d.part.C.Ings {
			if _, ok := comp.Ings[d.keys[k]]; !ok {
				comp.Ings[d.keys[k]] = info
			}
		}
	}
	if len(first) > 0 {
		comp.Steps = append(first, comp.Steps...)
	}
}

func (d *includeDraft) key(k string) string {
	if nk, ok := d.keys[k]; ok {
		return nk
	}
	return k
}

func (d *includeDraft) renamer() *renamer {
	return &renamer{prefix: d.prefix, base: d.part.C.Servings.Default, eq: d.eq}
}

// renamer copies an included recipe's expressions and text into the
// including recipe's namespace.
type renamer struct {
	prefix string
	base   float64           // its default servings (base_servings)
	eq     map[string]string // its equipment id → id here
}

func (rn *renamer) node(n *expr.Node) *expr.Node {
	if n == nil {
		return nil
	}
	c := *n
	if n.Op == expr.OpVar {
		switch n.Name {
		case "metric":
		case "base_servings":
			return numNode(rn.base)
		default: // servings, scale, options, params and vars
			c.Name = rn.prefix + n.Name
		}
		return &c
	}
	c.Args = make([]*expr.Node, len(n.Args))
	for i, a := range n.Args {
		c.Args[i] = rn.node(a)
	}
	return &c
}

func (rn *renamer) expr(e *expr.Expr) *expr.Expr {
	if e == nil {
		return nil
	}
	return &expr.Expr{Root: rn.node(e.Root), Src: e.Src}
}

func (rn *renamer) tmpl(t tmpl.Template) tmpl.Template {
	if t == nil {
		return nil
	}
	out := make(tmpl.Template, len(t))
	for i, s := range t {
		c := s
		c.Expr = rn.expr(s.Expr)
		c.Hi = rn.expr(s.Hi)
		c.Args = append([]string(nil), s.Args...)
		switch s.Kind {
		case tmpl.KIng:
			c.ID = rn.prefix + s.ID
		case tmpl.KEquip:
			if id, ok := rn.eq[s.ID]; ok {
				c.ID = id
			} else {
				c.ID = rn.prefix + s.ID
			}
		}
		c.Branches = nil
		for _, b := range s.Branches {
			c.Branches = append(c.Branches, tmpl.Branch{Cond: rn.expr(b.Cond), Body: rn.tmpl(b.Body)})
		}
		c.Else = rn.tmpl(s.Else)
		out[i] = c
	}
	return out
}

// amount copies an amount; numbers that scale now scale with the include.
func (rn *renamer) amount(a *AmountC) *AmountC {
	if a == nil {
		return nil
	}
	c := &AmountC{Hi: rn.amount(a.Hi)}
	switch {
	case a.E != nil:
		c.E = rn.expr(a.E)
	case a.N != nil && a.S:
		c.E = &expr.Expr{Root: binary("*", numNode(*a.N), varNode(rn.prefix+"scale"))}
	case a.N != nil:
		n := *a.N
		c.N = &n
	}
	return c
}

func numNode(v float64) *expr.Node { return &expr.Node{Op: expr.OpNum, Num: v, Pos: -1} }
func varNode(name string) *expr.Node {
	return &expr.Node{Op: expr.OpVar, Name: name, Pos: -1}
}
func binary(op string, a, b *expr.Node) *expr.Node {
	return &expr.Node{Op: op, Args: []*expr.Node{a, b}, Pos: -1}
}

// and joins two conditions (either may be nil).
func and(a, b *expr.Expr) *expr.Expr {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return &expr.Expr{Root: binary("&&", a.Root, b.Root)}
}

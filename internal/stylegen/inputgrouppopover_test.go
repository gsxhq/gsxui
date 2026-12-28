package stylegen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestInputGroupStateHooksGuardNestedPopovers pins upstream db0811d's
// nested-popover guard onto .gsxui-recipe-input-group in EVERY authored style.
//
// InputGroup reads its focus, invalid and disabled state off its own subtree
// with :has(). gsxui reaches the top layer through the native popover API, and
// showPopover() promotes an element for PAINT only — it never moves it in the
// DOM — so every popover-based part this port ships stays a descendant of
// wherever it was authored. Put a <ui.DropdownMenu> in an <ui.InputGroupAddon>
// and one `<ui.DropdownMenuItem disabled>` inside that (closed) menu used to
// dim the whole group, because `has-disabled:` is unqualified. Upstream hit the
// same bug through its ui-sdk base, which renders popups in place, and fixed it
// by gating each STATE hook behind `[&:not(:has([popover]_<hook>))]`.
//
// The assertion is structural rather than a value pin: for each state hook,
// every token carrying it must also carry the matching guard. That survives a
// future re-port or a per-style value change, and fails the moment a token is
// re-added without its guard. See docs/jsx-parity.md's "## input-group".
func TestInputGroupStateHooksGuardNestedPopovers(t *testing.T) {
	t.Parallel()

	// hook is the outer :has() variant as it appears in the recipe; guard is
	// the inner exclusion it must be paired with. Upstream pairs each hook
	// with a guard repeating that hook's OWN inner selector, so a popup's
	// field is excluded while the group's own field still matches.
	hooks := []struct{ hook, guard string }{
		{
			hook:  "has-[[data-gsxui-slot-input-group-control]:focus-visible]:",
			guard: "[&:not(:has([popover]_[data-gsxui-slot-input-group-control]:focus-visible))]:",
		},
		{
			hook:  "has-[[aria-invalid=true]]:",
			guard: "[&:not(:has([popover]_[aria-invalid=true]))]:",
		},
		{
			hook:  "has-disabled:",
			guard: "[&:not(:has([popover]_:disabled))]:",
		},
	}

	root := repoRoot(t)
	styles, err := styleNames(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(styles) < 2 {
		t.Fatalf("styleNames() = %q — this test needs more than one style to mean anything", styles)
	}

	rule := regexp.MustCompile(`(?s)\.gsxui-recipe-input-group\s*\{\s*@apply\s+([^;]+);`)
	for _, style := range styles {
		path := filepath.Join(root, "registry", "styles", style, "input-group.css")
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := rule.FindSubmatch(src)
		if m == nil {
			t.Fatalf("%s: no .gsxui-recipe-input-group rule found", filepath.ToSlash(path))
		}
		tokens := strings.Fields(string(m[1]))

		seen := 0
		for _, token := range tokens {
			for _, h := range hooks {
				// Match the hook at the start of the token, with or without a
				// leading dark: — those are the only two spellings the 8 sheets
				// use, and both need the guard.
				body, ok := strings.CutPrefix(token, h.hook)
				if !ok {
					if body, ok = strings.CutPrefix(token, "dark:"+h.hook); !ok {
						continue
					}
				}
				seen++
				if !strings.HasPrefix(body, h.guard) {
					t.Errorf("%s: %q applies state hook %q without the nested-popover guard %q — "+
						"a [popover] descendant's field will restyle the group (upstream db0811d)",
						style, token, h.hook, h.guard)
				}
				break
			}
		}
		// Every style's rule carries at least the focus-visible and
		// aria-invalid hooks; a style with none at all would pass the loop
		// above vacuously.
		if seen == 0 {
			t.Errorf("%s: .gsxui-recipe-input-group carries none of the state hooks this test guards — "+
				"either the rule was renamed or the hooks were dropped", style)
		}
	}
}

package port

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/gsxhq/gsxui/internal/recipe"
)

// ignoredSections are upstream MARK sections with no gsxui component
// counterpart at all: seven blocks belong to an AI-chat/composer surface
// gsxui doesn't ship (Bubble, Attachment, Marker, Questionnaire, Message
// Scroller, Message), and one is a translucent-menu variant (Menu
// Translucent). "React Aria" is an eighth: its 30 rules are all
// `-aria`-suffixed duplicates of rules that already live in their own
// component's section — Ignored's suffix check would catch every one of
// them individually, but excluding the whole section here means a stray
// non-`-aria` class landing in it by accident can never slip through as a
// fabricated component.
//
// "Chart" was a ninth entry through Task 5: the shape declared only its
// root and legend slots, so the "MARK: Chart" section's one rule
// (.cn-chart-tooltip) — entirely about the tooltip part — had nothing
// valid to map onto. Task 6 gives chart a real "tooltip" slot
// (registry/canonical/shapes/chart.go) with a component that renders it
// (ChartTooltipTemplate, registry/canonical/chart.gsx), so "Chart" is
// un-ignored here and the porter maps .cn-chart-tooltip for real, the same
// as every other single-rule section (default lowercase-and-hyphenate
// derivation: "Chart" -> "chart", verified by TestSectionComponent).
var ignoredSections = map[string]bool{
	"React Aria":       true,
	"Menu Translucent": true,
	"Bubble":           true,
	"Attachment":       true,
	"Marker":           true,
	"Questionnaire":    true,
	"Message Scroller": true,
	"Message":          true,
}

// sectionComponentOverrides are declared exceptions to the default
// lowercase-and-hyphenate MARK-name derivation. Verified against the full
// 54-component survey (dossier §6): "Radio Group" is the ONLY override
// across all 54 — default derivation would produce "radio-group", but
// registry/canonical/shapes/radio.go names the shape "radio" (a single
// native <input type="radio"> root slot; "group" describes the surrounding
// ui.RadioGroup composition, not this shape).
var sectionComponentOverrides = map[string]string{
	"Radio Group": "radio",
}

// SectionComponent maps an upstream MARK name to a gsxui component name.
// Returns ok=false for sections we deliberately ignore: the synthetic ""
// section (rules appearing before any MARK comment — never a component) and
// the ignoredSections table above.
func SectionComponent(mark string) (component string, ok bool) {
	if mark == "" || ignoredSections[mark] {
		return "", false
	}
	if override, has := sectionComponentOverrides[mark]; has {
		return override, true
	}
	return strings.ToLower(strings.ReplaceAll(mark, " ", "-")), true
}

// Ignored reports classes skipped by policy: the per-BASE shadow rules.
// Upstream's 8 style sheets are shared by every base in
// apps/v4/registry/bases/ (radix, base, aria, ui-sdk), and a base whose
// primitives expose a different attribute vocabulary gets a suffixed
// DUPLICATE of a rule that already exists unsuffixed for the others. Those
// duplicates carry no information the primary rule doesn't already have, so
// the porter skips them by suffix. Two families exist:
//
//   - "-aria" (React Aria): restates a component's primary rules under
//     React Aria's own data-* vocabulary (data-selected instead of
//     data-checked, and so on) rather than Tailwind's native
//     data-[attr=value] arbitrary variant. Appears both inline within a
//     component's own MARK section (e.g. Select's cn-select-value-aria,
//     cn-select-item-aria, cn-select-empty-aria) and in the trailing
//     "React Aria" section (already excluded by SectionComponent above).
//
//   - "-ui-sdk" (UI SDK, added upstream 2026-12 in 05e7346 "feat: add UI SDK
//     as a base"): restates rules for the ui-sdk base, whose popups render
//     IN PLACE rather than in a portal and whose highlight vocabulary is
//     data-highlighted instead of data-focused. Covers
//     cn-command-item-ui-sdk and cn-command-shortcut-ui-sdk (data-focused ->
//     data-highlighted), cn-button-group-orientation-{horizontal,vertical}-
//     ui-sdk (the unsuffixed end-child corner selector plus a :not([popover])
//     arm, so an in-place popup child isn't mistaken for the row's end), and
//     cn-tabs-trigger-ui-sdk. gsxui follows the radix base (## upstream style
//     pin), so every one of these has an unsuffixed counterpart this port
//     already carries.
//
// Matching by suffix catches both families regardless of which section a
// rule physically lives in.
func Ignored(class string) bool {
	return strings.HasSuffix(class, "-aria") || strings.HasSuffix(class, "-ui-sdk")
}

// styleInvariantComponents take the same recipe in every style: no upstream
// MARK section exists for them in any of the 8 style-<name>.css files, so
// they stay hand-authored residue outside the porter's reach entirely (spec
// §4.4). Confirmed against dossier §6: aspect-ratio, collapsible, spinner
// and toaster are the only 4 of the original 54 canonical shapes with no
// upstream section at all.
//
// "chart" was a fifth entry through Task 5, for a different reason: unlike
// the original 4, upstream DOES have a "MARK: Chart" section — it was just
// entirely about the tooltip part, which chart's shape didn't declare yet,
// so every style's chart.css was genuinely identical (root + legend, both
// hand-authored from templui's own classes, no MARK section for either).
// Task 6 gives chart a real "tooltip" slot with a genuinely per-style
// recipe (registry/styles/<style>/chart.css's new .gsxui-recipe-chart-
// tooltip rule, sourced from .cn-chart-tooltip) — chart is no longer
// style-invariant, so it is removed here, alongside un-ignoring "Chart"
// above, together as that comment anticipated.
var styleInvariantComponents = map[string]bool{
	"aspect-ratio": true,
	"collapsible":  true,
	"spinner":      true,
	"toaster":      true,
}

// StyleInvariant reports whether component takes the same recipe in every
// style.
func StyleInvariant(component string) bool {
	return styleInvariantComponents[component]
}

// missingSectionAllowed declares (component, style) pairs where upstream's
// style-<name>.css genuinely has no MARK section at all for component —
// unlike styleInvariantComponents (no section in ANY of the 8 styles),
// these are per-style holes: confirmed by grep across all 8 style files,
// Carousel has a real, distinct MARK section in vega/nova/maia/mira/luma/
// rhea but none in lyra or sera. Run treats a declared pair exactly like a
// StyleInvariant component for that one style: the section is empty, and
// Transform's existing fallback policy carries the whole recipe from nova.
// Every OTHER (component, style) pair with no section is still the hard
// error it always was — this table is for confirmed upstream omissions,
// not a way to silence a real mapping-table gap.
var missingSectionAllowed = map[string]map[string]bool{
	"carousel": {"lyra": true, "sera": true},
}

// missingSectionExpected reports whether upstream is known to omit
// component's MARK section entirely under style.
func missingSectionExpected(component, style string) bool {
	return missingSectionAllowed[component][style]
}

// slotOverride is a declared exception to the default class→slot
// derivation: either a fixed target slot (ok=true) or an explicit "this
// upstream class has no gsxui slot" (ok=false). Either way it is a REVIEWED
// decision, not a fallthrough: Transform's unmapped reporting only surfaces
// classes that hit no table entry at all (an unrecognized stray — real
// signal), never a class this table explicitly routed nowhere on purpose
// (silentNonMapping) — matching dossier §4.3's "explicitly ignored, listed
// [in this table, in review,] not silently dropped [from review]".
//
// variant, when set alongside ok=true, is inserted as an extra Tailwind
// variant immediately before each contributed utility's own base utility
// (see insertVariant) — the mechanism the overlay→content fusions below need:
// upstream's separate overlay rule targets a real DOM node, but gsxui's
// native <dialog> paints the same backdrop as ::backdrop, a PSEUDO-ELEMENT of
// dialog-content, so a plain slot-rename would apply the overlay's
// `bg-black/80` to the dialog BOX itself, not its backdrop — visibly wrong,
// and (for alert-dialog specifically, see below) also a real Tailwind
// conflict once merged against the box's own background utility.
// variants generalizes variant to MORE than one inserted prefix: Slider's
// thumb/track need their one upstream rule fused onto root under BOTH
// vendor pseudo-elements (`[&::-webkit-slider-thumb]:`/
// `[&::-moz-range-thumb]:`), not just one, since the two browser engines
// never share a selector. When set, it wins over variant entirely (Transform
// emits the rule's utilities once per entry in variants, never additionally
// under the singular variant field) — the two are never both set on the
// same entry.
type slotOverride struct {
	slot     string
	ok       bool
	variant  string
	variants []string
	extra    []string
}

// slotOverrides holds per-component exceptions to the default class→slot
// derivation, keyed by [component][upstream class]. "At minimum" per the
// plan: select's native-popover scroll buttons have no gsxui slot at all
// (the browser handles overflow scrolling on its own — no JS needed), and
// three of the four native-<dialog>-backed compound components fuse
// upstream's separate overlay rule onto their content slot's ::backdrop.
//
// alert-dialog is the one exception: registry/canonical/shapes/alert-dialog.go
// documents that AlertDialogContent composes <ui.DialogContent> directly, so
// it inherits Dialog's own ::backdrop chrome by GSX composition and never
// declares any backdrop styling of its own (confirmed:
// registry/styles/nova/alert-dialog.css's content rule carries only the
// max-w-* narrowing, nothing backdrop-shaped). Naively fusing
// cn-alert-dialog-overlay onto alert-dialog's content slot anyway landed
// bg-black/80 next to content's own bg-popover on the SAME rule — two
// background utilities CheckConflicts correctly flagged as a real Tailwind
// conflict (merge.Merge collapses to one, "superseded"). Its overlay is
// dropped as a silent non-mapping instead: not a gap, upstream's Alert
// Dialog and Dialog sections are simply redundant here by design.
var slotOverrides = map[string]map[string]slotOverride{
	"select": {
		// Native popover: no JS scroll buttons to style.
		"cn-select-scroll-up-button":   {ok: false},
		"cn-select-scroll-down-button": {ok: false},
		// gsxui's SelectTrigger paints its icon via an arbitrary `[&_svg]:`
		// descendant selector on the trigger rule itself (see
		// registry/styles/nova/select.css), not a separate icon element/slot
		// — there is nowhere for a standalone trigger-icon rule to land.
		"cn-select-trigger-icon": {ok: false},
		// RTL-logical slide-in variants for a directional popover-open
		// animation gsxui's select doesn't implement: nova's content rule
		// uses a plain fade+scale transition with no per-side slide at all
		// (a pre-porter design choice, not a porter gap).
		"cn-select-content-logical": {ok: false},
		// Select's shape doc comment names select-group explicitly: "carries
		// no accessor — nothing to migrate."
		"cn-select-group": {ok: false},
	},
	"dialog": {
		// Native <dialog>'s ::backdrop is part of dialog-content; upstream's
		// separate overlay rule's utilities land on the content rule's own
		// ::backdrop, matching registry/styles/nova/dialog.css's existing
		// `backdrop:*` utilities exactly.
		"cn-dialog-overlay": {slot: "content", ok: true, variant: "backdrop"},
		// Upstream spells the close button's own rule "cn-dialog-close";
		// gsxui's shape calls the same slot "close-button" (paired with a
		// separate "close-icon"). Same concept (registry/styles/nova/dialog.css's
		// close-button rule is also absolute-positioned chrome), different name.
		"cn-dialog-close": {slot: "close-button", ok: true},
		// Upstream centers dialog-content not via style-<name>.css but via
		// apps/v4/registry/bases/radix/ui/dialog.tsx's own className string
		// on DialogContent, outside style-<name>.css's read scope entirely
		// (same class of gap as button's cva() base string above). Preflight
		// zeroes the `margin` the UA's `dialog:modal { margin: auto }` relies
		// on to center a native <dialog>, so without an explicit
		// fixed/inset-centering rule the dialog opens pinned to the
		// scrollport's top-left corner. slot stays "content" (SlotFor's own
		// default derivation for this class) purely so extra appends to,
		// rather than replaces, the animation/sizing utilities upstream's
		// style-<name>.css DOES contribute for this rule.
		"cn-dialog-content": {slot: "content", ok: true, extra: []string{
			"fixed", "z-50", "top-1/2", "left-1/2", "w-full",
			"-translate-x-1/2", "-translate-y-1/2",
		}},
	},
	"alert-dialog": {
		// See the package doc comment above slotOverrides: composes
		// DialogContent, inherits its ::backdrop, declares none of its own.
		"cn-alert-dialog-overlay": {ok: false},
		// AlertDialog adds an icon/image "media" area shadcn's upstream
		// design ships that gsxui's shape (registry/canonical/shapes/alert-dialog.go:
		// content/header/footer/title/description only) doesn't declare at
		// all — a missing feature, not a naming gap.
		"cn-alert-dialog-media": {ok: false},
		// Same centering gap as "cn-dialog-content" above: AlertDialogContent
		// composes <ui.DialogContent> (see the package doc comment), but
		// upstream's own alert-dialog.tsx wraps a separate Radix
		// AlertDialogContent that carries the identical fixed/centered
		// className directly, also outside style-<name>.css. Without it,
		// alert-dialog opens pinned top-left exactly like dialog.
		"cn-alert-dialog-content": {slot: "content", ok: true, extra: []string{
			"fixed", "z-50", "top-1/2", "left-1/2", "w-full",
			"-translate-x-1/2", "-translate-y-1/2",
		}},
	},
	"drawer": {
		"cn-drawer-overlay": {slot: "content", ok: true, variant: "backdrop"},
		// Vaul's real Drawer renders a "popup" wrapper INSIDE content with
		// swipe-gesture support (group-data-[swipe-axis]/[swipe-direction]);
		// gsxui's simpler native-<dialog>-based Drawer
		// (registry/canonical/shapes/drawer.go) has no popup/swipe-handle
		// concept and no swipe gestures at all — a permanent structural
		// difference. cn-drawer-header-base/-footer-base are a "base" (no
		// bottom padding) drawer-style variant gsxui doesn't distinguish
		// from its one header/footer.
		"cn-drawer-popup":        {ok: false},
		"cn-drawer-swipe-handle": {ok: false},
		"cn-drawer-header-base":  {ok: false},
		"cn-drawer-footer-base":  {ok: false},
	},
	"sheet": {
		"cn-sheet-overlay": {slot: "content", ok: true, variant: "backdrop"},
		// Same naming mismatch as dialog's cn-dialog-close above.
		"cn-sheet-close": {slot: "close-button", ok: true},
	},
	// Accordion's root maps like Button's: the per-style `.cn-accordion` rule
	// (present in luma/maia/mira/rhea only — `overflow-hidden rounded-2xl
	// border`, mira's `rounded-md`; the other four style sheets have no such
	// rule) PLUS the style-invariant base string the shared Radix component
	// hardcodes alongside the class (apps/v4/registry/bases/radix/ui/
	// accordion.tsx: "cn-accordion flex w-full flex-col"). This entry used to
	// read {ok: false} — "the root element is purely structural" — which was
	// confirmed against registry/styles/nova/accordion.css alone and is only
	// nova's truth; it dropped four styles' outer frame and all eight styles'
	// flex column. The four styles with no `.cn-accordion` rule get the base
	// string through Transform's ordinary nova fallback, so every style ends
	// up with a root rule.
	//
	// AccordionContent's inner div takes its own `extra` from the same base
	// file ("cn-accordion-content-inner h-(--radix-accordion-content-height)
	// [&_a]:underline [&_a]:underline-offset-3 [&_a]:hover:text-foreground
	// [&_p:not(:last-child)]:mb-4"). Only the Radix measured-height variable
	// is dropped — this port animates through `::details-content` and has no
	// `--radix-accordion-content-height` to read (see the accordion ledger's
	// CSS-only-animation MECHANISM). The link and paragraph rules are prose
	// styling for whatever the caller puts inside the panel, style-invariant
	// in all 8 styles, and were being dropped wholesale: the identical trio
	// already rides `.gsxui-recipe-alert-title`/`-description`, which is
	// where its shape here comes from.
	"accordion": {
		"cn-accordion": {slot: "", ok: true, extra: []string{
			"flex", "w-full", "flex-col",
		}},
		"cn-accordion-content-inner": {slot: "content-inner", ok: true, extra: []string{
			"[&_a]:underline", "[&_a]:underline-offset-3",
			"[&_a]:hover:text-foreground", "[&_p:not(:last-child)]:mb-4",
		}},
	},
	// Button's root recipe rule needs content from TWO upstream files, not
	// one: style-<name>.css's own per-style `.cn-button` rule (theme colors,
	// radius, border — genuinely different per style, e.g. maia's
	// rounded-4xl vs nova's rounded-lg) PLUS a STYLE-INVARIANT structural
	// base string hardcoded directly in the shared Radix component
	// (apps/v4/registry/bases/radix/ui/button.tsx's cva() call: "cn-button
	// group/button inline-flex shrink-0 items-center justify-center
	// whitespace-nowrap transition-all outline-none select-none
	// disabled:pointer-events-none disabled:opacity-50
	// [&_svg]:pointer-events-none [&_svg]:shrink-0" — identical across all 8
	// styles, confirmed by reading that file directly). style-maia.css's own
	// Button MARK section genuinely never mentions these utilities at all —
	// they live outside the porter's read scope (style-<name>.css only, per
	// the plan), the same way the original hand-authored
	// registry/styles/maia/button.css needed this file as a second citation
	// ("paired with apps/v4/registry/bases/radix/ui/button.tsx"). extra
	// appends this exact, verified-invariant string (minus cn-button and
	// group/button, which are markers, not utilities) after upstream's own
	// contribution — confirmed to introduce no duplicate or Tailwind
	// conflict with maia's own rule.
	"button": {
		"cn-button": {slot: "", ok: true, extra: []string{
			"inline-flex", "shrink-0", "items-center", "justify-center",
			"whitespace-nowrap", "transition-all", "outline-none", "select-none",
			"disabled:pointer-events-none", "disabled:opacity-50",
			"[&_svg]:pointer-events-none", "[&_svg]:shrink-0",
		}},
	},
	// Radio's shape (registry/canonical/shapes/radio.go) is ONE native
	// <input type=radio> root slot — no separate item/indicator elements,
	// unlike upstream's Radix-based RadioGroupItem (a styled wrapper) plus a
	// child indicator span. Upstream's naming reflects that split
	// (radio-group is the fieldset container, radio-group-item is the
	// individual control, radio-group-indicator is its child dot), but
	// gsxui's default derivation of "cn-radio-group-item" resolves to a
	// nonexistent "item" slot (SlotFor's upstreamPrefix quirk strips only
	// "radio-group-", leaving "item"). The item's own state styling
	// (checked/focus/aria-invalid) IS what gsxui's bare native input needs —
	// confirmed identical in kind to registry/styles/nova/radio.css's own
	// root rule — so it's overridden onto root instead of left unmapped.
	// The container (cn-radio-group, RadioGroup's own layout, a different
	// composition entirely) and the indicator/indicator-icon (no child
	// element on a native input to receive them; the checked dot is a
	// radial-gradient background-image escape hatch per nova/radio.css's own
	// header) have no destination.
	"radio": {
		"cn-radio-group":                {ok: false},
		"cn-radio-group-item":           {slot: "", ok: true},
		"cn-radio-group-indicator":      {ok: false},
		"cn-radio-group-indicator-icon": {ok: false},
	},
	// table-header/table-body render as plain <thead>/<tbody> with no recipe
	// class of their own — confirmed by registry/styles/nova/table.css's own
	// header ("table-header/table-body carry no rule of their own"); other
	// slots (row) reach INTO them via arbitrary ancestor selectors instead
	// (`[[data-gsxui-slot-table-body]_&]:last:border-b-0`). Not a porting
	// gap, the pre-existing architecture.
	"table": {
		"cn-table-header": {ok: false},
		"cn-table-body":   {ok: false},
	},
	// Switch is a single native <input type=checkbox role=switch> root slot
	// (registry/canonical/shapes/switch.go); there is no separate thumb
	// element for a "thumb" slot to target. gsxui already paints the thumb
	// as root's own `::before` pseudo-element (nova/switch.css's
	// `before:content-[''] before:...`), so upstream's separate
	// cn-switch-thumb rule fuses onto root with a `before:` variant inserted
	// before each utility — the same insertVariant mechanism the dialog/
	// drawer/sheet `::backdrop` fusions use, just a different pseudo-element.
	"switch": {
		"cn-switch-thumb": {slot: "", ok: true, variant: "before"},
	},
	// Slider's upstream Radix implementation renders track/range/thumb as
	// real child <div>s; gsxui's Slider (registry/canonical/shapes/slider.go)
	// is a single native <input type=range> styled entirely through
	// vendor-prefixed pseudo-element selectors on its own root rule — its own
	// doc comment names the exact mechanism: "[&::-webkit-slider-thumb]:/
	// [&::-moz-range-thumb]:" arbitrary variants stacked on the ONE recipe
	// rule. So track and thumb DO fuse onto root (their utilities are real,
	// per-style content — this was ok:false, a silent drop, until running the
	// real port and rendering the real page showed Slider's whole chrome
	// (thumb, track) missing entirely). Each fuses under BOTH engines'
	// pseudo-elements via the plural `variants` field. range has no
	// gsxui counterpart: the native input's own track fill has no separate
	// paintable layer to receive it (confirmed empty of anything but
	// `bg-primary`, which the browser's own range-input styling model has no
	// slot for at all), so it alone stays a silent non-mapping.
	"slider": {
		"cn-slider-track": {slot: "", ok: true, variants: []string{
			"[&::-webkit-slider-runnable-track]", "[&::-moz-range-track]",
		}},
		"cn-slider-range": {ok: false},
		"cn-slider-thumb": {slot: "", ok: true, variants: []string{
			"[&::-webkit-slider-thumb]", "[&::-moz-range-thumb]",
		}},
	},
	// cn-progress-track duplicates cn-progress's own bare utilities verbatim
	// (both "bg-muted h-3 rounded-4xl") — upstream ships two DOM strategies
	// (native <progress> vs a custom ARIA bar) that gsxui's single native
	// element doesn't need twice; root already carries it via the ordinary
	// bare-class match. cn-progress-label/-value are a percentage-text
	// readout gsxui's minimal Progress (registry/canonical/shapes/progress.go:
	// root + indicator only) doesn't render at all — confirmed absent from
	// registry/styles/nova/progress.css too.
	"progress": {
		"cn-progress-track": {ok: false},
		"cn-progress-label": {ok: false},
		"cn-progress-value": {ok: false},
	},
	// The `-content-logical`/`-arrow-logical` sibling rule every popover-
	// family component carries (Combobox, Context Menu, Dropdown Menu, Hover
	// Card, Menubar, Popover, Select, Tooltip) is an RTL-logical
	// (inline-start/inline-end) restatement of the SAME directional
	// slide-in/position transition its own main content/arrow rule already
	// expresses physically (data-side=left/right). None of gsxui's
	// popover-family recipes implement per-side directional slide at all
	// today (confirmed: registry/styles/nova/{select,tooltip,popover,...}.css
	// use a plain fade+scale transition, no data-[side=...]:slide-in-* of
	// any kind) — a pre-porter design choice this table documents once
	// rather than once per component.
	"combobox": {
		"cn-combobox-content-logical": {ok: false},
		// Multi-select "chip" display (tag pills for selected items) and a
		// separate item-text slot: gsxui's Combobox
		// (registry/canonical/shapes/combobox.go) is single-select with no
		// chip/item-text concept at all — a missing feature, not a naming
		// gap.
		"cn-combobox-item-text":   {ok: false},
		"cn-combobox-chips":       {ok: false},
		"cn-combobox-chip":        {ok: false},
		"cn-combobox-chip-remove": {ok: false},
	},
	"context-menu": {
		"cn-context-menu-content-logical": {ok: false},
		// item-indicator is ONE shared rule upstream uses for BOTH
		// checkbox-item-indicator and radio-item-indicator; gsxui declares
		// them as two separate slots, each already carrying equivalent
		// positioning in registry/styles/nova/context-menu.css (`absolute
		// end-2 ...`), so both fall back to nova cleanly rather than an
		// arbitrary pick of one. cn-context-menu-subcontent (no hyphen,
		// distinct from -sub-content) duplicates content already in
		// cn-context-menu-sub-content's own "shadow-lg" — a redundant
		// upstream rule.
		"cn-context-menu-item-indicator": {ok: false},
		"cn-context-menu-subcontent":     {ok: false},
	},
	"dropdown-menu": {
		"cn-dropdown-menu-content-logical": {ok: false},
		// Same shared-indicator/duplicate-subcontent shape as context-menu
		// above (dropdown-menu and context-menu are near-identical Radix
		// menus).
		"cn-dropdown-menu-item-indicator": {ok: false},
		"cn-dropdown-menu-subcontent":     {ok: false},
	},
	"hover-card": {"cn-hover-card-content-logical": {ok: false}},
	"menubar":    {"cn-menubar-content-logical": {ok: false}},
	"popover": {
		"cn-popover-content-logical": {ok: false},
		// Popover grew an optional header/title/description mini-dialog
		// composition upstream; gsxui's Popover
		// (registry/canonical/shapes/popover.go: root + content only) has no
		// such sub-structure — a missing feature.
		"cn-popover-header":      {ok: false},
		"cn-popover-title":       {ok: false},
		"cn-popover-description": {ok: false},
	},
	"tooltip": {
		"cn-tooltip-content-logical": {ok: false},
		"cn-tooltip-arrow-logical":   {ok: false},
	},
	// Alert's action-button slot (an inline dismiss/act control) has no
	// counterpart in registry/canonical/shapes/alert.go (root/title/
	// description only) — a feature upstream added that gsxui's Alert
	// doesn't render.
	"alert": {"cn-alert-action": {ok: false}},
	// Avatar's status-badge overlay and AvatarGroup's "+N" count indicator
	// are both upstream features with no slot in
	// registry/canonical/shapes/avatar.go (root/image/fallback only) —
	// confirmed absent from registry/styles/nova/avatar.css too.
	"avatar": {
		"cn-avatar-badge":       {ok: false},
		"cn-avatar-group-count": {ok: false},
	},
	// Calendar's month/year <select> dropdown mode and its caption-label
	// wrapper are deliberately absent from gsxui's Calendar (see
	// registry/styles/nova/calendar.css's own header) — a pre-existing,
	// documented gap, not a porter regression.
	"calendar": {
		"cn-calendar-dropdown-root": {ok: false},
		"cn-calendar-caption-label": {ok: false},
	},
	// Checkbox's checked glyph is a background-image data URI (see
	// registry/styles/nova/checkbox.css's own header), not an <svg> child —
	// there is no child element for an "indicator" rule's `[&>svg]:size-3.5`
	// to ever reach.
	"checkbox": {"cn-checkbox-indicator": {ok: false}},
	"command": {
		// cn-command-input-group/-input-icon restate content
		// registry/styles/nova/command.css's own input-wrapper rule already
		// carries (h-9, and `[&>svg]:size-4 [&>svg]:shrink-0 [&>svg]:opacity-50`
		// respectively) — merged onto input-wrapper rather than left
		// unmapped; merge-dedup (Transform's resolveMergeOrder) drops the
		// resulting literal h-9 repeat automatically.
		"cn-command-input-group": {slot: "input-wrapper", ok: true},
		"cn-command-input-icon":  {slot: "input-wrapper", ok: true, variant: "[&>svg]"},
	},
	// gsxui's InputGroup shape has one shared "control" slot for both
	// <input> and <textarea>, and NO "button" slot at all — confirmed by
	// registry/styles/nova/input-group.css's own header, which documents
	// leaving the button size ramp, the control's rounded-none/border-0, and
	// the textarea control's py-2 "in that same escape hatch" ON PURPOSE:
	// "Those paint an element another component owns (Button, Input,
	// Textarea) and are positioned there to beat that component's own
	// migrated utilities; re-expressing them here would put a working
	// contest back in play for nothing."
	"input-group": {
		"cn-input-group-button":              {ok: false},
		"cn-input-group-button-size-xs":      {ok: false},
		"cn-input-group-button-size-sm":      {ok: false}, // lyra/mira only add this size; same escape hatch as its xs/icon-* siblings.
		"cn-input-group-button-size-icon-xs": {ok: false},
		"cn-input-group-button-size-icon-sm": {ok: false},
		"cn-input-group-input":               {ok: false},
		"cn-input-group-textarea":            {ok: false},
	},
	// A decorative animated blinking caret gsxui's simpler InputOTP doesn't
	// render (registry/canonical/shapes/input-otp.go has no caret-line slot).
	"input-otp": {"cn-input-otp-caret-line": {ok: false}},
	// item's shape (registry/canonical/shapes/item.go) declares a "variant"
	// dimension on its root but no "size" dimension at all — upstream's
	// size axis has nothing to decode onto without a shape change, which is
	// out of the porter's scope (dossier: styles never add/remove shape
	// declarations).
	"item": {
		"cn-item-size-default": {ok: false},
		"cn-item-size-sm":      {ok: false},
		"cn-item-size-xs":      {ok: false},
	},
	// The chevron icon is styled via an arbitrary `[&>svg]:` child selector
	// on the wrapper slot (registry/styles/nova/native-select.css), not a
	// separate icon element — same insertVariant fusion mechanism as
	// switch's thumb.
	"native-select": {"cn-native-select-icon": {slot: "wrapper", ok: true, variant: "[&>svg]"}},
	// viewport/positioner/popup are Radix's portal-based rendering mode for
	// NavigationMenu; gsxui's simpler NavigationMenu
	// (registry/canonical/shapes/navigation-menu.go) has no such concept —
	// confirmed absent from registry/styles/nova/navigation-menu.css too.
	"navigation-menu": {
		"cn-navigation-menu-viewport":   {ok: false},
		"cn-navigation-menu-positioner": {ok: false},
		"cn-navigation-menu-popup":      {ok: false},
	},
	// Same naming mismatch as native-select's icon: gsxui's shape calls this
	// slot "handle-grip" (registry/canonical/shapes/resizable.go); content is
	// otherwise identical in kind to registry/styles/nova/resizable.css's own
	// handle-grip rule.
	"resizable": {"cn-resizable-handle-icon": {slot: "handle-grip", ok: true}},
	// Radix's ScrollArea renders real scrollbar/thumb child <div>s; gsxui's
	// ScrollArea (registry/canonical/shapes/scroll-area.go, one root slot)
	// uses the native scrollbar via plain CSS scrollbar-width/-color
	// properties (registry/styles/nova/scroll-area.css's own escape-hatch
	// comment) — no scrollbar/thumb DOM nodes exist to receive a rule.
	"scroll-area": {
		"cn-scroll-area-scrollbar": {ok: false},
		"cn-scroll-area-thumb":     {ok: false},
	},
	// sidebar's menu-button slot (registry/canonical/shapes/sidebar.go)
	// declares no variant/size dimensions at all — confirmed
	// registry/styles/nova/sidebar.css's own menu-button rule has no such
	// distinction either, a pre-existing shape limitation outside the
	// porter's scope to fix (would require a shape change).
	"sidebar": {
		"cn-sidebar-menu-button-variant-default": {ok: false},
		"cn-sidebar-menu-button-variant-outline": {ok: false},
		"cn-sidebar-menu-button-size-default":    {ok: false},
		"cn-sidebar-menu-button-size-sm":         {ok: false},
		"cn-sidebar-menu-button-size-lg":         {ok: false},
		// menu-action's "reveal only on hover/focus/open" interaction
		// (opacity 0 by default on desktop, opacity-100 when the menu item
		// is hovered/focused or the action's own popover is open) is
		// interaction behavior with no counterpart anywhere in upstream's
		// Sidebar MARK section at all — confirmed absent from
		// cn-sidebar-menu-action's own upstream rule. It is style-invariant
		// (an interaction pattern, not a themed value), so this appends
		// registry/styles/nova/sidebar.css's own already-verified rules
		// verbatim, required by TestSidebarRecipeUsesPresenceSelectors.
		"cn-sidebar-menu-action": {slot: "menu-action", ok: true, extra: []string{
			"md:[&[data-show-on-hover]]:opacity-0",
			"md:[[data-gsxui-slot-sidebar-menu-item]:hover>&[data-show-on-hover]]:opacity-100",
			"md:[[data-gsxui-slot-sidebar-menu-item]:focus-within>&[data-show-on-hover]]:opacity-100",
			"md:[&[data-show-on-hover][data-state=open]]:opacity-100",
			"[[data-gsxui-slot-sidebar-menu-button][data-active]~&[data-show-on-hover]]:text-sidebar-accent-foreground",
		}},
	},
	// FieldSeparator composes three gsxui slots from upstream's two classes
	// (registry/canonical/field.gsx's own doc comment: "The wrapper has its
	// own token because it owns layout while the nested separator owns the
	// rule"). Upstream's single cn-field-separator class is redirected onto
	// separator-wrapper by classRenames below, carrying upstream's own
	// -my-2/h-5/group-data-[variant=outline] utilities verbatim, PLUS
	// "relative" appended here: the wrapper must be the positioned ancestor
	// the absolutely-positioned separator line resolves against, and
	// upstream's own class list never needs to say so because its DOM
	// doesn't route position through this same element. Confirmed against
	// the real rendered page: without it, the separator's `absolute` escapes
	// to the viewport instead of the wrapper (x:0 width:1280 instead of the
	// wrapper's own box) — registry/styles/nova/field.css's wrapper rule
	// carries the identical "relative" for the same reason.
	//
	// That leaves gsxui's OWN "separator" slot (the actual composed
	// <ui.Separator>, absolutely positioned across the wrapper for the
	// line-through-text effect) with no upstream counterpart at all —
	// Transform's fallback policy carries it from nova automatically once
	// nothing maps there directly. cn-field-separator-content keeps its
	// default mapping but needs its own positioning appended: nova's content
	// rule is upstream's text-muted-foreground px-2 PLUS
	// "relative mx-auto block w-fit bg-background", the piece that lets the
	// label visually interrupt the line beneath it — structural chrome with
	// no themed value, so both travel as extra rather than a themed utility
	// any style would spell differently.
	"field": {
		"cn-field-separator": {slot: "separator-wrapper", ok: true, extra: []string{"relative"}},
		"cn-field-separator-content": {slot: "separator-content", ok: true, extra: []string{
			"relative", "mx-auto", "block", "w-fit", "bg-background",
		}},
	},
}

// classRenames maps (component, upstream class) to a DIFFERENT upstream
// class name to resolve the rule AS IF it had been spelled that way —
// applied before any other resolution (SlotFor, decodeUpstreamValue,
// overrideVariant). This is for a naming mismatch a plain slotOverride can't
// express because it spans MULTIPLE upstream rules that must decode as one
// base rule PLUS its dimension values: Empty calls the icon slot "media"
// where gsxui's shape (registry/canonical/shapes/empty.go) calls it "icon",
// including the variant values ("media-default"/"media-icon" ->
// "icon-variant-default"/"icon-variant-icon", confirmed identical in kind to
// registry/styles/nova/empty.css's own icon-variant-* rules). Command's
// "cn-command-dialog" needs the same treatment against gsxui's
// "dialog-content" slot name.
var classRenames = map[string]map[string]string{
	"empty": {
		"cn-empty-media":         "cn-empty-icon",
		"cn-empty-media-default": "cn-empty-icon-variant-default",
		"cn-empty-media-icon":    "cn-empty-icon-variant-icon",
	},
	"command": {
		"cn-command-dialog": "cn-command-dialog-content",
	},
}

// renameClass substitutes a declared classRenames entry, or returns class
// unchanged when none applies.
func renameClass(component, class string) string {
	if renames, ok := classRenames[component]; ok {
		if renamed, ok := renames[class]; ok {
			return renamed
		}
	}
	return class
}

// markerRewrites declares upstream bare data-boolean variants that must be
// rewritten to gsxui's own explicit presence-selector form (`[&[<marker>]]:`)
// for a specific component. Every OTHER bare data-boolean variant elsewhere
// in the porter (data-open, data-closed, data-selected, ...) passes through
// unmodified — that is the documented, normal treatment (dossier §5.4: bare
// boolean data variants are runtime state, travel verbatim). Sidebar's
// data-active/data-show-on-hover are the one confirmed exception:
// TestSidebarRecipeUsesPresenceSelectors (internal/stylegen/button_css_test.go)
// requires exactly the bracket form, because these two markers are stamped
// with no value at all — matching them with Tailwind's bare data-active:
// shorthand does not reliably resolve to a presence check for this repo's
// Tailwind config the way the explicit `[&[data-active]]:` form does
// (already verified against the real Tailwind CLI by nova/sidebar.css,
// predating the porter). This table is deliberately narrow: it is not a
// blanket claim that bare data-*: forms are unsafe in general.
var markerRewrites = map[string]map[string]string{
	"sidebar": {
		"data-active":        "[&[data-active]]",
		"data-show-on-hover": "[&[data-show-on-hover]]",
	},
}

// rewriteMarkerVariant replaces token's leading variant segment with its
// markerRewrites substitute when one is declared for component, leaving
// every other stacked variant and the base utility untouched. Returns token
// unmodified when no rewrite applies.
func rewriteMarkerVariant(component, token string) string {
	rewrites, ok := markerRewrites[component]
	if !ok {
		return token
	}
	segments := splitVariants(token)
	rewritten, ok := rewrites[segments[0]]
	if !ok {
		return token
	}
	segments[0] = rewritten
	return strings.Join(segments, ":")
}

// slotAttributeDrops declares (component, raw-token substring) pairs whose
// WHOLE utility is dropped, silently, before slot-attribute resolution ever
// runs — found by running the real port and reading its unmapped report,
// each one verified against the real upstream section and (where one
// exists) the corresponding nova/<component>.css before being added here.
// Every entry is one of three reviewed reasons:
//
//   - The referenced gsxui feature does not exist at all: Alert has no
//     "action" slot (registry/canonical/shapes/alert.go declares only root/
//     title/description), AlertDialog has no "media" slot
//     (registry/canonical/shapes/alert-dialog.go), Combobox renders no chip
//     UI (registry/canonical/shapes/combobox.go's own doc comment), and
//     gsxui has no standalone CheckboxGroup/RadioGroup wrapper component at
//     all (Checkbox and Radio are each a single root slot, registry/
//     canonical/shapes/checkbox.go and radio.go) — upstream's own Field
//     section references them anyway, defensively, for a composition gsxui
//     never renders.
//   - Translating it verbatim would reintroduce a caller-override
//     specificity hazard nova's own hand-authored recipe deliberately kept
//     OUT of @layer components: registry/styles/nova/button-group.css's own
//     header documents all three of ButtonGroup's data-slot-referencing
//     rules (the has-[]:gap-2 relational rule, the corner-rounding pair, and
//     the select-trigger width guard) as intentionally NOT migrated, for
//     exactly this reason — they still live in assets/css/styles/
//     default.css's own @layer utilities escape hatch, outside the porter's
//     reach entirely.
//   - gsxui implements the same feature through a native mechanism the
//     upstream token cannot express: Accordion's content is a <div> inside a
//     native <details>, so upstream's data-open:animate-accordion-down/
//     data-closed:animate-accordion-up pair (nothing stamps data-state, and
//     on the content div even the native open:/not-open: form is wrong) is
//     replaced by the `::details-content` grid-row transition
//     docs/jsx-parity.md's "## accordion" CSS-only-animation MECHANISM entry
//     describes.
//
// Matched by substring against the token BEFORE any rewriting, so the
// surrounding variant stack (dark:, responsive prefixes, the sibling
// bracket clause) never has to be enumerated separately.
var slotAttributeDrops = map[string][]string{
	"accordion":    {"data-open:animate-accordion-down", "data-closed:animate-accordion-up"},
	"alert":        {"data-[slot=alert-action]"},
	"alert-dialog": {"data-[slot=alert-dialog-media]"},
	"combobox":     {"data-[slot=combobox-chip]"}, // prefix: also matches combobox-chip-remove
	"field":        {"data-[slot=checkbox-group]", "[data-slot=checkbox-group]", "[data-slot=radio-group]"},
	"button-group": {"[data-slot=button-group]", "[data-slot=select-trigger]", "[data-slot]"},
	// The other half of the identical ButtonGroup-corner-rounding feature
	// above, from Button's own side this time (in-data-[slot=button-group]:
	// on button-size-xs/sm/icon-xs/icon-sm, confirmed against upstream
	// style-nova.css). Consistent with the button-group drop
	// above: this whole feature lives in assets/css/styles/default.css's
	// own @layer utilities escape hatch, deliberately outside BOTH
	// components' own recipes, for the identical caller-override
	// specificity reason nova/button-group.css's header already documents.
	"button": {"in-data-[slot=button-group]"},
}

func slotAttributeDropped(component, token string) bool {
	for _, fragment := range slotAttributeDrops[component] {
		if strings.Contains(token, fragment) {
			return true
		}
	}
	return false
}

// Regexes for the four Tailwind shorthand forms that stack a bare
// data-[slot=<x>] bracket directly onto a relational combinator keyword —
// distinct from Rule 3's **:/*: prefix forms (variant.go's KindSlot), which
// this file's Transform caller never routes through
// rewriteSlotAttributeReferences at all (Classify sees them first). These
// four are the shapes dossier §5.4 didn't anticipate: upstream also reaches
// for a slot from an ANCESTOR (in-), a DESCENDANT existence check (has-), a
// NAMED ancestor group's descendant existence check (group-has-.../name), or
// a PRECEDING SIBLING check (peer-, confirmed against style-sera.css's
// FieldLabel styling itself off its peer Checkbox/Radio/Switch control) —
// none of which name the styled element itself the way **:/*: do.
var (
	inSlotVariant       = regexp.MustCompile(`^in-data-\[slot=([a-zA-Z0-9-]+)\]$`)
	hasSlotVariant      = regexp.MustCompile(`^has-data-\[slot=([a-zA-Z0-9-]+)\]$`)
	groupHasSlotVariant = regexp.MustCompile(`^group-has-data-\[slot=([a-zA-Z0-9-]+)\]/(.+)$`)
	peerSlotVariant     = regexp.MustCompile(`^peer-data-\[slot=([a-zA-Z0-9-]+)\]$`)
	bareSlotSegment     = regexp.MustCompile(`^data-\[slot=([a-zA-Z0-9-]+)\]$`)
	bracketSlotValue    = regexp.MustCompile(`\[data-slot=([a-zA-Z0-9-]+)\]`)
	bracketBareSlotPair = regexp.MustCompile(`\[data-slot\](\[[^\]]+\])`)
)

// slotMarkerAliases declares upstream slot VALUES that name a gsxui
// component differently than resolveSlotMarker's bare-root/longest-prefix
// search would ever derive on its own — reviewed one at a time, the same as
// every other mapping-table entry. "radio-group-item" is upstream's own
// name for the single control gsxui's Radio shape already IS in full
// (registry/canonical/shapes/radio.go: one root slot, no sub-slots at all,
// the identical "Radio Group" MARK-name override sectionComponentOverrides
// already declares for the exact same upstream/gsxui naming gap) — not a
// sub-slot reference, so the longest-prefix search would never find it.
var slotMarkerAliases = map[string]string{
	"radio-group-item": "radio",
}

// resolveSlotMarker resolves an upstream data-slot VALUE (e.g.
// "item-description", "input-group-control", "combobox-content", or a bare
// component root like "kbd") to gsxui's own data-gsxui-slot-<marker> suffix,
// trying the value as a bare component root first and then, longest
// component name first, as <component>-<slot> against the declared shape
// registry — the same ambiguity-resolution shape transform.go's
// decodeUpstreamValue already uses for dimension values, generalized here to
// slot existence instead of dimension-value existence. ok is false when
// nothing in the registry matches at all.
func resolveSlotMarker(allShapes map[string]recipe.Shape, upstreamValue string) (marker string, ok bool) {
	if alias, aliased := slotMarkerAliases[upstreamValue]; aliased {
		upstreamValue = alias
	}
	if _, exists := allShapes[upstreamValue]; exists {
		return upstreamValue, true
	}

	names := make([]string, 0, len(allShapes))
	for name := range allShapes {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })

	for _, name := range names {
		remainder, cut := strings.CutPrefix(upstreamValue, name+"-")
		if !cut {
			continue
		}
		if _, hasSlot := allShapes[name].Slot(remainder); hasSlot {
			return name + "-" + remainder, true
		}
	}
	return "", false
}

// rewriteSlotAttributeReferences translates every compound-variant
// reference to upstream's legacy data-slot attribute within token into
// gsxui's own data-gsxui-slot-* marker convention. Three shapes, all
// confirmed against real, already-compiled nova recipes before being
// added:
//
//   - in-data-[slot=<x>]: becomes [[data-gsxui-slot-<marker>]_&]: — gsxui's
//     own manual ancestor-context idiom (registry/styles/nova/kbd.css's
//     tooltip-content rules, registry/styles/nova/navigation-menu.css's
//     link rule), not Tailwind's in-* shorthand: the codebase has never
//     used the shorthand for this relationship and this keeps the porter
//     consistent with every hand-authored rule of the same shape.
//   - has-data-[slot=<x>]: and group-has-data-[slot=<x>]/<name>: become
//     has-[[data-gsxui-slot-<marker>]]: / group-has-[[data-gsxui-slot-
//     <marker>]]/<name>: — Tailwind's own arbitrary-value bracket form,
//     confirmed compiling correctly by registry/styles/nova/tooltip.css's
//     existing has-[[data-gsxui-slot-kbd]]: rule.
//   - An already-bracketed [data-slot=<x>] (has-[[data-slot=x]:pseudo]:,
//     [&>[data-slot=x]]:, ...) has just that inner attribute selector
//     substituted, in place, leaving the surrounding arbitrary-selector
//     syntax untouched — confirmed against registry/styles/nova/item.css's
//     own [&+[data-gsxui-slot-item-content]]:flex-none.
//   - A bare [data-slot] immediately followed by another bracket clause
//     (has-[[data-slot][aria-invalid=true]]:) has the redundant [data-slot]
//     clause dropped outright: gsxui's simpler DOM never needs it to
//     disambiguate, confirmed by registry/styles/nova/input-group.css's own
//     plain has-[[aria-invalid=true]]: spelling of the identical rule.
//
// ok is false when some data-slot reference in token resolved to nothing in
// the declared shape registry — the caller reports that as unmapped rather
// than emitting a selector gsxui's DOM can never match.
func rewriteSlotAttributeReferences(allShapes map[string]recipe.Shape, token string) (string, bool) {
	if !strings.Contains(token, "data-slot") && !strings.Contains(token, "data-[slot") {
		return token, true
	}

	segments := splitVariants(token)
	ok := true
	for i, segment := range segments {
		switch {
		case inSlotVariant.MatchString(segment):
			m := inSlotVariant.FindStringSubmatch(segment)
			if marker, resolved := resolveSlotMarker(allShapes, m[1]); resolved {
				segments[i] = "[[data-gsxui-slot-" + marker + "]_&]"
			} else {
				ok = false
			}
			continue
		case hasSlotVariant.MatchString(segment):
			m := hasSlotVariant.FindStringSubmatch(segment)
			if marker, resolved := resolveSlotMarker(allShapes, m[1]); resolved {
				segments[i] = "has-[[data-gsxui-slot-" + marker + "]]"
			} else {
				ok = false
			}
			continue
		case groupHasSlotVariant.MatchString(segment):
			m := groupHasSlotVariant.FindStringSubmatch(segment)
			if marker, resolved := resolveSlotMarker(allShapes, m[1]); resolved {
				segments[i] = "group-has-[[data-gsxui-slot-" + marker + "]]/" + m[2]
			} else {
				ok = false
			}
			continue
		case peerSlotVariant.MatchString(segment):
			m := peerSlotVariant.FindStringSubmatch(segment)
			if marker, resolved := resolveSlotMarker(allShapes, m[1]); resolved {
				segments[i] = "peer-[[data-gsxui-slot-" + marker + "]]"
			} else {
				ok = false
			}
			continue
		// A bare data-[slot=x] segment stacked ANYWHERE but the leading
		// */** position (index 1 right after segments[0]=="*"/"**") is
		// Rule 3's own **:/*: shorthand form STACKED behind some other
		// variant Classify never sees on its own (confirmed against
		// style-mira.css's has-[>[data-variant=outline]]:*:data-[slot=
		// input-group]:border-border — has-[...]: stays untouched here,
		// only the data-[slot=x] segment resolves). The excluded position
		// is deliberately left alone: variant.go's Classify already owns
		// that exact shape (KindSlot) with its own Child/descendant
		// decomposition, and rewriting it here first would hide the
		// leading */** combinator from Classify entirely.
		case bareSlotSegment.MatchString(segment) && !(i == 1 && (segments[0] == "*" || segments[0] == "**")):
			m := bareSlotSegment.FindStringSubmatch(segment)
			if marker, resolved := resolveSlotMarker(allShapes, m[1]); resolved {
				segments[i] = "[data-gsxui-slot-" + marker + "]"
			} else {
				ok = false
			}
			continue
		}

		if !strings.Contains(segment, "[data-slot") {
			continue
		}
		segment = bracketBareSlotPair.ReplaceAllString(segment, "$1")
		segment = bracketSlotValue.ReplaceAllStringFunc(segment, func(match string) string {
			value := bracketSlotValue.FindStringSubmatch(match)[1]
			marker, resolved := resolveSlotMarker(allShapes, value)
			if !resolved {
				ok = false
				return match
			}
			return "[data-gsxui-slot-" + marker + "]"
		})
		if strings.Contains(segment, "[data-slot]") {
			ok = false
		}
		segments[i] = segment
	}
	return strings.Join(segments, ":"), ok
}

// noScrollbarUtility is a custom Tailwind utility upstream registers in its
// OWN demo app (apps/v4/app/globals.css's `@utility no-scrollbar { ... }`),
// entirely outside style-<name>.css and so outside the porter's reach —
// gsxui's Tailwind build never registers it, and compiling it verbatim is a
// hard error ("Cannot apply unknown utility class `no-scrollbar`"), not
// just a visual gap. noScrollbarExpansion is the exact rule that utility
// declares (-ms-overflow-style is a legacy Edge property with no Tailwind
// arbitrary-property form worth carrying), confirmed byte-for-byte
// equivalent to gsxui's own pre-existing, hand-verified spelling for the
// identical need (registry/styles/nova/combobox.css's and sidebar.css's own
// scrollbar-hiding rules, both already compiled with this repo's Tailwind
// v4 CLI). Unlike the display/slot-attribute rewrites above, this is a
// context-free 1:1 substitution: no component ever wants literal
// `no-scrollbar` treated as an ordinary opaque utility.
const noScrollbarUtility = "no-scrollbar"

var noScrollbarExpansion = []string{"[scrollbar-width:none]", "[&::-webkit-scrollbar]:hidden"}

// stripImportantModifier removes Tailwind's trailing `!` importance
// modifier (rounded-4xl! -> rounded-4xl). It is always the literal last
// character of the whole token regardless of how many variants precede the
// base utility, so a plain suffix trim is exact, not a heuristic. gsxui
// never ships !important: merge.Merge only ever settles a conflict within
// its own layer, and stylegen.CheckLayerPrecedence exists specifically so
// an override wins by @layer ordering instead — confirmed no hand-authored
// registry/styles/nova/*.css or registry/canonical/*.gsx file has ever
// needed one (make audit's own `rg -n '!important'` gate), so upstream's own
// forced-important spellings are simply de-emphasized back to a plain
// utility rather than carried as a behavior gsxui's own architecture
// already provides another way.
func stripImportantModifier(token string) string {
	return strings.TrimSuffix(token, "!")
}

// openClosedMarkerRewrites translates upstream's bare data-open/data-closed
// boolean presence variants into gsxui's own valued data-[state=open]/
// data-[state=closed] form — confirmed, not assumed: every ui/*.js behavior
// module that drives an enter/exit animation (dialog.js, dropdown-menu.js,
// combobox.js, and by the same convention popover.js/tooltip.js/select.js/
// et al.) stamps `element.dataset.state = "open"|"closed"`, never a bare
// `data-open`/`data-closed` attribute — grepped across every ui/*.js file,
// zero hits for either. Left untranslated, `data-open:animate-in` compiles
// to the CSS attribute selector `[data-open]`, which gsxui's real DOM can
// never carry, so the enter/exit animation silently never fires: confirmed
// by the actual regression (jstest's own dialog/sheet/drawer specs —
// computed animationName "none" instead of containing "enter") once nova's
// real content ran through the full suite for the first time. (Accordion
// and collapsible are the exception — see nativeDetailsSlots below.) This
// is the SAME "bare data-*: doesn't reliably resolve
// against this repo's DOM the way the explicit [data-x=y]: form does"
// finding markerRewrites already established for Sidebar's data-active/
// data-show-on-hover — just universal instead of one component's markers,
// because data-state is gsxui's OWN established open/closed convention
// everywhere, not a per-component choice. Every OTHER bare boolean variant
// (data-selected, data-highlighted, data-disabled, data-checked, ...)
// passes through unmodified, same as markerRewrites's own documented
// default — those genuinely are bare presence attributes in gsxui's real
// DOM, confirmed by the same grep finding plain `dataset.selected = true`-
// shaped assignments (not `.state =`) wherever they're used.
var openClosedMarkerRewrites = map[string]string{
	"data-open":   "data-[state=open]",
	"data-closed": "data-[state=closed]",
}

// nativeDetailsSlots names, per component, the one slot rendered as a native
// <details> element: accordion's item and collapsible's root
// (registry/canonical/accordion.gsx, collapsible.gsx). Neither component has
// a behavior module, so nothing in gsxui ever stamps data-state on them and
// openClosedMarkerRewrites' data-[state=…] form can never match; their open
// state is the `open` attribute, and the translation on the <details> slot
// is Tailwind's native `open:` variant (`&:is([open], :popover-open, :open)`,
// negated for `not-open:`) — the same native-state substitution ui/dialog,
// ui/sheet and ui/drawer make on their <dialog> elements (`open:grid`,
// `open:flex`). On any OTHER slot of these components neither form can be
// right (a `not-open:` on the content <div> would be always-true), so a
// data-open:/data-closed: token there is either a declared slotAttributeDrops
// entry or reported unmapped. A leaked data-[state=open]: token compiles
// clean, passes byte-identity and every other gate, and silently never
// matches in the browser — it shipped once, as `.gsxui-recipe-accordion-item`'s
// open-item tint in luma, maia, mira and rhea (2026-09-14). This table is the
// single source of truth: internal/stylegen's --check-authoring gate rejects
// data-[state= in exactly these components' registry/styles sheets
// (collapsible is style-invariant and never reaches Transform, so its entry
// serves only that gate).
var nativeDetailsSlots = map[string]map[string]bool{
	"accordion":   {"item": true},
	"collapsible": {"": true},
}

// NativeDetails reports whether component's open/closed state is a native
// <details> open attribute (see nativeDetailsSlots).
func NativeDetails(component string) bool {
	_, ok := nativeDetailsSlots[component]
	return ok
}

// nativeDetailsOpenClosedRewrites is openClosedMarkerRewrites' counterpart
// for a nativeDetailsSlots slot.
var nativeDetailsOpenClosedRewrites = map[string]string{
	"data-open":   "open",
	"data-closed": "not-open",
}

// rewriteOpenClosedMarker applies openClosedMarkerRewrites — or, on a
// nativeDetailsSlots slot, nativeDetailsOpenClosedRewrites — to every stacked
// segment of token (not just the leading one: group-data-open:-shaped
// compounds never occur in practice today, but a mid-stack data-open would
// need the same substitution if one ever appeared, and checking every
// segment costs nothing when most tokens have only one or two). ok is false
// when token carries a data-open/data-closed segment on a non-<details> slot
// of a NativeDetails component, where no translation is right; the caller
// reports it unmapped.
func rewriteOpenClosedMarker(component, slot, token string) (rewritten string, ok bool) {
	rewrites := openClosedMarkerRewrites
	if detailsSlots, native := nativeDetailsSlots[component]; native {
		if !detailsSlots[slot] {
			for _, segment := range splitVariants(token) {
				if _, marker := openClosedMarkerRewrites[segment]; marker {
					return token, false
				}
			}
			return token, true
		}
		rewrites = nativeDetailsOpenClosedRewrites
	}
	segments := splitVariants(token)
	changed := false
	for i, segment := range segments {
		if r, marker := rewrites[segment]; marker {
			segments[i] = r
			changed = true
		}
	}
	if !changed {
		return token, true
	}
	return strings.Join(segments, ":"), true
}

// nativeVisibilityGate lists (component, slot) pairs whose upstream style
// file spells a display-establishing utility (flex, grid, ...)
// UNCONDITIONALLY on a content element gsxui renders through a native
// browser hide-when-closed mechanism — confirmed by running the real port,
// rendering the result, and finding these three, specifically, painted open
// on page load with no click ever having happened. Upstream authors this
// class list for a JS framework that mounts/unmounts the content, so it
// never needs to condition display on visibility. gsxui keeps the content
// element in the DOM always and relies on the BROWSER's own native
// hiding instead — dialog:not([open]){display:none} for Dialog (also
// AlertDialog, which composes DialogContent directly and inherits this
// slot's rule, and Sheet/Drawer, which stamp the same
// data-gsxui-slot-dialog-content marker on their own <dialog> per
// registry/styles/nova/dialog.css's own header comment), and
// [popover]:not(:popover-open){display:none} for Popover/Tooltip — both
// NORMAL-weight UA rules, which any unconditional author display utility in
// @layer components legitimately outranks per the ordinary cascade
// (author-normal beats UA-normal regardless of layer), defeating the hide.
// gsxui's own hand-authored recipes have never made this mistake:
// registry/styles/nova/dialog.css's content rule spells this exact "grid"
// as `open:grid` (Tailwind's variant for the native [open] attribute),
// confirmed compiling and working. This table is what lets the porter make
// the same choice automatically instead of requiring a human to catch every
// occurrence by eye; extend it if porting the other 6 styles (or
// re-porting nova itself) surfaces more.
var nativeVisibilityGate = map[string]map[string]string{
	"dialog":  {"content": "open"},
	"popover": {"content": "[&:popover-open]"},
	"tooltip": {"content": "[&:popover-open]"},
}

// displayEstablishingUtilities are the Tailwind display-keyword utilities
// nativeVisibilityGate gates. contents is deliberately absent: it never
// establishes a visible box of its own (it makes the element's children
// participate in the PARENT's layout instead), so it never fights a
// display:none default the way flex/grid/block do.
var displayEstablishingUtilities = map[string]bool{
	"flex": true, "inline-flex": true,
	"grid": true, "inline-grid": true,
	"block": true, "inline-block": true,
	"table": true, "flow-root": true,
}

// layoutCompanionUtilities are exact-match flex/grid CONTAINER utilities
// that only mean anything paired with a display-establishing utility —
// confirmed necessary, not merely tidy, by running the real port: carrying
// nova's "flex" onto a card without ALSO carrying its "flex-col" leaves
// Tailwind's flex default (row) in effect, which visually reflows a
// vertically-stacked card into a horizontal one — worse than the missing
// "flex" alone. carryMissingDisplayUtility only ever consults this table
// for a slot where it has ALREADY decided a display utility is missing (see
// its own doc comment); it is never applied to a slot upstream fully
// covers, so a style that legitimately wants row direction where nova
// wants column (or vice versa) is never touched here.
var layoutCompanionUtilities = map[string]bool{
	"flex-row": true, "flex-row-reverse": true,
	"flex-col": true, "flex-col-reverse": true,
	"flex-wrap": true, "flex-wrap-reverse": true, "flex-nowrap": true,
}

// layoutCompanionPrefixes are the same idea as layoutCompanionUtilities but
// for the grid-template family, whose values are per-component arbitrary
// content (grid-rows-[auto_auto], grid-cols-[1fr_auto], auto-rows-min) and
// so can't be matched by exact string.
var layoutCompanionPrefixes = []string{"grid-cols-", "grid-rows-", "auto-cols-", "auto-rows-", "grid-flow-"}

// isLayoutCompanionUtility reports whether u is one of the container-level
// flex-direction/flex-wrap/grid-template utilities carryMissingDisplayUtility
// treats as inseparable from a missing display utility.
func isLayoutCompanionUtility(u string) bool {
	if layoutCompanionUtilities[u] {
		return true
	}
	for _, prefix := range layoutCompanionPrefixes {
		if strings.HasPrefix(u, prefix) {
			return true
		}
	}
	return false
}

// gateNativeVisibility rewrites utility to carry its declared
// nativeVisibilityGate prefix when (component, slot) names a native-hidden
// content element, utility is exactly one of Tailwind's display-
// establishing keywords, and dimension is empty (the gate only applies to
// a slot's own base rule — a value rule is already conditional on
// something else, and none of the three confirmed cases are value rules
// anyway). Every other utility — and a token upstream already gated itself
// (a responsive md:flex would arrive as Classify's KindPlain too, but its
// Raw is "md:flex", not "flex", so the exact-match check below leaves it
// untouched) — passes through unchanged.
func gateNativeVisibility(component, slot, dimension, utility string) string {
	if dimension != "" || !displayEstablishingUtilities[utility] {
		return utility
	}
	gate, ok := nativeVisibilityGate[component][slot]
	if !ok {
		return utility
	}
	return gate + ":" + utility
}

// structuralGapSlots declares (component, slot) pairs where upstream's
// style-<name>.css is confirmed, by direct inspection of all 8 style files,
// to omit SOME of the slot's necessary presentation for every single one of
// them — content baked into the shared component's own TSX rather than any
// style file. carryMissingDisplayUtility (transform.go) already generalizes
// the common case (a missing flex/grid/... display keyword); this table is
// for the rest, found by running the real port through the full test suite
// end to end: Accordion's trigger-icon needs BOTH transition-transform (to
// animate the flip) and the ancestor-scoped, native-<details>-[open]-gated
// rotate-180 (the flip itself) — neither is a display keyword, and neither
// ever appears in any of the 8 upstream style files' Accordion section for
// this slot (upstream supplies only text-muted-foreground/ml-auto/size-4
// for it, via the **:data-[slot=accordion-trigger-icon]: decomposition on
// cn-accordion-trigger). Confirmed by the real regression this surfaced:
// jstest's own "Tooltip Kbd relationship and Accordion native open
// mechanics compute" spec measured the chevron's computed rotate stuck at
// its resting value instead of 180deg once nova's real content ran through
// the suite for the first time.
var structuralGapSlots = map[string]map[string]bool{
	"accordion": {"trigger-icon": true},
	// Drawer/Sheet's content slot needs its own data-[state=open]:animate-in/
	// data-[state=closed]:animate-out (plus the matching ::backdrop pair) the
	// same way Dialog's does — confirmed missing from BOTH upstream sections
	// directly: cn-drawer-content is architecturally a different library
	// entirely (vaul's own data-vaul-drawer-direction/data-swipe-direction
	// attributes, nothing gsxui's native-<dialog> Drawer implements at all),
	// and cn-sheet-content, while Radix-shaped like gsxui's own, simply never
	// repeats the animate-in/out pair Dialog's own section does. Both need
	// it: without it the native <dialog> still opens/closes correctly (the
	// position/size utilities upstream DOES supply are real and kept), it
	// just does so with no enter/exit transition at all — confirmed by the
	// real regression (jstest's own directional-overlay spec measured
	// computed animationName "none" instead of containing "enter").
	"drawer": {"content": true},
	// Sheet's own per-side dimension values (content-side-{top,right,bottom,
	// left}) are where its missing piece actually lives, not the base
	// content rule: upstream's cn-sheet-content carries the animate-in/out
	// pair (checked above), but NONE of the four per-side upstream rules
	// (cn-sheet-content, filtered through the "side" dimension) repeat the
	// data-[state=open]:slide-in-from-<side>/data-[state=closed]:slide-out-
	// to-<side> pair nova's original hand-authored version had per side —
	// confirmed missing directly from style-nova.css's own Sheet section.
	// carryStructuralGapValue (transform.go) is what actually reaches these;
	// this same "sheet"/"content" entry drives both the base and per-value
	// carry, since structuralGapSlots names the SLOT, not which of its rules
	// has the gap.
	"sheet": {"content": true},
	// Toast's root: upstream's cn-toast is JUST "rounded-2xl" — confirmed
	// directly, every other utility nova's own hand-authored version had
	// (w-[356px], the border/background/shadow/typography, the
	// transition) is entirely absent from style-nova.css, because upstream
	// itself renders Toast through the third-party "sonner" library, whose
	// own bundled CSS supplies all of that outside any style file. gsxui's
	// simpler native Toast has no such external stylesheet to lean on, so
	// nova's original chrome is carried back in wholesale (matching
	// carryMissingDisplayUtility's own established precedent, just for a
	// slot missing far more than one keyword).
	"toast": {"": true},
}

// carryStructuralGap carries every one of fallback's utilities for
// (component, slot) that Transform's own output doesn't already have, for
// slots structuralGapSlots declares — unlike carryMissingDisplayUtility,
// there is no keyword filter: whatever nova adds beyond upstream's own
// contribution for a declared slot is, by construction, exactly the
// confirmed-missing structural piece.
// A candidate is skipped, not just deduplicated, when merge.Merge itself
// says it conflicts with what the slot already has — confirmed necessary,
// not merely careful, by style-sera's own accordion-trigger-icon: upstream
// gives it its own "size-3.5" (sera's own, smaller icon scale), and nova's
// "size-4" is a real same-property conflict, not a harmless repeat;
// resolveMergeOrder's later dedupe/reorder pass only fixes ORDER, never a
// genuine two-different-values conflict like this one.
func (p *Ported) carryStructuralGap(component, slot, class string, fallback recipe.Style) {
	if !structuralGapSlots[component][slot] {
		return
	}
	rule, ok := fallback.Lookup(class)
	if !ok {
		return
	}
	have := make(map[string]bool, len(p.Base[slot]))
	for _, u := range p.Base[slot] {
		have[u] = true
	}
	for _, u := range rule.Utilities {
		if have[u] {
			continue
		}
		candidate := append(slices.Clone(p.Base[slot]), u)
		if !mergesCleanly(candidate) {
			continue
		}
		p.Base[slot] = candidate
		have[u] = true
		p.Carried[class] = true
	}
}

// carryStructuralGapValue is carryStructuralGap's exact counterpart for a
// (slot, dimension, value) rule instead of a slot's base rule — Sheet's own
// confirmed gap (see the "sheet" structuralGapSlots entry) is per side, not
// on the base content rule at all.
func (p *Ported) carryStructuralGapValue(component, slot, dimension, value, class string, fallback recipe.Style) {
	if !structuralGapSlots[component][slot] {
		return
	}
	rule, ok := fallback.Lookup(class)
	if !ok {
		return
	}
	current := p.Values[slot][dimension][value]
	have := make(map[string]bool, len(current))
	for _, u := range current {
		have[u] = true
	}
	for _, u := range rule.Utilities {
		if have[u] {
			continue
		}
		candidate := append(slices.Clone(current), u)
		if !mergesCleanly(candidate) {
			continue
		}
		current = candidate
		have[u] = true
		p.Carried[class] = true
	}
	p.setValue(slot, dimension, value, current)
}

// upstreamPrefix returns the upstream cn-* class prefix (without "cn-") a
// gsxui component's own rules appear under. Every component shares its name
// with the upstream prefix except radio, whose section is "Radio Group" (see
// sectionComponentOverrides): its rules are cn-radio-group, cn-radio-group-
// item, and so on, never cn-radio-*.
func upstreamPrefix(component string) string {
	if component == "radio" {
		return "radio-group"
	}
	return component
}

// matchedOverride looks up a declared slotOverrides entry for (component,
// class), if any. Shared by SlotFor (the public slot/ok view) and Transform
// (which additionally needs silentNonMapping and the variant field, neither
// of which SlotFor's two-return signature — already committed and tested —
// can carry).
func matchedOverride(component, class string) (slotOverride, bool) {
	overrides, has := slotOverrides[component]
	if !has {
		return slotOverride{}, false
	}
	override, matched := overrides[class]
	return override, matched
}

// silentNonMapping reports whether (component, class) is a class the mapping
// table has EXPLICITLY reviewed and routed nowhere on purpose (a declared
// slotOverride with ok=false) — as opposed to a class that simply doesn't
// belong to this component's upstream prefix at all (an unrecognized stray).
// Transform uses this to keep the former out of its unmapped report: a
// declared "this has no gsxui slot" decision is not an open question the
// report needs to keep surfacing every run.
func silentNonMapping(component, class string) bool {
	override, matched := matchedOverride(component, class)
	return matched && !override.ok
}

// overrideVariant returns the extra Tailwind variant a declared slotOverride
// wants inserted before every utility it contributes (e.g. "backdrop" for
// the overlay→content fusions), or "" when the override carries none.
func overrideVariant(component, class string) string {
	override, matched := matchedOverride(component, class)
	if !matched || !override.ok {
		return ""
	}
	return override.variant
}

// overrideVariants returns every variant prefix Transform must fuse the
// rule's utilities under, one whole pass of the token loop per entry — the
// declared override's variants when set (Slider's thumb/track, fused under
// both vendor pseudo-elements), else a single-element slice wrapping the
// singular variant field (possibly ""), so callers never special-case the
// zero/one/many cases separately.
func overrideVariants(component, class string) []string {
	override, matched := matchedOverride(component, class)
	if !matched || !override.ok || len(override.variants) == 0 {
		return []string{overrideVariant(component, class)}
	}
	return override.variants
}

// overrideExtra returns extra utilities a declared slotOverride wants
// appended, verbatim, after the rule's own upstream contribution — for
// content that is genuinely style-invariant but lives outside
// style-<name>.css entirely (Button's cva() base string, hardcoded in the
// shared Radix component; see the "button" entry in slotOverrides).
func overrideExtra(component, class string) []string {
	override, matched := matchedOverride(component, class)
	if !matched || !override.ok {
		return nil
	}
	return override.extra
}

// SlotFor maps an upstream class within a component to a gsxui slot name.
// Returns ok=false when the class has no gsxui slot (reported, not
// dropped): either by a declared override (e.g. select's scroll buttons) or
// because the class doesn't belong to this component's upstream prefix at
// all (an unrelated stray).
func SlotFor(component, class string) (slot string, ok bool) {
	if override, matched := matchedOverride(component, class); matched {
		return override.slot, override.ok
	}

	prefix := "cn-" + upstreamPrefix(component)
	if class == prefix {
		return "", true
	}
	suffix, cut := strings.CutPrefix(class, prefix+"-")
	if !cut {
		return "", false
	}
	return suffix, true
}

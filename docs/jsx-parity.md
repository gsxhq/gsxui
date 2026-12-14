# JSX parity ledger

Divergences between gsxui components and their shadcn/ui reference, both
directions. Full audit: gsxhq docs repo, specs/2026-07-22-gsx-over-jsx-audit.md.

## CSS boundary (shipped 2026-07-27)

Current gsxui components emit one bare
`data-gsxui-slot-<name>` presence marker per styling role and no presentation
classes. Composed roles forward as ordinary distinct attributes on the same
element. `assets/css/foundation.css` owns behavior mechanics,
`assets/css/themes/default.css` owns semantic values, and
`assets/css/styles/default.css` owns the default presentation. Older entries
below preserve `data-slot` and utility strings when they describe the
upstream shadcn source or the historical port; they are not the current
gsxui selector contract.

## upstream style pin

`registry/styles/<style>/*.css` carries a `Source: shadcn-ui/ui@<sha>` header
naming the upstream commit its ported utilities were taken from. All 440 files
(55 components x 8 styles) share one pin, which is what makes drift detection a
single `git diff <pin>..HEAD -- apps/v4/registry/styles/` against a shadcn-ui
checkout.

- PIN (2026-08-24): bumped `41bbc12c` -> `ac60ef5c`. Every `.cn-*` rule in all
  8 upstream style sheets was diffed across the two commits; exactly six
  changed. Four are gsxui components and are ported in this bump (see
  `## field-label focus ring` below). The other two are not ours:
  `.cn-hover-card-content-aria` is a new react-aria base rule — the porter
  ignores every `-aria`-suffixed class by design (`port.mapping.go`'s
  `HasSuffix(class, "-aria")`), and gsxui's hover-card ports the plain
  `.cn-hover-card-content`; `.cn-questionnaire-choice` (luma/maia/mira/rhea,
  which dropped `bg-input/20`) has no gsxui counterpart at all. Every other
  file's bytes are unchanged, so the header bump across all 440 records a
  verified-clean pin rather than a re-port. `apps/v4/registry/new-york-v4/ui/`
  — the structural reference — has no diff at all between the two commits.
- VERIFIED (2026-10-19, pin `ac60ef5c` vs upstream HEAD `daaf156e`): re-ran
  the drift diff above. `apps/v4/registry/styles/` is purely additive across
  the range (618 insertions, 0 deletions — so no existing `.cn-*` rule
  changed in any of the 8 sheets), and every added rule belongs to one of two
  brand-new upstream MARK sections, `Trace` and `Code Block`, for components
  gsxui does not ship. `apps/v4/registry/new-york-v4/ui/` changed in 57 files
  and all of it is one import move (`@/lib/utils` -> `cn`); the only
  non-import edit is `message-scroller.tsx` gaining
  `data-pending-scroll:invisible`, also not a gsxui component. `stylegen port
  --style all --dry-run` against HEAD still reports `unmapped=0`, so the
  mapping table needs no new entries. The pin is therefore still accurate and
  is deliberately NOT advanced here — nothing gsxui ports moved. One real
  drift predating the pin was found and fixed (see `## sidebar`'s 2026-10-19
  FIX); `Trace`/`Code Block` are new upstream components, out of scope for a
  parity pass, and are not yet listed in `port.ignoredSections`.
- VERIFIED (2026-10-26, pin `ac60ef5c` vs upstream HEAD `481d5233`): re-ran the drift diff.
  `apps/v4/registry/styles/` and `apps/v4/registry/new-york-v4/` are BOTH byte-unchanged across
  `daaf156e..481d5233` (`git diff --stat` empty for each) — all 25 commits in the range are
  dependency bumps and community-registry additions. The pin therefore still holds and is
  again deliberately NOT advanced. Independently of the diff, the whole recipe tree was
  re-audited token-by-token against a fresh `stylegen port --style all` run over HEAD
  (all 440 sheets, 2976 rules; 1648 carry-only rules carry no upstream signal and were
  excluded): 66 token-level differences remain, and every one resolves to a ledgered ADAPT or
  one of this port's standing translations (`data-checked:` -> `:checked`,
  `has-data-checked:` -> `has-[input:checked]:`, `right-*` -> `end-*`, sidebar's
  `peer-data-[variant=*]`/`group-data-[variant=*]` -> explicit sibling/descendant selectors,
  `has-data-[icon=inline-*]` -> `has-[>svg]:px-*` per `## button`'s own ADAPT,
  `var(--available-height)` -> `var(--gsxui-available-height,9999px)`, and the
  conditionally-mounted indicators' `flex` -> `hidden` + a `data-[state=checked]:` reveal).
  The structural half was swept too — every `bases/radix/ui/*.tsx` inline (non-`cn-*`) class
  token checked for presence somewhere in `registry/canonical/`, `registry/styles/`, `ui/` or
  `assets/css/` — which is what surfaced `## native-select`'s FIX below. Two further
  bases-vs-new-york-v4 disagreements were found and deliberately left alone, since the two
  upstream trees contradict each other and this port already matches one of them exactly:
  `ItemTitle`'s `line-clamp-1` (present in all three `bases/*`, absent from
  `new-york-v4/ui/item.tsx`, and affirmatively pinned OUT by
  `TestItemTitleIsFlexAndUnclamped`'s own 2026-08-31 audit) and `ButtonGroupSeparator`'s
  `data-horizontal:mx-px`/`data-vertical:my-px` inset (`bases/radix`) vs the `m-0!` this port
  carries from `new-york-v4/ui/button-group.tsx`. Both are maintainer calls on an upstream
  inconsistency, not drift.
- VERIFIED (2026-11-09, pin `ac60ef5c` vs upstream HEAD `8ab27715`): re-ran the
  drift diff. `apps/v4/registry/styles/`, `apps/v4/registry/new-york-v4/` and
  `apps/v4/registry/bases/` are ALL byte-unchanged across `481d5233..8ab27715`
  (`git diff --stat` empty for each), so nothing gsxui ports moved and the pin
  again holds unadvanced. Across the whole pin range the styles tree is still
  purely additive (`ac60ef5c..HEAD`: 618 insertions, 0 deletions in all 8
  sheets — no existing `.cn-*` rule has changed since the pin was taken), and
  `stylegen port --style all --dry-run` against HEAD still reports
  `unmapped=0`. Independently of the diff, every `.cn-*` rule was re-matched to
  its `.gsxui-recipe-*` counterpart BY NAME (not through a re-port, which the
  NOTE below rules out) in all 8 styles and compared variant-agnostically on
  the base utility + value — the comparison that catches a token ported to the
  right slot with the wrong value, which the earlier passes' translation
  families could mask. Two real drifts fell out and are fixed here (see
  `## field`'s and `## button-group`'s own 2026-11-09 FIX entries); every other
  difference resolves to a ledgered ADAPT, a retained `@layer`-boundary rule in
  `assets/css/styles/default*`, a slot or prop this port does not ship
  (alert-dialog media, avatar badge/group, combobox chips, questionnaire,
  Trace/Code Block, `size="sm"` on switch/alert-dialog, tabs' orientation and
  line variant), or one of the standing translations. Also re-confirmed that
  `apps/v4/registry/new-york-v4/`'s legacy class lists are NOT the presentation
  reference — `bases/*/ui/*.tsx` carry only `cn-*` markers, so where the two
  trees disagree (table head/cell's `[&>[role=checkbox]]:translate-y-[2px]`,
  which no style sheet carries at all; navigation-menu link's accent/flex-col
  treatment) this port correctly follows the styles sheets, except where a
  ledgered ADAPT deliberately keeps new-york-v4's shape.
- VERIFIED (2026-11-23, pin `ac60ef5c` vs upstream HEAD `bfa64ff4`): re-ran the
  drift diff. `apps/v4/registry/styles/`, `apps/v4/registry/new-york-v4/` and
  `apps/v4/registry/bases/` are ALL byte-unchanged across `8ab27715..bfa64ff4`
  (`git diff --stat` empty for each), so nothing gsxui ports has moved since the
  last pass and the pin again holds unadvanced; across the whole pin range the
  styles tree is still purely additive (618 insertions, 0 deletions in all 8
  sheets). `stylegen port --style all --dry-run` against HEAD reports
  `written=440 carried=1648 unmapped=0 skipped=64`. The re-audit this time was
  aimed at the BLIND SPOT in every earlier pass rather than repeating them: the
  by-name `.cn-*` -> `.gsxui-recipe-*` matching those passes used silently skips
  every upstream rule whose slot gsxui RENAMED, because there is no same-named
  recipe to match it against. 192 upstream rule names have no same-named recipe
  slot; after excluding the `-aria`/`-logical` suffix families the porter ignores
  by design and the components gsxui does not ship at all (attachment, bubble,
  code-block, marker, message, questionnaire, trace, menu-translucent), the
  remaining 71 were each resolved by hand against the component they belong to.
  Two were only hyphenation renames (`cn-*-subcontent` -> `*-sub-content`) and
  compare clean. The rest resolve to a slot or prop this port does not ship
  (alert-action, alert-dialog media/overlay, avatar badge/group, combobox chips,
  popover header/title/description, progress label/value, navigation-menu
  viewport/popup/positioner, drawer popup/swipe-handle, scroll-area's Radix
  scrollbar/thumb, select's scroll buttons), to a ledgered native-first ADAPT that
  moves the tokens onto a pseudo-element or a native control (slider's
  track/thumb/range onto `::-webkit-slider-runnable-track`/`::-webkit-slider-thumb`
  and their `-moz-` twins; switch-thumb onto `before:*`; dialog/sheet overlays onto
  `::backdrop`; native-select-icon onto `native-select-wrapper`'s own `[&>svg]:*`
  block, which carries nova's `right-2.5`/`text-muted-foreground` verbatim despite
  `## native-select`'s own MECHANISM entry still quoting the superseded literal
  class), to one of this port's standing selector translations (`right-*` ->
  `end-*` on the menu/sidebar indicators, `data-horizontal:` ->
  `data-[orientation=horizontal]:`, `data-checked:` -> `checked:` on radio,
  `[&_tr]:border-b`/`[&_tr:last-child]:border-0` re-slotted onto table's own row),
  to a documented flattening (command's input-group/input-icon onto one element,
  progress's track onto the root — upstream's `.cn-progress` and
  `.cn-progress-track` carry byte-identical tokens), or to a rule retained in
  `assets/css/styles/default*` or the `@layer utilities` escape hatch
  (input-otp's caret pair, card-header's container properties, ButtonGroup's
  corner geometry). Exactly ONE was a real drift and is fixed here: see
  `## input-group`'s own 2026-11-23 FIX entry. The by-name and variant-agnostic
  comparisons were re-run alongside it over all 440 sheets and surfaced nothing
  new beyond that entry.
- VERIFIED (2026-12-14, pin `ac60ef5c` vs upstream HEAD `c666d3cf`): re-ran the
  drift diff. `apps/v4/registry/new-york-v4/` is byte-unchanged across
  `bfa64ff4..c666d3cf`, and `apps/v4/registry/bases/` is purely additive across
  it (155 new files, 0 deletions — the whole new `ui-sdk` base). For the FIRST
  time since the pin was taken, `apps/v4/registry/styles/` is NOT purely
  additive: `ac60ef5c..HEAD` now reads 760 insertions and **17 deletions**,
  where every earlier pass recorded 0. All 17 are rule MODIFICATIONS, in three
  families, from two commits (`05e73464` "feat: add UI SDK as a base" and
  `db0811db` "fix(ui-sdk): keep addon popups from restyling InputGroup or
  taking its clicks"):
  - `.cn-input-group`, all 8 sheets: every `:has()` focus-visible, aria-invalid
    and disabled STATE hook gained a `[&:not(:has([popover] …))]` guard. This is
    the one of the three that reaches this port, and it is ported here — gsxui's
    overlays are native `popover="auto"` elements that render IN PLACE, exactly
    the architecture upstream wrote the guard for. See `## input-group`'s own
    2026-12-14 PORT entry.
  - `.cn-item-size-xs`, all 8 sheets: gained
    `in-data-[slot=menu-content]:p-0` beside the existing
    `in-data-[slot=dropdown-menu-content]:p-0`. `menu-content` is the
    `@ui-sdk/react` package's own slot name (it appears in no vendored
    `bases/*/ui/*.tsx`) for the role gsxui calls `dropdown-menu-content`, whose
    `[[data-gsxui-slot-dropdown-menu-content]_&]:p-0` every
    `registry/styles/*/item.css` already carries. Same role, already covered; no
    gsxui element can ever carry a `menu-content` slot. No change.
  - `.cn-label`, `style-sera.css` only: gained `peer-data-[slot=radio]:text-sm`
    beside the existing `peer-data-[slot=radio-group-item]:text-sm` — again the
    `@ui-sdk/react` package's own name for the control Radix calls
    `radio-group-item`. `registry/styles/sera/label.css` already translates that
    Radix name onto `peer-[[data-gsxui-slot-radio]]:text-sm`, which is exactly
    the slot gsxui's own native radio carries. Already covered. No change.
  Upstream also introduced a new per-base suffix family, `-ui-sdk`, that
  `port.Ignored` did not know about, so `stylegen port --style all --dry-run`
  reported `unmapped=30` for the first time (`cn-command-item-ui-sdk`,
  `cn-command-shortcut-ui-sdk`, `cn-button-group-orientation-horizontal-ui-sdk`
  and its vertical twin, across the sheets that carry them). These are the same
  shadow-rule shape as `-aria` — one base's own data-* vocabulary restating a
  primary rule (`data-highlighted` for `data-selected`, `data-[selected]` for
  `data-active`) — so `Ignored` now matches both suffixes and the gate reads
  `written=440 carried=1648 unmapped=0 skipped=64` again. The ONE `-ui-sdk` rule
  that is not a pure restatement is recorded under `## button-group`.
  Independently of the diff, the by-name `.cn-*` -> `.gsxui-recipe-*` comparison
  and the variant-agnostic base-utility comparison were both re-run over all 440
  sheets, and a THIRD sweep was added for this pass's own blind spot: upstream
  base-utility VALUES that vary across the 8 styles while this port's are
  UNIFORM in all 8 — the signature of a token carried from a `new-york-v4` cva
  map instead of ported from the per-style sheets, which a one-style-at-a-time
  comparison can never see. Six candidates fell out. Three resolve to ledgered
  ADAPTs (calendar's dropped `caption_label`, scroll-area's unshipped Radix
  thumb, sheet-close's `right-*` -> `end-*` translation) and the other three are
  one real drift, fixed here: see `## sidebar`'s own 2026-12-14 FIX entry. Two
  further differences were found and deliberately left alone as upstream
  inconsistencies rather than drift — see `## select`'s and `## sidebar`'s own
  2026-12-14 NOTE entries. The pin is again deliberately NOT advanced: all three
  changed upstream rule families are ported or resolved individually above, and
  nothing else gsxui ports has moved.
- NOTE (do not re-port to fix drift): `stylegen port` is a bootstrapping tool,
  not an idempotent regenerator. Its carry policy works at whole-rule
  granularity, so re-running it over today's tree silently drops the
  hand-carried TOKENS inside rules that do have an upstream counterpart —
  measured on this bump, a full `--style all` re-port would have deleted, among
  much else, avatar's `after:*` border ring, carousel's `absolute size-8
  touch-manipulation`, alert's `w-full`, accordion-trigger's `items-start
  outline-none transition-all border border-transparent`, and chart's entire
  hand-authored deviation commentary. Port drift by hand, rule by rule, from
  the upstream diff.

## field-label focus ring

- PORT (2026-08-24, upstream `41bbc12c..ac60ef5c`): upstream moved the focus
  ring off a checkbox/radio/switch and onto its enclosing `FieldLabel` card
  when the control takes keyboard focus. Additive at the rule level in all 8
  styles (though not behaviorally neutral — see KNOWN HOLE below):
  the three controls each gained
  `group-has-[:focus-visible]/field-label:ring-0` plus a per-style border
  override, and `.cn-field-label` gained
  `has-[>[data-slot=field]]:not-has-[:disabled,[data-disabled]]:hover:bg-*` and
  a `has-[>[data-slot=field]]:has-[:focus-visible]:*` ring triple (sera: a
  ring pair — upstream `style-sera.css` has no `border-ring` token there, so
  neither do we). Ported with
  this port's two standing translations — `[data-slot=field]` ->
  `[data-gsxui-slot-field]`, and `data-checked:`/`not-data-checked:`/
  `data-unchecked:` -> native `checked:`/`not-checked:` (the same mapping
  `TestCheckboxPinned`/`TestRadioPinned` already document, since our controls
  are real `<input>`s).
- MECHANISM (`group/field-label` marker added): the ported selectors are scoped
  to `group/field-label`, which shadcn's own `field.tsx` `FieldLabel` carries
  (alongside `peer/field-label`) but this port had never declared — so the
  marker is now a literal fragment on `FieldLabel`, `class={ "group/field-label",
  field.Label() }`, the same shape `FieldGroup`/`Field` already use for
  `group/field-group`/`group/field`. Without it the whole ported ring would
  compile and never match. Verified against real Tailwind output: all 7
  `group-has-[:focus-visible]/field-label:*` utilities emit rules resolving
  through `:where(.group\/field-label):has(:is(:focus-visible))`.
  `peer/field-label` is NOT added — nothing in gsxui's 8 styles targets a
  `peer-*/field-label` selector, so it would be dead weight.
- KNOWN HOLE (upstream's, kept for parity): the ring-suppression
  (`group-has-[:focus-visible]/field-label:ring-0`) fires in ANY `FieldLabel`,
  but the replacement ring on the label only fires in the card variant
  (`has-[>[data-slot=field]]`). A control nested in a plain `FieldLabel` — no
  `Field` card child — therefore keyboard-focuses with no visible ring at all.
  The selector structure is byte-identical to upstream `ac60ef5c`, which has
  the same hole; do not "fix" it here without an upstream change to port.
- FIX (dead selector, same bump): `FieldLabel`'s checked-state highlight —
  `has-data-checked:bg-*`/`border-*` and its `dark:` pair — could never match.
  Nothing in gsxui stamps `data-checked` anywhere (our controls are native
  inputs), so the "this card is selected" tint upstream shows behind a checked
  checkbox or radio simply never rendered, in every style. This is the same
  dead-selector class the checkbox/radio/switch port already fixed; the
  `data-checked:` -> `:checked` pass just missed `FieldLabel`, which reaches
  the control through `:has()` rather than on itself. Now
  `has-[input:checked]:*`, compiling to `:has(:is(input:checked))` — scoped to
  `input` deliberately, NOT the bare `has-checked:` (`:has(:checked)`):
  `:checked` also matches a `<select>`'s selected `<option>`, and a native
  select always has one, so the bare form would tint a `FieldLabel` wrapping
  `NativeSelect`/`Select` permanently. Upstream's `[data-checked]` attribute
  stamp could never match an option; scoping to `input` (checkbox, radio and
  switch are all real `<input>`s) restores that semantic.

## packaging
- NOTE (single package by design): `ui/` is one flat `package ui` — every
  component is `ui.Button`, `ui.Card`, `ui.DialogContent`, and so on, not
  `button.Button`/`card.Card`/`dialog.DialogContent` behind a per-component
  import. shadcn's own component names already carry their namespace
  (`Button`, `CardHeader`, `DropdownMenuContent`), so a per-package prefix
  just stutters (`button.Button`, `card.CardHeader`); a consumer package
  literally named after its lone export (`package button` exporting
  `button.Button`) also forced every real caller into an import alias the
  moment it needed more than one component, since Go packages can't share a
  name with their own directory-mate. Two components — `select` and
  `switch` — additionally couldn't be per-component packages at all: both
  names are reserved Go keywords, illegal as a package name or an import
  alias. One flat package sidesteps the stutter, the forced aliasing, and
  the keyword problem in a single move.

## rendering
- FINDING (gsx upstream, RESOLVED 2026-07-24): gsx used to emit authored self-closing syntax verbatim — `<div/>` reached HTML as `<div/>`, which browsers parse as an OPEN tag, silently nesting all following siblings (bit dropdown's separator and skeleton in production; filed as gsxhq/gsx#144). gsx now serializes canonically (#156): self-closed non-voids are EXPANDED to explicit open/close pairs, void elements are emitted bare (`<input …>`, no `/`), and svg-subtree elements authored self-closed expand too (`<path/>` → `<path></path>`, equally valid in foreign content). The explicit-close discipline in .gsx sources is no longer load-bearing, and render pins now assert the canonical forms.

## animations
- FINDING (2026-07-24, fixed): every `animate-in`/`animate-out`/`fade-*`/`zoom-*`/`slide-in-*` token carried by dialog, dropdown, and tooltip was silently dead from v1 — those utilities are NOT Tailwind v4 core; they come from the `tw-animate-css` package, which shadcn's v4 globals.css imports and ours didn't. Ported classes pinned byte-for-byte can still be inert if the keyframes layer behind them never ships: class-string tests, `make check`, and even open/close behavior checks all pass without it (the components work, they just snap). Fixed by importing `tw-animate-css` from `assets/css/index.css`; getting-started now tells consumers to install it. Verified live: computed `animation-name` was `none` before, keyframed after.
- FINDING (2026-07-24, Tier 2 browser pass, fixed): dialog.js's animated close originally awaited every descendant `finished` promise, so an unbounded child animation (ui.Spinner's `animate-spin` is `iterations:Infinity`) could leave the dialog open forever in `data-state="closed"`. Close now observes only the dialog element's own finite animations and waits for all of those promises to settle; infinite child and dialog animations are ignored, canceled finite animations settle normally, and there is no duration cap. A backgrounded tab therefore completes when its real finite animation clock resumes. Applies to all three `<dialog>` consumers (dialog, alert-dialog, sheet).
- NOTE (2026-07-24, resolved — was the "enter animations only" backlog item): `hidePopover()` display-nones the element immediately, so `data-[state=closed]:animate-out` never got a painted frame — popover-based components (dropdown, context-menu, popover, tooltip, hover-card) had working enters and silently dead exits. Resolved by ADAPT: those five now animate with discrete TRANSITIONS instead of tw-animate keyframes — base carries the closed geometry (`opacity-0 scale-95`), `open:` (Tailwind's variant matches `:popover-open`) the open one, `transition-[opacity,scale,translate,display,overlay] transition-discrete` keeps the element rendered and in the top layer through the exit (`allow-discrete` defers the discrete display/overlay flips to transition end), and `starting:open:*` (`@starting-style`) supplies the enter-from state, with the ported `slide-in-from-*-2` side offsets mapped to `data-[side=…]:starting:open:*translate-*-2`. Same fade/zoom/slide geometry as the shadcn tokens; graceful degradation — browsers without `@starting-style`/`allow-discrete` snap open/closed but stay fully functional. Also relevant: `data-state="open"` is stamped synchronously BEFORE `showPopover()` in the toggle-driven trio (dropdown/popover/context-menu) — the popover `toggle` event is a queued task, and a paint in the gap flashed one closed-state frame (routine in inactive windows, occasional in active ones). The `<dialog>` trio (dialog/alert-dialog/sheet) keeps tw-animate keyframes: its close is JS-intercepted, so exits get their frames.

## nova density
- DECISION (2026-07-24, "Full density retarget"): gsxui's visual-parity target flips from shadcn's **new-york-v4** registry style to **nova** — the style ui.shadcn.com actually renders as its default today. new-york-v4 remains the STRUCTURAL/markup reference (slots, parts, behavior JS, the color/theme system, dark-mode variants) — this retarget touches metric tokens ONLY: heights, widths, paddings, gaps, radii, font sizes, icon sizes, and the shadow-presence deltas nova's own CSS drops. Colors, focus-ring colors, dark: variants, and behavior are explicitly out of scope and untouched. Full rationale, per-component before/after token tables, and the task-by-task execution log live in the committed map and plan: `docs/superpowers/plans/2026-07-24-nova-density-map.md` (source of truth for every token; nova CSS reference `style-nova.css`, structural reference `radix/ui/*.tsx`) and `docs/superpowers/plans/2026-07-24-nova-density-retarget.md` (the 8-task execution plan, `.superpowers/sdd/progress.md` "NOVA DENSITY RETARGET" section carries the per-task adjudication notes). 27 of gsxui's components carried a metric delta and were retargeted (button, input, textarea, native-select, checkbox, toggle, field, dropdown, context-menu, popover, hover-card, tooltip, dialog, alert-dialog, sheet, card, alert, accordion, tabs, empty, item, input-group, button-group, badge, breadcrumb, pagination, progress); 8 had no delta and 4 have no nova counterpart (aspect-ratio, collapsible, spinner, icon) and were left untouched.
- ADAPT (icon-adjacent padding, button + toggle): nova replaces the old `has-[>svg]:px-*` selector with directional `has-data-[icon=inline-start]:pl-*` / `has-data-[icon=inline-end]:pr-*`, which requires stamping `data-icon="inline-start|inline-end"` on icon children — a markup change out of scope for a metric-only retarget. Both components keep the existing `has-[>svg]:px-*` MECHANISM and substitute nova's numeric value in its place (e.g. button default `has-[>svg]:px-3` → `has-[>svg]:px-2`, nova's inline-start figure) — same selector shape, nova's number. See each component's own doc comment in `ui/button.gsx`/`ui/toggle.gsx` for the inline note.
- PORT (button-group corner mechanism): nova inverts how button-group zeroes/restores corner radii at the ends of a row. gsxui's pre-nova mechanism (zero every inner corner via `[&>*:not(:first-child)]:rounded-l-none` / `[&>*:not(:last-child)]:rounded-r-none`, vertical analog `rounded-t/b-none`) is KEPT as the base — nova's own CSS starts from the same zero-inner-corners posture. What's ADDED on top is nova's supplementary restore-outer-corner rule, which force-restores the true end child's outer radius (`[&>[data-slot]:not(:has(~[data-slot]))]:rounded-r-lg!` horizontal / `rounded-b-lg!` vertical) rather than relying solely on the never-touched first/last-child selectors — this is a structural port (new selector shape), not a token swap, because gsxui's `button-group` also composes `native-select`'s trigger which needs the same restore. `## button-group` carries the per-selector detail.
- NOT ADOPTED (notes-only, out of scope — color/structure, not metric): nova's popover-family surfaces (dropdown/context-menu/popover/hover-card/tooltip content, dialog, alert-dialog, card) swap `border` for `ring-1 ring-foreground/10` — a color/box-model change (ring sits outside the border box, so the inner content box shifts by 1px/side), not a metric-token substitution, so it stayed `border` throughout this retarget. Likewise nova's several display-model changes (e.g. alert's `grid-cols-[0_1fr]` + conditional grid-cols collapsing to a plain `grid` + `has-[>svg]:grid-cols-[auto_1fr]`) are prose/notes in the map, not applied `delta:` tokens — ledgered per-component as NOTE entries there, not implemented here. Both classes of change are candidates for a future, separately-scoped pass; this retarget's Global Constraint was "metric tokens ONLY."
- DELTA (border→ring-1 swaps NOT adopted — restated for searchability): see NOT ADOPTED above; `border` is retained everywhere nova moved to `ring-1`.
- BEHAVIOR NOTE (card footer, now unconditional band): nova's `CardFooter` is always a full-bleed bordered band (`border-t p-(--card-spacing)`, root gains `has-data-[slot=card-footer]:pb-0` so the band sits flush against the rounded bottom corners) rather than the old conditional `[.border-t]:pt-6` (border/padding only applied when a caller also passed a `border-t` class). Every `CardFooter` now renders with its top border and full padding regardless of caller classes — a visible behavior change for any existing caller that relied on the old opt-in-via-`border-t` convention, not just a spacing tweak. Ledgered in detail under `## card`.
- SHADOW-PRESENCE (removals where nova drops a shadow, no shadow additions): button outline variant's `shadow-xs`, input's `shadow-xs`, input-group's `shadow-xs`, checkbox's `shadow-xs`, button-group text's `shadow-xs`, dialog/alert-dialog content's `shadow-lg` (alert-dialog additionally has no shadow at all, ring-1 only), textarea's `shadow-xs`, native-select's `shadow-xs`, toggle-outline's `shadow-xs`, card's `shadow-sm`, and radio/switch's `shadow-xs` (`## radio`, `## switch`) are all removed to match nova's CSS, which drops them outright rather than replacing them with something else. No component gained a new shadow in this retarget.
- Verification: each of the 7 implementation tasks (`ND Task 1`–`ND Task 6` plus this Task 7) ran `go tool gsx generate && go test ./...`, re-pinning any failing class-string pins via `scripts/repin.py` against the map's stated deltas, then `make check`, one commit per task — the full adjudication trail is `.superpowers/sdd/progress.md`'s "NOVA DENSITY RETARGET" section.

## alert
- WIN: `cva()` variant map replaced by `switch` inside `class={}` (default |
  destructive), the same idiom as badge/button. No `data-variant` stamp —
  shadcn's own Alert doesn't stamp one either (unlike Badge/Button), so
  there's nothing to port.

## alert-dialog
- FIX (`AlertDialogFooter` chrome, 2026-09-14 — a real drift, not a ledgered
  divergence): `.gsxui-recipe-alert-dialog-footer` carried
  `-mx-4 -mb-4 rounded-b-xl border-t bg-muted/50 p-4` in ALL EIGHT styles. Those
  six tokens are `style-nova.css`'s own `.cn-alert-dialog-footer` rule, and nova
  is the only one of the eight upstream sheets that HAS such a rule — every
  other style leaves the footer to the style-invariant base
  (`flex flex-col-reverse gap-2 sm:flex-row sm:justify-end`, identical in
  `apps/v4/registry/new-york-v4/ui/alert-dialog.tsx` and
  `apps/v4/registry/bases/radix/ui/alert-dialog.tsx`, and already quoted
  verbatim in the GAP entry below). So in luma, lyra, maia, mira, rhea, sera and
  vega the footer rendered as nova's full-bleed muted end-bar — negative margins
  cancelling the content's padding, its own `p-4`, a top border, a muted fill
  and a bottom radius — where upstream draws a plain right-aligned row of
  buttons sitting inside the dialog's own padding. Fixed at the source
  (`registry/styles/<style>/alert-dialog.css`); nova keeps the chrome, which is
  genuinely its own. Same failure mode as `## accordion`'s root FIX and
  `## item`'s `ItemTitle` FIX: a rule checked against `registry/styles/nova/`
  alone and generalised to all eight. `TestDialogFootersCarryNovaChromeOnlyInNova`
  pins both footers against it.
- NOTE (source revision, scoping only — corrected 2026-07-24): the `size` prop (`"default"|"sm"`) and `AlertDialogMedia` that `registry/new-york-v4/ui/alert-dialog.tsx` has grown at its current HEAD (`f31ed8198`) are out of scope for this task (its own wording, e.g. "shadcn wraps buttonVariants the same way" for Action/Cancel, matches the pre-refactor shape — the earlier commit `f1dd9c690` "update dark mode colors" calls `buttonVariants()` directly, current HEAD wraps `<Button asChild>` with `variant`/`size` passthrough instead), the same scoping call as avatar's `AvatarBadge`/`AvatarGroup`/`AvatarGroupCount` (`## avatar`). **This is scoping only, not a source-revision substitution**: every class STRING below is the current HEAD's, with only the genuinely `size`/Media-conditional selectors stripped — see the per-part breakdown in the GAP entry below for exactly which tokens that means, part by part (an earlier version of this port ported Header/Description from the older, pre-refactor revision's class strings wholesale instead of stripping conditionals off the current one; Header's pre-refactor `flex flex-col gap-2 text-center sm:text-left` is a materially different — and wrong, per this binding-to-disk rule — recipe from current HEAD's unconditional `grid grid-rows-[auto_1fr] place-items-center gap-1.5 text-center` base, caught in review and fixed; Footer/Title/Content's current-HEAD unconditional bases happened to already coincide with what was ported, so those needed no code change, only this note; Description's token order was also corrected to match, no visual difference).
- WIN: `AlertDialog`/`AlertDialogTrigger`/`AlertDialogContent` compose `ui.Dialog`/`ui.DialogContent` directly instead of re-deriving a second `<dialog>` machinery — an alert dialog IS a dialog that (a) cannot be light-dismissed by an outside click and (b) never renders the injected close X; every other behavior (top-layer stacking, Esc-to-close, trigger/content proximity wiring, `data-state`, aria wiring) is identical, so `ui/dialog.js` is reused unmodified except for the one opt-out below. This is also what makes `alert-dialog`'s derived dependency chain `[button dialog]` (`registry.Deps("alert-dialog")`) pull `ui/dialog.js` transitively for the CLI, even though `alert-dialog` has no behavior module of its own (`HasJS("alert-dialog")` is false).
- MECHANISM (the one `ui/dialog.js` change this task makes): a `<dialog>` carrying `data-gsxui-dialog-static` is skipped by the backdrop-click light-dismiss handler — one early `if (dialog.hasAttribute("data-gsxui-dialog-static")) return;` ahead of the existing rect check. Esc (the `cancel` listener), the close button/`data-gsxui-dialog-close` handler, and the `toggle`-driven state sync are all untouched — only the backdrop-click path is gated. `AlertDialogContent` stamps the attribute unconditionally; any `ui.DialogContent` can opt into the same behavior directly.
- NOTE (parity, the reason for the mechanism above): Radix's own `AlertDialog` ignores outside/backdrop clicks entirely while Esc still closes it (`AlertDialogPrimitive.Content` sets `onPointerDownOutside`/`onInteractOutside` to `preventDefault` by default, `onEscapeKeyDown` does not). `data-gsxui-dialog-static` plus native `<dialog>`'s own Esc-fires-`cancel` behavior reproduces exactly that split — outside clicks are inert, Esc still works — without a second dismissal mechanism to keep in sync with Dialog's own.
- GAP: `AlertDialogPortal`/`AlertDialogOverlay` are not ported — same reasoning as `## dialog`'s own WIN: the native `<dialog>` top layer replaces Portal and `::backdrop` (already on `DialogContent`, inherited via composition here) replaces Overlay. Nothing under `AlertDialogContent` in this port ever needs a portal or a separate overlay element to target.
- GAP (out of scope, see the source-revision NOTE above): `AlertDialogContent`'s `size` prop (`"default"|"sm"`) and `AlertDialogMedia` are not ported — `data-size` and `data-slot="alert-dialog-media"` are never stamped anywhere in this port, so every selector conditioned on either can never match. Per part, against current HEAD (`f31ed8198`):
  - `AlertDialogHeader` drops only the three conditional tokens — `has-data-[slot=alert-dialog-media]:grid-rows-[auto_auto_1fr]`, `has-data-[slot=alert-dialog-media]:gap-x-6`, and the `sm:group-data-[size=default]/alert-dialog-content:*` triple (`place-items-start`, `text-left`, `has-data-[slot=alert-dialog-media]:grid-rows-[auto_1fr]`) — and keeps its **unconditional base verbatim**: `grid grid-rows-[auto_1fr] place-items-center gap-1.5 text-center`. This base is NOT dead weight (unlike the conditional selectors) — it is Header's actual layout, always centered (see the ADAPT entry below).
  - `AlertDialogFooter` drops `group-data-[size=sm]/alert-dialog-content:grid` and `group-data-[size=sm]/alert-dialog-content:grid-cols-2`; its unconditional base, `flex flex-col-reverse gap-2 sm:flex-row sm:justify-end`, is ported verbatim and happens to be byte-identical to `DialogFooter`'s own (`## dialog`) — coincidence, not composition (still a separate element, not `DialogFooter` composed).
  - `AlertDialogTitle` drops `sm:group-data-[size=default]/alert-dialog-content:group-has-data-[slot=alert-dialog-media]/alert-dialog-content:col-start-2`; its unconditional base, `text-lg font-semibold` in the source, is retargeted by the nova density retarget to `text-base font-medium` (see the SHADOW-PRESENCE/`## nova density` entries and this component's own class string) rather than ported verbatim.
  - `AlertDialogContent` drops `group/alert-dialog-content` (a marker class solely for the `group-data-[size=*]/alert-dialog-content:*` selectors above, all dropped — nothing left to target it), `data-[size=sm]:max-w-xs`, and `data-[size=default]:sm:max-w-lg` (conditional; `DialogContent`'s own unconditional `sm:max-w-sm` already supplies a comparable max-width regardless — see the ADAPT entry below, which now DOES pass its own `max-w-xs sm:max-w-sm` tokens per the nova density retarget UPDATE).
  - `AlertDialogDescription` is unaffected by the `size`/Media refactor (`text-sm text-muted-foreground` unconditional in both revisions).
- FIX (Header alignment, 2026-09-14 — a real drift, not a ledgered divergence): every style's `.gsxui-recipe-alert-dialog-header` carries upstream's `sm:group-data-[size=default]/alert-dialog-content:place-items-start` / `:text-left` pair, but `AlertDialogContent` never stamped `data-size`, so the selectors compiled and never matched: the alert dialog rendered upstream's `size="sm"` centred layout at every width in all eight styles, where shadcn's default (`size="default"`) is left-aligned from `sm` up. `AlertDialogContent` now stamps `data-size="default"` (the one value gsxui renders, since `size` itself is not ported); `TestAlertDialogContentStampsDefaultSize` pins it. This supersedes the ADAPT below, which described the centred rendering as deliberate.
- ADAPT (Header layout, superseded by the FIX above — kept for the history of the port): `AlertDialogHeader`'s `grid grid-rows-[auto_1fr] place-items-center gap-1.5 text-center` base — two grid rows (title then description, in DOM/source order; `grid-auto-flow`'s default `row` placement needs no explicit `grid-row` on either child), centered on both axes — renders identically at every viewport width in this port, since the one thing that would left-align it at `sm`+ (the `size=default`-conditional pair dropped above) is out of scope. Visually verified via `site/examples/alertdialog/basic.gsx`'s rendered markup: title stacks directly above description, both horizontally centered, no left-alignment breakpoint — matches shadcn's own `size="sm"` appearance at every width (the one variant this port effectively always renders, since `size` itself isn't ported) rather than its `size="default"` (the actual shadcn default, left-aligned at `sm`+) — a real, deliberate visual GAP downstream of the `size`-prop scoping decision above, not a copy error.
- ADAPT: `AlertDialogContent` passes no `class` attr into its `ui.DialogContent` call at all. Diffed token-for-token, every utility the (pre-refactor) source's content class carries — `bg-background`, the fixed-centering/sizing set, `sm:max-w-lg`, and all six `data-[state=…]:animate-in/out`/`fade-*`/`zoom-*` tokens — is already present in `DialogContent`'s own base class (both dialogs share one centered-card recipe upstream). The one token that is not shared, a bare `grid`, is dropped rather than re-supplied: `DialogContent`'s own `open:grid` exists specifically so content stays `display:none` while the native `<dialog>` is closed (`## dialog`'s own ADAPT); an unscoped `grid` alongside a `open:`-scoped one is not a tailwind-merge conflict (variant scope is part of the conflict key — the same non-collision as accordion's rotate override, `## accordion`) and would silently defeat that mechanism. A first pass tried literally re-passing the full (minus-`grid`) string anyway to exercise the merge path per the task brief; it round-tripped every positional/spacing utility correctly (later occurrence wins, matching `## accordion`'s documented conflict semantics) but left the six `data-[state=…]` animation tokens **duplicated** in the output — the configured merger has no conflict-group entry for `tw-animate-css`'s classes at all (`## animations`' FINDING), so two byte-identical copies of the same token are not recognized as a merge conflict and both survive. Passing nothing sidesteps the duplication and produces the same net class as the (correctly deduped) alternative — at the time this entry was written, `AlertDialogContent`'s rendered class was exactly `DialogContent`'s own default. UPDATE (2026-07-24, nova density retarget): no longer the whole story — `AlertDialogContent` now DOES pass one class string, `class="max-w-xs sm:max-w-sm"`, into its `ui.DialogContent` call, merged through the same tailwind-merge pass reasoned about above (the `grid`/animation-token reasoning for passing nothing else is unaffected). This overrides `DialogContent`'s own `max-w-[calc(100%-2rem)] ... sm:max-w-sm` width pair with the nova density map's alert-dialog delta (`sm:max-w-lg → max-w-xs` + `sm:max-w-sm`, `docs/superpowers/plans/2026-07-24-nova-density-map.md` `## alert-dialog`) — alert dialogs render narrower than plain dialogs below the `sm` breakpoint, matching nova's `size="default"` width without porting the `size` prop/axis itself (still out of scope, GAP above). Every other non-variant token (`p-4`, `rounded-xl`, `border`, `text-sm`, the animate-in/out set) still arrives for free via composition, unchanged. Pinned as such in `TestAlertDialogContentPinned` — `role="alertdialog"`, `data-gsxui-dialog-static`, `hideCloseButton`'s permanently-true injected-X suppression, and now the max-width override distinguish an alert dialog from a plain one.
- WIN (presence-marker composition): `AlertDialog`, `AlertDialogContent`, `AlertDialogAction`, and `AlertDialogCancel` forward ordinary attributes into `Dialog`, `DialogContent`, or `Button` and add their own distinct `data-gsxui-slot-<name>` marker after `{ attrs... }`. The composed component keeps its own marker too, so one final element can carry, for example, both `data-gsxui-slot-alert-dialog-action` and `data-gsxui-slot-button`. There is no generic scalar `data-slot` override, `attrs.Has("data-slot")` guard, or slot-merging helper in the current contract.
- MECHANISM: `AlertDialogTrigger` renders its own `<button>` rather than composing `DialogTrigger` — same button-in-button HTML trap, same fix (`## dialog` FINDING): children must be phrasing content, and a styled trigger should be one `<ui.Button>` carrying `data-gsxui-dialog-trigger`, `data-gsxui-slot-alert-dialog-trigger`, and the trigger's static ARIA attributes directly, not a `Button` nested inside this wrapper. The site example (`site/examples/alertdialog/basic.gsx`) demonstrates the recommended idiom rather than the wrapper, mirroring `ui/dialog`'s own example.
- GAP (narrow): `asChild` is not ported anywhere in this component — `AlertDialogAction`/`AlertDialogCancel` wrap `ui.Button` directly (composition, not Slot-cloning) instead of shadcn's `<Button asChild><AlertDialogPrimitive.Action/></Button>`, and `data-gsxui-dialog-close` is the attribute-idiom replacement for what `asChild` wires up in the original. Same narrow gap already covered by `## dialog`'s MECHANISM entry.
- Registry: `alert-dialog.gsx` imports nothing from `ui/icon`; `AlertDialog` calls `ui.Dialog` and `AlertDialogAction`/`AlertDialogCancel` call `ui.Button` (flat-package intra-package edges, same shape as `## dialog`'s own `button` dep) — `registry.Deps("alert-dialog") == ["button", "dialog"]`, pinned in `internal/registry/registry_test.go`.

## aspect-ratio
- ADAPT: shadcn's `AspectRatio` is a bare passthrough onto Radix's `AspectRatioPrimitive.Root`, which renders the classic padding-hack pair — an outer `position:relative; width:100%; padding-bottom:calc(100% / ratio)` div (`ratio` set as an inline style computed from a numeric `ratio` prop) wrapping an inner `position:absolute; inset:0` div that actually holds the children. This port drops both divs and both computed styles for the single-property CSS `aspect-ratio` declaration on one div — no wrapper-within-wrapper, no percentage arithmetic to reproduce, and (a real capability gap Radix's hack technique predates) native browser support for intrinsic-size media inside the ratio box that the padding-hack couldn't give for free.
- ADAPT: `ratio` is a Go `string`, not a `float`/`number` — callers write the literal CSS `aspect-ratio` value, e.g. `ratio="16 / 9"` (`aspect-ratio` also accepts a bare number, `ratio="1.5"`), instead of a numeric ratio the component would have to stringify itself.
- MECHANISM: `AspectRatio` parses the CSS `aspect-ratio` grammar (`auto || <ratio>`, where `<ratio>` is `<number> [ / <number> ]?`) and branches on the recognised form, instead of wrapping the value in `gsx.RawCSS`. gw's CSS value filter — a port of `html/template`'s — rejects `/` in an interpolated value, and `/` is `aspect-ratio`'s own required `<width> "/" <height>` separator, so the whole declaration previously had to be marked raw to get one character through. Each branch now writes the separator and the `auto` keyword as static template text and leaves each author-supplied number in its own `css\`\`` hole, where the filter still judges it: no hole can contribute a `/`, so none can open a CSS comment or start a second declaration, and nothing is trusted that was not first recognised as a number. A ratio the grammar does not cover is emitted unparsed and the filter alone decides — safe values render, hostile ones become the inert `ZgotmplZ`.

## avatar
- ADAPT: AvatarImage adds `absolute inset-0` (not in shadcn) — the image overlays the in-flow fallback, so the no-JS/pre-JS state renders correctly (fallback behind, image covers when loaded); `ui/avatar/avatar.js` syncs image/fallback visibility via capture-delegated `load`/`error`. Radix's mount-gated rendering can't exist server-side. RACE (verified in-browser, fixed): images that settle before this module imports (data URIs, cached, fast-local) already fired their `load`/`error` event before the delegated listener existed, so neither image nor fallback visibility ever synced — resolved with a settle-sweep (`img.complete` check over `[data-gsxui-avatar-image]`) run once at import and again on `window` `load`, covering the gap between; the capture-delegated handlers still cover every settle after import, including HTMX swaps.
- GAP: `AvatarBadge`, `AvatarGroup`, `AvatarGroupCount` (added to shadcn's
  registry after the base three parts) are not ported — out of scope for
  this task; only `Avatar`/`AvatarImage`/`AvatarFallback` per the task
  brief.
- ADAPT: `Avatar`'s `size` prop (default/sm/lg) is dropped along with it, so
  `data-size` is never stamped and the size-keyed selectors that depend on
  it are dead weight — `group/avatar` and `data-[size=lg]:size-10
  data-[size=sm]:size-6` are dropped from `Avatar`'s class, and
  `group-data-[size=sm]/avatar:text-xs` from `AvatarFallback`'s (the same
  "drop the selector, don't ship dead CSS" call as dialog's close-button
  `data-[state=open]:...` ADAPT). `size-*` stays fully overridable via the
  ordinary caller-class-merge mechanism on `Avatar`/`AvatarFallback`
  directly.
- FIX (theme-creator-parity Task 4, found reviewing the expanded preview by eye): `AvatarFallback`'s own class carried colour (`bg-muted`/`text-muted-foreground`) and `rounded-full` but never `size-full`/`items-center`/`justify-center` — as a flex child with no explicit size, it shrank to fit its text instead of filling `Avatar`'s circle, and that text was never centered within it. Invisible at the default `size-8` (close enough to look right by coincidence) but glaring at any larger caller override. `registry/canonical/avatar.gsx` now carries `size-full items-center justify-center` as a literal fragment alongside the recipe accessor, the same shape `Progress`'s own FIX above uses.
- FINDING: gsx's image-sink URL sanitizer requires the literal `;base64,` marker in data: URLs — percent-encoded data:image/svg+xml,... forms are blocked to about:invalid#gsx. The ergonomic authoring path is gsx's own `dataURL` std filter: author the image as plain `[]byte` and write `src={svgBytes |> dataURL("image/svg+xml")}` — the filter assembles the base64 form and the sink re-validates it (the f-string form ``src=f`data:image/png;base64,@{bytes}` `` also works; `gsx.RawURL` remains the per-value vouch for a pre-built URL). The avatar examples use the filter. The block itself is still silent — no generate-time diagnostic, the broken image is the first signal; upstream proposal filed as gsxhq/gsx#154 (generate-time diagnostic for always-blocked literals + strictly-validated percent-encoded acceptance).

## badge
- WIN: `cva()` variant map replaced by `switch` inside `class={}`.
- GAP (narrow): shadcn's `asChild` tag-swapping (render the badge as an `<a>`)
  has no gsx equivalent — no dynamic tag. Behavior-attachment uses of
  `asChild` are covered by the data-attribute mechanism (see dialog).

## breadcrumb
- Straight port; no dropped tokens. shadcn's own `breadcrumb.tsx` has no Radix primitive underneath either — every part (`Breadcrumb`/`BreadcrumbList`/`BreadcrumbItem`/`BreadcrumbLink`/`BreadcrumbPage`/`BreadcrumbSeparator`/`BreadcrumbEllipsis`) is already a plain styled `<nav>`/`<ol>`/`<li>`/`<a>`/`<span>`, so this is the same "package-namespaced compound parts" shape as card, not an ADAPT.
- GAP (narrow): `BreadcrumbLink`'s `asChild` tag-swapping is dropped — it always renders a real `<a>`, which is shadcn's own default (`const Comp = asChild ? Slot.Root : "a"`) for the dominant/only realistic use anyway. Same narrow gap as button's `asChild`; behavior-attachment uses are covered by the data-attribute mechanism (see dialog).
- MECHANISM: `BreadcrumbSeparator`'s default child (shadcn's `{children ?? <ChevronRight />}`) and `BreadcrumbEllipsis`'s icon (`MoreHorizontal`) both come from `ui/icon` — `icon.ChevronRight` and `icon.Ellipsis`. Lucide renamed `MoreHorizontal` to `"ellipsis"` (verified against `ui/icon/icon_data.go`'s `"ellipsis"` entry: three `<circle>`s, the horizontal three-dot glyph, not `EllipsisVertical`'s rotated form) — the same rename precedent as Spinner's `Loader2Icon`/`icon.LoaderCircle` (see `## spinner`). This import is the `breadcrumb` → `icon` dependency `internal/registry` derives and `registry_test.go` pins.

## button
- GAP (narrow): `asChild` tag-swapping (no dynamic tag: `const Comp = asChild ? Slot : "button"`). Ported as `href` param rendering `<a>` — covers the dominant use. Behavior-attachment uses of `asChild` are covered by the data-attribute mechanism (see dialog).
- WIN: `type="button"` before `{ attrs... }` makes it an overridable default — positional spread precedence replaces prop-ordering conventions.
- WIN: `cva()` replaced by plain Go variant/size funcs shared by both branches.
- ADAPT (nova, destructive variant, dark hover): nova's `destructive` recipe now includes `dark:hover:bg-destructive/90` (`registry/styles/nova/button.css`), where upstream shadcn's `buttonVariants` keeps `dark:bg-destructive/60` unchanged through hover — dark-mode destructive buttons never lighten on hover upstream. This is a deliberate presentation decision, not a token-parity fix: `jstest/harness/style_contract.gsx:63` already asserted `bg-destructive/90` under the `destructive-hover` reference name before this branch, so the recipe was brought into line with a contract this repo had already committed to. See `CHANGELOG.md` for the user-facing note. `ui/button_test.go`'s pinned-render test note has been corrected accordingly — the default button pin is no longer "no ADAPT deviations apply."

## button-group
- WIN: shadcn's `buttonGroupVariants` cva map (`orientation`: horizontal/vertical) picks between two entirely static class blocks by the JS-resolved prop value — there are no `data-[orientation=...]:` selectors in `registry/new-york-v4/ui/button-group.tsx` to preserve. Ported via a `switch` inside `class={}`, the same idiom as badge/alert, not a CSS-side data-attribute selector.
- ADAPT: `data-orientation` is still stamped on `ButtonGroup`'s root via the house `|> default("horizontal")` pattern (see button.gsx/dropdown-menu.gsx), for consistency with every other data-variant stamp in this codebase. shadcn's own `data-orientation={orientation}` leaves the attribute entirely unset when `orientation` is undefined (no defaulting on the raw prop, only inside the cva call) — a narrow, cosmetic divergence.
- GAP (narrow): `ButtonGroupText`'s `asChild` tag-swapping is dropped, same shape as button's own `asChild`; always renders a `<div>`.
- NOTE: `ButtonGroupText` carries no `data-slot` in shadcn's own source either (every other button-group part does) — ported as-is, not "fixed," per the token-for-token rule.
- FIX (dead selector, `group/button-group` marker added 2026-09-28): `ButtonGroup`'s root never declared the `group/button-group` marker shadcn's own styled base carries (`registry/bases/radix/ui/button-group.tsx`'s `cn-button-group group/button-group ...`), while the `sera` style's own `.cn-button-group-text` rule reaches the text part through it — `group-has-[>[data-variant=outline]]/button-group:border-border`, ported faithfully into `registry/styles/sera/button-group.css` and the only place any of the 8 styles uses the marker. Without it the utility compiled to `:is(:where(.group\/button-group):has(>[data-variant=outline]) *)` and could never match, so a `ButtonGroupText` beside an `outline` Button kept `border-transparent` instead of taking `border-border` — an invisible seam where sera shows a visible one, in sera only. Same dead-selector class, and same one-literal fix, as `## field-label focus ring`'s own `group/field-label` MECHANISM entry; no `registry/styles/*/button-group.css` changes (they were already byte-faithful), and the marker is added unconditionally because upstream carries it in the base shared by all 8 styles, where it is inert in the other 7. Distinct from the THREE `data-slot`-referencing ButtonGroup rules the porter deliberately leaves out of the recipe (`internal/stylegen/port/mapping.go`'s `slotAttributeDrops`, and `assets/css/styles/default/button-group.css`'s own header) — those moved to the `@layer utilities` escape hatch on purpose; this marker was simply never declared.
- WIN: `ButtonGroupSeparator` calls `ui.Separator` directly (flat package, no re-implementation) — the `button-group` → `separator` dependency `internal/registry` derives and `registry_test.go` pins. Its `orientation = "vertical"` default (the opposite of `Separator`'s own `"horizontal"`) is resolved before the call via the same `|> default` mechanism, since `Separator`'s own default is baked into its own component.
- FIX (`size="sm"` group-context radius, 2026-11-09 — a real drift, not a
  ledgered divergence): `assets/css/styles/default.css`'s `@layer utilities`
  bump — the home ButtonGroup's corner geometry deliberately uses instead of a
  components-layer rule (see that block's own header) — listed
  `[data-size="xs"]`, `[data-size="icon-xs"]` and `[data-size="icon-sm"]` but
  not `[data-size="sm"]`, while upstream carries
  `in-data-[slot=button-group]:rounded-lg` on all FOUR of
  `.cn-button-size-{xs,sm,icon-xs,icon-sm}` (nova; vega's equivalent is
  `rounded-md`, and the other six styles have no such bump). The omission
  traces to `docs/superpowers/plans/2026-07-24-nova-density-map.md`, which
  recorded nova's `.cn-button-size-sm` without the token — upstream had added
  it by the time the pin was taken, and the density map was never re-read
  against the pin. Effect: a `size="sm"` Button inside a ButtonGroup kept its
  own `rounded-[min(var(--radius-md),12px)]` (8px at nova's `--radius:
  0.625rem`) on its leading corners while the same block's own last-child
  `rounded-e-lg`/`rounded-b-lg` restore already rounded its trailing corners to
  `--radius-lg` (10px) — the two ends of one group visibly disagreed, which is
  what distinguishes this from a deliberate drop. `sm` added to the existing
  selector list rather than ported onto the per-style recipes, matching how
  this file already handles the other three sizes.

- NOTE (upstream's `-ui-sdk` popover guard is deliberately not ported,
  2026-12-14): `05e73464` added
  `.cn-button-group-orientation-{horizontal,vertical}-ui-sdk`, the one rule in
  the whole new `-ui-sdk` suffix family that is NOT a pure data-* vocabulary
  restatement. It re-states the last-child corner restore with a
  `:not([popover])` guard on both the subject and the sibling test
  (`[&>[data-slot]:not([popover]):not(:has(~[data-slot]:not([popover])))]:rounded-r-lg!`)
  so a popup rendered in place inside the group cannot be mistaken for its last
  button and steal the trailing corners. Upstream left the SHARED
  `.cn-button-group-orientation-*` rules unguarded and scoped the guard to one
  base, so by this port's own suffix policy (`port.Ignored`, which now covers
  `-ui-sdk` as well as `-aria`) it stays out of the recipe — unlike
  `.cn-input-group`'s guard from `db0811db`, which upstream put in the SHARED
  rules and this port therefore carries (see `## input-group`'s 2026-12-14 PORT
  entry). Recorded rather than silently dropped because gsxui's native
  `popover="auto"` overlays render in place exactly as UI SDK's do, so the same
  exposure exists here — in `assets/css/styles/default.css`'s `@layer utilities`
  corner-geometry bump rather than in a recipe, per the `size="sm"` FIX above.
  Whether to guard it is a maintainer call on an upstream inconsistency between
  its own bases, not drift against a settled reference.

## calendar
- ADAPT (react-day-picker is not vendored — the month engine is ours): shadcn's `calendar.tsx` (`docs/superpowers/plans/2026-07-25-calendar-source-map.md`) wraps `react-day-picker`'s `DayPicker`, which owns date math, selection, and keyboard behavior internally. gsxui has no equivalent dependency to wrap, so `monthGrid` — the 42-cell six-week grid builder — is a from-scratch Go implementation in `ui/calendar.gsx`, with a byte-for-byte JS twin in `ui/calendar.js` (same contract, same UTC-throughout arithmetic, month 0-based in JS to match `Date`'s own convention). JavaScript constructs UTC dates through `utcDate`/`setUTCFullYear`, not `Date.UTC`: ECMAScript remaps numeric years 0–99 to 1900–1999, while Go preserves the exact year. The two must produce identical grids for the same `(year, month, weekStartsOn)` input — `jstest/specs/calendar.spec.ts`'s `"Go and JS agree on …"` tests (a family covering 28-day February, leap February, a month starting exactly on the week start, a month needing all 6 rows, a year boundary, and exact years 0000/0099, plus dedicated loaded/loaded-range variants for selection, disabled rules, and range flags) navigate client-side to a month and diff the resulting 42-cell state against the server's own render of that same month. This is the single largest risk this port carries (Task 6 review, fix round 1: an init-time repaint bug once made every agreement test compare JS to JS, masking a real JS-only `monthGrid` off-by-one for a full review round) and the reason the test exists at all, rather than trusting the two implementations to stay in sync by inspection.
- ADAPT (fixed six-row grid, where react-day-picker sizes four to six): react-day-picker's own `getMonths.js` builds each month's grid from that month's real first/last week (4–6 rows) and only pads to a fixed 42-cell grid when the caller opts into `fixedWeeks: true` — not the default. gsxui always renders six rows. Reason: a fixed cell count lets `calendar.js` update the 42 existing day cells' `textContent`/`data-*` in place on every navigation, never adding or removing a cell — which is what keeps every class string authority in `ui/calendar.gsx` alone (`.gsx` is what Tailwind scans; `.js` never builds a class string) and what lets focus survive navigation (the same `<button>` element that had focus before a prev/next click still has it after, just repainted to a different day). Consequence: the grid has constant height regardless of how many weeks a given month actually spans — a real, visible divergence from upstream's own variable-height months, not just an implementation detail.
- ADAPT (`captionLayout="dropdown"` defaults its year range): react-day-picker requires the caller to supply `startMonth`/`endMonth` for a dropdown caption — without them, `getYearOptions` returns `undefined` and the year `<select>` has no options at all (source map §7.4). `ui.Calendar`'s `fromYear`/`toYear` are optional; `calendarNavBounds` (`ui/calendar.gsx`) defaults them to current year −100 / +10 when zero, so `captionLayout="dropdown"` alone is never a broken caption. The `dropdown` example (`site/examples/calendar/dropdown-menu.gsx`) passes `fromYear`/`toYear` explicitly with a realistic birthdate-picker-shaped span; `bounded.gsx` separately pins both to the *same* year to make the navigation bound reachable in a handful of clicks for its own browser test.
- ADAPT (the `dropdown` className slot is dropped, along with `caption_label`'s dropdown-layout arm): react-day-picker's own dropdown caption is a semi-transparent-overlay trick — `Dropdown.js` layers a visible, `aria-hidden` `<span>` showing the selected option's label plus a chevron (styled via `caption_label`'s `captionLayout!=="label"` ternary arm) over a second, fully invisible `<select>` (`classNames[UI.Dropdown]`, source map §2: `absolute inset-0 bg-popover opacity-0`). gsxui's `captionLayout="dropdown"` instead renders `ui.NativeSelect` as-is — a real, always-visible, styled `<select>` (`ui/calendar.gsx:130-141`) — so there is no second invisible control and no faux label span for either the `dropdown` slot or `caption_label`'s dropdown arm to attach to; both are dropped, not silently carried. Consequence (Task 3, `.superpowers/sdd/2026-07-25-calendar/progress.md:30`): the dropdown caption renders at `NativeSelect`'s own generic sizing rather than nova's compact caption scale (`.cn-calendar-caption-label`'s `h-6 pr-1 pl-1.5`, source map §6) — no test covers visual sizing, so this is invisible to CI, and the `dropdown` example (`site/examples/calendar/dropdown-menu.gsx`) is the only place to see it live.
- ADAPT (range semantics match upstream's `resetOnSelect: true`, not its default `addToRange`): react-day-picker's own default range behavior (`useRange.js`, source map §7.1) delegates every click to `addToRange`, which extends or replaces the existing `{from, to}` by date-arithmetic rules of its own. gsxui's `commitRange` (`ui/calendar.js`) instead implements the strict two-click machine that is upstream's `resetOnSelect: true` *opt-in* shape: no `from` set → set `from`; `from` set, no `to` → set `to`, swapping if the click precedes `from`; both already set → start over with a new `from`, discarding the old range entirely rather than extending it. `ui.Calendar` has no `resetOnSelect`/`excludeDisabled`/`min`/`max` parameters to switch this at the call site — there is exactly one range behavior, and it is upstream's non-default one.
- ADAPT (cell-level `range_start`/`range_middle`/`range_end` className slots are not ported): react-day-picker's own `classNames.range_start`/`range_middle`/`range_end` (`rounded-l-md bg-accent` / `rounded-none` / `rounded-r-md bg-accent`, source map §2) attach to the `<td>` cell. gsxui's DOM contract puts every range/selection data attribute on the `<button>`, not the cell (`data-range-start`/`data-range-middle`/`data-range-end`, already live via `calendarDayButtonClass`) — there is no cell-level `data-range-*` attribute to gate an equivalent cell class on, and adding one solely to reintroduce this slot would contradict the fixed DOM contract task 1 established. The button fills the cell edge-to-edge, so the range band stays visually continuous without it.
- PORTED (the `hidden` className slot, and `showOutsideDays` with it): an earlier revision of this ledger recorded `hidden` (`invisible`) as unportable because "no `data-hidden` attribute exists in gsxui's DOM contract", and recorded `ui.Calendar`'s `showOutsideDays` parameter as declared-but-read-nowhere. The final whole-branch review fixed both together, and the premise of the first turned out to be wrong about upstream too. react-day-picker 9.14.0's `helpers/createGetModifiers.js` does not remove a hidden day's cell: `showOutsideDays: false` sets `modifiers.hidden`, `DayPicker.js` still renders the `<td>` — carrying its own `data-hidden={modifiers.hidden || undefined}` — so the row keeps its seven columns, and only the DayButton inside is skipped (`!modifiers.hidden && isInteractive ? DayButton : …`); `classNames.hidden` is `invisible` rather than `hidden` precisely because the cell still occupies layout. That is the same shape as this port's fixed-42-cell grid, so `data-hidden` is now part of the DOM contract (bare presence on the cell, like `data-outside`/`data-today`/`data-disabled`), `calendarDayClass` carries `data-hidden:invisible`, and the resolved flag reaches the client as `data-gsxui-calendar-show-outside-days` so `calendar.js` can re-derive it for a month the server never rendered. The one thing gsxui cannot copy is skipping the button: `calendar.js` may never create or destroy an element, so the button is BLANKED instead — empty text, `tabindex="-1"`, `aria-hidden="true"`, native `disabled`. Hidden days are therefore OUT of the roving tab sequence, deliberately the opposite of the call made for DISABLED days (which stay in it): an invisible focusable button is a screen-reader trap, whereas a visible disabled one is a legitimate stop.
- ADAPT (`showOutsideDays` defaults to FALSE, where shadcn's prop defaults to true): shadcn's `calendar.tsx` declares `showOutsideDays = true` in its own parameter destructuring. gsxui has no way to give a `bool` component parameter a non-zero default — `|> default(…)` cannot distinguish "caller passed false" from "caller passed nothing" for a bool — so `<ui.Calendar/>` with the parameter omitted hides the padding days rather than showing them. Every shipped example passes it explicitly, and the parameter is not optional in spirit: it is one of the fourteen the design doc calls for. Recorded rather than papered over with an inverted `hideOutsideDays` parameter, which would have diverged from upstream's own name.
- MECHANISM (today is reconciled client-side): the server marks `data-today` from `time.Now().UTC()` — the server has no timezone of its own in this computation, it is pinned to UTC unconditionally, so server and client can disagree the instant a client isn't on the UTC calendar date (e.g. a client west of UTC, still on "yesterday" at 8pm local while UTC has already rolled over). On load, `reconcileToday` (`ui/calendar.js`) re-marks `data-today` from `clientToday()` — the client's own local calendar date, read via the local `Date` getters and normalized to UTC midnight for direct comparison against the UTC-midnight grid — touching only that one attribute on the 42 cells, not a full repaint. The client's local date wins; this is the one place server and client are expected to legitimately disagree, and the only attribute JS ever corrects independent of user interaction.
- MECHANISM (zero-value displayed month): `month.IsZero()` resolves before the grid reads it. Range mode prefers a non-zero `from`; otherwise the first `selected` date wins; otherwise the server's current UTC date wins. Selection-derived dates pass through `dayOnly`, so the month displayed on first paint is the same UTC calendar month used by selection comparison and serialization.
- MECHANISM (lossless multiple-mode form bridge): single mode renders one hidden input; range renders the `name` / `name+"-to"` pair; multiple renders one hidden input per selected ISO date, all with the caller's exact `name`, so native submission and `FormData.getAll(name)` carry every value. An unselected multiple calendar keeps one empty marked placeholder. `calendar.js` may create and remove only these `data-gsxui-calendar-hidden-multiple` controls as selection changes; the fixed-DOM rule protects the 42 day cells whose identity preserves focus, not unrelated form controls.
- MECHANISM (disabled roving stop remains reachable): disabled days outside the roving stop keep native `disabled`. A disabled day that is live-focused or owns the sole `tabindex="0"` uses `aria-disabled="true"` without native `disabled`, so Tab and arrow-key focus can enter or remain in the grid while click/Enter/Space still commit nothing. Hidden outside days remain natively disabled and untabbable.
- MECHANISM (form reset and reviewed mixed-form overlap): Calendar snapshots its server-rendered selection, then after native reset completes restores that selection, clears live/sticky focus state, synchronizes the hidden bridge, and navigates to the client's current month. Combobox also reflects its native bridge after reset. A form containing both therefore intentionally matches both modules' `reset:false` handlers; `jstest/support/selector-allowlist.ts` records that exact reviewed pair, and `calendar/form.gsx` plus the mixed reset browser regression prove the handlers restore disjoint descendants correctly.
- GAP: multi-month (`numberOfMonths`), week numbers (`showWeekNumber`), custom modifiers, and the footer (`props.footer`) are not ported. Multi-month, week numbers, custom modifiers and the footer are plain scope cuts with no equivalent mechanism at all yet, ledgered here rather than reproduced.
- ADAPT (locale text): `Calendar` takes `locale CalendarLocale` (wide and short month names, an optional in-date `MonthsFormat` — upstream's caption is date-fns `"LLLL y"` (stand-alone) and its day label `"PPPP"` (format context), so ru captions `июнь` and labels `29 июня` (#43) — wide and short weekday names, `Caption` and `DayLabel` patterns over `{month}` `{year}` `{weekday}` `{day}`, and a ten-rune `Digits` set) in place of react-day-picker's `locale`/`formatters`. The zero value is English. The server writes the client-needed parts to `data-gsxui-calendar-locale` and `calendar.js` composes captions and day labels from that attribute, never from its own constants, so navigation text matches first paint by construction (`jstest/specs/calendar.spec.ts`, the localized agreement diff). The nav buttons' `aria-label`s are `i18n.T` messages (see `## internal messages`). Day buttons carry react-day-picker's `labelDayButton` decorations, `Today, {date}` then `{date}, selected` (the committed selection; range mode covers from through to, a hover preview does not count). Each is one `i18n.T` pattern on the root (`data-gsxui-calendar-label-today`/`-selected`) that `calendar.js` applies, since today is the client's date and selection changes client-side; the server writes the plain `DayLabel`, so first paint without JS is undecorated. `calendar.js` keeps the plain label as `data-gsxui-calendar-day-label` so decorating is idempotent, and on load wraps the server's own label rather than recomputing it, keeping the agreement diffs real.
- Registry: `calendar.gsx` imports `ui/icon` (the nav chevrons) and `ui/native-select` (the dropdown caption's `<select>` pair) — `registry.Deps("calendar")` is `["i18n", "icon", "native-select"]`, pinned in `internal/registry/registry_test.go`. `HasJS("calendar")` is `true` (`ui/calendar.js`).

## card
- Straight port; package-namespaced compound parts (`card.CardHeader`) replace module exports. No divergences.

## collapsible
- WIN: Radix `CollapsiblePrimitive.Root`/`Trigger`/`Content` (client `open`/`onOpenChange` state, no visual output of its own) is replaced by a single un-grouped native `<details>`/`<summary>` pair — exactly Accordion's mechanism (see `## accordion` above), minus Accordion's `name`-grouping concern: shadcn's `collapsible.tsx` is a lone Root+Trigger+Content triple, not a Root+Item pair, so there is no exclusive-open-within-a-group behavior to model and no `name` param on `Collapsible`.
- WIN: `Collapsible`'s `open bool` server-renders the initial expanded/collapsed state as the native `open` boolean attribute (Go zero value `false` = collapsed, matching shadcn's `defaultOpen` unset) — it is `defaultOpen`, not a controlled `open`/`onOpenChange` pair; thereafter, toggling is entirely native `<details>` behavior, no hydration step.
- NOTE: `registry/new-york-v4/ui/collapsible.tsx` is a bare `data-slot` passthrough — none of its three parts carry a single class string. `Collapsible` and `CollapsibleContent` port with zero classes of their own (nothing to carry token-for-token, and nothing added).
- ADAPT: `CollapsibleTrigger` gains `list-none [&::-webkit-details-marker]:hidden`, classes absent from shadcn's source, for the same reason Accordion's trigger carries them (`## accordion` ADAPT above): a real `<summary>` draws a native disclosure triangle marker (`::marker`, suppressed by `list-none`; WebKit's separate `::-webkit-details-marker`) that Radix's `<button>`-based trigger never had to suppress. Without both, shadcn's chevron renders alongside a browser-drawn triangle.
- MECHANISM (asChild replaced by direct composition, not the data-attribute idiom): shadcn's own demo (`registry/new-york-v4/examples/collapsible-demo.tsx`) wraps a real `<Button>` inside `<CollapsibleTrigger asChild>` so an actual button element becomes the trigger while Radix's Trigger contributes only behavior/ARIA. Here neither `asChild` nor the `data-gsxui-*`-attribute idiom (dialog's MECHANISM, `## dialog` above) applies: a bare `<summary>` already IS the clickable disclosure control (native semantics, nothing to attach a handler to), and `<button>` is valid phrasing content inside `<summary>` (unlike `DialogTrigger`'s button-in-button trap, `## dialog` FINDING) — so callers compose `<ui.Button>` (or anything) directly as `CollapsibleTrigger`'s child with no wrapper, cloning, or special attribute at all: `<ui.CollapsibleTrigger><ui.Button variant="ghost" size="icon"><icon.ChevronsUpDown/></ui.Button></ui.CollapsibleTrigger>`.
- GAP: no `data-state` is stamped anywhere in this port — there is no `collapsible.js`, same as Accordion has no `accordion.js`. shadcn ships no `data-[state=open]`/`data-[state=closed]` selectors on Collapsible in the first place (unlike Accordion's Radix-sourced `animate-accordion-down`/`up`, which motivated Accordion's CSS-only `::details-content` replacement — see `## accordion` MECHANISM), so there is no animation block to port or replace: CSS consumers wanting open/closed-driven styling target the ancestor `<details>`'s native `[open]` attribute instead, the same substitution Accordion's chevron rotation uses (`[[open]_&]:...`-shaped selectors, not `data-[state=open]:...`).
- Registry: `collapsible.gsx` imports nothing from `ui/icon` and calls no other component — `registry.Deps("collapsible")` is empty, same shape as `kbd`/`aspect-ratio`/`progress`. (The site example composes `ui.Button` and `ui/icon`, but `internal/registry` only scans `ui/*.gsx`, not `site/examples/`, so that composition has no effect on derived deps.)

## command
- WIN (`aria-controls`, issue #47): cmdk wires the input to the list. `CommandInput` and `CommandList` are separate components, so `command.js` stamps it at init, generating the list's `id` when the caller gave none.
- WIN (`CommandList` `aria-label`): cmdk's List default, `Suggestions`, as an overridable `i18n.T` message.
- FIX (`CommandSeparator` is `aria-hidden`, not cmdk's `role="separator"`, issue #47): a `listbox` may own only options and groups (`aria-required-children`). Same ruling as `ComboboxSeparator`.

## combobox
- FIX (icon buttons named, issue #47): the trigger and clear buttons render only an icon and shadcn passes no label. They carry `i18n.T` labels `Open popup` and `Clear selection`, Base UI's own demo labels; `ComboboxTrigger`'s and `ComboboxClear`'s are overridable through attrs.
The Base UI (`@base-ui/react`) filtered listbox (`registry/new-york-v4/ui/combobox.tsx`) — NOT the legacy Command+Popover "combobox" recipe some registries ship under the same word. Parts: `Combobox`/`ComboboxInput`/`ComboboxTrigger`/`ComboboxClear`/`ComboboxContent`/`ComboboxList`/`ComboboxItem`/`ComboboxGroup`/`ComboboxLabel`/`ComboboxEmpty`/`ComboboxSeparator`. Built on `ui/combobox.js`, which restates `ui/select.js`'s value model/form bridge/popover machinery for an input trigger and layers on a `command.js`-style focus-stays-in-the-input highlight cursor.
- FINDING (demo location, dead end avoided): `registry/new-york-v4/examples/combobox-*.tsx` are the OLD Command+Popover pattern (`Command`/`CommandInput`/`CommandItem` + `Popover`/`PopoverTrigger`/`PopoverContent`) and import nothing from `ui/combobox` — confirmed by `grep -rl "ui/combobox" registry/new-york-v4/examples/` returning zero hits. The real demos for this component live at `apps/v4/examples/base/combobox-*.tsx` (11 files), confirmed structurally identical to `registry/new-york-v4/ui/combobox.tsx` (same exports, same `data-slot`s) against `content/docs/components/base/combobox.mdx`. `basic`/`groups`/`clear` were ported as this port's own site examples, plus a `form` example demonstrating the hidden bridge; `multiple`/`custom`/`invalid`/`disabled`/`auto-highlight`/`popup`/`input-group`/`rtl` are out of this pass's scope (multi-select chips are a GAP below; the rest are prop-toggle variants not required by the task brief).
- GAP (`ComboboxValue` follows the deferred popup composition): shadcn's current source exports `ComboboxValue` for its button-triggered popup variant, but that variant requires a different anchoring and value-reflection mechanism from this port's shipped input-triggered composition. The earlier port exposed the inert span anyway and inserted it beneath Basic's input only to exercise the style contract, producing a disconnected "Choose a framework" label that the runtime never updated. `ComboboxValue` is not shipped until the popup composition itself is implemented and behavior-tested; Basic now matches shadcn's input-only composition.
- ADAPT (filter: `contains`, web-verified — NOT read from `@base-ui/react`'s own source): `@base-ui/react` is absent from this checkout, so unlike every other traced-from-`dist/` mechanism in this file, the filter algorithm couldn't be read from package source. It was instead resolved from Base UI's published docs and issue tracker (web-verified, not a source read): the default is `useFilter().contains`, an `Intl.Collator`-backed BOOLEAN match at `sensitivity: "base"` (case- and accent-insensitive), mirroring React Aria's own implementation. It returns a boolean, not a score — there is NO ranking and NO reordering, a real divergence from `## command`'s own `commandScore` fuzzy-ranking engine (a verbatim port of the `command-score` npm package). `ui/combobox.js` therefore only hides/shows items on every keystroke; it deliberately does NOT port `command.js`'s DOM-reordering pass.
- GAP (no shared JS with `ui/command.js`, `registry.Deps` reasoning): a JS `import` from `combobox.js` into `command.js` (or vice versa) would be invisible to `internal/registry.Deps`, which derives a component's dependency list by `go/parser` over the generated `ui/*.x.go` — Go source only. `command.js`'s `commandScore` ranking engine (and `combobox.js`'s own `contains` matcher) have no Go representation to scan, so an import edge between the two JS files would silently vanish from CLI vendoring: installing `combobox` would never pull `command.js`, or vice versa, even though the JS `import` graph said it should. `combobox.js` duplicates its own ~15-line matcher and highlight loop rather than import `command.js` at all — the same reasoning `## select`'s bespoke typeahead (not `command.js`'s scorer) already established.
- MECHANISM (open/close + form bridge, restated from `## select`): `ComboboxContent` rides `SelectContent`'s exact popover machinery — `popover="auto"` (top layer, light dismiss, free Esc), position:fixed anchoring (below the input's `InputGroup` here, rather than below a trigger button), and `data-state="open"` stamped synchronously BEFORE `showPopover()` (the flash-avoidance rule, `## animations`). The discrete-transition enter/exit class block is copied BYTE-IDENTICAL from `ui/select.gsx`'s own (`opacity-0 scale-95 transition-[opacity,scale,translate,display,overlay] transition-discrete duration-150 open:opacity-100 open:scale-100 starting:open:opacity-0 starting:open:scale-95` plus the four `data-[side=…]:starting:open:*translate-*-2` tokens). `Combobox`'s form bridge is a hidden `sr-only` `<input type="text" name value>` (not a `<select>` — a combobox's value is one string, not an enumerated option set) kept in sync by `combobox.js` on every commit/clear, dispatching a bubbling native `change` — interchangeable with `## select`'s own bridge from a consumer's point of view (`gsxui:select` on the root, `change` on the bridge).
- ADAPT (Content/List drop the `--anchor-width`/`--available-height` CSS vars): Base UI's Positioner primitive sets `--anchor-width`/`--available-width`/`--available-height`/`--transform-origin` custom properties at runtime for `ComboboxContent`/`ComboboxList` to consume (the raw source's own `w-(--anchor-width)`, `max-w-(--available-width)`, `origin-(--transform-origin)`, and `List`'s own `min(calc(--spacing(72)---spacing(9)),calc(var(--available-height)---spacing(9)))` tokens). `combobox.js` implements fixed positioning instead (`## select`'s own `openContent` model, not a full anchor-positioning engine), so those vars are never set; the dependent tokens are dropped in favor of plain nova-retargeted values (`min-w-36 origin-top-left` on Content) — the same substitution `## select`'s own ADAPT entry documents for `SelectContent`'s `min-w-[8rem]→min-w-36`. **CORRECTED in review round 1**: List keeps the FIRST arm of its own `min()` — `max-h-[calc(--spacing(72)---spacing(9))]`, i.e. 252px — rather than collapsing to a flat `max-h-72` (288px), which a first draft did by mistake; the two numbers are NOT interchangeable (`calc(--spacing(72)---spacing(9))` is 18rem minus 2.25rem at the default `--spacing: 0.25rem`), and the flat value clipped the bottom ~40px of a full list against `ComboboxContent`'s own `max-h-72 overflow-hidden` with no way to scroll to it. nova's own one-off `duration-100` for this component is dropped the same way `## select`'s entry rejects it there: `duration-150` is the popover family's shared standard, supplied by the discrete-transition block above. `data-[chips=true]:...` (multi-select-only) is dropped as inapplicable — see the chips GAP below.
- MECHANISM (highlight cursor is NOT real DOM focus — `## command`'s model, NOT `## select`'s): items are permanently non-tab-stops (no `tabindex` at all); `combobox.js` never moves real focus onto an item. Instead it stamps `data-highlighted` on the current item and `aria-activedescendant` on the INPUT, exactly `command.js`'s own selection-tracking shape (focus never leaves the single text control) — a deliberate divergence from `## select`'s `SelectItem`, where real `.focus()` roves among items because there is no input to protect. `aria-selected` on `ComboboxItem` is a SEPARATE, simpler fact than `## select`'s own `isValue && isFocused` computation: it tracks the picked VALUE alone (driven directly by the `selected bool` param at render time, recomputed by `commit()` on every pick), matching `data-state="checked"|"unchecked"` — the two attributes carry the same information here (unlike Select's split), because Combobox's highlight cursor already has its own, separate attribute pair (`data-highlighted` + `aria-activedescendant`).
- MECHANISM (checkmark visibility, restated from `## select`): the indicator `<span>` is always server-rendered; visibility is CSS-gated via `group/combobox-item` + `hidden group-data-[state=checked]/combobox-item:flex`, standing in for Base UI's own mount-gated `ItemIndicator` the same way `## select`'s own entry documents for `SelectItem`'s `ItemIndicator`.
- ADAPT (`ComboboxInput`'s attrs split class vs. everything else): the source destructures `{className, ...props}` — `className` merges into `cn("w-auto", className)` on the wrapping `InputGroup`; every other extra prop spreads onto the input itself. gsx's single `attrs` bag doesn't destructure on its own, so `ComboboxInput` does it explicitly: `attrs.Class()` reaches `InputGroup` (aggregated with the `"w-auto"` default via the ordinary tailwind-merge precedence), `attrs.Without("class")` reaches the input — the identical wrapper/control split `## native-select`'s own `NativeSelect` doc comment documents. `InputGroupInput` keeps its OWN default `data-slot="input-group-control"` — **an earlier draft overrode it to `"input-group-input"`, a review round 1 CRITICAL finding**: `ui/input-group.gsx`'s `InputGroup` keys its focus ring off `has-[[data-slot=input-group-control]:focus-visible]`, so the override silently killed the only focus indicator the control had (a WCAG 2.4.7 failure) — fixed by dropping the override.
- MECHANISM (`ComboboxInput`'s addon inlines the trigger, but calls `ComboboxClear` directly — asymmetric, and deliberately so): the source polymorphically merges `ComboboxTrigger`'s props onto `InputGroupButton`'s own `<button>` via Base UI's `render` prop (Radix's `asChild` cousin) — one DOM button, two logical components layered on it. gsx has no clone-element merge, so nesting `ComboboxTrigger`'s own independently-real `<button>` inside another button-producing call would emit an invalid button-in-button; `ComboboxInput` builds that one button directly instead (`InputGroupButton` composed with `data-slot="combobox-trigger"` passed as an explicit non-parameter attribute — the same override mechanism `## input-group`'s own `InputGroupButton` doc comment documents for `data-size`). `ComboboxClear` has no such conflict and — **fixed in review round 1, see the finding below** — is now called directly: per the source map, `ComboboxClear` is ALWAYS an `InputGroupButton` composition (never an independent bare `<button>` the way `ComboboxTrigger`'s own standalone shape is), so calling it produces exactly one `<button>`, not two.
- FIX (`ComboboxClear`, review round 1, MINOR): a first draft gave the standalone `ComboboxClear` its own `[&_svg:not([class*='size-'])]:size-4` class and a hand-rolled `<button>` — both diverged from the source map (`cn(className)`, composing `InputGroupButton variant="ghost" size="icon-xs"`, "no base class of its own at all") and left a standalone `<ui.ComboboxClear/>` completely unstyled (no button visual treatment beyond the stray svg-size selector). Fixed to compose `ui.InputGroupButton` directly, matching source; `ComboboxInput`'s own clear addon now calls it instead of duplicating the composition inline.
- FIX (open-on-focus flashed the popover shut, review round 1, CRITICAL, user-reported and live-browser-traced): `combobox.js` used to open the popover on the input's `focus` event. `popover="auto"` light-dismisses on the pointer gesture ALREADY IN FLIGHT when focus fires mid-click (`pointerdown` → `focus` → the browser's own light-dismiss evaluation → `mouseup` → `click`, all one gesture) — opening from `focus` opens the popover mid-gesture, so completing that same gesture immediately closes it again: clicking the input flashed the list open and it vanished. The trigger chevron never had this bug because it opens on `click`, which lands AFTER light-dismiss has already been evaluated for that gesture. Fixed by opening the input the same way, on `click`, not `focus` — matching Base UI's own real behavior (opens on click/typing, not focus) and incidentally fixing Tab-through wrongly popping the list open on every combobox it passes, and Enter-on-the-chevron closing then instantly reopening (that reopen was `.focus()`, called after `hidePopover()` in the trigger's own click handler, re-entering the now-removed focus-opens-content handler).
- FIX (reopening filtered to the committed label, review round 1, CRITICAL): `openContent()` used to always run its filter pass against `input.value` — but `commit()` and `init()` both write the picked item's label INTO `input.value`. Reopening after picking "Remix" (`site/examples/combobox/basic.gsx`) left only "Remix" visible, every other option hidden; `site/examples/combobox/clear.gsx` hit the same bug on the FIRST open, since `init()` seeds "Go" from the server-rendered checked item. Fixed with an `input.dataset.gsxuiCommitted` flag: `commit()`/`init()`/the new `reflectFromBridge()` (see the reset FIX below) set it whenever they write a label into `input.value` programmatically; `openContent()` forces an EMPTY query (showing every option) while it's set; the `input` event handler clears it the moment the user actually types (typing was never affected — programmatic `.value` writes don't fire `input` events, so the flag only ever needs clearing on a REAL keystroke).
- GAP (review round 2, IMPORTANT — no server-side label derivation, fixed at the call site): the FIX above describes `init()` SEEDING the visible label from the server-rendered checked item, but that seeding is JS-only — before this round, `site/examples/combobox/clear.gsx` rendered `value="go"` with `selected={true}` on the checked item and NO `value` on `ComboboxInput` itself, so a no-JS request left the visible input completely empty (the hidden bridge still posted `"go"` correctly) and a JS request flashed placeholder-to-label on load. This violates the batch's own design rule (`docs/superpowers/specs/2026-07-24-tier4-batch-a-design.md` §4: a component takes its state as a server-rendered parameter and reflects it in the DOM) — `ComboboxInput` itself has no code path that derives a visible label from the selected `ComboboxItem`'s own children server-side; nothing computes "the checked item's text" at render time the way, say, `Sidebar`'s `data-state` is computed from `open`. Fixed at the call site, not in the component: `clear.gsx` now passes the picked item's own label through as `ComboboxInput`'s `value` attr directly (`attrs.Without("class")` already reaches the inner `<input>`, no signature change needed). `combobox.js`'s `init()` is kept as a fallback for callers who don't supply it, and now also stamps `gsxuiCommitted` when the input's value already matches the checked item's label (server-rendered case), not only when `init()` itself writes it — otherwise a server-reflected value with no `gsxuiCommitted` flag would retrigger this very FIX entry's bug on first reopen. The general gap remains: nothing in `ComboboxInput`/`Combobox` computes the label FOR a caller from `selected`/`value` alone — a caller with multiple selectable items must keep the input's `value` and the checked item's own label in sync by hand.
- FIX (`aria-activedescendant` survived on a closed combobox, review round 1, IMPORTANT): `clearValue()`'s own `filter()` call used to stamp `aria-activedescendant` unconditionally via `highlight()`, leaving the input pointing at an option inside a hidden popover while `aria-expanded="false"`. `highlight()` now checks `contentOf(root)?.matches(":popover-open")` and clears (never sets) `data-highlighted`/`aria-activedescendant` while closed, regardless of which item was asked for.
- FIX (mouse commit dropped focus, review round 1, IMPORTANT): `commit()` used to leave real DOM focus wherever the click landed (`document.body`, typically, since items are never tab stops) — subsequent typing/arrowing was dead. `commit()` now calls `input.focus()` after `hidePopover()`, the same as `ui/command.js`'s own `activate()` does for its selection.
- MECHANISM (`aria-haspopup`/`aria-controls` are now permanent, review round 1, IMPORTANT — APG expectation): both used to exist only while the popover was open (`aria-haspopup` wasn't rendered at all; `aria-controls` was set/removed by the `toggle` handler). `aria-haspopup="listbox"` is now server-rendered unconditionally on `ComboboxInput`'s own `<input>`; `aria-controls` is wired once, permanently, in `combobox.js`'s `init()` (pointing at `ComboboxList`'s id — not `ComboboxContent`'s; `role="listbox"` lives on `ComboboxList`), not toggled open/close.
- MECHANISM (form `reset` reflection, review round 1, IMPORTANT): a native `<form>.reset()` reverts the hidden bridge's `.value` to its content-attribute default (`Combobox`'s own server-rendered `value` param) automatically — browser-native, no code needed for the bridge itself. But the VISIBLE input and every item's `data-state`/`aria-selected` are separate elements the browser has no way to know about; without help they kept showing the last-picked label/state after a reset reverted the bridge underneath them. `combobox.js` now listens for `reset` on `form` (delegated, bubbles per spec) and re-derives the visible input text plus every item's checked state from the bridge's own (already-reset) `.value` via a new `reflectFromBridge()` helper — chosen over keeping a second copy of the value in the bridge's `value` ATTRIBUTE in parallel with the property, since this rides the browser's own native reset semantics instead of duplicating them.
- GAP (deferred, not built — multi-select and two React-only helpers): `ComboboxChips`/`ComboboxChip`/`ComboboxChipsInput`/`ChipRemove` (the multi-select chip-input composition) are not ported — this is a single-select-only port (`Combobox`'s own `value` param is one string). `ComboboxCollection` (a React items-array-to-JSX mapping helper) needs no gsx equivalent: a caller just writes an ordinary `for` loop over its own slice, calling `ComboboxItem` per element (`site/examples/combobox/groups.gsx` does exactly this for grouped data). `useComboboxAnchor` (`() => React.useRef<HTMLDivElement|null>(null)`, existing only so a multi-select caller can share one ref between `ComboboxChips` and `ComboboxContent`) has no gsx equivalent either — a gsx caller would pass an anchor selector string instead, if/when chips ship.
- Registry: `combobox.gsx` imports `ui/icon` (`ComboboxItem`'s `Check`, `ComboboxTrigger`'s `ChevronDown`, `ComboboxClear`'s `X`) and composes `ui.InputGroup`/`InputGroupInput`/`InputGroupAddon`/`InputGroupButton` directly (flat-package intra-package edges, the same `declIndex`-resolved shape `## input-group`'s own button/input/textarea deps document) — `registry.Deps("combobox") == ["icon", "input-group"]`, transitively resolving to `[button, combobox, icon, input, input-group, textarea]`. `HasJS("combobox")` is true (`ui/combobox.js`); adding `combobox.gsx`'s new call sites into `InputGroup`/`InputGroupInput`/`InputGroupButton` also changed `ui/input-group.x.go`'s generated shape (the gsx compiler extracts a component's body into a standalone `_gsxrenderX` helper once it is called from more than one generated file, so those three parts' bodies moved out of their own closures) — a mechanical, behavior-preserving regeneration, not a hand edit.

## dialog
- FIX (`DialogFooter` chrome in lyra, 2026-09-14 — a real drift, not a ledgered
  divergence): the same nova leak `## alert-dialog`'s own FIX describes, one
  style wide. `registry/styles/lyra/dialog.css`'s
  `.gsxui-recipe-dialog-footer` carried nova's
  `-mx-4 -mb-4 rounded-b-xl border-t bg-muted/50 p-4` end-bar; `style-lyra.css`
  has no `.cn-dialog-footer` rule at all, so lyra's footer is the bare base
  `flex flex-col-reverse gap-2 sm:flex-row sm:justify-end`. The other six
  non-nova styles were already correct (their own upstream rule is `gap-2` and
  nothing else), which is what isolated lyra as the drift rather than the port's
  policy. Fixed at the source; pinned by
  `TestDialogFootersCarryNovaChromeOnlyInNova`.
- WIN: Radix Portal/Overlay replaced by native <dialog> top layer + ::backdrop; Esc handling is browser-native.
- ADAPT: DialogContent uses `open:grid` instead of shadcn's `grid` — content stays in the DOM when closed (no Radix unmount), so an ungated display utility would override the UA's closed-dialog `display:none`.
- ADAPT: `text-foreground` added to DialogContent's classes — native <dialog> gets UA `color: CanvasText` and does not inherit the themed body color (Radix's <div> content does); without it dark mode renders wrong text color.
- ADAPT: close button drops shadcn's `data-[state=open]:bg-accent data-[state=open]:text-muted-foreground` — we stamp `data-state` on the <dialog> element, not the close button, so those selectors are dead in this DOM.
- FIX (injected close button carried no chrome at all, 2026-11-02 — a real drift, not
  a ledgered divergence): `.gsxui-recipe-dialog-close-button` and
  `.gsxui-recipe-sheet-close-button` carried ONLY their per-style positioning
  (`absolute top-2 end-2` in nova, `absolute top-4 end-4 bg-secondary` in luma, and so
  on) in all eight styles. Those tokens are exactly `.cn-dialog-close`/`.cn-sheet-close`
  from `apps/v4/registry/styles/style-<name>.css` — byte-faithful, modulo this port's
  `right-*` → `end-*` translation — but the porter's CARRY half never ran for this slot,
  so new-york-v4's own base chrome on the same element
  (`apps/v4/registry/new-york-v4/ui/dialog.tsx`'s `DialogPrimitive.Close`, and
  `ui/sheet.tsx`'s `SheetPrimitive.Close`) was dropped: `rounded-xs opacity-70
  ring-offset-background transition-opacity hover:opacity-100 focus:ring-2
  focus:ring-ring focus:ring-offset-2 focus:outline-hidden disabled:pointer-events-none`.
  The X therefore rendered at FULL opacity instead of upstream's 70%, with square
  corners, no hover feedback and — since `assets/css/foundation.css` has no global
  focus rule and the button composes nothing — no visible keyboard focus indicator
  anywhere, in every style. In luma, rhea and sera, whose style packs add
  `bg-secondary`, that was a hard-cornered secondary-coloured rectangle hugging the
  16px glyph. Same blind spot as `## native-select`'s own `bg-[Canvas]` FIX and the
  2026-09-14 progress FIX it names: the tokens live in the BASE component's class
  string, not in the per-style `.cn-*` subset `stylegen port` reads, so no re-port or
  pin bump could ever have surfaced it — it is only visible by diffing the base
  `*.tsx` against the recipe. Fixed at the source
  (`registry/styles/<style>/{dialog,sheet}.css`), appended after each style's own
  positioning in the porter's style-pack-then-carried order; every style's existing
  tokens are untouched. `focus:` is kept verbatim rather than normalised to this
  codebase's usual `focus-visible:` — upstream's own selector is `focus:`, and the
  point of the entry is parity, not improvement. The two `data-[state=open]:*` tokens
  stay dropped (ADAPT above), and `[&_svg]:pointer-events-none [&_svg]:shrink-0
  [&_svg:not([class*='size-'])]:size-4` stay off the button because the separate
  `close-icon` recipe already carries that geometry directly on the glyph.
  `TestSheetCSSOnlyContract`/`TestSheetInjectedCloseParts` re-pinned via
  `ui/sheet_test.go`'s `sheetCloseButtonClass`.
- NOTE (bases renders this close button as a `<Button variant="ghost" size="icon-sm">`,
  deliberately NOT followed): `apps/v4/registry/bases/radix/ui/{dialog,sheet}.tsx` wrap
  the close in `asChild` + `Button`, which is why `.cn-dialog-close` is positioning-only
  upstream. Porting THAT shape would give the X a ghost button's hover fill and a
  `size-7` box, change the DOM (a `data-gsxui-slot-button` marker plus
  `data-variant`/`data-size` stamps) and move `registry.Deps("dialog")`/`("sheet")`
  onto button. new-york-v4 is this port's declared STRUCTURAL reference (`## nova
  density`'s own DECISION), and it keeps the close button a plain element carrying its
  chrome inline, so the FIX above ports new-york-v4's string and leaves the composition
  alone. The two upstream trees genuinely disagree here, the same maintainer-call shape
  as `ItemTitle`'s `line-clamp-1` and `ButtonGroupSeparator`'s `m-0!` in the 2026-10-26
  VERIFIED entry; revisit only if new-york-v4 itself moves to the Button composition.
- CONVENTION (decided 2026-07-22): gsx keeps Go zero-value semantics — no default parameter values in the language (designs using exported consts and an init-time registry were considered and rejected: exported-symbol pollution vs. runtime lookup, neither worth it). Name parameters so the zero value is the shadcn default: bools invert (`hideCloseButton`), numerics document "0 means the default" (e.g. upcoming `sideOffset`), strings use `""` = default.
- MECHANISM (decided 2026-07-22, completed for the CSS-only style contract 2026-07-27): `asChild`/Slot is not ported and not needed for behavior attachment — the `data-gsxui-*` attributes are each interactive component's PUBLIC behavior contract, and fallthrough attrs deliver them to any element or component. A composed control also carries the logical trigger slot and its static ARIA attributes: `<ui.Button data-gsxui-dialog-trigger data-gsxui-slot-dialog-trigger aria-haspopup="dialog" aria-expanded="false">Open</ui.Button>`. Ordinary attribute forwarding keeps this caller marker alongside Button's own marker, so the output is one DOM button with `data-gsxui-slot-button data-gsxui-slot-dialog-trigger`: one element, both style roles, no cloning, wrapper, or slot helper. Document this idiom prominently per interactive component; only tag-swapping remains a (narrow, accepted) gap.
- FINDING (2026-07-24, fixed): nesting `<ui.Button>` inside `<ui.DialogTrigger>` — the shape shadcn's `asChild` invites — is invalid HTML (button in button): the parser hoists the inner button out as a SIBLING, so the wired trigger renders empty/unclickable and the visible button is orphaned. The landing page shipped this and its dialog silently never opened. The data-attribute idiom above is not just nicer, it is the only correct form for a styled trigger. `TestNoNestedButtons` renders every page and fails on any button-in-button markup; DialogTrigger's doc comment now warns its children must be phrasing content. (Same emit-what-the-parser-rejects family as self-closed non-voids, gsxhq/gsx#144 — a nested-interactive-content lint could catch both upstream.)
- GAP: Radix client context (trigger↔content wiring) replaced by closest("[data-gsxui-dialog]") proximity in JS. Local controls use that nearest-root ownership; an external control or one of several dialogs uses an authored content ID with native `commandfor`/`command="show-modal"` or `command="request-close"`.
- MECHANISM (public dialog commands): `gsxui:request-open` and `gsxui:request-close` are bubbling, cancelable `CustomEvent`s dispatched on the exact dialog. Their defaults run in a microtask after propagation, so late ancestor/document/window listeners may cancel them. Built-in reasons are `trigger`, `close-button`, `backdrop`, `cancel`, `shortcut`, and `select`; application reason strings are descriptive only and never select different behavior. `gsxui:open`/`gsxui:close` remain post-native-transition notifications.
- DOM-ONLY STATE/IDENTITY: `data-state` plus native `open` are the complete transition state — `closed` while `open` is still true means finite exit is in progress, and `open` cancels that pending close. A11Y IDs live on the DOM too: missing IDs use collision-checked `crypto.getRandomValues()` values, while authored IDs and ARIA relationships always win. `aria-haspopup` + initial `aria-expanded` are server-rendered on DialogTrigger; `aria-controls`, labels/descriptions, and expanded state are wired/synchronized by dialog.js.
- PROGRAMMATIC API: application code with a dialog reference uses the native `showModal()`, `show()`, `close()`, and `requestClose()` methods. gsxui exposes no imperative dialog helper; native lifecycle state and notifications reconcile through capture-delegated ToggleEvent handling (the native `close` event proved unreliable in current Chrome).
- ADAPT: request-driven exits stamp `data-state="closed"`, await only finite own animations, then call native `close()`; direct programmatic `dialog.close()` remains immediate by design.
- WIN: DialogFooter's showCloseButton ports with zero friction — shadcn defaults it false, so the Go zero value IS the default; its Close button uses the data-attribute idiom (<ui.Button data-gsxui-dialog-close>) where shadcn needs <DialogClose asChild><Button>>.

## checkbox
- ADAPT (native-first): Radix's `CheckboxPrimitive.Root` (button role, `aria-checked`, hidden real input, `data-[state=checked]`) is replaced by a real `<input type="checkbox">` — form-native, zero JS, browser `:checked`/`:disabled` truth. `data-slot="checkbox"` and every color/focus/disabled/aria-invalid token from `registry/new-york-v4/ui/checkbox.tsx` are carried over verbatim; `appearance-none` is added to suppress the UA checkbox box so the custom border/background show instead (mechanical necessity of the native-input swap, not present on the Radix version since it renders no native control at all).
- MECHANISM: the `Indicator`/`CheckIcon` child is not a child at all on a void `<input>` — its checkmark becomes a `checked:bg-[url('data:image/svg+xml...')]` data-URI background (lucide's `check` path, `M20 6 9 17l-5-5`, verified byte-for-byte against `ui/icon/icon_data.go`'s `"check"` entry) plus `checked:bg-center checked:bg-no-repeat checked:bg-[length:12px_12px]`, swapped in only under the `checked:` variant. `data-[state=checked]:text-primary-foreground` is dropped (it colored the now-nonexistent Indicator child's icon; our glyph color lives inside the data-URI strokes instead).
- FINDING (2026-07-24, fixed): `dark:data-[state=checked]:bg-primary` was ALSO dropped as "redundant" — wrongly. The dark custom variant compiles to `:is(.dark *)`, whose class specificity (0,2,0) beats bare `:checked` (0,1,1), so without the explicit dark override `dark:bg-input/30` won the cascade and a checked box rendered 4.5%-alpha in dark mode instead of primary. Restored as `dark:checked:bg-primary dark:checked:border-primary`, plus a second dark check URI stroking the dark `--primary-foreground` value (`oklch(0.205 0 0)`) — primary flips near-white in dark, where the light URI's white stroke would vanish. Lesson: shadcn's seemingly-duplicate dark overrides are cascade arbitration against `dark:bg-input/30`, not noise. Both strokes remain static text (data-URIs can't read CSS vars) — the currentColor-mask backlog item still covers arbitrary custom themes.
- FINDING (verified, corrected twice — see checkbox_test.go's `TestCheckboxDataURIDecodesToValidSVG`): the data-URI's embedded SVG markup needs spaces (attribute and path-data separators), but a literal space inside a `class="..."` value is a token boundary by the HTML spec itself — every whitespace-splitting class tool, including the configured `merge.Merge` (`tailwind-merge-go`), tears the token apart at each space. Reproduced directly against `merge.Merge`: with real spaces, `checked:bg-primary` was dropped entirely (its `bg` category lost to the accidentally-split `bg-[url(...` fragment) and interior tokens `stroke-width`/`stroke-linecap` were dead-code-eliminated as fake "conflicting" utilities against `stroke-linejoin`, corrupting the SVG. The first fix wrote the spaces as `_`, Tailwind's escape for whitespace in arbitrary values — WRONG for this token: Tailwind v4 deliberately does NOT convert underscores inside `url()` values (real URLs contain them), so the underscores reached the browser verbatim, the SVG parsed as `<svg_xmlns=...` (invalid), and the checkmark silently never painted — a solid primary square when checked (shipped broken; caught by eye, invisible to render-string tests that pinned the underscore form). The second fix percent-encoded the spaces as `%20` — which held until the dark-variant URI needed a stroke of `oklch(0.205 0 0)`: percent-encoded parens in the emitted url() broke vite's postcss parse of Tailwind's output (and the broken candidate then stuck in the dev server's accumulate-only Tailwind candidate cache until a restart). Final form: **base64 payloads** (`data:image/svg+xml;base64,...`) — `[A-Za-z0-9+/=]` only, nothing for tailwind-merge, the class scanner, postcss, or the browser to split, convert, or mis-parse. The pin test proves the browser's view instead of a byte form: it extracts each rendered URI, base64-decodes it, and XML-parses the result. (`bg-[length:12px_12px]` in the same string correctly keeps `_` — it is not a `url()` value, so Tailwind converts it to a space; same for radio's `radial-gradient` underscores below.)
- ADAPT (theming constraint, accepted): the check glyph's data-URI hard-codes `stroke="white"` in its embedded SVG markup. A data-URI is static text baked into the class string at build time — it cannot reference CSS custom properties, so the mark can never follow `--primary-foreground` the way radio's `currentColor`-based gradient follows `--primary` (see radio's MECHANISM entry above, which explains exactly why radio could take the live-`currentColor` route and checkbox's data-URI approach can't). For themes where `--primary-foreground` isn't near-white, the checkmark is wrong/low-contrast against the checked background. Backlog: swap to a `currentColor` CSS-mask (`mask-image`/`-webkit-mask-image` referencing the check SVG, painted via `background-color: currentColor`) in the Plan 4 theming work — masks, unlike data-URI `fill`/`stroke`, paint with the element's live computed color.

## radio
- ADAPT (native-first): Radix's `RadioGroupPrimitive.Item` (button role, `aria-checked`, Indicator) is replaced by a real `<input type="radio">` — same rationale as checkbox: form-native, zero JS, browser `:checked`/`:disabled` truth. Token set carried verbatim from `registry/new-york-v4/ui/radio-group.tsx`'s `RadioGroupItem` (`aspect-square size-4 shrink-0 rounded-full border border-input text-primary shadow-xs transition-[color,box-shadow] outline-none` plus focus-visible/disabled/aria-invalid/dark tokens); `appearance-none` is added for the same mechanical reason as checkbox.
- ADAPT (native-first): shadcn's `RadioGroup` root (a `grid gap-3` wrapper coordinating Radix's roving-tabindex/keyboard-nav group) is not ported. Native `<input type="radio" name="...">` siblings already form a group via the browser's own `name` attribute — arrow-key roving and single-selection are UA behavior, no JS required. The `grid gap-3` layout is not component behavior; it is the caller's own wrapper `<div>`.
- MECHANISM: the `Indicator`/`CircleIcon` child (`fill-primary`) is not a child at all on a void `<input>` — its filled dot becomes `checked:bg-[radial-gradient(circle_closest-side,currentColor_45%,transparent_50%)]`, painted in `currentColor` rather than checkbox's data-URI approach: a data-URI is static text and can't reference the caller's CSS custom properties (`--primary` can be themed/overridden per caller, per dark mode, etc.), but a `currentColor`-based gradient computed live on the element can. `text-primary` is kept (not dropped) specifically to make `currentColor` resolve to the primary color on this element — it is load-bearing for the dot's color, unlike checkbox's icon color which came from an explicit `fill`/`stroke` in the data-URI itself. (An earlier version of this port wrongly copied checkbox's fill-the-whole-circle-plus-white-dot recipe — `checked:bg-primary checked:border-primary` plus a white-circle data-URI — which does not match shadcn's actual outlined-circle-with-colored-dot visual; corrected here.) The gradient's spaces use Tailwind's `_` escape — valid HERE precisely where it was wrong for checkbox's data-URI: this is not a `url()` value, so Tailwind converts `_` to spaces in the emitted CSS (see checkbox's FINDING entry above) — verified the radial-gradient string round-trips `merge.Merge` unchanged (`TestRadioNoStraySpaceInGradient`).

## switch
- FINDING (2026-07-24, fixed — found by the dark-token audit, checkbox's twin): shadcn gates its dark track color to `dark:data-[state=unchecked]:bg-input/80`; our port carried it ungated as `dark:bg-input/80`, which outweighs `checked:bg-primary` in dark mode (the dark custom variant's `:is(.dark *)` carries class specificity (0,2,0) vs bare `:checked` (0,1,1)) — a checked track lost its primary fill in dark. Fixed with the explicit-override idiom (`dark:checked:bg-primary`), consistent with checkbox. The audit diffed every component's `dark:*` tokens against its shadcn source: switch was the only remaining hit (tabs' two missing dark tokens belong to the unported `line` variant, ledgered below).
- ADAPT (native-first): Radix's `SwitchPrimitive.Root` + separate `SwitchPrimitive.Thumb` span replaced by one real `<input type="checkbox" role="switch">` — form-native, zero JS, browser `:checked`/`:disabled` truth. `role="switch"` is kept explicitly (a bare checkbox input has no switch semantics of its own) since it's the one piece of Radix's ARIA contract a native checkbox doesn't supply for free. The `data-size="sm"|"default"` variant and its `group/switch` + `group-data-[size]/switch:` machinery are dropped — Task 5 ships default size only (no size variant asked for), and `group/switch` existed solely to let a *sibling* Thumb element read the Root's size; with the thumb now the same element's own pseudo-element, there is no sibling to target and the group plumbing is dead weight.
- MECHANISM: the Thumb span becomes this input's own `::before` pseudo-element (`before:` variant, thumb-span→before:) — track and thumb are the same DOM node instead of parent/child. A pseudo-element renders nothing without an explicit `content` (default `content: normal` produces no box at all, unlike a real child element which always has one) — Tailwind's `before:content-['']` is therefore load-bearing here and has no analog on the Radix Thumb span. Native `checked:` replaces `data-[state=checked]`/`data-[state=unchecked]:` throughout; an unchecked-specific class is unnecessary (the bare, unprefixed utility already covers the unchecked default, exactly as for checkbox/radio). `ring-0` itself is dropped as a dead reset (nothing `before:` could have a ring here).

## empty
- Straight port; no dropped tokens. shadcn's own `empty.tsx` has no Radix primitive underneath either — every part (`Empty`/`EmptyHeader`/`EmptyMedia`/`EmptyTitle`/`EmptyDescription`/`EmptyContent`) is already a plain styled `<div>`, the same "package-namespaced compound parts" shape as card/breadcrumb/pagination.
- WIN: `EmptyMedia`'s `emptyMediaVariants` cva map (`variant`: default/icon) picks between two entirely static class blocks by the JS-resolved value — no `data-[variant=...]` selectors in `registry/new-york-v4/ui/empty.tsx` to preserve — so it ports as a `switch` inside `class={}`, the same idiom as badge/button-group/item.
- NOTE: `EmptyMedia`'s `data-slot` is `"empty-icon"` in shadcn's own source, not `"empty-media"` — ported as-is (token-for-token), the same unmatched-`data-slot` call as `ButtonGroupText` (see `## button-group`).
- NOTE: `EmptyDescription` renders a `<div>`, matching shadcn's own actual returned element — its TypeScript prop type reads `React.ComponentProps<"p">` but the JSX it returns is a `<div>`, the same shipped-type/element mismatch already noted for `Kbd`/`KbdGroup` (see `## kbd`). Ported verbatim, tag included, per the token-for-token rule — contrast with `ItemDescription` (`## item`), whose shadcn source really does render a `<p>`.

## field
- Straight port; no dropped tokens. shadcn's own `field.tsx` has no Radix primitive underneath its own parts either (`Label`/`Separator` are composed, not Radix wrappers) — the same "package-namespaced compound parts" shape as card/breadcrumb/empty/item.
- WIN: `FieldLegend`'s `variant` prop only ever *types* the value — both `data-[variant=legend]:text-base` and `data-[variant=label]:text-sm` are present unconditionally in shadcn's own class string; `data-variant` plus Tailwind's `data-[variant=...]` selectors are what actually pick one. No switch needed — the same "single verbatim class string dispatches on the stamped attribute" shape as `Separator`'s `data-orientation` (see `## separator`), NOT a static-block cva switch like item/button-group/empty's variant maps.
- WIN: `Field`'s `fieldVariants` cva map (`orientation`: vertical/horizontal/responsive) picks between three static class blocks by the JS-resolved value — ported as a `switch` inside `class={}`, the usual idiom. UNLIKE button-group's `orientation` (nothing downstream ever reads its `data-orientation`), `Field`'s own `data-orientation` IS read by a sibling: `FieldDescription`'s `group-has-[[data-orientation=horizontal]]/field:text-balance` selector keys directly off it — so both the switch AND the `|> default("vertical")` attribute stamp are load-bearing here, not merely stamp-everything consistency.
- WIN: `FieldLabel` composes `ui.Label` and `FieldSeparator` composes `ui.Separator` directly (flat package, no re-implementation) — the `field` → `[label separator]` dependency `internal/registry` derives and `registry_test.go` pins. Both override the composed component's own `data-slot` (`"label"`→`"field-label"`, `"separator"` stays on the inner `Separator` — `FieldSeparator`'s own root carries `data-slot="field-separator"` instead) via the same explicit-non-parameter-attribute mechanism as `ItemSeparator`/`ButtonGroupSeparator` overriding `Separator`'s own `data-slot` (see `## item`, `## button-group`).
- NOTE: `FieldTitle` renders a `<div>` sharing `FieldLabel`'s exact `data-slot` value (`"field-label"`) in shadcn's own source — not a distinct `"field-title"` slot. Ported as-is (token-for-token), the same unmatched/shared-`data-slot` call as `EmptyMedia`'s `"empty-icon"` (`## empty`) and `ButtonGroupText`'s missing `data-slot` (`## button-group`).
- MECHANISM: `FieldSeparator`'s `data-content={!!children}` boolean stamp ports as the presence marker `data-content={children != nil}` — GSX omits it when false and emits it bare when true. `PaginationLink`'s `data-active={isActive}` uses the same binary-marker contract. The optional `field-separator-content` label span is gated by the same `children != nil` check via `{ if … }`.
- ADAPT: `FieldError`'s react-hook-form `errors` prop (`Array<{message?: string} | undefined>`, deduplicated and rendered as either a single message or a `<ul>` via `useMemo`) is dropped — there is no react-hook-form in a server-rendered gsx tree to produce that shape. `FieldError` keeps shadcn's other content path, plain `children`, unconditionally; a caller with more than one message renders its own `<ul>` child (the exact markup shadcn's own multi-error branch would have produced). `FieldError` renders nothing (not even a wrapper) when `children` is nil — the gsx `{ if cond { … } }` control-flow form (no `else`) standing in for shadcn's `if (!content) return null`.
- FIX (vega choice-card padding, 2026-11-09 — a real drift, not a ledgered
  divergence): `registry/styles/vega/field.css`'s `.gsxui-recipe-field-label`
  carried `[&>[data-gsxui-slot-field]]:p-2` where upstream
  `style-vega.css`'s `.cn-field-label` has `*:data-[slot=field]:p-3` (checked
  at the pin `ac60ef5c` as well as at HEAD — the value has never been `p-2`
  upstream). That token is the padding of the `Field` nested inside a
  `FieldLabel`, i.e. the inner spacing of vega's choice card, so every vega
  radio/checkbox card rendered 0.5rem of padding instead of 0.75rem. The other
  seven styles match upstream exactly (luma/maia/rhea/sera `p-4`, lyra/mira
  `p-2`, nova `p-2.5`), which is what made vega's value a single-style
  outlier rather than a house decision. Found by matching `.cn-*` rules to
  `.gsxui-recipe-*` rules by name and comparing base utility + value per style
  (see `## upstream style pin`'s 2026-11-09 VERIFIED entry); the token had
  been invisible to the earlier token-level passes because its gsxui form
  rewrites upstream's `*:data-[slot=field]:` prefix, so it fell inside the
  `data-[slot=` translation family they filtered out wholesale.

## icon
- WIN: shadcn/templUI ports wrap each Lucide React component (or a `<template>`-per-icon component) individually; gsx's tag-callable values (`func(attrs ...gsx.Attr) gsx.Node`) let a single generated `New(name)` factory back every icon var (`var ChevronDown = New("chevron-down")`), so `<icon.ChevronDown class="size-4"/>` is both markup-callable and a plain Go value, generated from one shared `svgIcon` component instead of 1,748 near-duplicate wrapper components.
- WIN: `aria-hidden="true"` is authored before `{ attrs... }` in `svgIcon` — positional spread precedence (the same idiom as badge's `data-variant` and dialog's `data-state`) makes it an overridable default: a caller's own `aria-hidden` (e.g. `aria-hidden="false"` alongside `aria-label`) wins with no conditional logic.
- MECHANISM: unknown icon names are a render-time error (`New("nope")` → `unknown icon "nope"`), never a silently empty `<svg>` — mirrors the hard-error idiom used elsewhere in gsxui for unrecognized identifiers, so a typo'd icon name fails loudly instead of shipping a blank glyph.

## input
- Straight port. `type="text"` is authored before `{ attrs... }` — the same overridable-default idiom as button's `type="button"`, so `type="email"` etc. at the call site replaces rather than duplicates it.

## input-group
- Straight port; no dropped tokens. shadcn's own `input-group.tsx` has no Radix primitive underneath either — every part is already a plain styled element wrapping `Input`/`Textarea`/`Button`.
- WIN: `InputGroupAddon`'s `inputGroupAddonVariants` cva map (`align`: inline-start/inline-end/block-start/block-end) picks between four static class blocks by the JS-resolved value — no `data-[align=...]:` selectors in `registry/new-york-v4/ui/input-group.tsx` to preserve for *this* class string, so it ports as a `switch` inside `class={}`, the usual idiom. `data-align` is still stamped (`|> default("inline-start")`) — not merely for stamp-everything consistency, but because `InputGroup`'s OWN class string (a separate, sibling class computation) keys off it directly: `has-[>[data-align=inline-start]]:[&>input]:pl-2` and its three siblings.
- WIN: `InputGroupInput`/`InputGroupTextarea`/`InputGroupButton` compose `ui.Input`/`ui.Textarea`/`ui.Button` directly (flat package, no re-implementation) — the `input-group` → `[button input textarea]` dependency `internal/registry` derives and `registry_test.go` pins. `InputGroupInput`/`InputGroupTextarea` override the composed component's own `data-slot` (`"input"`/`"textarea"` → `"input-group-control"`) via the same explicit-non-parameter-attribute mechanism as `ItemSeparator` overriding `Separator`'s `data-slot` (see `## item`) — the attribute `InputGroup`'s own `has-[[data-slot=input-group-control]:focus-visible]:...` selectors key off.
- MECHANISM: `InputGroupButton` mirrors a subtlety in shadcn's own source rather than "fixing" it: its `size` prop is typed `Omit<ComponentProps<typeof Button>, "size">` — deliberately NEVER forwarded to the underlying `Button`'s own `size` prop. `Button` renders with its own default size classes, and `inputGroupButtonVariants({size})`'s overlay classes are merged on top by `cn()` — tailwind-merge, not a size prop, is what actually resolves the visible height/padding/rounding (e.g. the xs overlay's `px-*` beats `Button`'s own default `px-*`, but any `Button` default token the overlay never mentions survives untouched). This port reproduces that exactly: `size` is used only for the switch and the `data-size` stamp, never passed to `Button`'s own `size` param; `variant` defaults to `"ghost"` (`Button`'s own zero-value default is `"default"`/primary) and IS forwarded to `Button`'s own `variant` param, matching shadcn's `variant = "ghost"` passthrough. `data-size` is set as an explicit non-parameter attribute on the `<Button>` call so it overrides `Button`'s own internal `data-size={size}` stamp (which would otherwise read `Button`'s own, deliberately-unset, `size` param) — same competing-defaults override mechanism as `ItemSeparator`/`ButtonGroupSeparator` overriding `Separator`'s `data-slot`. UPDATE (2026-07-24, nova density retarget): the literal token strings this entry used to cite are stale — `Button`'s own default size is now `h-8 gap-1.5 px-2.5 has-[>svg]:px-2` (was `h-9 px-4 py-2 has-[>svg]:px-3`) and `InputGroupButton`'s own default overlay is now `h-6 gap-1 rounded-[calc(var(--radius)-3px)] px-1.5 has-[>svg]:px-1.5` (was `rounded-[calc(var(--radius)-5px)]` `px-2`/`has-[>svg]:px-2`) — the merge MECHANISM described above is unchanged, only the numbers are; see `docs/superpowers/plans/2026-07-24-nova-density-map.md` `## input-group` for the full before/after.
- NOTE: `InputGroupText` carries no `data-slot` in shadcn's own source (unlike every other input-group part) — ported as-is, the same unmatched-`data-slot` call as `ButtonGroupText` (see `## button-group`).
- GAP: `InputGroupAddon`'s `onClick` handler (focuses the group's own `<input>` when a click lands anywhere in the addon except on a nested `<button>`) is client JS with no equivalent here — zero client JS for this component, per the Tier 1 plan's Tech Stack constraint. The addon renders and styles identically; it just isn't click-to-focus.
- GAP (narrow): shadcn's `InputGroupButton` accepts every `Button` prop except `size` (`Omit<ComponentProps<typeof Button>, "size">`), so it can render as a link via `Button`'s own mechanisms; this port's signature (`variant`, `size`, `children`, `attrs`) hard-codes `href=""` in the composed `Button` call, and `Button`'s `<a>`-vs-`<button>` tag choice is gated on that Go param — not on anything `attrs` can supply — so an `InputGroupButton` can never render as an `<a>`. `disabled` still works (flows through `attrs` into `Button`'s spread). Add an `href` param if a real use appears; none of shadcn's own input-group demos exercise it.

- FIX (sera inline-addon padding slotted onto the wrong element, 2026-11-23 —
  a real drift, not a ledgered divergence): `registry/styles/sera/input-group.css`
  carried `ps-2`/`pe-2` on `.gsxui-recipe-input-group-addon-align-inline-start`/
  `-end` and carried no inline-align input padding at all, where upstream sera
  puts the padding on the INPUT and leaves the addon bare. Two halves, one
  mis-slotting:
  (1) sera is the ONE sheet in all 8 whose
  `.cn-input-group-addon-align-inline-start`/`-end` rules are **commented out**
  (`style-sera.css`, at the pin `ac60ef5c` as well as at HEAD — a repo-wide scan
  of all 8 sheets finds no other commented-out `.cn-*` rule), so the only thing
  upstream applies to a sera inline addon is `bases/radix/ui/input-group.tsx`'s
  own non-`cn-*` `order-first`/`order-last`. The `ps-2`/`pe-2` has no upstream
  counterpart on that element in any tree; it is pre-port hand-authored content
  the porter's whole-rule carry policy preserved and never validated (the rules
  read `/* carried: no upstream counterpart */` precisely because the commented
  block parses as absent). Its logical spelling — the only `ps-`/`pe-` in any
  `input-group.css` of the 8, where every sibling style uses physical `pl-`/`pr-`
  — is the other tell.
  (2) The padding upstream sera DOES specify is
  `.cn-input-group-input`'s `group-has-[>[data-align=inline-start]]/input-group:pl-2`
  and `...inline-end]]...:pr-2`, which this port had nowhere, while all seven
  other styles carry the equivalent pair on the group root
  (`has-[>[data-align=inline-start]]:[&>input]:pl-1.5` and its sibling, upstream's
  own placement in those seven). Net render in sera: the addon's icon/button sat
  0.5rem in from the group's left edge instead of flush against it, and the input
  text sat flush against the addon instead of 0.5rem clear of it — the two ends of
  one control disagreed, which is what distinguishes this from a deliberate drop.
  Ported onto the ROOT as `has-[>[data-align=inline-end]]:[&>input]:pr-2
  has-[>[data-align=inline-start]]:[&>input]:pl-2` rather than onto
  `input-group-control`, for two reasons: the root is already where sera's own
  `[&>input]` padding family lives (its `has-[>[data-align=block-*]]:[&>input]:p*`
  pair, carried verbatim from `.cn-input-group`), and `inputGroup.Control()` backs
  BOTH `InputGroupInput` and `InputGroupTextarea` (see the `data-slot` override
  WIN above), so the literal `group-has-.../input-group:pl-2` placement would have
  leaked the inline padding onto a `<textarea>` — which upstream's own separate,
  rule-free `.cn-input-group-textarea` never gets. The root's `[&>input]` child
  selector matches the input and not the textarea, so it is the strictly more
  faithful slotting. Addon rules reduced to bare `order-first`/`order-last`.
  Found by the renamed-slot sweep described in `## upstream style pin`'s
  2026-11-23 VERIFIED entry; invisible to every earlier pass because those matched
  `.cn-*` to `.gsxui-recipe-*` BY NAME, and `cn-input-group-input` has no
  same-named recipe slot (gsxui calls it `input-group-control`), so the rule was
  never compared at all.

- PORT (2026-12-14, upstream `db0811db`): upstream guarded every one of
  `.cn-input-group`'s `:has()` STATE hooks against a nested popover, in all 8
  sheets — `has-[…:focus-visible]:X` became
  `has-[…:focus-visible]:[&:not(:has([popover] …:focus-visible))]:X`, and the
  same for the two `aria-invalid` hooks and the three `has-disabled` ones
  (luma/maia/mira/rhea/vega carry 7 such hooks, lyra/nova 10, sera 3 — sera has
  no disabled or ring hooks at all, only its three `border-b-*` ones). Upstream's
  own rationale — "UI SDK popups render in place, so a popover opened from an
  InputGroupAddon sits inside the group. Its fields matched the group's `:has()`
  focus, invalid and disabled hooks" — describes gsxui exactly: every gsxui
  overlay is a native `popover="auto"` element that stays a DOM descendant of
  wherever it is composed (`ui/popover.gsx`, `ui/dropdown-menu.gsx`,
  `ui/select.gsx`), so a Popover/DropdownMenu/Select opened from an
  `InputGroupAddon` puts its own controls inside the group's `:has()` reach. A
  disabled item, an `aria-invalid` field, or merely keyboard-focusing a control
  in that popup lit the whole input group's focus/invalid/disabled chrome. The
  guard is in fact MORE load-bearing here than in upstream's own default base,
  where Radix portals the popup out of the subtree and the guard is inert.
  Ported into all 8 `registry/styles/*/input-group.css` with this port's two
  standing selector spellings: `[data-slot=input-group-control]` ->
  `[data-gsxui-slot-input-group-control]`, and upstream's
  `[data-slot][aria-invalid=true]` -> this port's existing `[aria-invalid=true]`.
  The STRUCTURAL hooks upstream left unguarded are unguarded here too
  (`has-[textarea]:*`, `has-[>[data-align=…]]:*`, `has-[>textarea]:h-auto`) — a
  popover inside the group should not restyle its state, but it also must not
  change which structural arm applies. Upstream's other half,
  `bases/ui-sdk/ui/input-group.tsx`'s click-handoff skip, has no counterpart
  here: this port has no addon `onClick` at all (see the GAP above).
  No gsxui example composes an overlay inside an addon today, so no visual
  baseline moves; the fix is to the contract a caller's own composition meets.

## item
- FIX (`role="listitem"`, issue #47): `ItemGroup` is `role="list"` and shadcn's `Item` has no role, so the list owned each Item's buttons directly (`aria-required-children`). `ItemGroup` marks the render `ctx` and an `Item` under it renders `role="listitem"`; a standalone Item, or one nested in a grouped Item's content, renders none (`aria-required-parent`). A caller's `role` replaces it.
- FIX (`ItemTitle` display, 2026-08-31 — a real drift, not a ledgered divergence):
  the carried structural trio on `.gsxui-recipe-item-title` read
  `line-clamp-1 w-fit items-center` in all 8 styles, where
  `registry/new-york-v4/ui/item.tsx`'s own `ItemTitle` base is
  `flex w-fit items-center gap-2 text-sm leading-snug font-medium` — `flex` had
  been dropped and a `line-clamp-1` that upstream's `ItemTitle` has never
  carried (it was introduced with the part in #8334 and never changed) added in
  its place. Two visible consequences, both fixed by swapping the one token back
  in `registry/styles/<style>/item.css`: (1) `line-clamp-1` sets
  `display:-webkit-box` plus a one-line clamp, so a title that would wrap
  upstream was truncated with an ellipsis instead; (2) with no `flex`, the
  sibling `items-center` and `gap-2` were inert, so a title composing more than
  one child (text plus a badge or icon — the shape `site/examples/item/` and
  shadcn's own item demos use) lost both its 8px gap and its vertical
  centering. `line-clamp-1` is NOT upstream's on this part — contrast
  `ItemDescription`, whose `line-clamp-2` IS upstream's and is untouched, and
  `## alert`'s own `AlertTitle`, where the nova retarget correctly DID drop an
  upstream `line-clamp-1`. Confirmed against every one of the 8 upstream
  `.cn-item-title` rules (none carries a `flex` or a `line-clamp`), so the
  correction is identical in all 8 styles and leaves each style pack's own
  tokens untouched. Sibling recipes already showed the intended shape:
  `item-content` carries `flex flex-col`, `item-actions` carries
  `flex items-center`.
- Straight port; no dropped tokens on `ItemGroup`/`ItemContent`/`ItemTitle`/`ItemDescription`/`ItemActions`/`ItemHeader`/`ItemFooter` (see the `ItemTitle` FIX above, which restored that property for `ItemTitle` itself). shadcn's own `item.tsx` has no Radix primitive underneath its own parts either (`Separator` is composed, not a Radix wrapper) — the same "package-namespaced compound parts" shape as card/breadcrumb/empty.
- WIN: `Item`'s `itemVariants` cva map (`variant`: default/outline/muted, `size`: default/sm/xs — xs is upstream's style-pack `.cn-item-size-xs`, added 2026-08-14, not in base `item.tsx`'s cva) and `ItemMedia`'s `itemMediaVariants` (`variant`: default/icon/image) all pick between static class blocks by the JS-resolved prop values — no `data-[variant=...]`/`data-[size=...]` selectors in `registry/new-york-v4/ui/item.tsx` to preserve — so all three port as `switch`es inside `class={}`, the same idiom as badge/button-group/empty. `Item`'s two switches (variant, size) are inlined directly rather than extracted into shared helper functions the way `button.gsx`'s `variantClass`/`sizeClass` are — no sibling component reuses this pair the way `pagination.gsx` reuses button's.
- GAP (narrow): `Item`'s `asChild` tag-swapping (no dynamic tag) is dropped — always renders a `<div>`. Same narrow gap as button's own `asChild` (see `## button`); behavior-attachment uses of `asChild` are covered by the data-attribute mechanism (see dialog).
- WIN: `ItemSeparator` composes `ui.Separator` directly (flat package, no re-implementation) — the `item` → `separator` dependency `internal/registry` derives and `registry_test.go` pins.
- MECHANISM: shadcn's `ItemSeparator` types its props as `React.ComponentProps<typeof Separator>` and hardcodes `orientation="horizontal"` before spreading `{...props}` after it, so a caller-supplied `orientation` prop wins there. The port exposes `orientation` as a real Go param (`orientation |> default("horizontal")`), not left to `attrs` — `attrs` is untyped fallthrough onto `Separator`'s own rendered `<div>`, not a hook into the `orientation` argument compiled into the call to `Separator`, so only an explicit param can actually reproduce that override capability. Same competing-defaults mechanism as `ButtonGroupSeparator`'s own `orientation |> default("vertical")` (see `## button-group`), mirrored here with the opposite default.
- NOTE: `ItemDescription` renders a real `<p>`, matching shadcn's own source exactly — contrast with `EmptyDescription` (`## empty`), whose TypeScript prop type also says `"p"` but whose actual shadcn element is a `<div>`.

## kbd
- Straight port; no dropped tokens. Both `Kbd` and `KbdGroup` render onto real `<kbd>` elements, verbatim against `registry/new-york-v4/ui/kbd.tsx` — browsers freely nest `<kbd>` inside `<kbd>`, which is exactly how `KbdGroup` models a compound shortcut ("Ctrl Shift K") as a group of individual `Kbd`s.
- NOTE: shadcn's own `KbdGroup` types its props as `React.ComponentProps<"div">` but the component itself renders a `<kbd>` element, not a `<div>` — carried over verbatim, tag included, since the task brief calls for token-for-token parity and this is shadcn's actual shipped behavior, not a typo we're free to "fix."
- NOTE: `Kbd`'s `[[data-slot=tooltip-content]_&]:...` tokens are a real, exercisable selector in this port — nesting a `Kbd` inside a `ui.TooltipContent` (which does stamp `data-slot="tooltip-content"`) activates them exactly as shadcn intends.

## label
- Straight port of the rendered markup: shadcn wraps Radix's `LabelPrimitive.Root`, which is itself a plain `<label>`.
- GAP (narrow, accepted): Radix's `onMouseDown` handler, which calls `preventDefault()` on multi-click to stop text selection inside the label, is not ported (no client JS for this component). Low impact — the base class already carries `select-none`, which suppresses text selection via CSS regardless.

## pagination
- Straight port; no dropped tokens. shadcn's own `pagination.tsx` has no Radix primitive underneath either — every part (`Pagination`/`PaginationContent`/`PaginationItem`/`PaginationLink`/`PaginationPrevious`/`PaginationNext`/`PaginationEllipsis`) is already a plain styled `<nav>`/`<ul>`/`<li>`/`<a>`/`<span>`, the same shape as breadcrumb.
- WIN: `PaginationLink` renders through `Button` with `href`, as upstream's `<Button asChild>` does, so it carries Button's compiled recipe in every style. This is the `pagination` → `button` dependency `internal/registry` derives. An empty `href` renders Button's `<button>`.
- FIX (2026-10-30, #51): `PaginationLink` and Calendar's nav and day buttons were bare `data-gsxui-slot-button` elements with no classes, styled only by the site's `web/site-button.css` fallback, so they rendered unstyled in apps. All now render through `Button`. `PaginationPrevious`/`PaginationNext` take upstream's per-style edge padding (`pl-1.5`/`pr-1.5` nova/lyra/rhea, `pl-2`/`pr-2` the rest; before, `pl-1.5` in every style) from the `previous`/`next` recipe slots. Upstream forces it with `!` to beat Button's `has-[>svg]:px-2`; gsxui restates it under `has-[>svg]:` instead, so a caller overrides with `has-[>svg]:pl-*`.
- MECHANISM: `isActive`'s conditional `aria-current="page"` — present only when true, entirely absent (not merely empty) when false — uses gsx's `{ if cond { attr=value } }` conditional-attribute syntax, standing in for shadcn's `aria-current={isActive ? "page" : undefined}`.
- ADAPT: `size` defaults to `"icon"` (`PaginationLinkProps`' own `size = "icon"` default) rather than Button's `"default"` zero-value size — resolved in a small `{{ }}` prelude block (same mechanism as tabs.gsx's `state`/`tabindex` locals) before the class composition, since gsx's `|> default` pipe only applies at an expression's own top level and can't nest inside a `sizeClass(...)` call argument.
- WIN: `PaginationPrevious`/`PaginationNext` hardcode their own icon+label content exactly like shadcn's versions (no `children` param) — matching React's own behavior, where a component's literal JSX children always win over anything spread from `...props`, so a caller-supplied `children` prop would have been silently ignored in the original too.
- MECHANISM: `ChevronLeft`/`ChevronRight` (`PaginationPrevious`/`PaginationNext`) and `Ellipsis` (`PaginationEllipsis`, Lucide's `MoreHorizontal` — see breadcrumb's own `Ellipsis` entry) come from `ui/icon` — the `pagination` → `icon` dependency `internal/registry` derives and `registry_test.go` pins.

## progress
- ADAPT: shadcn's `Progress` wraps Radix's `ProgressPrimitive.Root`/`ProgressPrimitive.Indicator` pair (`registry/new-york-v4/ui/progress.tsx`), driven by no client state of its own (a plain controlled `value` prop) but still routed through Radix's component machinery. This port replaces both with two plain `<div>`s and zero client JS — `role="progressbar"` plus `aria-valuemin="0"`/`aria-valuemax="100"`/`aria-valuenow={value}` (stamped directly, no `data-state`/`data-value`/`data-max` — nothing in shadcn's own class strings selects on those, so there is nothing for them to drive here) replace what Radix's `Root` stamps internally.
- FIX (theme-creator-parity Task 4, found reviewing the expanded preview by eye): both divs' class strings were meant to be carried token-for-token but weren't — the mechanical style porter only ever extracts the PER-STYLE presentational subset (`apps/v4/registry/styles/style-<name>.css`'s `bg-muted`/height/radius on the root, `bg-primary` on the indicator), never the STRUCTURAL classes the base component (`apps/v4/registry/bases/radix/ui/progress.tsx`) applies directly and identically in every style. The indicator in particular had no width or height set anywhere, in any style — `translateX`'s math was correct but had nothing visible to translate, so Progress silently rendered with zero fill in all 8 styles. `registry/canonical/progress.gsx` now carries those structural classes as a literal fragment alongside the recipe accessor (root: `relative flex w-full items-center overflow-x-hidden`; indicator: `size-full flex-1 transition-all`) — the same class-plus-recipe-accessor shape `Card`'s own root already uses for `group/card`.
- WIN: `value` is a Go zero-value `float64` (0–100) — the zero value (0) already matches shadcn's own `value || 0` JS fallback, so an unset `Progress` renders identically to shadcn's unset case (indicator fully translated off-screen), no extra handling needed.
- GAP: `children` is not a param — shadcn's own `Progress` never renders a `children` prop either (its JSX literal-child list is exactly the one `ProgressPrimitive.Indicator`, spread `{...props}` notwithstanding: a literal child between tags always wins over a same-named prop spread before it), so there is nothing to port. Same "children omitted where the element can't have any" call as `Skeleton`/`Separator`.
- MECHANISM: the indicator's fill is Radix's `style={{ transform: translateX(-${100 - (value || 0)}%) }}` — ported as the identical `translateX` mechanism (not a `width` swap, which `transition-all` would animate differently). The declaration is written as a `css\`\`` literal rather than a Go concatenation: gw's CSS value filter blocklists `(`/`)`, and Go's `+` folds the static `translateX(…)` syntax and the dynamic percentage into one string the filter then judges as a unit, which is what previously forced `gsx.RawCSS` over the whole declaration. In a `css\`\`` literal the function call is static template text and only the percentage is a hole, so the filter still judges it and nothing is trusted that the component did not itself compute. The hole renders the `float64` directly, the same way `aria-valuenow` does.

## separator
- ADAPT: Radix's `decorative` prop (default `true`, flips `role="separator"` +
  `aria-orientation` when `false`) is not ported — `Separator` always renders
  `role="none"`, matching shadcn's default usage. No orientation param needed
  for a semantic separator variant; callers wanting a semantic (non-decorative)
  separator fall through `attrs` to set `role`/`aria-orientation` themselves.
- WIN: no variant switch — the single verbatim class string dispatches on
  `data-orientation` via Tailwind's `data-[orientation=...]` selectors, so
  `orientation` only needs to stamp the attribute.

## sheet
- FIX (injected close button chrome, 2026-11-02): `SheetContent`'s own injected close
  button had the identical drift `## dialog`'s FIX describes and is fixed the same way,
  from `apps/v4/registry/new-york-v4/ui/sheet.tsx`'s `SheetPrimitive.Close`. Sheet's
  upstream string differs from dialog's in one token only — its dead state selector is
  `data-[state=open]:bg-secondary`, not dialog's `bg-accent`/`text-muted-foreground`
  pair — and it is dropped for the same reason (`data-state` is stamped on the
  `<dialog>`, never on the close button). See `## dialog` for the full derivation,
  including why the `bases` Button composition is not followed.
- WIN: `Sheet`/`SheetTrigger` compose `ui.Dialog` directly / mirror
  `AlertDialogTrigger`'s own doc-comment idiom (see `## alert-dialog`) —
  `Sheet` overrides the composed `data-slot` (`"dialog"`→`"sheet"`) via the
  same explicit-non-parameter-attribute mechanism as `AlertDialog` (`##
  alert-dialog` WIN), so `sheet → dialog` derives and the CLI vendors
  `ui/dialog.js` — trigger/content proximity wiring, Esc-to-close,
  `data-state` stamping, and the `getAnimations`-gated exit-animation wait
  are all reused unmodified. This is also the mechanism that gives sheet
  working exit animations at all (unlike, e.g., the popover family's
  ledgered-inert exit animations).
- ADAPT (the one part that does NOT compose): `SheetContent` renders its
  own native `<dialog data-slot="sheet-content" data-gsxui-dialog-content
  data-state="closed" data-side="...">` rather than composing
  `ui.DialogContent` the way `AlertDialogContent` composes it.
  `AlertDialogContent`'s merge-through-`class` trick worked only because its
  content recipe is nearly identical to `DialogContent`'s own (`##
  alert-dialog` ADAPT) — `DialogContent`'s centered-card recipe
  (`top-[50%]`/`left-[50%]`/`translate-*`/`max-w-lg`/`grid`) and `Sheet`'s
  side-anchored recipe (`inset-y-0`-or-`inset-x-0`/`h-full`-or-`h-auto`/
  `w-3/4`/`flex`) target the same CSS properties with materially different
  values on every one of them — there is no single caller class string that
  tailwind-merge could resolve into "dialog centered card, except also a
  side drawer." A second, independent `<dialog>` element is simpler and
  matches the design brief's own call ("the centering/grid class fights
  aren't worth tailwind-merge roulette").
- ADAPT: the base class's unscoped `flex` (from
  `registry/new-york-v4/ui/sheet.tsx`'s `SheetContent`) becomes `open:flex`
  — the identical display-gating fix as `DialogContent`'s own `open:grid`
  (`## dialog` ADAPT): content stays in the DOM while the native `<dialog>`
  is closed (no Radix unmount), so an ungated display utility would defeat
  the UA's closed-dialog `display:none`.
- ADAPT: `text-foreground` is added, the same fix and the same reason as
  `DialogContent`'s own (`## dialog` ADAPT) — native `<dialog>` gets UA
  `color: CanvasText` and does not inherit the themed body color the way a
  plain Radix `<div>` would.
- ADAPT (three-part fix, all found only by rendering `site/examples/sheet`
  in-browser per Task 3's render-and-verify requirement — none of these
  three UA-default fights are visible from the class string alone or from
  `go test`'s render-string pins, since HTML/CSS's own cascade/layout
  algorithm is what's at issue, not the generated markup): a modal
  `<dialog>`'s Chrome UA style is `position:fixed; inset:0; width:fit-
  content; height:fit-content; margin:auto; max-width/max-height:
  calc(100% - 6px - 2em)`. `sheet.tsx`'s ported side classes were written
  for a plain Radix `<div>`, which has none of these UA defaults to fight,
  and each defeats a different part of them:
  1. **Wrong edge (margin):** `sheet.tsx`'s side classes set only THREE of
     the four inset sides explicitly (e.g. the right variant's `inset-y-0
     right-0` sets top/bottom/right, leaving `left` unset) plus an explicit
     `width` (`w-3/4`). Reproduced live: with the UA's `margin:auto` and
     `left:0` (from its base, un-overridden `inset:0`) both left standing,
     the drawer first rendered dead-CENTER instead of flush right —
     `left`/`width`/`right` all specified with `margin` still `auto` hits
     CSS2.1 §10.3.7's "both margins auto → center" branch. Adding `m-0` to
     the base string (unconditionally zeroing margin, side-agnostic since
     every variant leaves exactly one edge unset the same way) forecloses
     that branch — but with `m-0` alone, the drawer then rendered flush
     against the WRONG edge instead (a right-side sheet opened flush
     LEFT): `left`(UA-0)/`width`(author)/`right`(author) all concretely
     specified and margins pinned to `0` is CSS2.1's genuinely
     over-constrained case, whose spec text says `left` should be the
     value ignored/recomputed for `direction:ltr` (i.e. `right`+`width`
     should win) — empirically, in Chrome, `left` won instead. The actual
     fix is each side switch case adding the ONE inset utility on the
     OPPOSITE edge from its anchor, set to `auto` (`left-auto` for right,
     `right-auto` for left, `bottom-auto` for top, `top-auto` for bottom):
     once that edge is genuinely `auto` (not merely absent-and-UA-
     defaulted-to-`0`), the box falls through to the unambiguous "one
     offset auto, the other two given" case and anchors correctly. `m-0`
     alone was necessary but not sufficient.
  2. **Height short by ~38px (max-height):** Chrome's UA `max-height:
     calc(100% - 6px - 2em)` applies to `:modal` dialogs too (confirmed via
     `getComputedStyle` in the live session) and clamps LEFT/RIGHT's
     `h-full` (an explicit `height:100%`, not `auto`) short of the full
     viewport by that same ~38px — measured directly (`getBoundingClientRect
     ().height` 38px less than `window.innerHeight`) before being
     neutralized by adding `max-h-none` to the base string (applies to all
     four sides; harmless for TOP/BOTTOM's small `h-auto` box, load-bearing
     for LEFT/RIGHT's `h-full`).
  3. **Width shrink-to-content instead of full-bleed (TOP/BOTTOM only):**
     `sheet.tsx`'s TOP/BOTTOM variants rely on bare `inset-x-0` with `width`
     left `auto` to stretch edge-to-edge — the plain-`<div>` default. On the
     native `<dialog>`, that did NOT stretch: measured rendered width came
     out shrink-to-fit (content width, e.g. ~447px on an ~1888px-wide test
     viewport) instead of full-bleed — a real Chrome behavior divergence
     from the classical CSS2.1 stretch algorithm this port works around
     rather than fully explains (setting `max-width:none` via inline style
     had zero effect on this specific symptom, ruling out `max-width` as
     ITS cause — it is a separate `auto`-width-resolution quirk). TOP/BOTTOM
     add `w-full` (not in `sheet.tsx`'s own source) to sidestep the `auto`-
     resolution ambiguity entirely — but `width:100%` is then itself
     subject to the SAME UA `max-width` (2) neutralizes on the block axis
     only, so TOP/BOTTOM also add their own explicit `max-w-none` (LEFT/
     RIGHT don't need one: their own `sm:max-w-sm` is already the sole
     author-origin `max-width` declaration and always beats the UA's,
     regardless of which is numerically smaller — cascade origin, not
     specificity or value, decides that tie).
  All four sides confirmed flush-to-edge, full-size, with working slide-in/
  slide-out enter and exit animations, in a real (focused, foregrounded)
  browser tab — see this task's report for the debugging trail, including a
  red herring (an unfocused/backgrounded MCP automation tab pauses CSS
  animations entirely, `document.visibilityState === "hidden"`, which
  briefly looked like a stuck-mid-animation position bug and was not one).
- ADAPT: `backdrop:bg-black/50` is folded onto `SheetContent`'s own class
  string — the same native-`::backdrop`-replaces-`Overlay`/`Portal`
  substitution as `DialogContent`'s own (`## dialog` WIN/GAP): `sheet.tsx`'s
  separate `SheetOverlay` (`fixed inset-0 z-50 bg-black/50` plus its own
  `data-[state=...]:animate-in/out fade-in/out-0` pair) is not ported at
  all — there is no second element for it to be. The backdrop's fade timing
  is not reproduced (a plain, unanimated translucent backdrop, exactly
  `DialogContent`'s own existing behavior) — not a new gap this task
  introduces, the same one `## dialog` already accepts.
- NOTE (signature judgment call): `SheetContent` carries a `hideCloseButton
  bool` param mirroring `DialogContent`'s own convention (zero value keeps
  shadcn's `showCloseButton` default of `true`) even though the task
  brief's own parts list only calls out `SheetContent(side)`.
  `showCloseButton` is a real, pre-existing `sheet.tsx` prop (not something
  newly grown since the brief was written, the category the brief's
  scope-out-via-GAP instruction actually targets), and `DialogContent`
  already established the exact bool-inversion pattern for this prop on the
  sibling component the brief explicitly points at for the close-button
  rendering ("compare dialog.gsx's injected button") — porting it keeps
  `SheetContent` at parity with `DialogContent`'s own capability. Flagged
  here as a judgment call, not a silent addition.
- MECHANISM: `side |> default("right")` both stamps `data-side` on the
  element (consistency with every other data-variant stamp in this
  codebase, plus availability to any downstream selector/JS) and selects
  one of `sheet.tsx`'s four static class blocks (right/left/top/bottom — no
  `data-[side=...]` selectors in the source to preserve, so this is a
  `switch` inside `class={}`, the same idiom as `item.gsx`'s variant/size
  pair, not a CSS-side data-attribute selector). `ui/dialog.js` itself never
  reads `data-side` — the slide direction is fully determined server-side
  by which static class block was selected, not client-side by the stamp.
- MECHANISM (close button structure, not `sheet.tsx`'s own): the injected X
  follows `DialogContent`'s own established structure (inline `<svg>` +
  `aria-label="Close"` on the `<button>`) rather than `sheet.tsx`'s actual
  source shape (`<XIcon className="size-4" />` + a separate `<span
  className="sr-only">Close</span>` for the accessible name) — for
  consistency across the dialog family (`Dialog`, and now `Sheet`), per the
  task brief's own framing ("compare dialog.gsx's injected button"). The
  CLASS STRING on the button and its icon IS `sheet.tsx`'s own, carried
  token-for-token (`data-[state=open]:bg-secondary`, not `DialogContent`'s
  `data-[state=open]:bg-accent data-[state=open]:text-muted-foreground`)
  — only the accessible-name/icon-embedding mechanics are shared with
  `DialogContent` rather than reproduced from `sheet.tsx`'s own JSX shape.
  Because `sheet.tsx`'s own close-button class string has no
  `[&_svg:not([class*='size-'])]:size-4` selector (unlike `DialogContent`'s
  own, which relies on exactly that selector to size an unclassed raw
  `<svg>`), the inlined `<svg>` here carries an explicit `class="size-4"`
  directly — matching what `sheet.tsx`'s own `<XIcon className="size-4" />`
  actually does, token-for-token, even though the icon-*embedding*
  mechanism (inline svg vs. a component) differs.
- GAP: `SheetOverlay`/`SheetPortal` are not ported — same reasoning as
  `## dialog`'s own Portal/Overlay GAP: the native `<dialog>` top layer
  replaces `Portal`, and `::backdrop` (folded onto `SheetContent`, see the
  ADAPT above) replaces `Overlay`. Nothing in this port ever needs a portal
  or a separate overlay element to target.
- GAP (narrow): `asChild` is not ported anywhere in this component — same
  narrow gap as `## dialog`'s own MECHANISM entry; the
  `data-gsxui-dialog-trigger`/`data-gsxui-dialog-close` attribute idiom is
  the replacement throughout.
- Registry: `sheet.gsx` imports nothing from `ui/icon`; `Sheet` calls
  `ui.Dialog` (flat-package intra-package edge, same shape as
  `## alert-dialog`'s own `dialog` dep) — `SheetTrigger`/`SheetContent`'s
  injected close button/`SheetClose` all render their own `<button>`
  rather than composing `ui.Button`, and the injected close button's
  screen-reader label imports `ui/i18n` (`i18n.T("Close")`) — `dialog` and
  `i18n` are the deps — `registry.Deps("sheet") == ["dialog", "i18n"]`,
  pinned in `internal/registry/registry_test.go`. `HasJS("sheet")` is
  `false` — like `alert-dialog`, it has no behavior module of its own,
  only `ui/dialog.js`, pulled in transitively.

## skeleton
- Straight port; no divergences.

## spinner
- MECHANISM: shadcn's `Spinner` renders lucide-react's `Loader2Icon` directly (`registry/new-york-v4/ui/spinner.tsx`). `ui/icon`'s generated set carries the same Lucide glyph as `icon.LoaderCircle` (Lucide icon name `loader-circle` — `Loader2Icon` is lucide-react's own alias for it, same underlying SVG path data), so this port is one `icon.LoaderCircle` call instead of a bespoke `<svg>`. With the `i18n.T("Loading")` label, `registry.Deps("spinner")` is `["i18n", "icon"]`, pinned in `registry_test.go`.
- MECHANISM: `ui/icon/icon.gsx`'s shared `svgIcon` wrapper defaults every icon to `aria-hidden="true"` unless the caller supplies its own `aria-hidden` — correct for the purely decorative chevrons/glyphs every other `icon.*` call in this package renders, but wrong for `Spinner`: shadcn's version is deliberately NOT hidden from assistive tech (`role="status"` and the `Loading` aria-label announce it as a live loading indicator). `Spinner` supplies `aria-hidden="false"` explicitly alongside `role`/`aria-label`, all three authored before `{ attrs... }` — the same overridable-default idiom as button's `type="button"` — so a caller can still override any of the three.

## textarea
- ADAPT: shadcn's Textarea takes its content via a `value` prop forwarded through `...props` onto React's controlled `<textarea value={...}>`. Native HTML `<textarea>` has no `value` attribute — its initial content is a text child. Ported as a `value string` param rendered as the (escaped) text child instead: `textarea.Textarea("initial text", nil)`.

## native-select
- RENAME (2026-07-24): `Select`/`SelectOption`/`SelectGroup` (file `ui/select.gsx`) → `NativeSelect`/`NativeSelectOption`/`NativeSelectGroup` (file `ui/native-select.gsx`); registry key `select` → `native-select`. `data-slot="select"`/`"select-trigger"` → `data-slot="native-select-wrapper"`/`"native-select"`, aligned with shadcn's own `registry/new-york-v4/ui/native-select.tsx` slot names (that file's `data-slot="native-select-wrapper"` div and `data-slot="native-select"` `<select>` map 1:1 onto this port's wrapper/select pair). Mirrors shadcn's own permanently-coexisting `select.tsx`/`native-select.tsx` split — frees the `Select`/`select` identifier space for the Tier 3 custom listbox (`docs/component-roadmap.md`). Pure rename: no class-string changes.
- ADAPT (native-first, prominent): shadcn's Select is Radix's full custom listbox — `SelectPrimitive.Root`/`Trigger`/`Portal`/`Content`/`Viewport`/`Item`/`ItemIndicator`/scroll buttons, driven entirely by client JS. v1 ships a styled **native `<select>`** instead: form-native, mobile-superior (the OS's own picker UI on touch devices, which Radix's custom listbox cannot delegate to), zero JS. shadcn's actual custom-listbox look (floating panel, check-mark indicator, keyboard-typeahead-driven Item highlighting) is **out of scope for v1 and tracked as post-v1 backlog** — what ships here is the shadcn *visual skin* (SelectTrigger's classes) applied to the real control, not a listbox reimplementation. `SelectContent`/`SelectItem`/`SelectValue`/`SelectLabel`/`SelectSeparator`/scroll-buttons are not ported; `NativeSelectGroup`'s label collapses onto native `<optgroup label=...>` (see MECHANISM below).
- ADAPT: SelectTrigger's class string is carried over token-for-token from `registry/new-york-v4/ui/select.tsx` except the following dropped, each dead or meaningless on a native `<select>`:
  - `data-[placeholder]:text-muted-foreground` — keys off Radix `SelectValue`'s `data-placeholder` state, which nothing in this port ever stamps (there is no controlled-value component standing in for the native control's own placeholder-less first-option display).
  - `data-[size=default]:h-9` / `data-[size=sm]:h-8` — Trigger's `size` prop (default `"default"`) is not ported (no size variant asked for in this task); replaced by an unconditional height — the default variant's own value — so the default visual height is preserved instead of shipping dead `data-[size=*]` selectors that nothing ever stamps. Same "bake in the default, drop the dead variant selector" call as avatar's dropped `data-[size=lg]/[size=sm]` pair (kept `size-8` unconditional). UPDATE (2026-07-24, nova density retarget): that baked-in default is now `h-8` (was `h-9`, the pre-nova default-variant value) — `## nova density` roadmap-lists the still-unported `size=sm` axis as a follow-up.
  - `*:data-[slot=select-value]:line-clamp-1 *:data-[slot=select-value]:flex *:data-[slot=select-value]:items-center *:data-[slot=select-value]:gap-2` — target a `data-slot="select-value"` child (Radix's `SelectValue`) that does not exist in this port; a native `<select>`'s displayed value is UA-rendered, not a child element these selectors could ever match.
  - `[&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 [&_svg:not([class*='text-'])]:text-muted-foreground` — descendant-`svg` selectors; the chevron is a *sibling* of `<select>` in this port (a native `<select>` can only contain `<option>`/`<optgroup>`, so an `<svg>` could never legally be its descendant either), styled instead via its own literal class list.
  - Kept and appended: `appearance-none pr-8` — `appearance-none` suppresses the UA select arrow so the custom chevron is the only one shown (same mechanical necessity as checkbox/switch's `appearance-none`, not present on the Radix version since it renders no native `<select>` at all); `pr-8` reserves the gap the chevron sits in.
- MECHANISM: the chevron renders via `<icon.ChevronDown class="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2 opacity-50"/>` as a sibling of `<select>` inside the `data-slot="native-select-wrapper" class="relative w-fit"` wrapper div, absolutely positioned over the trigger — this is the `native-select` → `icon` dependency `internal/registry` derives from the `.gsx` import and `registry_test.go` pins (`registry.Deps("native-select") == ["icon"]`).
- FINDING (2026-07-23, user report "style is wrong and very different than shadcn's"): the wrapper originally shipped as bare `class="relative"` (full-width block) with `w-fit` on the `<select>` — so the absolutely-anchored chevron pinned to the *wrapper's* far right edge, visually detached from the select box by the whole container width. shadcn never hits this because its chevron is a flex child *inside* the Trigger. Fix: the **wrapper** carries `w-fit` plus the caller's merged class (width intent like `w-full`/`w-[180px]` — where shadcn callers put it on Trigger — must size the box the chevron anchors to), and the `<select>` fills it with `w-full`; non-class attrs still land on the `<select>` (name/id/aria/disabled are form-control concerns). Same class-split idiom as AccordionContent. Render-string tests could never catch the detachment — found only by looking at the page next to shadcn's.
- MECHANISM: shadcn's separate `SelectGroup` (wrapper) + `SelectLabel` (child text with its own class string) collapse onto the one native `<optgroup label="...">` element — `<optgroup>` has no equivalent of an arbitrary styled label child, only a `label` attribute, so there is no class string of SelectLabel's to port; the attribute carries the text instead.
- WIN: `selected`/`disabled` on `NativeSelectOption` are HTML boolean attributes (`gsx.IsBooleanAttr` classifies both) — the Go `bool` params render bare/absent exactly like checkbox's `checked`, no `data-state` plumbing needed, unlike Radix's `SelectItem` (`data-[disabled]`, `ItemIndicator` mount-gating).
- FIX (option/optgroup system colors, 2026-10-26 — a real drift, not a ledgered divergence): upstream's
  `NativeSelectOption`/`NativeSelectOptGroup` put `bg-[Canvas] text-[CanvasText]` on the
  `<option>`/`<optgroup>` elements themselves — in `registry/new-york-v4/ui/native-select.tsx`
  AND in all three `registry/bases/*/ui/native-select.tsx`, since upstream's own
  `a7c3300d7` "fix(native-select): use system colors for option and optgroup" (2026-03-31,
  pre-dating the `ac60ef5c` pin). This port had neither token, in any of the 8 styles and
  nowhere in `assets/css/` either, so a native select's own popup list inherited the themed
  page colors instead of the UA's — dark-on-dark in Chrome under a dark theme. The porter
  could never have caught it: both tokens are the base component's STRUCTURAL class, not part
  of the per-style `.cn-native-select*` subset `apps/v4/registry/styles/style-<name>.css`
  carries — the same blind spot `## progress`'s own 2026-09-14 FIX names.
  Ported as a relational rule on the SELECT slot's recipe —
  `[&_option]:bg-[Canvas] [&_option]:text-[CanvasText] [&_optgroup]:bg-[Canvas]
  [&_optgroup]:text-[CanvasText]` — not as two new shape slots. `NativeSelectOption` renders a
  bare `<option>` carrying no class and no marker (`TestNativeSelectOptionDefault` pins that
  exact string), and `<option>`/`<optgroup>` are the `<select>`'s own children, so the
  shape-declared relational form is the mechanism already proved here by the chevron's
  `[&>svg]:` rules on the wrapper slot (see `registry/canonical/shapes/native-select.go`) —
  no slot added, no marker stamped, no shape change. Verified in compiled Tailwind output:
  all four utilities emit, resolving to `background-color: Canvas` / `color: CanvasText` on
  `option`/`optgroup` descendants. `TestNativeSelectOptionsUseSystemColors` pins them on the
  rendered output rather than the recipe, so it also covers the canonical -> generated -> `ui/`
  propagation — `TestNativeSelectPinned` cannot, since it builds its want from the same recipe
  CSS and a dropped token would move both sides of that comparison together.

## select
The custom Radix listbox (distinct from `## native-select`, which ships the styled native `<select>`; shadcn keeps both permanently, and so does gsxui). Parts: `Select`/`SelectTrigger`/`SelectValue`/`SelectContent`/`SelectGroup`/`SelectLabel`/`SelectItem`/`SelectSeparator`. Built on `ui/select.js`, which reuses `ui/dropdown-menu.js`'s popover machinery and layers a value model, typeahead, and a form bridge on top.
- WIN (machinery reuse): `SelectContent` rides the exact `DropdownMenuContent` mechanism — `popover="auto"` (top layer, light dismiss, free Esc), `closest("[data-gsxui-select]")` proximity wiring (no ids), the `data-state="open"` stamp BEFORE `showPopover()` (flash fix), the `pointerdown`-records-`wasOpen`/`click`-converges guard (the same outside-pointerdown-vs-light-dismiss race, since `SelectTrigger` is a real `<button>`), and `position: fixed` anchoring below the trigger (`data-side="bottom"` stamped statically). `select.js` additionally floors the content's `min-width` at the trigger's width (popper-equivalent to Radix's `--radix-select-trigger-width`).
- MECHANISM (discrete-transition reuse): the enter/exit class block (`opacity-0 scale-95 … transition-discrete duration-150 open:opacity-100 open:scale-100 starting:open:… data-[side=bottom]:starting:open:-translate-y-2`) ports byte-for-byte from `DropdownMenuContent`, replacing Radix's `data-[state=…]:animate-*`/`slide-in-from-*` keyframe block (same substitution ledgered under `## animations` and `## dropdown-menu`). Exit is inert for the same reason as dropdown's (popover is `display:none` before `data-state="closed"` is stamped) — closing snaps.
- FINDING (`aria-selected` is NOT simply "is this the value"): traced from `@radix-ui/react-select@2.3.1` `dist/index.mjs`, an item's `aria-selected = isSelected && isFocused` — an item that IS the select's current value but is not ALSO the currently highlighted item reports `aria-selected="false"`. `data-state="checked"|"unchecked"` is the SEPARATE, simpler attribute that tracks the value alone (and is what the checkmark's CSS keys off). `select.js` mirrors this exactly: `focusItem()` recomputes `aria-selected` on every focus change (true only when the newly-focused item is also the checked value; every other item forced false), while the value model touches only `data-state`. All items server-render `aria-selected="false"` (nothing is focused at first paint).
- MECHANISM (focus model — real DOM focus, NOT `aria-activedescendant`): items are permanently `tabindex="-1"`; `select.js` moves REAL DOM `.focus()` among them (`focus:bg-accent` gives the highlight), one at a time — `dropdown-menu.js`'s own roving-focus idiom, which the trace confirms is ALSO exactly what Radix's Select source does (`event.currentTarget.focus({preventScroll:true})` on hover, `focusFirst(candidateNodes)` on arrow keys). Deliberately NOT `command.js`'s `aria-activedescendant` model — Select's trigger is a `<button>`, there is no input to pin focus to and no visible-typeahead-box UX to protect. Hover-is-focus is gated on `pointerType==="mouse"` (touch/pen don't focus-on-hover); leaving the listbox parks focus on the content (`tabindex="-1"`, so arrow keys keep working) and clears every `aria-selected`.
- MECHANISM (typeahead — prefix + cycle, NOT command's fuzzy scorer): a bespoke ~20-line helper — a keystroke buffer reset after 1000ms idle, plain `startsWith` prefix matching, candidate list wrapped to start at the current item, and a same-character-repeat rule (a buffer of one repeated char, e.g. "bbb", normalizes to a single char and excludes the current item so repeated presses of the same key step through matches one at a time). Deliberately NOT `command.js`'s `commandScore` fuzzy engine — a materially different algorithm. Runs on BOTH the open listbox (moves focus) AND the CLOSED trigger (selects the value in place, like a native `<select>`). Space is swallowed as a search character only while a search is already in progress (`buffer !== ""`); a Space with an empty buffer is an OPEN request on the closed trigger / a selection on the open listbox. `OPEN_KEYS = [" ", "Enter", "ArrowUp", "ArrowDown"]`; on open, focus goes to the checked item if any, else the first enabled one (the map specifies no ArrowUp→last special case). `Tab` is `preventDefault`'d inside the open listbox (never leaves it, matching a native open `<select>`); `contextmenu` inside the content is suppressed. Arrow/Home/End move among enabled items only, clamped (no wrap).
- MECHANISM + GAP (form bridge — a hidden native `<select>`, not an `<input type="hidden">`): when `name != ""`, `Select` server-renders a real `<select aria-hidden="true" tabindex="-1" class="sr-only" name required disabled form>` sibling so native submission / `FormData` / a `<label>`'s click-through / autofill all see an ordinary working `<select>` (Radix's own `SelectBubbleInput` approach — a second fully-optioned select, not a hidden input). `select.js` keeps its `.value` synced on every selection and dispatches a bubbling `change` event (plain-DOM assignment, no property-descriptor bypass — there is no virtual-DOM layer to fight). **GAP (no-JS form submission carries no options)**: gsx has no context to collect the `SelectItem` values into the bridge at render time, so the server renders it with only a synthetic `<option value="">`; `select.js` populates one `<option>` per DOM item at init (module load, before any interaction — the bridge is complete by first user action). A form submitted with JS disabled therefore carries only the empty value. Radix's own bridge is SSR-populated via React context this port has no equivalent for — stated honestly, ledgered here.
- GAP (scroll up/down buttons dropped): `SelectScrollUpButton`/`DownButton` are not ported. Radix needs them mainly for its default `position="item-aligned"` mode (aligns the selected item under the trigger, can clip at the viewport edge); gsxui's anchoring is structurally always "popper-equivalent" (fixed-below-trigger, the only mode `dropdown-menu.js` implements), so the content's own `overflow-y-auto` (`max-h-96` cap) just scrolls natively — exactly `DropdownMenuContent`'s own precedent. The `scrollable` site example (27 items / 5 groups) exercises this under real long-content conditions.
- MECHANISM (groups/labels are a real structural port, not a collapse): unlike `ui.NativeSelect`'s `SelectGroup` (which collapses onto native `<optgroup label=…>` because an optgroup can't hold an arbitrary styled child), the custom listbox CAN, so `SelectGroup` → `<div role="group">` and `SelectLabel` → its own styled `<div>` both port as real, separate parts. `select.js` wires each group's `aria-labelledby` to its label's generated id at init (no context to pass ids at render time).
- MECHANISM (checkmark visibility — CSS gating stands in for Radix's `ItemIndicator` mount-gating): Radix mounts the `CheckIcon` only when the item is selected; gsxui server-renders it always and gates visibility in CSS — the item carries `group/select-item`, and the indicator span is `hidden group-data-[state=checked]/select-item:flex`, so the check shows only when `data-state="checked"`. Works with JS off (a server-checked item shows its check). `size-3.5 → size-4` is the one place nova's icon size GROWS.
- ADAPT (nova metrics): `SelectTrigger` — `gap-2→gap-1.5`, `rounded-md→rounded-lg`, `px-3→pr-2 pl-2.5` (directional split), `shadow-xs` DROPPED (matches native-select's own approved drop), `data-[size=default]:h-9→h-8` / `data-[size=sm]:h-8→h-7` plus the new `data-[size=sm]:rounded-[min(var(--radius-md),10px)]`, and the value-slot `gap-2→gap-1.5`; `focus-visible:ring-[3px]` kept verbatim (this codebase's universal focus-ring syntax, not nova's `ring-3`). `SelectContent` — `min-w-[8rem]→min-w-36`, `rounded-md→rounded-lg`, `border` KEPT (no `border→ring` swap, house convention), `duration-150` KEPT (popover family standard, not nova's one-off `duration-100`). `SelectLabel` — `px-2→px-1.5`, `py-1.5→py-1`. `SelectItem` — `gap-2→gap-1.5`, `rounded-sm→rounded-md`, `py-1.5→py-1`, `pl-2→pl-1.5`, `pr-8` unchanged (reserves the indicator slot). `SelectSeparator` — byte-identical.
- ADAPT (`data-disabled="true"` vs Radix's bare `data-disabled=""`): a disabled `SelectItem` stamps `data-disabled="true"` (gsx's conditional-attribute form) plus `aria-disabled="true"`; Radix stamps `data-disabled=""`. The `data-[disabled]` presence selector matches either, and `select.js`'s `"disabled" in item.dataset` check works the same — a value difference with no behavioral effect. Enabled items carry neither attribute (correct `data-[disabled]` presence semantics, unlike an always-rendered `data-disabled="false"`).
- ADAPT (pointer-type-aware activation): mouse selects on `pointerup` (Radix's snappier path; a `suppressClick` flag + `setTimeout(…, 0)` reset stops the trailing `click` from double-firing and never leaves the flag stale); touch/pen fall through to `click`; keyboard `Enter`/`Space` select via the content keydown handler. `gsxui:select` (with `{ value }`) is emitted on the root for every selection path.
- Registry: `select.gsx` imports `ui/icon` (SelectTrigger's `ChevronDown`, SelectItem's `Check`) — `registry.Deps("select") == ["icon"]`, the second `select → icon` edge the controls map called out (alongside `native-select`'s pre-existing one). `HasJS("select")` is true (`ui/select.js`); `native-select` remains JS-free.

- NOTE (`SelectGroup` carries no rule, 2026-12-14): upstream's
  `.cn-select-group` is `scroll-my-1 p-1` in all 8 sheets, and this port has no
  `group` slot at all — `registry/canonical/shapes/select.go`'s own header
  records the omission ("Slots with no rule in default.css at all
  (select-bridge, select-group) carry no accessor — nothing to migrate"), which
  was a statement about this port's pre-recipe CSS rather than a finding about
  upstream. The `p-1` half is already on the root here: upstream's
  `new-york-v4/ui/select.tsx` puts `p-1` on a separate `SelectPrimitive.Viewport`
  element that this port has no counterpart for, and
  `.gsxui-recipe-select-content` carries that `p-1` instead, so an ungrouped
  Select matches. What a GROUPED Select misses is the group's own nested `p-1`
  (upstream insets grouped items 0.5rem from the content edge, this port
  0.25rem) and its `scroll-my-1` scroll margin. Left alone deliberately: closing
  it means declaring a new shape slot plus a rule in all 8 sheets and in
  `internal/stylecontract`'s pinned Select axis, which is a structural change
  rather than the value/selector correction a parity pass carries, and the
  omission is recorded in source. Flagged for a maintainer decision.

## table
- NOTE: `Table` renders a scroll-container `<div data-slot="table-container">` wrapping `<table data-slot="table">`, matching shadcn's structure exactly. Fallthrough `attrs` land on the `<table>` element (where shadcn's `{...props}` lands), not the container div — the container is purely structural scroll-wrapping and has no props of its own in the source either.

## tabs
- GAP: Radix's client context (`TabsPrimitive.Root` tracking `value` and broadcasting it to every `Trigger`/`Content` descendant) has no gsx equivalent — parts are plain siblings, no shared tree state. `TabsTrigger`/`TabsContent` each take an explicit `selected bool`; the caller (which already has both its own value and the root's in scope when building the tree) resolves the `value == root's value` comparison and passes the result in. The zero value (`false`) renders inactive, so a caller who forgets the comparison never gets an accidentally-active tab. Same shape as the switch/checkbox/radio explicit-state ADAPTs, applied to a value the server genuinely cannot look up without context.
- WIN: server-rendered initial selection — `aria-selected`, `data-state`, and roving `tabindex` (`0` for the selected trigger, `-1` for the rest, matching the WAI-ARIA APG tablist pattern) are all derived from `selected` at render time, so first paint already matches the state `tabs.js`'s `activate()` would produce after a click — no visible "tabindex flip"/aria flip once the behavior module loads. `TabsContent` stamps the native `hidden` boolean attribute from `!selected`, so an inactive panel is genuinely not rendered/not in the accessibility tree even with JS disabled or not yet loaded.
- ADAPT: shadcn's `orientation` (horizontal/vertical) prop and `TabsList`'s `variant` (default/line) `cva()` axis are both out of task scope — no param for either, only horizontal/default ship. Every class token whose sole purpose was to key off one of those two Radix-only-reachable states is dropped as dead weight (same "drop the selector, don't ship dead CSS" call as avatar's size prop and dialog's close-button `data-[state=open]:` pair, not a new precedent): `Tabs`' root drops `group/tabs` and unwraps `data-[orientation=horizontal]:flex-col` to an unconditional `flex-col`; `TabsList` drops `group/tabs-list`, both `group-data-[orientation=vertical]/tabs:` tokens, and `data-[variant=line]:rounded-none`, folding cva's default-variant `bg-muted` in unconditionally; `TabsTrigger` drops the vertical-orientation `w-full`/`justify-start` pair, drops the entire `group-data-[variant=line]/tabs-list:` family (background/border overrides for a variant that no longer exists), unwraps `group-data-[variant=default]/tabs-list:data-[state=active]:shadow-sm` to an unconditional `data-[state=active]:shadow-sm`, and drops the `after:` line-indicator pseudo-element entirely (its only visibility rule, `group-data-[variant=line]/tabs-list:data-[state=active]:after:opacity-100`, can never fire under the one variant shipped, so the positioned-but-invisible `after:` box is pure dead CSS). Neither `data-orientation` nor `data-variant` is stamped anywhere — nothing reads them. `TabsContent`'s `flex-1 outline-none` has no orientation/variant dependency and ports unchanged.
- MECHANISM: `ui/tabs/tabs.js` (click + roving ArrowLeft/ArrowRight, both ordinary bubbling events — no `{ capture: true }` needed) re-stamps `data-state`/`aria-selected`/`tabindex` on every trigger and `data-state`/`hidden` on every panel by scoping to `closest("[data-gsxui-tabs]")`, then emits `gsxui:change` on the root with `{ value }` — the same closest-root delegation idiom as dialog's `rootOf`, and the same `gsxui:*` CustomEvent-as-API idiom as dialog's `gsxui:open`/`gsxui:close`.

## accordion
- FIX (`AccordionItem` open tint, 2026-09-14 — a real drift, not a ledgered
  divergence): `.gsxui-recipe-accordion-item` carried
  `data-[state=open]:bg-muted/50` in luma, maia, mira and rhea — the four styles
  whose upstream `.cn-accordion-item` rule has `data-open:bg-muted/50`. Nothing
  in gsxui stamps `data-state` on an accordion item: `AccordionItem` is a native
  `<details>` and accordion has no behavior module at all (`HasJS("accordion")`
  is false), so the selector could never match and the open item's muted tint
  simply never rendered in those four styles. The correct translation is the
  native `open:` variant — the same native-state substitution `DialogContent`,
  `SheetContent` and `DrawerContent` already make (`open:grid`, `open:flex` on
  their `<dialog>`s), and the same class of translation as the
  `data-checked:` -> `checked:` pass the three native `<input>` controls get
  (`## field-label focus ring`). `AccordionTriggerIcon`'s own
  `[[data-gsxui-slot-accordion-item][open]_&]:rotate-180` was already keying off
  the native attribute, which is what made the item rule's `data-[state=open]:`
  visibly inconsistent. The leak came from the porter itself: its universal
  `data-open:` -> `data-[state=open]:` rewrite (`openClosedMarkerRewrites`) is
  right for every component with a behavior module and wrong for these two, so
  `internal/stylegen/port` now names the slot that IS the `<details>`
  (`nativeDetailsSlots`: accordion `item`, collapsible root) and emits
  `open:`/`not-open:` there; on any other slot a `data-open:`/`data-closed:`
  token is a declared drop (content's animate pair, replaced by the
  `::details-content` MECHANISM below) or reported unmapped
  (`TestRewriteOpenClosedMarkerPerSlot`; the maia golden shows the result).
  `--check-authoring` rejects `data-[state=` in exactly those
  components' `registry/styles/*/` sheets, the same permanent-check rationale
  as the dead `data-checked` gate; every other component's sheet keeps using
  `data-[state=…]`, which its behavior module really does stamp.
- FIX (`Accordion` root, 2026-09-07 — a real drift, not a ledgered
  divergence): the root `<div>` rendered with no class at all in every style.
  `registry/canonical/shapes/accordion.go` declared no root slot, and
  `internal/stylegen/port`'s mapping table backed that up with a
  `"cn-accordion": {ok: false}` entry reading "the root element is purely
  structural." Both were checked against `registry/styles/nova/accordion.css`
  and are only nova's truth. Upstream's root is
  `cn(\"cn-accordion flex w-full flex-col\", className)`
  (`apps/v4/registry/bases/radix/ui/accordion.tsx` — the base that pairs with
  the `style-<name>.css` sheets this port reads, not
  `new-york-v4/ui/accordion.tsx`, whose Root carries no class), and four of the
  eight style sheets give `.cn-accordion` real presentation on top of that
  style-invariant base: `overflow-hidden rounded-2xl border` in luma, maia and
  rhea, `overflow-hidden rounded-md border` in mira. Nothing anywhere in the
  port supplied either half — `assets/css/foundation.css` has no
  `[data-gsxui-slot-accordion]` rule of any kind — so in those four styles the
  whole outer frame upstream draws around the item stack was missing (the
  items' own `not-last:border-b` dividers rendered as bare lines with no
  border, no corner radius and no overflow clipping to sit inside), and in all
  eight the root laid out as a block box rather than the `w-full` flex column
  upstream lays out. Fixed the way `button`'s root already was: the shape
  declares the root slot, `accordion.gsx` applies `accordion.Root()`, the
  mapping entry becomes a `{slot: "", ok: true, extra: [...]}` carrying the
  style-invariant base string, and each `registry/styles/<style>/accordion.css`
  gains its `.gsxui-recipe-accordion` rule — the four with an upstream rule
  from that rule plus the base string, the other four (lyra, nova, sera, vega,
  which have no `.cn-accordion` at all) from the base string alone, marked
  `carried` like every other counterpart-less rule. Verified by re-running
  `stylegen port --style all` against the pinned checkout: it reproduces all
  eight rules byte-for-byte and still reports `unmapped=0`.
- FIX (`AccordionContent` prose, 2026-09-07 — same root cause, same bump):
  `.gsxui-recipe-accordion-content-inner` carried only its per-style padding
  (`pt-0 pb-4`, nova/lyra's `pb-2.5`), because that is all
  `.cn-accordion-content-inner` says in each of the 8 style sheets. The inner
  div's other four utilities live in the base string beside the class —
  `[&_a]:underline [&_a]:underline-offset-3 [&_a]:hover:text-foreground
  [&_p:not(:last-child)]:mb-4` — and were dropped with it, so a link inside an
  accordion panel rendered with no underline and no hover colour, and a
  multi-paragraph panel lost its inter-paragraph spacing. Added as an `extra`
  in all 8 styles. This is the identical trio (plus the identical paragraph
  rule) `.gsxui-recipe-alert-title`/`-description` already carry, which is
  where the correction's shape comes from. Deliberately NOT carried from the
  same base string: `h-(--radix-accordion-content-height)`, Radix's measured
  height — this port animates through `::details-content` and has no such
  variable to read (see the CSS-only-animation MECHANISM below).
- WIN: Radix's `AccordionPrimitive.Root`+`Item` client state machine (`type="single"`/`"multiple"`, `collapsible`, `value`/`onValueChange`, keyboard-nav Item coordination) is replaced by grouped native `<details name="…">`: the browser itself enforces "opening one member of a group closes the rest," zero JS, zero client state to keep in sync with the server-rendered markup. Verified interactively (dev/preview.html): opening Item 2 closes Item 1 with no script involved at all.
- GAP: same shape as tabs' `value` — grouping-by-name is a real browser mechanism, not client-side context, so nothing exists for a root to propagate down to its items. The caller passes the same `name` to `Accordion` and to every `AccordionItem` in the group explicitly. `Accordion`'s own `data-name` stamp is a readability/debugging aid only — nothing reads it back (there is no `accordion.js`).
- WIN: `AccordionItem`'s `open bool` server-renders the initial expanded/collapsed state as the native `open` boolean attribute (zero value `false` = collapsed, matching shadcn's Radix default of nothing expanded until interacted with) — thereafter, opening/closing and the exclusive-group behavior are entirely native, no hydration step to reconcile.
- ADAPT: the Radix `Header`+`Trigger` pair is flattened into a single `<summary>` — a bare block-level `<summary>` already lays out its own clickable row, so the wrapping `<AccordionPrimitive.Header className="flex">` is dropped along with the now-meaningless `flex-1` on the Trigger (there is nothing left to flex within). `list-none` and `[&::-webkit-details-marker]:hidden` are added (not in shadcn's source, which has no native disclosure marker to suppress) to strip the browser-drawn triangle both marker mechanisms produce, leaving only the ported chevron visible.
- ADAPT: the rotate-on-open selector moves off the trigger and onto the chevron icon itself, because `<summary>` carries no `data-state` (Radix's trigger-side hook `[&[data-state=open]>svg]:rotate-180` has nothing to key off here) — native `<details>` truth is the `[open]` attribute on the ancestor `<details>`, not anything on `<summary>`. The chevron's own class carries `[[open]>summary_&]:rotate-180`, an arbitrary-variant selector reading "an ancestor with `[open]`, with a `summary` directly beneath it, with this element somewhere under that summary." Validated two ways in this sandbox (no Tailwind build available to compile it directly, flagged for a real-browser check downstream): (1) against Tailwind v4's documented ancestor-selector idiom for arbitrary variants (`[.dark_&]:…`-style "referencing the parent when nesting," substituting the attribute selector `[open]` plus a child combinator for the documented class-selector case — structurally the same shape, just one hop deeper); (2) against `merge.Merge` (`tailwind-merge-go`, this repo's configured `class_merger`), which round-trips the bracketed token unchanged and correctly buckets it as a `rotate` utility. Note the merge semantics precisely: a bare caller-supplied `rotate-90` does *not* replace this variant-scoped token — an unscoped utility and a `[[open]>summary_&]:`-scoped one aren't merge conflicts (the same non-collision as an unscoped utility next to a `hover:`-scoped one), so both would apply and the CSS cascade decides. A caller who wants to override the rotation must supply the same variant prefix, e.g. `[[open]>summary_&]:rotate-90`. No structurally-implausible fallback was needed; the brief's given selector is used as specified.
- ADAPT: shadcn's `ChevronDownIcon` class carries `pointer-events-none` and `translate-y-0.5` that this port drops. `pointer-events-none` existed so the icon couldn't steal a click from Radix's button-role Trigger; here the click target is the whole `<summary>` (native disclosure semantics, not an attached click handler), so there is nothing for the icon to steal. `translate-y-0.5` nudged the icon against the now-removed `Header` wrapper's row baseline; with the icon sitting directly in `<summary>`'s own flex row there is no longer a baseline mismatch to correct for.
- MECHANISM (CSS-only animation, shipped): shadcn's `data-[state=open]:animate-accordion-down`/`data-[state=closed]:animate-accordion-up` pair is dropped (nothing stamps `data-state` here) and replaced by pure CSS in gsxui.css keyed on the data-slot attributes: `[data-slot="accordion-item"]::details-content` — the pseudo-element wrapping everything but the summary — transitions its grid row `0fr -> 1fr` on `[open]`, which is a height-to-auto animation needing neither `interpolate-size` nor Radix's measured `--radix-accordion-content-height`, plus `content-visibility ... allow-discrete` so the collapsing content stays rendered until the close transition finishes (`min-height: 0` on the content div lets the 0fr row actually collapse). Browser-verified both directions via rAF height sampling (0->36px easing across ~100 frames at a stretched duration). Progressive enhancement: browsers without `::details-content` ignore the rules and toggle instantly, exactly the pre-animation behavior. The block lives in assets/gsxui.css AND web/site.css (the site copies, never imports — `TestAccordionAnimationCSSDriftPin` pins the two byte-identical).
- WIN: shadcn's `AccordionContent` splits its rest-props from its `className` by hand — Radix's outer `Content` element takes `{...props}` and a hardcoded `className="overflow-hidden text-sm"`, while the caller's `className` is redirected onto a separate inner `<div className={cn("pt-0 pb-4", className)}>` wrapper via `cn()`. gsx expresses the same routing declaratively instead of by manual prop-plumbing: `AccordionContent` spreads `attrs.Without("class")...` onto the outer div (rest props, class excluded) and merges `attrs.Class()` into the inner wrapper's `class={ "pt-0 pb-4", attrs.Class() }` — the queryable-bag pattern (`Without`/`Class` as bag accessors) makes the split a one-line read instead of a second component-local variable.
- MECHANISM: `AccordionItem`'s `border-b last:border-b-0` ports unchanged.
- Registry: `accordion.gsx` imports `ui/icon` for the chevron — `registry.Deps("accordion") == ["icon"]`, same dependency-derivation mechanism as Task 6's dropdown/select → icon.

## dropdown-menu
- MECHANISM: hover highlight IS focus — shadcn item classes style `focus:` only because Radix moves roving focus onto hovered items; dropdown-menu.js ports that (pointerover → item.focus(); leaving the menu parks focus on the content via tabindex="-1" so arrow keys keep working).
- ADAPT: Radix runtime CSS vars (`--radix-*-available-height`/`transform-origin`) don't exist without Radix — replaced with static `max-h-96` / `origin-top-left`.
- ADAPT: `dropdown-menu.js` sets `content.style.inset = "auto"` before setting `left`/`top` — the UA popover default rule (`inset: 0`) otherwise leaves `right: 0; bottom: 0` active alongside the hand-set `left`/`top`, collapsing/mispositioning the content since only two of the four inset edges were ever overridden.
- WIN: Radix Portal/Content replaced by the native popover API (`popover="auto"` on `DropdownMenuContent`) — top layer, light dismiss, and Esc are all browser-native, same win as dialog's `<dialog>`. Trigger↔content wiring is `closest("[data-gsxui-dropdown]")` proximity in JS, no ids, same MECHANISM as dialog.
- NOTE (superseded stopgap): positioning now runs through `gsxui.js`'s shared `position()` engine (below the trigger, left-aligned, 4px gap): main-axis flip with `data-side` tracking the placed side (a bottom-edge menu opens ABOVE and stamps `data-side="top"`, so the `data-[side=top]` enter slide is now live too; the authored `"bottom"` is restored on close), cross-axis shift, hard viewport clamp, reposition on window scroll/resize while open. Still not a full Floating-UI port — deltas in `ui/gsxui.js`'s positioning header. CSS anchor positioning remains the eventual native replacement.
- `DropdownMenuGroup`, `DropdownMenuCheckboxItem`, `DropdownMenuRadioGroup`/`DropdownMenuRadioItem`, and `DropdownMenuSub`/`DropdownMenuSubTrigger`/`DropdownMenuSubContent` ship (Tier 4 Batch B Task 1). Source: `docs/superpowers/plans/2026-07-25-tier4-source-map-menus.md` `## shared-items`.
- ADAPT: the `inset` prop on `DropdownMenuItem`/`DropdownMenuLabel`/`DropdownMenuSubTrigger` is a CSS-only axis — the caller stamps `data-inset` through attrs and each style's recipes carry `data-inset:pl-<N>` with per-style, per-family upstream values (lyra's menubar is pl-8 while its dropdown/context are pl-7). History: the prop was first dropped as dead weight, then revived as a components-layer escape-hatch rule in assets/css/styles/default/menu.css pinned to pl-7 — which was itself dead CSS (every recipe's own `px-*`/`pl-*` utility outranks components-layer padding, so nothing ever indented; found by the 2026-08-14 upstream parity review). The rule moved onto the recipes, where the `[data-inset]` variant outranks a caller's plain `pl-*` exactly as upstream's does.
- MECHANISM: `DropdownMenuItem` is a real menu item on `<div role="menuitem" tabindex="-1">` (Radix's own `Item` is also a non-native, ARIA-role div, so this isn't a native-first swap like checkbox/radio/switch — it's a straight structural port). `dropdown-menu.js`'s arrow-key roving focus walks `[role="menuitem"]:not([aria-disabled])` within the content; click on an item emits `gsxui:select` then closes via `hidePopover()`.
- A11Y: `aria-haspopup="menu"` and the initial `aria-expanded="false"` are server-rendered on `DropdownMenuTrigger`; `aria-expanded` is synced by `dropdown-menu.js` on the `toggle` event, same non-bubbling-event/capture pattern as dialog. On open, the first enabled menu item receives focus.
- NOTE: state + events ride `ToggleEvent` (`toggle`, capture-delegated) — same rationale as dialog's ledger NOTE (covers every open/close path including light dismiss and Esc, which a `close`-only or click-only wiring would miss).
- ADAPT (verified in-browser): exit animations are inert — the native popover is display:none before data-state="closed" is stamped, so data-[state=closed]:animate-out never runs; closing snaps. Accepted for v1; an animated-close strategy (beforetoggle/allow-discrete or dialog-style cancelable request) is in the README backlog.
- MECHANISM (trigger click-close guard): with `popover="auto"`, a real pointerdown on the trigger is an *outside* pointerdown relative to the content (the trigger isn't inside it) — the popover API light-dismisses on that pointerdown before the subsequent click fires, so a bare `togglePopover()` in the click handler would see an already-closed popover and wrongly reopen it. `dropdown-menu.js` guards this by recording, on `pointerdown`, whether the content was open at that instant (`trigger.dataset.gsxuiWasOpen`); the `click` handler reads and clears that flag and no-ops if it was `"true"` (light dismiss already closed it), otherwise falls through to an explicit `hidePopover()`/`showPopover()` pair (never a bare `toggle`) so the keyboard-activation close path (no intervening pointerdown, flag stays `"false"`) still works. Real-pointer verification of the light-dismiss race is unavailable in this session's dev harness (no real pointer device to reproduce the pointerdown/click ordering); the guard is state-preserving either way — with or without the race actually firing, the trigger always converges on toggling from the popover's actual current state rather than an assumed one.
- ADAPT (submenus — popover nesting, not portalling, load-bearing): Radix portals `SubContent` to `document.body`, same as top-level `Content`; that has no equivalent on the native popover API. `DropdownMenuSubContent` renders `popover="auto"` DOM-nested inside its `DropdownMenuSub`, which itself sits inside the parent `DropdownMenuContent` (pinned, class strings included, by `TestDropdownMenuSubNestsContentInsideParentContentPinned` — a plain index-order check would be a tautology here, since the caller builds the tree and gsx has no portal to regress against). Measured in Chrome (both via `ui/dropdown-menu_test.go`-adjacent manual probing and a standalone nested-popover harness during this task):

  | scenario | parent's fate |
  |---|---|
  | child popover DOM-nested inside parent, opened with `showPopover()` | stays open |
  | child not nested, opened via a real `popovertarget` invoker click | stays open |
  | child not nested, opened programmatically with `showPopover()` | light-dismisses |
  | (this task, empirical) parent `hidePopover()`'d while a DOM-nested child is open | child auto-closes too, no manual cascade needed |

  A `popover="auto"` establishes its ancestor chain by DOM containment OR by invoker relationship; submenus open on `pointerenter` and `ArrowRight`, not only click, so every open is programmatic — DOM nesting is the only robust option. Also verified in-browser: the parent content's own `overflow-x-hidden overflow-y-auto` (plus a simulated `transform: scale()`, matching the enter/exit transition) does NOT clip the nested, open submenu — once shown, a popover is promoted to the top layer for painting/stacking, exempt from any DOM ancestor's overflow/clip/transform. No fix was needed on `DropdownMenuContent`'s own pinned class.
- MECHANISM (server-rendered checked state): `DropdownMenuCheckboxItem`/`DropdownMenuRadioItem` take a `checked bool` stamping `aria-checked` + `data-state="checked"|"unchecked"` on first paint — correct with JS disabled. Unlike Radix's own `ItemIndicator` (mounts/unmounts its check/circle icon by React state), the icon is always rendered server-side; visibility is pure CSS via the ancestor-selector arbitrary variant `[[data-state=checked]_&]:flex` on the indicator `<span>` (same `[[…]_&]` idiom as `sidebar.gsx`/`kbd.gsx`/`collapsible.gsx`) — chosen over a named `group/…:` marker specifically so the item's own pinned base class string needs no extra token. `dropdown-menu.js`'s click handlers only flip `aria-checked`/`data-state`; no icon markup is ever duplicated into JS (which would be an import invisible to `registry.Deps`).
- ADAPT (checkbox vs radio close behavior): selecting a checkbox item flips it in place and does NOT close the menu — a deliberate ADAPT per the task brief, not a Radix default (Radix's real `CheckboxItem` `onSelect` closes the menu unless the caller calls `preventDefault()`; this port simply never closes on a checkbox select, full stop). Selecting a radio item DOES close the menu, same as a plain `Item`. `data-gsxui-dropdown-radio-group` scopes the "clear every other item" sibling walk to one radio group, so a page with more than one group doesn't cross-clear.
- MECHANISM (select-from-within-a-submenu closes the WHOLE menu): a plain/radio item's click handler resolves the content to hide via `contentOf(item)` — walking up to the `[data-gsxui-dropdown]` root and back down to its OWN `[data-gsxui-dropdown-content]` — not `item.closest(CONTENT_SELECTOR)`, which from inside a submenu would resolve to the nearest `[data-gsxui-dropdown-sub-content]` ancestor and close only that submenu, leaving the root open with the sub-trigger still highlighted. One `hidePopover()` call on the root is sufficient: per this ledger's own measured cascade (the ADAPT above), closing an ancestor auto popover closes any nested-open descendant along with it.
- MECHANISM (fix round 1, 2026-07-25 — hook attributes MUST be component-namespaced, never a prefix shared across modules): `DropdownMenuCheckboxItem`/`RadioGroup`/`RadioItem`/`Sub`/`SubTrigger`/`SubContent` originally shipped with a shared `data-gsxui-menu-*` prefix (the plan's own original prescription, since reverted), on the theory that these six parts are byte-identical between `dropdown-menu.tsx` and `context-menu.tsx` (`## shared-items` §1) so their DOM hooks could be too. They cannot: `ui/gsxui.js`'s delegation registry (`on(type, selector, handler, opts)`) keys its handler map only by `` `${type}:${capture}` ``, and `dispatch` invokes **every** registered handler whose selector matches the event target, regardless of which module registered it. `ui/index.js` imports both `dropdown-menu.js` and `context-menu.js`, so an identical selector registered by both fires both modules' handlers on one event. Measured live on the built site (dropdown page, Tier 4 Batch B Task 2 review): one click on a checkbox item left `data-state`/`aria-checked` net-unchanged (handler A flips it, handler B immediately reads A's own write and flips it back) and fired `gsxui:change` twice; the same collision broke click-to-open on submenus (A opens and stamps `data-state="open"`, B sees it already open and closes it), made `ArrowUp`/`ArrowDown` inside a `SubContent` skip every other item (two competing keydown handlers both walking `ownItems`), and doubled `gsxui:open`/`gsxui:close` on every submenu toggle. Fixed by namespacing per component instead: `data-gsxui-dropdown-{checkbox-item,radio-item,radio-group,sub,sub-trigger,sub-content}` here, `data-gsxui-contextmenu-{checkbox-item,radio-item,radio-group,sub,sub-trigger,sub-content}` in `## context-menu` below — slotting into each component's own existing `data-gsxui-dropdown`/`data-gsxui-dropdown-content` and `data-gsxui-contextmenu`/`data-gsxui-contextmenu-content` namespaces. No other component in this codebase shares a hook prefix across two `.js` modules; this was the first, and the plan is amended to never prescribe one again (`## menubar`, Task 3, will need its own third namespace for the same shared-items parts).
  This is now enforced: jstest/specs/invariants.spec.ts records the registry
  through a shimmed gsxui.js and fails if any element on any example page is
  matched by two modules' selectors for the same (type, capture) pair.
- MECHANISM (submenu open/close): opens immediately on `pointerover`, `ArrowRight` (keyboard, moving focus into the submenu's first item explicitly — deliberately NOT relying on native popover focus-restoration on close, which would race this port's own hover-follows-pointer focus model), and click (idempotent, for touch/no-hover pointers); `ArrowLeft` inside a submenu closes it and returns focus to its trigger explicitly. Closing rides a pointer-leave grace period shaped exactly like `hover-card.js`'s own `scheduleShow`/`scheduleHide` timer pair (`SUB_CLOSE_DELAY = 100`, same value, per the task brief's "match the shipped hover-card.js grace-period precedent") — but unlike hover-card, only close is delayed; open is immediate, per the brief's own spec. Arrow-key-driven focus moves at a given level close any OTHER open sibling submenu at that level (a submenu opened earlier by hover, with the mouse then stationary, would otherwise stay visually open once keyboard focus moves elsewhere — mouse-driven moves don't need this, since actually leaving a sub-trigger by pointer movement already fires `pointerout`, scheduling the same close). `data-state="open"` is stamped on both the sub-trigger and its content BEFORE `showPopover()` — the same flash-avoidance rule as the top-level trigger's click handler.
- GAP (submenu scope, v1): submenu positioning prefers `data-side="right"` (open to the right of the trigger, top-aligned minus a 4px offset) through the same shared `position()` engine as the top-level content — a right-edge submenu flips to the left and stamps `data-side="left"`; main-axis flip only, not Floating-UI's full fallback-placement list. No `aria-controls` is wired from a sub-trigger to its content (would need a generated id, deferred — see `## select`'s own id-generation-at-init precedent for the eventual shape). No open-delay/hover-intent on submenu open (Radix's likely real behavior, `derived-not-read` per the source map) — only close has a grace period, per the brief's literal spec; revisit if diagonal mouse movement across sibling triggers proves to flicker in practice. No RTL/`dir` awareness (codebase-wide gap, not submenu-specific — see `## toggle-group`'s own GAP entry for this same limitation elsewhere).

## toggle
- GAP (form: `<input type="checkbox">` rejected): the same "real form control, zero JS" idiom `## checkbox`/`## switch` use was considered here too and rejected — `input` is a VOID element (no children, no closing tag), while `Toggle`'s entire visible surface IS its children (an icon, text, or both — every one of shadcn's own `toggle-*.tsx` examples renders a Lucide icon, sometimes plus a label, as `Toggle`'s children), rendered inside the pressable control itself, not a `<label>` sibling to a hidden control. A `<button>` is the only element shape that can both be the toggle and hold arbitrary child content, so this port needs a small behavior module (`ui/toggle.js`) rather than riding free on browser `:checked` state.
- ADAPT (explicit initial state): `pressed bool` stands in for Radix's `TogglePrimitive.Root` uncontrolled `pressed`/`defaultPressed` — the same shape as `## tabs`' `selected`/`## collapsible`'s `open`. Zero value (`false`) renders unpressed (`aria-pressed="false" data-state="off"`), matching Radix's own default; `pressed={true}` server-renders already-on with no click required.
- WIN: `toggleVariants`' cva map (`variant`: default/outline, `size`: default/sm/lg) is every case a static class block picked by the JS-resolved prop value — no `data-[variant=]:`/`data-[size=]:` selectors exist in `registry/new-york-v4/ui/toggle.tsx` to preserve, so both port as a `switch` inside `class={}`, the same idiom as `## button`'s `variantClass`/`sizeClass` pair (inlined here, like `## item`'s own pair, since only `Toggle` uses it). The one data-keyed selector upstream DOES have, `data-[state=on]:bg-accent data-[state=on]:text-accent-foreground`, carries verbatim in the shared base class — it lights up once `ui/toggle.js` flips `data-state` on click.
- ADAPT: `data-variant`/`data-size` are stamped via the house `|> default(...)` pattern (`## button-group`'s own ADAPT note names this convention explicitly) for consistency with every other cva-backed component in this codebase, even though shadcn's own `Toggle` stamps neither — Radix's `TogglePrimitive.Root` receives only `data-slot`; `toggleVariants` resolves straight to `className`, no data attrs of its own to port.
- MECHANISM (`ui/toggle.js`): one capture-delegated click listener on `[data-gsxui-toggle]` — reads the current `aria-pressed`, flips both `aria-pressed` and `data-state` to the opposite state, then emits a bubbling `gsxui:change` CustomEvent with `{ pressed }`, the same event-shape convention as `## tabs`' own `gsxui:change` (value-flip components emit `gsxui:change`; open/close components emit `gsxui:open`/`gsxui:close`, per `## dialog`). No non-bubbling event to intercept here (unlike dialog's `toggle`/`cancel`), so the listener needs no `{ capture: true }` — a plain `click` delegated the same way as `## tabs`' own trigger click, the simplest existing behavior module and this task's stated template.
- Registry: `toggle.gsx` imports nothing from `ui/icon` and calls no other `ui.*` component — `registry.Deps("toggle")` is empty (the site example's `icon.Bold`/`Italic`/`Underline` imports live in `site/examples/toggle/basic.gsx`, which `internal/registry` never scans — same shape as `## collapsible`'s own deps entry). `HasJS("toggle")` is `true` (this task's own `ui/toggle.js`) — the first Tier 2 component to gain a behavior module of its own rather than reusing another component's (`## alert-dialog`/`## sheet` both reuse `dialog.js` transitively; `toggle` is standalone).

## toggle-group
- FINDING (shadcn upstream, dead selector in `toggle-group.tsx` itself): `ToggleGroup`'s root class carries `data-[spacing=default]:data-[variant=outline]:shadow-xs`, but `data-spacing` is stamped as the literal prop value (`data-spacing={spacing}`, default `0`, a JS **number**) — never the string `"default"`. `data-[spacing=default]` can therefore never match anything the component itself ever renders; it is dead CSS in the shadcn source, not just a port-time casualty. (Circumstantial evidence for what was probably intended: the ITEM's own `data-[spacing=0]:shadow-none` suppresses the per-item outline shadow when items are joined into one pill — the root's shadow was very likely meant to substitute a single shadow around the whole pill in that same `spacing=0` case, i.e. the selector should read `data-[spacing=0]`, not `data-[spacing=default]`.) Unlike this codebase's usual "port dead weight, ledger it" convention (`## dialog`'s dropped `data-[state=open]:` pair is that precedent), this port DROPS the selector outright instead of porting it verbatim — nova's own `.cn-toggle-group` (`style-nova.css` L1371-1373) already drops it rather than fixing the typo, and this port follows nova's own precedent (a deliberate deviation from the house convention, called out here rather than silently mirroring nova).
- GAP (horizontal-only v1): `data-orientation="horizontal"` is stamped on both `ToggleGroup` and `ToggleGroupItem`, but only the horizontal corner-rounding selectors ship (`data-[orientation=horizontal]:data-[spacing=0]:first:rounded-l-lg`/`last:rounded-r-lg`). Vertical orientation is real new functionality nova adds on top of new-york-v4 (`group-data-vertical/toggle-group:data-[spacing=0]:first:rounded-t-lg` etc. — new-york-v4's own markup never varies rounding by orientation at all, so a naive vertical port would round the wrong corners), not just a metric bump — out of v1 scope, same "scope out the axis, ledger it" call as `## tabs`' dropped `orientation` prop. `toggle-group.js`'s arrow-key handling is written for horizontal only (ArrowLeft/Up and ArrowRight/Down both move focus, since `data-orientation` is always `"horizontal"` in this port); wiring vertical would mean gating that on the real attribute the same way the CSS above would need to.
- ADAPT (`groupType`, not `type` — group→item inheritance is explicit params): Radix's `ToggleGroupContext.Provider` broadcasts `type`/`variant`/`size`/`spacing` from `ToggleGroup` to every `ToggleGroupItem` automatically; gsx has no context, so `ToggleGroup(groupType, variant, size, spacing, …)` and `ToggleGroupItem(groupType, variant, size, spacing, pressed, value, …)` both take all four explicitly — the caller (which already has every value in scope when building the tree) repeats them at every item call site, the same "no context" shape as `## tabs`' `selected`. The parameter is spelled `groupType`, not `type` — `type` is a Go keyword and cannot be a component parameter name (confirmed: `component X(type string, …)` fails to parse with `expected ')', found 'type'`), a different flavor of Go-keyword workaround than `select`/`switch`'s own (those needed the workaround at the file/package-name level only; this one is at the parameter level). `groupType == "single"` selects `role="radiogroup"` (root) / `role="radio" aria-checked` (item); anything else, including the Go zero value `""`, renders `role="toolbar"` (root) / `aria-pressed`, no role override (item) — Radix throws if `type` is omitted at mount, which Go has no render-construction-time equivalent for, so this is a doc-comment API contract rather than a runtime check. Radix's group-level `disabled` OR-cascade (`context.disabled || props.disabled`) has the same no-context shape and is NOT ported as special logic: `disabled` flows through each element's own `attrs` bag independently (native `<button disabled>` on the item; an inert-but-present attribute on the root's `<div>`), so a caller disabling a whole group passes `disabled` to every item explicitly, same as the other four inherited values.
- ADAPT (JS-normalized roving tabindex, not SSR-computed): unlike `## tabs`' `TabsTrigger`, which server-renders its roving `tabindex` from a caller-supplied `selected bool` comparison, `ToggleGroupItem` stamps NO `tabindex` attribute at all — every item is a plain, fully-tabbable element until `ui/toggle-group.js` loads (a graceful no-JS fallback: no JS means every item is its own tab stop, not zero of them). At module-init time (same one-time `document.querySelectorAll` scan `## command`'s own initial `filter()` pass uses), and again on every click/arrow-key move, `toggle-group.js` collapses the group to exactly one `tabindex="0"` item — the pressed-and-enabled item if one exists, else the first non-disabled item — and sets every other item to `tabindex="-1"`. This priority is type-agnostic: it applies identically whether `groupType` is `"single"` or `"multiple"`, matching Radix's own traced `RovingFocusGroup` entry-focus chain (the map's behavior contract conditions "active item wins, else first" on nothing but disabled-ness — never on `type`), not a single-type-only rule. This was chosen over SSR-computed tabindex because, unlike `TabsTrigger`'s single `selected` comparison, roving-focus entry priority needs a scan across ALL sibling items (find the pressed one, or fall back to first-enabled) that the item component itself cannot do — it only ever sees its own params, not its siblings'.
- ADAPT (Shift+Tab exit has no dedicated handler): the map's traced Radix behavior intercepts Shift+Tab (`onItemShiftTab`) to force the group container's own `tabIndex` to `-1` for one blur/focus cycle, ensuring Shift+Tab exits the whole group in a single press. This port has no equivalent keydown interception — and doesn't need one: because roving tabindex already collapses the group to exactly one tab stop at all times post-init, a plain Shift+Tab from that one focused item already lands on whatever precedes the group in the page, with no other item in the group reachable via Tab to "catch" it. Radix's `onItemShiftTab` earns its keep inside their FocusScope architecture (which additionally makes the group's own container element a fallback tab stop in some states); a plain-DOM roving-tabindex port has no such fallback container tab stop to guard against, so the one-tab-stop invariant alone is sufficient.
- GAP (RTL arrow-key swap not ported): the map's traced behavior contract includes Radix's `getDirectionAwareKey`, which swaps `ArrowLeft`/`ArrowRight` when `dir === "rtl"`. `toggle-group.js` has no `dir`/RTL awareness at all — ArrowLeft is always "prev" and ArrowRight is always "next", regardless of the page's writing direction. No gsxui component has `dir`/RTL support today (no other ported component's own ledger entry mentions one either), so this isn't a toggle-group-specific gap so much as a codebase-wide one surfacing here first because toggle-group is the first component whose traced Radix source happens to branch on `dir`; revisit if RTL ever becomes a target.
- MECHANISM (single-type replace-on-activate): `ToggleGroupImplSingle`'s `onItemActivate` is `setValue` — clicking a new item simply replaces which one is checked, no "uncheck the others" loop is needed because there's a single value context to update. This port has no shared value state to update (no context), so `toggle-group.js` restates the same *effect* explicitly: on a `groupType="single"` item's activation, it flips that item's own `data-state`/`aria-checked`, then walks every other item under the same root and force-clears theirs — same visible outcome (exactly one `data-state="on"` at a time), different mechanism (an explicit sibling walk standing in for context's implicit fan-out). Clicking the already-pressed item toggles it off, porting Radix's own allow-empty-single-value default.
- MECHANISM (`ui/toggle-group.js`): reuses `## dropdown-menu`'s `closest("[data-gsxui-toggle-group]")` proximity-wiring idiom (not its code) — real DOM focus moves between real `<button>` elements via `.focus()`, no `aria-activedescendant`, the same shape dropdown's roving arrow-key walk uses, except toggle-group's items are ALWAYS real tab stops (roving tabindex, not "only reachable once a popover is open"), so the walk also writes real `tabindex` 0/-1 toggling rather than dropdown's fixed `-1`/`.focus()`-only pattern. Key map: `ArrowLeft`/`ArrowUp` → prev, `ArrowRight`/`ArrowDown` → next, `Home`/`PageUp` → first, `End`/`PageDown` → last, looping at both ends — ported verbatim from the traced `getFocusIntent`. A held modifier key (`metaKey`/`ctrlKey`/`altKey`/`shiftKey`) suppresses the whole handler, porting Radix's own early-return guard. Click activation emits `gsxui:change` on the root with `{ value }` — a string (the newly-pressed item's `value`, or `""` if the click toggled it off) for `groupType="single"`, an array of every currently-pressed item's `value` for `groupType="multiple"` — the same `gsxui:change` event-name convention `## tabs`/`## toggle` both use for value-flip components, with a payload shape chosen to fit a group value rather than a single boolean/string.
- Registry: `toggle-group.gsx` has no `ui/icon` import and no intra-package reference to `toggle.gsx` — `ToggleGroupItem` inlines its own `class={}` switch rather than calling `toggle.gsx`'s helpers; the CSS pack owns the shared "toggle toggle-group-item" token's declarations and `toggle-group.js` owns group interaction, so there is no source or behavior dependency on `toggle.gsx` — `registry.Deps("toggle-group")` is empty, same shape as `## toggle`'s own deps entry, pinned in `internal/registry/registry_test.go`. `HasJS("toggle-group")` is `true` (this task's own `ui/toggle-group.js`, not a reuse of `toggle.js` — the two components' interaction models, roving-tabindex-across-siblings vs. single-button click-flip, don't overlap enough to share one behavior module).

## tooltip
- ADAPT (2026-07-24): `TooltipPrimitive.Arrow` ports as a static child `<span data-slot="tooltip-arrow">` carrying shadcn's Arrow classes (size-2.5 rotate-45 rounded-[2px] bg-foreground) positioned `top-full left-1/2` with `-translate-x-1/2 -translate-y-[calc(50%+2px)]` — our tooltip is ALWAYS JS-anchored above the trigger, so the diamond always straddles the bubble's bottom-center; Radix's side-tracking arrow slot collapses to static CSS. (Originally dropped with a dangling "see ledger" pointer and no entry — the visual gap was user-reported against shadcn's docs side-by-side.)
- ADAPT: Radix runtime CSS vars (`--radix-*-transform-origin`) don't exist without Radix — replaced with static `origin-bottom` (the tooltip is positioned above and horizontally centered on the trigger via `translate(-50%, -100%)`, so its anchor point is its own bottom-center edge).
- ADAPT: `tooltip.js` sets `content.style.inset = "auto"` before setting `left`/`top`, same rationale as dropdown's ledger ADAPT — the UA popover default `inset: 0` otherwise leaves `right`/`bottom` active alongside the hand-set `left`/`top`.
- WIN: Radix Portal/Content replaced by the native popover API — `popover="manual"` on `TooltipContent` puts it in the top layer without the light-dismiss/Esc behavior `popover="auto"` would add (which would race hover-driven show/hide and dismiss on an unrelated outside click while the pointer is still over the trigger).
- NOTE (superseded stopgap): positioning now runs through `gsxui.js`'s shared `position()` engine, centered above the trigger with a 6px offset — a top-edge tooltip flips below and stamps `data-side="bottom"` (authored `"top"` restored on close); shift/clamp and scroll/resize reposition come with it. Deltas from Radix's Floating-UI placement are in `ui/gsxui.js`'s positioning header.
- GAP: `TooltipProvider` (shared `delayDuration`/skip-delay-group machinery across multiple tooltips) is not ported — `tooltip.js` hard-codes a 300ms open delay per trigger, no cross-tooltip grouping. `TooltipPrimitive.Arrow` (the small pointing triangle) is also not ported — no `Arrow` part or class exists in `tooltip.gsx`.
- MECHANISM: `pointerover`/`pointerout`/`focusin`/`focusout` are used (not `mouseover`/`mouseout`/`focus`/`blur`) specifically because they bubble — dialog/dropdown's non-bubbling events (`toggle`) need `{ capture: true }`, but these delegate the ordinary way via `on()`'s bubble-phase default. `showPopover()`/`hidePopover()` are called directly rather than `togglePopover()` since show and hide are driven by two independent event pairs (pointer vs. focus), not one toggling control.
- A11Y: `TooltipContent` server-renders `role="tooltip"`; no `aria-describedby` is wired from trigger to content (Radix's Tooltip does this internally) — narrow GAP, not ledgered separately since the task brief scoped a11y to `role="tooltip"` only.
- ADAPT (verified in-browser): exit animations are inert — the native popover is display:none before data-state="closed" is stamped, so data-[state=closed]:animate-out never runs; closing snaps. Accepted for v1; an animated-close strategy (beforetoggle/allow-discrete or dialog-style cancelable request) is in the README backlog.

## popover
- WIN: this is `dropdown-menu.gsx`/`dropdown-menu.js`'s own popover-API mechanism (native top layer replaces Portal, `popover="auto"` gives free light dismiss and Esc, `closest("[data-gsxui-popover]")` proximity wiring replaces Radix client context) with the menu semantics stripped: no `role="menu"`, no `role="menuitem"` items, no arrow-key roving focus, no click-on-item close. `PopoverContent` holds arbitrary content (a form, free text — shadcn's own demo is a dimensions form), not a list of selectable items, so none of `dropdown-menu.js`'s item-focused machinery has anything to attach to.
- ADAPT: alignment is centered, not left-aligned — Radix's own `Popover` default is `side="bottom" align="center"`, unlike `DropdownMenuContent`'s `align="start"`. `popover.js`'s positioning calc is `r.left + r.width / 2 - content.offsetWidth / 2` (trigger's horizontal midpoint minus half the content's own width) instead of dropdown-menu.js's bare `r.left`; `origin-top` (not dropdown's `origin-top-left`) replaces shadcn's Radix runtime transform-origin var (`--radix-popover-content-transform-origin`) for the same reason — the enter/exit scale always originates from top-center under a centered-below anchor.
- NOTE (superseded stopgap): placement now runs through `gsxui.js`'s shared `position()` engine — a reduced Radix-popper parity layer (main-axis flip with `data-side` tracking the placed side and the authored value restored on close, cross-axis shift, hard viewport clamp, reposition on window scroll/resize while open) rather than the earlier one-shot clamp-only anchor. Still not a full Floating-UI port; the deltas are documented in `ui/gsxui.js`'s positioning header. `data-side="bottom"` remains the server-rendered authored preference.
- GAP: `PopoverAnchor` (a separate positioning-reference part, decoupled from the visible trigger) and `PopoverHeader`/`PopoverTitle`/`PopoverDescription` (structural sub-parts `registry/new-york-v4/ui/popover.tsx` has grown at its current HEAD) are not ported — out of scope per the task brief's own parts list (`Popover`/`PopoverTrigger`/`PopoverContent` only), the same source-revision scoping call as `## alert-dialog`'s own NOTE. A caller wanting a header/title/description inside `PopoverContent` composes plain `<div>`/`<h4>`/`<p>` directly, exactly as the `site/examples/popover/basic.gsx` demo does.
- MECHANISM (trigger click-close guard): identical to dropdown-menu.js's own — `popover="auto"` light-dismisses on the trigger's own outside `pointerdown` before the subsequent `click` fires, so `popover.js` records `trigger.dataset.gsxuiWasOpen` on `pointerdown` and the `click` handler reads/clears it, converging on the popover's actual current state rather than assuming it closed (see `## dropdown-menu`'s own MECHANISM entry for the full rationale).
- A11Y: `aria-expanded="false"` is server-rendered on `PopoverTrigger`, synced by `popover.js` on the `toggle` event (capture-delegated, non-bubbling) — same pattern as dropdown's own, minus `aria-haspopup="menu"` (a popover isn't a menu, so `aria-haspopup` is not stamped at all).
- ADAPT (verified in-browser, same as dropdown/tooltip): exit animations are inert — the native popover is `display:none` before `data-state="closed"` is stamped, so `data-[state=closed]:animate-out` never runs; closing snaps. Accepted for v1, same ledgered post-v1 backlog item as dropdown/tooltip.
- Registry: `popover.gsx` imports nothing from `ui/icon` and calls no other `ui.*` component — `registry.Deps("popover")` is empty (the site example composes `ui.Button`/`ui.Label`/`ui.Input`, which `internal/registry` never scans — same shape as `## toggle`'s own deps entry). `HasJS("popover")` is `true` (`ui/popover.js`).

## hover-card
- WIN: this is `tooltip.gsx`/`tooltip.js`'s own popover-API mechanism (`popover="manual"` for a top-layer element with no light dismiss, so hover/focus-driven show/hide never races an outside-click dismissal) with the arrow dropped — hover-card has none, unlike tooltip's diamond `<span>` — and anchored BELOW the trigger instead of above: Radix's own `HoverCard` default side is `bottom`, `Tooltip`'s is `top`. The `top` calc is flipped (`r.bottom + 4` — Radix's own `sideOffset` default for both `popover.tsx` and `hover-card.tsx` is 4 — replacing tooltip's `r.top - 6 - content.offsetHeight`, whose extra 6px cleared room for the arrow this component doesn't have); the `left` calc (already centered in tooltip.js) is reused unchanged.
- MECHANISM (`HoverCardTrigger` is a `<span>`, not a `<button>`): shadcn's own `hover-card-demo.tsx` asChild-wraps a link-styled `<Button variant="link">`, and Radix's `HoverCardTrigger` itself typically renders as an `<a>` — a hover card almost always previews a link's target. A `<span>` imposes none of `DialogTrigger`/`TooltipTrigger`'s button-in-button trap (`## dialog` FINDING): `<button>` is legal phrasing content inside a plain `<span>` (a `<span>` isn't itself interactive content, unlike `<button>`), so `site/examples/hovercard/basic.gsx` composes `<ui.Button variant="link">` as `HoverCardTrigger`'s real child directly — no data-attribute idiom needed on the child at all, since `HoverCardTrigger`'s own root already carries `data-gsxui-hovercard-trigger`. `asChild` itself is still not ported (no dynamic tag) — this is the same narrow gap as button's/breadcrumb's own `asChild` entries, just resolved by direct composition instead of the data-attribute idiom (`## dialog` MECHANISM) since no wrapper/trap exists here to route around.
- ADAPT: Radix HoverCard's own `openDelay`/`closeDelay` (700ms/300ms) replace tooltip.js's flat 300ms-open/immediate-close. Because `HoverCardContent` can hold real interactive content (shadcn's own demo: an avatar plus a bio, and in general a link or button), a `closeDelay` only does its job if hovering onto the content itself also cancels a pending close — `hover-card.js` adds listeners tooltip.js has no equivalent of on `[data-gsxui-hovercard-content]`, canceling/rescheduling the same trigger-keyed timer the trigger's own listeners manage. Opening (`focusin`) stays immediate on both trigger and content, no delay — Radix's `openDelay` is documented as hover-only. See the MECHANISM entry below for the closing (leave) side, which is NOT immediate for either input modality.
- MECHANISM (unified hover/focus close-grace model, 2026-07-24 fix — a task reviewer caught this against the original port, which routed keyboard `focusout` straight to an immediate `hide()`): Radix treats hover and keyboard focus as one "is the user still interacting with this trigger-or-content pair" model on the way OUT, not two independently-timed controls — leaving the trigger by *either* modality (`pointerout` or `focusout`) schedules the same `closeDelay`-gated `hide()` (`scheduleHide`, not a bare `hide()`), and entering the content by *either* modality (`pointerover` or `focusin`) cancels that pending close, symmetric with the trigger's own pair. Without the keyboard leg of this, a Tab press moving focus off the trigger and onto a focusable child of `HoverCardContent` (a link, per the design brief's own "children usually carry the real link" framing) raced the popover being `display:none`'d by `hide()` out from under the very element the user just tabbed onto. `hover-card.js`'s content `pointerout` handler also gained a `relatedTarget` guard — `if (e.relatedTarget instanceof Element && content.contains(e.relatedTarget)) return;`, the same one `dropdown-menu.js`'s own content `pointerout` handler already carries — so a pointer move between two children still inside the content doesn't needlessly churn a schedule/clear pair; leaving the content for anywhere outside both the trigger and the content (the true tab-out-entirely / pointer-truly-left case) has nothing left to cancel the just-scheduled close, so `hide()` fires after `CLOSE_DELAY` exactly as intended.
- ADAPT: `origin-top` (not tooltip's `origin-bottom`) replaces shadcn's Radix runtime transform-origin var (`--radix-hover-card-content-transform-origin`) — the content is centered BELOW the trigger (Radix's own `align="center"` default for both `Popover` and `HoverCard`), so its scale/fade animation originates from top-center, the same substitution as `## popover`'s own `origin-top` entry (not `origin-top-left`, which was dropdown's own align=start case).
- WIN: `popover="manual"` on `HoverCardContent` — same load-bearing reason as `TooltipContent`'s own WIN entry: `"auto"` popovers light-dismiss on outside pointerdown, which would race `hover-card.js`'s own pointerout/focusout hide logic.
- NOTE: no `role` is stamped on `HoverCardContent` (unlike `TooltipContent`'s `role="tooltip"`) — Radix's own `HoverCardContent` sets no ARIA role either; a hover card holds real content (Radix's own docs call it a "preview card"), not a tooltip announcement, so `role="tooltip"` would misrepresent it to assistive tech.
- NOTE (superseded stopgap): placement now runs through `gsxui.js`'s shared `position()` engine (see `## popover`'s own NOTE): `data-side` is stamped with the PLACED side — `"top"` when a bottom-edge card flips — and restored to the authored `"bottom"` on close; the content shift-clamps against the viewport and repositions on scroll/resize while open.
- ADAPT (verified in-browser, same as dropdown/tooltip/popover): exit animations are inert — the native popover is `display:none` before `data-state="closed"` is stamped, so `data-[state=closed]:animate-out` never runs; closing snaps. Accepted for v1, same ledgered post-v1 backlog item.
- NOTE (data attribute naming): `data-gsxui-hovercard`/`-trigger`/`-content` drop the hyphen the `hover-card` component basename and its `.js`/`.gsx` filenames both carry — `HasJS` derives strictly from `<basename>.js` (so the behavior file is `ui/hover-card.js`, hyphen intact), but the in-DOM attribute follows the same no-hyphen-in-the-selector-prefix convention as every other multi-word interactive component's own hook (e.g. the upcoming context-menu task's `data-gsxui-contextmenu-trigger`, not `-context-menu-trigger`) — a JS `dataset` property name can't contain a hyphen without becoming camelCase (`dataset.gsxuiHoverCard`), so the attribute itself is written without one instead.
- Registry: `hover-card.gsx` imports nothing from `ui/icon` and calls no other `ui.*` component — `registry.Deps("hover-card")` is empty (the site example composes `ui.Avatar`/`ui.Button`, which `internal/registry` never scans — same shape as `## popover`'s own deps entry). `HasJS("hover-card")` is `true` (`ui/hover-card.js`).

## context-menu
- WIN: this is `dropdown-menu.gsx`/`dropdown-menu.js`'s own mechanism, reused verbatim for menu semantics (`popover="auto"` gives the top layer/light-dismiss/free-Esc win, `role="menu"`/`role="menuitem"`, arrow-key roving focus, close-on-select, `closest("[data-gsxui-contextmenu]")` proximity wiring) with one structural swap: `ContextMenuTrigger` is an AREA (a plain `<div>`, shadcn's own demo renders a dashed-border drop-zone), not a `<button>` — a context menu opens on a right-click anywhere inside an arbitrary region, not a left-click on a single control.
- MECHANISM (open on `contextmenu`, not `click`): `context-menu.js` listens for the `contextmenu` event (which bubbles, unlike `toggle` — no `{ capture: true }` needed for this one listener) delegated to `[data-gsxui-contextmenu-trigger]` and calls `preventDefault()` to suppress the native browser context menu, in place of dropdown-menu.js's `click` listener on the trigger BUTTON.
- ADAPT (cursor positioning, not trigger-rect anchoring): dropdown-menu.js/popover.js/hover-card.js all anchor to a single element's `getBoundingClientRect()` (the trigger); a context-menu trigger is an AREA, not a point, so there is no one rect to anchor to. `context-menu.js` instead positions at the cursor — `event.clientX`/`event.clientY` off the `contextmenu` event itself — the same numeric-position-after-`showPopover()`-never-`style.transform` rule as every sibling (the enter animation's keyframes animate `transform`, so a positioning translate would be overridden for the animation's duration and the popover would enter at the untranslated spot and snap).
- ADAPT (viewport-edge clamping — the one deviation from the dropdown/tooltip/popover/hover-card family's own documented no-clamp NOTE): those four siblings anchor to a FIXED side of a known trigger element and accept imprecision near viewport edges as a stopgap until CSS anchor positioning (`anchor()`/`position-anchor`) is Baseline — their own NOTE entries say so explicitly. A context menu has no fixed anchor at all: it opens wherever the cursor was, which on an ordinary (not just an edge-case) right-click can be arbitrarily close to the viewport's own right or bottom edge — an unclamped menu would routinely render partially or fully offscreen, not rarely. `context-menu.js` now routes this through `gsxui.js`'s shared `position()` engine with a static pointer-anchored rect and `flip: false` — the same shift-clamp semantics it pioneered (documentElement client metrics, not `window.inner*`; read AFTER `showPopover()` — a hidden popover has no layout box), floored at `0`, plus the engine's reposition-on-scroll/resize (the viewport-fixed anchor re-clamps in place rather than tracking page content — Radix's own virtual-anchor behaviour). This is a genuine, deliberate divergence from the sibling precedent, not an omission — ledgered here per the task brief's explicit instruction to comment and ledger the deviation.
- MECHANISM (no trigger-click-close guard, unlike dropdown/popover's own): those two need the `pointerdown`/`click` `wasOpen` flag (`## dropdown-menu`'s own MECHANISM entry) because a left-click on the trigger BUTTON is itself an *outside* pointerdown relative to the content, racing `popover="auto"`'s own light dismiss before the `click` handler runs. `context-menu.js` has no equivalent: a right-click's `pointerdown` ALSO counts as an outside pointerdown and already light-dismisses an open menu before the `contextmenu` event fires, so by the time the single `contextmenu` handler runs the popover has normally already closed on its own — no separate `click` listener, no flag, nothing to converge. The handler's own `if (content.matches(":popover-open")) content.hidePopover();` before re-showing is purely defensive, for a `contextmenu` event dispatched without a preceding `pointerdown` (e.g. the keyboard Menu key) — this is also what makes a second right-click inside the trigger area reposition the menu rather than merely toggling it closed: the first right-click's own `pointerdown` already closed the open popover before the second `contextmenu` fires, so the handler always falls through to the show-and-position path at the new cursor coordinates.
- ADAPT: NO `data-side` is ever stamped on `ContextMenuContent`, unlike `DropdownMenuContent`/`PopoverContent`/`HoverCardContent`'s own static stamps — those three always open toward one fixed side of their trigger (dropdown/popover below, hover-card below), so a static `data-side="bottom"` is accurate for every render. A context menu's effective side varies with both the cursor position and the clamping above; there is no single value that would be accurate, so none is stamped at all, and the class string's `data-[side=*]:slide-in-from-*` selectors are permanently dead weight — more so than dropdown's own (whose `data-[side=bottom]` selector IS live, only the other three are dead) — kept for future-proofing per dropdown's own precedent (`## dropdown-menu`'s own NOTE).
- ADAPT: `origin-top-left` replaces shadcn's Radix runtime transform-origin var (`--radix-context-menu-content-transform-origin`), the same substitution shape as dropdown's own — but here it is a majority-case approximation, not an always-accurate one: Radix computes the real origin dynamically from the actual collision-resolved placement, dropdown's static choice is exact (always-below-left-aligned), while context-menu's is exact only for the common case (menu opens below-right of the cursor, unclamped) and visually approximate once viewport-edge clamping (the ADAPT above) has shifted the menu away from the cursor — accepted for v1, no per-render origin computation implemented.
- `ContextMenuGroup`, `ContextMenuCheckboxItem`, `ContextMenuRadioGroup`/`ContextMenuRadioItem`, and `ContextMenuSub`/`ContextMenuSubTrigger`/`ContextMenuSubContent` ship (Tier 4 Batch B Task 2). Source: `docs/superpowers/plans/2026-07-25-tier4-source-map-menus.md` `## shared-items`. `ContextMenuPortal` remains unported — no gsx equivalent (native popover top layer replaces Portal outright, same as every other popover-backed component in this codebase).
- MECHANISM (shared-items parity with `## dropdown-menu`): per the source map's own diff verdict, `Group`, `CheckboxItem`, `RadioGroup`, `RadioItem`, `Sub`, and `SubContent` are byte-identical between `dropdown-menu.tsx` and `context-menu.tsx`, modulo the component-name/CSS-var-name prefix — so `ContextMenuGroup`/`ContextMenuCheckboxItem`/`ContextMenuRadioGroup`/`ContextMenuRadioItem`/`ContextMenuSub`/`ContextMenuSubContent` port mechanically from their already-shipped `DropdownMenu*` counterparts: same nova-metrics ADAPT (`gap-1.5 rounded-md`, matching the item rows already shipped), same right-side check/dot indicator (`right-2`, `size-4`, following `ui/select.gsx`'s `SelectItem` precedent, `pr-8 pl-1.5` on the item row), same server-rendered `checked bool` → `aria-checked`/`data-state` MECHANISM (`## dropdown-menu`'s own doc comment, not re-derived here), same checkbox-does-not-close/radio-does-close ADAPT, same DOM-nested-not-portalled submenu ADAPT (`## dropdown-menu`'s own measured Chrome table applies verbatim — both components sit on the identical native-popover substrate), and the same root-not-nearest-content `hidePopover()` fix for "selecting an item inside a submenu closes the whole menu" (`contentOf(item)` walks to `[data-gsxui-contextmenu]`, never `item.closest(CONTENT_SELECTOR)`). The DOM hooks themselves are NOT shared with dropdown's own — `data-gsxui-contextmenu-checkbox-item`/`-radio-item`/`-radio-group`/`-sub`/`-sub-trigger`/`-sub-content` here vs. `data-gsxui-dropdown-*` there, each namespaced to its own component; see `## dropdown-menu`'s own MECHANISM entry (fix round 1) for why a shared `data-gsxui-menu-*` prefix across the two `.js` modules was tried first and had to be reverted.
- ADAPT (`ContextMenuSubTrigger` — the one real shared-items delta, source map ## shared-items §2): unlike the six parts above, `SubTrigger` is genuinely NOT byte-identical between the two shadcn sources — dropdown-menu's class carries `gap-2` (context-menu's lacks it) and dropdown-menu's trailing `ChevronRightIcon` carries an explicit `size-4` (context-menu's does not). nova's own `style-nova.css` harmonizes the gap to `gap-1.5` on BOTH `.cn-dropdown-menu-sub-trigger` and `.cn-context-menu-sub-trigger` (nova wins on visual disagreement, the adjudicated house rule), so `ContextMenuSubTrigger`'s class is `gap-1.5`, identical to `DropdownMenuSubTrigger`'s own pinned class. The missing icon `size-4` is preserved as a no-op divergence instead of copied from dropdown's version: the class's own `[&_svg:not([class*='size-'])]:size-4` descendant selector stamps `size-4` onto the `ChevronRightIcon` either way (verified: `icon.ChevronRight`'s own `svgIcon` wrapper defaults to `class="size-4"` regardless, so the caller-supplied class merges to `"size-4 ml-auto"` via tailwind-merge whether or not `size-4` is authored explicitly), so there is no visual difference to fix and no reason to deviate from context-menu's own upstream source here. NOTE: the two components' pinned render tests are therefore NOT byte-comparable strings on this one token — `DropdownMenuSubTrigger`'s pin merges to `class="ml-auto size-4"` (dropdown authors both tokens explicitly, in that order) while `ContextMenuSubTrigger`'s merges to `class="size-4 ml-auto"` (context-menu authors only `ml-auto`; tailwind-merge appends it after `svgIcon`'s own default `size-4`) — same rendered size, different literal class-attribute order, don't diff the two pins expecting equality.
- ADAPT: the `inset` prop on `ContextMenuItem`/`ContextMenuLabel`/`ContextMenuSubTrigger` is the same CSS-only `data-inset` attr axis as dropdown's (see `## dropdown-menu` for the full history including the dead escape-hatch rule) — each style's recipes carry `data-inset:pl-<N>` with per-style upstream values.
- NOTE (a genuine upstream difference, not a copy error): `ContextMenuLabel`'s class carries `text-foreground`; `DropdownMenuLabel`'s does not (`px-2 py-1.5 text-sm font-medium` only, verified against `registry/new-york-v4/ui/dropdown-menu.tsx` on disk). Both are ported verbatim from their own binding-to-disk source — shadcn's two menu components simply aren't kept in lockstep with each other upstream.
- MECHANISM: `ContextMenuTrigger` carries no `aria-haspopup`/`aria-expanded` of its own, unlike `DropdownMenuTrigger` — it is a passive AREA, not an interactive control (Radix's own `ContextMenuTrigger` renders a plain wrapper, not an ARIA-widget-shaped element either); there is no toggle-on-click affordance to describe to assistive tech the way a dropdown trigger button has. `context-menu.js`'s `toggle` handler correspondingly has no trigger to sync `aria-expanded` onto and no `gsxuiWasOpen` flag to clear — a straight subset of dropdown-menu.js's own toggle handler with the trigger-aria lines removed.
- Registry: `context-menu.gsx` now imports `ui/icon` (Tier 4 Batch B Task 2: `ContextMenuCheckboxItem`'s `Check`, `ContextMenuRadioItem`'s `Circle`, `ContextMenuSubTrigger`'s `ChevronRight`) — `registry.Deps("context-menu")` is `["icon"]`, same shape as `## dropdown-menu`'s own icon dependency. `HasJS("context-menu")` is `true` (`ui/context-menu.js`).

## menubar
- WIN (`MenubarTrigger` `role="menuitem"`, issue #47): Radix's own; a `menubar` must own `menuitem`s, and the button role failed `aria-required-children`.
- WIN (Tier 4 Batch B Task 3): this is `dropdown-menu.gsx`/`dropdown-menu.js`'s own popover-API mechanism, reused for every shared item type (`Item`, `CheckboxItem`, `RadioGroup`/`RadioItem`, `Sub`/`SubTrigger`/`SubContent`) exactly the way `## context-menu` already reused it — same DOM-nested-not-portalled submenu ADAPT, same server-rendered `checked bool` MECHANISM, same checkbox-does-not-close/radio-does-close split, same root-not-nearest-content `hidePopover()` fix for "selecting an item inside a submenu closes the whole menu" (`contentOf(item)` here walks to `[data-gsxui-menubar-menu]`, the per-menu pairing wrapper — NOT `[data-gsxui-menubar]`, the whole bar, and NOT `item.closest(CONTENT_SELECTOR)`, which would resolve to the nearest SUB-content from inside a submenu). Hooks are `data-gsxui-menubar-*` throughout, never a prefix shared with `dropdown-menu.js`'s own `data-gsxui-dropdown-*` or `context-menu.js`'s own `data-gsxui-contextmenu-*` — see `## dropdown-menu`'s own MECHANISM entry (fix round 1) for the incident this namespacing avoids repeating. Mechanically verified disjoint: a Node script imports every `ui/*.js` with `on()` shimmed to record every resolved `(type, capture, selector)` triple and asserts no triple is registered by more than one file — 116 registrations across 20 behavior modules, zero collisions (a deliberately-collided run against the same script, temporarily renaming a menubar selector to a dropdown one, was confirmed to fail loudly first, ruling out a false-negative checker).
- MECHANISM (`MenubarMenu` is the per-trigger root, `Menubar` is the bar): unlike `DropdownMenu`/`ContextMenu`, which each pair exactly one trigger with one content, a menubar holds N independent trigger/content pairs in one row. `MenubarMenu` (`data-gsxui-menubar-menu`, `class="contents"`) plays the SAME "root proximity scope" role `DropdownMenu`'s own root plays — `contentOf(trigger)` resolves via `closest("[data-gsxui-menubar-menu]")`, never the outer bar. `Menubar` itself (`data-gsxui-menubar`, `role="menubar"`) is a SEPARATE, wider scope: the roving-tabindex/open-follows-hover coordination surface across every `MenubarMenu`'s own trigger.
- MECHANISM (a. roving tabindex across triggers, `derived-not-read` — source map `## menubar` §2, no `@radix-ui/react-menubar` dist exists in the reference checkout to trace): follows `ui/toggle-group.js`'s own model exactly, restated rather than imported (no shared JS module — `registry.Deps` is derived by `go/parser` over the generated `.x.go`, so a JS-only shared module would be invisible to vendoring). `MenubarTrigger` server-renders NO `tabindex` attribute at all (graceful no-JS fallback: every trigger is its own tab stop until JS runs); a one-time init scan collapses each bar to exactly one `tabIndex=0` trigger (the first one, `toggle-group.js`'s own "pressed-or-first" priority collapses to just "first" here, since a trigger has no ARIA-pressed-shaped state to prefer), maintained by every arrow-key move and click afterward.
- MECHANISM (b. open-follows-hover, `derived-not-read` — source map `## menubar` §3, same source-absence caveat): while no menu in the bar is open, hovering a trigger does nothing — a menubar requires an explicit open (click/Enter/Space/ArrowDown) of the FIRST menu, unlike a plain dropdown/hover-card. Once any one menu in the bar is open, hovering a SIBLING trigger switches to its menu with no click (`isAnyOpen(bar)` gates this). `openMenu(trigger)` always closes any OTHER open content in the same bar before showing its own — sibling menus are never DOM-nested in one another (only a menu and its own submenus are, spec §1's nesting constraint applies there alone), so switching is a close-then-open, not a reparent.
- FIX ROUND 1 (arrow-switch-between-open-menus was dead code, corrected — not deleted): an earlier version wired "`ArrowLeft`/`ArrowRight` switch which menu is open" onto the TRIGGER's own `keydown` handler, gated on `isAnyOpen(bar)`. That branch was unreachable on the normal path: opening a menu moves focus onto its first ITEM (the `toggle` handler), so the very next arrow keydown targets that item, not the trigger — `closest("[data-gsxui-menubar-trigger]")` never matches an item, since the trigger is a sibling of the content, not an ancestor. Real fix: `ArrowLeft`/`ArrowRight` are now handled in the CONTENT-level `keydown` handler (`CONTENT_SELECTOR`, where keydowns while browsing an open menu's items actually land), gated on `!content.matches("[data-gsxui-menubar-sub-content]")` so a submenu's own `ArrowRight`-opens-a-further-submenu and `ArrowLeft`-closes-this-submenu meanings are unchanged — both resolve the owning trigger via `content.closest("[data-gsxui-menubar-menu]")`, then call a new shared `switchBarMenu(trigger, dir)` helper (steps to the adjacent ENABLED trigger, `setActiveTrigger`, `openMenu`). The trigger-level handler's own `ArrowLeft`/`ArrowRight` branch is KEPT, not deleted — it is still reachable for a menu with zero items (focus never leaves the trigger) and for a trigger refocused via Shift+Tab — but is now correctly understood as the secondary path, not the primary one; its own code comment was corrected to say so.
- RULING (`MenubarContent`'s missing `data-[state=closed]:animate-out`, source map `## menubar` §1 flag): new-york-v4's own `MenubarContent` class omits this one token from the otherwise-standard six-token `animate-in/out/fade/zoom` set every sibling Content/SubContent in this whole menu family carries, including menubar's own `MenubarSubContent` — corroborated as deliberate rather than a transcription slip, since nova's independently-authored `.cn-menubar-content` has the identical omission. This port's own established ADAPT (`## animations`, `popover.gsx`) already replaces that ENTIRE six-token tw-animate-css family, on every popover-based Content/SubContent in this codebase without exception, with one discrete-transition CSS block keyed off Tailwind's `open:`/`starting:open:` variants — a mechanism with no standalone "closed-state token" to selectively omit in the first place (the same `open:opacity-100`/base-`opacity-0` pair drives both directions). Ruling: `MenubarContent` gets the identical discrete-transition block every sibling Content/SubContent gets, same as `MenubarSubContent` — new-york-v4's own omission is recorded in `ui/menubar.gsx`'s own file header per the task's instruction to port what the source says, but has zero representation in this port's actual markup, since the token it omits was already replaced site-wide before this component existed.
- ADAPT (`MenubarSubTrigger` — two menubar-only spelling deltas, both flagged by the source map, both ruled on rather than silently ported or silently fixed): (1) `outline-hidden`, NOT new-york-v4's own `outline-none` — menubar.tsx's one-off spelling among the whole menu family (every other `Item`/`SubTrigger` class in this codebase, across all three menu components, already uses `outline-hidden`), and a real, if narrow, accessibility delta per the source map (`outline-none` removes the focus ring in forced-colors/high-contrast modes too; `outline-hidden` is Tailwind v4's own "hidden but still present for forced-colors" idiom) — ruled to follow this port's own existing house-wide convention over reproducing what reads as menubar.tsx's own copy-paste drift. (2) the trailing chevron is ported as `size-4`, not new-york-v4's own literal `h-4 w-4` (a third distinct 16px-icon spelling among the three menu families, alongside dropdown's `size-4` and context-menu's bare/unstyled one) — same no-op-divergence call already ledgered for `## context-menu`'s own `SubTrigger` icon, since the class's own `[&_svg:not([class*='size-'])]:size-4` descendant selector stamps `size-4` onto the icon either way.
- ADAPT (nova erases new-york-v4's own `rounded-xs` menubar delta on Item/CheckboxItem/RadioItem): new-york-v4's `MenubarCheckboxItem`/`MenubarRadioItem` carry `rounded-xs`, genuinely different from dropdown/context-menu's own `rounded-sm`. nova's own `style-nova.css` erases it: `.cn-menubar-checkbox-item`/`.cn-menubar-radio-item` land on the same `rounded-md` every item-shaped part in this whole menu family uses — the result is that `MenubarItem`/`MenubarCheckboxItem`/`MenubarRadioItem` end up BYTE-IDENTICAL, modulo the `data-slot`/`data-gsxui-*` prefix, to their already-shipped `DropdownMenuItem`/`CheckboxItem`/`RadioItem` pinned classes (see `ui/menubar_test.go`'s own pinned tests). `MenubarTrigger` is a separate exception that does NOT get bumped to `rounded-md` — nova's own `.cn-menubar-trigger` literally keeps `rounded-sm`, a genuine per-part nova value, not an oversight.
- FIX ROUND 1, CORRECTION (indicator side — an earlier version of this entry falsely implied menubar's CheckboxItem/RadioItem indicator geometry AGREES with nova; it does not): nova's own `.cn-menubar-checkbox-item`/`.cn-menubar-radio-item` are `py-1 pr-1.5 pl-7` (source map `## menubar` nova block), and `.cn-menubar-checkbox-item-indicator`/`-radio-item-indicator` are `left-1.5 size-4` — nova deliberately keeps MENUBAR's own indicator on the LEFT, unlike its own dropdown/context-menu rules (both `right-2`). This port does NOT follow nova here: `MenubarCheckboxItem`/`MenubarRadioItem` keep the RIGHT-edge geometry (`right-2`, `size-4`, `pr-8 pl-1.5` rows) — matching `DropdownMenuCheckboxItem`/`ContextMenuCheckboxItem` and `ui/select.gsx`'s `SelectItem` — a deliberate ADAPT for cross-menu-family visual consistency (this task's own brief called for it explicitly), overriding nova's own menubar-specific value rather than agreeing with it. The BYTE-IDENTICAL claim above is about the resulting CODE only (menubar's ported class matches dropdown's own), not about nova endorsing that geometry for menubar specifically.
- FIX ROUND 1, CORRECTION (`MenubarSubTrigger` is NOT in the byte-identical set — an earlier version of this entry wrongly included it): `MenubarSubTrigger` lacks `[&_svg]:pointer-events-none`, `[&_svg]:shrink-0`, and `[&_svg:not([class*='text-'])]:text-muted-foreground`, all present on `DropdownMenuSubTrigger`'s/`ContextMenuSubTrigger`'s own class — its chevron therefore renders in the default foreground color, not muted like its two siblings'. Checked whether nova's own `.cn-menubar-sub-trigger` specifies the muted-chevron triple: it does not — and neither does `.cn-dropdown-menu-sub-trigger`/`.cn-context-menu-sub-trigger` (re-verified against the source map's own nova blocks for all three), so nova is not the source of dropdown/context-menu's own three tokens either; those come from `dropdown-menu.tsx`/`context-menu.tsx`'s own new-york-v4 source, confirmed by re-reading the source map's own `## menubar` §1 quote of `menubar.tsx`'s `SubTrigger` class, which never carried them to begin with (menubar.tsx's own upstream omission, not a port-time slip). Nova being silent means the RULING is to keep the source-faithful omission (per this fix round's own instruction) rather than add the triple to match dropdown/context-menu — ported as new-york-v4's menubar.tsx actually has it, ledgered here as a real, deliberate divergence from its two siblings.
- ADAPT (`MenubarTrigger`'s own metrics, NOT the item-shaped nova pass): `rounded-sm px-1.5 py-[2px]` (nova) over new-york-v4's own `rounded-sm px-2 py-1`. `data-[state=open]:bg-accent`/`focus:bg-accent` are KEPT verbatim, NOT swapped for nova's own `hover:bg-muted`/`aria-expanded:bg-muted` rewrite — that pairing is a real interaction-model change (hover-driven, ARIA-attribute-keyed), out of a metric-tokens-only retarget's scope, and the standing house exception explicitly keeps `data-[state=…]:` selectors everywhere in this codebase.
- ADAPT (`Menubar` root metrics, a narrower ruling than `## navigation-menu`'s own bg-background drop — different task, cited for contrast, not as authority here): nova's `h-8 gap-0.5 rounded-lg p-[3px]` replace new-york-v4's own `h-9 gap-1 rounded-md p-1`; `border` is kept (house exception, not nova's `ring-1`). `shadow-xs` is DROPPED — nova's own `.cn-menubar` rule omits it entirely, the same SHADOW-PRESENCE category as the dozen-plus other components already retargeted to drop a shadow nova's own CSS doesn't carry (`## nova density`). `bg-background` is KEPT, even though nova's own `.cn-menubar` rule doesn't restate it either — ruled differently from `## navigation-menu`'s own `NavigationMenuTrigger`, which explicitly drops `bg-background` per that task's own independent finding ("a real, not just metric, style choice... don't silently reintroduce bg-background"): this task has no equivalent explicit finding for `Menubar`'s own root, and the master `## nova density` DECISION states colors are "explicitly out of scope and untouched" for a metric-tokens-only retarget — the conservative, defensible reading is to keep the color and treat nova's own omission as inconclusive rather than assume it's the same deliberate drop navigation-menu-trigger was independently ruled to be.
- MECHANISM (`MenubarContent`'s `overflow-hidden`, not dropdown/context-menu's own `overflow-x-hidden overflow-y-auto`): new-york-v4's own `MenubarContent` class carries no `max-h`/`overflow-y-auto` at all — it is not a scrollable clipped container, unlike `DropdownMenuContent`/`ContextMenuContent`. Per the source map's own `## shared-items` §5 note, this means the nested-submenu-clipped-by-a-scrolling-ancestor risk flagged there for dropdown/context-menu's own `SubContent` never arises for `MenubarSubContent` at all — recorded here as confirmation, not a new finding. `data-side="bottom"` is the server-rendered authored preference; menubar.js places through `gsxui.js`'s shared `position()` engine (see `## dropdown-menu`'s own NOTE), which stamps the placed side and restores the authored one on close.
- NOTE (min-width deltas, three different outcomes across three components — don't assume they're all the same swap): `MenubarContent`'s `min-w-36` is a GENUINE nova delta from new-york-v4's own `min-w-[12rem]` (12rem → 9rem, a real narrowing). `MenubarSubContent`'s `min-w-[8rem]` has NO delta — nova's own `min-w-32` for `.cn-menubar-sub-content` is exactly 8rem, the same value new-york-v4 already carries, so the original bracket spelling is kept rather than switching to nova's own token spelling for a value that didn't change. Contrast `## dropdown-menu`'s own `DropdownMenuSubContent`, whose nova value (`min-w-[96px]`, 6rem) DOES genuinely narrow from new-york-v4's shared `min-w-[8rem]` — three parts, three different outcomes, verified individually rather than assumed to pattern-match.
- ADAPT (`MenubarShortcut` keeps `ml-auto`, undisclosed until this fix round): nova's own `.cn-menubar-shortcut` is `text-muted-foreground group-focus/menubar-item:text-accent-foreground text-xs tracking-widest` — no `ml-auto` token, unlike `MenubarShortcut`'s ported class (`ml-auto text-xs tracking-widest text-muted-foreground`), which keeps it. `ml-auto` is not a metric token (it's the mechanism that pushes the shortcut to the row's right edge, not a size/spacing scale value), so it was never in scope for the metric-tokens-only nova retarget in the first place, and dropping it would break every Shortcut's own layout — every dropdown/context-menu `Shortcut` in this codebase keeps it too. nova's own `group-focus/menubar-item:text-accent-foreground` addition (a focus-driven color swap keyed off a `group/menubar-item` marker class) is also NOT ported — no such marker class exists anywhere on `MenubarItem`/`MenubarCheckboxItem`/etc. for it to key off, the same scope call every other Shortcut in this menu family already makes.
- FIX ROUND 1 (disabled triggers, roving tabindex/arrow-walk): `menubar.js`'s `normalize()` and trigger-level arrow-key walk originally used the FULL trigger list, unlike `ui/toggle-group.js`'s own precedent (`items.filter(i => !i.disabled)`) — a bar whose FIRST trigger was `disabled` got handed `tabIndex=0` on an unfocusable button, leaving the entire bar keyboard-unreachable; arrows could also land focus on a disabled trigger mid-bar. Fixed with a new `enabledTriggersOf(bar)` helper, used by `normalize()`, the trigger-level arrow walk, and the new `switchBarMenu` helper (both call sites above) — `setActiveTrigger` itself still iterates the FULL list (a disabled trigger still needs its own `tabindex="-1"` set explicitly). `TestMenubarTriggerDisabledRendersNativeAttr` (`ui/menubar_test.go`) covers the render contract this JS-side fix depends on (a real `<button disabled>`), the same "test what Go can test, at the render-contract layer" shape as `TestToggleGroupDisabledCascade`.
- MECHANISM (modifier-key bail, fix round 1): the trigger-level `keydown` handler now bails on any held modifier (`metaKey`/`ctrlKey`/`altKey`/`shiftKey`) before acting on `ArrowLeft`/`ArrowRight`, ported verbatim from `ui/toggle-group.js`'s own guard — without it, Cmd+ArrowRight (a browser/OS shortcut on a focused trigger) was being `preventDefault()`-ed and treated as a roving-tabindex move.
- Registry: `menubar.gsx` imports `ui/icon` (`MenubarCheckboxItem`'s `Check`, `MenubarRadioItem`'s `Circle`, `MenubarSubTrigger`'s `ChevronRight`) — `registry.Deps("menubar")` is `["icon"]`, same shape as `## dropdown-menu`'s/`## context-menu`'s own icon dependency. `HasJS("menubar")` is `true` (`ui/menubar.js`).

## navigation-menu
- SCOPE (Tier 4 Batch B Task 4, independent of Tasks 1–3): a hover mega-menu, not a menu of items — none of the `role="menu"`/`role="menuitem"` roving-focus machinery `## dropdown-menu`/`## context-menu`/`## menubar` share applies here. Modeled on `ui/hover-card.js`'s own hover/focus-open + grace-period-close precedent instead (the task brief's own explicit pointer) — every popover in this file is `popover="manual"` (top layer, no light dismiss/Esc; hover and focus alone drive open/close), not `dropdown-menu.js`'s own click+toggle-event model.
- GAP (shared-viewport mode not shipped, FIX ROUND 1 — supersedes an earlier version of this ledger entry that described a v1 architecture, reverted): shadcn's own `NavigationMenu` takes a `viewport` prop, defaulting true, which portals every `NavigationMenuContent` into one shared `NavigationMenuViewport` panel. This port ships ONLY the `viewport={false}` configuration — new-york-v4's own OTHER first-class supported mode, with its own real class strings (source map `## navigation-menu` §1's own `group-data-[viewport=false]/navigation-menu:` block), not an invented fallback. `NavigationMenuContent`'s chrome block keeps that `group-data-[viewport=false]/navigation-menu:` GATING STRUCTURE verbatim (FIX ROUND 2 — an intermediate version of this port stripped the prefix and applied the tokens unconditionally, reasoning that a gate which can never toggle is dead weight; reverted, since `NavigationMenu` now stamps `data-viewport="false"` by default, keeping the ancestor state the selector depends on present). The TOKENS behind that prefix are NOT byte-identical to upstream, by design — `rounded-lg` not `rounded-md`, `p-1` not `p-2 pr-2.5`, no `duration-200`/`duration-300` at all (superseded by the discrete-transition block's own `duration-150`, see below), and `w-full`/`md:w-auto` dropped from the unconditional first block entirely (the CRITICAL mobile-overflow fix, see below) — each its own ledgered ADAPT (FIX ROUND 3, correcting an earlier "character-identical"/"byte-identical" overstatement here and in `ui/navigation-menu.gsx`'s own doc comments and `ui/navigation-menu_test.go`, which is what "verbatim" above actually describes: the gate, not the whole class string). `NavigationMenuViewport` is DROPPED entirely, not kept as a no-op — the `viewport={false}` path this port ships never renders it in upstream shadcn either (`{viewport && <NavigationMenuViewport />}`), so there was nothing left for it to do; shipping it anyway would have repeated the "hook nothing binds to" mistake `## dropdown-menu`'s own history already caught once in this batch.
- NOTE (FIX ROUND 3 — `data-viewport="false"` is a DEFAULT, not unconditional): like every server-authored attribute gsx codegen emits, the stamp is wrapped in the standard `if !attrs.Has("data-viewport")` hatch — a caller passing their own `data-viewport` attr to `NavigationMenu` overrides it same as any other attribute would. Since `NavigationMenuContent`'s entire chrome block is gated on `group-data-[viewport=false]/navigation-menu:`, a caller-supplied `data-viewport` with any value other than `"false"` silently strips Content's border/bg/shadow/rounded chrome — not guarded against.
  - WHY (v1 measured broken, not merely suboptimal): the first version of this component built the shared viewport as a SEPARATE, second `popover="manual"` panel, shown/positioned/sized in lockstep with the active `Content` at the identical rect — "coincident, not containing." Measured live on the built site (transitions disabled to remove the frozen-clock artifact): `Content` was open with its own 3 links rendered; `Viewport` was ALSO open with `childElementCount: 0`; both were in the top layer, `Viewport` shown second so it painted ABOVE `Content`; `Viewport` carried an opaque background, a 1px border, and a 10px radius; `document.elementFromPoint` sampled at four points spread across the panel returned `navigation-menu-viewport` at every one — not a single sample landed inside `Content`; a screenshot confirmed a blank rounded panel with no links visible. Two coincident top-layer popovers cannot work when the upper one paints an opaque surface: it is a lid over the content, not a frame around it. The mega-menu rendered as an empty white box and every link inside was unreachable.
  - Two reasons a v2 attempt at the shared-panel mode is not revisited within this task: (1) gsx has no portal, and reproducing Radix's Content-portals-into-Viewport model without one means moving a live popover between DOM parents at runtime (a real option — `appendChild` genuinely moves a node without losing its listeners — deliberately not attempted here, since it needs reparenting bookkeeping this shape avoids entirely). (2) the source map's own decisive finding (`## navigation-menu` §3, unaffected by this fix) is that the eight nova-family stylesheets never TWEEN the viewport's own width/height — only a scale transform on open/close.
  - GAP (FIX ROUND 2, CORRECTION — an earlier version of this entry claimed the shared viewport "buys essentially nothing" this port doesn't already have; that overstated the finding above and is wrong, corrected here): "no tween" is not "no visible difference." What viewport={false} genuinely gives up, named rather than waved away: **(1) panel position** — viewport mode centers the ONE panel under the whole nav (shadcn's own outer wrapper: `absolute top-full left-0 isolate z-50 flex justify-center`); this port left-aligns each panel to its OWN trigger instead, so a panel opened from a right-hand trigger sits under that trigger, not centered under the bar — the largest visual delta of the two modes, and a real GAP, not a wash. **(2) one clipping/stacking box** — upstream's single `overflow-hidden` `isolate z-50` container makes switching between two triggers a crossfade INSIDE one frame; this port's two independent per-trigger popovers are a close-then-open of two separate top-layer elements instead, a visibly different transition shape even with matching per-panel fade/scale timing. **(3) in-place size change** — upstream's shared box still visibly SNAPS from one size to another on switch (the source map's own point: a snap, not a tween, but a snap is still a visible size change happening to one persistent box); this port has no equivalent at all — switching triggers here means one box (sized to its own content) closes and a differently-sized box opens elsewhere, not one box changing size. **(4) a sane small-viewport width** — upstream's `Viewport` itself carries `w-full` (the width of the nav, not the panel's own content), giving predictable mobile-width panels; this port's `Content` has no width utility of its own at all after the mobile-overflow fix below, so panel width is always shrink-to-fit-content, which can read narrower or differently-behaved than upstream's own small-viewport story. None of these four are reproduced by this port; they are the real cost of shipping `viewport={false}`, not an equivalent-minus-a-tween.
- FIX ROUND 2, CRITICAL (mobile-width overflow, found and fixed): `NavigationMenuContent`'s first class block carried new-york-v4's own `w-full`/`md:w-auto` pair verbatim, while `ui/navigation-menu.js` sets `position:fixed` on `Content` at EVERY breakpoint (not just below md the way upstream's own normal-flow-until-md-then-absolute layout does). For a fixed element the containing block is the viewport itself, not the `NavigationMenuItem` `<li>` — so below md, `w-full` resolved to ~100vw anchored at the trigger's own left edge, overflowing the right edge and forcing horizontal page scroll (measured live: a fixed `w-full` probe resolved to viewport width). Fixed by dropping `w-full`/`md:w-auto` outright — `Content` is shrink-to-fit at every breakpoint now (the same sizing `md:w-auto` already gave it above md), not by computing an explicit width in JS. Covered by `TestNavigationMenuContentHasNoFixedWidthUtility` (`ui/navigation-menu_test.go`).
- MECHANISM (positioning): `ui/navigation-menu.js` positions each `Content` under ITS OWN trigger's `getBoundingClientRect()`, matching new-york-v4's own `viewport={false}` anchoring, which targets the trigger's own `NavigationMenuItem` (`class="relative"`), not a shared panel location — the same hand-rolled-fixed-position stopgap every sibling popover in this codebase uses (`## dropdown-menu`'s own NOTE); `position:fixed` overrides the authored `top-0`/`left-0`/`top-full` tokens regardless, since a popover promoted to the top layer is not positioned relative to its DOM ancestor even when authored `absolute`. FIX ROUND 2: the JS-side offset dropped from 6 to 0 — the class's own `mt-1.5` margin (a margin still offsets a fixed-positioned box's own top edge from its computed `top`) already supplied the 6px trigger-to-panel gap; stacking a `+6` JS offset on top of it doubled the gap to 12px.
- GAP: the six-token `data-[motion=…]`/`animate-in`/`animate-out`/`fade-in`/`fade-out` direction-aware slide on `NavigationMenuContent` (new-york-v4's own "which side did this panel enter from" animation, driven by Radix's own runtime index tracking, `derived-not-read`) is not reproduced. Per the task's own binding decision ("the popover family's discrete-transition block is reused byte-identically"), `Content` gets the identical discrete-transition block every other popover in this codebase carries (`## animations`) instead — the same six-tokens-replaced-by-one-mechanism RULING `## menubar`'s own `MenubarContent` entry already made for its own (differently-shaped) omission. new-york-v4's own `duration-200` (nova: `duration-300`), which timed that six-token set, is not silently dropped — it has no home in the replacement mechanism (the discrete-transition block carries its OWN `duration-150`, byte-identical across every popover in this codebase per the task's own binding decision), so it is SUPERSEDED, not omitted (FIX ROUND 2 — an earlier version of this port dropped the token with no ledger line at all). Reusing the discrete-transition block requires `Content` to genuinely be `popover`-backed (the `open:`/`starting:open:` Tailwind variants only match `:popover-open`), which is itself the reason `Content` is independently a popover rather than a plain toggled `<div>`.
- ADAPT: `data-side="bottom"` is server-rendered statically, the same no-runtime-side-tracking substitution as every sibling popover's own ADAPT (`## dropdown-menu`'s own NOTE) — `ui/navigation-menu.js` always opens below the trigger.
- ADAPT (nova, `NavigationMenuTriggerStyle`/`NavigationMenuTrigger`, FIX ROUND 2 — the source map's own per-part "metric deltas worth naming" lists are illustrative, not exhaustive, corrected here the same way `## menubar`'s own `MenubarTrigger` ADAPT already established when it adopted `rounded-sm`/`px-1.5`/`py-[2px]` despite that list omitting it; this file previously under-adopted the equivalent tokens for the identical reason): `rounded-md` → `rounded-lg`, `px-4 py-2` → `px-2.5 py-1.5`, `transition-[color,box-shadow]` → `transition-all`, all straight from `.cn-navigation-menu-trigger`. `bg-background` is dropped entirely — nova's own rule carries no background-color utility at all, a real, not just metric, style choice per the source map's own explicit finding ("port nova's version as written… don't silently reintroduce `bg-background`"). Nova's FURTHER hover-model rewrite (`hover:bg-muted`/`focus:bg-muted`, `data-open:` shorthand replacing `data-[state=open]:`, `disabled:opacity-50` alone replacing `disabled:pointer-events-none disabled:opacity-50`) is NOT adopted — a real interaction-model/color change, out of scope the same way `## menubar`'s own `MenubarTrigger` ADAPT already ruled for the identical situation; the standing house exception keeps `data-[state=…]:` everywhere in this codebase, and colors/interaction are untouched by a metric-tokens-only nova retarget except where a source-map finding explicitly says otherwise (as it does, narrowly, for `bg-background` alone). The chevron keeps new-york-v4's own `group-data-[state=open]:` selector, not nova's own `group-data-open:`/`group-data-popup-open:` pair — the second of which belongs to Base UI's differently-shaped primitive per the source map's own provenance note and has no Radix `data-state` equivalent to key off here. A literal space text node between `{children}` and the chevron (FIX ROUND 2, previously missing) matches new-york-v4's own `{children}{" "}` (`navigation-menu.tsx:76`) byte-for-byte, even though the icon's own `ml-1` already supplies the visual gap either way.
- ADAPT (nova, `NavigationMenuList`, FIX ROUND 2): `gap-0` replaces new-york-v4's own `gap-1`, straight from `.cn-navigation-menu-list` — previously omitted, same "illustrative not exhaustive" correction as the Trigger's own.
- ADAPT (nova, `NavigationMenuContent`, FIX ROUND 2): `p-1` replaces new-york-v4's own `p-2 pr-2.5`, straight from `.cn-navigation-menu-content` — previously omitted, same "illustrative not exhaustive" correction as the Trigger's own.
- ADAPT (nova, `NavigationMenuLink`): `rounded-sm` → `rounded-lg`, WITH nova's own `in-data-[slot=navigation-menu-content]:rounded-md` override preserved (a real, if narrow, per-context nova value, the same `in-data-[slot=…]` idiom `button.gsx`'s own `in-data-[slot=button-group]:` rounding bump already uses) — new-york-v4's own `flex-col gap-1` structure (a mega-menu tile: title stacked over description) is kept over nova's own `flex items-center gap-2` rewrite, read as a plain single-line list-item shape for a differently-composed nav-menu variant, not a metric bump. Colors stay on accent, not nova's own muted rewrite — same out-of-scope ruling as the Trigger's own.
- ADAPT (`NavigationMenuIndicator`): the `data-[state=hidden|visible]:animate-out/in fade-out/in` pair is replaced with a plain CSS `opacity` transition, not the popover-family discrete-transition block — `Indicator` is not popover-attached (no `:popover-open` state to key `open:` off), so the byte-identical block `Content` reuses does not apply here. Positioning (`translateX` off the active trigger's own rect, relative to `NavigationMenuList`) is computed by `ui/navigation-menu.js`, which also injects `position:relative` onto the list at the same time — neither shadcn's own class nor nova's carries a position token for either element (Radix's own runtime sets it inline), the same "computed position via JS, not baked into the class" idiom every fixed-positioned popover in this codebase already uses for its own `position:fixed`. `NavigationMenuIndicator` survives the shared-viewport GAP above because it is mode-independent upstream too — it has no `group-data-[viewport=false]` selectors of its own to begin with, unlike `Content`.
- ADAPT (`NavigationMenuIndicator`'s `pointer-events-none`, FIX ROUND 3, not upstream's own token): unlike Radix's own `Indicator`, which unmounts via Presence when hidden, this port keeps it permanently in the layout — `data-state` alone toggles `opacity` (the ADAPT above) — so once `ui/navigation-menu.js` absolutizes it under the list there would otherwise be a real, hit-testable strip sitting just below the trigger bar even at `opacity-0`. Added since the part is decorative in every state and should never intercept a pointer event. No example composes `Indicator` yet (none of the two shipped examples places one inside their own `NavigationMenuList`), so this part has not been browser-exercised end-to-end — considered and deliberately not added, since a bare, purposeless `<ui.NavigationMenuIndicator/>` in an example would be contrived rather than illustrative.
- MECHANISM (hover grace period + open-follows-hover once one panel is open): `OPEN_DELAY`/`CLOSE_DELAY` (100ms each) reuse `ui/hover-card.js`'s own values — Radix's own real `delayDuration` is `derived-not-read` (no dist in the reference checkout), so the house default for a hover-delay component is used instead, per the brief's own "match the shipped hover-card.js precedent" instruction. Opening the FIRST panel in a menu rides that grace period (avoiding an accidental trigger while the pointer merely passes over the bar); switching between two ALREADY-open triggers in the same menu is immediate, no delay — the same "connected bar" feel `## menubar`'s own open-follows-hover already established for its sibling-trigger switch. Reposition on scroll/resize while open comes from `gsxui.js`'s shared `position()` engine, the same as `dropdown-menu.js`'s/`hover-card.js`'s own. No Escape/outside-pointerdown light dismiss — same deliberate choice as `## hover-card`'s own (hover/focus drive it, not outside clicks or Esc).
- Mechanically verified disjoint (re-run after FIX ROUND 2's changes): the same `on()`-shimmed Node-script check `## menubar`'s own ledger entry describes (extended to cover `ui/navigation-menu.js`) found 126 registrations across 21 behavior modules, zero collisions — validated by deliberately colliding one `navigation-menu.js` selector with an existing `menubar.js` one, confirming the checker fails loudly, then reverting.
- Registry: `navigation-menu.gsx` imports `ui/icon` (`NavigationMenuTrigger`'s `ChevronDown`) — `registry.Deps("navigation-menu")` is `["icon"]`, same shape as `## dropdown-menu`'s/`## context-menu`'s/`## menubar`'s own icon dependency. `HasJS("navigation-menu")` is `true` (`ui/navigation-menu.js`).

## slider
- WIN (ARIA + keyboard entirely for free): the four-part Radix tree (`Root`/`Track`/`Range`/`Thumb`) collapses onto ONE native `<input type="range">`, which already implicitly carries `role="slider"` and auto-derives `aria-valuemin`/`aria-valuenow`/`aria-valuemax` from its own `min`/`value`/`max` attributes — zero markup needed to reproduce the Thumb's ARIA contract. The browser's own keyboard model (Left/Right/Down/Up adjust by `step`, PageUp/PageDown by a bigger jump, Home/End to min/max) already matches Radix's own traced behavior contract (`BACK_KEYS`/`PAGE_KEYS`/`ARROW_KEYS`, Shift-multiplies-step-by-10) closely enough that no keyboard JS is needed either — this is the single biggest reason the controls source map called this ADAPT "styled native `<input type=range>`."
- ADAPT (gradient fill, not accent-color): the Radix Range part (the primary-colored portion from min to the current value) has no free native equivalent — a bare styled range input has one uniform track. Ported as a `linear-gradient()` on `::-webkit-slider-runnable-track`/`::-moz-range-track` (`assets/gsxui.css` + `web/site.css`) keyed off a `--fill` percentage custom property, NOT `accent-color` — `accent-color`'s cross-browser track-fill behavior (beyond coloring the thumb) is unverified across Chromium/Firefox/Safari, while the gradient is guaranteed cross-browser-identical. `ui/slider.gsx` computes the INITIAL `--fill` server-side with exact float64 arithmetic from `value`/`min`/`max` (handles `min != 0` correctly, e.g. `min=20 max=40 value=25` → `--fill: 25%`, not the wrong-if-min-were-ignored 62.5%) — zero JS needed for first paint. `ui/slider.js` is a single delegated `input` listener (via `on()`, `ui/gsxui.js`'s core) that recomputes `--fill` from the range's own live `min`/`max`/`value` on every drag or keystroke thereafter.
- GAP (hit-target regression, size-3 thumb with no compensation): nova's own thumb carries `after:absolute after:-inset-2`, an invisible `::after` enlarging the hoverable/draggable area beyond the `size-4→size-3` shrink. `::-webkit-slider-thumb`/`::-moz-range-thumb` are themselves UA-shadow pseudo-elements; CSS does not allow a pseudo-element on a pseudo-element (`::-webkit-slider-thumb::after` is not a legal/supported selector), so this compensation is categorically unreachable on a native-input port. This port adopts nova's `size-3` visual anyway (per task Decisions) and accepts a smaller real hit target than nova's own React/Radix version has — visual parity without the interaction parity nova's own extra markup buys it. Ledgered explicitly, not silently dropped.
- GAP (single scalar value only): a native range input is always ONE thumb, ONE value. Radix's multi-thumb/range-slider support (two or more thumbs, e.g. a min/max price range — `defaultValue={[25,50]}`), `orientation="vertical"`, `inverted` (flips which visual end is "low"), and `minStepsBetweenThumbs` (prevents one thumb's move from crossing closer than N steps to a neighbor) all have no analog on this ADAPT and are not ported. A real range slider (two thumbs) would need Radix's actual multi-part architecture or a from-scratch custom-JS thumb pair, not this single-`<input>` ADAPT. Only the in-scope `slider-demo.tsx` shape (single thumb, `defaultValue={[50]} max={100} step={1}`) is ported as `site/examples/slider/basic.gsx`.
- MECHANISM (WebKit thumb vertical centering): Firefox's `::-moz-range-track` box model auto-centers `::-moz-range-thumb` on the track; WebKit's `::-webkit-slider-thumb` does not — left alone, the thumb sits flush with the track's top edge instead of centered on it. Compensated with `margin-top: calc((0.25rem - 0.75rem) / 2)` (track height minus thumb height, halved — nova's `h-1`/`size-3` metrics) on the WebKit selector only; Firefox needs no such rule. A well-known cross-browser quirk that looks fine in isolation and visibly misaligned next to a real shadcn slider without it.
- MECHANISM (paired cross-browser pseudo-elements, no single selector reaches every engine): track (`::-webkit-slider-runnable-track` + `::-moz-range-track`) and thumb (`::-webkit-slider-thumb` + `::-moz-range-thumb`) each need both selector families written out, `assets/gsxui.css`/`web/site.css` (the same shared hand-authored CSS location as `## accordion`'s `::details-content` block — nothing here is reachable via a Tailwind utility class). Focus ring is the same story: `input:focus-visible::-webkit-slider-thumb` is valid in Chromium/Safari, but Firefox requires the `::-moz-range-thumb` pairing instead — both are written for hover/focus-visible/active alike (nova's `hover:ring-3 focus-visible:ring-3 active:ring-3`, `active:ring-3` being a wholly new state nova adds), each resolving to `box-shadow: 0 0 0 3px color-mix(in oklab, var(--ring) 50%, transparent)` — the same formula Tailwind itself compiles `ring-[3px] ring-ring/50` to (verified against the site's own compiled `site/dist/assets/main-*.css`).
- ADAPT (color scope, nova's border-ring NOT adopted): nova recolors the thumb border to `border-ring`; this port keeps new-york-v4's `border-primary` — a color substitution, not a metric one, out of this retarget's stated scope (heights/paddings/gaps/text/radii/svg sizes only), same house policy as every other new-port "keep border-primary" call.
- ADAPT (max/step zero-value defaulting): `max`/`step` fall back to shadcn's own defaults (100/1) when left at the Go zero value (`0`); `min`'s zero value needs no such fallback since 0 is already Radix's own default. Same unset-vs-explicit-zero ambiguity every other zero-value-defaulted param in this codebase accepts (e.g. Toggle's `variant`/`size` via `|> default(...)`) — not reachable in practice for a slider (step=0 is invalid on a native range input regardless of this port).
- Registry: `slider.gsx` imports nothing from `ui/icon` and calls no other `ui.*` component — `registry.Deps("slider")` is empty, same shape as `## toggle`'s/`## popover`'s own deps entries. `HasJS("slider")` is `true` (`ui/slider.js`).

## scroll-area
- ADAPT (CSS-first, collapsed single div): the roadmap's own stated preference for this component ("CSS `scrollbar-width`/`scrollbar-color` styling first; Radix-style custom thumbs only if that falls short") is taken all the way — Radix's four-part tree (`Root`/`Viewport`/`ScrollBar`/`Thumb`) collapses onto ONE native `<div class="overflow-auto ...">`, `Root`'s own `relative` and `Viewport`'s own `rounded-[inherit]`/`transition-[color,box-shadow]`/`outline-none`/`focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-1` both porting unchanged onto the same node. A real `overflow: auto` element keeps every native scroll input modality (wheel/trackpad/touch/keyboard) working with zero JS, and RTL scrollbar layout comes free with it too — strictly no worse than Radix's own approach, which keeps native scrolling underneath its custom chrome regardless (non-gap, named for completeness per the source map).
- MECHANISM (dual-CSS-surface, standard + legacy WebKit, layered not either/or): the standardized `scrollbar-width: thin` / `scrollbar-color: var(--border) transparent` pair (CSS Scrollbars Module Level 1) rides in `ui/scroll-area.gsx`'s own class string as Tailwind arbitrary properties — Baseline-available in Firefox/Chromium for years, Safari since 18.2 — and alone gets a themed, thin(ner) scrollbar close to shadcn's visual weight with zero JS. It cannot control thumb SHAPE (`rounded-full`, the `p-px` inset gap off the track edge) — the standard property paints the browser's own squared-off thumb geometry, no radius/inset/border. Full shape fidelity needs the legacy, WebKit-proprietary (Chromium-inherited) `::-webkit-scrollbar`/`-track`/`-thumb` pseudo-elements layered on top, scoped to `[data-slot="scroll-area"]` in `assets/gsxui.css` AND `web/site.css` (dual-home, byte-identical — same `::details-content`/range-input hand-authored-CSS precedent as `## accordion`/`## slider`). Firefox has never implemented the legacy pseudo-elements at all, so both surfaces are required together, roughly doubling the CSS surface for one visual result — ledgered as ongoing maintenance surface, not a one-time cost. `var(--border)` needs no separate `dark:` variant: it is itself a theme token that already changes value under `.dark`, so the thumb color tracks the theme for free.
- GAP (no `ScrollAreaCorner`): `::-webkit-scrollbar-corner` exists in WebKit/Blink only; the standard `scrollbar-*` properties have no corner concept whatsoever; Firefox has no way to style the intersection square under any mechanism, period — the one part with no browser-portable equivalent at all, not just an unstyled fallback. Dropped outright for v1, matching this codebase's "drop the part, don't ship dead CSS" convention (e.g. dropdown's never-ported scroll buttons, `## accordion`'s dropped `Header` wrapper).
- GAP (no `type` visibility-timing prop): Radix's `hover`/`scroll`/`auto`/`always` scrollbar show/hide TIMING is entirely OS/browser policy on a native scrollbar — macOS's own "Show scroll bars: Always / When scrolling / Automatically" System Settings preference overrides any page-level attempt to mimic Radix's show-on-hover/fade-after-600ms behavior; a user with "Always" set never sees this port's scrollbar "hide" no matter what CSS says, and vice versa. Not a fixable styling gap — ledgered as an accepted platform-policy override the same way `## dropdown-menu`'s inert exit-animation ADAPT accepts a browser-imposed limit rather than working around it.
- GAP (no `ScrollBar`/`ScrollAreaThumb` as separate components): both parts collapse into the one div's own class string/hand-authored CSS above — there is nothing left for a standalone `ScrollBar`/`ScrollAreaThumb` gsx component to own, so neither ships. A caller cannot independently restyle "just the thumb" or "just the track" the way a Radix consumer could re-target `ScrollAreaScrollbar`'s own `className`; only the whole scrollbar's color/width (via `class` fall-through onto the collapsed div, which the standard properties read from the same element) and, upstream in this library's own CSS, the WebKit shape.
- WIN (thumb SIZE, non-gap named for completeness): native thumb size genuinely IS the viewport/content ratio, identical to what Radix's own `getThumbSize` computes from `ResizeObserver`-measured viewport/content dimensions — nothing to reproduce, the browser already does the same math for free.
- ADAPT (`orientation`, no second component): `orientation="horizontal"` picks `overflow-x-auto` over the default `overflow-auto` via a plain Go `switch` inside `class={}` (the same idiom `## button-group`'s own orientation switch uses) — Radix needs a second literal `<ScrollBar orientation="horizontal"/>` element opted into explicitly; here it is one different overflow utility on the same collapsed div, no markup shape change. No `data-orientation` attribute is stamped: shadcn's own `Root` never carries one either (only the dropped `ScrollBar` part did), so there is nothing for a CSS selector to key off here — unlike `## separator`, which needs the attribute because its own `data-[orientation=...]:` selectors do the dispatching.
- Registry: `scroll-area.gsx` imports nothing from `ui/icon` and calls no other `ui.*` component — `registry.Deps("scroll-area")` is empty, same shape as `## toggle`'s/`## popover`'s/`## slider`'s own deps entries (the site examples compose `ui.Separator`, but `internal/registry` only scans `ui/*.gsx`, not `site/examples/`). `HasJS("scroll-area")` is `false` — no `ui/scroll-area.js` ships; every behavior this port has (scroll input, thumb color/shape, focus ring) is either native or pure CSS.

## drawer
- WIN: `Drawer`/`DrawerTrigger` compose `ui.Dialog` directly, byte-for-byte
  the same mechanism as `Sheet`/`AlertDialog` (`## sheet` WIN) — `Drawer`
  overrides the composed `data-slot` (`"dialog"`→`"drawer"`), so
  `drawer → dialog` derives and the CLI vendors `ui/dialog.js` unmodified:
  trigger/content proximity wiring, Esc-to-close, `data-state` stamping,
  and the `getAnimations`-gated exit-animation wait are all reused as-is.
- ADAPT (the one part that does NOT compose): `DrawerContent` renders its
  own native `<dialog data-slot="drawer-content" data-gsxui-dialog-content
  data-state="closed" data-side="...">` rather than composing
  `ui.DialogContent`/`ui.SheetContent` — same reasoning as `## sheet`'s own
  ADAPT: the centered-card recipe, `Sheet`'s side-anchored recipe, and
  `Drawer`'s own per-direction recipe all target the same CSS properties
  with materially different values, so no single class string merges them.
  Unlike `DialogContent`/`SheetContent`, `DrawerContent` never injects a
  close X button — upstream `drawer.tsx` has no `showCloseButton`-
  equivalent prop at all (dismissal is backdrop-click/Esc, or an explicit
  `DrawerClose` the caller places wherever the design wants it) — so
  `DrawerContent` has no `hideCloseButton` param, unlike `SheetContent`'s.
- MECHANISM (naming, `direction` not `side`): `Drawer` has no vaul
  underneath to key a client CSS attribute selector off of — direction
  selection happens server-side via a Go `switch` in `class={}`, the same
  idiom as `Sheet`'s own `side` switch. The Go param is named `direction`
  (vaul's own vocabulary, distinct from `Sheet`'s `side`) per the task's
  binding decision, both selecting the class-string case and stamping
  `data-side` — reusing `Sheet`'s own internal attribute name (for any
  future shared tooling/CSS keying off it generically) rather than
  inventing a second attribute. `direction`'s default is `"bottom"` (vaul's
  own conventional anchor, the mobile bottom-sheet pattern) — a real
  behavioral difference from `Sheet`'s own `"right"` default.
- ADAPT (per-direction class strings, Sheet's UA-default fixes carried
  forward): `m-0`, `open:flex`, and each side's opposite-edge `-auto`
  utility are all carried from `## sheet`'s own three-part ADAPT
  (transcribed onto `drawer.tsx`'s values, not independently re-derived).
  TOP/BOTTOM keep their own explicit `max-h-[80vh]` (author-origin, already
  beats Chrome's UA `max-height` safety net) and so do NOT need `Sheet`'s
  `max-h-none` escape hatch; LEFT/RIGHT use `h-full` like `Sheet`'s own
  left/right and DO need `max-h-none`, copied verbatim. TOP/BOTTOM also
  carry `Sheet`'s own `w-full max-w-none` pair (the plain-`<div>`
  auto-width edge-to-edge stretch does not reproduce on a native
  `<dialog>`). These strings are **transcribed-not-verified**: `Sheet`'s
  six ADAPTs were only found by rendering `site/examples/sheet` in a real
  browser tab (`## sheet`'s own three-part fix note) — the controller runs
  that same in-browser verification pass for all four drawer directions
  (`site/examples/drawer`) before this task is considered closed; this
  entry will be updated with any correction that pass finds.
- NOVA (the one deliberate `bg-popover`/`text-popover-foreground`
  exception): every other retargeted component in this codebase kept
  `bg-background`/`text-foreground` per the density retarget's own
  NOT-ADOPTED color-scope stance (`## nova density`) specifically to stay
  consistent with an existing gsxui baseline. `Drawer` has no prior
  new-york-v4-based gsxui version to preserve continuity with — there is no
  baseline to break — so this port adopts nova's `bg-popover
  text-popover-foreground` on `DrawerContent` outright, confirmed per the
  task's own binding decision. `rounded-*-xl` on all four directions is
  also nova (new-york-v4 rounds only top/bottom; left/right get a plain
  border, no rounding at all — nova rounds every direction, including the
  free/non-anchored edge on left/right). Backdrop (`bg-black/10` +
  `supports-backdrop-filter:backdrop:backdrop-blur-xs`, `duration-200` both
  directions) is identical to `Sheet`'s own.
- GAP (handle bar kept as decoration): upstream renders an unconditional
  inline `<div>` (not a named sub-component), visible only for the bottom
  direction via a `group-data-[vaul-drawer-direction=bottom]/drawer-
  content:block` override on a base `hidden` class. `Drawer` has no vaul
  underneath and direction is server-known, so this port replaces the
  client CSS group-data selector with a plain Go `if direction == "" ||
  direction == "bottom"` — the handle (`data-slot="drawer-handle"`, `h-1`
  nova thinner than new-york-v4's `h-2`) is rendered ONLY for the bottom
  direction, absent (not merely hidden) otherwise. v1 ships no drag
  gesture, so a "drag me" affordance that doesn't actually drag is a real,
  if minor, UX mismatch — accepted as a GAP (visual parity chosen over
  silently dropping the handle).
- MECHANISM (`DrawerHeader`'s direction-conditional text-alignment, ported
  faithfully via `data-side` + `group/drawer-content`): upstream's
  `DrawerHeader` class carries direction-conditional text alignment
  (centered for bottom/top at every breakpoint, left-aligned at `md:`+ for
  left/right) via `group-data-[vaul-drawer-direction=...]/drawer-content`
  — the same selector the handle bar's visibility rule is keyed off of.
  `DrawerHeader` takes no `direction` param of its own (matching
  `drawer.tsx`'s own signature), but it doesn't need one: `DrawerContent`
  already stamps `data-side` (always non-empty — `direction |>
  default("bottom")`, `## drawer`'s own MECHANISM entry above) and now
  also carries the named-group class `group/drawer-content` on the same
  element, so the identical selector SHAPE ports directly with only the
  attribute/group name swapped — `data-side` replaces
  `data-vaul-drawer-direction`, `drawer-content` (already
  `DrawerContent`'s own `data-slot`) is the group name.
  `DrawerHeader`'s class is therefore `flex flex-col gap-0.5 p-4
  group-data-[side=bottom]/drawer-content:text-center
  group-data-[side=top]/drawer-content:text-center md:text-left`, byte-for-
  byte the same alignment logic as upstream. This uses the same
  `group/name` + `group-data-[...]/name` idiom already established
  elsewhere in this codebase (`## item`, `## field`, `## input-group`,
  `## tabs`, `## toggle-group`) — not a new mechanism, just its first
  cross-component (ancestor-stamped-attribute rather than
  same-element-state) application. (Coordinator review fix, replacing an
  earlier draft of this entry that had incorrectly GAPed this as dropped —
  the mechanism was available with zero signature change and is now
  ported.)
- GAP (nova `gap-0.5` header at every breakpoint): new-york-v4's own
  `DrawerHeader` bumps to `md:gap-1.5`; nova drops the responsive bump
  entirely, staying `gap-0.5` at every breakpoint — adopted as-is (no
  divergence, just recording the nova delta this port took).
- GAP (drag-to-dismiss / snap points / background scaling not ported): v1
  replaces vaul's live-transform drag physics entirely with the same
  `<dialog>` + Tailwind-keyframe slide-in/out architecture `Sheet` already
  uses — no pointer tracking, no spring-back, no snap-point stops, no
  `shouldScaleBackground` (upstream's own `drawer.tsx` doesn't default it
  on either, so no shadcn docs demo exercises it). Matches the roadmap's
  own Tier 3 listing verbatim ("sheet variant; v1 without vaul's
  drag-to-dismiss gesture, ledger the gap").
- GAP (`asChild` not ported): same narrow gap as `## dialog`'s/`## sheet`'s
  own MECHANISM entries — the `data-gsxui-dialog-trigger`/
  `data-gsxui-dialog-close` attribute idiom is the replacement throughout.
- GAP (demo scope, `drawer-dialog` deferred): upstream ships two demos —
  `drawer-demo.tsx` (adapted here, see `site/examples/drawer/basic.gsx`'s
  own doc comment for the recharts-sparkline-to-static-bars and
  useState-stepper-to-static-markup substitutions, neither of which this
  codebase has an equivalent for) and `drawer-dialog.tsx` (a responsive
  `useMediaQuery`-driven `Dialog`-on-desktop/`Drawer`-on-mobile swap, no
  gsxui equivalent for a JS media-query-driven component swap). The latter
  is deferred to a future patterns/pages-phase example per the roadmap
  (`docs/component-roadmap.md`'s new drawer-dialog note), out of scope for
  this component task.
- Registry: `drawer.gsx` imports nothing from `ui/icon`; `Drawer` calls
  `ui.Dialog` (flat-package intra-package edge, same shape as `## sheet`'s
  own `dialog` dep) — `DrawerTrigger`/`DrawerClose` render their own
  `<button>` rather than composing `ui.Button`, so `dialog` is the ONLY
  dep — `registry.Deps("drawer") == ["dialog"]`, pinned in
  `internal/registry/registry_test.go`. `HasJS("drawer")` is `false` — like
  `sheet`, it has no behavior module of its own, only `ui/dialog.js`,
  pulled in transitively.

## carousel
- ADAPT (scroll-snap substitution, the component's central decision): embla
  (`embla-carousel-react`) is a JS-transform carousel — it applies
  `transform: translate3d(...)` to the flex track div directly, driven by
  its own pointer-drag-physics engine, and uses neither CSS `scroll-snap`
  nor native `overflow: auto` anywhere. This port replaces the whole
  mechanism with real native CSS scroll-snap: `overflow-x-auto snap-x
  snap-mandatory` (or the vertical `-y`/`snap-y` pair) on `CarouselContent`'s
  outer viewport div — REPLACING shadcn's own bare `overflow-hidden`, since
  a scroll container needs `overflow: auto` to scroll at all — plus
  `snap-start` + `-scroll-ml-4`/`-scroll-mt-4` + `last:snap-end` on every
  `CarouselItem` (all **new**, present in neither shadcn's source nor
  nova's own CSS). The negative scroll-margin — matching the item's own
  `pl-4`/`pt-4` — makes every snap position CONTENT-aligned, which is what
  embla's transform steps actually do (each step preserves the track's
  `-ml-4` offset, so a slide's content sits flush with the viewport at
  every stop). A bare `snap-start` box-aligns instead: every non-first
  slide's content gets shoved one gap-width off the far edge (clipping its
  trailing edge, user-reported 2026-07-24) and the last rest position lands
  one gap short of max-scroll, so the Next button's `pos >= max − EPS`
  disabled check never fired on single-per-view layouts. Content-aligned,
  the last slide rests at exactly max (verified: rest positions k·(W+gap),
  content right edge at 0px delta, end == max). CALLER CONTRACT: a spacing
  override must change padding AND scroll-margin together (`pl-1
  -scroll-ml-1`, see the sizes example). `last:snap-end` stays as a safety
  net for callers who override the padding but forget the scroll-margin.
  `ui/carousel.js` supplies
  only the prev/next scroll-by-one-item calls and disabled-state/
  current-index bookkeeping; there is no drag-physics/momentum engine to
  port because the browser's own native scroll input now supplies it.
- WIN (momentum/rubber-banding, a genuine capability gain, not just a
  substitution): because scrolling is now real native `overflow: auto`,
  touch/trackpad momentum and rubber-banding at the ends come free from the
  browser — embla's transform-based approach never had anything analogous,
  it only ever animated to discrete snap points on release.
- GAP (`loop`, no native-scroll analog): embla's infinite-wraparound `loop`
  option works by literally cloning slides at both ends of the track: real,
  reproducible extra work with no clean scroll-snap equivalent (a native
  scroll container has two hard, non-wrapping ends). Not ported — no docs
  demo (`carousel-demo`/`-api`/`-orientation`/`-size`/`-spacing`/`-plugin`)
  requests it, so this is an accepted v1 gap, not a silent drop.
- GAP (`align`, no `center` mode needed or ported): embla's own alignment
  default is commonly documented as `"start"`; every docs demo that varies
  more than one slide per view (`-orientation`/`-size`/`-spacing`) already
  passes `opts={{align:"start"}}` explicitly, and the single-per-view
  baseline (`-demo`) makes alignment moot (one slide always fills the
  viewport). Native `scroll-snap-align: start` on every item is therefore
  sufficient for every demo in scope; no `center`-alignment mode is ported.
- ADAPT (prev/next scroll amount, one item not one viewport): scrolling by a
  full viewport width would visibly skip slides whenever more than one is
  visible per view (the `-size`/`-orientation` demos) — one press moves one
  item (embla's default `slidesToScroll: 1`).
- MECHANISM (intent-based target index, 2026-07-24 fix): the first shipped
  version issued a relative smooth `scrollBy(±item width)`, which reads the
  mid-flight interpolated position when a press lands while the previous
  smooth scroll is still animating — mandatory scroll-snap then rounds the
  compounded target back onto the snap point already in flight, so rapid
  prev/next presses visibly did nothing (user-reported). embla is immune
  because it tracks its own target index internally; `ui/carousel.js` now
  does the same: a per-root pending target index (cleared once scrolling
  settles, `SETTLE_MS` after the last scroll event — `scrollend` isn't
  universal) and every press computes `clamp(pending ?? nearest-index ± 1)`
  and scrolls to that item's leading edge absolutely via rect deltas (flight-
  safe: item-minus-viewport rect offsets always give the correct remaining
  distance regardless of interpolation state).
- FINDING (horizontal prev/next press-dip, 2026-07-24 fix, user-reported):
  Button's nova press effect (`active:not-aria-[haspopup]:translate-y-px`)
  shares the translate-y property with the horizontal buttons'
  `-translate-y-1/2` centering; in gsxui's single-utilities-layer build the
  press token wins while `:active` (extra pseudo-class beats the bare
  utility), replacing −50% with 1px and dropping the arrow half its height
  on every click. shadcn's own site never shows this because its
  `.cn-button:active` rule sits in an earlier `@layer` than the centering
  utility. Fixed by giving the horizontal strings
  `active:not-aria-[haspopup]:translate-y-[calc(1px_-_50%)]` — the same
  modifier chain, so tailwind-merge drops the base press token — keeping
  both the centering and the 1px press dip. Vertical buttons center on
  translate-X and are unaffected. Same hazard applies to ANY composition
  that centers a Button with `-translate-y-1/2`.
- ADAPT (prev/next disabled-state, computed from scroll position not an
  embla API): embla's `canScrollPrev()`/`canScrollNext()` read its own
  internal scroll-progress/edge state. This port instead compares the
  viewport's own `scrollLeft`/`scrollTop` against `0` and against
  `scrollWidth - clientWidth`/`scrollHeight - clientHeight`, with a 1px
  epsilon for sub-pixel rounding, recomputed on a rAF-throttled `scroll`
  listener AND a `ResizeObserver` on the viewport (covers a responsive
  `basis-*` breakpoint change flipping disabled state or the resting index
  with no scroll event ever firing) — set directly as the native `disabled`
  attribute on the composed `Button`s, so `disabled:` variant classes apply
  for free.
- ADAPT (initial server-rendered disabled state, an asymmetric default):
  shadcn's own `canScrollPrev`/`canScrollNext` both start `false` (a bare
  `useState(false)`, corrected by a layout effect before paint) —
  unobservable in practice for a hydrating React app, but a real,
  observable server-rendered value here, since there is no synchronous
  hydration step. `CarouselPrevious` renders `disabled` from the start: a
  freshly mounted scroll container always has `scrollLeft`/`scrollTop` `0`,
  a real DOM invariant, not a guess — Previous genuinely has nowhere to go
  yet. `CarouselNext` renders enabled (not disabled) by default: whether
  there is more content to scroll TO depends on rendered content/viewport
  widths this Go component cannot measure at render time, so it takes the
  permissive default — a button that turns out to have nothing to do is
  harmless, one that turns out to be wrongly disabled is not.
  `ui/carousel.js`'s own init pass recomputes and corrects both from the
  real DOM immediately on load either way.
- NEW (scrollbar hiding, present in neither source): `CarouselContent`'s
  outer viewport div also carries `[scrollbar-width:none]
  [&::-webkit-scrollbar]:hidden` — needed only because this port is now on
  a real native scroll container that would otherwise show a visible
  scrollbar; embla's transform-based approach never scrolled a real
  overflow box, so it never had a scrollbar to hide in the first place.
  Paired standard + legacy-WebKit selectors, same dual-surface rationale as
  `## scroll-area`'s own MECHANISM entry (Firefox never implemented the
  legacy `::-webkit-scrollbar` family, so both are required together for
  full cross-browser coverage) — here both are plain Tailwind arbitrary
  properties/variants in the class string, no hand-authored CSS file needed
  (unlike scroll-area's shape-fidelity pseudo-elements, which need real
  `::-webkit-scrollbar-thumb` geometry `scrollbar-width` alone can't
  express; hiding the bar entirely needs no shape at all).
- GAP (no context, `orientation` passed explicitly to every part):
  Radix-less — there is no shared context broadcasting `orientation` from
  `Carousel` down to `CarouselContent`/`CarouselItem`/`CarouselPrevious`/
  `CarouselNext` the way shadcn's own `useCarousel()` hook does. Every part
  that needs it takes its own `orientation` param instead, the same
  explicit-prop-instead-of-context shape `## toggle-group`'s
  groupType/variant/size/spacing already establishes.
- WIN (spacing stays caller-controlled, no separate prop needed): embla's
  default `-ml-4`/`pl-4` gap, overridden to `-ml-1`/`pl-1` by
  `carousel-spacing.tsx`, proves gap is entirely a `className` override in
  shadcn's own source — ported as-is via the ordinary class-merge
  mechanism, no separate `spacing` param invented.
- ADAPT (API-surface reduction, deliberate, ledgered): embla's `CarouselApi`
  (`scrollTo(i)`, `scrollPrev()`, `scrollNext()`, `canScrollPrev()`,
  `canScrollNext()`, `selectedScrollSnap()`, `scrollSnapList()`,
  `on(event, cb)`/`off()`, plus its whole plugin-extension mechanism) is not
  reproduced 1:1 — there is no plugin ecosystem to support here. The
  replacement surface is much smaller: a `gsxui:carousel-select` CustomEvent
  (`{index, count}`, both 0-based, emitted on the carousel root whenever the
  resting index actually changes — covers `carousel-api.tsx`'s "Slide X of
  Y" indicator use case completely, see `site/examples/carousel/api.gsx`)
  plus three methods stashed directly on the DOM node
  (`carouselEl.gsxuiCarousel = {scrollTo(i), next(), prev()}`) for any
  script needing imperative control. `data-current-index` is also stamped
  on the root on every change, a CSS-only hook for a caller-authored
  `[data-index="N"]` dot-indicator list needing no JS of its own. Embla's
  full plugin system (Autoplay, ClassNames, Fade, WheelGesture, …) is not
  ported at all; only the one bespoke `data-gsxui-carousel-autoplay`
  attribute below stands in for the single plugin the docs demos actually
  use.
- ADAPT (autoplay, a bespoke data attribute standing in for
  `embla-carousel-autoplay`): `data-gsxui-carousel-autoplay="<ms>"` on the
  root starts a `setInterval` calling `next()` every `<ms>` milliseconds,
  paused on `pointerenter`/`focusin` anywhere within the carousel and
  resumed on `pointerleave`/`focusout` — reproducing `carousel-plugin.tsx`'s
  ACTUAL demo behavior (its own explicit
  `onMouseEnter={plugin.stop}`/`onMouseLeave={plugin.reset}` hover
  pause/resume), not embla Autoplay's own `stopOnInteraction` semantics
  (which trigger on drag/click, not hover). Attached via direct
  `addEventListener` per carousel root at module-init time, not the
  document-delegated `on()` helper — `pointerenter`/`pointerleave` don't
  bubble and are meant to fire only on the exact listened-to element when
  the pointer crosses ITS boundary, which is precisely the "hovering
  anywhere within the carousel" semantic wanted here; delegating them
  through `on()`'s `closest()`-based dispatch would not reproduce that
  boundary-crossing behavior correctly. No loop mode (see the `loop` GAP
  above) — autoplay simply stops advancing once it reaches the last slide
  rather than wrapping back to the first. This attribute is not yet wired
  into any site example (a stretch 5th example per the map's own demo
  inventory, deferred).
- MECHANISM (`scroll` is non-bubbling, delegated via capture): the viewport
  `scroll` listener is registered `on("scroll", '[data-slot="carousel-
  content"]', ..., { capture: true })` — `scroll` doesn't bubble, the same
  documented reason `ui/gsxui.js`'s own header comment gives for
  `toggle`/`close`/`focus`/`blur`, and rAF-throttled since `scroll` fires
  far faster than layout needs to be re-measured.
- MECHANISM (keyboard, ArrowLeft/ArrowRight regardless of orientation):
  `ui/carousel.js` binds `ArrowLeft`/`ArrowRight` to prev/next within
  `[data-gsxui-carousel]`, mirroring shadcn's own `onKeyDownCapture` exactly
  — including the fact that it is hard-coded to `ArrowLeft`/`ArrowRight`
  UNCONDITIONALLY, never `ArrowUp`/`ArrowDown`, even for
  `orientation="vertical"` carousels (verified against `carousel.tsx`'s own
  `handleKeyDown`, which never branches on orientation).
- GAP (late-added carousels, module-init scan only): the module-level init
  loop (`gsxuiCarousel` handle attachment, initial disabled/index
  recompute, `ResizeObserver` registration, autoplay start) runs once over
  `document.querySelectorAll("[data-gsxui-carousel]")` at module load — the
  same one-time-scan shape `toggle-group.js`'s `normalize()` loop and
  `command.js`'s `filter()` loop already establish. A carousel added later
  via an HTMX swap after this module has already run is not picked up; the
  same accepted limitation those two modules' own init loops carry.
- Registry: `carousel.gsx` imports `ui/icon` (`CarouselPrevious`/
  `CarouselNext`'s `icon.ArrowLeft`/`icon.ArrowRight`) and composes `Button`,
  and `CarouselPrevious`/`CarouselNext`'s own screen-reader labels import
  `ui/i18n` (`i18n.T("Previous slide")`/`i18n.T("Next slide")`) —
  `registry.Deps("carousel") == ["button", "i18n", "icon"]`, pinned in
  `internal/registry/registry_test.go`. `HasJS("carousel")` is `true` — real
  new interactive JS (`ui/carousel.js`), unlike `sheet`/`alert-dialog`/
  `drawer`'s own JS-free reuse of `ui/dialog.js`.

## input-otp
- MECHANISM (stated plainly: ONE real input, not N inputs): the entire
  behavior contract is that there is exactly ONE actual `<input>` element
  (`data-gsxui-input-otp-input`), absolutely positioned to cover the whole
  slots row and made visually invisible with `opacity-0` (never
  `sr-only`/`hidden`/`display:none`, which would break focusability) while
  staying clickable (no `pointer-events-none`, kept `z-10` on top). It owns
  focus, caret, and paste. `InputOTPSlot` renders a purely presentational,
  empty `<div>` — every slot's character, `data-active` state, and
  fake-caret visibility are computed entirely by `ui/input-otp.js` from the
  real input's live `value` + `selectionStart`/`selectionEnd` on every
  `input`/`selectionchange`/`focus`/`blur` event. This is **not** N
  separate `<input>` elements with manual per-slot focus-advance-on-keypress
  JS — the common naive OTP reimplementation this port deliberately avoids.
  Native browser text editing (typing advances the cursor, Backspace
  deletes-and-moves-back, arrow keys move the selection) supplies
  focus-advance, backspace-across-slots, and arrow navigation entirely for
  free — `ui/input-otp.js` has zero per-slot keyboard handling. Paste needs
  no special-case code path either: it lands in the real input's `value`
  like any paste and is picked up by the ordinary `input`-event recompute
  (verified: paste fires a native `input` event with
  `inputType: "insertFromPaste"`, which the delegated `input` listener
  handles identically to typing, pattern filter included).
- ADAPT (DOM-order index stamping — a deliberate API departure from
  shadcn's own `InputOTPSlot(index)`): shadcn's `InputOTPSlot` takes an
  explicit `index` prop keying into React context's `slots[index]`; gsx has
  no equivalent shared context, and threading an explicit index through
  every call site is error-prone across `InputOTPSeparator`-split groups (a
  3-group layout needs indices `0,1 | 2,3 | 4,5` spanning group boundaries
  — easy to get wrong by hand if slots are ever reordered). `InputOTPSlot`
  takes **no index param at all**; `ui/input-otp.js` walks each root's
  slots (`querySelectorAll('[data-slot="input-otp-slot"]')`) in DOM order
  and stamps `data-index` positionally, idempotently, on first use (init
  scan, or the first `input`/click event to reach an as-yet-unstamped
  root) — the exact same "stamp source order once, JS-computed identity
  thereafter" idiom `command.js` already establishes for its own
  `data-gsxui-index` (`ui/command.js`'s `filter()`). Recompute itself
  doesn't strictly need the stamp (array position already equals slot
  index within a stable DOM), but the click-to-position handler does need
  a stable per-element identity to resolve "which index was clicked" — the
  stamp is the mechanism for that. This changes `InputOTPSlot`'s call
  signature from shadcn's own (`ui.InputOTPSlot()`, not
  `ui.InputOTPSlot(0)`) — a real, deliberate choice, not an oversight.
- DECISION (`data-gsxui-input-otp-pattern` is an UNANCHORED, per-character
  class — NOT shadcn's whole-string-anchored `REGEXP_ONLY_*` constants):
  `ui/input-otp.js` filters keystrokes (and pastes) by testing ONE
  character at a time against this pattern
  (`[...input.value].filter(c => re.test(c))`). shadcn's own exported
  patterns (e.g. `REGEXP_ONLY_DIGITS_AND_CHARS`,
  `^[0-9A-Za-z]*$`-shaped) are anchored to the WHOLE string for a different
  internal use inside the `input-otp` library; testing a single character
  against a `*`-quantified whole-string anchor would reject every
  non-empty character (a one-char string never satisfies `^...*$` the way
  one might assume from a naive per-character loop). `InputOTP` therefore
  documents — in `ui/input-otp.gsx`'s own doc comment and in
  `site/examples/inputotp/pattern.gsx` — that callers must pass a bare
  per-character class such as `[0-9]`, not `[0-9]*` or `^[0-9]*$`. The
  native HTML5 `pattern` attribute (whole-string-anchored, browser-native
  constraint validation) is a SEPARATE, independently-set attribute that
  still falls through via `attrs` unchanged — the pattern example sets
  both (`pattern="[0-9]*"` for native validity, `data-gsxui-input-otp-
  pattern="[0-9]"` for the live per-character filter) to make the split
  explicit. The pattern RegExp is constructed once per real input (cached
  in a `WeakMap`, not reconstructed every keystroke) and an invalid pattern
  source is caught so it degrades to "no filtering" instead of throwing on
  every `input` event.
- GAP (slots render EMPTY server-side, a first-paint divergence from
  shadcn): gsx has no client-side React context to pre-populate a slot's
  `char`/`isActive` from an initial `value` the way shadcn's SSR-capable
  React version can. Every `InputOTPSlot` renders inert
  (`data-active="false"`, no text, no caret) at server-render time
  regardless of the real input's initial `value` attribute — even a
  server-rendered pre-filled OTP (an initial-`value`-set adaptation of
  shadcn's `input-otp-controlled.tsx`, which itself doesn't translate
  directly since gsx has no two-way client↔server value binding without a
  page reload or HTMX round trip) would show empty slots for one frame
  until `ui/input-otp.js`'s own init scan populates every root present at
  parse time from the real input's actual value. This is a real, ledgered
  divergence, not an oversight — `TestInputOTPSlotNoCaretServerSide` in
  `ui/input-otp_test.go` pins the empty server render explicitly.
- ADAPT (does NOT compose `ui.Input`): the per-slot visual chrome (borders,
  `first:`/`last:` corner rounding, `data-[active=true]` ring) is different
  enough from `Input`'s own single-box recipe that composing would fight
  rather than help — the same reasoning `## sheet` gives for not composing
  `DialogContent`.
- Nova retarget (2026-07-24 controls source map, `## input-otp`, nova
  deltas table, `style-nova.css` lines 682-701): slot `size-8` (was
  new-york-v4's `h-9 w-9`), `shadow-xs` dropped (nova's shadow-presence
  drop, consistent with `input`/`checkbox`'s own nova entries),
  `first:rounded-l-lg`/`last:rounded-r-lg` (was `-md`, matches the global
  radius-scale bump), `ring-3` (was `ring-[3px]`, same value, Tailwind v4
  token spelling only). `data-[active=true]:z-10` is KEPT regardless of
  nova's own excerpt omitting it — functionally necessary (keeps the
  active ring from being occluded by a neighboring slot's border), judged
  a reference-sheet omission rather than a deliberate nova drop.
  `InputOTPGroup` adopts nova's NEW group-level `has-aria-invalid` ring
  block (`has-aria-invalid:ring-destructive/20
  dark:has-aria-invalid:ring-destructive/40 has-aria-invalid:border-
  destructive rounded-lg has-aria-invalid:ring-3`), entirely absent from
  new-york-v4's own `InputOTPGroup` (which only ever styles per-slot
  `aria-invalid:border-destructive`) — adopted as precedent-consistent
  (the destructive-ring-on-invalid color pattern already exists on
  `checkbox`/`radio`/`input`'s own `aria-invalid:ring-destructive*`), not a
  novel color introduction. `InputOTPSeparator` carries nova's
  `[&_svg:not([class*='size-'])]:size-4` safeguard, likely a no-op since
  `icon.Minus` already defaults to `size-4`, kept regardless per the map.
- `animate-caret-blink` needs no new CSS: `tw-animate-css` (already
  imported by both `assets/gsxui.css` and `web/site.css` via `@import
  "tw-animate-css"`) defines `--animate-caret-blink: caret-blink 1.25s
  ease-out infinite` plus the `@keyframes caret-blink` rule inside its own
  `@theme inline` block, and Tailwind v4's `--animate-*` theme namespace
  auto-generates the `animate-caret-blink` utility from that variable —
  the same mechanism that already makes `animate-pulse`/`animate-spin`
  work elsewhere in this codebase with no hand-authored keyframes. Verified
  by grep against `node_modules/tw-animate-css/dist/tw-animate.css`; no
  edit to either CSS file was needed.
- Registry: `input-otp.gsx` imports `ui/icon` (`InputOTPSeparator`'s
  `icon.Minus`) — `registry.Deps("input-otp") == ["icon"]`, pinned in
  `internal/registry/registry_test.go`. `HasJS("input-otp")` is `true`.

## sonner
- MECHANISM (server markup is the single source; the client CLONES it): the
  toast card is authored ONCE, server-side, as the `ui.Toast` component (the
  `<li data-gsxui-slot-toast data-gsxui-toast>` with type icon via
  `ui/icon`, aria, content, action/cancel, and close button). `ui.Toaster`
  ships six inert
  `<template data-gsxui-toast-template="TYPE">`s (default/success/info/
  warning/error/loading), one per type, each wrapping a placeholder
  `ui.Toast`. `ui/toaster.js` no longer builds card DOM from string
  concatenation — its `build()` **clones** the matching type's template
  content and fills/removes the dedicated `data-gsxui-toast-title`/
  `-description`/`-action`/`-cancel` parts, then owns the lifecycle (mount →
  stacking → dismiss timer → animated remove). This replaces the earlier
  first-client-constructed-DOM design: there is exactly one card code path
  (the Go component; the templates and every `ui.Toast` call render it),
  never a JS copy. Pinned by the `TestSonner*` render tests and the real
  browser lifecycle probes in `jstest/specs/sonner.spec.ts`.
- ADOPTION MECHANISM (this is what serves server-driven flashes): one
  document-level `MutationObserver` detects Toaster region replacement
  without polling, while one separately rebound region observer adopts every
  `li[data-gsxui-toast]` in the active region. Binding a region reconciles
  rows already present; subtree observation handles direct rows, rows inside
  an inserted wrapper/fragment, and descendants inserted into a wrapper
  later. Adoption assigns an id, reads `data-type` and optional
  `data-duration` (default `4000ms`, `loading` = `Infinity`), wires
  close/action/cancel + hover, and runs the enter animation. Consequence:
  **HTMX out-of-band swaps
  (`hx-swap-oob="beforeend:#gsxui-toaster"`), HTMX partial appends, and
  SSE-driven inserts all work with ZERO HTMX-specific code** — adoption only
  cares that a toast `<li>` appeared in the current region. This is the
  one-viewport-per-page server-flash model (a
  fixed `ui.Toaster` mounted once, appends flowing in from the server on full
  loads and partials alike). Explicit element-to-record ownership makes
  imperative insertion, reconciliation, and DOM moves idempotent. Imperative
  `show()` first resolves and binds one active region, then builds, owns,
  wires, and appends its row through that captured region identity. This
  ordering keeps same-turn server removal/replacement from disposing a new
  unconnected record during rebinding. Rebinding disconnects the old region
  observer, aborts its record listeners, clears timers/removal caps, removes
  stale targets, and adopts the replacement's rows once. A tracked fallback
  yields to a later server region by object identity, without adding a private
  DOM marker. The `<ol>` carries a stable `id="gsxui-toaster"`
  (caller-overridable via attrs) as the OOB/partial target.
- SYNTHESIZED STYLE (no Tailwind source upstream — the map IS the spec):
  shadcn's own `sonner.tsx` renders nothing but a re-themed `<Sonner>`
  passthrough; the toast library owns 100% of the toast DOM and ships its
  look from a **non-Tailwind** stylesheet (`sonner/dist/styles.css`) re-
  themed through four CSS custom properties. There is therefore no class
  string to transcribe. The CSS-only theme contract exposes explicit
  `toaster`, `toast`, icon/content/title/description/action/cancel/close,
  and close-icon slots. Foundation owns only the fixed overlapping stack
  mechanics; the default style owns card width, spacing, surfaces, border,
  typography, controls, transition, and shape. Type-tinted icons use the
  semantic `success`, `info`, `warning`, and `destructive` theme colors.
  None of sonner's `--normal-bg`/`--normal-text`/`--border-radius`
  indirection is reproduced.
- DECISION (type-tinted icons are a house choice, not new-york-v4's literal
  default): shadcn's own `sonner.tsx` does NOT pass `richColors`, so strict
  new-york-v4 parity would render monochrome icons. The tinted convention
  (success/info/warning/destructive) tracks ui.shadcn.com's live nova site and
  is more legible; a monochrome `text-foreground` alternative is equally
  defensible. Chosen deliberately per the brief, ledgered here.
- ICON SEAM GONE (WIN): because the card is now server markup, its icons are
  real `ui/icon` component calls (`icon.CircleCheck`/`Info`/`TriangleAlert`/
  `OctagonX`/`LoaderCircle` for the types, `icon.X` for close) — the earlier
  maintenance seam (five type glyphs + the close `x` hand-copied as literal
  SVG-path strings into `ui/toaster.js`, which would silently drift if
  `ui/icon` were regenerated from a newer Lucide) is deleted outright. The
  `GLYPHS`/`X_GLYPH`/`svg()`/`iconHTML()` helpers are gone; promise-morph
  swaps the icon by cloning the target type's template icon slot.
- BARREL-EXPORT PRECEDENT (first public imperative API): `ui/index.js` gains
  both `import "./toaster.js"` (side-effect: the declarative trigger + the
  window global) AND `export { toast } from "./toaster.js"`, so
  `import { toast } from "gsxui"` works for page authors. Dialog controls
  compose through DOM request events instead of an exported helper; `toast` is the first public
  imperative surface re-exported through the barrel. Because an inline
  `<script>` on a demo page cannot import the barrel, `ui/toaster.js` also
  attaches `window.gsxui = Object.assign(window.gsxui ?? {}, { toast })` —
  `site/examples/sonner/types.gsx`'s promise button uses
  `window.gsxui.toast.promise` (documented choice).
- ADAPT (declarative trigger for zero-JS pages): mirroring the
  `data-gsxui-dialog-trigger` idiom, a click-delegated
  `data-gsxui-toast="message"` (+ `-description`, `-type`, `-action` for the
  label) on any element calls the same internal `show()` the imperative API
  uses — the docs demos need no page-specific `<script>`. The `ui.Toast`
  card `<li>` ALSO carries `data-gsxui-toast` (an empty slot marker), so the
  delegated handler guards on a non-empty value — that guard is what stops a
  click INSIDE a toast from spawning a blank one.
- API-SURFACE (`ui.Toast` params match the JS opts): `ui.Toast(toastType,
  title, description, action, cancel, attrs)` — `toastType` because `type`
  is a Go keyword, empty normalising to `"default"`; `description`/`action`/
  `cancel` optional (empty string renders the part absent, mirroring
  `toast(msg, { description, action, cancel })`); a custom auto-dismiss is a
  `data-duration` attr passed through `attrs` (the observer reads it on
  adoption). Same one component backs both the templates and any inline
  static/flash render.
- STACKING/TIMERS (fresh design, no source to port): a plain array of toast
  records (`{id, el, type, duration, remaining, timer, startedAt, onAction,
  onCancel, controller, removeTimer}`) plus an explicit element-to-record
  ownership map, NOT sonner's own CSS-custom-property machine. Static
  presentation is themeable CSS through the slots above; JavaScript owns only
  live lifecycle geometry/state through inline `transform`, `opacity`,
  `z-index`, and `pointer-events`. At most `MAX_VISIBLE=3` show
  collapsed; each older toast peeks `COLLAPSE_PEEK=16px` up and shrinks
  `SCALE_STEP=0.05` per level via an inline `transform` recomputed per
  layout (`origin-bottom` keeps bottoms aligned, descending `z-index` paints
  the front on top); a 4th+ toast is hidden until a dismiss promotes it.
  Hovering any toast expands the whole stack (toasts separate upward by
  their measured `offsetHeight` + `EXPAND_GAP=14px`) AND pauses every timer
  (remaining-time resume on leave, debounced `HOVER_LEAVE_MS=80` so crossing
  a gap doesn't collapse). Default duration `4000ms`; a `loading` toast has
  `Infinity` until its promise settles. Enter/exit follow the house
  discrete-transition idiom adapted to a template-cloned node (set the closed
  visual state, force one frame, flip to open; exit reverses and removes on
  `transitionend`, capped at `600ms` — deliberately unlike dialog.js's
  finite-own-animation completion, because this cloned-node transition needs a
  transition clock). `toast.promise` MORPHS THE SAME NODE in place on settle
  (swap `data-type`, replace the icon slot with the target type's template
  icon, swap the title, restart the timer — no re-animation, no stack
  reflow) — a naive dismiss-old/spawn-new would visibly jump the stack.
- GAP (positions): v1 ships only the default `bottom-right` region. The
  other five sonner positions (`top-left`/`top-center`/`top-right`/
  `bottom-left`/`bottom-center`) are a real feature reduction, ledgered —
  none of the docs demos exercise anything but the default.
- GAP (swipe-dismiss): sonner is touch swipe-dismissible (drag past a
  threshold). gsxui v1 ships no gesture layer — dismissal is the close
  button, the action button, the auto-dismiss timer, or `toast.dismiss(id?)`.
- Registry: `toast.gsx` imports `ui/icon` (the `ui.Toast` card renders
  its type glyph and close `x` via `icon.*` calls) and `ui/i18n` (the close
  button's own aria-label) — `registry.Deps("toast")` is `["i18n", "icon"]`.
  `toaster.gsx` imports `ui/i18n` (the aria landmark's label) and composes
  `ui.Toast` — `registry.Deps("toaster")` is `["i18n", "toast"]`, and
  `Resolve(["toaster"])` is `["i18n", "icon", "toast", "toaster"]` — pinned
  in `internal/registry/registry_test.go`. `HasJS("toaster")` is `true`
  (`ui/toaster.js`); `HasJS("toast")` is `false`.

## resizable
- FIX (group orientation is `data-orientation`, issue #47): shadcn's group carries `aria-orientation`, which no role a plain `<div>` has allows (`aria-allowed-attr`). The group's layout keys off `data-orientation`; the handles keep `aria-orientation`, which `role="separator"` allows.
- ADAPT (handle `aria-orientation` inverted from the group's own
  `orientation`, forced by shadcn's own class string, not a gsxui choice):
  `orientation` on `ResizablePanelGroup`/`ResizableHandle` always names the
  GROUP's layout (`"horizontal"` = panels side-by-side, the default; the Go
  zero value `""` also means horizontal) — the caller never reasons about
  the handle's own inverted value. But `role="separator"`'s own
  `aria-orientation` names the SEPARATOR, and the divider between
  side-by-side panels is itself a VERTICAL line, so a horizontal group's
  handle carries `aria-orientation="vertical"` and a vertical group's
  handle carries `aria-orientation="horizontal"`. This is exactly what the
  handle's base (unmatched-variant) class `w-px` (a full-height, 1px-WIDE
  rule) versus its `aria-[orientation=horizontal]:h-px
  aria-[orientation=horizontal]:w-full` branch (a full-WIDTH, 1px-tall
  rule) encodes — see the 2026-07-24 tier4 source map's `## resizable` §3
  mapping table for the full derivation, independently corroborated there
  by the `[&[aria-orientation=horizontal]>div]:rotate-90` grip-rotation
  rule. `ResizableHandle` computes the inversion internally (see
  `ui/resizable.gsx`'s own package doc comment);
  `TestResizableHandleOrientationIsInverted` pins both directions.
- ADAPT (nova's empty pill grip, not new-york-v4's icon-in-a-box — source
  map `## resizable` §6, via the `registry/bases/base/ui/resizable.tsx`
  structure tiebreak): new-york-v4's `withHandle` renders a bordered `h-4
  w-3` box containing a `size-2.5` `GripVerticalIcon`; nova's own
  `.cn-resizable-handle-icon` rule (`@apply bg-border h-6 w-1 rounded-lg`)
  instead applies to a COMPLETELY EMPTY div — no icon glyph, no border, no
  box — which the map settled by reading `bases/base`'s actual markup
  (`<div className="cn-resizable-handle-icon z-10 flex shrink-0" />`),
  since nova's isolated CSS rule alone can't say what DOM it targets. Nova
  wins on visual disagreement (house rule), so this port renders exactly
  `<div class="z-10 flex shrink-0 h-6 w-1 rounded-lg bg-border"></div>` and
  drops the `GripVerticalIcon` import entirely — `registry.Deps
  ("resizable") == []`, pinned in `internal/registry/registry_test.go`, is
  a direct consequence of this ADAPT, not a coincidence.
- MECHANISM (sizes are server-rendered inline `flex`, not JS-computed;
  REWRITTEN by review round 2 — see the round 2 CRITICAL FIX entry below
  for the bug this replaces): react-resizable-panels sets pixel/percentage
  sizing imperatively after mount — `ResizablePanel`'s own upstream class
  string is empty (no `cn()` call at all, confirmed by the source map),
  because the library supplies 100% of its layout at runtime. gsxui has no
  client-side layout pass before first paint, so `ResizablePanel` instead
  renders `defaultSize` (a percentage string like `"50%"`, `""` meaning
  unset) as a real inline `style="flex: <n> 1 0px"` — `<n>` the numeric
  part of `defaultSize` (a proportional GROW weight), `1` shrink, and a
  `0px` LENGTH basis, not a percentage one (`TestResizablePanel
  DefaultSizeIsInlineFlexGrow`/`TestResizablePanelSizedPanelPinned`/
  `TestResizablePanelUnsizedPanelPinned` pin this, including the unsized
  `flex: 1 1 0px` equal-share case) — so the split is correct on first
  paint with JS disabled, REGARDLESS of whether the group's own main-axis
  size is definite (a percentage basis is not — see the round 2 FIX).
  `minSize`/`maxSize` don't constrain anything visually at rest, so
  they're stamped as `data-min-size`/`data-max-size` instead (present only
  when non-empty) and read only by `ui/resizable.js`'s drag/keyboard
  clamping.
- NEW (`min-w-0 min-h-0 overflow-hidden` on every panel, none of it in
  shadcn's source at all — REWRITTEN by review round 2, which also
  REMOVED the `grow-0`/`flex-1` class split round 1 added here; see the
  round 2 CRITICAL FIX entry below): `min-w-0 min-h-0` counters the
  flexbox default `min-width:auto`/`min-height:auto` floor (a flex item
  won't shrink below its content's intrinsic size otherwise, regardless of
  `flex-basis`/`flex-shrink`) along BOTH axes, since `ResizablePanel` has
  no `orientation` param of its own to know which axis matters — harmless
  on whichever axis doesn't apply. `overflow-hidden` matches
  ui.shadcn.com's own live-rendered panel (confirmed via CSSOM: `overflow:
  hidden` inline, alongside the same `min-width/height: 0` pair).
- GAP (`autoSaveId` dropped, `gsxui:change` instead): react-resizable-
  panels' own `autoSaveId` persists layout to `localStorage` internally,
  one more component silently owning storage — gsxui components take state
  as a parameter and emit events instead (house rule; see e.g. `## sheet`/
  `## select`'s own persistence GAPs). `ResizablePanelGroup` takes no
  `autoSaveId`; `ui/resizable.js` emits `gsxui:change` on the group
  (`{ sizes: [<percent number>, ...] }`, one entry per panel in DOM order)
  on drag end (`pointerup`/`pointercancel`/`lostpointercapture`) and on
  every keyboard commit — the caller owns persisting that however it wants
  (cookie, server round-trip, its own `localStorage` code), never gsxui
  itself. FIX (review round 1, MINOR item 5): `sizes` is normalized against
  the PANELS' OWN total (handle widths excluded) and rounded to 2 decimal
  places — the first version reported each panel's raw
  `panelSize/groupSize` fraction, which includes every handle's few px of
  width in the denominator (a two-panel group reported `[49.95, 49.95]`,
  not values summing to 100) and carried binary-float noise forever. A
  caller persisting this payload now gets clean numbers that actually sum
  to 100.
- GAP (collapsible panels): react-resizable-panels' `collapsible`/
  `collapsedSize` props have no port here — no docs demo in scope
  (`resizable-demo`/`-demo-with-handle`/`-handle`/`-vertical`) exercises
  either, same accepted-gap shape as `## carousel`'s own `loop`/`align`
  GAPs.
- GAP (imperative panel API): react-resizable-panels' ref-based imperative
  API (`panelRef.current.resize()`/`.collapse()`/`.expand()`/`.getSize()`)
  has no gsxui equivalent — `gsxuiCarousel`-style imperative handles exist
  for `## carousel` because its docs demo (`carousel-api.tsx`) needs one;
  no resizable demo in scope does. A caller needing imperative control can
  still write `flex-grow` on a panel directly (see the round 2 FIX below
  for why `flex-grow`, not `flex-basis`, is the live sizing knob as of
  this round) and dispatch its own `gsxui:change`-shaped event.
- ADAPT (keyboard step, `derived-not-read`): the source map's own
  `## resizable` §5 could not read react-resizable-panels' actual keyboard
  step size — the library is absent from the reference checkout entirely (no
  `node_modules`, confirmed by its own "Library presence check"). `10`
  percentage points per Arrow press (`ui/resizable.js`'s `STEP` constant)
  is therefore a gsxui-authored value, not a ported one; Home/End drive the
  panel BEFORE the handle to its `data-min-size`/`data-max-size` (or
  0%/100% when unset), both clamped by the OTHER panel's own min/max the
  same way a drag is.
- MECHANISM (two-panel resize, not whole-group redistribution): dragging or
  keying a handle shifts only its two immediate DOM siblings' `flex-grow`
  weight (`flex-basis` before review round 2 — see that round's CRITICAL
  FIX below) — every other panel in the group is untouched, matching a
  real splitter (and react-resizable-panels' own documented
  per-handle-pair resize model), not a redistribute-everything scheme.
  Since `prevSize + nextSize` (the two changed weights) is held exactly
  constant across a clamp (`nextSize = (prevStartPct + nextStartPct) -
  prevSize`), and every OTHER panel's own weight is left untouched, the
  group's TOTAL weight sum is also unchanged by any single commit — so a
  third panel's fractional share (`itsWeight / totalWeight`) and therefore
  its rendered pixel size is provably untouched by a neighbouring handle's
  drag, not just untouched in practice. `neighboursOf()` in
  `ui/resizable.js` resolves a handle's two panels via
  `previousElementSibling`/`nextElementSibling`, which stays correct even
  when a panel nests its OWN `ResizablePanelGroup` (the nested group's own
  handles/panels are one level deeper in the DOM, never siblings of the
  outer handle) — exercised by `site/examples/resizable/basic.gsx`'s nested
  vertical group inside its right panel.
- FIX (2026-07-24 review round 1, CRITICAL — SUPERSEDED by review round 2's
  flex-grow rewrite immediately below; kept here as the historical record):
  `flex-1` (`flex: 1 1 0%`) is grow AND shrink, not just shrink — a sized
  panel's inline `flex-basis` wins over the class's own basis component,
  but `flex-grow` survived unchallenged, so any leftover space in the group
  was still redistributed evenly across every panel regardless of its own
  `defaultSize`, silently discarding the server-rendered split the
  MECHANISM entry above promises. Not caught by any test or shipped
  example, because every shipped example's panels happen to sum their
  `defaultSize`s to 100% (no leftover space to misdistribute) — two panels
  both `defaultSize="20%"` in a 1000px group rendered 499.5px/499.5px, not
  the intended 200px/200px. Fixed (round 1): a panel with a non-empty
  `defaultSize` rendered `grow-0` instead of `flex-1` (grow suppressed;
  shrink stays at its CSS initial value of 1) — `flex-1` stayed exclusive
  to the unsized case. This also surfaced that a `<div>` whose OWN tag
  carries a conditional-attribute block — `ResizablePanel`'s `{ if
  minSize != "" {…} }` etc. — gets a different, but equally deterministic,
  gsx codegen attribute-emission order than a fully-static tag: `class`,
  then `style`, then the rest in source order, rather than strict source
  order throughout.
- FIX (2026-07-24 review round 2, CRITICAL — supersedes the `grow-0`/
  `flex-1` class split above entirely, not just its class names): round
  1's fix treated a SYMPTOM, not the actual bug. The deployed page showed
  the standalone `site/examples/resizable/vertical.gsx` example (a
  vertical group sized only by `min-h-[200px]`) completely unresponsive to
  drag — measured 25%/75% `flex-basis` panels rendering 72px/72px instead
  of the intended split. Root cause: a PERCENTAGE `flex-basis` cannot
  resolve against a flex container whose main-axis size is indefinite —
  `min-h-[...]` leaves height indefinite, so the percentage silently fails
  to apply, panels fall back to content height, and a drag that keeps
  rewriting a percentage that still can't resolve moves nothing. The
  horizontal examples only ever worked because `max-w-md` makes width
  definite — round 1's `grow-0`/`flex-1` split didn't touch this, it just
  happened not to matter for examples whose container size was already
  definite. Fixed: `ResizablePanel` now renders `style="flex: <n> 1 0px"`
  (`<n>` = the numeric part of `defaultSize`, or `1` when unset) — a
  proportional GROW weight against a `0px` LENGTH basis, which always
  resolves regardless of container definiteness. Verified live on the
  previously-broken page: `flex: 25 1 0px`/`flex: 75 1 0px` on the
  standalone vertical group renders exactly 49px/148px. `0%` is NOT a
  substitute for `0px` — same percentage-resolution failure, verified live
  (`flex: 25 1 0%` measured 85px/112px). This also converges ON the
  reference: ui.shadcn.com's own live-rendered panels carry `flex: 50 1
  0px`/`flex: 25 1 0px`, the identical `<n> 1 0px` shape, plus inline
  `min-height: 0px; max-height: 100%; height: auto; min-width: 0px;
  max-width: 100%; width: auto; overflow: hidden` (this port's own
  `min-w-0 min-h-0 overflow-hidden`, above, covers the parts of that list
  that matter for a flex child with no explicit max-size/height/width
  overrides). `ui/resizable.js`'s `applyDeltaPct` writes `style.flexGrow`,
  not `style.flexBasis`, to match, and every pixel-to-percentage
  conversion in that file now divides by the group's PANELS' own summed px
  size (`panelsTotalPx()`), not the group's full `clientWidth`/
  `clientHeight` — with a `0px` basis, grow only distributes space left
  over AFTER every handle's own rendered width/height, so the full group
  box overstates the denominator by exactly the handles' combined
  thickness. `TestResizablePanelDefaultSizeIsInlineFlexGrow`/
  `TestResizablePanelSizedPanelPinned`/`TestResizablePanelUnsizedPanelPinned`
  replace round 1's now-obsolete pins.
- ADAPT (resize cursor, review round 2 — an ADD to the pinned handle class
  string, not a substitution; the source-map-verbatim string itself is
  unchanged): neither new-york-v4's class string nor nova's CSS carries a
  cursor rule, confirmed directly and independently confirmed via CSSOM
  against ui.shadcn.com's own live stylesheets (no resize-cursor rule
  exists there either) — react-resizable-panels injects `cursor:
  col-resize`/`row-resize` onto the separator itself at DRAG TIME, from
  runtime JS this port doesn't have. `ResizableHandle` instead renders
  `cursor-col-resize` (group `orientation` horizontal or unset — the
  handle is the full-height VERTICAL rule, dragging moves the boundary
  left/right) or `cursor-row-resize` (group `orientation="vertical"` — the
  handle is the full-width HORIZONTAL rule, dragging moves it up/down)
  statically, keyed off the same `orientation` param the aria-inversion
  ADAPT above already uses. Deliberately better than the reference here,
  not just equivalent: a static class works before JS has loaded, where
  the library's own runtime injection would not. `shrink-0` is also added
  (the handle's `flex-grow: 0` is already its CSS initial value and needs
  no explicit class, but `flex-shrink` initial value is 1, so it needs an
  explicit `shrink-0` to stay pinned at its own size) — matches
  ui.shadcn.com's own live-rendered handle, which pins both
  `flex-grow: 0; flex-shrink: 0` inline. `TestResizableHandlePinnedHorizontal`/
  `TestResizableHandlePinnedVertical` (review round 1's own exact-match
  pins) now include both new tokens.
- GAP (no server-rendered `aria-value*`, review round 1 item 8): the
  handle's `aria-valuenow`/`aria-valuemin`/`aria-valuemax` are JS-only —
  set by `ui/resizable.js`'s module-init scan and re-synced on every
  drag/keyboard commit, never by `ResizableHandle` itself (which has no
  parameter carrying panel size/min/max to render them from in the first
  place). A `role="separator"` with `tabindex="0"` is therefore an
  incomplete WAI-ARIA "window splitter" until JS has run — a real, if
  narrow, no-JS accessibility gap, not just a progressive-enhancement nicety.
- FINDING (nested-group event bubbling, review round 1 item 7, ledger
  only): `emit()` dispatches `gsxui:change` with `bubbles: true` (see
  `ui/gsxui.js`), so a NESTED `ResizablePanelGroup`'s own `gsxui:change`
  also reaches any listener on an OUTER group it happens to sit inside
  (`site/examples/resizable/basic.gsx`'s right panel nests exactly this
  shape) — carrying the INNER group's `sizes` payload, not the outer's. A
  listener bound to the outer group must check `e.target` (or
  `e.target.closest("[data-gsxui-resizable]")`) against the group it
  actually cares about rather than assuming every `gsxui:change` reaching
  it describes its own panels. Not a bug — this is ordinary, expected DOM
  event bubbling, exactly as carousel/toggle-group's own delegated events
  behave — but easy to miss for a first-time caller of a nested group, so
  it's ledgered explicitly here rather than left implicit.
- Registry: `resizable.gsx` imports nothing from `ui/icon` and composes no
  other component (see the nova-pill ADAPT above) — `registry.Deps
  ("resizable")` is `[]`, pinned in `internal/registry/registry_test.go`.
  `HasJS("resizable")` is `true` (`ui/resizable.js`, exact-basename match)
  — real new interactive JS, since react-resizable-panels' own dist build
  was never read (absent from the checkout) and so has nothing to reuse.

## sidebar
- FIX (review round 1, CRITICAL — supersedes the task brief's own Sidebar
  signature, which had no `open` param): every state-driven visual in this
  component — gap width, container offcanvas slide, icon-collapsed sizing,
  `SidebarInset`'s `peer-data-[state=collapsed]:ml-2`, the rail cursor, and
  all eight `group-data-[collapsible=…]` consumers — roots at the DESKTOP
  ROOT div, never at `SidebarProvider`'s own wrapper (confirmed: nothing
  anywhere in this component reads `[data-slot=sidebar-wrapper]`'s own
  `data-state`). A `Sidebar` with no `open` parameter therefore had no way
  to EVER render collapsed — not a flash, a permanent bug:
  `SidebarProvider(false, …)` rendered a fully expanded sidebar
  unconditionally, and the first click/rail-press/Cmd+B had to fight past a
  wrongly-`"expanded"` `data-state` it was never told to start from
  (`sidebar.js`'s toggle reads the CURRENT `data-state` to decide the next
  one, so the first press was silently swallowed). `Sidebar` now takes
  `open bool` as its first parameter, the same value the caller already
  passes to `SidebarProvider` — the established house pattern for values
  React context would otherwise thread (see `## toggle-group`'s own GAP:
  "the caller, which already has the value in scope, passes it
  explicitly"). `data-state` renders from `open` directly; `data-
  collapsible` is the configured mode while collapsed, `""` while expanded
  — exactly the reference's own `state === "collapsed" ? collapsible : ""`
  ternary. This REMOVES the GAP an earlier draft of this ledger recorded
  here ("Sidebar's own desktop root always starts data-state=expanded") —
  there is no longer any such limitation.
- ADAPT (both trees, CSS-gated, not a runtime isMobile branch): shadcn's
  `Sidebar` swaps its entire subtree for a `Sheet` via a client-only
  `useIsMobile()` media-query hook — a server render cannot branch on
  viewport. This port renders BOTH trees unconditionally instead — the
  desktop `group peer hidden … md:block` tree and a mobile `Sheet` tree —
  and lets CSS decide which one is visible. `collapsible="none"` still
  short-circuits to the reference's single flat `div`, exactly once, no
  Sheet at all.
- FIX (review round 1, IMPORTANT 3 — mobile gate moved to the Sheet root):
  the `md:hidden` CSS-gating the mobile tree (a real ADAPT either way —
  upstream never needs this class, since it only ever renders one branch)
  originally lived on `SheetContent`'s own `<dialog>` class, where it lost
  a specificity fight against the dialog's own `open:flex` (compiled
  `:is([open],:popover-open,:open){display:flex}`, specificity `(0,2,0)`
  against `.md\:hidden`'s `(0,1,0)` — a media query adds no specificity):
  opening the sheet at a narrow viewport and resizing past `md` left BOTH
  trees visible at once. `md:hidden` now lives on the `Sheet` ROOT instead
  (`<Sheet class="md:hidden">`, composing down to a plain
  `class="contents md:hidden"` div with no `[open]`/`:popover-open`/`:open`
  pseudo-class ever matching it, so there is no fight to lose) — an
  ancestor `display:none` still hides a `<dialog>` promoted to the top
  layer via `showModal()` (top-layer promotion escapes stacking/overflow/
  clipping containment, not ordinary CSS box generation from an ancestor's
  own `display`), so this closes the bug outright rather than papering
  over the specificity war with `!important`.
- GAP (children renders TWICE — read before nesting `id`s): the direct,
  accepted cost of the dual-tree ADAPT above — every non-`"none"` `Sidebar`
  renders `children` once inside the mobile `Sheet` and once inside the
  desktop tree. Any `id` attribute anywhere inside a `Sidebar`'s children
  (or in `attrs` passed to `Sidebar`/`SidebarProvider` themselves, which
  forward onto both the `Sheet` root and the desktop `sidebar-container`)
  would be duplicated and the document invalid — use classes/`data-*`
  instead. Documented prominently in `ui/sidebar.gsx`'s own package doc
  comment, per the task brief's explicit instruction. `SidebarRail` is the
  one shadcn-block-standard child (every `registry/new-york-v4/blocks/
  sidebar-*` renders it as `Sidebar`'s own last child) this duplication
  actively breaks rather than merely risks — see the ADAPT below.
- ADAPT (review round 1, MINOR 6 — SidebarRail hidden inside the mobile
  tree): a rail placed as `Sidebar`'s child, matching every shadcn block's
  own convention, lands inside BOTH trees per the GAP above. Inside the
  mobile Sheet it has no desktop `group`/`peer` ancestor to react to, its
  click is a no-op (`sidebar.js`'s `isMobile()` check routes it to
  `openMobile()`, not `toggleDesktop()`), and its own `sm:flex` made it
  visibly overlay Sheet content between the `sm` and `md` breakpoints.
  `SidebarRail`'s class gains one additional token,
  `[[data-mobile]_&]:hidden` (the same ancestor-selector arbitrary-variant
  idiom its own pinned string already uses for the `data-side`/
  `data-state`/`data-collapsible` combinators), which unconditionally hides
  it under a `data-mobile` ancestor — compiled specificity `(0,2,0)` beats
  the plain `sm:flex` utility's `(0,1,0)` at every viewport, no
  `!important` needed.
- ADAPT (persistence is the consumer's, not shipped as a cookie): shadcn's
  own `SidebarProvider` writes a plain non-HttpOnly `sidebar_state` cookie
  on every `setOpen` call and reads it back via a Server Component —  one
  more gsxui component silently owning storage, the same house objection as
  `## resizable`'s own `autoSaveId` GAP and `## sheet`/`## select`'s own
  persistence GAPs. `SidebarProvider` instead takes `open bool` and stamps
  `data-state="expanded"|"collapsed"` server-side (no flash, no hydration
  step) with NO cookie/localStorage anywhere in the component; `ui/
  sidebar.js` only flips that `data-state` and emits `gsxui:change`
  (`{ open }`, via `ui/gsxui.js`'s shared `emit()`) — it never touches
  `document.cookie`. `site/examples/sidebar/persisted.gsx` is the shipped
  replacement for the cookie: a documented, copyable recipe pairing a
  plain `net/http` handler snippet (read `sidebar_state` into `open` before
  rendering `SidebarProvider`) with a target-guarded `gsxui:change`
  listener that writes the cookie back client-side — the SAME mechanism
  upstream bakes into the component, now explicit and swappable (a caller
  can use a Go session, Alpine, htmx, or nothing, instead).
- FIX (review round 1, IMPORTANT 2 — the persisted.gsx listener needed a
  target filter): `gsxui:change` is not sidebar-exclusive — `ui/tabs.js`,
  `ui/toggle.js`, `ui/toggle-group.js`, and `ui/resizable.js` all emit the
  same event name on their own roots. An earlier draft's `document`-level
  listener had no target check at all, so switching a tab or flipping any
  toggle ANYWHERE on a page that also has a persisted sidebar would
  overwrite the cookie with `sidebar_state=undefined` (`e.detail.open` is
  `undefined` on those other events' payload shapes). Fixed in both places
  the snippet appears (the doc comment and the live `<script>`) with
  `if (!e.target.matches?.('[data-slot="sidebar-wrapper"]')) return;`.
- MECHANISM (no context, pure CSS consumption — same shape as every other
  gsxui interactive component): `data-state`/`data-collapsible`/
  `data-variant`/`data-side` are stamped on the desktop root and consumed
  by descendants entirely through `group-data-*`/`peer-data-*` selectors,
  already pure CSS in the reference, so nothing needs Go-level threading.
  `SidebarTrigger`/`SidebarRail` resolve "the provider" from the DOM
  (`closest('[data-slot="sidebar-wrapper"]')`) at click time, not an
  imperative handle — matching `dialog.js`'s own proximity-wiring
  convention. The one gsxui-invented attribute, `data-gsxui-sidebar-
  collapsible` (the constant configured `collapsible` mode, stamped once,
  never itself toggled), exists because `data-collapsible` itself IS
  toggled between `""` and that mode by `sidebar.js`, mirroring the
  reference's own `state === "collapsed" ? collapsible : ""` ternary —
  without a separate place to remember the mode, a collapse→expand→
  collapse cycle would have nothing to restore `data-collapsible` to once
  it had been cleared to `""`.
- MECHANISM (review round 1, MINOR 5 — desktop-root selector narrowed):
  `sidebar.js`'s `desktopRootOf` was `[data-slot="sidebar"]:not([data-
  mobile])`, which also matches `collapsible="none"`'s flat div (same
  `data-slot="sidebar"`, no `data-mobile` either) — toggling against that
  div stamped `data-state`/`data-collapsible` on an element with no
  `group` class and no `group-data-*` consumer to react to it, a silent
  no-op with misleading DOM state left behind. Narrowed to
  `[data-slot="sidebar"].group`, which only the desktop tree's own root
  ever carries.
- MECHANISM (review round 1, MINOR 7 — Cmd/Ctrl+B no longer steals bold):
  the shortcut's own `keydown` handler now checks `e.target` against a
  small `isTypingTarget()` helper (`isContentEditable`, or an `INPUT`/
  `TEXTAREA`/`SELECT` tag) and bails before `preventDefault()`/toggling —
  Cmd/Ctrl+B is the universal "bold" chord in rich text editors, and the
  reference's own `SIDEBAR_KEYBOARD_SHORTCUT` listener has the identical
  hole, unfixed upstream.
- ADAPT (`TooltipProvider` dropped, correcting the source map's own
  dependency framing): the 2026-07-24 tier4 source map's `## sidebar`
  lists `Tooltip`+`TooltipContent`+`TooltipProvider`+`TooltipTrigger` as
  gsxui dependencies, but `ui/tooltip.gsx` never ports `TooltipProvider` at
  all (see this file's own `## tooltip` GAP: "shared delayDuration/
  skip-delay-group machinery … is not ported"). `SidebarProvider` does NOT
  wrap `children` in a `TooltipProvider` call — there is nothing in gsxui
  to wrap them in. Flagged here per this task's own instruction to report
  (not silently diverge from) a source-map claim that turns out wrong.
- MECHANISM (`SidebarMenuButton`'s tooltip, no `asChild`/no `side` param):
  the reference wraps `<TooltipTrigger asChild>{button}</TooltipTrigger>`;
  gsxui has no `asChild`, so — same button-in-button HTML trap as
  `DialogTrigger`/`SheetTrigger` (`## dialog` FINDING) — `data-gsxui-
  tooltip-trigger` goes directly on the rendered element itself (the
  `<button>`, or the `<a>` in href mode), no nested
  `ui.TooltipTrigger`, per `ui.Tooltip`'s own documented idiom. The
  reference's `side="right"` override has no gsxui equivalent at all
  (`ui.TooltipContent` always anchors above the trigger, no side/align
  params — `## tooltip`'s own NOTE); collapsed-AND-desktop-only gating
  (`hidden={state !== "collapsed" || isMobile}`) has no `state`/`isMobile`
  param to read either, so it is reproduced in pure CSS instead —
  `TooltipContent` gets `hidden group-data-[collapsible=icon]:block`,
  which only matches while an ancestor `.group` carries
  `data-collapsible="icon"`. Per this component's own dual-tree ADAPT
  above, that is true for the DESKTOP copy of a `SidebarMenuButton` when
  the sidebar is icon-collapsed, and never true for the MOBILE Sheet
  copy (whose ancestor chain carries no `data-collapsible` at all) —
  mobile suppression falls out for free, no separate `isMobile` check
  needed.
- ADAPT (nova metric deltas, 2026-07-24 tier4 source map `## sidebar` §6):
  `SidebarContent`/`SidebarMenu` both drop new-york-v4's `gap-2`/`gap-1`
  for nova's `gap-0`; `SidebarContent` additionally adds nova's `no-
  scrollbar` (matching `## carousel`/`## input-otp`'s own scrollbar-hiding
  convention). Nova's `sidebar-inner` border→ring swap
  (`rounded-lg ring-1 ring-sidebar-border` replacing `rounded-lg border
  border-sidebar-border`) is NOT adopted — house standing exception, kept
  `border` verbatim. Every other nova `.cn-sidebar-*` rule the source map's
  own §6 catalogued is class-list reshuffling around the same bucket, not a
  metric change (`data-active:` bare-boolean spelling vs. new-york-v4's
  `data-[active=true]:` bracket form is `.cn-*`-family authoring style, not
  a value difference — kept new-york-v4's bracket form, this codebase's
  existing convention) — new-york-v4's fuller selector set (e.g.
  `SidebarGroupLabel`'s `flex shrink-0 items-center outline-hidden [&>svg]:
  shrink-0`, dropped in nova's own quoted rule) is kept as the base
  throughout, per the source map's own recommendation.
- ADAPT (`asChild` dropped throughout): `SidebarGroupLabel`/
  `SidebarGroupAction`/`SidebarMenuSubButton`'s Radix `Slot`-based
  `asChild` polymorphism has no gsxui equivalent (no dynamic tag) — each
  always renders its own tag (`div`/`button`/`a` respectively), same
  narrow gap as button's/item's own `asChild` entries. `SidebarMenuButton`
  follows `## button`: ported as a named `href` param rendering `<a>` — the reference's dominant `<SidebarMenuButton asChild>
  <a href>` composition — plus `disabled`, which like Button always forces
  a real `disabled` `<button>` (an `aria-disabled` anchor still navigates
  on Enter). The active anchor adds `aria-current="page"` (PaginationLink's
  precedent; upstream stamps only `data-active`).
- NOTE (`type="button"` added to every native button this component
  renders): the reference's own `Comp = asChild ? Slot.Root : "button"`
  branches never set an explicit `type` prop — a plain native `"button"`
  tag with no `type` defaults to `type="submit"` inside an ambient `<form>`
  (unlike a Radix `Primitive.button`, which sets `type="button"`
  internally). `SidebarGroupAction`/`SidebarMenuButton`/`SidebarMenuAction`/
  `SidebarRail` all add `type="button"` explicitly, matching this
  codebase's existing house convention for every other native button
  (`ToggleGroupItem`, `DialogTrigger`, etc.) rather than porting a latent
  upstream form-submit footgun.
- NOTE (`SidebarMenuSkeleton`'s random width, server-computed once per
  render): the reference computes a 50–90% random width via
  `React.useMemo(() => …, [])` — fixed once per mount, never re-randomized.
  gsx has no client-side "compute once at mount" equivalent for a
  server-rendered page (the source map's own §2 entry flags this as an
  open design decision, not resolved there) — this port computes the width
  server-side with `math/rand`, once per render call, which stays fixed for
  the page's lifetime exactly like `useMemo(() => …, [])` does, and (a
  difference worth naming) varies independently between multiple
  `SidebarMenuSkeleton` instances on the same page, matching upstream's own
  per-instance `useMemo` behavior.
- Registry: `sidebar.gsx` imports `ui/icon` (`SidebarTrigger`'s
  `PanelLeft`) and `ui/i18n` (`Sidebar`'s own mobile title/description,
  `SidebarTrigger`'s label), and composes `ui.Button` (`SidebarTrigger`),
  `ui.Input` (`SidebarInput`), `ui.Separator` (`SidebarSeparator`),
  `ui.Sheet`/`SheetContent`/`SheetHeader`/`SheetTitle`/`SheetDescription`
  (`Sidebar`'s own mobile tree), `ui.Skeleton` (`SidebarMenuSkeleton`), and
  `ui.Tooltip`/`TooltipContent` (`SidebarMenuButton`'s tooltip branch)
  directly — flat package intra-package edges, same declIndex-resolved
  shape as `## combobox`'s own deps. `registry.Deps("sidebar")` is
  `[button i18n icon input separator sheet skeleton tooltip]`, pinned in
  `internal/registry/registry_test.go`; transitively through `sheet`'s own
  `dialog` dep,
  `registry.Resolve(["sidebar"])` also pulls in `dialog` (which is what
  vendors `ui/dialog.js` for the mobile Sheet tree, alongside `ui/
  sidebar.js` itself — `HasJS("sidebar")` is `true`).
- LEDGER (review round 2, MINOR — inverted bool default, accepted): `##
  dialog`'s own CONVENTION entry says "name parameters so the zero value is
  the shadcn default" (bools invert so Go's zero value, `false`, matches
  upstream's own default). `SidebarProvider(open bool, …)`/`Sidebar(open
  bool, …)` break that convention — shadcn's own `defaultOpen` is `true`
  (an uncontrolled sidebar starts EXPANDED), so the Go zero value (`open ==
  false`) renders COLLAPSED, the opposite of upstream's default. This was
  not caught by the convention because `open` isn't a new parameter with a
  free naming choice: review round 1's own CRITICAL fix (see this section's
  first entry) added it specifically to match the value the caller ALREADY
  passes to `SidebarProvider` one level up — inverting it to `collapsed
  bool` here would desync the two call sites' own params (a caller would
  pass `open` to one and `!collapsed` to the other) for zero-value-parity
  gain. Every shipped example passes `open` explicitly (no example relies
  on the zero value), so the divergence is silent for all of this port's
  own code; it would only surface for a NEW caller who calls
  `SidebarProvider(false, …)`/`Sidebar(false, …)`-by-omission expecting
  upstream's expanded default. Accepted as-is — renaming now would cost
  more (desyncing the two already-matched params) than the divergence it
  fixes; not ledgered until this round.
- FIX (2026-10-19 parity audit, all 8 styles): the active-menu-button
  sibling colour on `sidebar-menu-badge` and on `sidebar-menu-action`'s
  show-on-hover reveal was `text-sidebar-primary-foreground`; upstream's is
  `text-sidebar-accent-foreground`. Both upstream trees agree —
  `apps/v4/registry/styles/style-<style>.css`'s `.cn-sidebar-menu-badge`
  (`peer-data-active/menu-button:text-sidebar-accent-foreground`, identical
  in all 8 styles), `apps/v4/registry/bases/radix/ui/sidebar.tsx`'s
  `SidebarMenuAction` showOnHover branch (same utility), and
  `apps/v4/registry/new-york-v4/ui/sidebar.tsx`'s `SidebarMenuBadge`
  (`peer-data-[active=true]/menu-button:text-sidebar-accent-foreground`).
  It rendered wrong, not merely off-token: an active menu button paints
  `bg-sidebar-accent`, so in light mode the badge drew
  `--sidebar-primary-foreground` (oklch 0.985) on `--sidebar-accent`
  (oklch 0.97) — near-invisible, where upstream's
  `--sidebar-accent-foreground` is oklch 0.205. Dark mode was unaffected
  (both tokens are 0.985 there), which is why it survived review. The same
  wrong token was also hardcoded in `port.slotOverrides`' `cn-sidebar-menu-
  action` `extra` list (`internal/stylegen/port/mapping.go`), copied
  "verbatim" out of nova's sheet — fixed there too, so a re-port cannot
  reintroduce it. The sibling `:hover~&` variant in the same two rules
  already used `accent-foreground`; only the `[data-active]~&` variants
  were wrong.

- FIX (`SidebarMenuButton` size metrics in luma/maia/sera, 2026-12-14 — a real
  drift, not a ledgered divergence): all 8 `registry/styles/*/sidebar.css`
  carried the SAME three heights on `.gsxui-recipe-sidebar-menu-button` —
  `h-8`, `data-[size=sm]:h-7`, `data-[size=lg]:h-12` — which are
  `registry/new-york-v4/ui/sidebar.tsx`'s own cva `size` map verbatim
  (`default: "h-8 text-sm"`, `sm: "h-7 text-xs"`,
  `lg: "h-12 text-sm group-data-[collapsible=icon]:p-0!"`), not the per-style
  sheets' own figures. Upstream's sheets split on this axis:
  `.cn-sidebar-menu-button-size-{default,sm,lg}` is `h-8`/`h-7`/`h-12` in
  lyra/mira/nova/rhea/vega but `h-9`/`h-8`/`h-14` in luma/maia/sera — the three
  roomier styles, which also agree with each other on every other sidebar
  metric. Every luma, maia and sera sidebar row therefore rendered one density
  step tighter than upstream at ALL THREE sizes (2rem/1.75rem/3rem instead of
  2.25rem/2rem/3.5rem), the default size included, so a plain
  `SidebarMenuButton` in those three styles was 4px short. Corrected in those
  three sheets only; the other five already matched. Checked alongside and
  needing no change: the accompanying `text-*` tokens (upstream's per-style
  `text-sm`/`text-xs` already agree with each sheet's own base `text-*` plus
  this port's `data-[size=sm]:text-xs`), and `.cn-sidebar-menu-sub-button`'s own
  size rules, which are `h-7` in all 8 upstream styles and match here.
  `ui/sidebar.gsx` is unchanged because nova — `stylegen.DefaultStyle` — is one
  of the five that already matched, which is also why no amount of looking at
  the shipped default style could have surfaced this. Per `## upstream style
  pin`'s standing rule that `new-york-v4`'s legacy class lists are NOT the
  presentation reference (`bases/*/ui/*.tsx` carry only `cn-*` markers), the
  sheets win. Found by the vary-across-styles sweep described in that section's
  2026-12-14 VERIFIED entry; invisible to the by-name and variant-agnostic
  passes, which compare one style at a time and so cannot see that a per-style
  axis has collapsed onto a single carried value.
- NOTE (rhea's `hsl()`-wrapped outline shadow is deliberately not followed,
  2026-12-14): `style-rhea.css`'s `.cn-sidebar-menu-button-variant-outline`
  reads `shadow-[0_0_0_1px_hsl(var(--sidebar-border))]` and
  `hover:shadow-[0_0_0_1px_hsl(var(--sidebar-accent))]`, where all 7 other
  sheets and `new-york-v4/ui/sidebar.tsx` itself use the bare
  `shadow-[0_0_0_1px_var(--sidebar-border)]` form this port carries in all 8.
  The `hsl()` wrapper is a Tailwind-v3-era artifact: `--sidebar-border` is an
  `oklch()` value in every v4 theme (`assets/css/themes/default.css` included),
  so `hsl(oklch(…))` is invalid and the declaration is dropped by the parser —
  following rhea here would REMOVE the outline variant's 1px ring rather than
  match it. Kept as-is; this is an upstream bug in one sheet, not drift.

## chart
- ADAPT (engine substitution, credited, pinned SHA): shadcn's `chart.tsx` is
  a themed shell around Recharts — two of its six exports are literal
  re-exports — and gsxui's copy-in vendoring model cannot vendor an npm
  dependency. The engine is templui/shadcn-templ v2's server model builder
  (`registry/canonical/chart.gsx`) plus its single vendored client renderer
  (`ui/chart.render.js`, ported from templui's `chart.js`), pinned at
  `github.com/templui/templui@9ec720c03909` (MIT), credited in `NOTICE.md`.
- MECHANISM (ctx-threaded model builder; flat `ChartModel`; server-rendered
  legend + hidden tooltip template): each root (`BarChart`/`LineChart`/
  `AreaChart`/`PieChart`/`RadarChart`/`RadialBarChart`) seeds a `*chartState`
  collector into `context.Context`; registering children (`ChartXAxis`,
  `ChartBar`, `ChartDefs`, …) mutate it from their own `component` body (a
  bare Go-statement block, no markup — see the ADAPT entry below for the
  tag-based shape), and the root serializes it after children render into
  one `<script type="application/json" data-gsxui-chart-model>`. `ChartModel` is a byte-faithful,
  field-for-field port of templui's own flat `Model` struct (`chart.templ:
  1645`) — an earlier draft nested it around a raw `Data` field; reverted to
  the flat shape once Task 5's renderer turned out to read templui's flat
  fields directly, not a nested one. `ChartLegend` renders real server-side
  markup (`ChartLegendContent`). `ChartTooltip`'s chrome was specified to
  travel as a compiled recipe class string inside that same JSON
  (`ChartTooltipModel.TooltipClass`); `checkShapeCoverage` structurally
  rejects a recipe-accessor call made from plain Go code (`buildChartModel`
  is not a component body), leaving no non-hack route to populate it. The
  owner ruling (recorded as this file's own addendum in
  `docs/superpowers/specs/2026-08-14-chart-component-design.md`) replaced
  the mechanism instead: `ChartTooltipTemplate` renders the tooltip's chrome
  as a real, hidden, server-rendered `<template>` carrying `class={
  chart.Tooltip() }` in genuine markup, and `ui/chart.render.js` reads those
  class strings off the template's own DOM rather than typing or receiving
  them as a JSON string.
- ADAPT (container recipe adds `min-h-0`, deliberate deviation from
  upstream's Container class): `.gsxui-recipe-chart` is `flex aspect-video
  justify-center text-xs min-h-0` in all 8 style packs. Flex items default
  to `min-height: auto`, and `ui/chart.render.js` re-measures
  `panel.clientHeight` on every entrance-animation frame, so a chart in a
  narrow flex column (the theme-preview gallery card first exposed it) grew
  unboundedly frame over frame without the override. Upstream templui
  carries the identical defect, unexercised there only because it never
  ships a narrow-container demo.
- FIX (gradient defs read PascalCase keys off lowercase JSON — inherited
  templui bug, fixed): `ui/chart.render.js`'s gradient-emitting code read
  `g.ID`/`g.X1`/`g.Y1`/`g.X2`/`g.Y2` against a `JSON.parse`d model whose Go
  `json` tags are lowercase (`id`/`x1`/`y1`/`x2`/`y2`), so every
  `<linearGradient>` id resolved to the literal string `"...-undefined"`,
  colliding across gradients and breaking every `url(#…)` fill reference —
  silently broken since the renderer shipped, first exercised by
  `site/examples/chart/area.gsx` and caught by the duplicate-id invariant
  spec. Fixed to read the lowercase keys. Upstream templui's own
  `chart.js:567` carries the same bug, unfixed there.
- GAP (unported closures; interactive demo variants simplified to static):
  `Formatter`/`LabelFormatter`/`TickFormatter` (Recharts render-prop
  closures, cannot cross the JSON boundary), `ChartPolarAngleAxis`'s `Tick`
  closure, and upstream's `TooltipModel.Rows` field (precomputed per-row
  formatted tooltip text, itself closure-derived) are not ported — the
  model carries raw values/labels instead. `Label`/`LabelList`/`Cell`
  render props and shadcn's interactive demo controls (bar-interactive's
  time-range `Select`, the demo-card's range/month/series toggle wiring)
  are unported; the six shipped examples (`site/examples/chart/{basic,area,
  line,pie,radar,radial}.gsx`) use static compositions instead.
- GAP (`BarChart` `layout:"vertical"` unported): `ChartModel.Layout`
  (`registry/canonical/chart.gsx`) always marshals absent — no `BarChart`/
  `LineChart`/`AreaChart` tag param can set it, unlike upstream's `Layout`
  prop, which swaps the axes and draws bars horizontally. Backs two of
  shadcn's own bar demos (`bar-horizontal`, `bar-mixed`); gsxui has no
  equivalent of either.
- GAP (`accessibilityLayer` opt-out unported): `ChartModel.AccessibilityLayer`
  exists and `ui/chart.render.js` reads it (the Recharts keyboard layer —
  `role="application"`, arrow-key/Enter tooltip interaction), but no
  `BarChart`/`LineChart`/`AreaChart` tag param can ever set it to `true`,
  and Go's zero value marshals `omitempty`-absent, which the renderer reads
  as "layer on" (`m.accessibilityLayer !== false`) — Recharts' own default.
  The gap is the opt-OUT: a gsxui chart can never render with
  `accessibilityLayer={false}` the way an upstream chart can.
- ADAPT (tag-based API, default-false booleans, owner ruling): the shipped
  options-struct/function-call surface (`ui.BarChart(data, opts,
  gsx.Fragment(ui.ChartCartesianGrid(&ui.ChartCartesianGridOptions{...}),
  ...), attrs)`) was rejected post-ship. Every chart root and child
  (`BarChart`/`LineChart`/`AreaChart`/`PieChart`/`RadarChart`/
  `RadialBarChart`, `ChartCartesianGrid`/`ChartXAxis`/`ChartYAxis`/
  `ChartTooltip`/`ChartLegend`/`ChartBar`/`ChartLine`/`ChartArea`/
  `ChartPie`/`ChartRadar`/`ChartRadialBar`/`ChartPolarGrid`/
  `ChartPolarAngleAxis`/`ChartPolarRadiusAxis`/`ChartDefs`/
  `ChartLinearGradient`) is now a real `component` with flat typed params,
  usable as an HTML tag (`<ui.AreaChart data={data} marginLeft={12}>`).
  `ChartBool`/`ChartFloat` and every public `*Options` struct are deleted
  (pre-release, no compatibility shims); margins are flat `marginTop`/
  `marginRight`/`marginBottom`/`marginLeft` params that replace Recharts'
  own 5/5/5/5 default AS A SET the moment any one of the four is
  customized, matching Recharts' own margin prop exactly (`chartMarginOf`;
  an earlier draft defaulted each side independently, a real 5px parity
  regression on `area.gsx`/`line.gsx`'s own `marginLeft`/`marginRight`-only
  calls, caught in review before it shipped); curve is a flat `curve`
  string param ("natural"/"linear"/"step"; empty is Recharts' own "linear"
  default, unchanged). `ChartLinearGradient` takes real SVG `<stop>`
  markup children instead of a `gsx.Raw` string.
  Every option that used to default to Recharts' own `true` through a nil
  `*bool` (`ChartCartesianGrid`'s `horizontal`/`vertical`,
  `ChartTooltip`'s `cursor`, `ChartPolarGrid`'s `radialLines`, `ChartPie`'s
  `labelLine`) now defaults `false`, gsxui's own convention: **every
  boolean prop defaults false, enabling is explicit.** This deliberately
  diverges from Recharts' own default-true for these five — shadcn's own
  demos pass an explicit `false` for nearly all of them anyway (only
  `ChartPolarGrid`'s `radialLines` and `ChartPie`'s `labelLine` are
  shadcn-demo default-true survivors, and `labelLine` is inert without an
  accompanying `label`, so it changes no shipped pixel either way) — so a
  bare tag renders the shadcn demo look directly, without a caller having
  to spell out `false` for what was already off in practice. Every shipped
  example (`site/examples/chart/*.gsx`) passes the booleans it actually
  wants explicit (e.g. `<ui.ChartCartesianGrid horizontal/>`,
  `<ui.ChartPolarGrid radialLines/>`), matching upstream's own shadcn demo
  pixel-for-pixel.
  Two option shapes that used a meaningful-zero `*float64`/`*int` pointer
  (`ChartRadar`'s `fillOpacity`, `RadialBarChart`'s end angle,
  `ChartTooltip`'s `defaultIndex`) become flat numeric params with the same
  zero-sentinel convention this file already used for `MinTickGap`/
  `TickCount`/Area's own `fillOpacity`: zero means "not customized," so a
  literal zero value (fully transparent radar fill, a 0° radial sweep) is
  no longer expressible — an edge case no shipped demo exercises.
  `ChartTooltip.defaultIndex` additionally gets a `hasDefaultIndex bool`
  gate (int 0 is a legitimate index, so it cannot double as its own
  "unset" sentinel); `ChartPie`'s `Label` becomes a `label bool` +
  `labelFill string` pair the same way.

## internal messages (`i18n.T`)

- RULE: any English string a component writes itself on an element or text node is written as `i18n.T("...")`, with the English text as the message id. That includes defaults authored before `{ attrs... }` (`Spinner`'s label, the `Pagination`/`Breadcrumb` nav labels, `SidebarRail`, `Carousel`'s `aria-roledescription`): a caller can still replace them, and the translator sees them when no caller does (#44). Caller text never passes through `T`. `ui/i18n_test.go` enforces it: `TestSweptMessagesOnlyAppearInsideT` for the swept table and `TestOverridableMessagesPrecedeAttrs` for the defaults that must stay overridable.
- MECHANISM: `i18n.T` is `type T string` in `ui/i18n/i18n.go`, a leaf directory package vendored like `ui/icon`. It is a separate package because gsx compiles a registered renderer in as an import from every generated component file, and the translator must name `T`, so a `T` in package `ui` would be an import cycle. It renders as written until the consuming module registers a renderer in its `gsx.toml` (`"<module>/<ui>/i18n.T" = "<module>/<ui>/i18n.Translate"`), with the translator beside the type, per gsx's translation-keys pattern. Renderers bind at `gsx generate` in the consuming module, so translation reaches vendored components only; a direct import of `github.com/gsxhq/gsxui/ui` uses the committed `.x.go` and renders English. No context value, no label props.
- Registry: `registry.Helpers()` lists it; `Components()` does not. Every component that writes `i18n.T(...)` depends on `i18n`, derived from the `ui/i18n` import like `ui/icon`, so `gsxui add <component>` vendors it.
- GAP: `toaster.js`'s fallback region, created only when no `ui.Toaster` is mounted, keeps an English `aria-label`.

## rtl

- MECHANISM: RTL is a project-level opt-in, `"rtl": true` in `gsxui.json` (`gsxui init --rtl`), mirroring shadcn's `components.json`. The registry stays physical. `internal/rtl` carries upstream's class table from `packages/shadcn/src/utils/transformers/transform-rtl.ts` at the pinned commit (the same pin as `registry/styles/*/*.css` headers) and rewrites class literals in vendored `.gsx` and `@apply` lists in vendored `style.css` at `gsxui add`, `gsxui apply`, and `gsxui migrate rtl` (in place, edits preserved, idempotent). `site/uirtl/` is stylegen's transformed copy of `ui/` for the site's RTL demos, as upstream's `ui-rtl` is for theirs.
- ADAPT (side stays physical in full): upstream skips only positioning prefixes inside `data-[side=left|right]` variants and still maps `border-r` to `border-e`. gsxui leaves every token in a side-keyed arm or variant untouched (`switch side` arms in Sheet, `switch direction` arms in Drawer, `[data-side=…]` selectors in Sidebar, and Drawer's `data-[vaul-drawer-direction=…]` variants), per the physical-side ruling `jstest/specs/rtl.spec.ts` pins.
- ADAPT (no `side` prop rewrite): upstream maps `side="left"` to `inline-start` for Base UI menu sub-content; gsxui's floating positioning resolves placement per direction in JS, so `side` values are unchanged.
- ADAPT (`origin-*`): `origin-top-start` and siblings are not Tailwind utilities; `assets/css/foundation.css` defines them with `:dir()`.
- GAP: tw-animate-css's minified build drops a descendant space in sized logical slides (`slide-in-from-start-2`), Wombosvideo/tw-animate-css#67; gsxui emits none, callers writing their own must pass `dir` to the element.

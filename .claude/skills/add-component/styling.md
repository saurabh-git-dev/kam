# Styling rules

The rules every component and screen of the web app follows. They are numbered so a review can name one.

Each rule says how it is checked: **test** (a guard test fails), **lint** (oxlint fails), **review** (checked by eye and in the component page).

## A. Tokens

- **R1** Every colour, size, radius, shadow, space, font and duration comes from a token in `tokens.css`. No hex, rgb, px or arbitrary Tailwind values (`text-[13px]`, `bg-[#fff]`) anywhere else. *test*
- **R2** Tailwind's own palette, radii and text sizes are switched off (`--color-*: initial`, `--radius-*: initial`, `--text-*: initial`). Only kam's tokens exist as classes, and an unknown class is an error. *lint*
- **R3** Colours are named by role, never by hue: `bg`, `panel`, `sub`, `hover`, `line`, `line-strong`, `ink`, `muted`, `accent`, `accent-soft`, `ok`, `warn`, `bad`, plus the status and label colours. No screen says `indigo` or `gray-500`. *test*
- **R4** Theme, density and text size change only through attributes on `<html>` (`data-theme`, `data-density`, `data-size`). Components never branch on them in code. *review*
- **R5** The accent is the workspace's brand colour, and there is no personal accent. Its soft and hover shades are computed from it, and the colour is refused if text on it fails contrast (R33). *test*
  - **The seed:** the admin picks one colour, either a suggestion taken from the logo or any colour. It is stored as `instance_settings.brand_color`. Nobody else can change it.
  - **kam's own marks are fixed:** the helmet, wordmark, favicon, Pilot and mascot are always royal blue (`#2F54D8`, with `#7A95FF` on dark pages) and never follow the accent. A workspace's uploaded logo is shown as it is.
  - **Two roles:** `brand` is the seed exactly as given, used only for marks where contrast doesn't matter (the workspace's own logo, the selected bar). `accent` is computed, and is used for text, buttons, links and focus rings.
  - **Computing the accent:** work in OKLCH (a colour space where equal steps look equal) and keep the seed's hue.
    - Light theme: the lightest tone at or below the seed with 4.5:1 for white text on it.
    - Dark theme: chroma × 0.8, and a lightness of at least 0.70, raised until 4.5:1 on the dark page and for dark text on it.
    - A neutral seed (chroma under 0.03) gives near-white in dark mode.
    - Chroma is lowered until the colour fits in sRGB (the colours a normal screen can show).
    - Soft, hover and logo-K tones come from the same hue at fixed lightness.
  - **Checks:** a hue near red, amber or green warns that it will look like an error, a warning or "done". A logo with too little contrast on the dark page asks for a dark variant. One function in `ui/src/shared/lib/brand.ts` does all of this, and a test sweeps every hue and chroma in both themes (R33).

## B. Scales

- **R6** Six text sizes: `xs` 12, `sm` 13 (the default), `md` 14, `lg` 16, `xl` 20, `2xl` 28. All of them move with the person's text size. *test*
- **R7** Three weights: 400, 500, 600. Manrope 800 is used only for the wordmark, page titles and section headings; Inter for everything else. *test*
- **R8** Four radii: `r1` 4 (kbd, checkbox), `r2` 6 (controls, chips), `r3` 8 (cards, inputs, sections), `r4` 12 (popovers, dialogs, panels). A full round is used only for labels, avatars and switches. *test*
- **R9** Three control heights: 28 (chips, icon buttons in rows), 32 (buttons, inputs), 36 (quick add, the primary action in a dialog). Row heights come from density: 32, 36 or 40. *test*
- **R10** Space on a 4 px grid: 2, 4, 6, 8, 12, 16, 20, 24, 32, 48. Nothing in between. *test*
- **R11** One icon set, from `@kam/ui/icons`, in three sizes: 14 (in text and chips), 16 (buttons, menus, navigation), 20 (empty states). Line icons use the current colour at one stroke width. Filled icons (status, priority, brand mark) never get a stroke. *review*
- **R12** Borders are 1 px, `line` or `line-strong`, and 2 px is only for the focus ring. The border strength setting changes the token, never a component. *test*
- **R13** Two shadows: `raised` (a dragged card, a hovered card) and `float` (popovers, dialogs, toasts). Nothing else casts a shadow. *test*
- **R14** Motion: 120 ms for hover and press, 180 ms for popovers and panels, ease-out. Reduced motion turns it off. Data changes don't animate, except the flash on a moved item. *review*

## C. Components

- **R15** Screens build from components and never style a native element. No raw `<button>`, `<input>`, `<select>`, `<textarea>`, checkbox or radio outside `packages/components`. *test*
- **R16** One component per job, and a new one needs a reason in review. The set:
  - Button, IconButton, Chip, Label, Avatar and AvatarStack, Kbd;
  - Input, Textarea, Switch, Checkbox, Segmented, Tabs;
  - Popover, Menu, Picker, Dialog, Toast, Tooltip;
  - Card, Row, Table, Section, Empty, Skeleton, EditorBar.
  
  *review*
- **R17** Looks change only through variant props (cva). A screen passes `variant` and `size`, and `className` carries layout only: margin, gap, grid, width, position. Never colour, size, radius, border or shadow. *test*
- **R18** The same thing looks the same everywhere. Status, priority, label, person, date and code link are one component each, at one size (13 px text, 22 px tall, 14 px icon), in a card, row, table cell, panel, popover and the palette. *review*
- **R19** Labels and reactions are the only pills. Meta (dates, pull requests, comments, files) is an icon and text, with no border and no background. Values in the item panel are borderless until hover. *review*
- **R20** At most one primary button in view, for the main action. In a dialog, it sits at the right end of the footer, with **Cancel** beside it; a dialog with nothing to save or create has only **Close**. *review*
- **R21** Every focusable element shows the same focus ring (2 px accent plus a soft halo) on `:focus-visible`. It is never removed. *test*

## D. Surfaces

- **R22** A popover opens next to what opened it and flips to fit. A centred dialog is only for creating something, confirming what cannot be undone, the command palette and the shortcut list. A value is never picked in a centred dialog. *review*
- **R23** A choice list longer than 7 gets a search box. A list of more than one kind gets groups that fold, and opening the search opens them all. A list that takes several values stays open until Esc. *review*
- **R24** Three dialog widths (420, 600, 800) and one item panel width range. *test*
- **R39** A dialog's header and footer stay fixed; only its body scrolls. The dialog is never taller than the window minus 32 px, and on a phone it fills the screen with the same fixed header and footer. *test* (the component has no other layout)
- **R25** Every list and page has an empty state, a loading state (Skeleton in the final shape, no lone spinner) and an error state. Errors are shown, never swallowed. *review*
- **R26** Titles clamp to the person's line setting. Everything else cuts with an ellipsis and shows the full text in a tooltip. Chips never wrap onto a second line inside a row. *review*
- **R27** Counts, times and table numbers use tabular figures. *test*

## E. Behaviour

- **R40** Show what is known at once, then update. Lists and pages people open often are drawn from the person's local copy, then refreshed from the server in the background. The refresh replaces the copy without a flash, and a failed refresh keeps the copy and says so quietly. A spinner appears only when there is no copy. *review*
- **R41** The local copy belongs to one person on one kam. Its key names the person and the app version, and it is cleared on sign-out, on a 401 and when the version changes. It holds only what that person may see, never secrets or files, and stays under a size cap with the oldest entries dropped first. *test*


- **R28** Every action can be reached by keyboard. Every shortcut is in one registry (id, default keys, scope), is shown in tooltips and in `?`, and can be remapped. No `keydown` listener for a shortcut outside the registry. *test*
- **R29** A change saves at once and offers Undo in a toast. Only what cannot be undone asks first. *review*
- **R30** Anything that appears on hover also appears on keyboard focus, and works by touch (a tap shows it). *review*

## F. Words and formats

- **R31** Sentence case everywhere. Names follow the words in `AGENTS.md`. Buttons are verbs, and no label says "click here". *review*
- **R32** Three kinds of time, each with its own format, all through one formatter (`ui/src/shared/lib/dates.ts`):
  - **date**, for a day with no time, such as a due date: never shows a time and never shifts with the time zone;
  - **time**, for a time of day with no day, such as quiet hours;
  - **date and time**, for a moment, such as a comment or a change: relative under 7 days ("2 h ago"), then the date format with the time.
  
  Each person picks the visible format of each kind. Date: "Mon 4 Jan", "04/01/2027", "01/04/2027" or "2027-01-04", with the year only when it isn't this year. Time: 24-hour or 12-hour. Relative times: on or off. No screen formats a date itself. *test*
- **R38** Every date, time and moment shown has a tooltip with the exact value. By default it shows the full date and time to the second, in the person's time zone, with the zone's name. The person can add lines in other formats: ISO 8601, RFC 3339, RFC 2822, UTC. *test*

## G. Accessibility

- **R33** Text contrast is at least 4.5:1, and 3:1 for 18 px and up and for icons that carry meaning. This holds in both themes and for every brand colour a workspace can choose. Decoration such as the logo K is exempt. *test*
- **R34** Hit targets are at least 24 × 24 px. Every icon button has an accessible name and a tooltip. *test*
- **R35** Colour never carries meaning alone. Status has a shape, priority has a bar count, and blocked has a word. *review*

## H. Keeping to the rules

- **R36** Storybook (`ui/packages/components/stories`) shows every component and variant in both themes and three densities. A change to a component updates its story in the same commit. *review*
- **R37** A component's styles live in its own file, under the 300-line limit. Shared looks are variants, not copied classes. *review*

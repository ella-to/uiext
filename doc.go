// Package uiext is a toolkit of themeable, localisable and composable
// widgets for Gio (gioui.org).
//
// The toolkit is split into small packages that build on each other:
//
//	draw      colours and shapes: fills, gradients, strokes, soft shadows
//	animation easing, springs, tweens, keyframes, press feedback,
//	          transitions between screens and views
//	i18n      languages from JSON catalogues, right-to-left, dates
//	layoutx   layouts that mirror for right-to-left languages, wrapping
//	          rows, size classes for phones, tablets and desktops
//	theme     palette, typography, shapes and feel; ready-made presets
//	fonts/... embeddable font families (Inter, Instrument Serif,
//	          JetBrains Mono, Noto Emoji, Vazirmatn)
//	icon      a vector icon set drawn from SVG markup, plus adapters
//	gesturex  long press, hold, drags with velocity, tap to focus
//	kit       the components: buttons, fields, switches, cards, rows…
//	sheet     modal sheets: bottom sheets, iOS-style cards, dialogs
//	nav       a navigation stack with push/pop and edge swipe, title
//	          bars, tab bars, rails and sidebars
//	toast     transient messages
//	effect    decorative effects: decrypt scramble, mosaic, appear
//	qr        QR codes
//
// Every component follows Gio's material convention: a constructor such
// as kit.Button(th, &click, "Save") returns a style struct, prefilled
// from the theme, whose exported fields can be changed before calling
// Layout. See README.md and docs/ for a guided tour.
package uiext

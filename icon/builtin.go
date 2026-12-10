package icon

// The built-in set: 24 × 24 outline icons with 2-unit round strokes, all
// drawn in the same hand. Each names the SF
// Symbol drawn instead on iOS when a Symbols provider is set. Icons that
// point along the line of text mirror in right-to-left locales.
var (
	// Navigation
	Back      = lazy("back", `<path d="M15 5l-7 7 7 7"/>`, Mirrored(), Symbol("chevron.backward"))
	Forward   = lazy("forward", `<path d="m9 5 7 7-7 7"/>`, Mirrored(), Symbol("chevron.forward"))
	Up        = lazy("up", `<path d="m6 15 6-6 6 6"/>`, Symbol("chevron.up"))
	Down      = lazy("down", `<path d="m6 9 6 6 6-6"/>`, Symbol("chevron.down"))
	ArrowBack = lazy("arrow-back", `<path d="M19 12H5M11 18l-6-6 6-6"/>`, Mirrored(), Symbol("arrow.backward"))
	ArrowNext = lazy("arrow-next", `<path d="M5 12h14M13 6l6 6-6 6"/>`, Mirrored(), Symbol("arrow.forward"))
	ArrowUp   = lazy("arrow-up", `<path d="M12 19V5M6 11l6-6 6 6"/>`, Symbol("arrow.up"))
	Close     = lazy("close", `<path d="M6 6l12 12M18 6 6 18"/>`, Symbol("xmark"))
	Menu      = lazy("menu", `<path d="M4 6h16M4 12h16M4 18h16"/>`, Symbol("line.3.horizontal"))
	More      = lazy("more", `<circle cx="5" cy="12" r="1.6" fill="currentColor"/><circle cx="12" cy="12" r="1.6" fill="currentColor"/><circle cx="19" cy="12" r="1.6" fill="currentColor"/>`, Symbol("ellipsis"))
	Home      = lazy("home", `<path d="M4 11 12 4l8 7v8a1.5 1.5 0 0 1-1.5 1.5H5.5A1.5 1.5 0 0 1 4 19z"/><path d="M10 20v-5h4v5"/>`, Symbol("house"))
	External  = lazy("external", `<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4"/>`, Symbol("arrow.up.right.square"))

	// Actions
	Plus     = lazy("plus", `<path d="M12 5v14M5 12h14"/>`, Symbol("plus"))
	Minus    = lazy("minus", `<path d="M5 12h14"/>`, Symbol("minus"))
	Check    = lazy("check", `<path d="m5 12 5 5L20 7"/>`, Symbol("checkmark"))
	Checks   = lazy("checks", `<path d="m2 12.5 4.5 4.5L16 7.5"/><path d="m12 16 1 1 9-9.5"/>`)
	Search   = lazy("search", `<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>`, Symbol("magnifyingglass"))
	Copy     = lazy("copy", `<rect x="8" y="8" width="12" height="12" rx="2.5"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/>`, Symbol("doc.on.doc"))
	Paste    = lazy("paste", `<rect x="8" y="3" width="8" height="4" rx="1"/><path d="M16 5h2a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h2"/>`, Symbol("doc.on.clipboard"))
	Edit     = lazy("edit", `<path d="M4 20h4L19 9l-4-4L4 16z"/><path d="m13.5 6.5 4 4"/>`, Symbol("pencil"))
	Trash    = lazy("trash", `<path d="M4 7h16M10 11v6M14 11v6M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12M9 7V4h6v3"/>`, Symbol("trash"))
	Share    = lazy("share", `<circle cx="18" cy="5" r="2.5"/><circle cx="6" cy="12" r="2.5"/><circle cx="18" cy="19" r="2.5"/><path d="m8.2 10.8 7.6-4.4M8.2 13.2l7.6 4.4"/>`, Symbol("square.and.arrow.up"))
	Move     = lazy("move", `<path d="M4 7h12l-3-3M20 17H8l3 3"/>`, Symbol("arrow.left.arrow.right"))
	Refresh  = lazy("refresh", `<path d="M20 11a8 8 0 0 0-14.9-4M4 3v4h4"/><path d="M4 13a8 8 0 0 0 14.9 4M20 21v-4h-4"/>`, Symbol("arrow.triangle.2.circlepath"))
	Download = lazy("download", `<path d="M12 4v11M7 10l5 5 5-5M5 20h14"/>`, Symbol("arrow.down.to.line"))
	Upload   = lazy("upload", `<path d="M12 20V9M7 14l5-5 5 5M5 4h14"/>`, Symbol("arrow.up.to.line"))
	Send     = lazy("send", `<path d="M21 3 10 14"/><path d="M21 3 14.5 21l-4.5-7-7-4.5z"/>`, Mirrored(), Symbol("paperplane"))
	Reply    = lazy("reply", `<path d="M9 17 4 12l5-5"/><path d="M20 18v-2a4 4 0 0 0-4-4H4"/>`, Mirrored(), Symbol("arrowshape.turn.up.left"))
	Attach   = lazy("attach", `<path d="m21 11-8.6 8.6a5.5 5.5 0 0 1-7.8-7.8l8.6-8.6a3.7 3.7 0 0 1 5.2 5.2l-8.6 8.6a1.8 1.8 0 0 1-2.6-2.6L15 6.6"/>`, Symbol("paperclip"))
	Link     = lazy("link", `<path d="M10 14a4.5 4.5 0 0 0 6.4 0l3.3-3.3a4.5 4.5 0 0 0-6.4-6.4l-1 1"/><path d="M14 10a4.5 4.5 0 0 0-6.4 0l-3.3 3.3a4.5 4.5 0 0 0 6.4 6.4l1-1"/>`, Symbol("link"))
	Filter   = lazy("filter", `<path d="M4 6h9M17 6h3M4 12h3M11 12h9M4 18h11M19 18h1"/><circle cx="15" cy="6" r="2"/><circle cx="9" cy="12" r="2"/><circle cx="17" cy="18" r="2"/>`, Symbol("slider.horizontal.3"))
	Logout   = lazy("logout", `<path d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3"/><path d="M10 17l-5-5 5-5M5 12h11"/>`, Mirrored(), Symbol("rectangle.portrait.and.arrow.right"))

	// Status
	Info        = lazy("info", `<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>`, Symbol("info.circle"))
	Alert       = lazy("alert", `<circle cx="12" cy="12" r="9"/><path d="M12 7.5v5M12 16h.01"/>`, Symbol("exclamationmark.circle"))
	Warning     = lazy("warning", `<path d="M10.3 4 2.3 18a2 2 0 0 0 1.7 3h16a2 2 0 0 0 1.7-3l-8-14a2 2 0 0 0-3.4 0z"/><path d="M12 9.5v4M12 17h.01"/>`, Symbol("exclamationmark.triangle"))
	CheckCircle = lazy("check-circle", `<circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/>`, Symbol("checkmark.circle"))
	Clock       = lazy("clock", `<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`, Symbol("clock"))
	Timer       = lazy("timer", `<circle cx="12" cy="13" r="8"/><path d="M12 9v4l2 2M10 2h4"/>`, Symbol("timer"))
	Bell        = lazy("bell", `<path d="M6 9a6 6 0 0 1 12 0c0 6 2.5 8 2.5 8h-17S6 15 6 9"/><path d="M10.3 20a2 2 0 0 0 3.4 0"/>`, Symbol("bell"))
	Star        = lazy("star", `<path d="m12 3.5 2.6 5.3 5.9.9-4.3 4.1 1 5.8-5.2-2.7-5.2 2.7 1-5.8-4.3-4.1 5.9-.9z"/>`, Symbol("star"))
	Heart       = lazy("heart", `<path d="M12 20s-8-4.6-8-10.2A4.3 4.3 0 0 1 12 7.3a4.3 4.3 0 0 1 8 2.5C20 15.4 12 20 12 20z"/>`, Symbol("heart"))
	Spark       = lazy("spark", `<path d="M12 3v4M12 17v4M3 12h4M17 12h4M5.6 5.6l2.8 2.8M15.6 15.6l2.8 2.8M5.6 18.4l2.8-2.8M15.6 8.4l2.8-2.8"/>`, Symbol("sparkle"))
	Bolt        = lazy("bolt", `<path d="M13 3 5 13h6l-1 8 8-10h-6z"/>`, Symbol("bolt"))
	Activity    = lazy("activity", `<path d="M3 12h4l3-8 4 16 3-8h4"/>`, Symbol("waveform.path.ecg"))
	Chart       = lazy("chart", `<path d="M5 20V11M11 20V5M17 20v-7M3 20h18"/>`, Symbol("chart.bar"))

	// Security
	Lock        = lazy("lock", `<rect x="5" y="11" width="14" height="10" rx="2.5"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>`, Symbol("lock"))
	Unlock      = lazy("unlock", `<rect x="5" y="11" width="14" height="10" rx="2.5"/><path d="M8 11V8a4 4 0 0 1 7.7-1.5"/>`, Symbol("lock.open"))
	Vault       = lazy("vault", `<rect x="4" y="10" width="16" height="11" rx="2.5"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/><circle cx="12" cy="15.5" r="1.4" fill="currentColor"/>`, Symbol("lock.fill"))
	Key         = lazy("key", `<circle cx="8" cy="15" r="4"/><path d="m10.8 12.2 8.7-8.7M16 7l2 2M14 9l2 2"/>`, Symbol("key"))
	Shield      = lazy("shield", `<path d="M12 3 4 6v6c0 5 3.4 8 8 9 4.6-1 8-4 8-9V6z"/><path d="m9 12 2 2 4-4"/>`, Symbol("checkmark.shield"))
	Fingerprint = lazy("fingerprint", `<path d="M12 11v3a8 8 0 0 1-1.5 4.7"/><path d="M8.5 7.5A5 5 0 0 1 17 11v2.5"/><path d="M6.3 10A7 7 0 0 1 19 9.5"/><path d="M8 13a4 4 0 0 1 8 0v1a12 12 0 0 1-1 4.8"/><path d="M5 15.5a12 12 0 0 0 .5-3.5"/>`, Symbol("touchid"))
	FaceID      = lazy("face-id", `<path d="M4 8V6a2 2 0 0 1 2-2h2M16 4h2a2 2 0 0 1 2 2v2M20 16v2a2 2 0 0 1-2 2h-2M8 20H6a2 2 0 0 1-2-2v-2"/><path d="M9 9v1.5M15 9v1.5M12 9v4h-1M9.5 16a4 4 0 0 0 5 0"/>`, Symbol("faceid"))
	Eye         = lazy("eye", `<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>`, Symbol("eye"))
	EyeOff      = lazy("eye-off", `<path d="M3 3l18 18"/><path d="M10.6 5.1A10.4 10.4 0 0 1 12 5c6.4 0 10 7 10 7a17 17 0 0 1-3.2 4.1M6.6 6.6A17 17 0 0 0 2 12s3.6 7 10 7a9.7 9.7 0 0 0 4.4-1"/><path d="M9.9 9.9a3 3 0 0 0 4.2 4.2"/>`, Symbol("eye.slash"))
	QR          = lazy("qr", `<rect x="4" y="4" width="6" height="6" rx="1"/><rect x="14" y="4" width="6" height="6" rx="1"/><rect x="4" y="14" width="6" height="6" rx="1"/><path d="M14 14h2v2h-2zM18 14h2M14 18v2M18 18h2v2"/>`, Symbol("qrcode"))

	// People and communication
	User      = lazy("user", `<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>`, Symbol("person"))
	UserPlus  = lazy("user-plus", `<circle cx="9" cy="8" r="4"/><path d="M2 21a7 7 0 0 1 14 0"/><path d="M19 8v6M16 11h6"/>`, Symbol("person.badge.plus"))
	Users     = lazy("users", `<circle cx="8" cy="9" r="3"/><circle cx="17" cy="8" r="2.4"/><path d="M2.5 19c.6-3 2.9-5 5.5-5s4.9 2 5.5 5"/><path d="M14 14.2c.9-.6 1.9-.9 3-.9 2.2 0 4 1.6 4.5 4.2"/>`, Symbol("person.2"))
	Chat      = lazy("chat", `<path d="M20 15a2 2 0 0 1-2 2H8l-4 4V6a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2z"/>`, Symbol("bubble.left"))
	Mail      = lazy("mail", `<rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="m3.5 6.5 8.5 6 8.5-6"/>`, Symbol("envelope"))
	Phone     = lazy("phone", `<path d="M5 3h3.5l1.5 5-2.2 1.4a11 11 0 0 0 6.8 6.8L16 14l5 1.5V19a2 2 0 0 1-2 2A16 16 0 0 1 3 5a2 2 0 0 1 2-2z"/>`, Symbol("phone"))
	Megaphone = lazy("megaphone", `<path d="M3 10v4a1 1 0 0 0 1 1h2l10 5V4L6 9H4a1 1 0 0 0-1 1z"/><path d="M19.5 9a4 4 0 0 1 0 6"/>`, Symbol("megaphone"))
	Globe     = lazy("globe", `<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>`, Symbol("globe"))

	// Media
	Camera = lazy("camera", `<path d="M4 8a2 2 0 0 1 2-2h1.5l1.5-2h6l1.5 2H18a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z"/><circle cx="12" cy="12.5" r="3.5"/>`, Symbol("camera"))
	Image  = lazy("image", `<rect x="3" y="4" width="18" height="16" rx="2.5"/><circle cx="9" cy="10" r="2"/><path d="m21 16-5-5-9 9"/>`, Symbol("photo"))
	Mic    = lazy("mic", `<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M19 11a7 7 0 0 1-14 0M12 18v3"/>`, Symbol("mic"))
	Play   = lazy("play", `<path d="M7 4.5v15a1 1 0 0 0 1.5.9l12-7.5a1 1 0 0 0 0-1.8l-12-7.5A1 1 0 0 0 7 4.5z" fill="currentColor"/>`, Symbol("play.fill"))
	Pause  = lazy("pause", `<rect x="6" y="4" width="4" height="16" rx="1.2" fill="currentColor"/><rect x="14" y="4" width="4" height="16" rx="1.2" fill="currentColor"/>`, Symbol("pause.fill"))
	File   = lazy("file", `<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5"/>`, Symbol("doc"))
	Folder = lazy("folder", `<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`, Symbol("folder"))

	// Devices and places
	Settings  = lazy("settings", `<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.9-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.6 1.7 1.7 0 0 0-1.9.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.9 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.6-1.1 1.7 1.7 0 0 0-.3-1.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.9.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.9-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.9V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>`, Symbol("gearshape"))
	Devices   = lazy("devices", `<rect x="3" y="4" width="13" height="10" rx="1.5"/><path d="M1.5 18h16"/><rect x="17" y="8" width="5.5" height="11" rx="1.2"/>`, Symbol("laptopcomputer.and.iphone"))
	Server    = lazy("server", `<rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/>`, Symbol("server.rack"))
	Storage   = lazy("storage", `<rect x="3" y="13" width="18" height="7" rx="2"/><path d="M5 13 7.5 5h9L19 13M7 16.5h.01"/>`, Symbol("internaldrive"))
	Keyboard  = lazy("keyboard", `<rect x="2" y="6" width="20" height="12" rx="2.5"/><path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M7 14h10"/>`, Symbol("keyboard"))
	WiFi      = lazy("wifi", `<path d="M2 8.5a15 15 0 0 1 20 0M5 12a10.5 10.5 0 0 1 14 0M8.5 15.5a5.5 5.5 0 0 1 7 0"/><circle cx="12" cy="19" r="1" fill="currentColor"/>`, Symbol("wifi"))
	WiFiOff   = lazy("wifi-off", `<path d="M3 3l18 18"/><path d="M8.5 15.5a5.5 5.5 0 0 1 7 0M5 12a10.5 10.5 0 0 1 4.2-2.4M2 8.5a15 15 0 0 1 4.6-3M14.5 9.3A10.5 10.5 0 0 1 19 12M11 4.5A15 15 0 0 1 22 8.5"/><circle cx="12" cy="19" r="1" fill="currentColor"/>`, Symbol("wifi.slash"))
	Bluetooth = lazy("bluetooth", `<path d="m7 7 10 10-5 5V2l5 5L7 17"/>`)
	Cloud     = lazy("cloud", `<path d="M7 18a4.5 4.5 0 0 1-.5-9 6 6 0 0 1 11.6 1.6A3.8 3.8 0 0 1 17.5 18z"/>`, Symbol("cloud"))
	Card      = lazy("card", `<rect x="2.5" y="5" width="19" height="14" rx="2.5"/><path d="M2.5 10h19M6 15h4"/>`, Symbol("creditcard"))
	Package   = lazy("package", `<path d="M3 7.5 12 3l9 4.5v9L12 21l-9-4.5z"/><path d="M3 7.5 12 12l9-4.5M12 12v9"/>`, Symbol("shippingbox"))
	Route     = lazy("route", `<circle cx="6" cy="5" r="2"/><circle cx="6" cy="19" r="2"/><circle cx="18" cy="8" r="2"/><path d="M6 7v10M18 10a6 6 0 0 1-6 6H6"/>`, Symbol("arrow.triangle.branch"))
	Pin       = lazy("pin", `<path d="M12 21s-7-6.2-7-12a7 7 0 0 1 14 0c0 5.8-7 12-7 12z"/><circle cx="12" cy="9" r="2.5"/>`, Symbol("mappin"))
	Calendar  = lazy("calendar", `<rect x="3" y="5" width="18" height="16" rx="2.5"/><path d="M3 10h18M8 3v4M16 3v4"/>`, Symbol("calendar"))
	Sun       = lazy("sun", `<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>`, Symbol("sun.max"))
	Moon      = lazy("moon", `<path d="M20.5 13.5A8.5 8.5 0 1 1 10.5 3.5a6.6 6.6 0 0 0 10 10z"/>`, Symbol("moon"))
	Palette   = lazy("palette", `<path d="M12 3a9 9 0 0 0 0 18c1.1 0 1.7-.8 1.7-1.7 0-1.2-1-1.6-1-2.6 0-1 .8-1.7 1.8-1.7H17a4 4 0 0 0 4-4C21 6.6 17 3 12 3z"/><circle cx="7.5" cy="11" r="1.2" fill="currentColor"/><circle cx="10" cy="7" r="1.2" fill="currentColor"/><circle cx="15" cy="7.5" r="1.2" fill="currentColor"/>`, Symbol("paintpalette"))
	Language  = lazy("language", `<path d="M4 5h9M8.5 3v2M6 5c.8 3.5 3.3 6.3 6.5 7.5M11 5c-.8 3.6-3.4 6.4-7 7.5"/><path d="m12 21 4.5-10 4.5 10M13.5 18h6"/>`, Symbol("character.bubble"))
)

// Builtin is every built-in icon by name.
var Builtin = Set{}

func init() {
	for _, v := range []*Vector{
		Back, Forward, Up, Down, ArrowBack, ArrowNext, ArrowUp, Close, Menu, More, Home, External,
		Plus, Minus, Check, Checks, Search, Copy, Paste, Edit, Trash, Share, Move, Refresh, Download, Upload,
		Send, Reply, Attach, Link, Filter, Logout,
		Info, Alert, Warning, CheckCircle, Clock, Timer, Bell, Star, Heart, Spark, Bolt, Activity, Chart,
		Lock, Unlock, Vault, Key, Shield, Fingerprint, FaceID, Eye, EyeOff, QR,
		User, UserPlus, Users, Chat, Mail, Phone, Megaphone, Globe,
		Camera, Image, Mic, Play, Pause, File, Folder,
		Settings, Devices, Server, Storage, Keyboard, WiFi, WiFiOff, Bluetooth, Cloud, Card, Package, Route,
		Pin, Calendar, Sun, Moon, Palette, Language,
	} {
		Builtin[v.Name] = v
	}
}

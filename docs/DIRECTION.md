# Direction — Remainwith landing

**Surface:** look (marketing landing; one primary action: join waitlist)
**Genre:** product marketing (SaaS) — but the page must not read as SaaS
**Audience and context:** a person arriving from a link on phone or laptop, curious but cautious; in active rebuild
**Job in ten seconds:** feel that this is a calm, close place to talk, and know how to follow the rebuild

## Material
- Exists: logo, the honest product-preview mock (HTML, built in repo), real copy, migration/GitHub links, waitlist endpoint, "in active rebuild" / E2EE-not-claimed facts
- Missing: real product screenshots, photography of people/rooms, testimonials, counts
- Route: keep the built HTML mock as the product specimen on the table; build the room in code (WebGL primitives + light). No stock photos, no invented proof.
- Never: fake screenshots, fake social proof, nebula/gradient-blob "3D", glossy glassmorphism

## Dial
3 — spend the budget here: the hero room scene (lamp + table + the product specimen) and the warm material system. Keep it quiet here: nav, form, footer, privacy/steps copy.

## Register
Shelf/room (domestic object on a table) borrowing instrument calm for chrome.

## Engine
Everything is a small room lit by one warm lamp — which means one key light, matte domestic materials (linen, wood, paper, clay), and one consistent light direction; rules out neon, bloom haze, floating geometry, and multi-colour gloss.

## Coordinates
- Organizing principle: the room — a domestic space that holds the conversation
- Structure archetype: held object in a room (scene stage + copy beside/over), then paced sections below
- Type mechanism: Newsreader (warm editorial) + Instrument Sans (UI); one italic moment, no tricks
- Colour ground: warm linen/oat (day) and lamp-lit charcoal (night); accent from lamp olive-amber
- Motion or verb: one gentle camera drift toward the table; lamp glow is static-warm (no pulse). Reduced motion = still frame.

## Three concepts
1. **Cosy SaaS hero** (modal): gradient glow + floating cards + headline. Rejected: the template, and "3D" becomes decoration.
2. **The room/table (chosen):** a small diorama room, one lamp, the product mock resting on a table as the held object. The page feels like a place. Costs: WebGL budget + fallback. Good at: making "remain with" spatial and warm without lying.
3. **The window:** look through a window into a dusk scene, UI on the sill. Rejected: poetic but separates the product from the room; harder to make the mock feel "held".

Swap test: replacing Remainwith with a bank/crypto tool breaks the room, the lamp, the domestic table and the "quiet conversation" object. The structure is not portable.

## Five lines
- **Product:** a quiet place for conversations, shared rooms, and calls — being rebuilt with care.
- **Character:** warm, close, unhurried.
- **World:** a small room at dusk, a wooden table, a lamp, paper, linen.
- **Moments:** the hero room with the product glowing on the table; the interlude line in the same room light.
- **Signature:** the lamp — its warm light is the accent in day and the source in night mode.

## Palette
| Token | Value (light) | Role |
| --- | --- | --- |
| --bg | #F4F1EB | linen wall |
| --bg-alt | #EBE7DF | recessed surface |
| --surface | #FAF8F3 | paper/card |
| --surface-elevated | #FFFDF9 | raised object |
| --text | #1E1E1A | warm ink |
| --text-secondary | #57554E | secondary |
| --text-muted | #6E6C65 | muted |
| --accent | #6A7A5C | lamp-olive |
| --accent-hover | #59684D | hover |
| --accent-soft | rgba(106,122,92,0.12) | soft |
| --line | rgba(30,30,26,0.10) | rule |
Dark: same room at night (--bg #171814, --surface #1F211C, --text #ECEAE3, --accent #A8BC96 lamp-lit).

## Suspensions
- 3D allowed on medium dial: scene carries value in first screen; frame budget stated; static fallback required. (immersive-design owns scene)
- Ambient motion suspended inside scene only (gentle camera drift, lamp warmth) — disabled by prefers-reduced-motion/save-data/no-WebGL. Never on DOM chrome.
- No glow/gradient-haze on DOM; the "glow" is the scene lamp rendered in canvas, not a CSS blob.

## Not this
- purple nebula / floating low-poly / glass blobs
- gradient SaaS hero with 3D badge
- dark mode as "neon on black"
- stock photo interlude unrelated to the room
- any invented proof, any E2EE claim beyond "planned, not claimed"

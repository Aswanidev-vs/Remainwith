# Remainwith Landing Page Blueprint

**Document status:** Definitive execution plan / implementation handoff  
**Target implementation files:** `docs/index.html`, `docs/styles.css`, `docs/main.js`  
**Product target:** Remainwith - Cloudflare-first communication platform rewrite  
**Design concept:** Quiet Connection - *"A little less noise. A little more connection."*  
**Date:** 2026-12-03

> **Authenticity rule:** This blueprint does not fabricate shipped functionality. Remainwith is being rewritten. Current confirmed direction: conversations/messaging, voice/video calls, and shared rooms/groups. Journal exists in the current scaffold as a private reflection feature; it is **not** a landing hero or primary marketing claim. Legacy git history confirms chat, signaling/SFU, and groups existed previously. Any UI content not backed by repo evidence is labeled **[Illustrative]** or **[Planned]**.

---

## Source Context Reviewed

| Source | Key facts used in this blueprint |
|---|---|
| `README.md` | Rewrite in progress; Cloudflare-first; Vue 3+TS+Bun+Vite frontend; Go/WASM Workers backend; D1/R2/DO; Realtime SFU for calls; SFrame media E2EE Phase 8 not claimed complete. |
| `docs/PROJECT_AUDIT.md` | Legacy had chat, signaling, custom SFU, groups, video APIs, auth, journal. Migration risks: realtime state, SFU replacement, websocket compatibility, E2EE complexity. |
| `frontend/src/pages/HomePage.vue` | Current scaffold hero is generic rewrite placeholder; mentions Journal, Groups & Chat, Calls, Security. Needs replacement by real landing direction. |
| `frontend/src/pages/DashboardPage.vue` | Authenticated scaffold exists; Journal and Groups cards. |
| `frontend/src/pages/GroupsPage.vue` | Groups scaffold; create/join pending API; realtime chat connects in Phases 4-6. |
| `frontend/src/layouts/AppShell.vue` | Simple app nav with Dashboard/Journal/Groups/Settings/Login; not a marketing nav. |
| `frontend/src/assets/main.css` | Current scaffold tokens are provisional (sage/cream, Segoe UI). Landing page gets its own locked design system. |
| `MIGRATION.md` | Phase 3 frontend scaffold in progress; backend/realtime/calls/E2EE pending; no paid Cloudflare services without approval; no E2EE claim before Phase 8 tests pass. |

---

## A — Creative Direction

### A1. Concept

**Quiet Connection** positions Remainwith as a calm communication space: fewer feeds, fewer alarms, more presence. The landing page should feel like stepping into a quiet room at dawn - clear air, natural materials, deliberate pace. It sells confidence and care, not hype.

**Primary message:** A little less noise. A little more connection.  
**Supporting message:** Remainwith is being rebuilt as a focused place for conversations, shared rooms, and voice/video calls - designed to feel calm, private, and human.

**Messaging guardrails:**
- Do **not** claim "end-to-end encrypted" as a shipped blanket statement. Use: "Privacy-first architecture, with mandatory media E2EE planned and only claimed after Phase 8 security tests pass." **[Planned]**
- Do **not** present Journal as the main product. It may appear only as a small secondary/contextual note if at all; default is omit from landing.
- Do **not** use growth/SaaS language: "supercharge", "unlock", "next-gen", "AI-powered", "seamless at scale".

### A2. Brand Personality

| Attribute | Expression | Avoid |
|---|---|---|
| Calm | Generous whitespace, muted palette, slow/restrained motion | Loud gradients, high-saturation accents, bouncing UI |
| Grounded | Stone/paper surfaces, serif editorial headlines, real product framing | Futuristic neon, glassmorphism, abstract 3D blobs |
| Intimate | Human-scale copy, realistic conversation preview, warm neutral light | Corporate stock smiles, enterprise dashboard overload |
| Clear | Conventional nav, obvious CTA hierarchy, readable type | Mystery-meat interactions, scroll-jacking, hidden navigation |
| Trustworthy | Honest roadmap labels, concrete privacy language, accessible contrast | Fake testimonials, fabricated metrics, unverifiable security claims |

### A3. Visual Identity

- **Composition:** Editorial, asymmetric-but-stable. Large serif headlines, measured body copy, ample margins. Sections breathe.
- **Surfaces:** Mostly flat paper/stone surfaces. One elevated surface style for product preview and key cards. No glass blur.
- **Color:** Monochrome foundation with moss accent. Moss is used sparingly: primary actions, focus, small marks, selected states, contour accent moments.
- **Imagery:** Nature photography used as atmosphere/metaphor, not decoration. One hero-adjacent or interlude image maximum in first viewport rhythm; images should have natural light and quiet composition.
- **Product representation:** Hero contains a realistic app interface mock framed as product preview. It should feel like a screenshot of a calm desktop app, not a marketing illustration.
- **Iconography:** Simple 1.5px stroke line icons, rounded caps/joins, no filled playful icon set, no emoji.

### A4. Signature Motif — Horizon Contour

The **Horizon Contour** is a single fine, continuous landscape line suggesting two distant hills/paths meeting at a quiet valley. It is structural, not decorative.

| Property | Specification |
|---|---|
| **Geometry** | Single open SVG path, 1440x120 viewBox for full-width dividers; simplified 120x32 for brand mark. Path enters near left midline, rises gently to a broad hill (~35% width), dips into a shallow valley (~55%), rises to a lower second hill (~72%), and settles to right midline. No sharp corners; cubic Bezier curves only. |
| **Stroke** | `stroke-width: 1.25` (full divider), `1.5` (brand mark at small size); `stroke-linecap: round`; `stroke-linejoin: round`; `fill: none`. |
| **Color/opacity** | Default divider: `var(--border)` or `rgba(28,28,25,0.14)` light / `rgba(237,236,230,0.14)` dark. Accent moment: `var(--accent)` at 35% opacity. Never solid bright green. |
| **Placement** | 1) Brand mark: small contour above/next to "Remainwith" wordmark in nav/footer. 2) Section divider: between Hero and Features, and/or above Nature Interlude. 3) Optional faint background trace in final CTA at <8% opacity. |
| **Usage rules** | Max 3 visible instances per page. Never animate as a drawing gimmick except a subtle opacity fade-in under reduced-motion-safe rules. Never use as chat bubble, node graph, waveform, or AI symbol. Never duplicate into patterns. |
| **Accessibility** | Decorative instances: `aria-hidden="true" focusable="false"`. Brand mark contour is decorative when adjacent to wordmark text. |

**Reference SVG (divider):**

```svg
<svg class="horizon-divider" viewBox="0 0 1440 120" fill="none" aria-hidden="true" focusable="false">
  <path
    d="M0 74 C 120 74, 180 68, 280 56 C 380 44, 450 30, 560 34 C 670 38, 740 62, 820 66 C 900 70, 980 52, 1060 46 C 1140 40, 1210 50, 1320 58 C 1390 63, 1420 68, 1440 68"
    stroke="currentColor"
    stroke-width="1.25"
    stroke-linecap="round"
    stroke-linejoin="round"
    vector-effect="non-scaling-stroke"
  />
</svg>
```

**Reference SVG (brand mark):**

```svg
<svg class="horizon-mark" viewBox="0 0 120 32" fill="none" aria-hidden="true" focusable="false">
  <path
    d="M4 22 C 18 22, 24 18, 34 14 C 44 10, 52 8, 62 10 C 72 12, 78 18, 86 19 C 94 20, 100 16, 108 14 C 112 13, 115 14, 116 15"
    stroke="currentColor"
    stroke-width="1.8"
    stroke-linecap="round"
    stroke-linejoin="round"
  />
</svg>
```

### A5. Mood / Atmosphere

- **Light mode:** morning paper, warm off-white, soft stone, moss after rain. Natural and breathable.
- **Dark mode:** quiet room at dusk, charcoal soil, moonlit stone, muted sage. No pure black/white extremes.
- **Photography direction:** quiet forest paths, misty lakes, mountain horizons, peaceful architecture in nature, gentle morning/evening light. Desaturated-natural color grading, low contrast haze acceptable. Avoid oversaturated, busy, AI-fantasy, dramatic storm, generic handshake/team stock.
- **Voice/tone:** short sentences, plain language, warm but not sentimental, confident but not loud.

---

## B — Design System

### B1. Color Tokens

The locked palette is used as-is, with contrast verification notes. Tokens are defined on `:root` (light default) and `[data-theme="dark"]`. `html` also receives `color-scheme: light` / `dark`.

#### B1.1 Token Table

| Token | Light | Dark | Usage | Contrast / note |
|---|---|---|---|---|
| `--bg` | `#F7F6F3` | `#141613` | Page background | Base canvas. |
| `--bg-alt` | `#EFEEE9` | `#191B18` | Alternate section background | Use for Features/Privacy/Final CTA rhythm. |
| `--surface` | `#FDFCFB` | `#1C1E1A` | Cards, panels, nav surface | Subtle lift from bg. |
| `--surface-elevated` | `#FFFFFF` | `#232622` | Product preview, elevated cards | Highest surface. |
| `--text` | `#1C1C19` | `#EDECE6` | Primary text | Light: ~15.4:1 on bg. Dark: ~14.5:1. Pass. |
| `--text-secondary` | `#5C5C56` | `#B5B5AC` | Body/supporting text | Light: ~6.0:1 on bg. Dark: ~7.6:1. Pass AA. |
| `--text-muted` | `#76766F` | `#8A8A82` | Metadata, captions, timestamps | Light: ~4.03:1 on bg - **AA for large/UI text, borderline for small body**. Use only for >=14px UI/meta or non-essential decorative labels; for body-size essential text use `--text-secondary`. Dark: ~4.6:1 on #141613 - passes AA for normal text. **Spec adjustment:** keep token as locked; enforce usage rule in implementation. |
| `--border` | `rgba(28,28,25,0.10)` | `rgba(237,236,230,0.10)` | Standard borders/dividers | Decorative; not relied on for text contrast. |
| `--border-subtle` | `rgba(28,28,25,0.06)` | `rgba(237,236,230,0.06)` | Low-emphasis separators | Use inside product preview. |
| `--accent` | `#5E7A5E` | `#8FAE8A` | Primary action, focus, active states | Light: ~4.52:1 on #F7F6F3 - passes AA for large text/UI; use `--accent-fg` on filled buttons. Dark: ~6.0:1 on #141613. |
| `--accent-hover` | `#4F6A4F` | `#A0BC9B` | Hover/active accent | Keep contrast >= accent. |
| `--accent-soft` | `rgba(94,122,94,0.12)` | `rgba(143,174,138,0.14)` | Selected backgrounds, soft badges | Do not place small muted text on it without checking. |
| `--accent-fg` | `#F7F6F3` | `#141613` | Text/icon on accent-filled controls | Light: #F7F6F3 on #5E7A5E ~4.52:1 - AA for normal/large button text at 16px semibold passes; if concerned, use 600 weight and >=1rem. Dark: #141613 on #8FAE8A ~6.0:1. Pass. |
| `--focus` | `#5E7A5E` | `#8FAE8A` | Focus ring | Always visible; pair with offset. |

**Contrast verification summary:** No token value changed. The implementation must enforce `--text-muted` usage only for non-essential/large/meta text; essential small text uses `--text-secondary`. Primary buttons use `--accent` background with `--accent-fg` text at >=16px/600.

#### B1.2 CSS Variable Declarations

```css
:root {
  /* Color - Light */
  --bg: #F7F6F3;
  --bg-alt: #EFEEE9;
  --surface: #FDFCFB;
  --surface-elevated: #FFFFFF;
  --text: #1C1C19;
  --text-secondary: #5C5C56;
  --text-muted: #76766F;
  --border: rgba(28, 28, 25, 0.10);
  --border-subtle: rgba(28, 28, 25, 0.06);
  --accent: #5E7A5E;
  --accent-hover: #4F6A4F;
  --accent-soft: rgba(94, 122, 94, 0.12);
  --accent-fg: #F7F6F3;
  --focus: #5E7A5E;

  /* Typography */
  --font-display: "Newsreader", Georgia, serif;
  --font-body: "Instrument Sans", system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;

  /* Type scale */
  --text-xs: clamp(0.75rem, 0.72rem + 0.12vw, 0.8125rem);    /* 12-13 */
  --text-sm: clamp(0.875rem, 0.84rem + 0.16vw, 0.9375rem);   /* 14-15 */
  --text-base: clamp(1rem, 0.96rem + 0.2vw, 1.0625rem);      /* 16-17 */
  --text-md: clamp(1.125rem, 1.06rem + 0.3vw, 1.25rem);      /* 18-20 */
  --text-lg: clamp(1.375rem, 1.2rem + 0.8vw, 1.75rem);       /* 22-28 */
  --text-xl: clamp(1.75rem, 1.45rem + 1.4vw, 2.5rem);        /* 28-40 */
  --text-2xl: clamp(2.375rem, 1.9rem + 2.2vw, 3.5rem);       /* 38-56 */
  --text-3xl: clamp(3rem, 2.3rem + 3.2vw, 4.75rem);          /* 48-76 */

  /* Line heights */
  --leading-tight: 1.08;
  --leading-snug: 1.2;
  --leading-normal: 1.55;
  --leading-relaxed: 1.7;

  /* Letter spacing */
  --tracking-tight: -0.03em;
  --tracking-display: -0.02em;
  --tracking-normal: 0;
  --tracking-wide: 0.04em;

  /* Spacing */
  --space-1: 0.25rem;  /* 4 */
  --space-2: 0.5rem;   /* 8 */
  --space-3: 0.75rem;  /* 12 */
  --space-4: 1rem;     /* 16 */
  --space-5: 1.5rem;   /* 24 */
  --space-6: 2rem;     /* 32 */
  --space-7: 3rem;     /* 48 */
  --space-8: 4rem;     /* 64 */
  --space-9: 6rem;     /* 96 */
  --space-10: 8rem;    /* 128 */

  /* Layout */
  --container-max: 75rem; /* 1200 */
  --container-pad: clamp(1.25rem, 4vw, 2rem);
  --header-height: 4.5rem; /* 72 */
  --radius-sm: 0.375rem;   /* 6 */
  --radius-md: 0.75rem;    /* 12 */
  --radius-lg: 1rem;       /* 16 */
  --radius-xl: 1.5rem;     /* 24 */
  --radius-pill: 999px;

  /* Borders / elevation */
  --border-width: 1px;
  --shadow-soft: 0 1px 2px rgba(28, 28, 25, 0.04), 0 8px 24px rgba(28, 28, 25, 0.04);
  --shadow-elevated: 0 2px 4px rgba(28, 28, 25, 0.04), 0 16px 40px rgba(28, 28, 25, 0.06);

  /* Motion */
  --ease-standard: cubic-bezier(0.2, 0.8, 0.2, 1);
  --ease-soft: cubic-bezier(0.25, 0.1, 0.25, 1);
  --ease-enter: cubic-bezier(0.16, 1, 0.3, 1);
  --duration-fast: 160ms;
  --duration-base: 240ms;
  --duration-slow: 480ms;
  --duration-reveal: 700ms;
}

[data-theme="dark"] {
  --bg: #141613;
  --bg-alt: #191B18;
  --surface: #1C1E1A;
  --surface-elevated: #232622;
  --text: #EDECE6;
  --text-secondary: #B5B5AC;
  --text-muted: #8A8A82;
  --border: rgba(237, 236, 230, 0.10);
  --border-subtle: rgba(237, 236, 230, 0.06);
  --accent: #8FAE8A;
  --accent-hover: #A0BC9B;
  --accent-soft: rgba(143, 174, 138, 0.14);
  --accent-fg: #141613;
  --focus: #8FAE8A;
  --shadow-soft: 0 1px 2px rgba(0, 0, 0, 0.24), 0 8px 24px rgba(0, 0, 0, 0.18);
  --shadow-elevated: 0 2px 4px rgba(0, 0, 0, 0.24), 0 16px 40px rgba(0, 0, 0, 0.22);
}
```

#### B1.3 `data-theme` Strategy

- **Default:** light. `<html data-theme="light">` (or no attribute + `:root` default; implementation should set attribute explicitly).
- **Initial load:** inline head script before CSS paint reads `localStorage.getItem('rw-theme')`; if absent, use `window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'`; set `document.documentElement.dataset.theme`.
- **Toggle:** nav button toggles `light`/`dark`, updates `data-theme`, persists to `localStorage`.
- **No FOUC:** inline script only sets attribute; CSS handles all colors via variables.
- **System change:** if user has not explicitly chosen (no stored value), listen to `matchMedia` change and update; if user has chosen, preserve choice.

```html
<script>
  (function () {
    var stored = localStorage.getItem('rw-theme');
    var theme = stored || (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
    document.documentElement.dataset.theme = theme;
  })();
</script>
```

### B2. Typography

#### B2.1 Families

| Role | Family | Weights/styles | Fallback | Usage |
|---|---|---|---|---|
| Display / Editorial | Newsreader | 400, 500, 600; italic 400/500 for rare emphasis | Georgia, "Times New Roman", serif | H1, H2, display quotes, section lead phrases |
| Body / UI | Instrument Sans | 400, 500, 600 | system-ui, -apple-system, "Segoe UI", sans-serif | Body, nav, buttons, labels, captions, UI, form controls |

**Loading:** Google Fonts or self-hosted WOFF2. Use `font-display: swap`. Preload primary text weights. Limit to loaded weights: Newsreader 400/500/600 + 400 italic; Instrument Sans 400/500/600. No variable font required, but acceptable if file size is smaller.

```html
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Instrument+Sans:wght@400;500;600&family=Newsreader:ital,opsz,wght@0,6..72,400;0,6..72,500;0,6..72,600;1,6..72,400;1,6..72,500&display=swap" rel="stylesheet">
```

#### B2.2 Type Scale

| Token | Size | Line height | Tracking | Weight | Family | Usage |
|---|---:|---:|---:|---:|---|---|
| Display / H1 | `--text-3xl` 48-76px | 1.05 | -0.03em | 500 | Newsreader | Hero headline only |
| H2 | `--text-2xl` 38-56px | 1.1 | -0.02em | 500 | Newsreader | Section headings |
| H3 | `--text-lg` 22-28px | 1.2 | -0.01em | 500 | Newsreader | Feature titles, card titles |
| Lead | `--text-md` 18-20px | 1.6 | 0 | 400 | Instrument Sans | Hero subcopy, section intros |
| Body | `--text-base` 16-17px | 1.65 | 0 | 400 | Instrument Sans | Default body |
| Body Small | `--text-sm` 14-15px | 1.6 | 0 | 400/500 | Instrument Sans | Secondary UI, footer, captions |
| Meta / Label | `--text-xs` 12-13px | 1.5 | 0.04em | 500/600 | Instrument Sans | Eyebrows, labels, timestamps; uppercase sparingly |
| Button | 1rem / 16px | 1 | 0 | 500 | Instrument Sans | Buttons/CTAs |
| Nav | 0.9375rem / 15px | 1 | 0 | 500 | Instrument Sans | Desktop nav links |

**Typographic rules:** Max line length 62-68ch for body. Headlines balance with `text-wrap: balance`. Paragraphs use `text-wrap: pretty` where supported. No all-caps headlines. Eyebrows may be uppercase with `--tracking-wide`.

### B3. Spacing Scale

| Token | rem | px | Primary use |
|---|---:|---:|---|
| `--space-1` | 0.25 | 4 | Icon gaps, tight internal spacing |
| `--space-2` | 0.5 | 8 | Small gaps, badge padding |
| `--space-3` | 0.75 | 12 | Compact UI padding |
| `--space-4` | 1 | 16 | Default gap, input padding |
| `--space-5` | 1.5 | 24 | Card padding, stack gap |
| `--space-6` | 2 | 32 | Component gaps, mobile section padding |
| `--space-7` | 3 | 48 | Large component spacing |
| `--space-8` | 4 | 64 | Section internal spacing |
| `--space-9` | 6 | 96 | Desktop section padding |
| `--space-10` | 8 | 128 | Hero/nature interlude major spacing |

**Section rhythm:** Desktop sections `padding-block: clamp(5rem, 8vw, 7.5rem)` (80-120px). Mobile `padding-block: 4rem` (64px). Hero top padding accounts for fixed nav: `calc(var(--header-height) + clamp(3rem, 6vw, 6rem))`.

### B4. Elevation, Borders, Radii

| Token | Value | Usage |
|---|---|---|
| `--radius-sm` | 6px | Small chips, inner UI elements |
| `--radius-md` | 12px | Inputs, small cards, buttons |
| `--radius-lg` | 16px | Cards, feature panels |
| `--radius-xl` | 24px | Hero preview frame, large media |
| `--radius-pill` | 999px | Pills/badges only when needed; avoid overuse |
| `--border-width` | 1px | Default border |
| `--shadow-soft` | `0 1px 2px rgba(28,28,25,.04), 0 8px 24px rgba(28,28,25,.04)` | Subtle card lift |
| `--shadow-elevated` | `0 2px 4px rgba(28,28,25,.04), 0 16px 40px rgba(28,28,25,.06)` | Hero product preview |

**Rules:** Borders are primary separation. Shadows are quiet and used only for preview/elevated surfaces. No drop-shadow glows. No glass blur.

### B5. Iconography

- **Style:** Outline, 1.5px stroke, round caps/joins, 24x24 grid.
- **Color:** `currentColor`; default `--text-secondary`, active `--accent`.
- **Set:** Inline SVGs; no icon font. Needed icons: menu, close, sun/moon, arrow-right, phone, video, send, lock/shield, users/room, message, chevron-down (optional).
- **Size:** 20px in buttons, 24px standalone, 16px inline meta.

### B6. CSS Variable Organization

```css
/* styles.css order */
@layer reset, tokens, base, layout, components, utilities, motion;
/* 1. reset */
/* 2. :root tokens + [data-theme="dark"] */
/* 3. base element styles */
/* 4. layout: .container, .grid, .section */
/* 5. components: nav, hero, preview, feature, etc. */
/* 6. utilities: .sr-only, .stack, .muted */
/* 7. motion: reveals, transitions, reduced motion */
```

---

## C — Component Blueprint

### C0. Global Page Structure

```text
<body>
  <a class="skip-link" href="#main">Skip to content</a>
  <header class="site-header">…nav…</header>
  <main id="main">
    <section id="hero" class="section hero">…</section>
    <div class="horizon-divider-wrap">…svg…</div>
    <section id="features" class="section section--alt features">…</section>
    <section id="privacy" class="section privacy">…</section>
    <section id="interlude" class="section interlude">…</section>
    <section id="how-it-works" class="section section--alt how">…</section>
    <section id="waitlist" class="section final-cta">…</section>
  </main>
  <footer class="site-footer">…</footer>
</body>
```

---

### C1. Navigation

#### Purpose
Orient users, reinforce brand, provide access to key sections and primary CTA. Conventional, quiet, always readable.

#### Desktop (>=960px)
| Property | Spec |
|---|---|
| Layout | Fixed/sticky top, full width, height 72px (`--header-height`). Inner container max 1200px, flex row, space-between, align-center. |
| Background | Default transparent/solid `var(--bg)`. On scroll: `color-mix(in srgb, var(--bg) 97%, transparent)` with subtle bottom border; no backdrop blur/glassmorphism (solid background keeps it calm and compliant). |
| Border | Bottom 1px `var(--border-subtle)` appears on scroll after 8px. |
| Brand | Left: horizon mark (24x24 visual box) + "Remainwith" wordmark in Instrument Sans 600, 1.125rem, `--text`, letter-spacing -0.01em. Entire brand is link to `#hero` / top. |
| Links | Center/right: Features, Privacy, How it works, GitHub/source (optional). Instrument Sans 500, 15px, `--text-secondary`. Hover: `--text`. Active/current section: `--text` with subtle 2px bottom indicator or color only. |
| Actions | Right: theme toggle icon button (40x40), secondary "Sign in" text/link **[Planned - app route]**, primary "Join waitlist" / "Get early access" button. Primary CTA can anchor to `#waitlist` in static landing page. |
| Spacing | Nav link gap 32px; action gap 12px; container padding inline `--container-pad`. |

#### Mobile (<960px)
| Property | Spec |
|---|---|
| Layout | Same 72px header. Brand left, theme toggle + hamburger right. |
| Menu | Hamburger opens full-width panel below header or right-side sheet (preferred: top panel, pushes no content, overlays with `--surface` background). Max-height calc(100dvh - 72px), overflow auto. |
| Panel contents | Vertical nav links (48px min tap height), divider, primary CTA full width, secondary link. |
| Close | Hamburger becomes close icon; `Escape` closes; click outside closes; focus trapped while open. |
| Motion | Opacity + translateY(-8px) to 0, 240ms `--ease-enter`. Reduced motion: instant. |

#### Interaction/Accessibility
- Skip link visible on focus.
- `aria-label="Primary"` on nav, `aria-expanded`, `aria-controls` on menu button.
- Focus ring: `2px solid var(--focus)`, offset 3px.
- Theme toggle label: "Switch to dark theme" / "Switch to light theme".

---

### C2. Hero

#### Purpose
Communicate Quiet Connection, establish trust, and show a realistic product preview. Primary conversion: waitlist/early access; secondary: see how it works.

#### Visual Hierarchy
1. Eyebrow/meta (small)
2. H1 headline (dominant)
3. Supporting copy (lead)
4. CTA row
5. Product preview (large, right on desktop / below on mobile)
6. Small trust note / roadmap honesty line

#### Desktop Layout (>=960px)
| Property | Spec |
|---|---|
| Container | Max 1200px, 12-col grid, gap 24px. |
| Left column | Col 1-5 (5 cols). Vertical stack, centered vertically relative to preview. |
| Right column | Col 6-12 (7 cols). Product preview. |
| Section padding | Top: calc(72px + 80px) = 152px; bottom: 96px. |
| Background | `--bg`. Subtle radial/linear wash optional: `linear-gradient(180deg, var(--bg) 0%, var(--bg-alt) 100%)` very low contrast; no visible gradient effect. |

#### Content
| Element | Spec |
|---|---|
| Eyebrow | "A calmer place to talk" - Instrument Sans 12px, 600, uppercase, tracking 0.04em, `--text-muted` (large/meta use acceptable). |
| H1 | "A little less noise.\nA little more connection." - Newsreader, `--text-3xl`, 500, `--text`, `--leading-tight`, max 10ch per line feel / balance. "connection" may be italicized *optionally* only if it remains readable; default no italic. |
| Lead | "Remainwith is being rebuilt as a quiet space for conversations, shared rooms, and voice or video calls." Instrument Sans, `--text-md`, 400, `--text-secondary`, max 52ch. |
| Primary CTA | "Join the waitlist" - filled accent button, anchors `#waitlist`. |
| Secondary CTA | "See how it works" - ghost/text button with arrow-right icon, anchors `#how-it-works`. |
| Trust note | "In active rebuild. Core communication first; privacy claims only when verified." Instrument Sans 13px, `--text-muted`, small dot/horizon mark prefix optional. |

#### Hero Product Preview — Detailed Structure

**Frame:** `--surface-elevated`, border 1px `--border`, radius 24px, `--shadow-elevated`, overflow hidden. Aspect target ~4:3 on desktop; min-height 520px, max-width 680px. Top bar 44px with subtle window controls (3 neutral dots, decorative) or simple app chrome - no OS branding.

**Label:** Small caption below preview: "Illustrative product preview - interface direction, not final shipped UI." Instrument Sans 12px, `--text-muted`.

**Internal layout (desktop preview, 680x520 reference):**

```text
┌──────────────────────────────────────────────────────────────┐ Preview Frame
│ ● ● ●                        Remainwith            [☀/☾]    │ App chrome 44px
├──────────────┬───────────────────────────────────────────────┤
│ Spaces       │  Morning check-in            [Phone] [Video]  │ Header 56px
│              │  3 people · quiet room       [Room]           │
│ ● Alex       ├───────────────────────────────────────────────┤
│   "See you…" │                                               │
│              │  [A] Alex  9:12 AM                            │
│ ● Morning…   │  ┌──────────────────────────────┐             │
│   "I'll make │  │ Made tea and opened the      │             │
│              │  │ windows. No rush today.      │             │
│ ○ Design     │  └──────────────────────────────┘             │
│   "Shared…"  │                                               │
│              │              ┌──────────────────────────┐ [Y] │
│ + New room   │              │ That sounds peaceful.    │     │
│              │              │ I'll join in ten.        │     │
│              │              └──────────────────────────┘     │
│              │                                  9:14 AM      │
│              │  [M] Mina  9:15 AM                            │
│              │  ┌──────────────────────────────┐             │
│              │  │ I dropped the link to the    │             │
│              │  │ shared room below.           │             │
│              │  └──────────────────────────────┘             │
│              ├───────────────────────────────────────────────┤
│ [Avatar]     │  [ + ]  Write a message…             [Send]   │ Composer 64px
│ You          │                                               │
└──────────────┴───────────────────────────────────────────────┘
```

#### Preview Component Specs

| Area | Dimensions / layout | Content | Styling | Status |
|---|---|---|---|---|
| **Sidebar** | 180px width desktop, border-right 1px `--border-subtle`, padding 16px. | "Spaces" label (12px muted uppercase), 3 conversation items, "+ New room" ghost button. | Background `--surface`; active item `--accent-soft` radius 10px. | Layout **[Illustrative]**; rooms/groups concept **[Planned/Core direction]**. |
| **Conversation nav items** | 44px min height, padding 10px 12px, gap 8px. | Avatar dot/initial (24px), name (14px/500), last message preview (12px/400 muted, truncated). | Active: name `--text`, bg `--accent-soft`. Inactive: `--text-secondary`. Unread dot: 6px `--accent` (use sparingly, one item). | **[Illustrative]** |
| **Active header** | 56-64px, padding 16px 20px, border-bottom `--border-subtle`, flex row align-center. | Title "Morning check-in" (16px/600 Instrument Sans), subtitle "3 people · quiet room" (13px muted). Right controls: icon buttons for phone, video, "Room" pill button. | Background `--surface-elevated`. Controls 32px icon buttons, border `--border-subtle`, radius 8px. | Conversation/call/room controls **[Planned]**; labels illustrative. |
| **Presence indicators** | 8px circle on avatar, border 2px `--surface-elevated`. | Green/moss for present: use `--accent` (not bright green). Absent: `--text-muted` at 40% or hidden. | Only in sidebar/avatar; no pulsing animation. | **[Planned]** |
| **Message history** | Flex column, gap 16px, padding 20px, overflow hidden. | 3 messages: 2 incoming, 1 outgoing. Each has avatar (28px), name, timestamp, bubble. | Background `--surface-elevated`. | **[Illustrative]** sample content. |
| **Incoming bubble** | Max 72% width, align left. Padding 12px 14px, radius 14px 14px 14px 4px. | Text 14px/1.55 `--text`. | Bg `--bg-alt`, border 1px `--border-subtle`. | **[Illustrative]** |
| **Outgoing bubble** | Max 72% width, align right. Padding 12px 14px, radius 14px 14px 4px 14px. | Text 14px/1.55 `--accent-fg`. | Bg `--accent`, no border. | **[Illustrative]** |
| **Timestamps/avatars** | Avatar 28px circle, initials, `--accent-soft` bg, `--accent` text 11px/600. Timestamp 12px `--text-muted`. | "9:12 AM", "9:14 AM". | Muted, secondary. | **[Illustrative]** |
| **Composer** | 64px, border-top `--border-subtle`, padding 12px 16px, flex gap 12px. | "+" attachment/room affordance icon button (32px), input placeholder "Write a message…" (fills), send icon button (36px, accent bg). | Input bg `--bg`, border `--border`, radius 10px, 40px height. Send disabled-looking until focus not necessary; show as active accent for clarity. | Messaging **[Core direction]**; attachment specifics **[Planned]**. |
| **Voice/video controls** | Header right: 32px icon buttons with phone/video SVG. | Tooltips/aria-labels "Start voice call", "Start video call". | Hover: `--bg-alt`. Icons 18px. | **[Planned - Phase 7]**. |
| **Shared room entry point** | "Room" pill in header or "+ New room" in sidebar. | "Room" label with users icon. | Border `--border`, text 13px/500, radius 8px, padding 6px 10px. | **[Planned/Core direction]**. |

#### Hero Responsive Behavior
- **<960px:** Single column. Copy above preview. Preview becomes full-width, max 680px centered. Sidebar can collapse to top horizontal conversation strip or be simplified to active conversation only.
- **<640px:** Preview simplifies: hide sidebar, show header + 2 messages + composer. Height ~420px. CTAs stack full width.
- **<400px:** Reduce preview chrome, keep message readability, 14px minimum text.

---

### C3. Feature Modules (3 editorial alternating)

#### Purpose
Explain the three core product directions through calm editorial storytelling. Not a SaaS feature grid.

#### Section Layout
- Background: `--bg-alt`. Padding: `clamp(5rem,8vw,7.5rem)` block.
- Section intro: centered or left-aligned, max 640px. Eyebrow "What Remainwith is for", H2 "Space for the conversations that matter.", lead paragraph.
- 3 modules, stacked with 96px gap desktop / 64px mobile. Each module is 2-col grid: text + visual. Alternate visual side (module 1 image right, module 2 left, module 3 right).

#### Module Template

| Property | Spec |
|---|---|
| Grid | 12 cols, gap 24px. Text 5 cols, visual 6 cols, 1 col gutter. Alternate by reversing grid areas. |
| Text block | Eyebrow (12px uppercase muted), H3 Newsreader 28-34px, body 16-17px `--text-secondary` max 48ch, optional short supporting list (3 items max, simple line icons/checkless dots). |
| Visual | Aspect 4:5 or 5:4 depending image; radius 16px; border 1px `--border-subtle`; overflow hidden. Image `object-fit: cover`. Subtle surface overlay optional. |
| Spacing | Text vertical gap 16px; module padding 0. |

#### Module Content

| # | Eyebrow | Title | Body | Visual direction | Status |
|---|---|---|---|---|---|
| 1 | Conversations | "Talk without the noise." | "A clear, calm space for everyday messages. Read, reply, and return without fighting an endless feed." | Quiet close-up: notebook, tea, window light, or calm desk; no people faces required. Alternatively a cropped UI detail of message thread. | Messaging **[Core direction]** |
| 2 | Shared rooms | "Gather in rooms that feel intentional." | "Create spaces for small groups, ongoing check-ins, or shared moments. Rooms are meant to feel welcoming, not overwhelming." | Misty forest path/two chairs in nature/peaceful architecture in nature. | Rooms/groups **[Core direction, Planned implementation]** |
| 3 | Voice and video | "Hear each other, clearly." | "Move from text to voice or video when it matters. Calls are being built with privacy-first architecture and careful rollout." | Calm lake/mountain horizon at dawn; subtle overlay caption "Calls in planned rollout" if needed. | Calls **[Planned - Phase 7]**; E2EE **[Planned - Phase 8, not claimed complete]** |

#### Responsive
- **<960px:** Stack text above visual for all modules (no alternation). Visual full width, aspect 16:10.
- **<640px:** Gap 40px, H3 scales down.

---

### C4. Privacy

#### Purpose
Build trust with honest, concrete privacy posture. No security theater.

#### Layout
- Background: `--bg`. Two-column desktop: left editorial copy, right calm proof points/card stack.
- Grid: 12 cols, left 5 cols, right 6 cols, offset 1.
- Padding: section standard.

#### Content
| Element | Spec |
|---|---|
| Eyebrow | "Privacy, with care" |
| H2 | "Built to be trustworthy, not loud about it." |
| Body | "Remainwith is being rebuilt with privacy as a product constraint, not a marketing badge. We only make claims that match implemented and tested behavior." |
| Proof points | 3 items, each with small line icon, title, 1-2 line description. |

#### Proof Points (honest)

| Icon | Title | Description | Status |
|---|---|---|---|
| Shield/lock outline | Privacy-first architecture | Authentication, access control, and data boundaries are part of the rewrite from the start. | **[In progress / planned by architecture]** |
| Key/signal outline | Media E2EE is planned, not claimed | Mandatory SFrame media E2EE is on the roadmap for calls and will only be claimed after Phase 8 security tests pass. | **[Planned - Phase 8]** |
| Cloud/simple server outline | Clear infrastructure choices | The rewrite targets Cloudflare Workers, D1, R2, Durable Objects, and Realtime SFU - documented in the public migration tracker. | **[Confirmed direction]** |

#### Visual Treatment
- Right side: a quiet `--surface` card (radius 16px, border `--border`, padding 32px) containing proof points separated by subtle `--border-subtle` rules. No lock-hero graphics, no shield 3D.
- Optional small horizon contour at low opacity in card background.

#### Responsive
- **<960px:** Stack; proof card below copy.
- **<640px:** Card padding 24px.

---

### C5. Nature Interlude

#### Purpose
Emotional breathing space. Reinforce "connection in calm places" metaphor. Not a content-heavy section.

#### Layout
- Full-width section with inner container max 1200px. Background `--bg-alt` or image-led.
- Desktop: image panel 100% width of container, aspect 21:9, min-height 360px, max-height 520px, radius 24px, overflow hidden.
- Overlay: subtle linear gradient bottom-to-top `rgba(20,22,19,0.35)` to transparent for text legibility only if text is over image. Prefer text below or beside image if contrast is risky.

#### Content
| Element | Spec |
|---|---|
| Image | Quiet nature scene: misty lake, mountain horizon, or forest path at dawn. Low saturation, natural light. |
| Quote/caption | "Connection doesn't need to be loud." - Newsreader italic or 500, `--text-lg`, max 20ch. |
| Attribution/meta | Optional small caption "A quieter pace, by design." Instrument Sans 13px muted. |

#### Image Guidance
- Use a real, licensed photograph or a local placeholder with clear replacement note. Do not generate AI-fantasy landscapes.
- Provide `srcset`/sizes and `loading="lazy"`.
- Alt text: descriptive, e.g., "Misty lake and distant hills at dawn" - not "nature interlude image".

#### Responsive
- **<960px:** Aspect 16:9, radius 16px.
- **<640px:** Aspect 4:3, min-height 280px; quote below image.

---

### C6. How It Works

#### Purpose
Set expectations for the rebuild and early access flow. Simple, honest, three steps.

#### Layout
- Background: `--bg-alt`. Section intro centered. Three step cards/columns below.
- Desktop: 3 columns, gap 24px, equal width. Each step has number/marker, title, description.
- Step marker: small horizon-inspired dot/line marker or simple numeral in Instrument Sans 13px 600 `--accent` inside 32px circle with `--accent-soft` bg. No giant numbers.

#### Steps

| Step | Title | Description | Status |
|---|---|---|---|
| 01 | Join the early list | Leave your email so we can let you know when the new Remainwith is ready to explore. | **[Planned]** |
| 02 | Follow the rebuild | We're building in the open through the migration tracker and careful, phased releases. | **[Confirmed process]** |
| 03 | Step into a calmer space | Start with conversations and shared rooms first, then voice and video as they roll out. | **[Planned rollout]** |

#### Visual Details
- Cards: `--surface` or transparent on alt bg; border 1px `--border-subtle`; radius 16px; padding 32px.
- H3: Instrument Sans 20px 600 (UI-ish clarity) or Newsreader 24px 500; choose Instrument Sans for process clarity.
- Body: 15-16px `--text-secondary`.
- Optional thin connecting horizon line behind steps on desktop at marker level, very low opacity.

#### Responsive
- **<960px:** 3 columns may become 1 column stack or 2+1; prefer single column stack for clarity.
- **<640px:** Cards full width, padding 24px.

---

### C7. Final CTA

#### Purpose
Convert interested visitors into waitlist/early access signups without pressure.

#### Layout
- Background: `--bg` or subtle `--bg-alt` with faint horizon contour at 6% opacity behind content.
- Centered content, max 720px. Padding generous: 96-128px block.
- No card required; can be open section with strong typography.

#### Content
| Element | Spec |
|---|---|
| Eyebrow | "Early access" |
| H2 | "A quieter place to connect is taking shape." |
| Body | "Join the list for updates as Remainwith rebuilds conversations, shared rooms, and calls with care." |
| Form | Single email input + submit button. Inline on desktop, stacked on mobile. |
| Microcopy | "No noise. Just occasional updates." 13px muted. |
| Secondary | "View the migration on GitHub" text link. |

#### Form Spec
| Property | Spec |
|---|---|
| Input | Height 48px, radius 12px, border 1px `--border`, bg `--surface-elevated`, padding 0 16px, font Instrument Sans 16px. Placeholder `--text-muted`. |
| Label | Visible label "Email address" above input (14px/500) or sr-only with aria-label; prefer visible for accessibility. |
| Button | "Join waitlist", height 48px, padding 0 24px, accent fill. |
| Layout | Desktop: input flex 1 + button auto, gap 12px, max 480px. Mobile: stacked, full width. |
| Validation | Native `type="email" required`. Error message below in `#8B4A4A` (light) / `#D08A8A` (dark) - add semantic error token in implementation; keep muted, not alarming. Success state replaces form with calm confirmation: "You're on the list. We'll be in touch." |
| Privacy | "We'll only use your email for Remainwith updates." small muted text. |

#### Accessibility
- Form has `<form>`, label, `autocomplete="email"`, `inputmode="email"`.
- Error announced with `aria-live="polite"`.
- Success message focusable or announced.

---

### C8. Footer

#### Purpose
Close the page calmly, provide essential links, reinforce brand.

#### Layout
- Background: `--bg`, border-top 1px `--border-subtle`. Padding 48px top, 32px bottom.
- Desktop: 4-column or 3-column grid: brand + short description; Product links; Project links; small legal/meta. Bottom bar with copyright and theme note.
- Mobile: stacked, gap 32px.

#### Content
| Column | Items |
|---|---|
| Brand | Horizon mark + Remainwith wordmark. Short line: "A calmer place for conversations, rooms, and calls." |
| Product | Features, Privacy, How it works, Join waitlist (anchors) |
| Project | GitHub, Migration tracker (`MIGRATION.md` in repo / GitHub URL), Docs **[if public]** |
| Status/meta | "In active rebuild" small badge/text. Copyright `© 2026 Remainwith`. |

#### Styling
- Links 14px `--text-secondary`, hover `--text`.
- Column headings 12px uppercase 600 tracking wide `--text-muted`.
- No newsletter duplicate; final CTA handles waitlist.

---

## D — Motion Specification

### D1. Easing & Durations

| Token | Value | Usage |
|---|---|---|
| `--ease-standard` | `cubic-bezier(0.2, 0.8, 0.2, 1)` | Default UI transitions, hover, layout shifts |
| `--ease-soft` | `cubic-bezier(0.25, 0.1, 0.25, 1)` | Gentle opacity/color transitions |
| `--ease-enter` | `cubic-bezier(0.16, 1, 0.3, 1)` | Reveals, menu open, toast/success |
| `--duration-fast` | `160ms` | Hover/focus color, icon shifts |
| `--duration-base` | `240ms` | Buttons, nav, menu, form states |
| `--duration-slow` | `480ms` | Larger surface transitions, image fade |
| `--duration-reveal` | `700ms` | Scroll reveals (opacity/translate) |

### D2. Interaction States

| Component | Default | Hover | Active | Focus-visible | Disabled |
|---|---|---|---|---|---|
| Primary button | bg `--accent`, text `--accent-fg` | bg `--accent-hover`, translateY(-1px) optional very subtle | translateY(0), brightness 0.98 | 2px `--focus` ring, 3px offset | opacity 0.45, cursor not-allowed |
| Secondary/ghost button | transparent, text `--text`, border `--border` or none | bg `--bg-alt` / `--accent-soft` | bg slightly darker | focus ring | opacity 0.45 |
| Nav link | `--text-secondary` | `--text` | `--text` | focus ring | n/a |
| Text input | border `--border`, bg `--surface-elevated` | border `rgba(text,0.18)` | n/a | border/focus ring `--focus` | opacity 0.5 |
| Card/link card | border `--border-subtle` | border `--border`, shadow `--shadow-soft` only if interactive | same | focus ring | n/a |
| Theme toggle | icon `--text-secondary` | bg `--bg-alt`, icon `--text` | scale 0.98 | focus ring | n/a |

All state transitions use `transition-property: color, background-color, border-color, box-shadow, transform, opacity; transition-duration: var(--duration-fast); transition-timing-function: var(--ease-standard);`. Avoid transitioning layout properties.

### D3. Scroll Behavior

- **No scroll-jacking.** Native scroll only. `scroll-behavior: smooth` for anchor links, but disabled under reduced motion.
- **Reveal strategy:** IntersectionObserver adds `.is-visible` to `.reveal` elements. Default reveal: `opacity: 0; transform: translateY(16px);` -> `opacity: 1; transform: translateY(0);` over `--duration-reveal` with `--ease-enter`.
- **Stagger:** Only within a group (hero copy, step cards). Max stagger 80ms per item, max 3 items staggered. Use `transition-delay` via CSS custom property `--delay`.
- **Threshold:** 0.15, rootMargin `0px 0px -10% 0px`. Once revealed, unobserve (no re-hide).
- **Parallax:** none. Nature interlude may use static background or simple image; no scroll-speed effects.

```js
const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
if (!prefersReduced && 'IntersectionObserver' in window) {
  const io = new IntersectionObserver((entries) => {
    for (const e of entries) {
      if (e.isIntersecting) {
        e.target.classList.add('is-visible');
        io.unobserve(e.target);
      }
    }
  }, { threshold: 0.15, rootMargin: '0px 0px -10% 0px' });
  document.querySelectorAll('.reveal').forEach(el => io.observe(el));
} else {
  document.querySelectorAll('.reveal').forEach(el => el.classList.add('is-visible'));
}
```

### D4. Reduced Motion Behavior

```css
@media (prefers-reduced-motion: reduce) {
  html { scroll-behavior: auto; }
  *, *::before, *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
    scroll-behavior: auto !important;
  }
  .reveal { opacity: 1; transform: none; }
}
```

JS also checks `prefers-reduced-motion` before setting up observers/animations.

### D5. Guardrails

- No continuous decorative animation.
- No parallax, no scroll-linked transforms.
- No auto-playing video. Nature interlude is static image.
- No hover-only information.
- Motion total per interaction <= 480ms, reveals <= 700ms.
- Max simultaneous animated elements in viewport: 4.

---

## E — Responsive Blueprint

### E1. Grid System

| Property | Desktop (>=960px) | Tablet (640-959px) | Mobile (<640px) |
|---|---|---|---|
| Columns | 12 | 8 | 4 |
| Gutter | 24px | 24px | 16px |
| Margin | auto, max content 1200px | 24px | 20px |
| Container max | 1200px (`--container-max`) | 100% - 48px | 100% - 40px |
| Content padding | `--container-pad`: clamp(20px,4vw,32px) | 24px | 20px |

### E2. Breakpoints

| Name | Value | Key changes |
|---|---:|---|
| `sm` | 480px | Small phones: tighten hero type, stack CTAs full width, simplify preview. |
| `md` | 640px | Large phones/small tablets: form stacks, footer stacks, feature visuals full width. |
| `lg` | 960px | Primary layout switch: nav collapses to menu, hero becomes single column, feature alternation becomes stacked, privacy stacks. |
| `xl` | 1200px | Max container reached; wider screens add outer margin only. |
| `2xl` | 1440px | Optional: increase hero preview max-width slightly; no layout change required. |

```css
/* Mobile-first */
/* base: <640 */
/* @media (min-width: 640px) { ... } */
/* @media (min-width: 960px) { ... } */
/* @media (min-width: 1200px) { ... } */
```

### E3. Component Behavior by Breakpoint

| Component | <640 | 640-959 | >=960 |
|---|---|---|---|
| Nav | Hamburger panel, 72px height | Hamburger panel | Full inline nav + CTA |
| Hero | 1 col, H1 ~40-48px, CTAs stacked, preview simplified (no sidebar) | 1 col, preview full width | 2 col 5/7 split, preview full detail |
| Feature modules | Stacked, image 16:10 | Stacked, image 16:10 | Alternating 5/6 cols |
| Privacy | Stacked | Stacked | 2 col 5/6 |
| Nature interlude | 4:3 image, quote below | 16:9 | 21:9, quote overlay or below |
| How it works | 1 col cards | 1-2 col | 3 col |
| Final CTA | Form stacked | Form stacked or inline depending width | Inline form, centered |
| Footer | Stacked columns | 2 col grid | 3-4 col grid + bottom bar |

### E4. Touch & Mobile Considerations

- Tap targets >= 44x44px.
- Input font size >= 16px to prevent iOS zoom.
- `viewport` meta: `width=device-width, initial-scale=1`.
- Avoid hover-only interactions; all info visible.
- Use `dvh`/`svh` cautiously; hero should not depend on exact viewport height.
- Test at 320px width minimum.

---

## F — Implementation Handover

### F1. Target & Delivery

- **Final landing implementation:** static files in `docs/`: `index.html`, `styles.css`, `main.js`. No build step required; can be served by any static host/GitHub Pages.
- **Future Vue integration:** content and tokens map cleanly to Vue 3 Composition API + TypeScript + Vite + Bun. Components should be extractable into `frontend/src/components/landing/*` and `frontend/src/pages/HomePage.vue` or a dedicated marketing route.
- **Do not** introduce framework dependency for the docs landing page.

### F2. Component / File Architecture

```text
docs/
  index.html          # semantic markup, sections, content
  styles.css          # tokens, reset, layout, components, motion
  main.js             # theme toggle, mobile nav, reveal observer, form handling
  assets/             # optional: images, favicons, OG image
    images/
      nature-interlude.jpg
      nature-interlude.avif
      og-remainwith.jpg
    favicon.svg
```

**Future Vue mapping:**

```text
frontend/src/
  components/landing/
    LandingNav.vue
    LandingHero.vue
    HeroPreview.vue
    FeatureModule.vue
    PrivacySection.vue
    NatureInterlude.vue
    HowItWorks.vue
    FinalCta.vue
    LandingFooter.vue
    HorizonDivider.vue
  composables/
    useTheme.ts
    useReveal.ts
  assets/
    landing.css        # or split into tokens/base/components
  pages/
    HomePage.vue       # composes landing components
```

### F3. Reusable Component Inventory

| Component | Reuse | Props/inputs (Vue future) | Notes |
|---|---|---|---|
| `HorizonDivider` | Section breaks, brand mark | `variant: 'divider'|'mark'`, `tone: 'muted'|'accent'` | Inline SVG, decorative |
| `SectionIntro` | All sections | `eyebrow, title, lead, align` | Consistent heading rhythm |
| `Button` | CTA, form, nav | `variant: primary|secondary|ghost`, `href|type`, `icon` | 48px height default |
| `FeatureModule` | 3 modules | `eyebrow,title,body,image,reverse,status` | Alternating layout |
| `ProofPoint` | Privacy | `icon,title,body,status` | Honest status label optional |
| `StepCard` | How it works | `number,title,body` | Simple card |
| `ThemeToggle` | Nav | `theme, onToggle` | Accessible label updates |

### F4. Theme Implementation

- Inline head script sets `data-theme` before paint.
- `main.js` initializes toggle button, reads/writes `localStorage('rw-theme')`, updates `aria-label`.
- CSS uses only variables for themed values; no duplicated component colors.
- Images: nature photo should work in both themes; if needed, use subtle CSS overlay in dark mode (`filter: brightness(0.88) saturate(0.9)`) applied carefully.

### F5. Responsive Styling Approach

- Mobile-first CSS.
- Use CSS Grid for page layout, Flexbox for component internals.
- Use `clamp()` for type and section spacing.
- Container: `.container { width: min(100% - 2*var(--container-pad), var(--container-max)); margin-inline: auto; }`
- Avoid fixed heights except header/controls; use min-heights and padding.

### F6. Animation Implementation

- CSS transitions for hover/focus states.
- `.reveal` + `.is-visible` classes for scroll reveals.
- IntersectionObserver in `main.js`; unobserve after reveal.
- Reduced motion: media query disables transitions/transform; JS bypasses observer.
- No animation libraries.

### F7. Accessibility Checklist

- [ ] Semantic landmarks: `header`, `nav`, `main`, `section`, `footer`.
- [ ] One `h1`; section headings in order.
- [ ] Skip link.
- [ ] Visible focus states with >=3:1 contrast.
- [ ] Keyboard operable nav/menu/theme/form.
- [ ] Mobile menu: `aria-expanded`, `aria-controls`, focus trap, Escape closes.
- [ ] Color not sole indicator.
- [ ] `--text-muted` used only for large/meta/non-essential text.
- [ ] Images have alt text; decorative SVGs `aria-hidden`.
- [ ] Form labels, errors, success `aria-live`.
- [ ] `prefers-reduced-motion` respected.
- [ ] Tap targets >=44px.
- [ ] Language attribute `<html lang="en">`.

### F8. Image Optimization

| Asset | Format | Size guidance | Loading | Notes |
|---|---|---:|---|---|
| Nature interlude | AVIF + JPEG fallback | <=180KB AVIF, <=280KB JPEG | `loading="lazy"` | 1600px wide max, `srcset` 800/1200/1600 |
| OG image | JPEG/PNG | <=300KB | n/a | 1200x630, calm branded image |
| Favicon | SVG | <10KB | n/a | Horizon mark simple |
| Hero preview | HTML/CSS (preferred) | 0 image bytes | n/a | Build as markup; optional static PNG fallback only if needed |

### F9. Performance Budget (landing page)

| Metric | Budget |
|---|---:|
| Total transferred (initial, no lazy images) | <= 250KB gzip/br |
| JS | <= 10KB minified |
| CSS | <= 35KB minified |
| Fonts | <= 120KB total WOFF2 (subset if possible) |
| LCP element | Hero text or preview; target <2.5s on fast 4G |
| CLS | <0.05 |
| INP | <200ms |

### F10. Implementation Notes / Risks

- **Font loading:** If self-hosting, subset Latin and include only needed weights. Newsreader optical size axis is beneficial; keep `opsz`.
- **Preview realism:** Build hero preview with semantic HTML/CSS, not a raster screenshot, for sharpness and accessibility. Mark as illustrative in caption.
- **Waitlist form:** Static page has no backend. Default to `mailto:` fallback is poor UX; better: progressive enhancement with configurable endpoint placeholder (`data-endpoint`) and graceful "coming soon / email us" fallback. Document clearly.
- **Content honesty:** Keep "planned/in rebuild" cues visible near call/E2EE claims.
- **Existing app CSS:** Do not reuse `frontend/src/assets/main.css` for landing; it is scaffold styling with different tokens.

---

## G — Final Design Quality Audit

### G1. Nine Questions

| # | Question | Answer | Resolution |
|---|---|---|---|
| 1 | **Does this feel like a real product, not a concept?** | Mostly yes. The hero preview is detailed, the copy is concrete, and roadmap claims are labeled. Risk: without real screenshots, the preview can feel mockish. | Build preview in HTML/CSS with realistic sample content, timestamps, avatars, and controls; include "illustrative preview" caption; avoid perfect symmetry. |
| 2 | **Is the visual identity memorable?** | Yes, if executed tightly. The horizon contour, Newsreader/Instrument pairing, and moss-on-paper palette create a distinct calm identity. | Use the horizon motif sparingly and consistently; avoid adding secondary motifs; keep accent rare. |
| 3 | **Does the layout feel intentional?** | Yes. 12-col grid, alternating editorial modules, and clear section rhythm support intent. Risk: modules can become generic if visuals are weak. | Specify aspect ratios, spacing, and image direction; enforce max line lengths and consistent section intro pattern. |
| 4 | **Is the product clearly represented?** | Yes for direction; honestly qualified for status. Messaging/rooms/calls are clear. Journal is correctly de-emphasized. | Hero preview includes all required elements; each claim/status labeled existing/planned/illustrative where relevant. |
| 5 | **Does the motion feel refined?** | Yes. Motion is limited to opacity/translate reveals and state transitions, with reduced-motion support. | No parallax/scroll-jack; 700ms max reveals; 80ms stagger cap; observer unobserves after reveal. |
| 6 | **Does it work on mobile?** | Yes by plan. Single-column layouts, 44px targets, 16px inputs, simplified hero preview. Risk: preview density on small screens. | At <640px, hide sidebar and reduce to essential header/messages/composer; test at 320px. |
| 7 | **Is it accessible?** | Largely yes, with one managed token risk. `--text-muted` is borderline on light bg for small text. | Enforce `--text-muted` only for meta/large/non-essential text; use `--text-secondary` for essential small text; visible focus, semantic markup, reduced motion. |
| 8 | **Is it easy to implement cleanly?** | Yes. Static HTML/CSS/JS, token-driven styles, no animation library, clear component mapping to Vue. | Keep file structure simple; avoid complex JS; use CSS variables and BEM-like class names. |
| 9 | **What still feels weak or generic?** | Weak spots: nature imagery can become stock if poorly chosen; hero preview can feel like a generic chat mock; waitlist form may feel dead without backend; "calm" can drift into bland if spacing/type contrast is timid. | Resolve below. |

### G2. Weaknesses and Resolutions

| Weakness | Why it matters | Resolution |
|---|---|---|
| **Stock nature risk** | Generic nature photos undermine the "quiet, real" mood. | Use strict image direction: misty, desaturated-natural, quiet composition; no people posing, no saturated sunsets, no AI fantasy. Prefer one strong image over several mediocre ones. |
| **Preview can look like generic chat app** | Undermines product authenticity and memorability. | Include specific Remainwith cues: horizon mark in app chrome, "quiet room" subtitle, shared room entry point, voice/video controls, calm copy in messages. Keep layout conventional but styled with the design system. |
| **Static waitlist without backend** | Broken conversion flow damages trust. | Implement progressive enhancement: if no endpoint configured, show a calm fallback ("Email us at..." or "Waitlist opening soon") and never fake success. If endpoint added later, JS posts and shows success state. |
| **Calm can become bland** | Low-contrast, low-energy layouts can feel unfinished. | Use strong Newsreader headlines, confident scale contrast, generous whitespace, and one rich hero preview. Let typography and composition do the work, not decoration. |
| **Privacy messaging can overclaim** | Trust damage if E2EE/SFU/security claims are inaccurate. | Use exact roadmap language from README/MIGRATION; include "planned / only claimed after Phase 8 security tests pass" wherever media E2EE appears. |
| **Muted text accessibility** | Small muted text may fail AA. | Restrict `--text-muted` to meta/non-essential/>=14px UI; use `--text-secondary` for body and essential labels. |

### G3. Final Pre-Implementation Checklist

- [ ] Hero preview built as HTML/CSS with illustrative caption.
- [ ] No E2EE claim presented as shipped.
- [ ] Journal not featured as hero/primary capability.
- [ ] Horizon contour used max 3 times.
- [ ] Newsreader/Instrument Sans loaded with `swap`.
- [ ] Theme script prevents FOUC.
- [ ] Reduced motion disables reveals/transitions.
- [ ] Mobile preview simplified below 640px.
- [ ] Waitlist form has honest fallback.
- [ ] Images optimized and licensed.
- [ ] Lighthouse/axe pass before handoff.

---

## Appendix A — Copy Deck (Draft, implementation-ready)

| Location | Copy | Notes |
|---|---|---|
| Nav CTA | Join waitlist | Anchors to waitlist |
| Hero eyebrow | A calmer place to talk | |
| Hero H1 | A little less noise. / A little more connection. | Line break controlled |
| Hero lead | Remainwith is being rebuilt as a quiet space for conversations, shared rooms, and voice or video calls. | Factual direction |
| Hero secondary CTA | See how it works | |
| Hero note | In active rebuild. Core communication first; privacy claims only when verified. | Honesty cue |
| Features eyebrow | What Remainwith is for | |
| Features H2 | Space for the conversations that matter. | |
| Privacy H2 | Built to be trustworthy, not loud about it. | |
| Interlude quote | Connection doesn't need to be loud. | |
| How eyebrow | How it begins | |
| How H2 | A simple path into the rebuild. | |
| Final CTA H2 | A quieter place to connect is taking shape. | |
| Final CTA button | Join waitlist | |
| Footer tagline | A calmer place for conversations, rooms, and calls. | |

## Appendix B — Implementation Class Naming (suggested)

Use simple BEM-like names: `.site-header`, `.hero`, `.hero__grid`, `.hero__copy`, `.hero__preview`, `.preview`, `.preview__sidebar`, `.preview__message--outgoing`, `.feature`, `.feature--reverse`, `.privacy__proof`, `.interlude`, `.steps`, `.cta`, `.site-footer`. Keep selectors shallow.

## Appendix C — Status Legend

| Label | Meaning |
|---|---|
| **[Confirmed]** | Supported by current repo/docs/history. |
| **[Core direction]** | Explicit product direction in README/MIGRATION/audit. |
| **[Planned]** | On roadmap or scaffolded, not shipped/verified. |
| **[Illustrative]** | Visual/sample content for design communication only; not a product claim. |

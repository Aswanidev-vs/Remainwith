<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import BrandMark from '../components/BrandMark.vue'
import HorizonDivider from '../components/HorizonDivider.vue'
import ThemeToggle from '../components/ThemeToggle.vue'
import { useReveal } from '../composables/useReveal'

useReveal()

const route = useRoute()
const menuOpen = ref(false)
const scrolled = ref(false)
const waitlistEmail = ref('')
const waitlistStatus = ref<'idle' | 'error' | 'success' | 'fallback'>('idle')
const waitlistMessage = ref('')
const waitlistSubmitting = ref(false)
const waitlistEndpoint = (import.meta.env.VITE_WAITLIST_ENDPOINT as string | undefined) || '/api/waitlist'

const year = new Date().getFullYear()
const waitlistConfigured = computed(() => waitlistEndpoint.trim().length > 0)

function closeMenu() { menuOpen.value = false }
function toggleMenu() { menuOpen.value = !menuOpen.value }
function onScroll() { scrolled.value = window.scrollY > 8 }
function onKeydown(e: KeyboardEvent) { if (e.key === 'Escape') closeMenu() }

watch(() => route.fullPath, closeMenu)

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  document.removeEventListener('keydown', onKeydown)
})

async function submitWaitlist() {
  waitlistStatus.value = 'idle'
  waitlistMessage.value = ''
  const email = waitlistEmail.value.trim()
  if (!email) {
    waitlistStatus.value = 'error'
    waitlistMessage.value = 'Please enter your email address.'
    return
  }
  if (!waitlistConfigured.value) {
    waitlistStatus.value = 'fallback'
    waitlistMessage.value = 'Waitlist signups are not connected yet. For now, follow the rebuild on GitHub for updates.'
    return
  }
  waitlistSubmitting.value = true
  try {
    const base = (import.meta.env.VITE_API_BASE as string | undefined) ?? ''
    const endpoint = waitlistEndpoint.startsWith('http') ? waitlistEndpoint : `${base}${waitlistEndpoint}`
    const res = await fetch(endpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, source: 'landing' }),
    })
    const data = await res.json().catch(() => null)
    if (!res.ok) throw new Error(data?.error || 'Request failed')
    waitlistStatus.value = 'success'
    waitlistMessage.value = data?.message || "You're on the list. We'll be in touch with occasional updates."
    waitlistEmail.value = ''
  } catch (e: any) {
    waitlistStatus.value = 'error'
    waitlistMessage.value = e?.message || 'Something went wrong. Please try again in a moment.'
  } finally {
    waitlistSubmitting.value = false
  }
}
</script>

<template>
  <div class="landing">
    <a class="skip-link" href="#main">Skip to content</a>

    <header class="landing-header" :class="{ 'is-scrolled': scrolled }">
      <div class="container landing-header__inner">
        <a class="brand" href="#hero" aria-label="Remainwith home">
          <BrandMark />
          <span>Remainwith</span>
        </a>

        <nav class="landing-nav" aria-label="Primary">
          <a href="#features">Features</a>
          <a href="#privacy">Privacy</a>
          <a href="#how-it-works">How it works</a>
        </nav>

        <div class="landing-header__actions">
          <ThemeToggle />
          <RouterLink class="btn btn-ghost btn-sm btn--desktop" to="/login">Sign in</RouterLink>
          <a class="btn btn-primary btn-sm btn--desktop" href="#waitlist">Join waitlist</a>
          <button
            class="icon-btn mobile-menu-btn"
            type="button"
            :aria-expanded="menuOpen ? 'true' : 'false'"
            aria-controls="landing-mobile-nav"
            :aria-label="menuOpen ? 'Close menu' : 'Open menu'"
            @click="toggleMenu"
          >
            <svg v-if="menuOpen" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" aria-hidden="true">
              <path d="M6 6l12 12M18 6 6 18" />
            </svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" aria-hidden="true">
              <path d="M4 7h16M4 12h16M4 17h16" />
            </svg>
          </button>
        </div>
      </div>

      <nav id="landing-mobile-nav" class="mobile-nav" :class="{ 'is-open': menuOpen }" aria-label="Mobile primary">
        <a href="#features" @click="closeMenu">Features</a>
        <a href="#privacy" @click="closeMenu">Privacy</a>
        <a href="#how-it-works" @click="closeMenu">How it works</a>
        <div class="mobile-nav__actions">
          <RouterLink class="btn btn-secondary btn-block" to="/login">Sign in</RouterLink>
          <a class="btn btn-primary btn-block" href="#waitlist" @click="closeMenu">Join waitlist</a>
        </div>
      </nav>
    </header>

    <main id="main">
      <!-- Hero -->
      <section id="hero" class="hero" aria-labelledby="hero-title">
        <div class="container hero__grid">
          <div class="hero__copy">
            <p class="eyebrow hero__eyebrow reveal" style="--delay: 0ms">A calmer place to talk</p>
            <h1 id="hero-title" class="hero__title reveal" style="--delay: 80ms">
              <span>A little less noise.</span>
              <span>A little more connection.</span>
            </h1>
            <p class="hero__lead reveal" style="--delay: 160ms">
              Remainwith is being rebuilt as a quiet space for conversations, shared rooms, and voice or video calls.
            </p>
            <div class="hero__actions reveal" style="--delay: 240ms">
              <a class="btn btn-primary" href="#waitlist">Join the waitlist</a>
              <a class="btn btn-ghost" href="#how-it-works">
                See how it works
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14m-6-6 6 6-6 6"/></svg>
              </a>
            </div>
            <p class="hero__note reveal" style="--delay: 320ms">
              In active rebuild. Core communication first; privacy claims only when verified.
            </p>
          </div>

          <div class="reveal" style="--delay: 160ms">
            <div class="preview" role="img" aria-label="Illustrative product preview showing a calm chat room with messages and call controls">
              <div class="preview__chrome">
                <div class="preview__dots" aria-hidden="true"><span></span><span></span><span></span></div>
                <div class="preview__chrome-title">Remainwith</div>
                <BrandMark class="preview__chrome-mark" />
              </div>
              <div class="preview__body">
                <aside class="preview__sidebar" aria-hidden="true">
                  <div class="preview__sidebar-label">Rooms</div>
                  <div class="preview__room is-active"><span class="preview__room-dot"></span>Morning check-in</div>
                  <div class="preview__room"><span class="preview__room-dot"></span>Book circle</div>
                  <div class="preview__room"><span class="preview__room-dot"></span>Family room</div>
                  <div class="preview__room"><span class="preview__room-dot"></span>Weekend plans</div>
                </aside>
                <div class="preview__main">
                  <div class="preview__main-header">
                    <div>
                      <div class="preview__main-title">Morning check-in</div>
                      <div class="preview__main-sub">A quiet room for close friends</div>
                    </div>
                    <div class="preview__call-actions" aria-hidden="true">
                      <span class="preview__call-btn">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07A19.5 19.5 0 0 1 3.69 12a19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 2.6 1.18h3a2 2 0 0 1 2 1.72c.127.96.361 1.903.7 2.81a2 2 0 0 1-.45 2.11L6.91 8.91a16 16 0 0 0 6.18 6.18l1.09-1.09a2 2 0 0 1 2.11-.45c.907.339 1.85.573 2.81.7A2 2 0 0 1 21 16.92Z"/></svg>
                      </span>
                      <span class="preview__call-btn">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="m16 13 5.223 3.482a.5.5 0 0 0 .777-.416V7.87a.5.5 0 0 0-.752-.432L16 10.5"/><rect x="2" y="6" width="14" height="12" rx="2"/></svg>
                      </span>
                    </div>
                  </div>
                  <div class="preview__messages" aria-hidden="true">
                    <div class="preview__msg preview__msg--in">
                      <div class="preview__msg-meta">Maya · 9:12 AM</div>
                      <div class="preview__bubble">Good morning. No rush today — just wanted to say hello.</div>
                    </div>
                    <div class="preview__msg preview__msg--out">
                      <div class="preview__msg-meta">You · 9:14 AM</div>
                      <div class="preview__bubble">Hello. I like that this feels quiet.</div>
                    </div>
                    <div class="preview__msg preview__msg--in">
                      <div class="preview__msg-meta">Maya · 9:15 AM</div>
                      <div class="preview__bubble">Want to hop on a quick call later?</div>
                    </div>
                  </div>
                  <div class="preview__composer" aria-hidden="true">
                    <div class="preview__composer-input">Write a message...</div>
                    <div class="preview__send">
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 14-7-4 14-2.5-5L5 12Z"/><path d="M12.5 14 19 5"/></svg>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <p class="preview__caption">Illustrative product preview — interface direction, not final shipped UI.</p>
          </div>
        </div>
      </section>

      <HorizonDivider />

      <!-- Features -->
      <section id="features" class="section section--alt" aria-labelledby="features-title">
        <div class="container">
          <div class="section__intro reveal">
            <p class="eyebrow">What Remainwith is for</p>
            <h2 id="features-title" class="section__title">Space for the conversations that matter.</h2>
            <p class="section__lead">A focused communication app, rebuilt around calm presence instead of constant noise.</p>
          </div>

          <div class="features__grid">
            <article class="feature reveal">
              <div class="feature__visual">
                <div class="feature__visual-inner">
                  <div class="mock-window" aria-hidden="true">
                    <div class="mock-window__bar"><span class="mock-window__bar-dot"></span>Conversation</div>
                    <div class="mock-msg">
                      <div class="mock-bubble mock-bubble--in">
                        <div class="mock-bubble__meta">Alex</div>
                        Thanks for making time. I've been thinking about what you said.
                      </div>
                      <div class="mock-bubble mock-bubble--out">
                        <div class="mock-bubble__meta">You</div>
                        I'm glad. We can take it slowly.
                      </div>
                      <div class="mock-bubble mock-bubble--in">
                        <div class="mock-bubble__meta">Alex</div>
                        That helps more than you know.
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <div class="feature__content">
                <p class="eyebrow feature__eyebrow">Conversations</p>
                <h3 class="feature__title">Messages with room to breathe.</h3>
                <div class="feature__body">
                  <p>Talk without the pressure of a feed. Remainwith is being designed for thoughtful conversations where presence matters more than performance.</p>
                  <p>The focus is simple: clear messaging, familiar patterns, and a calm interface that stays out of the way.</p>
                </div>
              </div>
            </article>

            <article class="feature feature--reverse reveal">
              <div class="feature__visual">
                <div class="feature__visual-inner">
                  <div class="mock-rooms" aria-hidden="true">
                    <div class="mock-room">
                      <div><div class="mock-room__name">Close friends</div><div class="mock-room__meta">4 people · private room</div></div>
                      <span class="mock-room__badge">Joined</span>
                    </div>
                    <div class="mock-room">
                      <div><div class="mock-room__name">Reading circle</div><div class="mock-room__meta">7 people · shared room</div></div>
                      <span class="mock-room__badge">Joined</span>
                    </div>
                    <div class="mock-room">
                      <div><div class="mock-room__name">Family</div><div class="mock-room__meta">Private space</div></div>
                      <span class="mock-room__badge">Joined</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="feature__content">
                <p class="eyebrow feature__eyebrow">Shared rooms</p>
                <h3 class="feature__title">Rooms for the people you keep close.</h3>
                <div class="feature__body">
                  <p>Create or join shared spaces for friends, family, or small groups. Rooms are meant to feel like places you return to, not channels you chase.</p>
                  <p>Group messaging and room foundations exist in the product direction; the rebuild is bringing them into a cleaner, more reliable experience.</p>
                </div>
              </div>
            </article>

            <article class="feature reveal">
              <div class="feature__visual">
                <div class="feature__visual-inner">
                  <div class="mock-call" aria-hidden="true">
                    <div class="mock-call__avatars">
                      <div class="mock-avatar">A</div>
                      <div class="mock-avatar">M</div>
                    </div>
                    <div class="mock-call__label">Voice call in progress · 03:24</div>
                    <div class="mock-call__controls">
                      <span class="mock-call__ctrl"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2M12 19v3"/></svg></span>
                      <span class="mock-call__ctrl"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="m16 13 5.223 3.482a.5.5 0 0 0 .777-.416V7.87a.5.5 0 0 0-.752-.432L16 10.5"/><rect x="2" y="6" width="14" height="12" rx="2"/></svg></span>
                      <span class="mock-call__ctrl mock-call__ctrl--end"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07A19.5 19.5 0 0 1 3.69 12a19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 2.6 1.18h3a2 2 0 0 1 2 1.72c.127.96.361 1.903.7 2.81a2 2 0 0 1-.45 2.11L6.91 8.91"/></svg></span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="feature__content">
                <p class="eyebrow feature__eyebrow">Voice &amp; video</p>
                <h3 class="feature__title">Hear each other, when words aren't enough.</h3>
                <div class="feature__body">
                  <p>Voice and video are part of Remainwith's core direction. The rebuild is moving toward Cloudflare Realtime for calls, with a focus on reliability and calm, usable controls.</p>
                </div>
                <p class="feature__note">Planned capability. Media E2EE for calls is a Phase 8 goal and will only be claimed after security tests pass.</p>
              </div>
            </article>
          </div>
        </div>
      </section>

      <!-- Privacy -->
      <section id="privacy" class="section" aria-labelledby="privacy-title">
        <div class="container privacy__grid">
          <div class="section__intro reveal" style="margin-bottom:0">
            <p class="eyebrow">Privacy &amp; trust</p>
            <h2 id="privacy-title" class="section__title">Built to be trustworthy, not loud about it.</h2>
            <p class="section__lead">Remainwith is being rebuilt with privacy as a product constraint, not a marketing badge. We only make claims that match implemented and tested behavior.</p>
          </div>

          <div class="privacy__points reveal">
            <article class="proof">
              <div class="proof__icon" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z"/></svg>
              </div>
              <div>
                <h3 class="proof__title">Privacy-first architecture</h3>
                <p class="proof__body">Authentication, access control, and data boundaries are part of the rewrite from the start, not bolted on later.</p>
                <span class="proof__status">In progress</span>
              </div>
            </article>
            <article class="proof">
              <div class="proof__icon" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
              </div>
              <div>
                <h3 class="proof__title">Media E2EE is planned, not claimed</h3>
                <p class="proof__body">Mandatory SFrame media E2EE is on the roadmap for calls and will only be claimed after Phase 8 security tests pass.</p>
                <span class="proof__status">Planned — Phase 8</span>
              </div>
            </article>
            <article class="proof">
              <div class="proof__icon" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M4 15a4 4 0 0 1 .8-7.9 5.5 5.5 0 0 1 10.7-1.2A4.5 4.5 0 0 1 19.5 15H4Z"/></svg>
              </div>
              <div>
                <h3 class="proof__title">Clear infrastructure choices</h3>
                <p class="proof__body">The rewrite targets Cloudflare Workers, D1, R2, Durable Objects, and Realtime — documented in the public migration tracker.</p>
                <span class="proof__status">Confirmed direction</span>
              </div>
            </article>
          </div>
        </div>
      </section>

      <!-- Nature interlude -->
      <section class="interlude" aria-label="Atmospheric quote">
        <div class="container">
          <div class="interlude__frame reveal">
            <div class="interlude__contour" aria-hidden="true">
              <svg viewBox="0 0 1440 120" fill="none" preserveAspectRatio="none">
                <path d="M0 74 C 120 74, 180 68, 280 56 C 380 44, 450 30, 560 34 C 670 38, 740 62, 820 66 C 900 70, 980 52, 1060 46 C 1140 40, 1210 50, 1320 58 C 1390 63, 1420 68, 1440 68" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke"/>
              </svg>
            </div>
            <div class="interlude__content">
              <p class="interlude__quote">"Connection doesn't need to be loud."</p>
              <p class="interlude__attr">A quieter pace, by design.</p>
            </div>
          </div>
        </div>
      </section>

      <!-- How it works -->
      <section id="how-it-works" class="section section--alt" aria-labelledby="how-title">
        <div class="container">
          <div class="section__intro section__intro--center reveal">
            <p class="eyebrow">How it begins</p>
            <h2 id="how-title" class="section__title">A simple path into the rebuild.</h2>
          </div>

          <div class="steps">
            <article class="step reveal" style="--delay: 0ms">
              <div class="step__num" aria-hidden="true">01</div>
              <h3 class="step__title">Join the early list</h3>
              <p class="step__body">Leave your email so we can let you know when the new Remainwith is ready to explore.</p>
            </article>
            <article class="step reveal" style="--delay: 80ms">
              <div class="step__num" aria-hidden="true">02</div>
              <h3 class="step__title">Follow the rebuild</h3>
              <p class="step__body">We're building in the open through the migration tracker and careful, phased releases.</p>
            </article>
            <article class="step reveal" style="--delay: 160ms">
              <div class="step__num" aria-hidden="true">03</div>
              <h3 class="step__title">Step into a calmer space</h3>
              <p class="step__body">Start with conversations and shared rooms first, then voice and video as they roll out.</p>
            </article>
          </div>
        </div>
      </section>

      <!-- Final CTA -->
      <section id="waitlist" class="section final-cta" aria-labelledby="cta-title">
        <div class="container">
          <div class="final-cta__inner reveal">
            <p class="eyebrow">Early access</p>
            <h2 id="cta-title" class="final-cta__title">A quieter place to connect is taking shape.</h2>
            <p class="final-cta__lead">Join the list for updates as Remainwith rebuilds conversations, shared rooms, and calls with care.</p>

            <form class="waitlist-form" @submit.prevent="submitWaitlist" novalidate>
              <div v-if="waitlistStatus === 'success'" class="waitlist-form__success" role="status" aria-live="polite">
                {{ waitlistMessage }}
              </div>
              <template v-else>
                <div class="waitlist-form__row">
                  <div class="field">
                    <label for="waitlist-email">Email address</label>
                    <input
                      id="waitlist-email"
                      v-model="waitlistEmail"
                      type="email"
                      name="email"
                      autocomplete="email"
                      inputmode="email"
                      placeholder="you@example.com"
                      :aria-describedby="waitlistMessage ? 'waitlist-feedback' : 'waitlist-hint'"
                      :aria-invalid="waitlistStatus === 'error' ? 'true' : undefined"
                    />
                  </div>
                  <button class="btn btn-primary" type="submit" :disabled="waitlistSubmitting">{{ waitlistSubmitting ? 'Joining…' : 'Join waitlist' }}</button>
                </div>
                <p
                  v-if="waitlistMessage"
                  id="waitlist-feedback"
                  :class="waitlistStatus === 'error' ? 'field-error' : 'field-hint'"
                  :role="waitlistStatus === 'error' ? 'alert' : 'status'"
                  aria-live="polite"
                >
                  {{ waitlistMessage }}
                </p>
                <p id="waitlist-hint" class="waitlist-form__hint">
                  No noise. Just occasional updates. We'll only use your email for Remainwith updates.
                </p>
              </template>
            </form>

            <p class="final-cta__secondary">
              <a href="https://github.com/Mischa-dev-844/Remainwith" target="_blank" rel="noopener noreferrer">View the rebuild on GitHub</a>
            </p>
          </div>
        </div>
      </section>
    </main>

    <footer class="site-footer">
      <div class="container">
        <div class="site-footer__grid">
          <div class="site-footer__brand">
            <a class="brand" href="#hero" aria-label="Remainwith home">
              <BrandMark />
              <span>Remainwith</span>
            </a>
            <p>A calmer place for conversations, rooms, and calls.</p>
            <p style="margin-top: var(--space-4)"><span class="status-pill">In active rebuild</span></p>
          </div>
          <div class="site-footer__col">
            <h3>Product</h3>
            <ul>
              <li><a href="#features">Features</a></li>
              <li><a href="#privacy">Privacy</a></li>
              <li><a href="#how-it-works">How it works</a></li>
              <li><a href="#waitlist">Join waitlist</a></li>
            </ul>
          </div>
          <div class="site-footer__col">
            <h3>Project</h3>
            <ul>
              <li><a href="https://github.com/Mischa-dev-844/Remainwith" target="_blank" rel="noopener noreferrer">GitHub</a></li>
              <li><a href="https://github.com/Mischa-dev-844/Remainwith/blob/main/MIGRATION.md" target="_blank" rel="noopener noreferrer">Migration tracker</a></li>
            </ul>
          </div>
          <div class="site-footer__col">
            <h3>Account</h3>
            <ul>
              <li><RouterLink to="/login">Sign in</RouterLink></li>
              <li><RouterLink to="/signup">Create account</RouterLink></li>
            </ul>
          </div>
        </div>
        <div class="site-footer__bottom">
          <span>© {{ year }} Remainwith</span>
          <span>Built with care. Privacy claims only when verified.</span>
        </div>
      </div>
    </footer>
  </div>
</template>

/**
 * Remainwith landing page — theme, mobile nav, scroll reveals, waitlist.
 * No dependencies. Respects prefers-reduced-motion.
 */
(function () {
  'use strict';

  var root = document.documentElement;
  var header = document.getElementById('site-header');
  var navToggle = document.getElementById('nav-toggle');
  var navMenu = document.getElementById('nav-menu');
  var themeToggle = document.getElementById('theme-toggle');
  var reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)');

  function applyTheme(theme) {
    root.dataset.theme = theme;
    if (themeToggle) {
      var next = theme === 'dark' ? 'light' : 'dark';
      themeToggle.setAttribute('aria-label', 'Switch to ' + next + ' theme');
      themeToggle.setAttribute('title', 'Switch to ' + next + ' theme');
    }
  }

  applyTheme(root.dataset.theme === 'dark' ? 'dark' : 'light');

  if (themeToggle) {
    themeToggle.addEventListener('click', function () {
      var next = root.dataset.theme === 'dark' ? 'light' : 'dark';
      try { localStorage.setItem('rw-theme', next); } catch (e) {}
      applyTheme(next);
    });
  }

  var mediaTheme = window.matchMedia('(prefers-color-scheme: dark)');
  function handleSystemTheme(e) {
    try { if (localStorage.getItem('rw-theme')) return; } catch (err) {}
    applyTheme(e.matches ? 'dark' : 'light');
  }
  if (mediaTheme.addEventListener) mediaTheme.addEventListener('change', handleSystemTheme);
  else if (mediaTheme.addListener) mediaTheme.addListener(handleSystemTheme);

  function closeNav() {
    if (!navToggle || !navMenu) return;
    navToggle.setAttribute('aria-expanded', 'false');
    navToggle.setAttribute('aria-label', 'Open menu');
    navMenu.classList.remove('is-open');
  }
  function openNav() {
    if (!navToggle || !navMenu) return;
    navToggle.setAttribute('aria-expanded', 'true');
    navToggle.setAttribute('aria-label', 'Close menu');
    navMenu.classList.add('is-open');
  }

  if (navToggle && navMenu) {
    navToggle.addEventListener('click', function () {
      var expanded = navToggle.getAttribute('aria-expanded') === 'true';
      expanded ? closeNav() : openNav();
    });
    navMenu.querySelectorAll('a[href]').forEach(function (link) {
      link.addEventListener('click', function () {
        if (window.innerWidth < 900) closeNav();
      });
    });
    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape' && navToggle.getAttribute('aria-expanded') === 'true') {
        closeNav();
        navToggle.focus();
      }
    });
    document.addEventListener('click', function (e) {
      if (navToggle.getAttribute('aria-expanded') !== 'true') return;
      if (header && !header.contains(e.target)) closeNav();
    });
    var desktopMq = window.matchMedia('(min-width: 900px)');
    function onBreakpoint(e) { if (e.matches) closeNav(); }
    if (desktopMq.addEventListener) desktopMq.addEventListener('change', onBreakpoint);
    else if (desktopMq.addListener) desktopMq.addListener(onBreakpoint);
  }

  function updateHeader() {
    if (!header) return;
    header.classList.toggle('is-scrolled', window.scrollY > 8);
  }
  updateHeader();
  window.addEventListener('scroll', updateHeader, { passive: true });

  var revealItems = Array.prototype.slice.call(document.querySelectorAll('.reveal'));
  function revealAll() {
    revealItems.forEach(function (el) { el.classList.add('is-visible'); });
  }
  if (reduceMotion.matches) {
    revealAll();
  } else if ('IntersectionObserver' in window) {
    var observer = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add('is-visible');
          observer.unobserve(entry.target);
        }
      });
    }, { threshold: 0.15, rootMargin: '0px 0px -10% 0px' });
    revealItems.forEach(function (el) { observer.observe(el); });
  } else {
    revealAll();
  }
  function onMotionChange(e) { if (e.matches) revealAll(); }
  if (reduceMotion.addEventListener) reduceMotion.addEventListener('change', onMotionChange);
  else if (reduceMotion.addListener) reduceMotion.addListener(onMotionChange);

  var form = document.getElementById('waitlist-form');
  if (form) {
    var feedback = document.getElementById('waitlist-feedback');
    var submitBtn = form.querySelector('button[type="submit"]');
    var endpoint = form.getAttribute('data-endpoint') ||
      'https://remainwith-backend.resonant-uncharted28.workers.dev/api/waitlist';
    form.addEventListener('submit', function (e) {
      e.preventDefault();
      var input = form.querySelector('input[type="email"]');
      var email = input ? input.value.trim() : '';
      if (!email || !input.checkValidity()) {
        feedback.textContent = 'Enter a valid email address.';
        feedback.className = 'form-feedback is-error';
        if (input) input.focus();
        return;
      }
      if (submitBtn) {
        submitBtn.disabled = true;
        submitBtn.setAttribute('aria-busy', 'true');
      }
      feedback.textContent = 'Joining the list…';
      feedback.className = 'form-feedback';
      fetch(endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: email, source: 'landing' })
      }).then(function (res) {
        if (!res.ok) throw new Error('request failed');
        form.reset();
        feedback.textContent = "You're on the list. We'll be in touch.";
        feedback.className = 'form-feedback is-success';
      }).catch(function () {
        feedback.textContent = 'The waitlist is temporarily unavailable. Please try again soon.';
        feedback.className = 'form-feedback is-error';
      }).finally(function () {
        if (submitBtn) {
          submitBtn.disabled = false;
          submitBtn.removeAttribute('aria-busy');
        }
      });
    });
  }

  var fnTabs = Array.prototype.slice.call(document.querySelectorAll('[data-fn-tab]'));
  if (fnTabs.length) {
    function activateFnTab(tab) {
      var targetId = tab.getAttribute('aria-controls');
      fnTabs.forEach(function (t) {
        var active = t === tab;
        t.classList.toggle('is-active', active);
        t.setAttribute('aria-selected', active ? 'true' : 'false');
        t.setAttribute('tabindex', active ? '0' : '-1');
        var panelId = t.getAttribute('aria-controls');
        var panel = panelId ? document.getElementById(panelId) : null;
        if (panel) {
          panel.classList.toggle('is-active', active);
          panel.hidden = !active;
        }
      });
    }
    fnTabs.forEach(function (tab, idx) {
      tab.addEventListener('click', function () { activateFnTab(tab); });
      tab.addEventListener('keydown', function (e) {
        if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
          e.preventDefault();
          var dir = e.key === 'ArrowRight' ? 1 : -1;
          var next = fnTabs[(idx + dir + fnTabs.length) % fnTabs.length];
          activateFnTab(next);
          next.focus();
        }
      });
    });
  }
})();

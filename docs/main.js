/**
 * Remainwith landing page — main.js
 * Handles theme toggle, mobile navigation, header scroll state, and scroll reveal.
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

  /* ---------- Theme ---------- */
  function getPreferredTheme() {
    var stored = localStorage.getItem('remainwith-theme');
    if (stored === 'light' || stored === 'dark') return stored;
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }

  function applyTheme(theme) {
    root.setAttribute('data-theme', theme);
    if (themeToggle) {
      var next = theme === 'dark' ? 'light' : 'dark';
      themeToggle.setAttribute('aria-label', 'Switch to ' + next + ' theme');
      themeToggle.setAttribute('title', 'Switch to ' + next + ' theme');
    }
  }

  applyTheme(getPreferredTheme());

  if (themeToggle) {
    themeToggle.addEventListener('click', function () {
      var current = root.getAttribute('data-theme') === 'dark' ? 'dark' : 'light';
      var next = current === 'dark' ? 'light' : 'dark';
      localStorage.setItem('remainwith-theme', next);
      applyTheme(next);
    });
  }

  // Follow system preference only when user has not explicitly chosen.
  var mediaTheme = window.matchMedia('(prefers-color-scheme: dark)');
  var handleSystemThemeChange = function (e) {
    if (localStorage.getItem('remainwith-theme')) return;
    applyTheme(e.matches ? 'dark' : 'light');
  };
  if (mediaTheme.addEventListener) {
    mediaTheme.addEventListener('change', handleSystemThemeChange);
  } else if (mediaTheme.addListener) {
    mediaTheme.addListener(handleSystemThemeChange);
  }

  /* ---------- Mobile nav ---------- */
  function openNav() {
    navToggle.setAttribute('aria-expanded', 'true');
    navToggle.setAttribute('aria-label', 'Close menu');
    navMenu.classList.add('is-open');
  }

  function closeNav() {
    if (!navToggle || !navMenu) return;
    navToggle.setAttribute('aria-expanded', 'false');
    navToggle.setAttribute('aria-label', 'Open menu');
    navMenu.classList.remove('is-open');
  }

  if (navToggle && navMenu) {
    navToggle.addEventListener('click', function () {
      var expanded = navToggle.getAttribute('aria-expanded') === 'true';
      expanded ? closeNav() : openNav();
    });

    // Close menu when a nav link is clicked.
    navMenu.querySelectorAll('a[href]').forEach(function (link) {
      link.addEventListener('click', function () {
        if (window.innerWidth < 900) closeNav();
      });
    });

    // Close on Escape.
    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape' && navToggle.getAttribute('aria-expanded') === 'true') {
        closeNav();
        navToggle.focus();
      }
    });

    // Close on outside click.
    document.addEventListener('click', function (e) {
      if (navToggle.getAttribute('aria-expanded') !== 'true') return;
      if (header && !header.contains(e.target)) closeNav();
    });

    // Reset menu state when crossing desktop breakpoint.
    var desktopMq = window.matchMedia('(min-width: 900px)');
    var handleBreakpoint = function (e) {
      if (e.matches) closeNav();
    };
    if (desktopMq.addEventListener) {
      desktopMq.addEventListener('change', handleBreakpoint);
    } else if (desktopMq.addListener) {
      desktopMq.addListener(handleBreakpoint);
    }
  }

  /* ---------- Header scroll state ---------- */
  function updateHeader() {
    if (!header) return;
    var scrolled = window.scrollY > 8;
    header.classList.toggle('is-scrolled', scrolled);
  }

  updateHeader();
  window.addEventListener('scroll', updateHeader, { passive: true });

  /* ---------- Scroll reveal ---------- */
  var revealItems = Array.prototype.slice.call(document.querySelectorAll('.reveal'));

  function setStagger() {
    // Apply subtle stagger inside common groups.
    var groups = document.querySelectorAll('.steps, .privacy-grid, .hero-grid');
    groups.forEach(function (group) {
      var children = Array.prototype.slice.call(group.querySelectorAll('.reveal, .step, .privacy-item'));
      children.forEach(function (child, i) {
        if (child.classList.contains('reveal') || child.classList.contains('step') || child.classList.contains('privacy-item')) {
          child.style.transitionDelay = (i * 80) + 'ms';
        }
      });
    });
  }

  function revealAll() {
    revealItems.forEach(function (el) {
      el.classList.add('is-visible');
      el.style.transitionDelay = '0ms';
    });
    document.querySelectorAll('.step, .privacy-item').forEach(function (el) {
      el.style.transitionDelay = '0ms';
    });
  }

  if (reduceMotion.matches) {
    revealAll();
  } else if ('IntersectionObserver' in window) {
    setStagger();
    var observer = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add('is-visible');
          observer.unobserve(entry.target);
        }
      });
    }, { threshold: 0.12, rootMargin: '0px 0px -8% 0px' });

    revealItems.forEach(function (el) { observer.observe(el); });
  } else {
    revealAll();
  }

  // If the user toggles reduced motion after load, reveal everything.
  var handleMotionChange = function (e) {
    if (e.matches) revealAll();
  };
  if (reduceMotion.addEventListener) {
    reduceMotion.addEventListener('change', handleMotionChange);
  } else if (reduceMotion.addListener) {
    reduceMotion.addListener(handleMotionChange);
  }
})();

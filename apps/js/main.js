/**
 * SCHNITT & SEELE – Main JavaScript
 * Accessibility-first, secure, progressive enhancement
 */

'use strict';

// ─── Utilities ─────────────────────────────────────────────────────────────

/** Sanitize text to prevent XSS */
function sanitizeText(str) {
  const div = document.createElement('div');
  div.textContent = String(str);
  return div.textContent;
}

/** Show a toast notification (replaces alert()) */
function showToast(message, type = 'info', duration = 5000) {
  const toast = document.getElementById('toast');
  if (!toast) return;

  toast.textContent = sanitizeText(message);
  toast.className = `toast toast--${type}`;
  toast.hidden = false;
  toast.removeAttribute('hidden');

  // Focus management for screen readers
  toast.focus?.();

  // Auto-hide
  clearTimeout(toast._timeout);
  toast._timeout = setTimeout(() => {
    toast.hidden = true;
    toast.className = 'toast';
  }, duration);
}

/** Set footer year dynamically */
function setFooterYear() {
  const el = document.getElementById('footer-year');
  if (el) el.textContent = new Date().getFullYear();
}

// ─── Navigation ────────────────────────────────────────────────────────────

function initNavigation() {
  const nav = document.getElementById('main-nav');
  const toggle = document.getElementById('nav-toggle');
  const menu = document.getElementById('nav-menu');
  if (!nav) return;

  // ── Scroll effect (throttled for performance) ──
  let ticking = false;
  function onScroll() {
    if (!ticking) {
      requestAnimationFrame(() => {
        nav.classList.toggle('scrolled', window.scrollY > 80);
        ticking = false;
      });
      ticking = true;
    }
  }
  window.addEventListener('scroll', onScroll, { passive: true });

  // ── Mobile hamburger menu ──
  if (toggle && menu) {
    toggle.addEventListener('click', () => {
      const expanded = toggle.getAttribute('aria-expanded') === 'true';
      toggle.setAttribute('aria-expanded', String(!expanded));
      menu.classList.toggle('open', !expanded);
      toggle.classList.toggle('open', !expanded);
      // Update aria-label for screen readers
      toggle.setAttribute(
        'aria-label',
        !expanded
          ? (i18n?.t?.('menu_close') ?? 'Menü schliessen')
          : (i18n?.t?.('menu_open') ?? 'Menü öffnen')
      );
    });

    // Close menu on Escape key
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && menu.classList.contains('open')) {
        menu.classList.remove('open');
        toggle.classList.remove('open');
        toggle.setAttribute('aria-expanded', 'false');
        toggle.focus();
      }
    });

    // Close menu when clicking outside
    document.addEventListener('click', (e) => {
      if (menu.classList.contains('open') && !nav.contains(e.target)) {
        menu.classList.remove('open');
        toggle.classList.remove('open');
        toggle.setAttribute('aria-expanded', 'false');
      }
    });

    // Close menu when a link is clicked
    menu.querySelectorAll('a').forEach(link => {
      link.addEventListener('click', () => {
        menu.classList.remove('open');
        toggle.classList.remove('open');
        toggle.setAttribute('aria-expanded', 'false');
      });
    });
  }
}

// ─── Smooth Scroll ─────────────────────────────────────────────────────────

function initSmoothScroll() {
  document.querySelectorAll('a[href^="#"]').forEach(anchor => {
    anchor.addEventListener('click', function (e) {
      const href = this.getAttribute('href');

      if (!href || href === '#') {
        e.preventDefault();
        window.scrollTo({ top: 0, behavior: 'smooth' });
        return;
      }

      if (href === '#top' || href === '#home') {
        e.preventDefault();
        window.scrollTo({ top: 0, behavior: 'smooth' });
        // Move focus to main landmark
        document.getElementById('main-content')?.focus({ preventScroll: true });
        return;
      }

      const target = document.querySelector(href);
      if (target) {
        e.preventDefault();
        const headerOffset = 80;
        const top = target.getBoundingClientRect().top + window.pageYOffset - headerOffset;
        window.scrollTo({ top, behavior: 'smooth' });
        // Move focus to the target section for keyboard/screen-reader users
        target.setAttribute('tabindex', '-1');
        target.focus({ preventScroll: true });
      }
    });
  });
}

// ─── Reveal Animations ─────────────────────────────────────────────────────

function initReveal() {
  // Respect user's reduced-motion preference
  const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (prefersReduced) {
    // Immediately show all reveal elements without animation
    document.querySelectorAll('.reveal').forEach(el => el.classList.add('visible'));
    return;
  }

  if (!('IntersectionObserver' in window)) {
    // Fallback for very old browsers
    document.querySelectorAll('.reveal').forEach(el => el.classList.add('visible'));
    return;
  }

  const observer = new IntersectionObserver(
    (entries) => {
      entries.forEach(entry => {
        if (entry.isIntersecting) {
          entry.target.classList.add('visible');
          observer.unobserve(entry.target);
        }
      });
    },
    { threshold: 0.12, rootMargin: '0px 0px -40px 0px' }
  );

  document.querySelectorAll('.reveal').forEach(el => observer.observe(el));
}

// ─── Hero Video ────────────────────────────────────────────────────────────

/** Show only the poster frame when the visitor asked for less motion. */
function initHeroVideo() {
  const video = document.getElementById('hero-video');
  if (!video) return;
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)');
  const apply = () => {
    if (reduce.matches) {
      video.pause();
      video.removeAttribute('autoplay');
    } else {
      video.play().catch(() => { /* autoplay blocked: poster stays */ });
    }
  };
  apply();
  reduce.addEventListener('change', apply);
}

// ─── Booking Form ──────────────────────────────────────────────────────────

// Time the form was shown; contact.php rejects requests sent faster than a
// person could fill in the form (measured here, independent of the clock).
const formShownAt = performance.now();

function initBooking() {
  const form = document.getElementById('booking-form');
  if (!form) return;
  form.addEventListener('submit', handleBooking);
}

/** Local YYYY-MM-DD (toISOString() would use UTC and shift the day). */
function localDate(d) {
  const pad = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

async function handleBooking(e) {
  e.preventDefault();
  const form     = e.currentTarget;
  const btn      = document.getElementById('btn-book');
  const statusEl = document.getElementById('booking-status');
  const lang     = i18n?.getLanguage?.() ?? 'de';
  const t        = (key, vars = {}) => i18n?.t?.(key, vars, lang) ?? key;
  const field    = (id) => document.getElementById(id);

  const required = ['service', 'date', 'time', 'name', 'email'].map(field);
  [...required, field('phone')].forEach(el => el?.removeAttribute('aria-invalid'));

  // ── Validation ──
  let error = null;
  const missing = required.find(el => !el?.value.trim());
  if (missing) {
    error = { el: missing, msg: t('validation_required') };
  } else if (field('date').value < localDate(new Date())) {
    error = { el: field('date'), msg: t('validation_past') };
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(field('email').value.trim())) {
    error = { el: field('email'), msg: t('validation_email') };
  } else if (!field('phone').checkValidity()) {
    error = { el: field('phone'), msg: t('booking_error') };
  }

  if (error) {
    error.el.setAttribute('aria-invalid', 'true');
    error.el.focus();
    if (statusEl) statusEl.textContent = error.msg;
    showToast(error.msg, 'error');
    return;
  }

  // ── Submit ──
  const originalText = btn.textContent;
  btn.textContent = t('booking_sending');
  btn.setAttribute('aria-busy', 'true');
  btn.disabled = true;
  if (statusEl) statusEl.textContent = t('booking_sending');

  // Confirmation text from exactly the values that are sent; the fields are
  // locked until the request is done.
  const data = new FormData(form);
  data.set('elapsed', String(Math.round(performance.now() - formShownAt)));
  const serviceEl = field('service');
  const sent = {
    name: field('name').value.trim(),
    service: serviceEl.options[serviceEl.selectedIndex]?.textContent.trim() ?? '',
    date: field('date').value,
  };
  const fieldset = form.querySelectorAll('input, select, textarea');
  fieldset.forEach(el => { el.disabled = true; });

  let result;
  try {
    const res  = await fetch(form.action, { method: 'POST', body: data, headers: { Accept: 'application/json' } });
    const body = await res.json().catch(() => ({}));
    result = res.ok && body.ok ? 'ok' : (body.error || 'server');
  } catch {
    result = 'network';
  }

  fieldset.forEach(el => { el.disabled = false; });
  btn.textContent = originalText;
  btn.removeAttribute('aria-busy');
  btn.disabled = false;

  let msg;
  if (result === 'ok') {
    msg = t('booking_success', sent);
    form.reset();
  } else if (result === 'rate') {
    msg = t('booking_rate');
  } else if (result === 'email') {
    field('email').setAttribute('aria-invalid', 'true');
    msg = t('validation_email');
  } else {
    msg = t('booking_error');
  }

  if (statusEl) statusEl.textContent = msg;
  showToast(msg, result === 'ok' ? 'success' : 'error', result === 'ok' ? 7000 : 5000);
}

// ─── Set minimum date on date input ────────────────────────────────────────

function initDateConstraints() {
  const dateInput = document.getElementById('date');
  if (!dateInput) return;

  // Set min to today (no bookings in the past)
  dateInput.setAttribute('min', localDate(new Date()));

  // Set max to 6 months ahead
  const maxDate = new Date();
  maxDate.setMonth(maxDate.getMonth() + 6);
  dateInput.setAttribute('max', localDate(maxDate));
}

// ─── Init ──────────────────────────────────────────────────────────────────

document.addEventListener('DOMContentLoaded', () => {
  setFooterYear();
  initNavigation();
  initSmoothScroll();
  initReveal();
  initHeroVideo();
  initBooking();
  initDateConstraints();
});

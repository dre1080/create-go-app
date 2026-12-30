import '@starfederation/datastar/bundles/datastar.js';
import { suggestEmailCorrection } from './modules/mailcheck.js';

window.appMailcheck = suggestEmailCorrection;

window.toggleAppTheme = () => {
  const root = document.documentElement;
  const next = root.dataset.theme === 'app-light' ? 'app-dark' : 'app-light';
  root.dataset.theme = next;
  root.style.colorScheme = next === 'app-dark' ? 'dark' : 'light';
  try {
    localStorage.setItem('app-theme', next);
  } catch {
    // Ignore storage errors in restricted contexts.
  }
};

function initFormBusyState() {
  document.addEventListener('submit', (event) => {
    const form = event.target;
    if (
      !(form instanceof HTMLFormElement) ||
      event.defaultPrevented ||
      form.hasAttribute('data-on:submit') ||
      form.hasAttribute('data-on:submit__prevent')
    ) {
      return;
    }

    const submitter = event.submitter || form.querySelector('button[type="submit"]');
    if (!(submitter instanceof HTMLButtonElement)) return;

    form.classList.add('is-submitting');
    submitter.dataset.loading = 'true';
    submitter.disabled = true;
  });
}

function focusErrorSummary() {
  const summary = document.querySelector('[data-error-summary]');
  if (!(summary instanceof HTMLElement)) return;
  if (document.activeElement === summary) return;

  window.requestAnimationFrame(() => {
    summary.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    summary.focus({ preventScroll: true });
  });
}

function initErrorSummaryFocus() {
  document.addEventListener('click', (event) => {
    const link = event.target instanceof Element
      ? event.target.closest('[data-error-summary] a[href^="#"]')
      : null;
    if (!(link instanceof HTMLAnchorElement)) return;

    const targetId = link.getAttribute('href')?.slice(1) || '';
    if (!targetId) return;
    const target = document.getElementById(targetId);
    if (!(target instanceof HTMLElement)) return;

    event.preventDefault();
    target.scrollIntoView({ behavior: 'smooth', block: 'center' });
    target.focus({ preventScroll: true });
  });

  document.addEventListener('datastar-fetch', (event) => {
    if (event.detail?.type === 'finished') {
      focusErrorSummary();
    }
  });

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', focusErrorSummary, { once: true });
  } else {
    focusErrorSummary();
  }
}

initFormBusyState();
initErrorSummaryFocus();

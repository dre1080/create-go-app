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
    if (!(form instanceof HTMLFormElement) || event.defaultPrevented) return;

    const submitter = event.submitter || form.querySelector('button[type="submit"]');
    if (!(submitter instanceof HTMLButtonElement)) return;

    form.classList.add('is-submitting');
    submitter.dataset.loading = 'true';
    submitter.disabled = true;
  });
}

initFormBusyState();

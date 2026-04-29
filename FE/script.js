const API_BASE = 'http://localhost:8080';

const form        = document.getElementById('feedback-form');
const formView    = document.getElementById('form-view');
const successView = document.getElementById('success-view');
const submitBtn   = document.getElementById('submit-btn');
const btnText     = document.getElementById('btn-text');
const spinner     = document.getElementById('spinner');
const toast       = document.getElementById('toast');
const btnAgain    = document.getElementById('btn-again');

// ── Toast ──────────────────────────────────────────────────────────────────

let toastTimer;

function showToast(msg, type = 'error') {
  clearTimeout(toastTimer);
  toast.textContent = msg;
  toast.className = `toast ${type} show`;
  toastTimer = setTimeout(() => toast.classList.remove('show'), 3500);
}

// ── Validation ─────────────────────────────────────────────────────────────

function validateField(id, test) {
  const wrap = document.getElementById('field-' + id);
  const el   = document.getElementById(id);
  const ok   = test(el.value.trim());
  wrap.classList.toggle('invalid', !ok);
  return ok;
}

function isEmail(v) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v);
}

function validate() {
  const a = validateField('name',    v => v.length > 0);
  const b = validateField('email',   v => isEmail(v));
  const c = validateField('subject', v => v.length > 0);
  const d = validateField('message', v => v.length > 0);
  return a && b && c && d;
}

// Clear per-field error on input
['name', 'email', 'subject', 'message'].forEach(id => {
  document.getElementById(id).addEventListener('input', () => {
    document.getElementById('field-' + id).classList.remove('invalid');
  });
});

// ── Submit ─────────────────────────────────────────────────────────────────

form.addEventListener('submit', async e => {
  e.preventDefault();
  if (!validate()) return;

  submitBtn.disabled = true;
  btnText.textContent = 'Sending…';
  spinner.style.display = 'block';

  const payload = {
    name:    document.getElementById('name').value.trim(),
    email:   document.getElementById('email').value.trim(),
    subject: document.getElementById('subject').value.trim(),
    message: document.getElementById('message').value.trim(),
  };

  try {
    const res = await fetch(`${API_BASE}/feedback`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });

    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error(body.error || `Server error (${res.status})`);
    }

    formView.style.display = 'none';
    successView.classList.add('visible');

  } catch (err) {
    showToast('❌ ' + err.message);
  } finally {
    submitBtn.disabled = false;
    btnText.textContent = 'Send Feedback';
    spinner.style.display = 'none';
  }
});

// ── Reset ──────────────────────────────────────────────────────────────────

btnAgain.addEventListener('click', () => {
  form.reset();
  ['name', 'email', 'subject', 'message'].forEach(id => {
    document.getElementById('field-' + id).classList.remove('invalid');
  });
  successView.classList.remove('visible');
  formView.style.display = '';
});

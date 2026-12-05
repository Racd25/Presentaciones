// ---- Service worker + banner ----
if ('serviceWorker' in navigator) navigator.serviceWorker.register('/sw.js');

const banner = document.getElementById('net-banner');
const badge = document.getElementById('pendientes-badge');

function paint() {
  const off = !navigator.onLine;
  banner.hidden = !off;
  if (off) banner.textContent = 'Sin conexión: los cambios se guardan en este equipo y se sincronizan al volver la red.';
  // Borrar offline es peligroso (necesita la verdad del servidor): se deshabilita
  document.querySelectorAll('form[action$="/eliminar"] button').forEach(b => { b.disabled = off; });
}
window.addEventListener('online', () => { paint(); syncPendientes(); });
window.addEventListener('offline', paint);

// ---- UUID con fallback (crypto.randomUUID exige contexto seguro: localhost o HTTPS) ----
function uuid() {
  if (crypto.randomUUID) return crypto.randomUUID();
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, c => {
    const r = Math.random() * 16 | 0;
    return (c === 'x' ? r : (r & 0x3 | 0x8)).toString(16);
  });
}

// ---- IndexedDB: cola local ----
const DB = 'presentaciones-offline', STORE = 'pendientes';
function openDB() {
  return new Promise((res, rej) => {
    const rq = indexedDB.open(DB, 1);
    rq.onupgradeneeded = () => rq.result.createObjectStore(STORE, { keyPath: 'client_id' });
    rq.onsuccess = () => res(rq.result);
    rq.onerror = () => rej(rq.error);
  });
}
async function guardar(reg) {
  const db = await openDB();
  return new Promise((res, rej) => {
    const tx = db.transaction(STORE, 'readwrite');
    tx.objectStore(STORE).put(reg);
    tx.oncomplete = () => res(); tx.onerror = () => rej(tx.error);
  });
}
async function leer() {
  const db = await openDB();
  return new Promise((res, rej) => {
    const rq = db.transaction(STORE).objectStore(STORE).getAll();
    rq.onsuccess = () => res(rq.result); rq.onerror = () => rej(rq.error);
  });
}
async function borrar(id) {
  const db = await openDB();
  return new Promise((res, rej) => {
    const tx = db.transaction(STORE, 'readwrite');
    tx.objectStore(STORE).delete(id);
    tx.oncomplete = () => res(); tx.onerror = () => rej(tx.error);
  });
}

// ---- Pintar pendientes ----
async function pintar() {
  const regs = await leer();
  if (badge) {
    badge.hidden = regs.length === 0;
    badge.textContent = regs.length + ' pendiente(s) de sincronizar';
  }
  const lista = document.getElementById('pendientes-lista');
  if (lista) {
    lista.innerHTML = regs.map(r =>
      '<li>' + r.fecha + ' — ' + (r.sala || 'sin sala') +
      (r.error ? ' [error ' + r.error + ']' : '') + '</li>').join('');
  }
}

// ---- Enviar (fetch rechaza SOLO si falla la red; HTTP 4xx/5xx resuelven) ----
function enviar(reg) {
  return fetch('/registros', {
    method: 'POST',
    body: new URLSearchParams(reg),
    credentials: 'same-origin',
  });
}

async function syncPendientes() {
  for (const reg of await leer()) {
    try {
      const res = await enviar(reg);
      if (res.ok) { await borrar(reg.client_id); }
      else { reg.error = res.status; await guardar(reg); break; }
    } catch (e) { break; } // sin red: reintento luego
  }
  await pintar();
}

// ---- Interceptar el formulario de creación ----
document.addEventListener('submit', async ev => {
  const form = ev.target;
  if (!(form instanceof HTMLFormElement) || form.getAttribute('action') !== '/registros') return;
  ev.preventDefault();
  const reg = Object.fromEntries(new FormData(form).entries());
  reg.client_id = uuid();
  try {
    const res = await enviar(reg);
    if (res.ok) location.href = '/registros';
    else alert('Error del servidor: ' + res.status);
  } catch (e) {
    await guardar(reg);           // la red falló → cola local
    await pintar();
    alert('Sin conexión: presentación guardada en este equipo. Se sincronizará al volver la red.');
    location.href = '/registros';
  }
});

// ---- Arranque ----
paint();
pintar();
syncPendientes();
setInterval(syncPendientes, 30000);
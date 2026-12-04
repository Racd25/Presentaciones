if ('serviceWorker' in navigator) navigator.serviceWorker.register('/sw.js');

const banner = document.getElementById('net-banner');
function paint() {
  banner.hidden = navigator.onLine;
  if (!navigator.onLine) {
    banner.textContent = 'Sin conexión: mostrando la última copia guardada. Los cambios se sincronizarán al volver la red.';
  }
}
window.addEventListener('online', paint);
window.addEventListener('offline', paint);
paint();
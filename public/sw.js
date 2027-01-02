// Pump-Nigran v46. Network first, cache as the offline fallback: the app installs to the
// home screen and still opens with no signal, showing the shell with cached assets.
// API calls are never cached and never answered from cache.
const V = 'pump-nigran-v47.16';
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', e => e.waitUntil(Promise.all([
  self.clients.claim(),
  caches.keys().then(ks => Promise.all(ks.filter(k => k !== V).map(k => caches.delete(k)))),
])));

self.addEventListener('fetch', e => {
  const url = new URL(e.request.url);
  if (e.request.method !== 'GET' || url.origin !== location.origin || url.pathname.startsWith('/api/')) return;
  e.respondWith(fetch(e.request).then(r => {
    if (r.ok) caches.open(V).then(c => c.put(e.request, r.clone()));
    return r;
  }).catch(() => caches.match(e.request, {ignoreSearch: true}).then(m => m || caches.match('/'))));
});

// Windows visitors get the Windows installer (Arm's on Arm), sections come into view,
// the calling card ticks its to-dos off, the commands copy.
(function () {
  // ponytail: x64's installer for a Windows browser that won't say (Firefox); it runs on Arm too.
  if (/Windows/.test(navigator.userAgent)) {
    document.documentElement.classList.add('win');
    if (navigator.userAgentData && navigator.userAgentData.getHighEntropyValues) {
      navigator.userAgentData.getHighEntropyValues(['architecture']).then(function (v) {
        if (v.architecture === 'arm') document.querySelectorAll('[data-arm]').forEach(function (a) { a.href = a.dataset.arm; });
      }, function () {});
    }
  }

  var still = matchMedia('(prefers-reduced-motion: reduce)').matches;

  var io = !still && 'IntersectionObserver' in window && new IntersectionObserver(function (es) {
    es.forEach(function (e) { if (e.isIntersecting) { e.target.classList.add('in'); io.unobserve(e.target); } });
  }, { threshold: 0.08 });
  document.querySelectorAll('.rv').forEach(function (el) { io ? io.observe(el) : el.classList.add('in'); });

  document.querySelectorAll('#ticks li').forEach(function (li, i) {
    if (still) li.classList.add('done');
    else setTimeout(function () { li.classList.add('done'); }, 700 + i * 520);
  });

  document.querySelectorAll('button.copy').forEach(function (b) {
    var label = b.textContent;
    b.addEventListener('click', function () {
      navigator.clipboard.writeText(b.dataset.copy).then(function () {
        b.textContent = b.dataset.done;
        setTimeout(function () { b.textContent = label; }, 1600);
      });
    });
  });

  // Download keeps its href (/download/latest, and any ?src=). The click lands
  // on /thanks, which starts that same URL with a top-level navigation.
  var INSTALLER = /^\/download\/(latest|latest-windows|latest-windows-arm64)$/;
  document.addEventListener('click', function (e) {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    var a = e.target.closest('a[href]');
    if (!a || a.target === '_blank' || a.hasAttribute('download')) return;
    if (document.querySelector('[data-thanks]')) return;
    var url = new URL(a.href, location.href);
    if (url.origin !== location.origin || !INSTALLER.test(url.pathname)) return;
    e.preventDefault();
    var thanks = document.documentElement.lang === 'zh-CN' ? '/zh/thanks' : '/thanks';
    var q = new URLSearchParams(url.search);
    q.set('file', url.pathname.slice('/download/'.length));
    location.href = thanks + '?' + q.toString();
  });

  var thanksRoot = document.querySelector('[data-thanks]');
  if (thanksRoot) {
    var allowed = { latest: 1, 'latest-windows': 1, 'latest-windows-arm64': 1 };
    var params = new URLSearchParams(location.search);
    var file = params.get('file');
    if (!allowed[file]) file = document.documentElement.classList.contains('win') ? 'latest-windows' : 'latest';
    params.delete('file');
    var download = '/download/' + file + (params.toString() ? '?' + params.toString() : '');
    var windows = file.indexOf('windows') !== -1;
    document.documentElement.classList.toggle('win', windows);
    thanksRoot.querySelectorAll('[data-download]').forEach(function (el) { el.setAttribute('href', download); });
    if (!windows) {
      fetch('/download/update-darwin-universal.json').then(function (r) { return r.ok ? r.json() : null; }).then(function (m) {
        if (!(m && /^[0-9][0-9A-Za-z.-]*$/.test(m.version || ''))) return;
        thanksRoot.querySelectorAll('[data-dmg-name]').forEach(function (el) {
          el.textContent = 'sebastian-' + m.version + '.dmg';
        });
      }).catch(function () {});
    }
    setTimeout(function () { location.assign(download); }, 300);
  }
})();

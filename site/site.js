// Sections come into view, the calling card ticks its to-dos off, the commands copy.
(function () {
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
})();

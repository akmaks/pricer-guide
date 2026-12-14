// Кнопки «Скопировать», подсветка раздела в оглавлении, скрытие отсутствующих скриншотов.
(function () {
  document.querySelectorAll("[data-copy]").forEach(function (box) {
    var b = box.querySelector("button");
    b.addEventListener("click", function () {
      var text = box.getAttribute("data-copy");
      var done = function () {
        var old = b.textContent;
        b.textContent = b.getAttribute("data-done") || "✓";
        b.classList.add("done");
        setTimeout(function () { b.textContent = old; b.classList.remove("done"); }, 1500);
      };
      if (navigator.clipboard) { navigator.clipboard.writeText(text).then(done); return; }
      var ta = document.createElement("textarea");
      ta.value = text; document.body.appendChild(ta); ta.select();
      document.execCommand("copy"); document.body.removeChild(ta); done();
    });
  });

  document.querySelectorAll("figure.shot img").forEach(function (img) {
    var hide = function () { img.parentNode.classList.add("missing"); };
    if (img.complete && img.naturalWidth === 0) { hide(); return; }
    img.addEventListener("error", hide);
  });

  var links = document.querySelectorAll("nav.toc a");
  if ("IntersectionObserver" in window && links.length) {
    var io = new IntersectionObserver(function (es) {
      es.forEach(function (e) {
        if (!e.isIntersecting) return;
        links.forEach(function (a) { a.classList.toggle("on", a.getAttribute("href") === "#" + e.target.id); });
      });
    }, { rootMargin: "-20% 0px -70% 0px" });
    document.querySelectorAll("main section[id]").forEach(function (s) { io.observe(s); });
  }
})();

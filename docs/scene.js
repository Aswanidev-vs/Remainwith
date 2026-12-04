/**
 * Remainwith hero scene — forest clearing.
 * Layered hills, soft trees, drifting leaves, morning light.
 * Canvas 2D, no dependencies. Respects reduced motion / save-data / visibility.
 */
(function () {
  'use strict';

  var canvas = document.getElementById('hero-scene');
  if (!canvas || !canvas.getContext) return;
  var ctx = canvas.getContext('2d');
  if (!ctx) return;

  var reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
  var coarse = window.matchMedia('(pointer: coarse)');
  var saveData = navigator.connection && navigator.connection.saveData;
  var toggle = document.getElementById('scene-toggle');

  var paused = false;
  var raf = 0;
  var t = 0;
  var w = 0, h = 0, dpr = 1;
  var pointerX = 0, lookX = 0;
  var leaves = [];

  function isDark() { return document.documentElement.dataset.theme === 'dark'; }
  function motionAllowed() {
    var visible = canvas.dataset.visible !== '0';
    return visible && !paused && !reduceMotion.matches && !coarse.matches && !saveData;
  }

  function rand(a, b) { return a + Math.random() * (b - a); }

  function makeLeaves() {
    var count = Math.min(18, Math.max(10, Math.floor(w / 80)));
    leaves = [];
    for (var i = 0; i < count; i++) {
      leaves.push({
        x: rand(0, w),
        y: rand(-h * 0.2, h * 0.8),
        r: rand(5, 10),
        rot: rand(0, Math.PI * 2),
        vr: rand(-0.008, 0.008),
        vx: rand(0.15, 0.45),
        vy: rand(0.12, 0.32),
        sway: rand(0.4, 1.0),
        phase: rand(0, Math.PI * 2),
        alpha: rand(0.18, 0.38)
      });
    }
  }

  function resize() {
    var rect = canvas.parentElement.getBoundingClientRect();
    w = Math.max(320, Math.floor(rect.width));
    h = Math.max(320, Math.floor(rect.height));
    dpr = Math.min(window.devicePixelRatio || 1, 2);
    canvas.width = Math.floor(w * dpr);
    canvas.height = Math.floor(h * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    makeLeaves();
  }

  function lerp(a, b, n) { return a + (b - a) * n; }

  function drawHill(yBase, amp, color, offset) {
    ctx.beginPath();
    ctx.moveTo(0, h);
    ctx.lineTo(0, yBase);
    for (var x = 0; x <= w; x += 18) {
      var y = yBase
        - Math.sin((x + offset) * 0.004) * amp
        - Math.sin((x + offset) * 0.011 + 0.8) * (amp * 0.45)
        - Math.sin((x + offset) * 0.0022 + 1.6) * (amp * 0.35);
      ctx.lineTo(x, y);
    }
    ctx.lineTo(w, h);
    ctx.closePath();
    ctx.fillStyle = color;
    ctx.fill();
  }

  function drawTree(x, groundY, scale, color) {
    var trunkH = 46 * scale;
    var trunkW = 5 * scale;
    ctx.fillStyle = color;
    // trunk
    ctx.fillRect(x - trunkW / 2, groundY - trunkH, trunkW, trunkH);
    // canopy layers
    for (var i = 0; i < 3; i++) {
      var cy = groundY - trunkH - i * 22 * scale;
      var r = (34 - i * 7) * scale;
      ctx.beginPath();
      ctx.moveTo(x, cy - r);
      ctx.quadraticCurveTo(x + r * 1.1, cy - r * 0.2, x + r * 0.85, cy + r * 0.45);
      ctx.quadraticCurveTo(x, cy + r * 0.15, x - r * 0.85, cy + r * 0.45);
      ctx.quadraticCurveTo(x - r * 1.1, cy - r * 0.2, x, cy - r);
      ctx.fill();
    }
  }

  function drawLeaf(l, color) {
    ctx.save();
    ctx.translate(l.x, l.y);
    ctx.rotate(l.rot);
    ctx.globalAlpha = l.alpha;
    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.moveTo(0, -l.r);
    ctx.quadraticCurveTo(l.r * 0.7, -l.r * 0.2, 0, l.r);
    ctx.quadraticCurveTo(-l.r * 0.7, -l.r * 0.2, 0, -l.r);
    ctx.fill();
    ctx.strokeStyle = 'rgba(255,255,255,0.25)';
    ctx.lineWidth = 0.6;
    ctx.beginPath();
    ctx.moveTo(0, -l.r * 0.75);
    ctx.lineTo(0, l.r * 0.75);
    ctx.stroke();
    ctx.restore();
    ctx.globalAlpha = 1;
  }

  function draw() {
    ctx.clearRect(0, 0, w, h);
    var dark = isDark();

    // sky
    var sky = ctx.createLinearGradient(0, 0, 0, h);
    if (dark) {
      sky.addColorStop(0, '#141A18');
      sky.addColorStop(0.45, '#1A211B');
      sky.addColorStop(1, '#1C2119');
    } else {
      sky.addColorStop(0, '#EBF0E4');
      sky.addColorStop(0.35, '#F1EFE5');
      sky.addColorStop(1, '#EAE6D8');
    }
    ctx.fillStyle = sky;
    ctx.fillRect(0, 0, w, h);

    // sun / moon glow
    var gx = w * 0.72 + lookX * 18;
    var gy = h * 0.28;
    var gr = Math.min(w, h) * 0.38;
    var glow = ctx.createRadialGradient(gx, gy, 10, gx, gy, gr);
    if (dark) {
      glow.addColorStop(0, 'rgba(210, 225, 190, 0.12)');
      glow.addColorStop(0.35, 'rgba(170, 200, 140, 0.07)');
      glow.addColorStop(1, 'rgba(170, 200, 140, 0)');
    } else {
      glow.addColorStop(0, 'rgba(255, 236, 190, 0.75)');
      glow.addColorStop(0.3, 'rgba(240, 214, 150, 0.25)');
      glow.addColorStop(1, 'rgba(240, 214, 150, 0)');
    }
    ctx.fillStyle = glow;
    ctx.fillRect(0, 0, w, h);

    var par = lookX * 12;

    // far hills
    drawHill(h * 0.58, 28, dark ? '#232A22' : '#C9D2BD', 120 + par * 0.3);
    drawHill(h * 0.66, 34, dark ? '#2A3328' : '#B7C5A6', 40 + par * 0.5);
    drawHill(h * 0.76, 26, dark ? '#313B2E' : '#9EAE8A', -60 + par * 0.8);

    // trees
    var treeColorFar = dark ? '#2B3528' : '#7F936C';
    var treeColorNear = dark ? '#364233' : '#647A55';
    var baseY = h * 0.74;
    var positions = [0.08, 0.16, 0.26, 0.78, 0.86, 0.93];
    for (var i = 0; i < positions.length; i++) {
      var tx = w * positions[i] + par * (0.4 + i * 0.05);
      var sc = 0.7 + (i % 3) * 0.18;
      drawTree(tx, baseY + (i % 2) * 12, sc, i < 3 ? treeColorFar : treeColorFar);
    }
    // a couple near trees framing edges
    drawTree(w * 0.04 + par * 0.9, h * 0.86, 1.15, treeColorNear);
    drawTree(w * 0.96 + par * 0.9, h * 0.88, 1.25, treeColorNear);

    // foreground ground
    drawHill(h * 0.88, 18, dark ? '#2A3328' : '#8FA078', -20 + par);
    drawHill(h * 0.96, 14, dark ? '#232A21' : '#7E8F69', 60 + par * 1.2);

    // drifting leaves
    var leafColor = dark ? '#8FA77A' : '#7E9A68';
    for (var j = 0; j < leaves.length; j++) {
      drawLeaf(leaves[j], leafColor);
    }
  }

  function step() {
    raf = 0;
    t += 0.016;
    var target = motionAllowed() ? pointerX * 0.8 : 0;
    lookX = lerp(lookX, target, 0.03);

    if (motionAllowed()) {
      for (var i = 0; i < leaves.length; i++) {
        var l = leaves[i];
        l.x += l.vx + Math.sin(t * 0.8 + l.phase) * 0.35 * l.sway;
        l.y += l.vy + Math.cos(t * 0.6 + l.phase) * 0.12;
        l.rot += l.vr;
        if (l.y > h + 20) { l.y = -20; l.x = rand(-40, w + 40); }
        if (l.x > w + 40) l.x = -30;
      }
    }

    draw();
    if (motionAllowed()) raf = requestAnimationFrame(step);
  }

  function drawStatic() {
    lookX = 0;
    // place leaves in a pleasant still composition
    for (var i = 0; i < leaves.length; i++) {
      var l = leaves[i];
      l.x = (w * (i + 1)) / (leaves.length + 1);
      l.y = h * (0.18 + (i % 5) * 0.1);
      l.rot = (i * 0.7);
    }
    draw();
  }

  function sync() {
    if (motionAllowed()) { if (!raf) raf = requestAnimationFrame(step); }
    else { if (raf) { cancelAnimationFrame(raf); raf = 0; } drawStatic(); }
  }

  function onPointer(e) {
    if (!motionAllowed()) return;
    var rect = canvas.parentElement.getBoundingClientRect();
    var x = (e.clientX - rect.left) / rect.width;
    pointerX = (x - 0.5) * 2;
  }
  function onLeave() { pointerX = 0; }

  if (toggle) {
    toggle.addEventListener('click', function () {
      paused = !paused;
      toggle.setAttribute('aria-pressed', paused ? 'true' : 'false');
      toggle.setAttribute('aria-label', paused ? 'Play leaf motion' : 'Pause leaf motion');
      sync();
    });
  }

  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        canvas.dataset.visible = entry.isIntersecting ? '1' : '0';
        if (entry.isIntersecting) sync();
        else if (raf) { cancelAnimationFrame(raf); raf = 0; }
      });
    }, { threshold: 0.05 });
    io.observe(canvas.parentElement);
  }

  window.addEventListener('resize', function () { resize(); sync(); }, { passive: true });
    window.addEventListener('pointermove', onPointer, { passive: true });
  window.addEventListener('pointerleave', onLeave, { passive: true });
  document.addEventListener('visibilitychange', function () {
    if (document.hidden) { if (raf) { cancelAnimationFrame(raf); raf = 0; } }
    else sync();
  });

  var mo = new MutationObserver(function () { resize(); sync(); });
  mo.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });

  function onMotionChange() { sync(); }
  if (reduceMotion.addEventListener) reduceMotion.addEventListener('change', onMotionChange);
  else if (reduceMotion.addListener) reduceMotion.addListener(onMotionChange);

  resize();
  drawStatic();
  if (motionAllowed()) { raf = requestAnimationFrame(step); }
})();

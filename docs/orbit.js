import * as THREE from 'three';

(function () {
  const canvas = document.getElementById('orbit-scene');
  if (!canvas) return;
  canvas.style.opacity = '1';

  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
  const coarse = window.matchMedia('(pointer: coarse)');
  const saveData = navigator.connection && navigator.connection.saveData;

  let renderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true });
  } catch (e) {
    canvas.style.display = 'none';
    return;
  }

  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(42, 1, 0.1, 40);
  camera.position.set(0, 0.2, 7.4);
  camera.lookAt(0, 0, 0);

  const isDark = () => document.documentElement.dataset.theme === 'dark';
  const palette = () => isDark()
    ? { leafA: 0x8FA77A, leafB: 0x6E8A5E, stem: 0x8A7658, seed: 0xC9A46A, light: 0xFFF0CC, amb: 0x9A968A }
    : { leafA: 0x7E9A68, leafB: 0x5F7A52, stem: 0x8A6A4A, seed: 0xD2A86A, light: 0xFFF2D6, amb: 0x8A877C };

  const amb = new THREE.AmbientLight(0xffffff, 0.78);
  scene.add(amb);
  const key = new THREE.DirectionalLight(0xFFF2D6, 1.7);
  key.position.set(2.5, 4, 5);
  scene.add(key);
  const fill = new THREE.DirectionalLight(0xDDE8D4, 0.45);
  fill.position.set(-3, 1.2, 3);
  scene.add(fill);

  const group = new THREE.Group();
  scene.add(group);

  function makeLeaf(color, scale) {
    const g = new THREE.Group();
    const shape = new THREE.Shape();
    shape.moveTo(0, -1.0);
    shape.quadraticCurveTo(0.72, -0.25, 0.08, 1.0);
    shape.quadraticCurveTo(0.0, 1.08, -0.08, 1.0);
    shape.quadraticCurveTo(-0.72, -0.25, 0, -1.0);
    const geo = new THREE.ExtrudeGeometry(shape, { depth: 0.06, bevelEnabled: true, bevelThickness: 0.035, bevelSize: 0.035, bevelSegments: 2, curveSegments: 24 });
    geo.center();
    const mat = new THREE.MeshStandardMaterial({ color, roughness: 0.78, metalness: 0.03 });
    const leaf = new THREE.Mesh(geo, mat);
    leaf.scale.set(scale, scale, scale);
    g.add(leaf);

    // vein
    const veinGeo = new THREE.BoxGeometry(0.025 * scale, 1.65 * scale, 0.03 * scale);
    const veinMat = new THREE.MeshStandardMaterial({ color: 0xEFE8D8, roughness: 0.9, metalness: 0, transparent: true, opacity: 0.45 });
    const vein = new THREE.Mesh(veinGeo, veinMat);
    vein.position.z = 0.05 * scale;
    g.add(vein);

    // stem
    const stemGeo = new THREE.CylinderGeometry(0.03 * scale, 0.04 * scale, 0.55 * scale, 8);
    const stemMat = new THREE.MeshStandardMaterial({ color: palette().stem, roughness: 0.9, metalness: 0.02 });
    const stem = new THREE.Mesh(stemGeo, stemMat);
    stem.position.y = -1.05 * scale;
    stem.position.z = 0.01;
    g.add(stem);
    g.userData.leafMat = mat;
    g.userData.stemMat = stemMat;
    return g;
  }

  const leafA = makeLeaf(palette().leafA, 0.95);
  leafA.position.set(-1.05, 0.45, 0.1);
  leafA.rotation.set(0.35, 0.55, -0.35);
  group.add(leafA);

  const leafB = makeLeaf(palette().leafB, 0.78);
  leafB.position.set(1.1, -0.15, -0.15);
  leafB.rotation.set(-0.45, -0.5, 0.55);
  group.add(leafB);

  // small seed / berry cluster (forest floor feel)
  const seedMat = new THREE.MeshStandardMaterial({ color: palette().seed, roughness: 0.7, metalness: 0.04 });
  const seed = new THREE.Group();
  const s1 = new THREE.Mesh(new THREE.SphereGeometry(0.28, 20, 20), seedMat);
  s1.position.set(0, 0, 0);
  seed.add(s1);
  const s2 = new THREE.Mesh(new THREE.SphereGeometry(0.2, 20, 20), seedMat);
  s2.position.set(0.28, -0.12, 0.12);
  seed.add(s2);
  const s3 = new THREE.Mesh(new THREE.SphereGeometry(0.16, 20, 20), seedMat);
  s3.position.set(-0.2, -0.18, 0.18);
  seed.add(s3);
  seed.position.set(0.0, -1.05, 0.35);
  group.add(seed);

  function applyTheme() {
    const p = palette();
    leafA.userData.leafMat.color.setHex(p.leafA);
    leafA.userData.stemMat.color.setHex(p.stem);
    leafB.userData.leafMat.color.setHex(p.leafB);
    leafB.userData.stemMat.color.setHex(p.stem);
    seedMat.color.setHex(p.seed);
    amb.color.setHex(p.amb);
    key.color.setHex(p.light);
  }

  function resizeRendererToDisplaySize() {
    const width = canvas.clientWidth;
    const height = canvas.clientHeight;
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const w = Math.floor(width * dpr);
    const h = Math.floor(height * dpr);
    const needResize = canvas.width !== w || canvas.height !== h;
    if (needResize) renderer.setSize(w, h, false);
    return needResize;
  }

  let then = 0;
  let raf = 0;
  let visible = true;
  let pointerX = 0, pointerY = 0, lookX = 0, lookY = 0;

  function motionAllowed() {
    return visible && !reduceMotion.matches && !coarse.matches && !saveData;
  }

  function render(now) {
    raf = 0;
    const time = now * 0.001;
    const delta = Math.min(time - then, 1 / 20);
    then = time;

    if (resizeRendererToDisplaySize()) {
      const w = canvas.clientWidth;
      const h = canvas.clientHeight;
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
    }

    lookX += (pointerX - lookX) * 0.03;
    lookY += (pointerY - lookY) * 0.03;
    group.rotation.y = Math.sin(time * 0.22) * 0.16 + lookX * 0.22;
    group.rotation.x = Math.cos(time * 0.18) * 0.05 + lookY * 0.1;

    leafA.position.y = 0.45 + Math.sin(time * 0.85) * 0.07;
    leafA.rotation.z = -0.35 + Math.sin(time * 0.7) * 0.06;
    leafA.rotation.x = 0.35 + Math.cos(time * 0.5) * 0.04;
    leafB.position.y = -0.15 + Math.sin(time * 0.75 + 1.4) * 0.07;
    leafB.rotation.z = 0.55 + Math.sin(time * 0.6 + 0.8) * 0.06;
    leafB.rotation.x = -0.45 + Math.cos(time * 0.45 + 0.4) * 0.04;
    seed.position.y = -1.05 + Math.sin(time * 0.9 + 2.2) * 0.04;
    seed.rotation.y += delta * 0.18;

    renderer.render(scene, camera);
    if (motionAllowed()) raf = requestAnimationFrame(render);
  }

  function drawStatic() {
    resizeRendererToDisplaySize();
    const w = canvas.clientWidth || 1;
    const h = canvas.clientHeight || 1;
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    group.rotation.y = 0.16;
    group.rotation.x = -0.04;
    renderer.render(scene, camera);
  }

  function start() {
    if (raf) return;
    if (!motionAllowed()) { drawStatic(); return; }
    then = performance.now() * 0.001;
    raf = requestAnimationFrame(render);
  }
  function stop() { if (raf) { cancelAnimationFrame(raf); raf = 0; } }

  const io = new IntersectionObserver((entries) => {
    visible = entries[0] && entries[0].isIntersecting;
    if (visible) start(); else stop();
  }, { threshold: 0.1 });
  io.observe(canvas);

  window.addEventListener('pointermove', (e) => {
    if (!motionAllowed()) return;
    const r = canvas.getBoundingClientRect();
    pointerX = ((e.clientX - r.left) / r.width - 0.5) * 2;
    pointerY = ((e.clientY - r.top) / r.height - 0.5) * 2;
  }, { passive: true });

  document.addEventListener('visibilitychange', () => { if (document.hidden) stop(); else start(); });
  window.addEventListener('resize', () => { if (!motionAllowed()) drawStatic(); }, { passive: true });

  const mo = new MutationObserver(() => { applyTheme(); if (!motionAllowed()) drawStatic(); });
  mo.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });

  const onMotionChange = () => { stop(); start(); };
  if (reduceMotion.addEventListener) reduceMotion.addEventListener('change', onMotionChange);

  applyTheme();
  drawStatic();
  start();
})();

'use strict';

const PAPER = {
  a4: { name: 'A4', w: 210, h: 297 },
  letter: { name: 'Carta', w: 215.9, h: 279.4 },
  legal: { name: 'Oficio', w: 215.9, h: 355.6 },
  tabloid: { name: 'Tabloide', w: 279.4, h: 431.8 },
  a3: { name: 'A3', w: 297, h: 420 },
};

const state = {
  sessionId: '',
  imageURL: '',
  imageName: '',
  image: null,
  layout: null,
  zoom: 1,
};

const el = (id) => document.getElementById(id);
const form = el('configForm');
const canvas = el('preview');
const ctx = canvas.getContext('2d');

function init() {
  bindUpload();
  bindControls();
  updateOverlapLabel();
  refreshLayout();
}

function bindUpload() {
  const drop = el('dropZone');
  const input = el('fileInput');
  const change = el('changeImage');

  drop.addEventListener('click', () => input.click());
  drop.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' || event.key === ' ') input.click();
  });
  ['dragenter', 'dragover'].forEach((name) => drop.addEventListener(name, (event) => {
    event.preventDefault();
    drop.classList.add('drag');
  }));
  ['dragleave', 'drop'].forEach((name) => drop.addEventListener(name, () => drop.classList.remove('drag')));
  drop.addEventListener('drop', (event) => {
    event.preventDefault();
    const file = event.dataTransfer.files[0];
    if (file) upload(file);
  });
  input.addEventListener('change', () => {
    const file = input.files[0];
    if (file) upload(file);
  });
  change.addEventListener('click', () => {
    input.value = '';
    input.click();
  });
}

function bindControls() {
  form.addEventListener('input', () => {
    updateOverlapLabel();
    refreshLayout();
  });
  form.addEventListener('change', refreshLayout);
  el('generateBtn').addEventListener('click', generatePDF);
  el('zoomIn').addEventListener('click', () => setZoom(state.zoom + 0.15));
  el('zoomOut').addEventListener('click', () => setZoom(state.zoom - 0.15));
  el('zoomReset').addEventListener('click', () => setZoom(1));
}

function upload(file) {
  if (!['image/jpeg', 'image/png'].includes(file.type)) {
    showToast('Solo se aceptan JPG o PNG.', 'error');
    return;
  }
  if (file.size > 25 * 1024 * 1024) {
    showToast('La imagen supera 25 MB.', 'error');
    return;
  }

  const progress = el('uploadProgress');
  const fill = el('progressFill');
  const text = el('progressText');
  el('dropZone').classList.add('hidden');
  el('fileInfo').classList.add('hidden');
  progress.classList.remove('hidden');
  fill.style.width = '0%';
  text.textContent = 'Subiendo… 0%';

  const xhr = new XMLHttpRequest();
  xhr.open('POST', '/api/upload');
  xhr.upload.addEventListener('progress', (event) => {
    if (!event.lengthComputable) return;
    const pct = Math.round((event.loaded / event.total) * 100);
    fill.style.width = `${pct}%`;
    text.textContent = `Subiendo… ${pct}%`;
  });
  xhr.addEventListener('load', () => {
    progress.classList.add('hidden');
    let data;
    try { data = JSON.parse(xhr.responseText); } catch { data = null; }
    if (xhr.status !== 200 || !data?.ok) {
      resetUploadUI();
      showToast(data?.message || 'No se pudo subir la imagen.', 'error');
      return;
    }
    onUploadReady(file, data);
  });
  xhr.addEventListener('error', () => {
    progress.classList.add('hidden');
    resetUploadUI();
    showToast('No se pudo conectar con el servidor.', 'error');
  });

  const fd = new FormData();
  fd.append('image', file);
  xhr.send(fd);
}

function onUploadReady(file, data) {
  if (state.imageURL) URL.revokeObjectURL(state.imageURL);
  state.sessionId = data.sessionId;
  state.imageURL = URL.createObjectURL(file);
  state.imageName = file.name;
  el('thumb').src = state.imageURL;
  el('fileName').textContent = file.name;
  el('fileMeta').textContent = `${data.width} × ${data.height} px · ${formatBytes(data.bytes)} · expira en 45 min`;
  el('fileInfo').classList.remove('hidden');
  el('generateBtn').disabled = false;
  setStatus('Imagen lista. Ajusta medidas o genera el PDF.', 'ok');

  const img = new Image();
  img.onload = () => {
    state.image = img;
    renderPreview();
  };
  img.src = state.imageURL;
  refreshLayout();
}

function resetUploadUI() {
  el('dropZone').classList.remove('hidden');
  el('fileInfo').classList.add('hidden');
  el('generateBtn').disabled = !state.sessionId;
}

function currentConfig() {
  const data = new FormData(form);
  return {
    paper: data.get('paper'),
    orientation: data.get('orientation'),
    columns: Number(data.get('columns') || 2),
    rows: Number(data.get('rows') || 2),
    overlapMm: Number(data.get('overlapMm') || 0),
    dpi: Number(data.get('dpi') || 180),
    quality: Number(data.get('quality') || 90),
    guides: el('guides').checked,
  };
}

function updateOverlapLabel() {
  el('overlapValue').textContent = el('overlapMm').value;
}

async function refreshLayout() {
  const cfg = currentConfig();
  const params = new URLSearchParams({
    paper: cfg.paper,
    orientation: cfg.orientation,
    columns: String(cfg.columns),
    rows: String(cfg.rows),
    overlapMm: String(cfg.overlapMm),
    dpi: String(cfg.dpi),
    quality: String(cfg.quality),
    guides: cfg.guides ? '1' : '0',
  });
  try {
    const res = await fetch(`/api/preview?${params}`);
    const data = await res.json();
    if (!data.ok) throw new Error(data.message || 'Configuración inválida');
    state.layout = data.layout;
    updateSummary();
    renderPreview();
  } catch (error) {
    setStatus(error.message, 'error');
  }
}

function updateSummary() {
  const l = state.layout;
  if (!l) return;
  el('sumPages').textContent = `${l.pages} (${l.config.columns} × ${l.config.rows})`;
  el('sumSize').textContent = `${formatMM(l.finalWidthMm)} × ${formatMM(l.finalHeightMm)}`;
  el('sumPaper').textContent = `${l.paper.name} ${formatMM(l.pageWidthMm)} × ${formatMM(l.pageHeightMm)}`;
  el('sumPixels').textContent = `${l.pageWidthPx} × ${l.pageHeightPx}px`;
  const heavy = l.pages >= 36 || l.config.dpi >= 240;
  if (!state.sessionId) {
    setStatus('Sube una imagen para comenzar.', '');
  } else if (heavy) {
    setStatus('Configuración pesada: puede tardar y generar un PDF grande.', 'warn');
  } else {
    setStatus('Listo para generar. Recuerda imprimir al 100%.', 'ok');
  }
}

function renderPreview() {
  const l = state.layout;
  if (!state.image || !l) {
    canvas.classList.add('hidden');
    el('placeholder').classList.remove('hidden');
    return;
  }
  el('placeholder').classList.add('hidden');
  canvas.classList.remove('hidden');

  const maxBase = 920;
  const scale = Math.min(maxBase / l.finalWidthMm, 720 / l.finalHeightMm) * state.zoom;
  const width = Math.max(180, Math.round(l.finalWidthMm * scale));
  const height = Math.max(180, Math.round(l.finalHeightMm * scale));
  const dpr = Math.max(1, window.devicePixelRatio || 1);
  canvas.style.width = `${width}px`;
  canvas.style.height = `${height}px`;
  canvas.width = Math.round(width * dpr);
  canvas.height = Math.round(height * dpr);
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, width, height);
  ctx.drawImage(state.image, 0, 0, width, height);

  const pageW = l.pageWidthMm * scale;
  const pageH = l.pageHeightMm * scale;
  const stepW = l.stepWidthMm * scale;
  const stepH = l.stepHeightMm * scale;
  const ov = l.config.overlapMm * scale;

  ctx.save();
  ctx.lineWidth = 1;
  ctx.font = '700 12px system-ui, sans-serif';
  ctx.textBaseline = 'top';
  for (let row = 0; row < l.config.rows; row++) {
    for (let col = 0; col < l.config.columns; col++) {
      const x = col * stepW;
      const y = row * stepH;
      ctx.fillStyle = 'rgba(245, 158, 11, 0.22)';
      if (ov > 0 && col > 0) ctx.fillRect(x, y, ov, pageH);
      if (ov > 0 && col < l.config.columns - 1) ctx.fillRect(x + pageW - ov, y, ov, pageH);
      if (ov > 0 && row > 0) ctx.fillRect(x, y, pageW, ov);
      if (ov > 0 && row < l.config.rows - 1) ctx.fillRect(x, y + pageH - ov, pageW, ov);

      ctx.strokeStyle = 'rgba(255,255,255,.92)';
      ctx.setLineDash([]);
      ctx.strokeRect(x + .5, y + .5, pageW - 1, pageH - 1);

      ctx.strokeStyle = 'rgba(239,68,68,.95)';
      ctx.setLineDash([6, 4]);
      if (ov > 0 && col > 0) drawLine(x + ov, y, x + ov, y + pageH);
      if (ov > 0 && col < l.config.columns - 1) drawLine(x + pageW - ov, y, x + pageW - ov, y + pageH);
      if (ov > 0 && row > 0) drawLine(x, y + ov, x + pageW, y + ov);
      if (ov > 0 && row < l.config.rows - 1) drawLine(x, y + pageH - ov, x + pageW, y + pageH - ov);

      const label = `${row * l.config.columns + col + 1}`;
      const pad = 6;
      const tw = ctx.measureText(label).width + pad * 2;
      ctx.setLineDash([]);
      ctx.fillStyle = 'rgba(2,6,23,.82)';
      roundRect(ctx, x + 8, y + 8, tw, 24, 8);
      ctx.fill();
      ctx.fillStyle = '#e0f2fe';
      ctx.fillText(label, x + 8 + pad, y + 13);
    }
  }
  ctx.restore();
}

function drawLine(x1, y1, x2, y2) {
  ctx.beginPath();
  ctx.moveTo(x1, y1);
  ctx.lineTo(x2, y2);
  ctx.stroke();
}

function roundRect(ctx, x, y, w, h, r) {
  const rr = Math.min(r, w / 2, h / 2);
  ctx.beginPath();
  ctx.moveTo(x + rr, y);
  ctx.arcTo(x + w, y, x + w, y + h, rr);
  ctx.arcTo(x + w, y + h, x, y + h, rr);
  ctx.arcTo(x, y + h, x, y, rr);
  ctx.arcTo(x, y, x + w, y, rr);
  ctx.closePath();
}

function setZoom(value) {
  state.zoom = Math.max(0.35, Math.min(2.4, value));
  el('zoomLabel').textContent = `${Math.round(state.zoom * 100)}%`;
  renderPreview();
}

async function generatePDF() {
  if (!state.sessionId) {
    showToast('Primero sube una imagen.', 'error');
    return;
  }
  const btn = el('generateBtn');
  btn.disabled = true;
  btn.textContent = 'Generando…';
  setStatus('Generando PDF. No cierres esta pestaña.', 'warn');

  try {
    const cfg = currentConfig();
    const fd = new FormData();
    fd.append('sessionId', state.sessionId);
    fd.append('paper', cfg.paper);
    fd.append('orientation', cfg.orientation);
    fd.append('columns', String(cfg.columns));
    fd.append('rows', String(cfg.rows));
    fd.append('overlapMm', String(cfg.overlapMm));
    fd.append('dpi', String(cfg.dpi));
    fd.append('quality', String(cfg.quality));
    fd.append('guides', cfg.guides ? '1' : '0');

    const res = await fetch('/api/generate', { method: 'POST', body: fd });
    const type = res.headers.get('Content-Type') || '';
    if (!res.ok) {
      let message = 'No se pudo generar el PDF.';
      if (type.includes('application/json')) {
        const data = await res.json();
        message = data.message || message;
      } else {
        message = await res.text();
      }
      throw new Error(message);
    }
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `poster_${cfg.paper}_${cfg.columns}x${cfg.rows}_${cfg.dpi}dpi.pdf`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    showToast('PDF generado correctamente.', 'ok');
    setStatus('PDF generado. Imprime en tamaño real / 100%.', 'ok');
  } catch (error) {
    showToast(error.message, 'error');
    setStatus(error.message, 'error');
  } finally {
    btn.disabled = false;
    btn.textContent = 'Generar y descargar PDF';
  }
}

function setStatus(message, type) {
  const node = el('status');
  node.textContent = message;
  node.className = `status ${type || ''}`;
}

function showToast(message, type = '') {
  const node = el('toast');
  node.textContent = message;
  node.className = `toast ${type}`;
  node.classList.remove('hidden');
  clearTimeout(showToast.timer);
  showToast.timer = setTimeout(() => node.classList.add('hidden'), 4200);
}

function formatBytes(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

function formatMM(mm) {
  if (mm >= 1000) return `${(mm / 1000).toFixed(2)} m`;
  return `${Math.round(mm)} mm`;
}

init();

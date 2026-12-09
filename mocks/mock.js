// Shared mock logic: example numbers, projection, chart, table.
// Each mock page supplies its own markup and CSS tokens (--s1..--s3, --grid, --muted, --ink, --surface).
(function () {
  const SERIES = [
    { key: 'rente', name: 'Rente', color: '--s1' },
    { key: 'kapital', name: 'Kapital', color: '--s2' },
    { key: 'misch', name: 'Mischform', color: '--s3' },
  ];
  const START = 65;
  const END = 95;

  const chf = (n) => Math.round(n).toLocaleString('de-CH').replace(/[’',]/g, ' ');
  const num = (name, fallback) => {
    const el = document.querySelector(`[data-in="${name}"]`);
    if (!el) return fallback;
    const v = parseFloat(String(el.value).replace(/[^0-9.,-]/g, '').replace(',', '.'));
    return Number.isFinite(v) ? v : fallback;
  };

  // Capital pays out the same yearly amount the pension would, until it is used up.
  function drawdown(capital, payout, rate) {
    const income = [];
    const rest = [];
    let c = capital;
    let emptyAt = null;
    for (let age = START; age <= END; age++) {
      const out = Math.min(c, payout);
      income.push(out);
      c = (c - out) * (1 + rate);
      rest.push(c);
      if (emptyAt === null && c <= 0.5) emptyAt = age + (payout > 0 ? out / payout : 0);
    }
    return { income, rest, emptyAt };
  }

  function project() {
    const capital = num('kapital', 620000);
    const uws = num('uws', 5.2) / 100;
    const ahv = num('ahv', 28800);
    const share = num('anteil', 40) / 100;
    const rate = num('rendite', 2) / 100;
    const pension = capital * uws;
    const full = drawdown(capital, pension, rate);
    const part = drawdown(capital * share, pension * share, rate);
    const ages = [];
    for (let a = START; a <= END; a++) ages.push(a);
    return {
      ages,
      ahv,
      pension,
      share,
      rente: ages.map(() => pension),
      kapital: full.income,
      misch: part.income.map((v) => v + pension * (1 - share)),
      restKapital: full.rest,
      restMisch: part.rest,
      breakeven: full.emptyAt,
    };
  }

  function fill(p) {
    const set = (k, v) => document.querySelectorAll(`[data-k="${k}"]`).forEach((e) => (e.textContent = v));
    set('pension', chf(p.pension));
    set('pension-m', chf(p.pension / 12));
    set('total-m', chf((p.pension + p.ahv) / 12));
    set('ahv-m', chf(p.ahv / 12));
    set('breakeven', p.breakeven ? String(Math.floor(p.breakeven)) : '95+');
    set('years', p.breakeven ? (p.breakeven - START).toFixed(1).replace('.', ',') : '30+');
    set('misch-rente', chf(p.pension * (1 - p.share)));
    set('misch-kapital', chf(num('kapital', 620000) * p.share));
    set('anteil', Math.round(p.share * 100));
    set('rest85', chf(p.restKapital[85 - START]));
  }

  function table(p) {
    const body = document.querySelector('[data-table]');
    if (!body) return;
    body.innerHTML = '';
    for (let age = START; age <= END; age += 5) {
      const i = age - START;
      const tr = document.createElement('tr');
      [age, chf(p.rente[i]), chf(p.kapital[i]), chf(p.misch[i]), chf(p.restKapital[i])].forEach((v, c) => {
        const cell = document.createElement(c === 0 ? 'th' : 'td');
        cell.textContent = v;
        tr.appendChild(cell);
      });
      body.appendChild(tr);
    }
  }

  const NS = 'http://www.w3.org/2000/svg';
  const svgEl = (tag, attrs, parent) => {
    const e = document.createElementNS(NS, tag);
    for (const k in attrs) e.setAttribute(k, attrs[k]);
    if (parent) parent.appendChild(e);
    return e;
  };

  function chart(p) {
    const host = document.querySelector('[data-chart]');
    if (!host) return;
    host.innerHTML = '';
    host.style.position = 'relative';
    const W = Math.max(320, host.clientWidth);
    const H = Math.max(220, Math.min(340, W * 0.5));
    const m = { t: 14, r: 92, b: 30, l: 46 };
    const iw = W - m.l - m.r;
    const ih = H - m.t - m.b;
    const max = Math.ceil((p.pension * 1.15) / 10000) * 10000 || 10000;
    const x = (age) => m.l + ((age - START) / (END - START + 1)) * iw;
    const y = (v) => m.t + ih - (v / max) * ih;
    const svg = svgEl('svg', { viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img', 'aria-label': 'PK-Einkommen pro Jahr nach Alter, drei Varianten' }, host);

    for (let v = 0; v <= max; v += 10000) {
      svgEl('line', { x1: m.l, x2: m.l + iw, y1: y(v), y2: y(v), stroke: 'var(--grid)', 'stroke-width': 1 }, svg);
      const t = svgEl('text', { x: m.l - 8, y: y(v) + 4, 'text-anchor': 'end', fill: 'var(--muted)', 'font-size': 11 }, svg);
      t.textContent = v === 0 ? '0' : `${v / 1000}k`;
    }
    for (let a = START; a <= END; a += 5) {
      const t = svgEl('text', { x: x(a), y: H - 8, 'text-anchor': 'middle', fill: 'var(--muted)', 'font-size': 11 }, svg);
      t.textContent = a;
    }

    const ends = [];
    SERIES.forEach((s) => {
      const vals = p[s.key];
      let d = '';
      vals.forEach((v, i) => {
        const x0 = x(START + i);
        const x1 = x(START + i + 1);
        d += `${i === 0 ? 'M' : 'L'}${x0.toFixed(1)},${y(v).toFixed(1)} L${x1.toFixed(1)},${y(v).toFixed(1)} `;
      });
      svgEl('path', { d, fill: 'none', stroke: `var(${s.color})`, 'stroke-width': 2, 'stroke-linejoin': 'round', 'stroke-linecap': 'round' }, svg);
      ends.push({ s, v: vals[vals.length - 1], yy: y(vals[vals.length - 1]) });
    });

    // Direct labels at the line ends, nudged apart when they would collide.
    ends.sort((a, b) => a.yy - b.yy);
    for (let i = 1; i < ends.length; i++) if (ends[i].yy - ends[i - 1].yy < 15) ends[i].yy = ends[i - 1].yy + 15;
    ends.forEach((e) => {
      svgEl('circle', { cx: m.l + iw, cy: y(e.v), r: 4, fill: `var(${e.s.color})`, stroke: 'var(--surface)', 'stroke-width': 2 }, svg);
      const t = svgEl('text', { x: m.l + iw + 10, y: e.yy + 4, fill: 'var(--ink)', 'font-size': 12, 'font-weight': 600 }, svg);
      t.textContent = e.s.name;
    });

    const cross = svgEl('line', { y1: m.t, y2: m.t + ih, stroke: 'var(--muted)', 'stroke-width': 1, 'stroke-dasharray': '3 3', visibility: 'hidden' }, svg);
    const tip = document.createElement('div');
    tip.className = 'tip';
    tip.hidden = true;
    host.appendChild(tip);
    const hit = svgEl('rect', { x: m.l, y: m.t, width: iw, height: ih, fill: 'transparent' }, svg);
    const move = (ev) => {
      const box = svg.getBoundingClientRect();
      const px = ((ev.clientX - box.left) / box.width) * W;
      const i = Math.max(0, Math.min(END - START, Math.floor(((px - m.l) / iw) * (END - START + 1))));
      const cx = (x(START + i) + x(START + i + 1)) / 2;
      cross.setAttribute('x1', cx);
      cross.setAttribute('x2', cx);
      cross.setAttribute('visibility', 'visible');
      tip.innerHTML =
        `<b>Alter ${START + i}</b>` +
        SERIES.map((s) => `<span><i style="background:var(${s.color})"></i>${s.name}<em>${chf(p[s.key][i])}</em></span>`).join('');
      tip.hidden = false;
      const left = (cx / W) * box.width;
      tip.style.left = `${Math.min(left + 12, box.width - tip.offsetWidth - 4)}px`;
      tip.style.top = `${m.t}px`;
    };
    hit.addEventListener('pointermove', move);
    hit.addEventListener('pointerdown', move);
    hit.addEventListener('pointerleave', () => {
      cross.setAttribute('visibility', 'hidden');
      tip.hidden = true;
    });
  }

  function render() {
    const p = project();
    fill(p);
    table(p);
    chart(p);
  }

  document.addEventListener('input', (e) => {
    if (e.target.matches('[data-in]')) render();
  });
  window.addEventListener('resize', render);
  document.addEventListener('DOMContentLoaded', render);
})();

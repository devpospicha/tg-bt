// script.js — updated to match dark UI layout

let gameHistory = [];

const BEAD_PLATE_ROWS = 6;
const BEAD_PLATE_COLS = 6;
const BIG_ROAD_ROWS = 6;
const BIG_ROAD_COLS = 40;

// DOM ready
document.addEventListener('DOMContentLoaded', () => {
    document.getElementById('loadFileBtn').addEventListener('click', onLoadFileClick);
    document.getElementById('clearBtn').addEventListener('click', () => { gameHistory = []; renderAll(); });
    document.getElementById('jsonFileInput').addEventListener('change', () => { /* noop */ });

    // Try auto-load local history.json
    fetch('./history.json').then(r => { if (!r.ok) throw new Error('no'); return r.json(); })
        .then(parsed => { const arr = normalizeJsonToHistory(parsed); if (arr && arr.length) { gameHistory = arr; } })
        .catch(() => {/* ignore */ })
        .finally(() => { renderAll(); });
});

// normalize JSON
function normalizeJsonToHistory(parsed) {
    if (!parsed) return [];
    if (!Array.isArray(parsed) && parsed.history && Array.isArray(parsed.history)) parsed = parsed.history;
    if (Array.isArray(parsed) && parsed.length && typeof parsed[0] === 'string') return parsed.map(s => String(s).trim().toUpperCase()).filter(x => ['B', 'P', 'T'].includes(x));
    if (Array.isArray(parsed) && parsed.length && typeof parsed[0] === 'object') {
        const out = []; parsed.forEach(it => { if (!it) return; let ch = it.result || it.r || it.type || null; if (typeof ch === 'string') { ch = ch.trim().toUpperCase(); if (['B', 'P', 'T'].includes(ch)) out.push(ch); } const tie = parseInt(it.tie || it.ties || 0, 10) || 0; for (let i = 0; i < tie; i++) out.push('T'); });
        return out;
    }
    return [];
}

// load via chooser
function onLoadFileClick() {
    const input = document.getElementById('jsonFileInput');
    if (!input.files || !input.files[0]) { alert('Choose a JSON file'); return; }
    const reader = new FileReader();
    reader.onload = e => {
        try {
            const parsed = JSON.parse(e.target.result);
            const arr = normalizeJsonToHistory(parsed);
            if (!arr || !arr.length) { alert('No valid results'); return; }
            gameHistory = arr; renderAll();
        } catch (err) { alert('Invalid JSON: ' + err.message); }
    };
    reader.readAsText(input.files[0]);
}

// render pipeline
function renderAll() {
    document.getElementById('historyDisplay').textContent = gameHistory.join(',');
    const big = calculateBigRoad();
    drawBeadPlate();
    drawBigRoad(big);
    drawDerivedRoad('bigEyeBoyGrid', big, 1, 'bigEyeBoy-hollow');
    drawDerivedRoad('smallRoadGrid', big, 2, 'smallRoad-solid');
    drawDerivedRoad('cockroachPigGrid', big, 3, 'cockroachPig-slash');
    drawBigBead();
    updateStats();
}

// Big Road placement (stack down or new col)
function calculateBigRoad() {
    const grid = Array(BIG_ROAD_ROWS).fill(0).map(() => Array(BIG_ROAD_COLS).fill(''));
    let prev = null, col = 0, row = 0, lastPlaced = { r: -1, c: -1 };
    function nextCol() { col++; while (col < BIG_ROAD_COLS && grid[0][col] !== '') col++; row = 0; }
    for (const ch of gameHistory) {
        if (ch === 'T') { if (lastPlaced.r >= 0) grid[lastPlaced.r][lastPlaced.c] += 'T'; continue; }
        if (!prev) { col = 0; while (col < BIG_ROAD_COLS && grid[0][col] !== '') col++; row = 0; grid[row][col] = ch; prev = ch; lastPlaced = { r: row, c: col }; continue; }
        if (ch === prev) {
            if (row + 1 < BIG_ROAD_ROWS && grid[row + 1][col] === '') { row++; grid[row][col] = ch; lastPlaced = { r: row, c: col }; }
            else { nextCol(); if (col < BIG_ROAD_COLS) { grid[row][col] = ch; lastPlaced = { r: row, c: col }; } }
        } else { nextCol(); if (col < BIG_ROAD_COLS) { grid[row][col] = ch; prev = ch; lastPlaced = { r: row, c: col }; } }
    }
    return grid;
}

// helpers to create cells
function makeSymbol(cls, text) {
    const s = document.createElement('div'); s.className = 'symbol ' + (cls || ''); if (text) s.textContent = text; return s;
}

// bead plate
function drawBeadPlate() {
    const el = document.getElementById('beadPlateGrid'); el.innerHTML = '';
    for (let r = 0; r < BEAD_PLATE_ROWS; r++) {
        for (let c = 0; c < BEAD_PLATE_COLS; c++) {
            const idx = c * BEAD_PLATE_ROWS + r;
            const v = gameHistory[idx];
            const cell = document.createElement('div'); cell.className = 'grid-cell';
            cell.style.width = '30px'; cell.style.height = '30px';
            if (v) {
                const s = makeSymbol(v.startsWith('B') ? 'banker-solid' : v.startsWith('P') ? 'player-solid' : 'tie-solid', v === 'T' ? '和' : '');
                cell.appendChild(s);
            }
            el.appendChild(cell);
        }
    }
}

// draw big road with explicit placement
function drawBigRoad(gridData) {
    const el = document.getElementById('bigRoadGrid'); el.innerHTML = '';
    for (let r = 0; r < BIG_ROAD_ROWS; r++) {
        for (let c = 0; c < BIG_ROAD_COLS; c++) {
            const cell = document.createElement('div'); cell.className = 'grid-cell';
            cell.style.gridColumnStart = c + 1; cell.style.gridRowStart = r + 1;
            cell.style.width = getVarPx('--big-cell', 34) + 'px';
            cell.style.height = getVarPx('--big-cell', 34) + 'px';
            const v = gridData[r][c];
            if (v) {
                const base = v[0];
                const s = makeSymbol(base === 'B' ? 'banker-hollow' : 'player-hollow', '');
                if (v.includes('T')) cell.classList.add('tie-line');
                cell.appendChild(s);
            }
            el.appendChild(cell);
        }
    }
}

// derived roads calculations
function isFilled(bigRoadData, r, c) { if (r < 0 || r >= BIG_ROAD_ROWS || c < 0 || c >= BIG_ROAD_COLS) return false; return bigRoadData[r][c] !== ''; }
function calculateDerivedCell(bigRoadData, col, row, skipDistance) {
    if (col < skipDistance) return null;
    const targetCol = col - skipDistance; const cur = bigRoadData[row][col]; if (!cur) return null;
    const isNewCol = (row === 0) || !isFilled(bigRoadData, row - 1, col);
    if (col === skipDistance && row === 0) return null;
    if (isNewCol) { const C1 = isFilled(bigRoadData, 1, targetCol); const C2 = isFilled(bigRoadData, 0, targetCol + 1); if (C1 && C2) return 'B'; return 'R'; }
    const cellA = bigRoadData[row][targetCol] || ''; const cellB = (row - 1 >= 0) ? (bigRoadData[row - 1][targetCol] || '') : '';
    if ((cellA !== '') === (cellB !== '')) return 'R'; return 'B';
}
function drawDerivedRoad(id, big, skip, cls) {
    const el = document.getElementById(id); el.innerHTML = '';
    for (let r = 0; r < BIG_ROAD_ROWS; r++) {
        for (let c = 0; c < BIG_ROAD_COLS; c++) {
            const cell = document.createElement('div'); cell.className = 'grid-cell';
            cell.style.gridColumnStart = c + 1; cell.style.gridRowStart = r + 1;
            const v = big[r][c];
            if (v) {
                const d = calculateDerivedCell(big, c, r, skip);
                if (d) {
                    const s = makeSymbol('', '');
                    s.classList.add(d === 'R' ? 'derived-road-red' : 'derived-road-blue'); if (cls === 'cockroachPig-slash') s.classList.add('cockroachPig-slash');
                    cell.appendChild(s);
                }
            }
            el.appendChild(cell);
        }
    }
}

// bottom-left big bead display
function drawBigBead() {
    const el = document.getElementById('bigBeadGrid'); el.innerHTML = '';
    const N = 40; const arr = gameHistory.slice(-N).reverse();
    for (let i = 0; i < 40; i++) {
        const v = arr[i];
        const cell = document.createElement('div'); cell.className = 'grid-cell';
        cell.style.width = '32px'; cell.style.height = '32px';
        if (v) {
            const s = makeSymbol(v === 'B' ? 'banker-solid' : v === 'P' ? 'player-solid' : 'tie-solid', v === 'T' ? '和' : '');
            cell.appendChild(s);
        }
        el.appendChild(cell);
    }
}

// stats
function updateStats() {
    const s = { B: 0, P: 0, T: 0 };
    gameHistory.forEach(ch => { if (ch === 'B') s.B++; else if (ch === 'P') s.P++; else if (ch === 'T') s.T++; });
    document.getElementById('stat-banker').textContent = s.B;
    document.getElementById('stat-player').textContent = s.P;
    document.getElementById('stat-tie').textContent = s.T;
    document.getElementById('stat-games').textContent = gameHistory.length;
}

// util: get CSS var px fallback
function getVarPx(name, fallback) {
    try {
        const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
        if (v.endsWith('px')) return parseFloat(v);
        return parseFloat(v) || fallback;
    } catch (e) { return fallback; }
}

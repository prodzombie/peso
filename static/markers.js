function localDate(date = new Date()) {
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    return `${date.getFullYear()}-${month}-${day}`;
}

function markerPeriodStart(period) {
    if (period === 'all') return '';
    const start = new Date();
    if (period === 'week') {
        start.setDate(start.getDate() - 7);
    } else {
        const months = { month: 1, '3months': 3, '6months': 6, year: 12 };
        start.setMonth(start.getMonth() - months[period]);
    }
    return localDate(start);
}

const markerList = document.getElementById('markerList');
const markerNumbers = document.getElementById('markerNumbers');

function markerBadge(text) {
    const badge = document.createElement('span');
    badge.className = 'marker-number';
    badge.textContent = text;
    return badge;
}

function renderMarkers(markers, period) {
    if (!Array.isArray(markers)) {
        markerList.textContent = 'Marker non disponibili';
        return [];
    }

    const today = localDate();
    const start = markerPeriodStart(period);
    const numbers = new Map();
    markerList.replaceChildren();
    markers.sort((a, b) => a.date.localeCompare(b.date));
    for (const marker of markers) {
        if (marker.date < start) continue;
        const planned = marker.date > today;

        const label = document.createElement('button');
        label.type = 'button';
        label.className = 'marker-chip';
        label.dataset.id = marker.id;
        label.setAttribute('aria-haspopup', 'dialog');
        label.addEventListener('click', () => openMarker(marker));
        if (!planned || period === 'all') {
            if (!numbers.has(marker.date)) numbers.set(marker.date, numbers.size + 1);
            label.append(markerBadge(numbers.get(marker.date)));
        }
        if (planned) {
            const hint = document.createElement('small');
            hint.textContent = 'In programma';
            label.append(hint);
        }
        const date = new Date(marker.date).toLocaleDateString('it-IT', {
            day: 'numeric', month: 'short', timeZone: 'UTC',
            year: marker.date.slice(0, 4) === today.slice(0, 4) ? undefined : 'numeric'
        });
        const text = document.createElement('span');
        text.className = 'marker-chip__text';
        text.textContent = `${date} · ${marker.name}`;
        label.append(text);
        markerList.append(label);
    }
    return Array.from(numbers, ([date, number]) => ({ day: dayNumber(date), number }));
}

const markerEditor = document.getElementById('markerEditor');
const markerForm = document.getElementById('markerForm');
const markerName = document.getElementById('markerName');
const markerDate = document.getElementById('markerDate');
const markerError = document.getElementById('markerError');
const saveMarker = markerForm.querySelector('[type=submit]');
const deleteMarker = document.getElementById('deleteMarker');
let editingMarker = null;

function fitMarkerEditor() {
    const viewport = window.visualViewport;
    if (!viewport || !markerEditor.open) return;
    markerEditor.style.bottom = `${Math.max(0, innerHeight - viewport.height - viewport.offsetTop)}px`;
    markerEditor.style.maxHeight = `${viewport.height}px`;
}

window.visualViewport?.addEventListener('resize', fitMarkerEditor);
window.visualViewport?.addEventListener('scroll', fitMarkerEditor);

function openMarker(marker = null) {
    editingMarker = marker;
    document.getElementById('markerTitle').textContent = marker ? 'Modifica marker' : 'Nuovo marker';
    markerName.value = marker?.name ?? '';
    markerName.autofocus = !marker;
    deleteMarker.hidden = !marker;
    markerDate.value = marker?.date ?? localDate();
    markerError.textContent = '';
    markerEditor.showModal();
    fitMarkerEditor();
    chart?.update('none');
}

document.getElementById('addMarker').addEventListener('click', () => openMarker());
markerEditor.addEventListener('close', () => {
    if (!markerEditor.open) editingMarker = null;
    chart?.update('none');
});

markerForm.querySelector('.marker-editor__close').addEventListener('click', () => markerEditor.close());
markerEditor.addEventListener('cancel', event => {
    if (saveMarker.disabled) event.preventDefault();
});
markerEditor.addEventListener('click', event => {
    if (event.target === markerEditor && !saveMarker.disabled) markerEditor.close();
});

markerForm.addEventListener('submit', event => {
    event.preventDefault();
    if (saveMarker.disabled) return;
    const name = markerName.value.trim();
    if (!name) {
        markerError.textContent = 'Scrivi un nome per il marker.';
        markerName.focus();
        return;
    }

    changeMarker(editingMarker ? 'PUT' : 'POST', { name, date: markerDate.value });
});

deleteMarker.addEventListener('click', () => {
    if (editingMarker && confirm(`Eliminare il marker «${editingMarker.name}»?`)) {
        changeMarker('DELETE');
    }
});

async function changeMarker(method, values) {
    markerError.textContent = '';
    for (const field of markerForm.elements) field.disabled = true;
    try {
        const url = editingMarker ? `/api/markers/${editingMarker.id}` : '/api/markers';
        const response = await fetch(url, {
            method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(values)
        });
        if (!response.ok) throw new Error();
        const saved = method === 'DELETE' ? null : await response.json();
        markerEditor.close();
        showToast(saved ? 'Marker salvato' : 'Marker eliminato', 'success');
        if (saved) {
            await selectPeriod(saved.date < markerPeriodStart(currentPeriod) ? 'all' : currentPeriod);
            markerList.querySelector(`[data-id="${saved.id}"]`)?.scrollIntoView({block: 'nearest', inline: 'nearest'});
        } else {
            await renderChart();
        }
    } catch {
        markerError.textContent = 'Operazione non riuscita. Riprova.';
    } finally {
        for (const field of markerForm.elements) field.disabled = false;
    }
}

function markerGroups(lines, scale, width) {
    const groups = [];
    for (const {day, number} of lines) {
        const x = scale.getPixelForValue(day);
        let first = number;
        let start = x;
        while (true) {
            const text = first === number ? String(number) : `${first}–${number}`;
            const badgeWidth = Math.max(20, 10 + text.length * 8);
            const left = Math.max(0, Math.min(width - badgeWidth, (start + x - badgeWidth) / 2));
            const row = [2, 1].find(row => {
                const previous = groups.findLast(group => group.row === row);
                return !previous || previous.left + previous.width + 4 <= left;
            });
            if (row) {
                groups.push({ first, last: number, start, text, width: badgeWidth, left, row });
                break;
            }
            const [earliest] = groups.splice(-2);
            first = earliest.first;
            start = earliest.start;
        }
    }
    return groups;
}

function selectedMarkerDay() {
    return markerEditor.open && editingMarker && dayNumber(editingMarker.date);
}

const markerLines = {
    id: 'markerLines',
    afterLayout({scales, width}, args, {lines}) {
        const groups = markerGroups(lines, scales.x, width);
        const selectedDay = selectedMarkerDay();
        const selected = lines.find(line => line.day === selectedDay)?.number;
        markerNumbers.replaceChildren();
        for (const group of groups) {
            const badge = markerBadge(group.text);
            badge.style.gridRow = group.row;
            badge.style.marginLeft = `${group.left}px`;
            badge.style.width = `${group.width}px`;
            badge.classList.toggle('is-selected', selected >= group.first && selected <= group.last);
            markerNumbers.append(badge);
        }
    },
    beforeDatasetsDraw({ctx, chartArea, scales}, args, {lines, color, highlight}) {
        const selected = selectedMarkerDay();
        ctx.save();
        ctx.setLineDash([4, 4]);
        for (const {day} of lines) {
            ctx.strokeStyle = day === selected ? highlight : color;
            ctx.lineWidth = day === selected ? 2.5 : 1;
            const x = scales.x.getPixelForValue(day);
            ctx.beginPath();
            ctx.moveTo(x, chartArea.top);
            ctx.lineTo(x, chartArea.bottom);
            ctx.stroke();
        }
        ctx.restore();
    }
};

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

function renderMarkers(markers, period) {
    if (!Array.isArray(markers)) {
        markerList.textContent = 'Marker non disponibili';
        return [];
    }

    const today = localDate();
    const start = markerPeriodStart(period);
    const dates = new Set();
    markerList.replaceChildren();
    for (const marker of markers) {
        if (marker.date < start) continue;
        const planned = marker.date > today;
        if (!planned || period === 'all') dates.add(marker.date);

        const label = document.createElement('button');
        label.type = 'button';
        label.className = 'marker-chip';
        label.dataset.id = marker.id;
        label.setAttribute('aria-haspopup', 'dialog');
        label.addEventListener('click', () => openMarker(marker));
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
        text.textContent = `${date} · ${marker.name}`;
        label.append(text);
        markerList.append(label);
    }
    return [...dates];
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
    chart?.draw();
}

document.getElementById('addMarker').addEventListener('click', () => openMarker());
markerEditor.addEventListener('close', () => {
    if (!markerEditor.open) editingMarker = null;
    chart?.draw();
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

const markerLines = {
    id: 'markerLines',
    beforeDatasetsDraw({ctx, chartArea, scales}, args, {days, color, highlight}) {
        const selected = markerEditor.open && editingMarker && dayNumber(editingMarker.date);
        ctx.save();
        ctx.setLineDash([4, 4]);
        for (const day of days) {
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

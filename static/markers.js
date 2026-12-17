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

        const label = document.createElement('span');
        label.className = 'marker-chip';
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

const markerLines = {
    id: 'markerLines',
    beforeDatasetsDraw({ctx, chartArea, scales}, args, {days, color}) {
        ctx.save();
        ctx.strokeStyle = color;
        ctx.lineWidth = 1;
        ctx.setLineDash([4, 4]);
        ctx.beginPath();
        for (const day of days) {
            const x = scales.x.getPixelForValue(day);
            ctx.moveTo(x, chartArea.top);
            ctx.lineTo(x, chartArea.bottom);
        }
        ctx.stroke();
        ctx.restore();
    }
};

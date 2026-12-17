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

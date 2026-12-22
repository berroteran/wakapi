// Draw the selected report from the same rows used by the accessible table.
(() => {
    const table = document.querySelector('.report-table table')
    if (!table || typeof Chart === 'undefined') return
    const columns = Array.from(table.tHead.rows[0].cells, c => c.textContent)
    const rows = Array.from(table.tBodies[0].rows, row => Array.from(row.cells, c => c.textContent))
    const series = table.dataset.series === 'true'
    const numeric = s => s.trim() !== '' && Number.isFinite(Number(s))
    let labels, datasets
    if (series && columns.includes('metric') && columns.includes('value')) {
        labels = [...new Set(rows.map(r => r[0]))]
        const groups = new Map()
        for (const [date, name, value] of rows) {
            if (!groups.has(name)) groups.set(name, new Map())
            groups.get(name).set(date, Number(value))
        }
        datasets = Array.from(groups, ([label, values]) => ({label, data: labels.map(d => values.get(d) ?? null)}))
    } else {
        const display = series ? rows : rows.slice(0, 20)
        labels = display.map(row => row[0])
        // Tables with different units remain individually labeled in the table.
        const indices = columns.map((_,i) => i).filter(i => i > 0 && display.some(r => numeric(r[i])))
        const selected = series ? indices : indices.slice(0,1)
        datasets = selected.map(i => ({label:columns[i], data:display.map(r => numeric(r[i]) ? Number(r[i]) : null)}))
    }
    if (!datasets.length) return
    const plot = document.querySelector('#report-plot')
    plot.hidden = false
    new Chart(plot.querySelector('canvas'), {
        type:series ? 'line' : 'bar',
        data:{labels,datasets},
        options:{responsive:true,maintainAspectRatio:false,scales:{y:{beginAtZero:true}}}
    })
})()

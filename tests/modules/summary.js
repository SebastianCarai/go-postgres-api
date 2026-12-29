import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.2/index.js';

export function handleSummary(data) {
    const rows = ['metric,stat,value'];

    for (const [name, metric] of Object.entries(data.metrics)) {
        for (const [stat, value] of Object.entries(metric.values)) {
            const rounded = metric.type === 'rate' && stat === 'rate'
                ? `${(value * 100).toFixed(2)}%`
                : Number.isInteger(value) ? value : value.toFixed(2);
            const unit = metric.contains === 'time' && stat !== 'count' ? ' ms' : '';
            rows.push(`"${name.replace(/"/g, '""')}",${stat},${rounded}${unit}`);
        }
    }

    return {
        stdout: textSummary(data, { indent: ' ', enableColors: true }),
        [__ENV.SUMMARY_FILE || 'summary.csv']: rows.join('\n'),
    };
}
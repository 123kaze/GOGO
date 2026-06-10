export function avg(values) {
  if (!values.length) return 0;
  return values.reduce((sum, item) => sum + item, 0) / values.length;
}

export function getStats(items) {
  return {
    avgProgress: Math.round(avg(items.map((item) => item.progress))),
    avgFit: Math.round(avg(items.map((item) => item.fit))),
    watchCount: items.filter((item) => ['红色', '橙色'].includes(item.risk)).length,
    confirmedCount: items.filter((item) => item.followUpStatus !== '待跟进').length,
  };
}

export function getPositionData(items, positions) {
  return positions.map((position) => {
    const scoped = items.filter((item) => item.position === position);

    return {
      position,
      人数: scoped.length,
      平均完成率: Math.round(avg(scoped.map((item) => item.progress))),
    };
  });
}

export function getWatchList(items) {
  const rank = { 红色: 4, 橙色: 3, 黄色: 2, 绿色: 1 };

  return [...items]
    .filter((item) => item.risk !== '绿色')
    .sort((a, b) => rank[b.risk] - rank[a.risk] || a.progress - b.progress);
}

export function getPrimaryRiskIntern(items) {
  const demoAnchor = items.find((item) => item.name === '唐一诺' && item.risk !== '绿色');
  return demoAnchor || getWatchList(items)[0] || items[0];
}

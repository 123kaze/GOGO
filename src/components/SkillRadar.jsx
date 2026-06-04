import React from 'react';
import {
  PolarAngleAxis,
  PolarGrid,
  PolarRadiusAxis,
  Radar as RadarShape,
  RadarChart,
  ResponsiveContainer,
  Tooltip,
} from 'recharts';

export function SkillRadar({ data }) {
  const chartData = Object.entries(data).map(([subject, score]) => ({ subject, score }));

  return (
    <ResponsiveContainer width="100%" height={270}>
      <RadarChart data={chartData}>
        <PolarGrid />
        <PolarAngleAxis dataKey="subject" tick={{ fontSize: 12 }} />
        <PolarRadiusAxis angle={90} domain={[0, 100]} tick={false} axisLine={false} />
        <RadarShape
          dataKey="score"
          stroke="#1f9d8a"
          fill="#1f9d8a"
          fillOpacity={0.24}
          strokeWidth={3}
          isAnimationActive={false}
        />
        <Tooltip />
      </RadarChart>
    </ResponsiveContainer>
  );
}

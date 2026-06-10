import React from 'react';
import { Bot, ShieldCheck } from 'lucide-react';
import { Button, Card, CardContent, Chip, ProgressBar } from '@heroui/react';
import { manualConfirmText } from '../utils/aiCopy';

export function Metric({ icon: Icon, label, value, sub, danger }) {
  return (
    <Card className={`metric heroui-surface ${danger ? 'danger' : ''}`}>
      <div className="metric-icon"><Icon size={20} /></div>
      <span>{label}</span>
      <strong>{value}</strong>
      <small>{sub}</small>
    </Card>
  );
}

export function PanelHeader({ icon: Icon, title, desc }) {
  return (
    <div className="panel-header">
      <div><Icon size={19} /><h2>{title}</h2></div>
      <p>{desc}</p>
    </div>
  );
}

export function AIBox({ title, text, children }) {
  return (
    <Card className="ai-box heroui-surface">
      <CardContent>
      <span><Bot size={17} /> {title}</span>
      {children || <p>{text}</p>}
      <small><ShieldCheck size={14} /> {manualConfirmText}</small>
      </CardContent>
    </Card>
  );
}

export function Status({ label, value }) {
  return (
    <div className="status">
      <span>{label}<b>{value}%</b></span>
      <ProgressBar className="hero-progress" value={value} maxValue={100} aria-label={label} />
    </div>
  );
}

export function EvidenceList({ items }) {
  return (
    <ul className="evidence-list">
      {items.map((item) => <li key={item}>{item}</li>)}
    </ul>
  );
}

export function TagList({ items, tone = 'neutral' }) {
  return (
    <div className={`tag-cloud ${tone}`}>
      {items.map((item) => <span key={item}>{item}</span>)}
    </div>
  );
}

export function RiskBadge({ risk }) {
  const color = { 绿色: 'success', 黄色: 'warning', 橙色: 'warning', 红色: 'danger' }[risk] || 'default';
  return <Chip className={`risk ${risk}`} color={color} size="sm">{risk}</Chip>;
}

export function StatusBadge({ value }) {
  const color = value === '待跟进' ? 'danger' : value === '已沟通' ? 'warning' : 'success';
  return <Chip className={`status-badge ${value}`} color={color} size="sm">{value}</Chip>;
}

export function ManualNotice({ text = manualConfirmText }) {
  return (
    <div className="manual-notice">
      <ShieldCheck size={16} />
      <span>{text}</span>
    </div>
  );
}

export function HeroButton({ children, className = '', variant = 'flat', color = 'default', ...props }) {
  return (
    <Button className={className} variant={variant} color={color} radius="sm" {...props}>
      {children}
    </Button>
  );
}

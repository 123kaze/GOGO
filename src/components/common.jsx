import React from 'react';
import { Bot, ShieldCheck } from 'lucide-react';
import { manualConfirmText } from '../utils/aiCopy';

export function Metric({ icon: Icon, label, value, sub, danger }) {
  return (
    <article className={`metric ${danger ? 'danger' : ''}`}>
      <div className="metric-icon"><Icon size={20} /></div>
      <span>{label}</span>
      <strong>{value}</strong>
      <small>{sub}</small>
    </article>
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
    <div className="ai-box">
      <span><Bot size={17} /> {title}</span>
      {children || <p>{text}</p>}
      <small><ShieldCheck size={14} /> {manualConfirmText}</small>
    </div>
  );
}

export function Status({ label, value }) {
  return (
    <div className="status">
      <span>{label}<b>{value}%</b></span>
      <div className="bar"><i style={{ width: `${value}%` }} /></div>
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
  return <b className={`risk ${risk}`}>{risk}</b>;
}

export function StatusBadge({ value }) {
  return <b className={`status-badge ${value}`}>{value}</b>;
}

export function ManualNotice({ text = manualConfirmText }) {
  return (
    <div className="manual-notice">
      <ShieldCheck size={16} />
      <span>{text}</span>
    </div>
  );
}

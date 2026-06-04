import React from 'react';
import { CheckCircle2, Sparkles } from 'lucide-react';

export function DemoRoutePanel({ steps, activeStep, onSelect }) {
  return (
    <section className="demo-route-panel">
      <div className="demo-route-copy">
        <span><Sparkles size={17} /> 评委快速理解闭环</span>
        <strong>3 分钟从风险发现走到转正观察</strong>
        <p>点击任一步会自动切换角色视图，围绕同一名红/橙风险实习生串起 HR、导师、实习生和招聘的协同价值。</p>
      </div>
      <div className="demo-steps">
        {steps.map((step) => (
          <button
            className={activeStep === step.id ? 'selected' : ''}
            key={step.id}
            onClick={() => onSelect(step)}
          >
            <CheckCircle2 size={18} />
            <span>{step.step}</span>
            <strong>{step.title}</strong>
            <small>{step.desc}</small>
          </button>
        ))}
      </div>
    </section>
  );
}

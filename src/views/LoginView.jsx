import React, { useMemo, useState } from 'react';
import { Card, CardContent } from '@heroui/react';
import { GitBranch, LockKeyhole, ShieldCheck, Sparkles, UserCheck } from 'lucide-react';
import { getGithubLoginURL } from '../api/client';
import { HeroButton } from '../components/common';

const demoRoles = [
  { role: 'hr', label: 'HR 体验', desc: '查看全局风险、干预建议和跟进状态' },
  { role: 'mentor', label: '导师体验', desc: '查看带教对象、生成并确认结构化反馈' },
  { role: 'intern', label: '实习生体验', desc: '查看自己的 30/60/90 路径并提交周报' },
  { role: 'recruiter', label: '招聘体验', desc: '查看适岗度、过程证据和人才池标签' },
  { role: 'admin', label: '管理员演示', desc: '可切换角色并重置演示数据' },
];

export function LoginView({ onPasswordLogin, onDemoLogin, statusText, githubMessage }) {
  const [email, setEmail] = useState('hr@example.com');
  const [password, setPassword] = useState('demo123');
  const [submitting, setSubmitting] = useState(false);
  const githubURL = useMemo(() => getGithubLoginURL(), []);

  async function submit(event) {
    event.preventDefault();
    setSubmitting(true);
    try {
      await onPasswordLogin({ email, password });
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="login-shell">
      <section className="login-hero">
        <div className="brand">
          <div className="brand-mark"><Sparkles size={22} /></div>
          <div>
            <strong>实习能量站</strong>
            <span>企业级 AI-HR 成长导航 Demo</span>
          </div>
        </div>
        <h1>先确认身份，再进入对应角色工作台</h1>
        <p>系统根据登录身份自动切换数据访问范围：实习生看自己，导师看带教对象，HR 看全局风险，招聘看适岗分析，管理员负责演示和配置。</p>
        <div className="auth-points">
          <span><ShieldCheck size={16} /> HttpOnly Cookie 登录态</span>
          <span><UserCheck size={16} /> RBAC 角色鉴权</span>
          <span><LockKeyhole size={16} /> 过程审计与数据隔离</span>
        </div>
      </section>

      <Card className="login-panel heroui-surface">
        <CardContent>
        <div className="panel-header compact">
          <div><LockKeyhole size={19} /><h2>密码登录</h2></div>
          <p>Demo 账号默认密码：demo123</p>
        </div>
        <form className="login-form" onSubmit={submit}>
          <label>
            <span>邮箱</span>
            <input value={email} onChange={(event) => setEmail(event.target.value)} />
          </label>
          <label>
            <span>密码</span>
            <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} />
          </label>
          <HeroButton className="primary-action" type="submit" disabled={submitting}>
            {submitting ? '登录中...' : '进入系统'}
          </HeroButton>
        </form>

        <a className="github-login" href={githubURL}>
          <GitBranch size={18} />
          使用 GitHub 登录
        </a>

        {githubMessage && <div className="auth-message">{githubMessage}</div>}
        {statusText && <div className="auth-message">{statusText}</div>}

        <div className="demo-login-grid">
          {demoRoles.map((item) => (
            <HeroButton key={item.role} onClick={() => onDemoLogin(item.role)}>
              <b>{item.label}</b>
              <span>{item.desc}</span>
            </HeroButton>
          ))}
        </div>
        </CardContent>
      </Card>
    </main>
  );
}

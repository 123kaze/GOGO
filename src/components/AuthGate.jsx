import React from 'react';
import { Loader2, ShieldCheck } from 'lucide-react';

export function AuthGate({ status, children, loginView }) {
  if (status === 'checking') {
    return (
      <div className="auth-loading">
        <div className="brand-mark"><ShieldCheck size={24} /></div>
        <h1>正在校验企业登录态</h1>
        <p><Loader2 size={16} /> 连接后端认证服务中...</p>
      </div>
    );
  }

  if (status === 'unauthenticated') {
    return loginView;
  }

  return children;
}

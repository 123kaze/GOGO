import React from 'react';
import { FileText, X } from 'lucide-react';
import { HeroButton } from './common';

const typeLabels = {
  document: '文档',
  code: '代码 / PR',
  analysis: '分析报告',
  customer: '客户纪要',
  review: '复盘',
  other: '其他',
};

const statusLabels = {
  submitted: '已提交',
  reviewed: '已评价',
  needs_revision: '需返工',
};

export function ArtifactDocumentModal({ artifact, intern, onClose }) {
  if (!artifact) return null;
  const sections = buildDocumentSections(artifact, intern);
  const rubric = buildArtifactRubric(artifact);

  return (
    <div className="artifact-modal-backdrop" role="presentation" onClick={onClose}>
      <section className="artifact-modal" role="dialog" aria-modal="true" aria-label="交付物文档" onClick={(event) => event.stopPropagation()}>
        <header className="artifact-modal-header">
          <div>
            <span><FileText size={17} /> 交付物文档</span>
            <h2>{artifact.title}</h2>
            <p>{intern?.name} · {typeLabels[artifact.type] || artifact.type || '交付物'} · {statusLabels[artifact.status] || artifact.status || '已提交'}</p>
          </div>
          <HeroButton className="secondary-action icon-only" onClick={onClose} aria-label="关闭交付物文档">
            <X size={18} />
          </HeroButton>
        </header>

        <div className="artifact-document-body">
          <table className="artifact-document-table">
            <tbody>
              {sections.map((item) => (
                <tr key={item.label}>
                  <th>{item.label}</th>
                  <td>{item.value}</td>
                </tr>
              ))}
            </tbody>
          </table>

          <div className="artifact-doc-section">
            <b>交付物正文</b>
            <p>{artifact.description || '暂无正文描述。'}</p>
          </div>

          <div className="artifact-doc-section">
            <b>自我复盘</b>
            <p>{artifact.selfReflection || '暂无自我复盘。'}</p>
          </div>

          <div className="artifact-doc-section">
            <b>导师评价检查表</b>
            <div className="table-scroll">
              <table className="artifact-rubric-table">
                <thead>
                  <tr>
                    <th>检查项</th>
                    <th>建议评分</th>
                    <th>证据</th>
                    <th>评价口径</th>
                  </tr>
                </thead>
                <tbody>
                  {rubric.map((row) => (
                    <tr key={row.dimension}>
                      <td>{row.dimension}</td>
                      <td>{row.score}/5</td>
                      <td>{row.evidence}</td>
                      <td>{row.standard}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="artifact-doc-note">
            该文档为 Demo 内置交付物表格，不依赖外部链接。导师可基于此评价交付质量，最终评分仍需人工确认。
          </div>
        </div>
      </section>
    </div>
  );
}

function buildDocumentSections(artifact, intern) {
  return [
    ['实习生', intern?.name || `#${artifact.internId}`],
    ['岗位', intern?.position || '-'],
    ['阶段', intern?.stage || '-'],
    ['交付类型', typeLabels[artifact.type] || artifact.type || '其他'],
    ['状态', statusLabels[artifact.status] || artifact.status || '已提交'],
    ['提交时间', formatDate(artifact.submittedAt || artifact.createdAt)],
    ['关联链接', artifact.link || '未提供外部链接，使用内置文档作为交付物载体'],
  ].map(([label, value]) => ({ label, value }));
}

function buildArtifactRubric(artifact) {
  const text = `${artifact.title || ''} ${artifact.description || ''} ${artifact.selfReflection || ''}`;
  const hasBusiness = /指标|业务|客户|用户|转化|需求/.test(text);
  const hasReflection = /复盘|下一步|结果|改进|希望导师/.test(text);
  const hasComplete = text.length > 40;
  return [
    {
      dimension: '交付质量',
      score: hasComplete ? 4 : 3,
      evidence: artifact.title || '交付标题',
      standard: '是否完整回应本周任务目标，是否可被导师复核。',
    },
    {
      dimension: '完整性',
      score: hasComplete ? 4 : 2,
      evidence: hasComplete ? '包含描述和复盘文本' : '正文信息偏少',
      standard: '是否包含目标、过程、结果和下一步。',
    },
    {
      dimension: '业务理解',
      score: hasBusiness ? 4 : 3,
      evidence: hasBusiness ? '文本中出现业务 / 指标 / 客户相关证据' : '业务指标证据不足',
      standard: '是否能把交付连接到岗位业务目标。',
    },
    {
      dimension: '可复用价值',
      score: hasReflection ? 4 : 3,
      evidence: hasReflection ? '包含复盘或改进动作' : '可补充复盘沉淀',
      standard: '是否能沉淀为团队可复用样例或方法。',
    },
  ];
}

function formatDate(value) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return String(value).slice(0, 10);
  return date.toLocaleString('zh-CN', { hour12: false });
}

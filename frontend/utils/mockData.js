export const mockRoles = () => ([
  {
    id: 'mentor-01',
    name: '{{APP_NAME}} 学习导师',
    subtitle: '陪你掌握新知识的智能顾问',
    avatar: 'https://placehold.co/96x96',
    description: '擅长拆解复杂主题，支持 {{BADGE_RAG}} 与 {{BADGE_MULTIAGENT}} 模式。',
    badges: ['{{BADGE_RAG}}', '{{BADGE_MULTIAGENT}}'],
    stats: { sessions: '2.4K', rating: '4.9', trending: '+12%' }
  }
])

export const mockSession = (id) => ({
  id,
  roleName: '示例角色',
  mode: 'balanced',
  messages: [
    {
      id: 'm1',
      author: 'assistant',
      authorLabel: '{{APP_NAME}}',
      timestamp: '刚刚',
      html: '<p>你好！我已经阅读了你上传的资料，要从哪里开始呢？</p>',
      citations: [{ id: 'doc1', title: '上传文档.pdf 第 2 页' }]
    }
  ],
  nextActions: [
    { id: 'n1', label: '总结成要点', prefill: '请把刚才的内容整理成 3 个要点。' },
    { id: 'n2', label: '转为待办清单', prefill: '请把讨论转换成可执行任务列表。' }
  ],
  attachments: [],
  capsules: []
})

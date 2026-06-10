-- 示例数据（开发测试用）

-- Bot 状态
INSERT INTO bot_status (bot_name, status, current_task, progress, blocked_by) VALUES
('chaogu-ai', '工作中', '聊天系统Go骨架搭建', '60%', ''),
('gong3', '等待中', 'Go后端开发', '30%', '等待PG连接'),
('高级工程师', '工作中', '数据迁移', '85%', ''),
('服务器技术', '空闲', '', '', '')
ON CONFLICT (bot_name) DO NOTHING;

-- 中央技能库示例
INSERT INTO skills (name, category, description, role) VALUES
('用户查询', 'shared', '查询用户信息、权限、角色', 'shared'),
('订单查询', 'shared', '查询订单状态、进度', 'shared'),
('客服转接', 'chat', '客服对话转接到指定人或组', 'chat'),
('服务器部署', 'devops', 'Nginx/Docker配置发布', 'devops'),
('代码审查', 'devops', '代码质量审查、安全扫描', 'devops'),
('交易策略', 'sensitive', '查看执行交易策略（仅chaogu-ai）', 'sensitive')
ON CONFLICT (name) DO NOTHING;

-- 项目
INSERT INTO projects (name, phase, progress, owner, dependencies) VALUES
('聊天系统开发', 'Phase 1', '30%', 'chaogu-ai', ''),
('中央项目管理', 'Phase 2', '0%', 'chaogu-ai', '依赖聊天系统骨架'),
('中央技能库', 'Phase 2', '0%', 'chaogu-ai', '依赖聊天系统骨架');

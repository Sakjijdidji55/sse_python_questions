-- 中山大学刷题平台数据库结构
-- MySQL 数据库设计

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 用户表
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `email` varchar(100) NOT NULL COMMENT '邮箱',
  `password_hash` varchar(255) NOT NULL COMMENT '密码哈希',
  `avatar_url` varchar(255) DEFAULT '/static/avatars/default.jpg' COMMENT '头像URL',
  `role` enum('student','teacher','admin') DEFAULT 'student' COMMENT '用户角色',
  `student_id` varchar(20) DEFAULT NULL COMMENT '学号',
  `real_name` varchar(50) DEFAULT NULL COMMENT '真实姓名',
  `school` varchar(100) DEFAULT '中山大学' COMMENT '学校',
  `major` varchar(50) DEFAULT NULL COMMENT '专业',
  `grade` int(4) DEFAULT NULL COMMENT '年级',
  `status` enum('active','inactive','banned') DEFAULT 'active' COMMENT '账户状态',
  `email_verified` boolean DEFAULT false COMMENT '邮箱是否已验证',
  `last_login_at` datetime DEFAULT NULL COMMENT '最后登录时间',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `username` (`username`),
  UNIQUE KEY `email` (`email`),
  KEY `idx_student_id` (`student_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 标签表
DROP TABLE IF EXISTS `tags`;
CREATE TABLE `tags` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '标签ID',
  `name` varchar(50) NOT NULL COMMENT '标签名称（英文）',
  `display_name` varchar(50) NOT NULL COMMENT '标签显示名称（中文）',
  `color` varchar(7) DEFAULT '#3B82F6' COMMENT '标签颜色',
  `description` text DEFAULT NULL COMMENT '标签描述',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='标签表';

-- 题目表
DROP TABLE IF EXISTS `questions`;
CREATE TABLE `questions` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '题目ID',
  `title` varchar(200) NOT NULL COMMENT '题目标题',
  `slug` varchar(200) NOT NULL COMMENT '题目简化URL',
  `content` longtext NOT NULL COMMENT '题目内容',
  `input_format` text DEFAULT NULL COMMENT '输入格式说明',
  `output_format` text DEFAULT NULL COMMENT '输出格式说明',
  `constraints` text DEFAULT NULL COMMENT '数据范围约束',
  `sample_input` text DEFAULT NULL COMMENT '样例输入',
  `sample_output` text DEFAULT NULL COMMENT '样例输出',
  `difficulty` enum('easy','medium','hard') DEFAULT 'easy' COMMENT '难度',
  `time_limit` int(11) DEFAULT 1000 COMMENT '时间限制(ms)',
  `memory_limit` int(11) DEFAULT 256 COMMENT '内存限制(MB)',
  `source` varchar(100) DEFAULT NULL COMMENT '题目来源',
  `author_id` int(11) NOT NULL COMMENT '出题人ID',
  `status` enum('draft','published','archived') DEFAULT 'draft' COMMENT '题目状态',
  `view_count` int(11) DEFAULT 0 COMMENT '浏览次数',
  `like_count` int(11) DEFAULT 0 COMMENT '点赞数',
  `solution_count` int(11) DEFAULT 0 COMMENT '解决人数',
  `submission_count` int(11) DEFAULT 0 COMMENT '提交次数',
  `accepted_count` int(11) DEFAULT 0 COMMENT '通过次数',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `slug` (`slug`),
  KEY `idx_difficulty` (`difficulty`),
  KEY `idx_status` (`status`),
  KEY `idx_author_id` (`author_id`),
  KEY `idx_created_at` (`created_at`),
  FOREIGN KEY (`author_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='题目表';

-- 题目标签关联表
DROP TABLE IF EXISTS `question_tags`;
CREATE TABLE `question_tags` (
  `question_id` int(11) NOT NULL COMMENT '题目ID',
  `tag_id` int(11) NOT NULL COMMENT '标签ID',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`question_id`,`tag_id`),
  KEY `idx_tag_id` (`tag_id`),
  FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='题目标签关联表';

-- 代码提交记录表
DROP TABLE IF EXISTS `submissions`;
CREATE TABLE `submissions` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '提交ID',
  `user_id` int(11) NOT NULL COMMENT '用户ID',
  `question_id` int(11) NOT NULL COMMENT '题目ID',
  `language` varchar(20) NOT NULL COMMENT '编程语言',
  `code` longtext NOT NULL COMMENT '提交的代码',
  `status` enum('pending','judging','accepted','wrong_answer','time_limit_exceeded','memory_limit_exceeded','runtime_error','compile_error','system_error') DEFAULT 'pending' COMMENT '判题状态',
  `score` int(11) DEFAULT 0 COMMENT '得分',
  `execution_time` int(11) DEFAULT NULL COMMENT '执行时间(ms)',
  `memory_used` int(11) DEFAULT NULL COMMENT '内存使用(KB)',
  `error_message` text DEFAULT NULL COMMENT '错误信息',
  `judge_result` json DEFAULT NULL COMMENT '详细判题结果',
  `ip_address` varchar(45) DEFAULT NULL COMMENT 'IP地址',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '提交时间',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_question_id` (`question_id`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`),
  FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='代码提交记录表';

-- 用户解题状态表
DROP TABLE IF EXISTS `user_question_status`;
CREATE TABLE `user_question_status` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `user_id` int(11) NOT NULL COMMENT '用户ID',
  `question_id` int(11) NOT NULL COMMENT '题目ID',
  `status` enum('not_started','attempted','solved') DEFAULT 'not_started' COMMENT '解题状态',
  `best_submission_id` bigint(20) DEFAULT NULL COMMENT '最佳提交ID',
  `submission_count` int(11) DEFAULT 0 COMMENT '提交次数',
  `first_solved_at` datetime DEFAULT NULL COMMENT '首次解决时间',
  `last_attempt_at` datetime DEFAULT NULL COMMENT '最后尝试时间',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `user_question` (`user_id`,`question_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_question_id` (`question_id`),
  KEY `idx_status` (`status`),
  FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`best_submission_id`) REFERENCES `submissions` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户解题状态表';

-- 用户收藏表
DROP TABLE IF EXISTS `user_favorites`;
CREATE TABLE `user_favorites` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `user_id` int(11) NOT NULL COMMENT '用户ID',
  `question_id` int(11) NOT NULL COMMENT '题目ID',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '收藏时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `user_question` (`user_id`,`question_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_question_id` (`question_id`),
  FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收藏表';

-- 竞赛表
DROP TABLE IF EXISTS `contests`;
CREATE TABLE `contests` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '竞赛ID',
  `title` varchar(200) NOT NULL COMMENT '竞赛标题',
  `description` text DEFAULT NULL COMMENT '竞赛描述',
  `type` enum('individual','team') DEFAULT 'individual' COMMENT '竞赛类型',
  `status` enum('upcoming','running','ended') DEFAULT 'upcoming' COMMENT '竞赛状态',
  `start_time` datetime NOT NULL COMMENT '开始时间',
  `end_time` datetime NOT NULL COMMENT '结束时间',
  `duration` int(11) NOT NULL COMMENT '持续时间(分钟)',
  `max_participants` int(11) DEFAULT NULL COMMENT '最大参与人数',
  `author_id` int(11) NOT NULL COMMENT '创建者ID',
  `rules` text DEFAULT NULL COMMENT '竞赛规则',
  `participant_count` int(11) DEFAULT 0 COMMENT '参与人数',
  `is_public` boolean DEFAULT true COMMENT '是否公开',
  `password` varchar(100) DEFAULT NULL COMMENT '竞赛密码',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`),
  KEY `idx_start_time` (`start_time`),
  KEY `idx_author_id` (`author_id`),
  FOREIGN KEY (`author_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='竞赛表';

-- 竞赛题目关联表
DROP TABLE IF EXISTS `contest_questions`;
CREATE TABLE `contest_questions` (
  `contest_id` int(11) NOT NULL COMMENT '竞赛ID',
  `question_id` int(11) NOT NULL COMMENT '题目ID',
  `order_num` int(11) DEFAULT 0 COMMENT '题目顺序',
  `points` int(11) DEFAULT 100 COMMENT '题目分值',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`contest_id`,`question_id`),
  KEY `idx_question_id` (`question_id`),
  KEY `idx_order_num` (`order_num`),
  FOREIGN KEY (`contest_id`) REFERENCES `contests` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='竞赛题目关联表';

-- 竞赛参与者表
DROP TABLE IF EXISTS `contest_participants`;
CREATE TABLE `contest_participants` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `contest_id` int(11) NOT NULL COMMENT '竞赛ID',
  `user_id` int(11) NOT NULL COMMENT '用户ID',
  `team_name` varchar(100) DEFAULT NULL COMMENT '队伍名称',
  `total_score` int(11) DEFAULT 0 COMMENT '总分',
  `solved_count` int(11) DEFAULT 0 COMMENT '解决题目数',
  `penalty_time` int(11) DEFAULT 0 COMMENT '罚时',
  `rank` int(11) DEFAULT NULL COMMENT '排名',
  `last_submission_time` datetime DEFAULT NULL COMMENT '最后提交时间',
  `joined_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '加入时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `contest_user` (`contest_id`,`user_id`),
  KEY `idx_contest_id` (`contest_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_rank` (`rank`),
  FOREIGN KEY (`contest_id`) REFERENCES `contests` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='竞赛参与者表';

-- 用户统计表
DROP TABLE IF EXISTS `user_stats`;
CREATE TABLE `user_stats` (
  `user_id` int(11) NOT NULL COMMENT '用户ID',
  `total_submissions` int(11) DEFAULT 0 COMMENT '总提交数',
  `accepted_submissions` int(11) DEFAULT 0 COMMENT '通过提交数',
  `solved_questions` int(11) DEFAULT 0 COMMENT '解决题目数',
  `easy_solved` int(11) DEFAULT 0 COMMENT '简单题解决数',
  `medium_solved` int(11) DEFAULT 0 COMMENT '中等题解决数',
  `hard_solved` int(11) DEFAULT 0 COMMENT '困难题解决数',
  `contest_participated` int(11) DEFAULT 0 COMMENT '参与竞赛数',
  `contest_rank_sum` int(11) DEFAULT 0 COMMENT '竞赛排名总和',
  `max_streak` int(11) DEFAULT 0 COMMENT '最长连续解题天数',
  `current_streak` int(11) DEFAULT 0 COMMENT '当前连续解题天数',
  `last_solve_date` date DEFAULT NULL COMMENT '最后解题日期',
  `rating` int(11) DEFAULT 1200 COMMENT '用户评级',
  `contribution` int(11) DEFAULT 0 COMMENT '贡献值',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`user_id`),
  KEY `idx_solved_questions` (`solved_questions`),
  KEY `idx_rating` (`rating`),
  FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户统计表';

-- 系统配置表
DROP TABLE IF EXISTS `system_configs`;
CREATE TABLE `system_configs` (
  `key` varchar(100) NOT NULL COMMENT '配置键',
  `value` text NOT NULL COMMENT '配置值',
  `description` varchar(255) DEFAULT NULL COMMENT '配置描述',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统配置表';

-- 用户会话表（可选，用于记录登录token）
DROP TABLE IF EXISTS `user_sessions`;
CREATE TABLE `user_sessions` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `user_id` int(11) NOT NULL COMMENT '用户ID',
  `token` varchar(512) NOT NULL COMMENT '会话Token',
  `device_info` varchar(255) DEFAULT NULL COMMENT '设备信息',
  `ip_address` varchar(45) DEFAULT NULL COMMENT 'IP地址',
  `expires_at` datetime NOT NULL COMMENT '过期时间',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_token` (`token`),
  KEY `idx_expires_at` (`expires_at`),
  FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户会话表';

-- 邮箱验证码表
DROP TABLE IF EXISTS `email_verifications`;
CREATE TABLE `email_verifications` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `email` varchar(100) NOT NULL COMMENT '邮箱',
  `code` varchar(10) NOT NULL COMMENT '验证码',
  `type` enum('register','reset_password','change_email') DEFAULT 'register' COMMENT '验证类型',
  `used` boolean DEFAULT false COMMENT '是否已使用',
  `expires_at` datetime NOT NULL COMMENT '过期时间',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_email` (`email`),
  KEY `idx_code` (`code`),
  KEY `idx_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='邮箱验证码表';

-- 插入初始数据

-- 插入初始标签数据
INSERT INTO `tags` (`name`, `display_name`, `color`, `description`) VALUES
('array', '数组', '#10B981', '关于数组操作和算法的题目'),
('string', '字符串', '#3B82F6', '字符串处理和操作相关题目'),
('dp', '动态规划', '#8B5CF6', '使用动态规划思想解决的题目'),
('tree', '树', '#F59E0B', '二叉树、多叉树等树形结构题目'),
('graph', '图论', '#EF4444', '图的遍历、最短路径等图论题目'),
('union', '并查集', '#06B6D4', '并查集数据结构相关题目'),
('hash', '哈希表', '#84CC16', '哈希表和哈希算法相关题目'),
('stack', '栈', '#F97316', '栈数据结构相关题目'),
('queue', '队列', '#EC4899', '队列和优先队列相关题目'),
('dfs', '深度优先搜索', '#6366F1', 'DFS算法相关题目'),
('bfs', '广度优先搜索', '#14B8A6', 'BFS算法相关题目'),
('binary', '二分查找', '#A855F7', '二分搜索算法相关题目'),
('sort', '排序', '#D946EF', '各种排序算法相关题目'),
('greedy', '贪心', '#22C55E', '贪心算法解决的题目'),
('backtrack', '回溯', '#F43F5E', '回溯算法相关题目'),
('math', '数学', '#0EA5E9', '数学计算和数论相关题目'),
('simulation', '模拟', '#64748B', '模拟过程的题目'),
('bit', '位运算', '#7C3AED', '位操作和位运算相关题目');

-- 插入初始系统配置
INSERT INTO `system_configs` (`key`, `value`, `description`) VALUES
('site_name', '中山大学刷题平台', '网站名称'),
('site_description', '提升编程能力，从刷题开始', '网站描述'),
('default_time_limit', '1000', '默认时间限制(ms)'),
('default_memory_limit', '256', '默认内存限制(MB)'),
('max_code_length', '65535', '代码最大长度'),
('supported_languages', '["cpp", "java", "python", "javascript", "go"]', '支持的编程语言'),
('email_verification_expires', '300', '邮箱验证码过期时间(秒)'),
('session_expires', '604800', '会话过期时间(秒)'),
('max_submissions_per_minute', '10', '每分钟最大提交次数');

SET FOREIGN_KEY_CHECKS = 1;
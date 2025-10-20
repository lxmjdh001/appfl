# UV/PV统计系统说明

## 系统架构

### 混合存储方案
- **Redis（实时统计）**：使用HyperLogLog记录UV，普通计数器记录PV，保证高并发性能
- **MySQL（持久化存储）**：定期同步Redis数据，用于历史数据分析和报表生成

## 数据流程

### 1. 实时统计（Redis）
```
用户访问短链接 → RedirectByShortCode → trackUniqueVisitor
↓
记录到Redis：
- 服务级别：kakao:uv:{shortCode}:{date}, kakao:pv:{shortCode}:{date}
- 链接级别：kakao:link:uv:{shortCode}:{domainHash}:{date}, kakao:link:pv:{shortCode}:{domainHash}:{date}
```

### 2. 数据同步（按需加载）
```
客户点击"访问统计" → 前端显示加载动画 → SyncSingleServiceStats
↓
同步最近N天数据到MySQL(包括今天)
↓
kakao_stats表：
- service_id: 服务ID
- short_code: 短链接码
- target_url: 目标URL（服务级别为空，链接级别为具体URL）
- date: 统计日期
- uv: 独立访客数
- pv: 页面访问数
↓
返回完整统计数据展示
```

## API接口

### 1. 实时统计
- `GET /api/v1/kakao/:id/stats?days=N` - 获取最近N天的实时统计数据（从Redis读取）

### 2. 历史统计(按需加载)
- `GET /api/v1/kakao/:id/historical-stats?days=N` - 获取最近N天的统计数据（实时同步Redis到MySQL后返回）
- 支持查询1天(今日)或7天数据

### 3. 数据管理
- `POST /api/v1/kakao/:id/reset-stats` - 重置统计数据（清空Redis中的UV/PV数据）
- `POST /api/v1/kakao/sync-stats` - 手动全量同步统计数据到数据库(不推荐使用)

## 数据统计功能

### 1. 实时监控
- 每日UV/PV实时更新
- 支持高并发访问（5000 QPS）
- 内存占用极小（HyperLogLog）

### 2. 历史分析
- 按日期范围查询历史数据
- 支持服务级别和链接级别统计
- 数据持久化存储，支持复杂查询

### 3. 报表生成
- 可以基于MySQL数据进行多维度分析
- 支持数据导出和备份
- 便于生成统计报表

## 使用场景

### 1. 实时显示
- 前端列表页面显示"每日UV"
- 分流数据弹窗显示各链接的UV/PV

### 2. 数据分析
- 历史趋势分析
- 转化率计算
- 用户行为分析

### 3. 报表生成
- 月度/季度统计报告
- 各渠道效果对比
- 数据导出功能

## 优势

1. **高性能**：Redis HyperLogLog保证高并发下的UV统计准确性
2. **可扩展**：MySQL存储支持复杂查询和数据分析
3. **数据安全**：定时同步确保数据不丢失
4. **灵活查询**：支持实时和历史数据查询
5. **易于维护**：自动同步，无需手动干预

## 注意事项

1. **数据同步策略**：采用按需加载,客户点击"访问统计"时实时同步(避免无效同步)
2. **Redis数据TTL**：UV/PV数据在Redis中保留7天
3. **查询范围**：访问统计页面只支持查看今日或最近7天数据
4. **加载体验**：前端有加载动画,避免卡顿感
5. **性能优化**：只同步客户查看的服务数据,不会批量同步所有服务
6. **重置数据**：点击"重置数据"按钮会同时清除列表页面UV和分流数据UV/PV
7. **统计维度**：分流数据显示的是当日UV/PV,访问统计页面可查看今日或7天数据

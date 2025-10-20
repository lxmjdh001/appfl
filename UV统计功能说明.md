# 📊 UV/PV统计功能说明

## 🎯 功能概述

**UV（Unique Visitor）**：独立访客数，同一IP多次访问只计算1次  
**PV（Page View）**：页面浏览量，每次访问都计数

## 🏗️ 技术架构

### 统计位置：短链跳转环节（RedirectByShortCode）

```go
func RedirectByShortCode(c *gin.Context) {
    // 1. 获取服务配置
    // 2. 选择目标域名
    // 3. 📊 记录UV/PV统计  ← 在这里统计！
    // 4. 302重定向
}
```

### Redis存储方案

#### 1️⃣ UV统计（HyperLogLog）

```
Redis Key: kakao:uv:{shortCode}:{date}
数据结构: HyperLogLog（概率统计）
示例: kakao:uv:xqdn5B:2025-10-19
TTL: 30天

优势:
  ✅ 内存占用极小（12KB可统计百万级UV）
  ✅ 自动去重（同一IP多次访问只算1次）
  ✅ 高性能（时间复杂度O(1)）
  ✅ 误差率仅0.81%（可接受）
```

#### 2️⃣ PV统计（计数器）

```
Redis Key: kakao:pv:{shortCode}:{date}
数据结构: String（整数计数器）
示例: kakao:pv:xqdn5B:2025-10-19
TTL: 30天

优势:
  ✅ 精确计数（无误差）
  ✅ 极快速度（INCR操作 < 1ms）
  ✅ 内存占用极小（每天仅几字节）
```

## 📊 数据示例

### Redis数据结构

```bash
# UV统计（HyperLogLog）
redis-cli PFCOUNT kakao:uv:xqdn5B:2025-10-19
# 输出: 1250  (独立访客数)

# PV统计（计数器）
redis-cli GET kakao:pv:xqdn5B:2025-10-19
# 输出: 5000  (总访问量)

# 查看所有统计
redis-cli keys "kakao:uv:*"
redis-cli keys "kakao:pv:*"
```

### API响应示例

```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "serviceId": 9,
    "serviceName": "客服分流1",
    "shortCode": "xqdn5B",
    "totalUV": 2500,
    "totalPV": 10000,
    "days": 7,
    "stats": [
      {
        "date": "2025-10-19",
        "uv": 1250,
        "pv": 5000
      },
      {
        "date": "2025-10-18",
        "uv": 1250,
        "pv": 5000
      }
    ]
  }
}
```

## 🚀 高并发性能分析

### HyperLogLog vs 传统Set去重

| 方案 | 内存占用 | 时间复杂度 | 精确度 | 5000 QPS性能 |
|------|----------|------------|--------|--------------|
| **Redis Set** | 100万IP×50字节=50MB | O(1) | 100% | ✅ 可支撑 |
| **HyperLogLog** | 12KB | O(1) | 99.19% | ✅ 可支撑（更优） |
| **数据库** | 视硬盘 | O(n) | 100% | ❌ 无法支撑 |

### 性能测试

#### 场景：5000 QPS访问量

```
UV统计（HyperLogLog）:
  PFADD操作: 0.1ms × 5000 = 500ms/s ✅

PV统计（计数器）:
  INCR操作: 0.05ms × 5000 = 250ms/s ✅

总耗时: 750ms/s ✅ 轻松支撑！
```

## 📈 容量规划

### 内存占用估算

```
单个服务30天统计数据:
├─ UV数据: 30天 × 12KB = 360KB
└─ PV数据: 30天 × 10字节 = 300字节

10个服务 × 360KB = 3.6MB
100个服务 × 360KB = 36MB

结论: 即使100个服务，30天数据也只占用36MB！
```

### 数据保留策略

```yaml
保留时长: 30天
清理机制: Redis自动过期（TTL）
历史数据: 可导出到MySQL长期存储
```

## 🔧 API接口

### 查询统计数据

```bash
# 基本查询（默认7天）
GET /api/v1/kakao/{id}/stats

# 指定天数（1-30天）
GET /api/v1/kakao/{id}/stats?days=30

# 响应示例
{
  "code": 200,
  "data": {
    "serviceId": 9,
    "serviceName": "客服分流1",
    "shortCode": "xqdn5B",
    "totalUV": 2500,
    "totalPV": 10000,
    "days": 7,
    "stats": [
      {"date": "2025-10-19", "uv": 1250, "pv": 5000},
      {"date": "2025-10-18", "uv": 1250, "pv": 5000}
    ]
  }
}
```

## 🧪 测试方法

### 本地测试（同一IP）

```bash
# 1. 清空数据
redis-cli flushdb

# 2. 访问10次
for i in {1..10}; do
  curl -s http://localhost:9000/s/xqdn5B > /dev/null
done

# 3. 查看统计
curl -s "http://localhost:9000/api/v1/kakao/9/stats?days=1" | python3 -m json.tool

# 预期结果: UV=1, PV=10
```

### 手机测试（多IP）

```
📱 手机访问地址:
http://192.168.1.12:8000/s/xqdn5B

测试步骤:
1. 电脑访问5次
2. 手机访问5次
3. 查看统计: UV=2, PV=10

说明:
  - 电脑和手机是不同IP
  - UV会统计为2个独立访客
  - PV会统计为10次总访问
```

## 🎯 实际使用场景

### 场景1：广告投放效果分析

```yaml
广告活动:
  - 投放平台: TikTok
  - 投放时间: 2025-10-19
  - 短链: http://your-domain.com/s/xqdn5B

统计结果:
  - UV: 50,000（独立用户）
  - PV: 55,000（总点击）
  - 重复率: 10%（5000次重复访问）
```

### 场景2：客服工作量统计

```yaml
服务配置:
  - 客服数量: 4个
  - 访问规则: order（顺序轮询）
  - IP锁定: true

统计分析:
  总UV: 10,000
  总PV: 12,000
  平均每客服: 2,500 UV
  重复访问率: 20%
```

## 💡 HyperLogLog原理

### 什么是HyperLogLog？

```
HyperLogLog是一种概率性数据结构，专门用于统计基数（去重计数）

优势:
  ✅ 内存占用固定（12KB）
  ✅ 统计百万级数据无压力
  ✅ 误差率可控（0.81%）
  ✅ 速度极快（O(1)）

Redis命令:
  PFADD key element    # 添加元素
  PFCOUNT key          # 获取基数
  PFMERGE dest src1... # 合并多个HLL
```

### 实际使用

```bash
# 添加IP到UV统计
redis-cli PFADD kakao:uv:xqdn5B:2025-10-19 "192.168.1.100"
redis-cli PFADD kakao:uv:xqdn5B:2025-10-19 "192.168.1.101"
redis-cli PFADD kakao:uv:xqdn5B:2025-10-19 "192.168.1.100"  # 重复IP

# 获取UV（自动去重）
redis-cli PFCOUNT kakao:uv:xqdn5B:2025-10-19
# 输出: 2  (去重后只有2个独立IP)
```

## 📊 监控建议

### 关键指标

```yaml
每日UV趋势:
  - 监控UV增长率
  - 识别流量异常
  - 优化投放策略

UV/PV比率:
  - 正常范围: 1:1.1 ~ 1:1.5
  - 比率过高: 可能存在刷量行为
  - 比率过低: 用户粘性好

每客服UV分布:
  - 检查负载均衡是否正常
  - 识别高/低流量客服
```

## ✅ 功能特点总结

1. ✅ **高性能**: HyperLogLog + 计数器，支持5000+ QPS
2. ✅ **低内存**: 12KB统计百万UV，极致优化
3. ✅ **按天统计**: 便于查看每日数据趋势
4. ✅ **自动过期**: 30天自动清理，无需维护
5. ✅ **实时统计**: 访问即记录，无延迟
6. ✅ **精确PV**: 计数器统计，100%准确
7. ✅ **近似UV**: HyperLogLog统计，99.19%准确

---

**总结**: 使用Redis HyperLogLog实现的UV统计方案，完美平衡了性能、内存和精确度，非常适合高并发广告投放场景！🚀

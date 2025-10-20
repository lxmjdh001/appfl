#!/bin/bash

# 🔒 IP锁定功能测试脚本
# 测试目标：验证IP锁定功能是否正常工作

echo "🔒 IP锁定功能测试"
echo "=========================================="

SHORT_CODE="xqdn5B"
BASE_URL="http://localhost:9000"

# 清空Redis缓存
echo "📝 清空Redis缓存..."
redis-cli flushdb > /dev/null
echo "✅ 缓存已清空"
echo ""

# 测试1：未开启IP锁定（随机模式）
echo "📊 测试1：未开启IP锁定（随机模式）"
echo "访问规则：random，IP锁定：false"
echo "预期：每次访问可能跳转到不同的域名"
echo ""

for i in {1..5}; do
    LOCATION=$(curl -s "${BASE_URL}/s/${SHORT_CODE}" -v 2>&1 | grep "< Location:" | awk '{print $3}')
    echo "第${i}次访问: ${LOCATION}"
    sleep 0.2
done

echo ""
echo "----------------------------------------"
echo ""

# 测试2：开启IP锁定（需要手动在后台修改配置）
echo "📊 测试2：开启IP锁定"
echo "⚠️  请在后台将 lockIP 设置为 true"
echo ""
echo "操作步骤："
echo "1. 访问 http://localhost:8000"
echo "2. 进入「海外分流」>「Kakao管理」"
echo "3. 编辑服务，勾选「锁定IP」"
echo "4. 保存后，运行以下命令测试："
echo ""
echo "   redis-cli flushdb"
echo "   for i in {1..5}; do"
echo "     curl -s http://localhost:9000/s/${SHORT_CODE} -v 2>&1 | grep Location"
echo "     sleep 0.2"
echo "   done"
echo ""
echo "预期结果：5次访问都跳转到相同的域名"
echo ""

# 检查Redis中的IP锁定记录
echo "📈 查看Redis缓存数据："
echo ""
echo "IP锁定记录："
redis-cli keys "kakao:ip_lock:*" | while read key; do
    if [ ! -z "$key" ]; then
        VALUE=$(redis-cli get "$key")
        echo "  $key => $VALUE"
    fi
done

echo ""
echo "顺序轮询计数器："
redis-cli keys "kakao:order:*" | while read key; do
    if [ ! -z "$key" ]; then
        VALUE=$(redis-cli get "$key")
        echo "  $key => $VALUE"
    fi
done

echo ""
echo "服务配置缓存："
redis-cli keys "kakao:service:*" | while read key; do
    if [ ! -z "$key" ]; then
        echo "  $key (已缓存)"
    fi
done

echo ""
echo "✅ 测试完成！"


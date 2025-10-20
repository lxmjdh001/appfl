#!/bin/bash

# 🚀 高并发性能测试脚本
# 用于测试短链跳转的并发性能

echo "🚀 开始高并发性能测试..."
echo "测试目标：验证5000 QPS的短链跳转性能"
echo "=========================================="

# 测试参数
SHORT_CODE="xqdn5B"
BASE_URL="http://localhost:9000"
CONCURRENT_USERS=100    # 并发用户数
REQUESTS_PER_USER=50    # 每个用户的请求数
TOTAL_REQUESTS=$((CONCURRENT_USERS * REQUESTS_PER_USER))

echo "📊 测试配置："
echo "  - 短链: ${BASE_URL}/s/${SHORT_CODE}"
echo "  - 并发用户: ${CONCURRENT_USERS}"
echo "  - 每用户请求数: ${REQUESTS_PER_USER}"
echo "  - 总请求数: ${TOTAL_REQUESTS}"
echo "  - 预期QPS: ${TOTAL_REQUESTS} (约${TOTAL_REQUESTS} QPS)"
echo ""

# 检查服务是否运行
echo "🔍 检查服务状态..."
if ! curl -s "${BASE_URL}/health" > /dev/null; then
    echo "❌ 后端服务未运行，请先启动服务"
    exit 1
fi

if ! curl -s "${BASE_URL}/s/${SHORT_CODE}" > /dev/null; then
    echo "❌ 短链测试失败，请检查短链是否存在"
    exit 1
fi

echo "✅ 服务运行正常"
echo ""

# 创建测试结果目录
mkdir -p test_results
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
RESULT_FILE="test_results/performance_${TIMESTAMP}.log"

echo "📈 开始性能测试..."
echo "结果将保存到: ${RESULT_FILE}"
echo ""

# 使用wrk进行压力测试
if command -v wrk &> /dev/null; then
    echo "🔥 使用wrk进行压力测试..."
    wrk -t12 -c400 -d30s --timeout 10s "${BASE_URL}/s/${SHORT_CODE}" > "${RESULT_FILE}"
    
    echo "📊 测试结果："
    cat "${RESULT_FILE}"
    echo ""
    
    # 提取关键指标
    RPS=$(grep "Requests/sec:" "${RESULT_FILE}" | awk '{print $2}')
    LATENCY=$(grep "Latency" "${RESULT_FILE}" | awk '{print $2}')
    
    echo "🎯 关键指标："
    echo "  - RPS (每秒请求数): ${RPS}"
    echo "  - 平均延迟: ${LATENCY}"
    echo ""
    
    # 判断是否达到目标
    if (( $(echo "$RPS > 4500" | bc -l) )); then
        echo "✅ 性能测试通过！RPS达到目标"
    else
        echo "⚠️  性能未达到目标，需要进一步优化"
    fi
    
elif command -v ab &> /dev/null; then
    echo "🔥 使用Apache Bench进行压力测试..."
    ab -n ${TOTAL_REQUESTS} -c ${CONCURRENT_USERS} -k "${BASE_URL}/s/${SHORT_CODE}" > "${RESULT_FILE}"
    
    echo "📊 测试结果："
    cat "${RESULT_FILE}"
    
else
    echo "❌ 未找到wrk或ab工具，请安装其中一个："
    echo "  - wrk: brew install wrk"
    echo "  - ab: brew install httpd"
    exit 1
fi

echo ""
echo "🔍 系统资源监控建议："
echo "  1. 监控CPU使用率: top -p \$(pgrep go)"
echo "  2. 监控内存使用: ps aux | grep go"
echo "  3. 监控Redis性能: redis-cli --latency-history"
echo "  4. 监控MySQL连接: SHOW PROCESSLIST;"
echo ""

echo "✅ 性能测试完成！"

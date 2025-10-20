import { ReloadOutlined } from '@ant-design/icons';
import { Button, message, Select, Space, Spin, Table } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import axios from 'axios';
import React, { useEffect, useState } from 'react';

const { Option } = Select;

interface StatsData {
  id: number;
  serviceId: number;
  shortCode: string;
  targetUrl: string;
  date: string;
  uv: number;
  pv: number;
  ip: string;
}

interface Props {
  serviceId: number;
  serviceName: string;
  onClose: () => void;
}

const StatsPage: React.FC<Props> = ({ serviceId, serviceName, onClose }) => {
  const [loading, setLoading] = useState(false);
  const [statsData, setStatsData] = useState<StatsData[]>([]);
  const [timeRange, setTimeRange] = useState<'today' | '7days'>('today');

  const API_BASE_URL = 'http://localhost:9000/api/v1';

  // 加载统计数据
  const loadStats = async (range: 'today' | '7days' = 'today') => {
    setLoading(true);
    try {
      const days = range === 'today' ? 1 : 7;
      // 🚀 按需同步：调用API触发实时同步并返回数据
      const response = await axios.get(
        `${API_BASE_URL}/kakao/${serviceId}/historical-stats?days=${days}`,
      );

      if (response.data.code === 200) {
        const data = response.data.data.stats || [];
        setStatsData(data);
        message.success('数据加载成功');
      } else {
        message.error(`加载失败: ${response.data.message}`);
      }
    } catch (error: any) {
      message.error(`加载失败: ${error.message}`);
      console.error('加载统计数据失败:', error);
    } finally {
      setLoading(false);
    }
  };

  // 组件加载时自动获取数据
  useEffect(() => {
    loadStats(timeRange);
  }, [serviceId]);

  // IP格式化函数：处理IPv4-mapped IPv6地址
  const formatIP = (ip: string): string => {
    if (!ip) return '';

    // 处理IPv4-mapped IPv6地址 (::ffff:127.0.0.1 -> 127.0.0.1)
    if (ip.startsWith('::ffff:')) {
      return ip.substring(7); // 移除 '::ffff:' 前缀
    }

    return ip;
  };

  // 表格列定义
  const columns: ColumnsType<StatsData> = [
    {
      title: '日期',
      dataIndex: 'date',
      key: 'date',
      width: 100,
      align: 'center',
      sorter: (a, b) => a.date.localeCompare(b.date),
      defaultSortOrder: 'descend',
    },
    {
      title: '客服链接',
      dataIndex: 'targetUrl',
      key: 'targetUrl',
      width: 200, // 限制客服链接列宽度
      ellipsis: true,
      render: (url: string) => {
        if (!url) {
          return <span style={{ color: '#999' }}>链接总计</span>;
        }
        return (
          <a
            href={url}
            target="_blank"
            rel="noopener noreferrer"
            style={{ fontSize: '12px' }}
          >
            {url}
          </a>
        );
      },
    },
    {
      title: 'UV',
      dataIndex: 'uv',
      key: 'uv',
      width: 70,
      align: 'center',
      sorter: (a, b) => a.uv - b.uv,
      render: (uv: number) => (
        <span style={{ fontWeight: 'bold', color: '#1890ff' }}>{uv}</span>
      ),
    },
    {
      title: 'PV',
      dataIndex: 'pv',
      key: 'pv',
      width: 70,
      align: 'center',
      sorter: (a, b) => a.pv - b.pv,
      render: (pv: number) => (
        <span style={{ fontWeight: 'bold', color: '#52c41a' }}>{pv}</span>
      ),
    },
    {
      title: 'IP',
      dataIndex: 'ip',
      key: 'ip',
      width: 130,
      align: 'center',
      render: (ip: string) => {
        if (!ip) {
          return <span style={{ color: '#999' }}>-</span>;
        }
        const formattedIP = formatIP(ip);
        return (
          <span style={{ fontFamily: 'monospace', fontSize: '12px' }}>
            {formattedIP}
          </span>
        );
      },
    },
  ];

  return (
    <div style={{ padding: '16px' }}>
      {/* 标题和控制栏 */}
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginBottom: '12px',
        }}
      >
        <h3 style={{ margin: 0 }}>{serviceName} - 访问统计</h3>
        <Space>
          <Select
            value={timeRange}
            onChange={(value) => {
              setTimeRange(value);
              loadStats(value);
            }}
            style={{ width: 120 }}
          >
            <Option value="today">今日</Option>
            <Option value="7days">7天</Option>
          </Select>
          <Button
            icon={<ReloadOutlined />}
            onClick={() => loadStats(timeRange)}
            loading={loading}
          >
            刷新
          </Button>
          <Button onClick={onClose}>关闭</Button>
        </Space>
      </div>

      {/* 数据表格 */}
      <Spin spinning={loading} tip="正在同步并加载数据...">
        <Table
          dataSource={statsData}
          columns={columns}
          rowKey={(record) => `${record.id}-${record.date}-${record.targetUrl}`}
          size="small" // 使用小尺寸表格，让行高更紧凑
          pagination={{
            pageSize: 20,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total, range) =>
              `第 ${range[0]}-${range[1]} 条/共 ${total} 条`,
            size: 'small', // 分页器也使用小尺寸
          }}
          style={{
            fontSize: '13px', // 减小字体大小
          }}
          components={{
            body: {
              row: (props: any) => (
                <tr
                  {...props}
                  style={{
                    ...props.style,
                    height: '32px', // 设置固定行高，让表格更紧凑
                  }}
                />
              ),
            },
          }}
        />
      </Spin>
    </div>
  );
};

export default StatsPage;

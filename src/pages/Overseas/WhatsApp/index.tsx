import {
  BarChartOutlined,
  CopyOutlined,
  DeleteOutlined,
  EditOutlined,
  EyeOutlined,
  GlobalOutlined,
  LineChartOutlined,
  LockOutlined,
  PlusOutlined,
  ReloadOutlined,
  UnlockOutlined,
} from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import {
  Button,
  Card,
  Dropdown,
  Form,
  Input,
  InputNumber,
  Modal,
  message,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  TextArea,
  Tooltip,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import axios from 'axios';
import React, { useEffect, useState } from 'react';
import StatsPage from './StatsPage';

interface WhatsAppService {
  id: number;
  shortCode: string;
  name: string;
  serviceName: string;
  description: string;
  redirectType: 'link' | 'phone';
  domains: string;
  accessRule: 'order' | 'random';
  lockIP: boolean;
  globalGreeting: string;
  greetingMode: 'single' | 'batch';
  greetingPool: string;
  currentGreetingIndex: number;
  status: boolean;
  sort: number;
  createdAt: string;
  updatedAt: string;
  dailyUV?: number; // 每日UV（从统计API获取）
  stats: WhatsAppStats[];
}

interface WhatsAppLinkDetail {
  serviceId: number; // 必需字段，与Kakao保持一致
  serviceName?: string;
  shortCode?: string;
  linkUrl: string;
  remark: string;
  status: boolean;
  uv: number;
  pv: number;
  percentage: number;
}

interface WhatsAppStats {
  id: number;
  serviceId: number;
  shortCode: string;
  targetUrl: string;
  date: string;
  uv: number;
  pv: number;
  ip: string;
}

interface ServiceFormData {
  shortCode: string;
  serviceName: string;
  description: string;
  redirectType: 'link' | 'phone';
  domains: string;
  accessRule: 'order' | 'random';
  lockIP: boolean;
  globalGreeting: string;
  greetingMode: 'single' | 'batch';
  greetingPool: string;
  status: boolean;
  sort: number;
}

const WhatsAppPage: React.FC = () => {
  const [services, setServices] = useState<WhatsAppService[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingService, setEditingService] = useState<WhatsAppService | null>(
    null,
  );
  const [form] = Form.useForm();

  // 分流数据相关状态
  const [isTrafficModalVisible, setIsTrafficModalVisible] = useState(false);
  const [trafficData, setTrafficData] = useState<WhatsAppLinkDetail[]>([]);
  const [trafficLoading, setTrafficLoading] = useState(false);
  const [currentServiceName, setCurrentServiceName] = useState<string>('');
  const [currentServiceId, setCurrentServiceId] = useState<number>(0);

  // 访问统计页面状态
  const [isStatsPageVisible, setIsStatsPageVisible] = useState(false);
  const [statsServiceId, setStatsServiceId] = useState<number>(0);
  const [statsServiceName, setStatsServiceName] = useState<string>('');

  // 验证域名或手机号格式
  const validateDomains = (_: any, value: string) => {
    if (!value) {
      return Promise.reject(new Error('请输入至少一个手机号或客服链接'));
    }

    const redirectType = form.getFieldValue('redirectType');
    // 支持换行和逗号分割
    const domainList = value
      .split(/[\n,]/)
      .map((domain: string) => domain.trim())
      .filter((domain: string) => domain);

    if (domainList.length === 0) {
      return Promise.reject(new Error('请输入至少一个手机号或客服链接'));
    }

    for (const domain of domainList) {
      if (redirectType === 'phone') {
        // 验证手机号格式：只要是纯数字即可
        const cleanPhone = domain.replace(/[\s+]/g, '');
        const phoneRegex = /^\d+$/;
        if (!phoneRegex.test(cleanPhone)) {
          return Promise.reject(
            new Error(`手机号格式不正确，只允许纯数字: ${domain}`),
          );
        }
      } else {
        // 验证 WhatsApp 链接格式：支持 whatsapp.* 和 wa.me 域名
        const whatsappRegex =
          /^https?:\/\/([a-zA-Z0-9.-]*\.)?whatsapp\.(com|net|org|co\.uk|co\.in|co\.za|co\.br|co\.mx|co\.ar|co\.cl|co\.pe|co\.ve|co\.co|co\.id|co\.th|co\.my|co\.sg|co\.ph|co\.vn|co\.kr|co\.jp|co\.tw|co\.hk|co\.nz|co\.au|co\.ca|co\.us)(\/.*)?$/;
        const wameRegex = /^https?:\/\/wa\.me(\/.*)?$/;

        if (!whatsappRegex.test(domain) && !wameRegex.test(domain)) {
          return Promise.reject(
            new Error(
              `链接格式不正确，只允许 whatsapp官方域名或 wa.me 格式: ${domain}`,
            ),
          );
        }
      }
    }

    return Promise.resolve();
  };

  // API 基础配置
  const API_BASE_URL = 'http://localhost:9000/api/v1';

  // 获取服务列表
  const fetchServices = async () => {
    setLoading(true);
    try {
      const response = await axios.get(`${API_BASE_URL}/whatsapp`);
      if (response.data.success || response.data.code === 200) {
        const services = response.data.data || [];

        // 🚀 并发获取每个服务的UV统计数据（今日UV）
        const servicesWithUV = await Promise.all(
          services.map(async (service: WhatsAppService) => {
            try {
              const statsResponse = await axios.get(
                `${API_BASE_URL}/whatsapp/${service.id}/stats?days=1`,
              );
              if (
                statsResponse.data.code === 200 &&
                statsResponse.data.data.stats.length > 0
              ) {
                return {
                  ...service,
                  dailyUV: statsResponse.data.data.stats[0].uv || 0,
                };
              }
            } catch (error) {
              console.error(`获取服务${service.id}的UV统计失败:`, error);
            }
            return {
              ...service,
              dailyUV: 0,
            };
          }),
        );

        setServices(servicesWithUV);
        message.success('获取服务列表成功');
      } else {
        message.error(`获取服务列表失败: ${response.data.message}`);
      }
    } catch (error: any) {
      message.error(`获取服务列表失败: ${error.message}`);
      console.error('获取服务列表失败:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchServices();
  }, []);

  // 创建或更新服务
  const handleSubmit = async (values: ServiceFormData) => {
    try {
      // 处理换行分割的域名/手机号数据，并自动去重
      const domainList = values.domains
        .split('\n')
        .map((domain: string) => domain.trim())
        .filter((domain: string) => domain !== '');

      // 使用 Set 去重
      const uniqueDomains = Array.from(new Set(domainList));
      const domains = uniqueDomains.join(',');

      // 如果有重复的域名，提示用户
      if (domainList.length !== uniqueDomains.length) {
        message.info(
          `已自动移除 ${domainList.length - uniqueDomains.length} 个重复项`,
        );
      }

      const requestData = {
        ...values,
        domains,
      };

      if (editingService) {
        const response = await axios.put(
          `${API_BASE_URL}/whatsapp/${editingService.id}`,
          requestData,
        );
        if (response.data.success || response.data.code === 200) {
          message.success('更新成功');
          fetchServices();
        } else {
          message.error(`更新失败: ${response.data.message || '未知错误'}`);
        }
      } else {
        const response = await axios.post(
          `${API_BASE_URL}/whatsapp`,
          requestData,
        );
        if (response.data.success || response.data.code === 200) {
          message.success('创建成功');
          fetchServices();
        } else {
          message.error(`创建失败: ${response.data.message || '未知错误'}`);
        }
      }
      setModalVisible(false);
    } catch (errorInfo) {
      console.log('Failed:', errorInfo);
    }
  };

  // 删除服务
  const handleDelete = async (id: number) => {
    try {
      const response = await axios.delete(`${API_BASE_URL}/whatsapp/${id}`);
      if (response.data.success || response.data.code === 200) {
        message.success('删除成功');
        fetchServices();
      } else {
        message.error(`删除失败: ${response.data.message || '未知错误'}`);
      }
    } catch (error: any) {
      message.error(`删除失败: ${error.message}`);
      console.error('删除服务失败:', error);
    }
  };

  // 获取分流详细数据(单个服务)
  const fetchTrafficData = async (serviceId: number) => {
    setTrafficLoading(true);
    try {
      const response = await axios.get(
        `${API_BASE_URL}/whatsapp/${serviceId}/traffic-data`,
      );
      if (response.data.success || response.data.code === 200) {
        setTrafficData(response.data.data || []);
        message.success('获取分流数据成功');
      } else {
        message.error(`获取分流数据失败: ${response.data.message}`);
      }
    } catch (error: any) {
      message.error(`获取分流数据失败: ${error.message}`);
      console.error('获取分流数据失败:', error);
    } finally {
      setTrafficLoading(false);
    }
  };

  // 重置统计数据
  const handleResetStats = async (serviceId: number) => {
    Modal.confirm({
      title: '确认重置',
      content:
        '重置后将清空今日所有客服链接的UV和PV数据，此操作不可恢复。确定要继续吗？',
      okText: '确定重置',
      okType: 'danger',
      cancelText: '取消',
      onOk: async () => {
        try {
          const response = await axios.post(
            `${API_BASE_URL}/whatsapp/${serviceId}/reset-stats`,
          );
          if (response.data.success || response.data.code === 200) {
            message.success('统计数据已重置');
            fetchTrafficData(serviceId); // 刷新数据
          } else {
            message.error(`重置失败: ${response.data.message}`);
          }
        } catch (error: any) {
          message.error(`重置失败: ${error.message}`);
        }
      },
    });
  };

  // 打开分流数据弹窗
  const handleShowTrafficData = (serviceId: number) => {
    const service = services.find((item) => item.id === serviceId);
    if (service) {
      setCurrentServiceName(service.name || service.serviceName);
      setCurrentServiceId(serviceId);
    }
    setIsTrafficModalVisible(true);
    fetchTrafficData(serviceId);
  };

  // 切换单个链接状态
  const handleToggleLinkStatus = async (
    serviceId: number,
    url: string,
    status: boolean,
  ) => {
    try {
      const response = await axios.put(`${API_BASE_URL}/whatsapp/link/update`, {
        serviceId,
        linkUrl: url,
        status,
      });
      if (response.data.success || response.data.code === 200) {
        message.success(status ? '启用成功' : '禁用成功');
        fetchTrafficData(serviceId);
      } else {
        message.error(`操作失败: ${response.data.message}`);
      }
    } catch (error: any) {
      message.error(`操作失败: ${error.message}`);
    }
  };

  // 设置链接备注
  const handleSetLinkRemark = (
    serviceId: number,
    url: string,
    currentRemark: string,
  ) => {
    let remarkValue = currentRemark;

    Modal.confirm({
      title: '设置备注',
      content: (
        <Input
          placeholder="请输入备注"
          defaultValue={currentRemark}
          onChange={(e) => {
            remarkValue = e.target.value;
          }}
        />
      ),
      onOk: async () => {
        try {
          const response = await axios.put(
            `${API_BASE_URL}/whatsapp/link/update`,
            {
              serviceId,
              linkUrl: url,
              remark: remarkValue,
            },
          );
          if (response.data.success || response.data.code === 200) {
            message.success('备注设置成功');
            fetchTrafficData(serviceId);
          } else {
            message.error(`设置失败: ${response.data.message}`);
          }
        } catch (error: any) {
          message.error(`设置失败: ${error.message}`);
        }
      },
    });
  };

  // 编辑链接内容
  const handleEditLinkContent = (serviceId: number, currentUrl: string) => {
    let newUrlValue = currentUrl;

    Modal.confirm({
      title: '编辑链接内容',
      content: (
        <div>
          <p style={{ marginBottom: 8, fontSize: '12px', color: '#666' }}>
            当前内容: {currentUrl}
          </p>
          <Input
            placeholder="请输入新的链接或手机号"
            defaultValue={currentUrl}
            onChange={(e) => {
              newUrlValue = e.target.value;
            }}
          />
        </div>
      ),
      onOk: async () => {
        if (!newUrlValue.trim()) {
          message.error('链接或手机号不能为空');
          return;
        }

        try {
          const response = await axios.put(
            `${API_BASE_URL}/whatsapp/link/edit`,
            {
              serviceId,
              oldUrl: currentUrl,
              newUrl: newUrlValue.trim(),
            },
          );
          if (response.data.success || response.data.code === 200) {
            message.success('链接内容更新成功');
            fetchTrafficData(serviceId); // 刷新分流数据
            fetchServices(); // 刷新主界面数据
          } else {
            message.error(`更新失败: ${response.data.message || '未知错误'}`);
          }
        } catch (error: any) {
          message.error(`更新失败: ${error.message}`);
        }
      },
    });
  };

  // 打开创建/编辑模态框
  const openModal = (service?: WhatsAppService) => {
    setEditingService(service || null);
    if (service) {
      // 将逗号分割的域名转换为换行分割，便于编辑
      const domainsForEdit = service.domains
        ? service.domains.split(',').join('\n')
        : '';

      form.setFieldsValue({
        ...service,
        domains: domainsForEdit,
        redirectType: service.redirectType || 'phone',
        accessRule: service.accessRule || 'order',
        greetingMode: service.greetingMode || 'single',
      });
    } else {
      form.resetFields();
    }
    setModalVisible(true);
  };

  // 复制分流链接
  const handleCopy = async (record: WhatsAppService) => {
    try {
      // 生成分流链接：使用当前域名 + /w/ + 短码
      const link = `${window.location.origin}/w/${record.shortCode}`;

      // 使用现代 Clipboard API
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(link);
        message.success('复制成功');
      } else {
        // 降级到传统方法
        const textArea = document.createElement('textarea');
        textArea.value = link;
        textArea.style.position = 'fixed';
        textArea.style.left = '-9999px';
        textArea.style.top = '-9999px';
        document.body.appendChild(textArea);
        textArea.focus();
        textArea.select();

        try {
          const successful = document.execCommand('copy');
          if (successful) {
            message.success('复制成功');
          } else {
            message.error('复制失败');
          }
        } catch (err) {
          message.error('复制失败');
        }

        document.body.removeChild(textArea);
      }
    } catch (error: any) {
      message.error(`复制失败: ${error.message}`);
      console.error('复制链接失败:', error);
    }
  };

  // 表格列定义
  const columns: ColumnsType<WhatsAppService> = [
    {
      title: '服务名称',
      dataIndex: 'serviceName',
      key: 'serviceName',
      ellipsis: true,
      render: (text: string, record: WhatsAppService) => (
        <Space>
          <GlobalOutlined style={{ color: '#1890ff' }} />
          <span>{text}</span>
        </Space>
      ),
    },
    {
      title: '每日UV',
      dataIndex: 'dailyUV',
      key: 'dailyUV',
      width: 100,
      align: 'center',
      render: (uv: number) => (
        <Tooltip title="今日独立访客数（实时统计）">
          <Tag color="blue" style={{ padding: '2px 8px' }}>
            <span style={{ fontWeight: 'bold' }}>{uv || 0}</span>
          </Tag>
        </Tooltip>
      ),
    },
    {
      title: '访问规则',
      dataIndex: 'accessRule',
      key: 'accessRule',
      width: 120,
      align: 'center',
      render: (rule: string) => (
        <Tag color={rule === 'order' ? 'blue' : 'green'}>
          {rule === 'order' ? '顺序' : '随机'}
        </Tag>
      ),
      filters: [
        { text: '顺序', value: 'order' },
        { text: '随机', value: 'random' },
      ],
      onFilter: (value: any, record: WhatsAppService) =>
        record.accessRule === value,
    },
    {
      title: '锁定IP',
      dataIndex: 'lockIP',
      key: 'lockIP',
      width: 100,
      align: 'center',
      render: (lockIP: boolean) =>
        lockIP ? (
          <LockOutlined style={{ color: '#ff4d4f', fontSize: '16px' }} />
        ) : (
          <UnlockOutlined style={{ color: '#52c41a', fontSize: '16px' }} />
        ),
      filters: [
        { text: '已锁定', value: true },
        { text: '未锁定', value: false },
      ],
      onFilter: (value: any, record: WhatsAppService) =>
        record.lockIP === value,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      align: 'center',
      render: (status: boolean) => (
        <Tag color={status ? 'green' : 'red'}>{status ? '启用' : '禁用'}</Tag>
      ),
      filters: [
        { text: '启用', value: true },
        { text: '禁用', value: false },
      ],
      onFilter: (value: any, record: WhatsAppService) =>
        record.status === value,
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 160,
      sorter: (a: WhatsAppService, b: WhatsAppService) =>
        new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime(),
      render: (createdAt: string) => {
        const date = new Date(createdAt);
        return date.toLocaleString('zh-CN', {
          year: 'numeric',
          month: '2-digit',
          day: '2-digit',
          hour: '2-digit',
          minute: '2-digit',
        });
      },
    },
    {
      title: '操作',
      key: 'action',
      width: 150,
      align: 'center',
      render: (_, record) => {
        const menuItems = [
          {
            key: 'stats',
            label: '访问统计',
            icon: <LineChartOutlined />,
            onClick: () => {
              setStatsServiceId(record.id);
              setStatsServiceName(record.serviceName);
              setIsStatsPageVisible(true);
            },
          },
          {
            key: 'traffic',
            label: '分流数据',
            icon: <GlobalOutlined />,
            onClick: () => handleShowTrafficData(record.id),
          },
          {
            key: 'edit',
            label: '编辑',
            icon: <EditOutlined />,
            onClick: () => openModal(record),
          },
          {
            key: 'delete',
            label: '删除',
            icon: <DeleteOutlined />,
            danger: true,
            onClick: () => {
              Modal.confirm({
                title: '确认删除',
                content: '确定要删除这个服务吗？',
                okText: '确定',
                cancelText: '取消',
                onOk: () => handleDelete(record.id),
              });
            },
          },
        ];

        return (
          <Space>
            <Tooltip
              title={record.shortCode ? '复制' : '请重新创建服务以生成短链'}
            >
              <Button
                icon={<CopyOutlined />}
                size="small"
                onClick={() => handleCopy(record)}
                disabled={!record.shortCode}
              >
                复制
              </Button>
            </Tooltip>
            <Dropdown
              menu={{ items: menuItems }}
              trigger={['click']}
              placement="bottomRight"
            >
              <Button size="small">更多操作</Button>
            </Dropdown>
          </Space>
        );
      },
    },
  ];

  return (
    <PageContainer
      title="WhatsApp"
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          onClick={fetchServices}
          loading={loading}
        >
          刷新
        </Button>,
      ]}
    >
      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => openModal()}
          >
            新增链接
          </Button>
        </Space>
        <Table
          columns={columns}
          dataSource={services}
          rowKey="id"
          loading={loading}
          pagination={{
            pageSize: 10,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total, range) =>
              `第 ${range[0]}-${range[1]} 条/共 ${total} 条`,
          }}
        />
      </Card>

      {/* 创建/编辑模态框 */}
      <Modal
        title={editingService ? '编辑服务' : '新增服务'}
        open={modalVisible}
        onCancel={() => {
          setModalVisible(false);
          setEditingService(null);
          form.resetFields();
        }}
        footer={null}
        width={600}
        destroyOnHidden={false}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          onValuesChange={(changedValues) => {
            // 当问候语模式改变时，重新渲染表单
            if (changedValues.greetingMode !== undefined) {
              // 强制重新渲染
              setModalVisible(false);
              setTimeout(() => setModalVisible(true), 0);
            }
          }}
          initialValues={{
            status: true,
            greetingMode: 'single',
          }}
        >
          {/* 第一行：名称、跳转类型 */}
          <div style={{ display: 'flex', gap: '16px' }}>
            <Form.Item
              name="serviceName"
              label="名称"
              rules={[{ required: true, message: '请输入服务名称' }]}
              style={{ flex: 1 }}
            >
              <Input placeholder="请输入服务名称" />
            </Form.Item>

            <Form.Item
              name="redirectType"
              label="跳转类型"
              rules={[{ required: true, message: '请选择跳转类型' }]}
              initialValue="phone"
              style={{ flex: 1 }}
            >
              <Select
                placeholder="请选择跳转类型"
                onChange={() => {
                  // 当跳转类型改变时，重新验证域名/手机号字段
                  form.validateFields(['domains']);
                }}
              >
                <Select.Option value="phone">手机号</Select.Option>
                <Select.Option value="link">链接跳转</Select.Option>
              </Select>
            </Form.Item>
          </div>

          {/* 域名/手机号配置 */}
          <Form.Item
            name="domains"
            label={
              form.getFieldValue('redirectType') === 'phone'
                ? '手机号'
                : '客服链接'
            }
            rules={[
              {
                required: true,
                message:
                  form.getFieldValue('redirectType') === 'phone'
                    ? '请输入至少一个手机号'
                    : '请输入至少一个客服链接',
              },
              { validator: validateDomains },
            ]}
          >
            <Input.TextArea rows={3} placeholder="一行一条，多条请用换行分割" />
          </Form.Item>

          {/* 问候语模式 */}
          <Form.Item
            name="greetingMode"
            label="问候语模式"
            initialValue="single"
          >
            <Select>
              <Select.Option value="single">单条问候语</Select.Option>
              <Select.Option value="batch">批量问候语</Select.Option>
            </Select>
          </Form.Item>

          {/* 单条问候语 */}
          <Form.Item
            name="globalGreeting"
            label="单条问候语"
            extra="访问时会自动添加此问候语到 WhatsApp 消息中"
            style={{
              display:
                form.getFieldValue('greetingMode') === 'single'
                  ? 'block'
                  : 'none',
            }}
          >
            <Input.TextArea
              rows={2}
              placeholder="请输入问候语，如：你好，我想咨询一下。"
            />
          </Form.Item>

          {/* 批量问候语 */}
          <Form.Item
            name="greetingPool"
            label="批量问候语"
            extra="一行一条，多条请用换行分割，系统会轮询使用"
            style={{
              display:
                form.getFieldValue('greetingMode') === 'batch'
                  ? 'block'
                  : 'none',
            }}
          >
            <Input.TextArea
              rows={4}
              placeholder="你好，我想咨询一下。\n请问有什么可以帮助您的吗？\n欢迎咨询我们的服务！"
            />
          </Form.Item>

          {/* 第二行：访问规则、锁定IP、启用状态 */}
          <div style={{ display: 'flex', gap: '16px' }}>
            <Form.Item
              name="accessRule"
              label="访问规则"
              rules={[{ required: true, message: '请选择访问规则' }]}
              style={{ flex: 1 }}
              initialValue="order"
            >
              <Select placeholder="请选择访问规则">
                <Select.Option value="order">顺序 - 按顺序访问</Select.Option>
                <Select.Option value="random">随机 - 随机选择</Select.Option>
              </Select>
            </Form.Item>

            <Form.Item
              name="lockIP"
              label="锁定IP"
              valuePropName="checked"
              style={{ flex: 1 }}
            >
              <Switch checkedChildren="启用" unCheckedChildren="禁用" />
            </Form.Item>

            <Form.Item
              name="status"
              label="启用状态"
              valuePropName="checked"
              initialValue={true}
              style={{ flex: 1 }}
            >
              <Switch checkedChildren="启用" unCheckedChildren="禁用" />
            </Form.Item>
          </div>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit">
                {editingService ? '更新' : '创建'}
              </Button>
              <Button
                onClick={() => {
                  setModalVisible(false);
                  setEditingService(null);
                  form.resetFields();
                }}
              >
                取消
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* 分流数据弹窗 */}
      <Modal
        title={`分流数据统计 - ${currentServiceName}`}
        open={isTrafficModalVisible}
        onCancel={() => setIsTrafficModalVisible(false)}
        footer={[
          <Button key="close" onClick={() => setIsTrafficModalVisible(false)}>
            关闭
          </Button>,
          <Button
            key="reset"
            danger
            onClick={() => handleResetStats(currentServiceId)}
          >
            重置数据
          </Button>,
          <Button
            key="refresh"
            type="primary"
            onClick={() => fetchTrafficData(currentServiceId)}
            loading={trafficLoading}
          >
            刷新数据
          </Button>,
        ]}
        width={1200}
      >
        <Table
          dataSource={trafficData}
          loading={trafficLoading}
          rowKey={(record) => `${record.serviceId}-${record.linkUrl}`}
          columns={[
            {
              title: '客服链接',
              dataIndex: 'linkUrl',
              key: 'linkUrl',
              width: 280,
              ellipsis: true,
              render: (url: string) => (
                <Tooltip title={url}>
                  <a
                    href={url}
                    target="_blank"
                    rel="noopener noreferrer"
                    style={{ color: '#1890ff', fontSize: '13px' }}
                  >
                    {url}
                  </a>
                </Tooltip>
              ),
            },
            {
              title: 'UV',
              dataIndex: 'uv',
              key: 'uv',
              width: 80,
              align: 'center',
              render: (uv: number) => <Tag color="blue">{uv}</Tag>,
            },
            {
              title: 'PV',
              dataIndex: 'pv',
              key: 'pv',
              width: 80,
              align: 'center',
              render: (pv: number) => <Tag color="green">{pv}</Tag>,
            },
            {
              title: '占比%',
              dataIndex: 'percentage',
              key: 'percentage',
              width: 80,
              align: 'center',
              render: (percentage: number) => (
                <Tag color="orange">{percentage.toFixed(1)}%</Tag>
              ),
            },
            {
              title: '状态',
              dataIndex: 'status',
              key: 'status',
              width: 80,
              align: 'center',
              render: (status: boolean) => (
                <Tag color={status ? 'green' : 'red'}>
                  {status ? '启用' : '禁用'}
                </Tag>
              ),
            },
            {
              title: '备注',
              dataIndex: 'remark',
              key: 'remark',
              width: 160,
              ellipsis: true,
              render: (remark: string) => (
                <Tooltip title={remark}>
                  <span style={{ fontSize: '12px', color: '#666' }}>
                    {remark || '-'}
                  </span>
                </Tooltip>
              ),
            },
            {
              title: '操作',
              key: 'action',
              width: 280,
              render: (_, record: WhatsAppLinkDetail) => (
                <Space size="small">
                  <Button
                    size="small"
                    type={record.status ? 'default' : 'primary'}
                    onClick={() =>
                      handleToggleLinkStatus(
                        record.serviceId,
                        record.linkUrl,
                        !record.status,
                      )
                    }
                  >
                    {record.status ? '禁用' : '启用'}
                  </Button>
                  <Button
                    size="small"
                    onClick={() =>
                      handleSetLinkRemark(
                        record.serviceId,
                        record.linkUrl,
                        record.remark,
                      )
                    }
                  >
                    设置备注
                  </Button>
                  <Button
                    size="small"
                    onClick={() =>
                      handleEditLinkContent(record.serviceId, record.linkUrl)
                    }
                  >
                    编辑
                  </Button>
                </Space>
              ),
            },
          ]}
          pagination={{
            pageSize: 10,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total, range) =>
              `第 ${range[0]}-${range[1]} 条/共 ${total} 条`,
          }}
        />
      </Modal>

      {/* 访问统计页面 */}
      {isStatsPageVisible && (
        <Modal
          title={null}
          open={isStatsPageVisible}
          onCancel={() => setIsStatsPageVisible(false)}
          footer={null}
          width={1200}
          destroyOnClose
        >
          <StatsPage
            serviceId={statsServiceId}
            serviceName={statsServiceName}
            onClose={() => setIsStatsPageVisible(false)}
          />
        </Modal>
      )}
    </PageContainer>
  );
};

export default WhatsAppPage;

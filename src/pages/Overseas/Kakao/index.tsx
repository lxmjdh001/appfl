import {
  CopyOutlined,
  DeleteOutlined,
  EditOutlined,
  GlobalOutlined,
  LineChartOutlined,
  LockOutlined,
  PlusOutlined,
  ReloadOutlined,
  UnlockOutlined,
} from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useIntl } from '@umijs/max';
import {
  Button,
  Card,
  Dropdown,
  Form,
  Input,
  Modal,
  message,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import axios from 'axios';
import React, { useEffect, useState } from 'react';
import StatsPage from './StatsPage';

const { TextArea } = Input;
const { Text } = Typography;

interface KakaoService {
  id: number;
  name: string;
  description: string;
  shortCode: string;
  remark: string;
  domains: string;
  accessRule: 'order' | 'random';
  lockIP: boolean;
  status: boolean;
  sort: number;
  createdAt: string;
  updatedAt: string;
  dailyUV?: number; // 每日UV（从统计API获取）
}

interface KakaoLinkDetail {
  serviceId: number;
  serviceName: string;
  shortCode: string;
  url: string;
  remark: string;
  status: boolean;
  uv: number;
  pv: number;
  percentage: number;
}

const KakaoList: React.FC = () => {
  const intl = useIntl();
  const [data, setData] = useState<KakaoService[]>([]);
  const [isModalVisible, setIsModalVisible] = useState(false);
  const [editingItem, setEditingItem] = useState<KakaoService | null>(null);
  const [loading, setLoading] = useState(false);
  const [form] = Form.useForm();

  // 分流数据相关状态
  const [isTrafficModalVisible, setIsTrafficModalVisible] = useState(false);
  const [trafficData, setTrafficData] = useState<KakaoLinkDetail[]>([]);
  const [trafficLoading, setTrafficLoading] = useState(false);
  const [currentServiceName, setCurrentServiceName] = useState<string>('');
  const [currentServiceId, setCurrentServiceId] = useState<number>(0);

  // 访问统计页面状态
  const [isStatsPageVisible, setIsStatsPageVisible] = useState(false);
  const [statsServiceId, setStatsServiceId] = useState<number>(0);
  const [statsServiceName, setStatsServiceName] = useState<string>('');

  // API 基础配置
  const API_BASE_URL = 'http://localhost:9000/api/v1';

  // 获取Kakao服务列表
  const fetchKakaoServices = async () => {
    setLoading(true);
    try {
      const response = await axios.get(`${API_BASE_URL}/kakao`);
      if (response.data.code === 200) {
        const services = response.data.data || [];

        // 🚀 并发获取每个服务的UV统计数据（今日UV）
        const servicesWithUV = await Promise.all(
          services.map(async (service: KakaoService) => {
            try {
              const statsResponse = await axios.get(
                `${API_BASE_URL}/kakao/${service.id}/stats?days=1`,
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

        setData(servicesWithUV);
        message.success(intl.formatMessage({ id: 'pages.kakao.fetchSuccess' }));
      } else {
        message.error(
          `${intl.formatMessage({ id: 'pages.kakao.fetchError' })}: ${response.data.message}`,
        );
      }
    } catch (error: any) {
      message.error(
        `${intl.formatMessage({ id: 'pages.kakao.fetchError' })}: ${error.message}`,
      );
      console.error('获取服务列表失败:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchKakaoServices();
  }, []);

  const handleAdd = () => {
    setEditingItem(null);
    form.resetFields();
    setIsModalVisible(true);
  };

  const handleEdit = (record: KakaoService) => {
    setEditingItem(record);
    form.setFieldsValue({
      ...record,
      domains: record.domains.split(',').join('\n'), // 将逗号分隔的域名转换为换行分隔
    });
    setIsModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      const response = await axios.delete(`${API_BASE_URL}/kakao/${id}`);
      if (response.data.code === 200) {
        message.success(
          intl.formatMessage({ id: 'pages.kakao.deleteSuccess' }),
        );
        fetchKakaoServices();
      } else {
        message.error(
          `${intl.formatMessage({ id: 'pages.kakao.deleteError' })}: ${response.data.message}`,
        );
      }
    } catch (error: any) {
      message.error(
        `${intl.formatMessage({ id: 'pages.kakao.deleteError' })}: ${error.message}`,
      );
      console.error('删除服务失败:', error);
    }
  };

  // 获取分流详细数据(单个服务)
  const fetchTrafficData = async (serviceId: number) => {
    setTrafficLoading(true);
    try {
      const response = await axios.get(
        `${API_BASE_URL}/kakao/${serviceId}/traffic-data`,
      );
      if (response.data.code === 200) {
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
            `${API_BASE_URL}/kakao/${serviceId}/reset-stats`,
          );
          if (response.data.code === 200) {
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
            placeholder="请输入新的链接"
            defaultValue={currentUrl}
            onChange={(e) => {
              newUrlValue = e.target.value;
            }}
          />
        </div>
      ),
      onOk: async () => {
        if (!newUrlValue.trim()) {
          message.error('链接不能为空');
          return;
        }

        try {
          const response = await axios.put(`${API_BASE_URL}/kakao/link/edit`, {
            serviceId,
            oldUrl: currentUrl,
            newUrl: newUrlValue.trim(),
          });
          if (response.data.success || response.data.code === 200) {
            message.success('链接内容更新成功');
            fetchTrafficData(serviceId); // 刷新分流数据
            fetchKakaoServices(); // 刷新主界面数据
          } else {
            message.error(`更新失败: ${response.data.message || '未知错误'}`);
          }
        } catch (error: any) {
          message.error(`更新失败: ${error.message}`);
        }
      },
    });
  };

  // 打开分流数据弹窗
  const handleShowTrafficData = (serviceId: number) => {
    const service = data.find((item) => item.id === serviceId);
    if (service) {
      setCurrentServiceName(service.name);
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
      const response = await axios.put(`${API_BASE_URL}/kakao/link/update`, {
        serviceId,
        url,
        status,
      });
      if (response.data.code === 200) {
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
            `${API_BASE_URL}/kakao/link/update`,
            {
              serviceId,
              url,
              remark: remarkValue,
            },
          );
          if (response.data.code === 200) {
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

  // 复制分流链接
  const handleCopy = async (record: KakaoService) => {
    try {
      // 生成分流链接：使用当前域名 + /s/ + 短码（6位大小写字母+数字）
      const link = `${window.location.origin}/s/${record.shortCode}`;

      // 使用现代 Clipboard API
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(link);
        message.success(intl.formatMessage({ id: 'pages.kakao.copySuccess' }));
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
            message.success(
              intl.formatMessage({ id: 'pages.kakao.copySuccess' }),
            );
          } else {
            message.error(intl.formatMessage({ id: 'pages.kakao.copyError' }));
          }
        } catch (err) {
          message.error(intl.formatMessage({ id: 'pages.kakao.copyError' }));
        }

        document.body.removeChild(textArea);
      }
    } catch (error: any) {
      message.error(
        `${intl.formatMessage({ id: 'pages.kakao.copyError' })}: ${error.message}`,
      );
      console.error('复制链接失败:', error);
    }
  };

  const handleOk = async () => {
    try {
      const values = await form.validateFields();

      // 将换行分隔的域名转换为逗号分隔，并自动去重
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
          intl.formatMessage(
            { id: 'pages.kakao.duplicateRemoved' },
            { count: domainList.length - uniqueDomains.length },
          ),
        );
      }

      const requestData = {
        ...values,
        domains,
      };

      if (editingItem) {
        const response = await axios.put(
          `${API_BASE_URL}/kakao/${editingItem.id}`,
          requestData,
        );
        if (response.data.code === 200) {
          message.success(
            intl.formatMessage({ id: 'pages.kakao.updateSuccess' }),
          );
          fetchKakaoServices();
        } else {
          message.error(
            `${intl.formatMessage({ id: 'pages.kakao.updateError' })}: ${response.data.message}`,
          );
        }
      } else {
        const response = await axios.post(`${API_BASE_URL}/kakao`, requestData);
        if (response.data.code === 200) {
          message.success(intl.formatMessage({ id: 'pages.kakao.addSuccess' }));
          fetchKakaoServices();
        } else {
          message.error(
            `${intl.formatMessage({ id: 'pages.kakao.addError' })}: ${response.data.message}`,
          );
        }
      }
      setIsModalVisible(false);
    } catch (errorInfo) {
      console.log('Failed:', errorInfo);
    }
  };

  const handleCancel = () => {
    setIsModalVisible(false);
  };

  // 验证域名格式
  const validateDomains = (_: any, value: string) => {
    if (!value) {
      return Promise.resolve();
    }

    const domains = value
      .split('\n')
      .map((domain) => domain.trim())
      .filter((domain) => domain !== '');

    if (domains.length > 5000) {
      return Promise.reject(new Error('域名数量不能超过5000个'));
    }

    // 允许 kakao.com 主域名和任何子域名（如 sub.kakao.com, sub.sub.kakao.com）
    const kakaoDomainRegex =
      /^https?:\/\/([a-zA-Z0-9.-]*\.)?kakao\.com(\/.*)?$/;

    for (const domain of domains) {
      if (!kakaoDomainRegex.test(domain)) {
        return Promise.reject(
          new Error(
            intl.formatMessage({ id: 'pages.kakao.domainsInvalid' }) +
              `: ${domain}`,
          ),
        );
      }
    }

    return Promise.resolve();
  };

  const columns = [
    {
      title: intl.formatMessage({ id: 'pages.kakao.name' }),
      dataIndex: 'name',
      key: 'name',
      ellipsis: true,
      render: (text: string) => (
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
      title: intl.formatMessage({ id: 'pages.kakao.rule' }),
      dataIndex: 'accessRule',
      key: 'accessRule',
      width: 120,
      align: 'center',
      render: (rule: string) => (
        <Tag color={rule === 'order' ? 'blue' : 'green'}>
          {rule === 'order'
            ? intl.formatMessage({ id: 'pages.kakao.ruleOrder' })
            : intl.formatMessage({ id: 'pages.kakao.ruleRandom' })}
        </Tag>
      ),
      filters: [
        {
          text: intl.formatMessage({ id: 'pages.kakao.ruleOrder' }),
          value: 'order',
        },
        {
          text: intl.formatMessage({ id: 'pages.kakao.ruleRandom' }),
          value: 'random',
        },
      ],
      onFilter: (value: any, record: KakaoService) =>
        record.accessRule === value,
    },
    {
      title: intl.formatMessage({ id: 'pages.kakao.lockIP' }),
      dataIndex: 'lockIP',
      key: 'lockIP',
      width: 80,
      align: 'center',
      render: (lockIP: boolean) =>
        lockIP ? (
          <LockOutlined style={{ color: '#ff4d4f', fontSize: '16px' }} />
        ) : (
          <UnlockOutlined style={{ color: '#52c41a', fontSize: '16px' }} />
        ),
      filters: [
        { text: intl.formatMessage({ id: 'pages.kakao.locked' }), value: true },
        {
          text: intl.formatMessage({ id: 'pages.kakao.unlocked' }),
          value: false,
        },
      ],
      onFilter: (value: any, record: KakaoService) => record.lockIP === value,
    },
    {
      title: intl.formatMessage({ id: 'pages.kakao.status' }),
      dataIndex: 'status',
      key: 'status',
      width: 100,
      align: 'center',
      render: (status: boolean) => (
        <Tag color={status ? 'green' : 'red'}>
          {status
            ? intl.formatMessage({ id: 'pages.kakao.enabled' })
            : intl.formatMessage({ id: 'pages.kakao.disabled' })}
        </Tag>
      ),
      filters: [
        {
          text: intl.formatMessage({ id: 'pages.kakao.enabled' }),
          value: true,
        },
        {
          text: intl.formatMessage({ id: 'pages.kakao.disabled' }),
          value: false,
        },
      ],
      onFilter: (value: any, record: KakaoService) => record.status === value,
    },
    {
      title: intl.formatMessage({ id: 'pages.kakao.createdAt' }),
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 160,
      sorter: (a: KakaoService, b: KakaoService) =>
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
      title: intl.formatMessage({ id: 'pages.kakao.actions' }),
      key: 'actions',
      width: 150,
      align: 'center',
      render: (_: any, record: KakaoService) => {
        const menuItems = [
          {
            key: 'stats',
            label: '访问统计',
            icon: <LineChartOutlined />,
            onClick: () => {
              setStatsServiceId(record.id);
              setStatsServiceName(record.name);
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
            label: intl.formatMessage({ id: 'pages.kakao.edit' }),
            icon: <EditOutlined />,
            onClick: () => handleEdit(record),
          },
          {
            key: 'delete',
            label: intl.formatMessage({ id: 'pages.kakao.delete' }),
            icon: <DeleteOutlined />,
            danger: true,
            onClick: () => {
              Modal.confirm({
                title: intl.formatMessage({ id: 'pages.kakao.deleteConfirm' }),
                content: intl.formatMessage({
                  id: 'pages.kakao.deleteConfirm',
                }),
                okText: intl.formatMessage({ id: 'pages.kakao.yes' }),
                cancelText: intl.formatMessage({ id: 'pages.kakao.no' }),
                onOk: () => handleDelete(record.id),
              });
            },
          },
        ];

        return (
          <Space>
            <Tooltip
              title={
                record.shortCode
                  ? intl.formatMessage({ id: 'pages.kakao.copy' })
                  : '请重新创建服务以生成短链'
              }
            >
              <Button
                icon={<CopyOutlined />}
                size="small"
                onClick={() => handleCopy(record)}
                disabled={!record.shortCode}
              >
                {intl.formatMessage({ id: 'pages.kakao.copy' })}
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
      subTitle={intl.formatMessage({ id: 'pages.kakao.subtitle' })}
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          onClick={fetchKakaoServices}
          loading={loading}
        >
          {intl.formatMessage({ id: 'pages.kakao.refresh' })}
        </Button>,
      ]}
    >
      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            {intl.formatMessage({ id: 'pages.kakao.addLink' })}
          </Button>
        </Space>

        <Table
          dataSource={data}
          columns={columns}
          rowKey="id"
          loading={loading}
          size="small"
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) =>
              intl.formatMessage({ id: 'pages.kakao.totalRecords' }, { total }),
            pageSizeOptions: ['10', '20', '50', '100'],
            defaultPageSize: 10,
          }}
        />

        <Modal
          title={
            editingItem
              ? intl.formatMessage({ id: 'pages.kakao.editTitle' })
              : intl.formatMessage({ id: 'pages.kakao.addTitle' })
          }
          open={isModalVisible}
          onOk={handleOk}
          onCancel={handleCancel}
          width={800}
          destroyOnHidden
        >
          <Form form={form} layout="vertical">
            <Form.Item
              name="name"
              label={intl.formatMessage({ id: 'pages.kakao.serviceName' })}
              rules={[
                {
                  required: true,
                  message: intl.formatMessage({
                    id: 'pages.kakao.serviceNameRequired',
                  }),
                },
              ]}
            >
              <Input
                placeholder={intl.formatMessage({
                  id: 'pages.kakao.serviceNamePlaceholder',
                })}
              />
            </Form.Item>

            <Form.Item
              name="domains"
              label={intl.formatMessage({ id: 'pages.kakao.domains' })}
              rules={[
                {
                  required: true,
                  message: intl.formatMessage({
                    id: 'pages.kakao.domainsRequired',
                  }),
                },
                { validator: validateDomains },
              ]}
              extra={
                <span>
                  {intl.formatMessage({ id: 'pages.kakao.configuredCount' })}{' '}
                  <Text type="warning">
                    {form
                      .getFieldValue('domains')
                      ?.split('\n')
                      .filter((d: string) => d.trim()).length || 0}
                  </Text>{' '}
                  {intl.formatMessage({ id: 'pages.kakao.configuredLinks' })}
                </span>
              }
            >
              <TextArea
                rows={6}
                placeholder={intl.formatMessage({
                  id: 'pages.kakao.domainsPlaceholder',
                })}
                onChange={(e) => {
                  // 强制更新以显示链接数量
                  form.setFieldsValue({ domains: e.target.value });
                }}
              />
            </Form.Item>

            <Form.Item
              name="accessRule"
              label={intl.formatMessage({ id: 'pages.kakao.accessRule' })}
              rules={[
                {
                  required: true,
                  message: intl.formatMessage({
                    id: 'pages.kakao.accessRuleRequired',
                  }),
                },
              ]}
              initialValue="order"
            >
              <Select
                placeholder={intl.formatMessage({
                  id: 'pages.kakao.accessRulePlaceholder',
                })}
              >
                <Select.Option value="order">
                  {intl.formatMessage({ id: 'pages.kakao.accessRuleOrder' })}
                </Select.Option>
                <Select.Option value="random">
                  {intl.formatMessage({ id: 'pages.kakao.accessRuleRandom' })}
                </Select.Option>
              </Select>
            </Form.Item>

            <Form.Item
              name="lockIP"
              label={intl.formatMessage({ id: 'pages.kakao.lockIP' })}
              valuePropName="checked"
            >
              <Switch
                checkedChildren={intl.formatMessage({
                  id: 'pages.kakao.locked',
                })}
                unCheckedChildren={intl.formatMessage({
                  id: 'pages.kakao.unlocked',
                })}
              />
            </Form.Item>

            <Form.Item
              name="status"
              label={intl.formatMessage({ id: 'pages.kakao.status' })}
              valuePropName="checked"
              initialValue={true}
            >
              <Switch
                checkedChildren={intl.formatMessage({
                  id: 'pages.kakao.enabled',
                })}
                unCheckedChildren={intl.formatMessage({
                  id: 'pages.kakao.disabled',
                })}
              />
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
            rowKey={(record) => `${record.serviceId}-${record.url}`}
            columns={[
              {
                title: '客服链接',
                dataIndex: 'url',
                key: 'url',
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
                render: (_, record: KakaoLinkDetail) => (
                  <Space size="small">
                    <Button
                      size="small"
                      type={record.status ? 'default' : 'primary'}
                      onClick={() =>
                        handleToggleLinkStatus(
                          record.serviceId,
                          record.url,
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
                          record.url,
                          record.remark,
                        )
                      }
                    >
                      设置备注
                    </Button>
                    <Button
                      size="small"
                      onClick={() =>
                        handleEditLinkContent(record.serviceId, record.url)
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
      </Card>
    </PageContainer>
  );
};

export default KakaoList;

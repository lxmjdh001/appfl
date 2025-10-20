import {
  AppstoreOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import {
  Button,
  Card,
  Form,
  Input,
  Modal,
  message,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
} from 'antd';
import axios from 'axios';
import React, { useEffect, useState } from 'react';

// 菜单图标选项
const iconOptions = [
  { label: '用户 (user)', value: 'user' },
  { label: '设置 (setting)', value: 'setting' },
  { label: '表格 (table)', value: 'table' },
  { label: '皇冠 (crown)', value: 'crown' },
  { label: '笑脸 (smile)', value: 'smile' },
  { label: '商店 (shop)', value: 'shop' },
  { label: '文件 (file)', value: 'file' },
  { label: '文件夹 (folder)', value: 'folder' },
  { label: '仪表盘 (dashboard)', value: 'dashboard' },
  { label: '图表 (bar-chart)', value: 'bar-chart' },
  { label: '团队 (team)', value: 'team' },
  { label: '安全 (safety)', value: 'safety' },
  { label: '钱包 (wallet)', value: 'wallet' },
  { label: '礼物 (gift)', value: 'gift' },
  { label: '消息 (message)', value: 'message' },
  { label: '全球 (global)', value: 'global' },
];

// 路由路径选项
const pathOptions = [
  { label: '欢迎页面 - /welcome', value: '/welcome' },
  { label: '系统管理 - /system', value: '/system' },
  { label: '菜单管理 - /system/menu', value: '/system/menu' },
  { label: '用户管理 - /system/user', value: '/system/user' },
  { label: '网站配置 - /system/site-config', value: '/system/site-config' },
  { label: '海外分流 - /overseas', value: '/overseas' },
  { label: 'KakaoTalk - /overseas/kakao', value: '/overseas/kakao' },
  { label: 'WhatsApp - /overseas/whatsapp', value: '/overseas/whatsapp' },
  { label: 'Line - /overseas/line', value: '/overseas/line' },
  { label: 'Telegram - /overseas/tg', value: '/overseas/tg' },
  { label: '用户登录 - /user/login', value: '/user/login' },
];

// 组件路径选项
const componentOptions = [
  { label: '欢迎页面 - ./Welcome', value: './Welcome' },
  { label: '菜单管理 - ./System/Menu', value: './System/Menu' },
  { label: '用户管理 - ./System/User', value: './System/User' },
  { label: '网站配置 - ./System/SiteConfig', value: './System/SiteConfig' },
  { label: 'KakaoTalk - ./Overseas/Kakao', value: './Overseas/Kakao' },
  { label: 'WhatsApp - ./Overseas/WhatsApp', value: './Overseas/WhatsApp' },
  { label: 'Line - ./Overseas/Line', value: './Overseas/Line' },
  { label: 'Telegram - ./Overseas/TG', value: './Overseas/TG' },
  { label: '用户登录 - ./user/login', value: './user/login' },
  { label: '404页面 - 404', value: '404' },
];

interface MenuType {
  id: number;
  name: string;
  path: string;
  icon?: string;
  component?: string;
  parentId?: number;
  sort: number;
  status: boolean;
  access?: string;
  description?: string;
  createdAt: string;
  updatedAt: string;
  children?: MenuType[];
}

const MenuManagement: React.FC = () => {
  const [isModalVisible, setIsModalVisible] = useState(false);
  const [editingMenu, setEditingMenu] = useState<MenuType | null>(null);
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [menuData, setMenuData] = useState<MenuType[]>([]);

  // API 基础配置
  const API_BASE_URL = 'http://localhost:9000/api/v1';

  // 获取菜单列表
  const fetchMenus = async () => {
    setLoading(true);
    try {
      const response = await axios.get(`${API_BASE_URL}/menus`);
      if (response.data.code === 200) {
        setMenuData(response.data.data);
      } else {
        message.error('获取菜单列表失败');
      }
    } catch (error) {
      console.error('获取菜单列表失败:', error);
      message.error('获取菜单列表失败');
    } finally {
      setLoading(false);
    }
  };

  // 组件挂载时获取数据
  useEffect(() => {
    fetchMenus();
  }, []);

  // 新增菜单
  const handleAdd = () => {
    setEditingMenu(null);
    form.resetFields();
    setIsModalVisible(true);
  };

  // 编辑菜单
  const handleEdit = (record: MenuType) => {
    setEditingMenu(record);
    form.setFieldsValue({
      ...record,
      status: record.status,
    });
    setIsModalVisible(true);
  };

  // 删除菜单
  const handleDelete = async (id: number) => {
    try {
      const response = await axios.delete(`${API_BASE_URL}/menus/${id}`);
      if (response.data.code === 200) {
        message.success('删除成功');
        fetchMenus(); // 重新获取数据
      } else {
        message.error(response.data.error || '删除失败');
      }
    } catch (error: any) {
      console.error('删除菜单失败:', error);
      const errorMsg = error.response?.data?.error || '删除失败';
      message.error(errorMsg);
    }
  };

  // 保存菜单
  const handleOk = async () => {
    try {
      const values = await form.validateFields();

      if (editingMenu) {
        // 更新菜单
        const response = await axios.put(
          `${API_BASE_URL}/menus/${editingMenu.id}`,
          values,
        );
        if (response.data.code === 200) {
          message.success('更新成功');
          setIsModalVisible(false);
          fetchMenus(); // 重新获取数据
        } else {
          message.error(response.data.error || '更新失败');
        }
      } else {
        // 创建菜单
        const response = await axios.post(`${API_BASE_URL}/menus`, values);
        if (response.data.code === 200) {
          message.success('创建成功');
          setIsModalVisible(false);
          fetchMenus(); // 重新获取数据
        } else {
          message.error(response.data.error || '创建失败');
        }
      }
    } catch (error: any) {
      console.error('保存菜单失败:', error);
      const errorMsg = error.response?.data?.error || '保存失败';
      message.error(errorMsg);
    }
  };

  // 取消
  const handleCancel = () => {
    setIsModalVisible(false);
  };

  // 获取所有菜单（用于父菜单选择）
  const getAllMenus = (menus: MenuType[]): MenuType[] => {
    let allMenus: MenuType[] = [];
    menus.forEach((menu) => {
      allMenus.push(menu);
      if (menu.children && menu.children.length > 0) {
        allMenus = allMenus.concat(getAllMenus(menu.children));
      }
    });
    return allMenus;
  };

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '菜单名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '路由路径',
      dataIndex: 'path',
      key: 'path',
    },
    {
      title: '图标',
      dataIndex: 'icon',
      key: 'icon',
      render: (icon: string) => (icon ? <Tag color="blue">{icon}</Tag> : '-'),
    },
    {
      title: '组件路径',
      dataIndex: 'component',
      key: 'component',
      render: (component: string) => component || '-',
    },
    {
      title: '排序',
      dataIndex: 'sort',
      key: 'sort',
      width: 80,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: boolean) => (
        <Tag color={status ? 'green' : 'red'}>{status ? '启用' : '禁用'}</Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      render: (date: string) => new Date(date).toLocaleDateString(),
    },
    {
      title: '操作',
      key: 'actions',
      render: (_: any, record: MenuType) => (
        <Space>
          <Button
            icon={<EditOutlined />}
            size="small"
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          <Popconfirm
            title="确定删除此菜单吗？"
            onConfirm={() => handleDelete(record.id)}
            okText="是"
            cancelText="否"
          >
            <Button icon={<DeleteOutlined />} size="small" danger>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <PageContainer
      header={{
        title: '菜单管理',
        subTitle: '管理系统菜单和路由',
      }}
    >
      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新增菜单
          </Button>
          <Button
            icon={<AppstoreOutlined />}
            onClick={fetchMenus}
            loading={loading}
          >
            刷新
          </Button>
        </Space>

        <Table
          dataSource={getAllMenus(menuData)}
          columns={columns}
          rowKey="id"
          loading={loading}
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条记录`,
          }}
        />

        <Modal
          title={editingMenu ? '编辑菜单' : '新增菜单'}
          open={isModalVisible}
          onOk={handleOk}
          onCancel={handleCancel}
          width={600}
        >
          <Form form={form} layout="vertical">
            <Form.Item
              name="name"
              label="菜单名称"
              rules={[{ required: true, message: '请输入菜单名称' }]}
            >
              <Input placeholder="请输入菜单名称" />
            </Form.Item>

            <Form.Item
              name="path"
              label="路由路径"
              rules={[{ required: true, message: '请选择路由路径' }]}
            >
              <Select
                showSearch
                placeholder="请选择或搜索路由路径"
                optionFilterProp="label"
                filterOption={(input, option) =>
                  (option?.label ?? '')
                    .toLowerCase()
                    .includes(input.toLowerCase())
                }
              >
                {pathOptions.map((option) => (
                  <Select.Option
                    key={option.value}
                    value={option.value}
                    label={option.label}
                  >
                    {option.label}
                  </Select.Option>
                ))}
              </Select>
            </Form.Item>

            <Form.Item name="component" label="组件路径">
              <Select
                showSearch
                placeholder="请选择或搜索组件路径"
                optionFilterProp="label"
                filterOption={(input, option) =>
                  (option?.label ?? '')
                    .toLowerCase()
                    .includes(input.toLowerCase())
                }
                allowClear
              >
                {componentOptions.map((option) => (
                  <Select.Option
                    key={option.value}
                    value={option.value}
                    label={option.label}
                  >
                    {option.label}
                  </Select.Option>
                ))}
              </Select>
            </Form.Item>

            <Form.Item name="icon" label="菜单图标">
              <Select placeholder="请选择图标">
                {iconOptions.map((option) => (
                  <Select.Option key={option.value} value={option.value}>
                    {option.label}
                  </Select.Option>
                ))}
              </Select>
            </Form.Item>

            <Form.Item name="parentId" label="父级菜单">
              <Select placeholder="请选择父级菜单" allowClear>
                {getAllMenus(menuData)
                  .filter((menu) => !editingMenu || menu.id !== editingMenu.id)
                  .map((menu) => (
                    <Select.Option key={menu.id} value={menu.id}>
                      {menu.name}
                    </Select.Option>
                  ))}
              </Select>
            </Form.Item>

            <Form.Item name="sort" label="排序">
              <Input type="number" placeholder="数字越小优先级越高" />
            </Form.Item>

            <Form.Item name="status" label="状态" valuePropName="checked">
              <Select placeholder="请选择状态">
                <Select.Option value={true}>启用</Select.Option>
                <Select.Option value={false}>禁用</Select.Option>
              </Select>
            </Form.Item>

            <Form.Item name="access" label="权限标识">
              <Input placeholder="请输入权限标识" />
            </Form.Item>

            <Form.Item name="description" label="描述">
              <Input.TextArea rows={3} placeholder="请输入菜单描述" />
            </Form.Item>
          </Form>
        </Modal>
      </Card>
    </PageContainer>
  );
};

export default MenuManagement;

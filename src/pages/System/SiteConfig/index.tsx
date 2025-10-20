import { SaveOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { request } from '@umijs/max';
import { Button, Card, Form, Input, message, Space, Spin } from 'antd';
import React, { useEffect, useState } from 'react';

const { TextArea } = Input;

interface SiteConfigType {
  id?: number;
  siteTitle: string;
  seoTitle: string;
  seoDesc: string;
  seoKeywords: string;
}

const SiteConfig: React.FC = () => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  // 加载配置
  const loadConfig = async () => {
    setLoading(true);
    try {
      const response = await request<{
        code: number;
        message: string;
        data: SiteConfigType;
      }>('/api/v1/site-config', {
        method: 'GET',
      });

      if (response.code === 200) {
        form.setFieldsValue(response.data);

        // 动态更新页面标题
        if (response.data.siteTitle) {
          // 更新浏览器标签页标题
          document.title = response.data.seoTitle || response.data.siteTitle;

          // 更新页面上的标题元素（如果有的话）
          const titleElement = document.querySelector(
            '.ant-pro-layout-top .ant-pro-layout-header .ant-pro-layout-header-title',
          );
          if (titleElement) {
            titleElement.textContent = response.data.siteTitle;
          }
        }
      } else {
        message.error(response.message || '加载配置失败');
      }
    } catch (error) {
      message.error('加载配置失败，请稍后重试');
      console.error('加载配置失败:', error);
    } finally {
      setLoading(false);
    }
  };

  // 保存配置
  const handleSubmit = async (values: SiteConfigType) => {
    setSubmitting(true);
    try {
      const response = await request<{
        code: number;
        message: string;
        data: SiteConfigType;
      }>('/api/v1/site-config', {
        method: 'PUT',
        data: values,
      });

      if (response.code === 200) {
        message.success('保存成功');
        // 更新表单数据
        form.setFieldsValue(response.data);

        // 重新加载配置并更新页面
        await loadConfig();

        // 提示用户配置已更新
        message.success('配置已更新，页面标题已生效', 3);
      } else {
        message.error(response.message || '保存失败');
      }
    } catch (error) {
      message.error('保存失败，请稍后重试');
      console.error('保存配置失败:', error);
    } finally {
      setSubmitting(false);
    }
  };

  useEffect(() => {
    loadConfig();
  }, []);

  return (
    <PageContainer title="网站配置" subTitle="设置网站标题、SEO信息等">
      <Card>
        <Spin spinning={loading}>
          <Form
            form={form}
            layout="vertical"
            onFinish={handleSubmit}
            style={{ maxWidth: 800 }}
          >
            <Form.Item
              label="网站标题"
              name="siteTitle"
              rules={[{ required: true, message: '请输入网站标题' }]}
              tooltip="显示在右上角的网站名称"
            >
              <Input placeholder="例如：Ant Design Pro" size="large" />
            </Form.Item>

            <Form.Item
              label="SEO标题"
              name="seoTitle"
              rules={[{ required: true, message: '请输入SEO标题' }]}
              tooltip="浏览器标签页显示的标题，用于搜索引擎优化"
            >
              <Input
                placeholder="例如：出海7 - 专业的海外营销工具平台CHUHAI7"
                size="large"
              />
            </Form.Item>

            <Form.Item
              label="SEO描述"
              name="seoDesc"
              rules={[{ required: true, message: '请输入SEO描述' }]}
              tooltip="网站的简短描述，用于搜索引擎结果页展示"
            >
              <TextArea
                placeholder="例如：出海7 CHUHAI7是专业的海外营销工具平台..."
                rows={4}
                showCount
                maxLength={500}
              />
            </Form.Item>

            <Form.Item
              label="SEO关键词"
              name="seoKeywords"
              rules={[{ required: true, message: '请输入SEO关键词' }]}
              tooltip="多个关键词请用英文逗号分隔"
            >
              <TextArea
                placeholder="例如：出海营销,海外营销工具,TikTok广告像素回调..."
                rows={3}
                showCount
                maxLength={500}
              />
            </Form.Item>

            <Form.Item>
              <Space>
                <Button
                  type="primary"
                  htmlType="submit"
                  icon={<SaveOutlined />}
                  loading={submitting}
                  size="large"
                >
                  保存配置
                </Button>
                <Button onClick={() => form.resetFields()} size="large">
                  重置
                </Button>
              </Space>
            </Form.Item>
          </Form>
        </Spin>
      </Card>
    </PageContainer>
  );
};

export default SiteConfig;

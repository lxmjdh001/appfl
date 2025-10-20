import { LinkOutlined, MoonOutlined, SunOutlined } from '@ant-design/icons';
import type { Settings as LayoutSettings } from '@ant-design/pro-components';
import { SettingDrawer } from '@ant-design/pro-components';
import type { RequestConfig, RunTimeLayoutConfig } from '@umijs/max';
import { history, Link } from '@umijs/max';
import { App, Button, Tooltip } from 'antd';
import React, { useState } from 'react';
import { AvatarDropdown, AvatarName, Footer, Question } from '@/components';
import { currentUser as queryCurrentUser } from '@/services/ant-design-pro/api';
import defaultSettings from '../config/defaultSettings';
import { errorConfig } from './requestErrorConfig';
import '@ant-design/v5-patch-for-react-19';

const isDev = process.env.NODE_ENV === 'development';
const isDevOrTest = isDev || process.env.CI;
const loginPath = '/user/login';

/**
 * 获取网站配置
 */
const fetchSiteConfig = async () => {
  try {
    const response = await fetch('/api/v1/site-config');
    const data = await response.json();
    if (data.code === 200) {
      // 更新页面标题和meta标签
      if (data.data.seoTitle) {
        document.title = data.data.seoTitle;
      }
      if (data.data.seoDesc) {
        let metaDesc = document.querySelector('meta[name="description"]');
        if (!metaDesc) {
          metaDesc = document.createElement('meta');
          metaDesc.setAttribute('name', 'description');
          document.head.appendChild(metaDesc);
        }
        metaDesc.setAttribute('content', data.data.seoDesc);
      }
      if (data.data.seoKeywords) {
        let metaKeywords = document.querySelector('meta[name="keywords"]');
        if (!metaKeywords) {
          metaKeywords = document.createElement('meta');
          metaKeywords.setAttribute('name', 'keywords');
          document.head.appendChild(metaKeywords);
        }
        metaKeywords.setAttribute('content', data.data.seoKeywords);
      }
      return data.data;
    }
  } catch (error) {
    console.error('加载网站配置失败:', error);
  }
  return null;
};

/**
 * @see https://umijs.org/docs/api/runtime-config#getinitialstate
 * */
export async function getInitialState(): Promise<{
  settings?: Partial<LayoutSettings>;
  currentUser?: API.CurrentUser;
  loading?: boolean;
  fetchUserInfo?: () => Promise<API.CurrentUser | undefined>;
  siteConfig?: any;
}> {
  const fetchUserInfo = async () => {
    try {
      const msg = await queryCurrentUser({
        skipErrorHandler: true,
      });
      return msg.data;
    } catch (_error) {
      history.push(loginPath);
    }
    return undefined;
  };

  // 加载网站配置
  const siteConfig = await fetchSiteConfig();

  // 合并配置
  const settings = {
    ...defaultSettings,
    title: siteConfig?.siteTitle || defaultSettings.title,
  };

  // 如果不是登录页面，执行
  const { location } = history;
  if (
    ![loginPath, '/user/register', '/user/register-result'].includes(
      location.pathname,
    )
  ) {
    const currentUser = await fetchUserInfo();
    return {
      fetchUserInfo,
      currentUser,
      settings: settings as Partial<LayoutSettings>,
      siteConfig,
    };
  }
  return {
    fetchUserInfo,
    settings: settings as Partial<LayoutSettings>,
    siteConfig,
  };
}

// ProLayout 支持的api https://procomponents.ant.design/components/layout
export const layout: RunTimeLayoutConfig = ({
  initialState,
  setInitialState,
}) => {
  // 主题切换功能
  const handleThemeToggle = () => {
    const currentTheme = initialState?.settings?.navTheme || 'light';
    const newTheme = currentTheme === 'light' ? 'realDark' : 'light';

    setInitialState((preInitialState) => ({
      ...preInitialState,
      settings: {
        ...preInitialState?.settings,
        navTheme: newTheme,
      },
    }));
  };

  const currentTheme = initialState?.settings?.navTheme || 'light';

  return {
    actionsRender: () => [
      <Tooltip
        key="theme"
        title={currentTheme === 'light' ? '切换到深色主题' : '切换到浅色主题'}
      >
        <Button
          type="text"
          icon={currentTheme === 'light' ? <MoonOutlined /> : <SunOutlined />}
          onClick={handleThemeToggle}
          style={{ color: currentTheme === 'light' ? '#000' : '#fff' }}
        />
      </Tooltip>,
      <Question key="doc" />,
    ],
    avatarProps: {
      src: initialState?.currentUser?.avatar,
      title: <AvatarName />,
      render: (_, avatarChildren) => (
        <AvatarDropdown>{avatarChildren}</AvatarDropdown>
      ),
    },
    waterMarkProps: {
      content: 'CHUHAI7.COM',
    },
    footerRender: () => <Footer />,
    onPageChange: () => {
      const { location } = history;
      // 如果没有登录，重定向到 login
      if (!initialState?.currentUser && location.pathname !== loginPath) {
        history.push(loginPath);
      }
    },
    bgLayoutImgList: [
      {
        src: 'https://mdn.alipayobjects.com/yuyan_qk0oxh/afts/img/F6vSTbj8KpYAAAAAAAAAAAAAFl94AQBr',
        top: 0,
        left: 0,
        width: '100%',
        height: '100%',
        opacity: 0.4,
      },
    ],
    links: isDevOrTest
      ? [
          <Link key="openapi" to="/umi/plugin/openapi" target="_blank">
            <LinkOutlined />
            <span>OpenAPI 文档</span>
          </Link>,
        ]
      : [],
    menuHeaderRender: undefined,
    // 自定义 403 页面
    // unAccessible: <div>unAccessible</div>,
    // 增加一个 loading 的状态
    childrenRender: (children) => {
      // if (initialState?.loading) return <PageLoading />;
      return (
        <App>
          {children}
          {isDevOrTest && (
            <SettingDrawer
              disableUrlParams
              enableDarkTheme
              settings={initialState?.settings}
              onSettingChange={(settings) => {
                setInitialState((preInitialState) => ({
                  ...preInitialState,
                  settings,
                }));
              }}
            />
          )}
        </App>
      );
    },
    ...initialState?.settings,
    // 动态设置标题
    title:
      initialState?.siteConfig?.siteTitle ||
      initialState?.settings?.title ||
      'Ant Design Pro',
  };
};

/**
 * @name request 配置，可以配置错误处理
 * 它基于 axios 和 ahooks 的 useRequest 提供了一套统一的网络请求和错误处理方案。
 * @doc https://umijs.org/docs/max/request#配置
 */
export const request: RequestConfig = {
  baseURL: isDev ? 'http://localhost:9000' : 'https://proapi.azurewebsites.net',
  ...errorConfig,
};

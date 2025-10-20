// @ts-ignore
/* eslint-disable */
import { request } from '@umijs/max';

/** 获取当前的用户 GET /api/currentUser */
export async function currentUser(options?: { [key: string]: any }) {
  const response = await request<{code: number, message: string, data: any}>('http://localhost:9000/api/currentUser', {
    method: 'GET',
    headers: {
      // 从 localStorage 获取 token 并添加到请求头
      'Authorization': localStorage.getItem('token') ? `Bearer ${localStorage.getItem('token')}` : '',
    },
    ...(options || {}),
  });
  
  // 后端返回的是 model.UserInfo，需要转换为前端期望的格式
  if (response.data) {
    const userInfo = response.data;
    const currentUser: API.CurrentUser = {
      name: userInfo.nickname || userInfo.username, // 使用 nickname 或 username 作为 name
      avatar: userInfo.avatar,
      userid: userInfo.userid?.toString(),
      email: userInfo.email,
      access: userInfo.role,
    };
    return { data: currentUser };
  }
  
  // 如果后端返回 null，则返回 null
  return { data: null };
}

/** 退出登录接口 POST /api/login/outLogin */
export async function outLogin(options?: { [key: string]: any }) {
  return request<Record<string, any>>('/api/login/outLogin', {
    method: 'POST',
    ...(options || {}),
  });
}

/** 登录接口 POST /api/v1/auth/login */
export async function login(body: API.LoginParams, options?: { [key: string]: any }) {
  const response = await request<{code: number, message: string, data: any}>('http://localhost:9000/api/v1/auth/login', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    data: body,
    ...(options || {}),
  });
  
  // 如果登录成功，保存 token 到 localStorage
  if (response.code === 200 && response.data && response.data.token) {
    localStorage.setItem('token', response.data.token);
  }
  
  // 返回data部分，让前端代码正常工作
  return response.data;
}

/** 此处后端没有提供注释 GET /api/notices */
export async function getNotices(options?: { [key: string]: any }) {
  return request<API.NoticeIconList>('/api/notices', {
    method: 'GET',
    ...(options || {}),
  });
}

/** 获取规则列表 GET /api/rule */
export async function rule(
  params: {
    // query
    /** 当前的页码 */
    current?: number;
    /** 页面的容量 */
    pageSize?: number;
  },
  options?: { [key: string]: any },
) {
  return request<API.RuleList>('/api/rule', {
    method: 'GET',
    params: {
      ...params,
    },
    ...(options || {}),
  });
}

/** 更新规则 PUT /api/rule */
export async function updateRule(options?: { [key: string]: any }) {
  return request<API.RuleListItem>('/api/rule', {
    method: 'POST',
    data: {
      method: 'update',
      ...(options || {}),
    },
  });
}

/** 新建规则 POST /api/rule */
export async function addRule(options?: { [key: string]: any }) {
  return request<API.RuleListItem>('/api/rule', {
    method: 'POST',
    data: {
      method: 'post',
      ...(options || {}),
    },
  });
}

/** 删除规则 DELETE /api/rule */
export async function removeRule(options?: { [key: string]: any }) {
  return request<Record<string, any>>('/api/rule', {
    method: 'POST',
    data: {
      method: 'delete',
      ...(options || {}),
    },
  });
}

import { Layout, Menu, Button, Dropdown, Space } from 'antd';
import { UserOutlined, LogoutOutlined, EditOutlined } from '@ant-design/icons';
import { useNavigate, useLocation } from 'react-router-dom';
import { useState } from 'react';
import type { MenuProps } from 'antd';
import './AppLayout.css';

interface AppLayoutProps {
  children: React.ReactNode;
  onEditToken: () => void;
}

export const AppLayout: React.FC<AppLayoutProps> = ({ children, onEditToken }) => {
  const navigate = useNavigate();
  const location = useLocation();
  const [collapsed, setCollapsed] = useState(false);

  const menuItems: MenuProps['items'] = [
    {
      key: '/',
      icon: <UserOutlined />,
      label: '帐号管理',
    },
    {
      key: '/share',
      icon: <UserOutlined />,
      label: '创建分享',
    },
    {
      key: '/history',
      icon: <UserOutlined />,
      label: '分享历史',
    },
  ];

  const userMenuItems: MenuProps['items'] = [
    {
      key: 'edit-token',
      icon: <EditOutlined />,
      label: '修改 Token',
      onClick: onEditToken,
    },
    {
      type: 'divider',
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: () => {
        localStorage.removeItem('cloudlink_token');
        window.location.reload();
      },
    },
  ];

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Layout.Sider
        collapsed={collapsed}
        onCollapse={setCollapsed}
        theme="light"
        style={{
          background: '#fff',
          borderRight: '1px solid #f0f0f0',
        }}
      >
        <div
          style={{
            padding: '16px',
            textAlign: 'center',
            borderBottom: '1px solid #f0f0f0',
            fontWeight: 600,
            fontSize: '16px',
            color: '#1890ff',
          }}
        >
          {!collapsed && 'CloudLink'}
        </div>
        <Menu
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          onClick={(e) => navigate(e.key)}
          style={{ border: 'none' }}
        />
      </Layout.Sider>

      <Layout>
        <Layout.Header
          style={{
            background: '#fff',
            borderBottom: '1px solid #f0f0f0',
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            paddingRight: '24px',
          }}
        >
          <div style={{ fontSize: '18px', fontWeight: 600, color: '#1890ff' }}>
            CloudLink
          </div>
          <Space>
            <Dropdown menu={{ items: userMenuItems }} trigger={['click']}>
              <Button type="text" icon={<UserOutlined />}>
                用户
              </Button>
            </Dropdown>
          </Space>
        </Layout.Header>

        <Layout.Content
          style={{
            padding: '24px',
            background: '#fafafa',
          }}
        >
          {children}
        </Layout.Content>
      </Layout>
    </Layout>
  );
};

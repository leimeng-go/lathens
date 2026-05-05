import { useState } from 'react'
import { Layout, Menu, Typography, theme, ConfigProvider, Button } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import enUS from 'antd/locale/en_US'
import { useTranslation } from 'react-i18next'
import {
  InboxOutlined,
  HomeOutlined,
  SettingOutlined,
  MonitorOutlined,
  FileTextOutlined,
  GlobalOutlined,
  CloudDownloadOutlined,
  CloudUploadOutlined
} from '@ant-design/icons'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'

const { Header, Sider, Content } = Layout
const { Title } = Typography

function AppLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const navigate = useNavigate()
  const location = useLocation()
  const { i18n, t } = useTranslation()
  const {
    token: { colorBgContainer, borderRadiusLG },
  } = theme.useToken()

  const isZh = i18n.language.startsWith('zh')
  const locale = isZh ? zhCN : enUS

  const menuItems = [
    {
      key: '/',
      icon: <HomeOutlined />,
      label: t('menu.home'),
    },
    {
      key: '/catalog',
      icon: <InboxOutlined />,
      label: t('menu.catalog'),
    },
    {
      key: '/import',
      icon: <CloudUploadOutlined />,
      label: t('menu.import'),
    },
    {
      key: '/proxy-download',
      icon: <CloudDownloadOutlined />,
      label: t('menu.proxyDownload'),
    },
    {
      key: '/system',
      icon: <MonitorOutlined />,
      label: t('menu.system'),
    },
    {
      key: '/logs',
      icon: <FileTextOutlined />,
      label: t('menu.logs'),
    },
    {
      key: '/config',
      icon: <SettingOutlined />,
      label: t('menu.config'),
    },
  ]

  const toggleLanguage = () => {
    const newLang = isZh ? 'en' : 'zh'
    i18n.changeLanguage(newLang)
  }

  return (
    <ConfigProvider locale={locale}>
      <Layout style={{ minHeight: '100vh' }}>
        <Sider 
          collapsible 
          collapsed={collapsed} 
          onCollapse={setCollapsed}
          theme="light"
          style={{
            borderRight: '1px solid #f0f0f0',
            boxShadow: '2px 0 8px rgba(0,0,0,0.05)',
          }}
        >
          <div style={{ 
            height: 64, 
            display: 'flex', 
            alignItems: 'center', 
            justifyContent: collapsed ? 'center' : 'flex-start',
            padding: collapsed ? '0 12px' : '0 16px',
            borderBottom: '1px solid #f0f0f0',
          }}>
            <InboxOutlined style={{ fontSize: 28, color: '#667eea' }} />
            {!collapsed && (
              <Title level={4} style={{ margin: '0 0 0 12px', color: '#667eea' }}>
                Athens
              </Title>
            )}
          </div>
          <Menu
            theme="light"
            mode="inline"
            selectedKeys={[location.pathname]}
            items={menuItems}
            onClick={({ key }) => navigate(key)}
            style={{ borderRight: 'none', marginTop: 8 }}
          />
        </Sider>
        
        <Layout>
          <Header
            style={{
              padding: '0 24px',
              background: colorBgContainer,
              borderBottom: '1px solid #f0f0f0',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
            }}
          >
            <Title level={4} style={{ margin: 0 }}>
              {menuItems.find(item => item.key === location.pathname)?.label || 'Athens'}
            </Title>
            <Button
              type="text"
              icon={<GlobalOutlined />}
              onClick={toggleLanguage}
            >
              {isZh ? 'EN' : '中文'}
            </Button>
          </Header>
          
          <Content
            style={{
              margin: '24px 16px',
              padding: 24,
              minHeight: 280,
              background: colorBgContainer,
              borderRadius: borderRadiusLG,
            }}
          >
            <Outlet />
          </Content>
        </Layout>
      </Layout>
    </ConfigProvider>
  )
}

export default AppLayout

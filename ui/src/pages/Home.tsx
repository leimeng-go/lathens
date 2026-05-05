import { Card, Row, Col, Typography, Statistic, Button, Space } from 'antd'
import { 
  RocketOutlined, 
  SafetyOutlined, 
  ThunderboltOutlined,
  CloudServerOutlined,
  GlobalOutlined,
  InboxOutlined,
  ArrowRightOutlined,
  GithubOutlined
} from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'

const { Title, Paragraph, Text } = Typography

function Home() {
  const navigate = useNavigate()
  const { t } = useTranslation()

  const features = [
    {
      icon: <RocketOutlined style={{ fontSize: 32, color: '#1890ff' }} />,
      title: t('home.featureList.fastCaching.title'),
      description: t('home.featureList.fastCaching.desc'),
    },
    {
      icon: <SafetyOutlined style={{ fontSize: 32, color: '#52c41a' }} />,
      title: t('home.featureList.secureStorage.title'),
      description: t('home.featureList.secureStorage.desc'),
    },
    {
      icon: <ThunderboltOutlined style={{ fontSize: 32, color: '#722ed1' }} />,
      title: t('home.featureList.asyncDownloads.title'),
      description: t('home.featureList.asyncDownloads.desc'),
    },
    {
      icon: <CloudServerOutlined style={{ fontSize: 32, color: '#fa8c16' }} />,
      title: t('home.featureList.highAvailability.title'),
      description: t('home.featureList.highAvailability.desc'),
    },
    {
      icon: <GlobalOutlined style={{ fontSize: 32, color: '#13c2c2' }} />,
      title: t('home.featureList.protocolSupport.title'),
      description: t('home.featureList.protocolSupport.desc'),
    },
    {
      icon: <InboxOutlined style={{ fontSize: 32, color: '#eb2f96' }} />,
      title: t('home.featureList.webDashboard.title'),
      description: t('home.featureList.webDashboard.desc'),
    },
  ]

  return (
    <div>
      {/* Welcome Banner */}
      <Card
        style={{
          marginBottom: 24,
          background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
          border: 'none',
          borderRadius: 8,
        }}
      >
        <Row justify="space-between" align="middle">
          <Col>
            <Title level={3} style={{ color: '#fff', margin: 0 }}>
              {t('home.welcome')}
            </Title>
            <Paragraph style={{ color: 'rgba(255,255,255,0.9)', fontSize: 16, margin: '8px 0 0' }}>
              {t('home.subtitle')}
            </Paragraph>
          </Col>
          <Col>
            <Space>
              <Button
                type="default"
                size="large"
                onClick={() => navigate('/catalog')}
              >
                {t('home.browseModules')} <ArrowRightOutlined />
              </Button>
              <Button
                type="primary"
                size="large"
                ghost
                href="https://github.com/gomods/athens"
                target="_blank"
              >
                <GithubOutlined /> GitHub
              </Button>
            </Space>
          </Col>
        </Row>
      </Card>

      {/* Stats */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title={t('home.stats.storageBackends')} value={8} suffix="+" />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title={t('home.stats.downloadModes')} value={7} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title={t('home.stats.protocolSupport')} value={100} suffix="%" />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic 
              title={t('home.stats.openSource')} 
              value={0} 
              prefix="¥" 
              valueStyle={{ color: '#52c41a' }} 
            />
          </Card>
        </Col>
      </Row>

      {/* Features */}
      <Title level={4} style={{ marginBottom: 16 }}>{t('home.features')}</Title>
      <Row gutter={[16, 16]}>
        {features.map((feature, index) => (
          <Col xs={24} sm={12} lg={8} key={index}>
            <Card hoverable style={{ height: '100%' }}>
              <div style={{ marginBottom: 12 }}>{feature.icon}</div>
              <Title level={5} style={{ marginBottom: 8 }}>
                {feature.title}
              </Title>
              <Text type="secondary">{feature.description}</Text>
            </Card>
          </Col>
        ))}
      </Row>

      {/* Quick Start */}
      <Title level={4} style={{ marginTop: 32, marginBottom: 16 }}>{t('home.quickStart')}</Title>
      <Card style={{ background: '#f5f5f5', borderRadius: 8 }}>
        <Paragraph>
          <Text strong>{t('home.setGoproxy')}</Text>
        </Paragraph>
        <pre style={{ background: '#282c34', color: '#abb2bf', padding: 12, borderRadius: 6, overflow: 'auto' }}>
          <code>export GOPROXY=http://localhost:3000</code>
        </pre>
        <Paragraph style={{ marginTop: 16 }}>
          <Text strong>{t('home.useInProject')}</Text>
        </Paragraph>
        <pre style={{ background: '#282c34', color: '#abb2bf', padding: 12, borderRadius: 6, overflow: 'auto' }}>
          <code>go mod tidy</code>
        </pre>
      </Card>
    </div>
  )
}

export default Home

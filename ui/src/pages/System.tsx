import { Card, Row, Col, Descriptions, Tag, Typography, Spin, Statistic, Progress, Button } from 'antd'
import { 
  CloudServerOutlined, 
  ThunderboltOutlined, 
  DatabaseOutlined,
  ClockCircleOutlined,
  CheckCircleOutlined,
  HddOutlined,
  ApiOutlined,
  PlayCircleOutlined,
  PauseCircleOutlined
} from '@ant-design/icons'
import { useState, useEffect, useRef, useCallback } from 'react'
import { useTranslation } from 'react-i18next'

const { Title, Text } = Typography

interface SystemInfo {
  status: string
  uptime: string
  uptimeSeconds: number
  version: string
  goVersion: string
  osArch: string
  memoryUsage: string
  memoryPercent: number
  goRoutines: number
  cpuUsage: number
}

function System() {
  const { t } = useTranslation()
  const [loading, setLoading] = useState(true)
  const [systemInfo, setSystemInfo] = useState<SystemInfo | null>(null)
  const [isStreaming, setIsStreaming] = useState(false)
  const eventSourceRef = useRef<EventSource | null>(null)

  // 启动 SSE 实时监控
  const startStream = useCallback(() => {
    // 关闭已有连接
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
    }

    const es = new EventSource('/api/system/stream')
    eventSourceRef.current = es

    es.onmessage = (event) => {
      try {
        const data: SystemInfo = JSON.parse(event.data)
        setSystemInfo(data)
        setLoading(false)
      } catch (err) {
        console.error('Failed to parse SSE data:', err)
      }
    }

    es.onerror = () => {
      // 连接错误时，EventSource 会自动重连
      console.warn('SSE connection error, will auto-reconnect')
    }

    setIsStreaming(true)
  }, [])

  // 停止 SSE 实时监控
  const stopStream = useCallback(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
      eventSourceRef.current = null
    }
    setIsStreaming(false)
  }, [])

  // 切换流状态
  const toggleStream = () => {
    if (isStreaming) {
      stopStream()
    } else {
      startStream()
    }
  }

  useEffect(() => {
    // 组件挂载时自动启动 SSE
    startStream()

    // 组件卸载时关闭 SSE 连接
    return () => {
      stopStream()
    }
  }, [startStream, stopStream])

  if (loading) {
    return <Spin size="large" />
  }

  if (!systemInfo) {
    return null
  }

  return (
    <div>
      <Row justify="space-between" align="middle" style={{ marginBottom: 24 }}>
        <Title level={4} style={{ margin: 0 }}>
          <CloudServerOutlined /> {t('system.title')}
        </Title>
        <div>
          <Button
            type={isStreaming ? 'default' : 'primary'}
            icon={isStreaming ? <PauseCircleOutlined /> : <PlayCircleOutlined />}
            onClick={toggleStream}
            style={{ marginRight: 12 }}
          >
            {isStreaming ? t('system.labels.stopStream') : t('system.labels.startStream')}
          </Button>
          <Tag 
            color={systemInfo.status === 'healthy' ? 'success' : 'error'} 
            icon={<CheckCircleOutlined />}
            style={{ fontSize: 14, padding: '4px 12px' }}
          >
            {systemInfo.status}
          </Tag>
        </div>
      </Row>

      {/* 运行状态统计 */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('system.labels.uptime')}
              value={systemInfo.uptime}
              prefix={<ClockCircleOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('system.labels.goRoutines')}
              value={systemInfo.goRoutines}
              prefix={<ThunderboltOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('system.labels.memoryUsage')}
              value={systemInfo.memoryUsage}
              prefix={<HddOutlined />}
              valueStyle={{ color: '#fa8c16' }}
            />
            <div style={{ marginTop: 8 }}>
              <Progress 
                percent={Math.round(systemInfo.memoryPercent)} 
                size="small" 
                status={systemInfo.memoryPercent > 80 ? 'exception' : 'active'}
              />
            </div>
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('system.labels.cpuUsage')}
              value={systemInfo.cpuUsage.toFixed(2)}
              suffix="%"
              prefix={<ApiOutlined />}
              valueStyle={{ color: systemInfo.cpuUsage > 80 ? '#ff4d4f' : '#52c41a' }}
            />
            <div style={{ marginTop: 8 }}>
              <Progress 
                percent={Math.round(systemInfo.cpuUsage)} 
                size="small" 
                status={systemInfo.cpuUsage > 80 ? 'exception' : 'active'}
                strokeColor={systemInfo.cpuUsage > 80 ? '#ff4d4f' : '#52c41a'}
              />
            </div>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]}>
        {/* 版本信息 */}
        <Col xs={24} lg={12}>
          <Card title={t('system.versionInfo')}>
            <Descriptions column={1} bordered>
              <Descriptions.Item label={t('system.labels.version')}>
                <Tag color="blue">{systemInfo.version || 'N/A'}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.goVersion')}>
                {systemInfo.goVersion || 'N/A'}
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.osArch')}>
                {systemInfo.osArch || 'N/A'}
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.status')}>
                <Tag color="green" icon={<CheckCircleOutlined />}>
                  {systemInfo.status || 'healthy'}
                </Tag>
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>

        {/* 运行时信息 */}
        <Col xs={24} lg={12}>
          <Card title={t('system.runtimeInfo')}>
            <Descriptions column={1} bordered>
              <Descriptions.Item label={t('system.labels.uptime')}>
                <ClockCircleOutlined /> {systemInfo.uptime}
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.goRoutines')}>
                <ThunderboltOutlined /> {systemInfo.goRoutines}
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.memoryUsage')}>
                <HddOutlined /> {systemInfo.memoryUsage}
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.cpuUsage')}>
                <ApiOutlined /> {systemInfo.cpuUsage.toFixed(2)}%
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>

        {/* 存储后端 */}
        <Col xs={24} lg={12}>
          <Card title={t('system.storageBackend')}>
            <Descriptions column={1} bordered>
              <Descriptions.Item label={t('system.labels.type')}>
                <DatabaseOutlined /> MongoDB
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.status')}>
                <Tag color="green" icon={<CheckCircleOutlined />}>
                  {t('system.status.connected')}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.url')}>
                <Text code>mongodb://127.0.0.1:27017</Text>
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.database')}>
                athens
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>

        {/* 下载配置 */}
        <Col xs={24} lg={12}>
          <Card title={t('system.downloadSettings')}>
            <Descriptions column={1} bordered>
              <Descriptions.Item label={t('system.labels.mode')}>
                <ThunderboltOutlined /> async_redirect
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.networkMode')}>
                strict
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.workers')}>
                <ThunderboltOutlined /> 10
              </Descriptions.Item>
              <Descriptions.Item label={t('system.labels.timeout')}>
                <ClockCircleOutlined /> 300s
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default System

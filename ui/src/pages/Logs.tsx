import { Card, Typography, Tag, Space, Button, Select, Row } from 'antd'
import { 
  FileTextOutlined, 
  PlayCircleOutlined,
  PauseCircleOutlined
} from '@ant-design/icons'
import { useState, useEffect, useRef, useCallback } from 'react'
import { useTranslation } from 'react-i18next'

const { Title } = Typography

interface LogEntry {
  timestamp: string
  level: string
  message: string
  fields?: Record<string, any>
}

const levelColors: Record<string, string> = {
  debug: 'blue',
  info: 'green',
  warn: 'orange',
  warning: 'orange',
  error: 'red',
  fatal: 'red',
  panic: 'red',
}

function Logs() {
  const { t } = useTranslation()
  const [logs, setLogs] = useState<LogEntry[]>([])
  const [autoRefresh, setAutoRefresh] = useState(true)
  const [levelFilter, setLevelFilter] = useState<string>('all')
  const [maxLines, setMaxLines] = useState(200)
  const logsEndRef = useRef<HTMLDivElement>(null)
  const eventSourceRef = useRef<EventSource | null>(null)

  // 启动 SSE 日志流
  const startStream = useCallback(async () => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
    }

    // 先获取历史日志
    try {
      const res = await fetch('/api/logs/stream?limit=100')
      if (res.ok) {
        const historyLogs: LogEntry[] = await res.json()
        setLogs(historyLogs)
      }
    } catch (err) {
      console.error('Failed to fetch history logs:', err)
    }

    // 然后建立 SSE 连接接收新日志
    const es = new EventSource('/api/logs/stream')
    eventSourceRef.current = es

    es.onmessage = (event) => {
      try {
        const entry: LogEntry = JSON.parse(event.data)
        setLogs(prev => {
          const updated = [...prev, entry]
          // 保持最大行数限制
          if (updated.length > maxLines) {
            return updated.slice(updated.length - maxLines)
          }
          return updated
        })
      } catch (err) {
        console.error('Failed to parse SSE log:', err)
      }
    }

    es.onerror = () => {
      console.warn('SSE log connection error, will auto-reconnect')
    }
  }, [maxLines])

  // 停止 SSE 日志流
  const stopStream = useCallback(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
      eventSourceRef.current = null
    }
  }, [])

  // 自动刷新状态变化时启停 SSE
  useEffect(() => {
    if (autoRefresh) {
      startStream()
    } else {
      stopStream()
    }

    return () => {
      stopStream()
    }
  }, [autoRefresh, startStream, stopStream])

  // 滚动到底部
  useEffect(() => {
    if (logsEndRef.current) {
      logsEndRef.current.scrollIntoView({ behavior: 'smooth' })
    }
  }, [logs])

  // 过滤日志
  const filteredLogs = levelFilter === 'all' 
    ? logs 
    : logs.filter(log => log.level.toLowerCase() === levelFilter.toLowerCase())

  return (
    <div>
      <Row justify="space-between" align="middle" style={{ marginBottom: 24 }}>
        <Title level={4} style={{ margin: 0 }}>
          <FileTextOutlined /> {t('logs.title')}
        </Title>
        <Space>
          <Select
            value={levelFilter}
            onChange={setLevelFilter}
            style={{ width: 120 }}
            options={[
              { value: 'all', label: '全部' },
              { value: 'debug', label: 'DEBUG' },
              { value: 'info', label: 'INFO' },
              { value: 'warn', label: 'WARN' },
              { value: 'error', label: 'ERROR' },
            ]}
          />
          <Select
            value={maxLines}
            onChange={setMaxLines}
            style={{ width: 120 }}
            options={[
              { value: 50, label: '50 条' },
              { value: 100, label: '100 条' },
              { value: 200, label: '200 条' },
              { value: 500, label: '500 条' },
            ]}
          />
          <Button
            type={autoRefresh ? 'default' : 'primary'}
            icon={autoRefresh ? <PauseCircleOutlined /> : <PlayCircleOutlined />}
            onClick={() => setAutoRefresh(!autoRefresh)}
          >
            {autoRefresh ? t('logs.pause') : t('logs.resume')}
          </Button>
        </Space>
      </Row>

      <Card
        style={{
          background: '#1e1e1e',
          borderRadius: 8,
          maxHeight: 'calc(100vh - 200px)',
          overflow: 'auto',
        }}
        bodyStyle={{ padding: 0 }}
      >
        <div style={{ padding: 16, fontFamily: 'monospace', fontSize: 13 }}>
          {filteredLogs.length === 0 ? (
            <div style={{ color: '#666', textAlign: 'center', padding: 40 }}>
              {t('logs.noLogs')}
            </div>
          ) : (
            filteredLogs.map((log, index) => (
              <div
                key={index}
                style={{
                  marginBottom: 4,
                  padding: '4px 8px',
                  borderRadius: 4,
                  background: index % 2 === 0 ? 'rgba(255,255,255,0.02)' : 'transparent',
                }}
              >
                <Space size="small">
                  <span style={{ color: '#666', fontSize: 12 }}>
                    {new Date(log.timestamp).toLocaleTimeString()}
                  </span>
                  <Tag
                    color={levelColors[log.level.toLowerCase()] || 'default'}
                    style={{ margin: 0, fontSize: 11, padding: '0 6px' }}
                  >
                    {log.level.toUpperCase()}
                  </Tag>
                  <span style={{ color: '#d4d4d4' }}>{log.message}</span>
                </Space>
                {log.fields && Object.keys(log.fields).length > 0 && (
                  <div style={{ 
                    marginLeft: 20, 
                    marginTop: 2, 
                    fontSize: 11, 
                    color: '#888' 
                  }}>
                    {JSON.stringify(log.fields)}
                  </div>
                )}
              </div>
            ))
          )}
          <div ref={logsEndRef} />
        </div>
      </Card>
    </div>
  )
}

export default Logs

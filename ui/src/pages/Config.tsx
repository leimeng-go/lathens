import { Card, Table, Typography, Tag, Input } from 'antd'
import { SettingOutlined, SearchOutlined } from '@ant-design/icons'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { ColumnsType } from 'antd/es/table'

const { Title, Text } = Typography

interface ConfigItem {
  key: string
  category: string
  name: string
  value: string
  envVar: string
  description: string
}

const configData: ConfigItem[] = [
  // 核心配置
  { key: '1', category: 'core', name: 'GoBinary', value: 'go', envVar: 'GO_BINARY_PATH', description: 'Path to Go binary' },
  { key: '2', category: 'core', name: 'GoEnv', value: 'development', envVar: 'GO_ENV', description: 'Runtime environment' },
  { key: '3', category: 'core', name: 'Port', value: ':3000', envVar: 'ATHENS_PORT', description: 'Server listen port' },
  { key: '4', category: 'core', name: 'LogLevel', value: 'debug', envVar: 'ATHENS_LOG_LEVEL', description: 'Log level' },
  { key: '5', category: 'core', name: 'LogFormat', value: 'plain', envVar: 'ATHENS_LOG_FORMAT', description: 'Log format' },
  
  // 工作进程
  { key: '6', category: 'workers', name: 'GoGetWorkers', value: '10', envVar: 'ATHENS_GOGET_WORKERS', description: 'Concurrent go mod download' },
  { key: '7', category: 'workers', name: 'ProtocolWorkers', value: '30', envVar: 'ATHENS_PROTOCOL_WORKERS', description: 'Concurrent protocol requests' },
  { key: '8', category: 'workers', name: 'Timeout', value: '300', envVar: 'ATHENS_TIMEOUT', description: 'Network timeout (seconds)' },
  
  // 存储
  { key: '9', category: 'storage', name: 'StorageType', value: 'mongo', envVar: 'ATHENS_STORAGE_TYPE', description: 'Storage backend type' },
  { key: '10', category: 'storage', name: 'MongoURL', value: 'mongodb://...', envVar: 'ATHENS_MONGO_STORAGE_URL', description: 'MongoDB connection URL' },
  { key: '11', category: 'storage', name: 'MongoDBName', value: 'athens', envVar: 'ATHENS_MONGO_DEFAULT_DATABASE', description: 'MongoDB database name' },
  
  // 下载
  { key: '12', category: 'download', name: 'DownloadMode', value: 'async_redirect', envVar: 'ATHENS_DOWNLOAD_MODE', description: 'Module download mode' },
  { key: '13', category: 'download', name: 'NetworkMode', value: 'strict', envVar: '', description: 'Network mode for /list' },
  { key: '14', category: 'download', name: 'SumDBs', value: 'sum.golang.org', envVar: 'ATHENS_SUM_DBS', description: 'Checksum database' },
  
  // 可观测性
  { key: '15', category: 'observability', name: 'TraceExporter', value: 'jaeger', envVar: 'ATHENS_TRACE_EXPORTER', description: 'Tracing exporter' },
  { key: '16', category: 'observability', name: 'TraceExporterURL', value: 'http://localhost:14268', envVar: 'ATHENS_TRACE_EXPORTER_URL', description: 'Jaeger endpoint' },
  { key: '17', category: 'observability', name: 'StatsExporter', value: 'prometheus', envVar: 'ATHENS_STATS_EXPORTER', description: 'Stats exporter' },
  
  // 单次执行
  { key: '18', category: 'singleFlight', name: 'SingleFlightType', value: 'memory', envVar: 'ATHENS_SINGLE_FLIGHT_TYPE', description: 'Single-flight backend' },
  { key: '19', category: 'singleFlight', name: 'RedisEndpoint', value: '127.0.0.1:6379', envVar: 'ATHENS_REDIS_ENDPOINT', description: 'Redis endpoint' },
]

function Config() {
  const { t } = useTranslation()
  const [searchText, setSearchText] = useState('')

  const filteredData = configData.filter(
    (item) =>
      item.name.toLowerCase().includes(searchText.toLowerCase()) ||
      item.category.toLowerCase().includes(searchText.toLowerCase()) ||
      item.description.toLowerCase().includes(searchText.toLowerCase())
  )

  const getCategoryColor = (category: string) => {
    const colorMap: Record<string, string> = {
      core: 'blue',
      workers: 'green',
      storage: 'orange',
      download: 'purple',
      observability: 'cyan',
      singleFlight: 'magenta',
    }
    return colorMap[category] || 'default'
  }

  const columns: ColumnsType<ConfigItem> = [
    {
      title: t('config.columns.category'),
      dataIndex: 'category',
      key: 'category',
      render: (text: string) => (
        <Tag color={getCategoryColor(text)}>
          {t(`config.categories.${text}`)}
        </Tag>
      ),
      filters: [...new Set(configData.map(d => d.category))].map(cat => ({ 
        text: t(`config.categories.${cat}`), 
        value: cat 
      })),
      onFilter: (value, record) => record.category === value,
      width: 140,
    },
    {
      title: t('config.columns.name'),
      dataIndex: 'name',
      key: 'name',
      render: (text: string) => <Text strong>{text}</Text>,
      width: 180,
    },
    {
      title: t('config.columns.value'),
      dataIndex: 'value',
      key: 'value',
      render: (text: string) => <Text code>{text}</Text>,
    },
    {
      title: t('config.columns.envVar'),
      dataIndex: 'envVar',
      key: 'envVar',
      render: (text: string) => text ? <Tag>{text}</Tag> : '-',
      width: 260,
    },
    {
      title: t('config.columns.description'),
      dataIndex: 'description',
      key: 'description',
      render: (text: string) => <Text type="secondary">{text}</Text>,
    },
  ]

  return (
    <div>
      <Title level={4} style={{ marginBottom: 24 }}>
        <SettingOutlined /> {t('config.title')}
      </Title>

      <Card style={{ marginBottom: 16 }}>
        <Input
          placeholder={t('config.searchPlaceholder')}
          prefix={<SearchOutlined />}
          value={searchText}
          onChange={(e) => setSearchText(e.target.value)}
          allowClear
          size="large"
        />
      </Card>

      <Card>
        <Table
          columns={columns}
          dataSource={filteredData}
          rowKey="key"
          pagination={{
            pageSize: 20,
            showSizeChanger: true,
            pageSizeOptions: ['10', '20', '50'],
            showTotal: (total) => t('common.total', { total }),
          }}
        />
      </Card>
    </div>
  )
}

export default Config

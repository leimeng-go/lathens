import { useState, useEffect } from 'react'
import { Table, Tag, Space, Typography, Alert, Card, Statistic, Row, Col, Button, Input, Select, Dropdown } from 'antd'
import { SearchOutlined, CodeOutlined, TagOutlined, DownloadOutlined, DownOutlined } from '@ant-design/icons'
import axios from 'axios'
import { useTranslation } from 'react-i18next'
import type { ColumnsType } from 'antd/es/table'

const { Text } = Typography
const { Option } = Select

interface ModuleInfo {
  module: string
  versions: string[]
}

interface CatalogResponse {
  modules: ModuleInfo[]
  next?: string
  totalCount?: number
}

interface CatalogRecord {
  key: string
  module: string
  versions: string[]
}

function Catalog() {
  const { t } = useTranslation()
  const [data, setData] = useState<CatalogRecord[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string>('')
  const [moduleSearch, setModuleSearch] = useState('')
  const [versionSearch, setVersionSearch] = useState('')
  const [totalCount, setTotalCount] = useState(0)
  const [pageSize, setPageSize] = useState(10)
  const [currentPage, setCurrentPage] = useState(1)

  const fetchCatalog = async (page: number) => {
    setLoading(true)
    setError('')
    try {
      const params: Record<string, string> = {
        page: page.toString(),
        pagesize: pageSize.toString()
      }

      if (moduleSearch) {
        params.module = moduleSearch
      }

      if (versionSearch) {
        params.version = versionSearch
      }

      const res = await axios.get<CatalogResponse>('/api/catalog', { params })
      const records: CatalogRecord[] = res.data.modules.map((item) => ({
        key: item.module,
        module: item.module,
        versions: item.versions || [],
      }))

      setTotalCount(res.data.totalCount || 0)
      setData(records)
    } catch (err) {
      if (axios.isAxiosError(err)) {
        setError(err.response?.data?.message || err.message)
      } else {
        setError(t('common.unknownError'))
      }
    } finally {
      setLoading(false)
    }
  }

  // 搜索时重置
  const handleSearch = () => {
    setCurrentPage(1)
    fetchCatalog(1)
  }

  // 切换分页大小
  const handlePageSizeChange = (newPageSize: number) => {
    setPageSize(newPageSize)
    setCurrentPage(1)
    fetchCatalog(1)
  }

  // 切换页码
  const handlePageChange = (page: number) => {
    setCurrentPage(page)
    fetchCatalog(page)
  }

  // 导出依赖
  const handleExport = (module: string, version: string) => {
    window.open(`/api/${module}/@v/${version}/export`, '_blank')
  }

  // 初始加载（只调用一次）
  useEffect(() => {
    fetchCatalog(1)
  }, [])

  const columns: ColumnsType<CatalogRecord> = [
    {
      title: (
        <Space>
          <CodeOutlined />
          <span>{t('catalog.module')}</span>
        </Space>
      ),
      dataIndex: 'module',
      key: 'module',
      width: 400,
      render: (text: string, record) => (
        <Space orientation="vertical" size={0} style={{ width: '100%' }}>
          <Text strong style={{ color: '#1890ff', fontSize: 14 }}>
            {text}
          </Text>
          {record.versions?.length > 0 && (
            <Space wrap size="small" style={{ marginTop: 4 }}>
              {record.versions.slice(0, 5).map((version) => (
                <Tag
                  key={version}
                  color={version.includes('v0') ? 'orange' : version.includes('v1') ? 'green' : 'blue'}
                  style={{ cursor: 'pointer' }}
                  onClick={() => {
                    window.open(`/api/${record.module}/@v/${version}.info`, '_blank')
                  }}
                >
                  {version}
                </Tag>
              ))}
              {record.versions.length > 5 && (
                <Tag color="default">+{record.versions.length - 5} 更多</Tag>
              )}
            </Space>
          )}
        </Space>
      ),
      sorter: (a, b) => a.module.localeCompare(b.module),
    },
    {
      title: (
        <Space>
          <TagOutlined />
          <span>{t('catalog.versionCount')}</span>
        </Space>
      ),
      key: 'versionCount',
      width: 120,
      render: (_, record) => (
        <Tag color="blue">{record.versions?.length || 0} 个版本</Tag>
      ),
      sorter: (a, b) => (a.versions?.length || 0) - (b.versions?.length || 0),
    },
    {
      title: t('catalog.actions'),
      key: 'action',
      width: 380,
      render: (_, record) => {
        const versions = record.versions || []
        const items = versions.map(v => ({
          key: v,
          label: v,
          onClick: () => handleExport(record.module, v),
        }))

        return (
          <Dropdown
            menu={{ items }}
            disabled={versions.length === 0}
            trigger={['click']}
          >
            <Button
              size="small"
              type="primary"
              icon={<DownloadOutlined />}
            >
              导出依赖 <DownOutlined /> <span style={{ fontSize: 12, opacity: 0.7 }}>({versions.length})</span>
            </Button>
          </Dropdown>
        )
      },
    },
  ]

  if (error) {
    return (
      <Alert message={t('common.loadFailed')} description={error} type="error" showIcon />
    )
  }

  return (
    <div>
      {/* Stats */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12}>
          <Card>
            <Statistic
              title={t('catalog.stats.totalModules')}
              value={totalCount}
              prefix={<CodeOutlined />}
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12}>
          <Card>
            <Statistic
              title={t('catalog.stats.totalVersions')}
              value={data.reduce((sum, item) => sum + (item.versions?.length || 0), 0)}
              prefix={<TagOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
      </Row>

      {/* Search */}
      <Card style={{ marginBottom: 16 }}>
        <Space wrap size="middle">
          <Input
            placeholder="模块名称"
            value={moduleSearch}
            onChange={(e) => setModuleSearch(e.target.value)}
            onPressEnter={handleSearch}
            style={{ width: 300 }}
            allowClear
          />
          <Input
            placeholder="版本号"
            value={versionSearch}
            onChange={(e) => setVersionSearch(e.target.value)}
            onPressEnter={handleSearch}
            style={{ width: 200 }}
            allowClear
          />
          <Button 
            type="primary" 
            icon={<SearchOutlined />} 
            onClick={handleSearch}
            loading={loading}
          >
            搜索
          </Button>
        </Space>
      </Card>

      {/* Table */}
      <Card
        title={
          <Space>
            <span>{t('catalog.title')}</span>
            <Tag color="blue">共 {totalCount} 条记录</Tag>
          </Space>
        }
        extra={
          <Select
            value={pageSize}
            onChange={handlePageSizeChange}
            style={{ width: 120 }}
          >
            <Option value={10}>10 条/页</Option>
            <Option value={20}>20 条/页</Option>
            <Option value={50}>50 条/页</Option>
            <Option value={100}>100 条/页</Option>
          </Select>
        }
      >
        <Table
          columns={columns}
          dataSource={data}
          loading={loading}
          pagination={{
            position: ['bottomRight'],
            current: currentPage,
            pageSize: pageSize,
            total: totalCount,
            onChange: handlePageChange,
            showSizeChanger: false,
            showTotal: (total, range) => `第 ${range[0]}-${range[1]} 条，共 ${total} 条`,
            showQuickJumper: true,
          }}
          scroll={{ x: 1200 }}
          size="middle"
        />
      </Card>
    </div>
  )
}

export default Catalog

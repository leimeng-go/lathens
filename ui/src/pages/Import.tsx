import { useState } from 'react'
import { Card, Alert, Space, Progress, Table, Tag, Upload } from 'antd'
import { InboxOutlined, CloudUploadOutlined, CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons'
import axios from 'axios'
import { useTranslation } from 'react-i18next'

const { Dragger } = Upload

interface ImportResult {
  module: string
  version: string
  status: string
  error?: string
}

interface ImportState {
  working: boolean
  progress: number
  progressText: string
  error: string
  results: ImportResult[]
  total: number
}

function Import() {
  const { t } = useTranslation()
  const [state, setState] = useState<ImportState>({
    working: false,
    progress: 0,
    progressText: '',
    error: '',
    results: [],
    total: 0,
  })
  const [fileName, setFileName] = useState('')

  const set = (patch: Partial<ImportState>) => setState(s => ({ ...s, ...patch }))

  const handleUpload = async (file: File) => {
    setFileName(file.name)
    set({ working: true, progress: 0, progressText: '正在上传...', error: '', results: [], total: 0 })

    try {
      const formData = new FormData()
      formData.append('file', file)

      const res = await axios.post('/api/import', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
        onUploadProgress: (e) => {
          if (e.total) {
            const pct = Math.round((e.loaded / e.total) * 100)
            set({ progress: pct, progressText: `上传中 ${pct}%` })
          }
        },
      })

      const results = res.data.results || []
      set({
        progress: 100,
        progressText: '完成',
        results,
        total: res.data.total || results.length,
      })
    } catch (err: any) {
      set({
        error: err.response?.data?.message || err.message || '导入失败',
      })
    } finally {
      set({ working: false })
    }

    // Prevent Ant Design's default upload behavior
    return false
  }

  const okCount = state.results.filter(r => r.status === 'ok').length
  const failCount = state.results.filter(r => r.status === 'error').length
  const skippedCount = state.results.filter(r => r.status === 'skipped').length

  return (
    <div>
      <Card title={t('import.title')} extra={<Tag color="cyan">zip</Tag>}>
        <Alert
          message={t('import.alertMessage')}
          description={t('import.alertDesc')}
          type="info"
          showIcon
          style={{ marginBottom: 24 }}
        />

        <Upload.Dragger
          accept=".zip"
          maxCount={1}
          beforeUpload={handleUpload}
          disabled={state.working}
          onRemove={() => setFileName('')}
        >
          <p className="ant-upload-drag-icon">
            {state.working ? (
              <CloudUploadOutlined style={{ fontSize: 48, color: '#1890ff' }} />
            ) : (
              <InboxOutlined style={{ fontSize: 48, color: '#1890ff' }} />
            )}
          </p>
          <p className="ant-upload-text">{t('import.dragText')}</p>
          <p className="ant-upload-hint">{t('import.hint')}</p>
        </Upload.Dragger>

        {state.working && (
          <Card size="small" style={{ marginTop: 24, background: '#fafafa' }}>
            <Progress percent={state.progress} status="active" style={{ marginBottom: 8 }} />
            <Space>
              <CloudUploadOutlined spin />
              <span>{state.progressText}</span>
              {fileName && <span style={{ opacity: 0.6 }}>- {fileName}</span>}
            </Space>
          </Card>
        )}

        {state.error && (
          <Alert
            message={t('import.failed')}
            description={state.error}
            type="error"
            showIcon
            style={{ marginTop: 24 }}
          />
        )}

        {state.results.length > 0 && (
          <div style={{ marginTop: 24 }}>
            <Alert
              message={
                <Space>
                  {failCount === 0 ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
                  <span>{t('import.summary', { total: state.total, ok: okCount, fail: failCount, skipped: skippedCount })}</span>
                </Space>
              }
              type={failCount === 0 ? 'success' : 'warning'}
              showIcon
              style={{ marginBottom: 16 }}
            />

            <Table
              size="small"
              pagination={{ pageSize: 20, showTotal: (total) => `共 ${total} 条` }}
              dataSource={state.results}
              columns={[
                {
                  title: t('import.columns.status'),
                  key: 'status',
                  width: 80,
                  render: (_: any, record: ImportResult) => (
                    <Tag color={record.status === 'ok' ? 'success' : record.status === 'skipped' ? 'default' : 'error'}>
                      {record.status === 'ok' ? t('import.status.success') : record.status === 'skipped' ? t('import.status.skipped') : t('import.status.failed')}
                    </Tag>
                  ),
                },
                {
                  title: t('catalog.module'),
                  dataIndex: 'module',
                  key: 'module',
                  ellipsis: true,
                },
                {
                  title: t('catalog.version'),
                  dataIndex: 'version',
                  key: 'version',
                  width: 160,
                  render: (v: string) => <Tag color="blue">{v}</Tag>,
                },
                {
                  title: t('import.columns.error'),
                  dataIndex: 'error',
                  key: 'error',
                  ellipsis: true,
                  render: (text?: string) => text || '-',
                },
              ]}
              rowKey={(r) => `${r.module}@${r.version}`}
            />
          </div>
        )}
      </Card>

      <Card title={t('import.howToTitle')} size="small" style={{ marginTop: 16 }}>
        <Space direction="vertical" size="middle">
          <div>{t('import.howTo1')}</div>
          <div>{t('import.howTo2')}</div>
          <div>{t('import.howTo3')}</div>
        </Space>
      </Card>
    </div>
  )
}

export default Import

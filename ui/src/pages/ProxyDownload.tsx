import { useState } from 'react'
import { Card, Input, Button, Space, Form, Alert, Spin, Descriptions, Tag, Typography, Progress } from 'antd'
import { DownloadOutlined, SyncOutlined } from '@ant-design/icons'
import axios from 'axios'
import JSZip from 'jszip'
import { config } from '../config'

const { Text } = Typography

interface ImportResult {
  module: string
  version: string
  status: string
  error?: string
}

function ProxyDownload() {
  const [module, setModule] = useState('')
  const [version, setVersion] = useState('')
  const [loadingVersions, setLoadingVersions] = useState(false)
  const [versions, setVersions] = useState<string[]>([])
  const [working, setWorking] = useState(false)
  const [progressText, setProgressText] = useState('')
  const [progressPercent, setProgressPercent] = useState(0)
  const [error, setError] = useState('')
  const [importResult, setImportResult] = useState<ImportResult[]>([])
  const [totalModules, setTotalModules] = useState(0)

  // 从公共代理获取模块版本列表
  const fetchVersions = async () => {
    if (!module) return
    setLoadingVersions(true)
    setVersions([])
    setError('')
    try {
      const res = await axios.get(`${config.publicProxyURL}/${module}/@v/list`)
      const lines = res.data.trim().split('\n').map((v: string) => v.trim()).filter(Boolean)
      setVersions(lines)
    } catch {
      setError('无法获取版本列表，请检查模块名称')
    } finally {
      setLoadingVersions(false)
    }
  }

  // 从公共代理下载文件
  const fetchFromProxy = async (url: string): Promise<ArrayBuffer> => {
    const res = await axios.get(url, { responseType: 'arraybuffer' })
    return res.data
  }

  // 解析 go.mod 获取依赖
  const parseDependencies = (modContent: string): { module: string; version: string }[] => {
    const deps: { module: string; version: string }[] = []
    const lines = modContent.split('\n')
    let inRequire = false

    for (const line of lines) {
      const trimmed = line.trim()
      if (trimmed === '' || trimmed.startsWith('//')) continue

      if (trimmed === 'require (') {
        inRequire = true
        continue
      }

      if (trimmed === ')' && inRequire) {
        inRequire = false
        continue
      }

      if (trimmed.startsWith('require ') && !inRequire) {
        const parts = trimmed.slice(8).trim().split(/\s+/)
        if (parts.length >= 2) {
          deps.push({ module: parts[0], version: parts[1] })
        }
        continue
      }

      if (inRequire) {
        const parts = trimmed.split(/\s+/)
        if (parts.length >= 2) {
          deps.push({ module: parts[0], version: parts[1] })
        }
      }
    }

    return deps
  }

  // 下载单个模块的所有文件
  const downloadModuleFiles = async (mod: string, ver: string) => {
    const infoData = await fetchFromProxy(`${config.publicProxyURL}/${mod}/@v/${ver}.info`)
    const modData = await fetchFromProxy(`${config.publicProxyURL}/${mod}/@v/${ver}.mod`)
    const zipData = await fetchFromProxy(`${config.publicProxyURL}/${mod}/@v/${ver}.zip`)
    return {
      info: new Uint8Array(infoData),
      mod: new Uint8Array(modData),
      zip: new Uint8Array(zipData)
    }
  }

  // 主流程
  const handleDownloadAndImport = async () => {
    if (!module || !version) {
      setError('请输入模块名称和版本')
      return
    }

    setWorking(true)
    setProgressText(`开始下载 ${module}@${version}`)
    setProgressPercent(5)
    setError('')
    setImportResult([])

    try {
      // 1. 下载主模块
      setProgressPercent(10)
      const mainFiles = await downloadModuleFiles(module, version)

      // 2. 解析依赖
      setProgressText(`解析 go.mod 依赖...`)
      setProgressPercent(20)
      const modText = new TextDecoder().decode(mainFiles.mod)
      const deps = parseDependencies(modText)

      // 3. 创建 zip
      setProgressText(`打包中 (主模块 + ${deps.length} 个依赖)...`)
      setProgressPercent(30)
      const zip = new JSZip()

      // 添加主模块 - 路径格式：dependencies/{module}/{version}/{file}
      zip.file(`dependencies/${module}/${version}/info`, mainFiles.info)
      zip.file(`dependencies/${module}/${version}/mod`, mainFiles.mod)
      zip.file(`dependencies/${module}/${version}/zip`, mainFiles.zip)

      // 4. 下载依赖
      const depCount = deps.length
      for (let i = 0; i < depCount; i++) {
        const dep = deps[i]
        setProgressText(`下载依赖 ${i + 1}/${depCount}: ${dep.module}@${dep.version}`)
        setProgressPercent(30 + Math.floor((i / depCount) * 50))

        try {
          const depFiles = await downloadModuleFiles(dep.module, dep.version)
          zip.file(`dependencies/${dep.module}/${dep.version}/info`, depFiles.info)
          zip.file(`dependencies/${dep.module}/${dep.version}/mod`, depFiles.mod)
          zip.file(`dependencies/${dep.module}/${dep.version}/zip`, depFiles.zip)
        } catch (err) {
          console.warn(`依赖 ${dep.module}@${dep.version} 下载失败:`, err)
        }
      }

      // 5. 生成 zip
      setProgressText('生成 zip 文件...')
      setProgressPercent(85)
      const zipBlob = await zip.generateAsync({ type: 'blob' })

      // 6. 上传到内网后端
      setProgressText('上传到内网后端...')
      setProgressPercent(90)
      const formData = new FormData()
      formData.append('file', zipBlob, `${module.replace(/\//g, '-')}-${version}.zip`)

      const res = await axios.post('/api/import', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })

      const results = res.data.results || []
      setTotalModules(res.data.total || results.length)
      setImportResult(results)
      setProgressText('完成')
      setProgressPercent(100)
    } catch (err: any) {
      setError(err.response?.data?.message || err.message || '未知错误')
    } finally {
      setWorking(false)
    }
  }

  return (
    <div>
      <Card title="从公共代理下载依赖到内网" extra={<Tag color="orange">浏览器代理</Tag>}>
        <Alert
          message="原理：通过浏览器从 proxy.golang.org 下载模块，然后上传到内网代理服务。后端无需外网访问。"
          type="info"
          showIcon
          style={{ marginBottom: 24 }}
        />

        <Form layout="inline" style={{ marginBottom: 24 }}>
          <Form.Item label="模块名称">
            <Input
              placeholder="github.com/gin-gonic/gin"
              value={module}
              onChange={(e) => setModule(e.target.value)}
              style={{ width: 360 }}
              suffix={
                module && (
                  <SyncOutlined
                    spin={loadingVersions}
                    style={{ color: '#1890ff', cursor: 'pointer' }}
                    onClick={fetchVersions}
                    title="获取版本列表"
                  />
                )
              }
            />
          </Form.Item>
          <Form.Item label="版本号">
            <Input
              placeholder="v1.9.1"
              value={version}
              onChange={(e) => setVersion(e.target.value)}
              style={{ width: 200 }}
            />
            {versions.length > 0 && (
              <Space style={{ marginTop: 8, display: 'block' }} wrap>
                {versions.slice(-10).map((v) => (
                  <Tag
                    key={v}
                    color={version === v ? 'blue' : 'default'}
                    style={{ cursor: 'pointer' }}
                    onClick={() => setVersion(v)}
                  >
                    {v}
                  </Tag>
                ))}
              </Space>
            )}
          </Form.Item>
          <Form.Item>
            <Button
              type="primary"
              icon={<DownloadOutlined />}
              onClick={handleDownloadAndImport}
              loading={working}
              disabled={!module || !version || working}
            >
              下载并导入
            </Button>
          </Form.Item>
        </Form>

        {/* 进度 */}
        {working && (
          <Card size="small" style={{ marginBottom: 16, background: '#fafafa' }}>
            <Progress percent={progressPercent} status="active" style={{ marginBottom: 8 }} />
            <Space>
              <Spin size="small" />
              <Text>{progressText}</Text>
            </Space>
          </Card>
        )}

        {/* 错误提示 */}
        {error && (
          <Alert message="错误" description={error} type="error" showIcon style={{ marginBottom: 16 }} />
        )}

        {/* 导入结果 */}
        {importResult.length > 0 && (
          <Alert
            message={`成功导入 ${totalModules} 个模块`}
            description={
              <div>
                {importResult.map((r, i) => (
                  <div key={i} style={{ marginBottom: 4 }}>
                    <Tag color={r.status === 'ok' ? 'success' : 'error'}>
                      {r.status === 'ok' ? '成功' : '失败'}
                    </Tag>
                    <Text strong>{r.module}@{r.version}</Text>
                    {r.error && <Text type="danger"> - {r.error}</Text>}
                  </div>
                ))}
              </div>
            }
            type="success"
            showIcon
            style={{ marginBottom: 16 }}
          />
        )}
      </Card>

      <Card title="使用说明" size="small">
        <Descriptions column={1} size="small">
          <Descriptions.Item label="1">
            输入 Go 模块路径，如 <code>github.com/gin-gonic/gin</code>
          </Descriptions.Item>
          <Descriptions.Item label="2">
            点击版本号旁的图标自动获取版本列表，或手动输入版本号
          </Descriptions.Item>
          <Descriptions.Item label="3">
            点击"下载并导入"：浏览器会从 proxy.golang.org 下载模块及其依赖，然后上传到内网代理
          </Descriptions.Item>
          <Descriptions.Item label="4">
            内网服务即可使用该模块
          </Descriptions.Item>
        </Descriptions>
      </Card>
    </div>
  )
}

export default ProxyDownload
